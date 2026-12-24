package livekit

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/language"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	"github.com/livekit/protocol/logger"
	"github.com/livekit/protocol/utils/xtwirp"
	"github.com/livekit/psrpc"
)

// MaxSIPMediaTimeout is the maximum allowed trunk / API value for media_timeout
// (no incoming RTP before the RTP path is torn down)
const MaxSIPMediaTimeout = 10 * time.Minute

var (
	_ xtwirp.ErrorMeta = (*SIPStatus)(nil)
	_ error            = (*SIPStatus)(nil)

	_ xtwirp.ErrorMeta = (*SIPTransferError)(nil)
	_ error            = (*SIPTransferError)(nil)
)

// SIPTransferErrorFrom unwraps an error and returns the associated SIP transfer
// details, if any. A rejected transfer also carries a SIPStatus, see SIPStatusFrom.
func SIPTransferErrorFrom(err error) *SIPTransferError {
	// Local error tree is cheaper than the protobuf roundtrip below, so check this first.
	if e, ok := errors.AsType[*SIPTransferError](err); ok {
		return e
	}
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	for _, d := range st.Details() {
		if e, ok := d.(*SIPTransferError); ok {
			return e
		}
	}
	return nil
}

func (p *SIPTransferError) Error() string {
	if p.SipStatus != nil {
		return fmt.Sprintf("sip transfer failed: %s: %s", p.Reason, p.SipStatus.Error())
	}
	return fmt.Sprintf("sip transfer failed: %s", p.Reason)
}

// Unwrap returns the SIP status the transfer was rejected with, if one was
// reported, so errors.As and errors.AsType reach it through the transfer error.
func (p *SIPTransferError) Unwrap() error {
	if p.SipStatus == nil {
		return nil
	}
	return p.SipStatus
}

// GRPCStatus takes the code from the SIP status when the transfer was rejected
// with one. The other reasons have no SIP response to map, and the code for
// those is set by the caller that builds the error, so they report Unknown here.
func (p *SIPTransferError) GRPCStatus() *status.Status {
	code := codes.Unknown
	if p.SipStatus != nil {
		// Only extracting the code here and rebuilding the status below
		// to avoid dropping the transfer reason in the details.
		code = p.SipStatus.GRPCStatus().Code()
	}
	st := status.New(code, p.Error())
	if st2, err := st.WithDetails(p); err == nil {
		return st2
	}
	return st
}

func (p *SIPTransferError) TwirpErrorMeta() map[string]string {
	m := map[string]string{
		"sip_transfer_reason": p.Reason.String(),
	}
	if p.TransferId != "" {
		m["sip_transfer_id"] = p.TransferId
	}
	// Report the SIP status under the same keys a dialing failure uses, so a
	// client reads one set of keys regardless of which call failed.
	if p.SipStatus != nil {
		for k, v := range p.SipStatus.TwirpErrorMeta() {
			m[k] = v
		}
	}
	return m
}

// SIPStatusFrom unwraps an error and returns associated SIP call status, if any.
func SIPStatusFrom(err error) *SIPStatus {
	// Local error tree is cheaper than the protobuf roundtrip below, so check this first.
	if e, ok := errors.AsType[*SIPStatus](err); ok {
		return e
	}
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	for _, d := range st.Details() {
		switch e := d.(type) {
		case *SIPStatus:
			return e
		case *SIPTransferError:
			// A failed transfer reports its SIP status inside its own details.
			if e.SipStatus != nil {
				return e.SipStatus
			}
		}
	}
	return nil
}

func (p *SIPStatus) Error() string {
	if p.Status != "" {
		return fmt.Sprintf("sip status: %d: %s", p.Code, p.Status)
	}
	return fmt.Sprintf("sip status: %d (%s)", p.Code, p.Code.ShortName())
}

func (p *SIPStatus) GRPCStatus() *status.Status {
	code, ok := sipCodeToGRPCCode[p.Code]
	if !ok {
		code = codes.Unknown // 1xx and 2xx codes should never emit an error, something is wrong.
		if p.Code < 200 {
			code = codes.Unknown // 1xx are not final responses, something is wrong.
		} else if p.Code < 300 {
			return status.New(codes.OK, "OK") // Preserving previous behavior
		} else if p.Code < 500 {
			code = codes.InvalidArgument
		} else if p.Code < 600 {
			code = codes.FailedPrecondition // 5xx from remote server, per guideline (c) in gRPC docs
		} else if p.Code < 700 {
			code = codes.InvalidArgument // Same as 4xx, but authoritative
		}
	}
	msg := p.Status
	if msg == "" {
		msg = p.Code.ShortName()
	}
	st := status.New(code, fmt.Sprintf("sip status %d: %s", p.Code, msg))
	if st2, err := st.WithDetails(p); err == nil {
		return st2
	}
	return st
}

func (p *SIPStatus) TwirpErrorMeta() map[string]string {
	status := p.Status
	if status == "" {
		status = p.Code.String()
	}
	return map[string]string{
		"sip_status_code": strconv.Itoa(int(p.Code)),
		"sip_status":      status,
	}
}

func (p SIPStatusCode) ShortName() string {
	return strings.TrimPrefix(p.String(), "SIP_STATUS_")
}

// Maps SIP response codes received from remote SIP servers to GRPC error codes.
var sipCodeToGRPCCode = map[SIPStatusCode]codes.Code{
	// 3xx - Redirection Responses
	SIPStatusCode_SIP_STATUS_MULTIPLE_CHOICES:    codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_MOVED_PERMANENTLY:   codes.NotFound,
	SIPStatusCode_SIP_STATUS_MOVED_TEMPORARILY:   codes.NotFound,
	SIPStatusCode_SIP_STATUS_USE_PROXY:           codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_ALTERNATIVE_SERVICE: codes.InvalidArgument,

	// 4xx - Client Failure Responses
	SIPStatusCode_SIP_STATUS_BAD_REQUEST:                      codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_UNAUTHORIZED:                     codes.PermissionDenied,
	SIPStatusCode_SIP_STATUS_PAYMENT_REQUIRED:                 codes.PermissionDenied,
	SIPStatusCode_SIP_STATUS_FORBIDDEN:                        codes.PermissionDenied,
	SIPStatusCode_SIP_STATUS_NOTFOUND:                         codes.NotFound,
	SIPStatusCode_SIP_STATUS_METHOD_NOT_ALLOWED:               codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_NOT_ACCEPTABLE:                   codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_PROXY_AUTH_REQUIRED:              codes.Unauthenticated,
	SIPStatusCode_SIP_STATUS_REQUEST_TIMEOUT:                  codes.DeadlineExceeded,
	SIPStatusCode_SIP_STATUS_CONFLICT:                         codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_GONE:                             codes.NotFound,
	SIPStatusCode_SIP_STATUS_LENGTH_REQUIRED:                  codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_CONDITIONAL_REQUEST_FAILED:       codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_REQUEST_ENTITY_TOO_LARGE:         codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_REQUEST_URI_TOO_LONG:             codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_UNSUPPORTED_MEDIA_TYPE:           codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_REQUESTED_RANGE_NOT_SATISFIABLE:  codes.OutOfRange,
	SIPStatusCode_SIP_STATUS_UNKNOWN_RESOURCE_PRIORITY:        codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_BAD_EXTENSION:                    codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_EXTENSION_REQUIRED:               codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_SESSION_INTERVAL_TOO_SMALL:       codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_INTERVAL_TOO_BRIEF:               codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_BAD_LOCATION_INFORMATION:         codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_BAD_ALERT_MESSAGE:                codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_USE_IDENTITY_HEADER:              codes.Unauthenticated,
	SIPStatusCode_SIP_STATUS_PROVIDE_REFERRER_IDENTITY:        codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_FLOW_FAILED:                      codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_ANONYMITY_DISALLOWED:             codes.PermissionDenied,
	SIPStatusCode_SIP_STATUS_BAD_IDENTITY_INFO:                codes.Unauthenticated,
	SIPStatusCode_SIP_STATUS_UNSUPPORTED_CERTIFICATE:          codes.Unauthenticated,
	SIPStatusCode_SIP_STATUS_INVALID_IDENTITY_HEADER:          codes.Unauthenticated,
	SIPStatusCode_SIP_STATUS_FIRST_HOP_LACKS_OUTBOUND_SUPPORT: codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_MAX_BREADTH_EXCEEDED:             codes.ResourceExhausted,
	SIPStatusCode_SIP_STATUS_BAD_INFO_PACKAGE:                 codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_CONSENT_NEEDED:                   codes.PermissionDenied,
	SIPStatusCode_SIP_STATUS_TEMPORARILY_UNAVAILABLE:          codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_CALL_TRANSACTION_DOES_NOT_EXISTS: codes.NotFound,
	SIPStatusCode_SIP_STATUS_LOOP_DETECTED:                    codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_TOO_MANY_HOPS:                    codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_ADDRESS_INCOMPLETE:               codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_AMBIGUOUS:                        codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_BUSY_HERE:                        codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_REQUEST_TERMINATED:               codes.Aborted,
	SIPStatusCode_SIP_STATUS_NOT_ACCEPTABLE_HERE:              codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_BAD_EVENT:                        codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_REQUEST_PENDING:                  codes.Aborted,
	SIPStatusCode_SIP_STATUS_UNDECIPHERABLE:                   codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_SECURITY_AGREEMENT_REQUIRED:      codes.Unauthenticated,

	// 5xx - Server Failure Responses
	SIPStatusCode_SIP_STATUS_INTERNAL_SERVER_ERROR: codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_NOT_IMPLEMENTED:       codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_BAD_GATEWAY:           codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_SERVICE_UNAVAILABLE:   codes.FailedPrecondition,
	SIPStatusCode_SIP_STATUS_GATEWAY_TIMEOUT:       codes.DeadlineExceeded,
	SIPStatusCode_SIP_STATUS_VERSION_NOT_SUPPORTED: codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_MESSAGE_TOO_LARGE:     codes.InvalidArgument,

	// 6xx - Global Failure Responses
	SIPStatusCode_SIP_STATUS_GLOBAL_BUSY_EVERYWHERE:         codes.ResourceExhausted,
	SIPStatusCode_SIP_STATUS_GLOBAL_DECLINE:                 codes.PermissionDenied,
	SIPStatusCode_SIP_STATUS_GLOBAL_DOES_NOT_EXIST_ANYWHERE: codes.NotFound,
	SIPStatusCode_SIP_STATUS_GLOBAL_NOT_ACCEPTABLE:          codes.InvalidArgument,
	SIPStatusCode_SIP_STATUS_GLOBAL_UNWANTED:                codes.PermissionDenied,
	SIPStatusCode_SIP_STATUS_GLOBAL_REJECTED:                codes.PermissionDenied,
}

// Name returns a lower-case short name for the transport.
// It returns an empty string if transport is not specified.
func (p SIPTransport) Name() string {
	switch p {
	case SIPTransport_SIP_TRANSPORT_AUTO:
		return ""
	case SIPTransport_SIP_TRANSPORT_UDP:
		return "udp"
	case SIPTransport_SIP_TRANSPORT_TCP:
		return "tcp"
	case SIPTransport_SIP_TRANSPORT_TLS:
		return "tls"
	default:
		return strings.TrimPrefix(p.String(), "SIP_TRANSPORT_")
	}
}

// ToProto implements DataPacket in Go SDK.
func (p *SipDTMF) ToProto() *DataPacket {
	return &DataPacket{
		Value: &DataPacket_SipDtmf{
			SipDtmf: p,
		},
	}
}

func (p *SIPTrunkInfo) ID() string {
	if p == nil {
		return ""
	}
	return p.SipTrunkId
}

func (p *SIPInboundTrunkInfo) ID() string {
	if p == nil {
		return ""
	}
	return p.SipTrunkId
}

func (p *SIPOutboundTrunkInfo) ID() string {
	if p == nil {
		return ""
	}
	return p.SipTrunkId
}

func (p *SIPDispatchRuleInfo) ID() string {
	if p == nil {
		return ""
	}
	return p.SipDispatchRuleId
}

// AsInbound converts legacy SIPTrunkInfo to SIPInboundTrunkInfo.
func (p *SIPTrunkInfo) AsInbound() *SIPInboundTrunkInfo {
	if p == nil || p.Kind == SIPTrunkInfo_TRUNK_OUTBOUND {
		return nil
	}
	var nums []string
	if p.OutboundNumber != "" {
		nums = []string{p.OutboundNumber}
	}
	return &SIPInboundTrunkInfo{
		SipTrunkId:       p.SipTrunkId,
		Name:             p.Name,
		Metadata:         p.Metadata,
		Numbers:          nums,
		AllowedAddresses: p.InboundAddresses,
		AllowedNumbers:   p.InboundNumbers,
		AuthUsername:     p.InboundUsername,
		AuthPassword:     p.InboundPassword,
	}
}

// AsTrunkInfo converts SIPInboundTrunkInfo to legacy SIPTrunkInfo.
func (p *SIPInboundTrunkInfo) AsTrunkInfo() *SIPTrunkInfo {
	if p == nil {
		return nil
	}
	var num string
	if len(p.Numbers) != 0 {
		num = p.Numbers[0]
	}
	return &SIPTrunkInfo{
		SipTrunkId:       p.SipTrunkId,
		Kind:             SIPTrunkInfo_TRUNK_INBOUND,
		Name:             p.Name,
		Metadata:         p.Metadata,
		OutboundNumber:   num,
		InboundAddresses: p.AllowedAddresses,
		InboundNumbers:   p.AllowedNumbers,
		InboundUsername:  p.AuthUsername,
		InboundPassword:  p.AuthPassword,
	}
}

// AsOutbound converts legacy SIPTrunkInfo to SIPOutboundTrunkInfo.
func (p *SIPTrunkInfo) AsOutbound() *SIPOutboundTrunkInfo {
	if p == nil || p.Kind == SIPTrunkInfo_TRUNK_INBOUND {
		return nil
	}
	var nums []string
	if p.OutboundNumber != "" {
		nums = []string{p.OutboundNumber}
	}
	return &SIPOutboundTrunkInfo{
		SipTrunkId:   p.SipTrunkId,
		Name:         p.Name,
		Metadata:     p.Metadata,
		Address:      p.OutboundAddress,
		Transport:    p.Transport,
		Numbers:      nums,
		AuthUsername: p.OutboundUsername,
		AuthPassword: p.OutboundPassword,
	}
}

// AsTrunkInfo converts SIPOutboundTrunkInfo to legacy SIPTrunkInfo.
func (p *SIPOutboundTrunkInfo) AsTrunkInfo() *SIPTrunkInfo {
	if p == nil {
		return nil
	}
	var num string
	if len(p.Numbers) != 0 {
		num = p.Numbers[0]
	}
	return &SIPTrunkInfo{
		SipTrunkId:       p.SipTrunkId,
		Kind:             SIPTrunkInfo_TRUNK_OUTBOUND,
		Name:             p.Name,
		Metadata:         p.Metadata,
		OutboundAddress:  p.Address,
		Transport:        p.Transport,
		OutboundNumber:   num,
		OutboundUsername: p.AuthUsername,
		OutboundPassword: p.AuthPassword,
	}
}

// ValidationResult holds information about something that's been validated.
type ValidationResult struct {
	err      error
	softErrs []error
}

// OK returns whether or not an error was seen.
func (vr ValidationResult) OK() bool {
	return vr.err == nil
}

// Error returns the error associated with the result.
func (vr ValidationResult) Error() error {
	return vr.err
}

// SoftErrors returns errors that can probably be ignored.
func (vr ValidationResult) SoftErrors() []error {
	return vr.softErrs
}

// Combine returns a new validation result that is comprised of this result and
// the other result.
func (vr ValidationResult) Combine(other ValidationResult) ValidationResult {
	err := errors.Join(vr.err, other.err)
	softErrs := append(vr.softErrs, other.softErrs...)
	return ValidationResult{err, softErrs}
}

// WithError returns a new ValidationResult with the given error.
func (vr ValidationResult) WithError(err error) ValidationResult {
	return ValidationResult{err, vr.softErrs}
}

// LogSoftErrors logs warnings for each of the result's soft errors and
// returns the result's associated error, if any.
func (vr ValidationResult) LogSoftErrors(l logger.Logger) error {
	for _, err := range vr.softErrs {
		l.Warnw("soft validation failure", err)
	}
	return vr.err
}

// LogUnlikelySoftErrors is a variant of LogSoftErrors.
func (vr ValidationResult) LogUnlikelySoftErrors(l logger.UnlikelyLogger) error {
	for _, err := range vr.softErrs {
		l.Warnw("soft validation failure", err)
	}
	return vr.err
}

// ValidationFailure returns a new ValidationResult.
func ValidationFailure(err error) ValidationResult {
	return ValidationResult{err, nil}
}

func validateHeaders(headers map[string]string) ValidationResult {
	ret := ValidationResult{}
	for headerName, headerValue := range headers {
		if err := ValidateHeaderName(headerName, true); err != nil {
			return ret.WithError(fmt.Errorf("invalid header name: %w", err))
		}
		if hint, ok := deprecatedSipHeaderNames[strings.ToLower(headerName)]; ok {
			// Warn regardless of whether the value parses, so logs show every caller
			// setting the header and not just the malformed ones.
			ret = ret.Combine(ValidationResult{nil, []error{
				fmt.Errorf("header %s is not supported and will be rejected in a future release%s", headerName, hint),
			}})
		}
		result := ValidateHeaderValueResult(headerName, headerValue)
		if !result.OK() {
			return ret.WithError(fmt.Errorf("invalid header value for %s: %w", headerName, result.Error()))
		}
		ret = ret.Combine(result)
	}
	return ret
}

// validateHeaderNames Makes sure the values of the given map correspond to valid SIP header names
func validateAttributesToHeaders(attributesToHeaders map[string]string) error {
	for _, headerName := range attributesToHeaders {
		if err := ValidateHeaderName(headerName, false); err != nil {
			return fmt.Errorf("invalid header name: %w", err)
		}
	}
	return nil
}

// validateHeaderToAttributes Makes sure the keys of the given map correspond to valid SIP header names
func validateHeaderToAttributes(headerToAttributes map[string]string) error {
	for headerName := range headerToAttributes {
		if err := ValidateHeaderName(headerName, false); err != nil {
			return fmt.Errorf("invalid header name: %w", err)
		}
	}
	return nil
}

// validateHostnameFormat ensures value is a hostname or IP, not a SIP URI or containing transport parameter.
// Returns nil if value is empty (for optional fields).
// fieldName is used to construct error messages, e.g. "from_host" or "trunk hostname".
func validateHostnameFormat(value, fieldName string) error {
	if strings.Contains(value, "transport=") {
		return errors.New(fieldName + " should not contain transport parameter")
	}
	if strings.ContainsAny(value, "@;") || strings.HasPrefix(value, "sip:") || strings.HasPrefix(value, "sips:") {
		return errors.New(fieldName + " should be a hostname or IP, not SIP URI")
	}
	return nil
}

func (p *SIPTrunkInfo) Validate() error {
	if len(p.InboundNumbersRegex) != 0 {
		return fmt.Errorf("trunks with InboundNumbersRegex are deprecated")
	}
	return nil
}

func (p *CreateSIPOutboundTrunkRequest) Validate() error {
	return p.ValidateResult().Error()
}

func (p *CreateSIPOutboundTrunkRequest) ValidateResult() ValidationResult {
	if p.Trunk == nil {
		return ValidationFailure(errors.New("missing trunk"))
	}
	if p.Trunk.SipTrunkId != "" {
		return ValidationFailure(errors.New("trunk id must not be set"))
	}
	return p.Trunk.ValidateResult()
}

func (p *CreateSIPInboundTrunkRequest) Validate() error {
	return p.validateResult(false).Error()
}

func (p *CreateSIPInboundTrunkRequest) ValidateResult() ValidationResult {
	return p.validateResult(false)
}

// ValidateAddresses is like Validate, but also rejects invalid allowed_addresses entries.
func (p *CreateSIPInboundTrunkRequest) ValidateAddresses() error {
	return p.validateResult(true).Error()
}

// ValidateResultAddresses is like ValidateResult, but also rejects invalid allowed_addresses entries.
func (p *CreateSIPInboundTrunkRequest) ValidateResultAddresses() ValidationResult {
	return p.validateResult(true)
}

func (p *CreateSIPInboundTrunkRequest) validateResult(enforceAddressValidation bool) ValidationResult {
	if p.Trunk == nil {
		return ValidationFailure(errors.New("missing trunk"))
	}
	if p.Trunk.SipTrunkId != "" {
		return ValidationFailure(errors.New("trunk id must not be set"))
	}
	return p.Trunk.validateResult(enforceAddressValidation)
}

func (p *UpdateSIPOutboundTrunkRequest) Validate() error {
	return p.ValidateResult().Error()
}

func (p *UpdateSIPOutboundTrunkRequest) ValidateResult() ValidationResult {
	if p.SipTrunkId == "" {
		return ValidationFailure(errors.New("trunk id must be set"))
	}
	if p.Action == nil {
		return ValidationFailure(errors.New("missing or unsupported update action"))
	}
	switch a := p.Action.(type) {
	default:
		return ValidationResult{}
	case *UpdateSIPOutboundTrunkRequest_Replace:
		info := a.Replace
		if info == nil {
			return ValidationFailure(errors.New("missing trunk"))
		}
		if info.SipTrunkId != "" && info.SipTrunkId != p.SipTrunkId {
			return ValidationFailure(errors.New("trunk id in the info must be empty or match the id in the update"))
		}
		return info.ValidateResult()
	case *UpdateSIPOutboundTrunkRequest_Update:
		diff := a.Update
		if diff == nil {
			return ValidationFailure(errors.New("missing trunk update"))
		}
		return ValidationResult{diff.Validate(), nil}
	}
}

func (p *UpdateSIPInboundTrunkRequest) Validate() error {
	return p.validateResult(false).Error()
}

func (p *UpdateSIPInboundTrunkRequest) ValidateResult() ValidationResult {
	return p.validateResult(false)
}

// ValidateAddresses is like Validate, but also rejects invalid allowed_addresses entries being set or added.
func (p *UpdateSIPInboundTrunkRequest) ValidateAddresses() error {
	return p.validateResult(true).Error()
}

// ValidateResultAddresses is like ValidateResult, but also rejects invalid allowed_addresses entries being set or added.
func (p *UpdateSIPInboundTrunkRequest) ValidateResultAddresses() ValidationResult {
	return p.validateResult(true)
}

func (p *UpdateSIPInboundTrunkRequest) validateResult(enforceAddressValidation bool) ValidationResult {
	if p.SipTrunkId == "" {
		return ValidationFailure(errors.New("trunk id must be set"))
	}
	if p.Action == nil {
		return ValidationFailure(errors.New("missing or unsupported update action"))
	}
	switch a := p.Action.(type) {
	default:
		return ValidationResult{}
	case *UpdateSIPInboundTrunkRequest_Replace:
		info := a.Replace
		if info == nil {
			return ValidationFailure(errors.New("missing trunk"))
		}
		if info.SipTrunkId != "" && info.SipTrunkId != p.SipTrunkId {
			return ValidationFailure(errors.New("trunk id in the info must be empty or match the id in the update"))
		}
		return info.validateResult(enforceAddressValidation)
	case *UpdateSIPInboundTrunkRequest_Update:
		diff := a.Update
		if diff == nil {
			return ValidationFailure(errors.New("missing trunk update"))
		}
		return ValidationResult{diff.validate(enforceAddressValidation), nil}
	}
}

func validateAllowedAddresses(addresses []string) error {
	var errs []error
	for _, address := range addresses {
		if err := validateAllowedAddressEntry(address); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// validateAllowedAddressEntry checks a single allowed_addresses entry of an inbound trunk.
//
// An entry must be an IPv4 or IPv6 address or CIDR block.
func validateAllowedAddressEntry(address string) error {
	_, err := ParseSIPAllowedAddress(address)
	return err
}

// ParseSIPAllowedAddress parses a single allowed_addresses entry of an inbound trunk.
//
// An entry must be an IPv4 or IPv6 address or CIDR block. A single address is returned as a full-length prefix.
// This is the same check used by strict inbound trunk validation, so callers matching addresses stay in sync with it.
func ParseSIPAllowedAddress(address string) (netip.Prefix, error) {
	var prefix netip.Prefix
	if strings.Contains(address, "/") {
		p, err := netip.ParsePrefix(address)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("invalid allowed address %q: must be an IP address or CIDR block", address)
		}
		prefix = p
	} else {
		a, err := netip.ParseAddr(address)
		if err != nil {
			return netip.Prefix{}, fmt.Errorf("invalid allowed address %q: must be an IP address or CIDR block", address)
		}
		if a.Zone() != "" {
			return netip.Prefix{}, fmt.Errorf("invalid allowed address %q: IPv6 zones are not allowed", address)
		}
		prefix = netip.PrefixFrom(a, a.BitLen())
	}
	if prefix.Addr().Is4In6() {
		return netip.Prefix{}, fmt.Errorf("invalid allowed address %q: use the IPv4 form instead of an IPv4-mapped IPv6 address", address)
	}
	return prefix, nil
}

func (p *SIPInboundTrunkInfo) Validate() error {
	return p.validateResult(false).Error()
}

// ValidateResult is like Validate, but also returns soft errors, including invalid allowed_addresses entries.
func (p *SIPInboundTrunkInfo) ValidateResult() ValidationResult {
	return p.validateResult(false)
}

func (p *SIPInboundTrunkInfo) validateResult(enforceAddressValidation bool) ValidationResult {
	hasAuth := p.AuthUsername != "" || p.AuthPassword != ""
	hasCIDR := len(p.AllowedAddresses) != 0
	hasNumbers := len(p.Numbers) != 0 // TODO: remove this condition, it doesn't really help with security
	if !hasAuth && !hasCIDR && !hasNumbers {
		return ValidationFailure(psrpc.NewErrorf(psrpc.InvalidArgument, "for security, one of the fields must be set: AuthUsername+AuthPassword, AllowedAddresses or Numbers"))
	}
	if err := p.Media.Validate(); err != nil {
		return ValidationFailure(err)
	}
	if c := p.RingingTimeoutStatus; c != SIPStatusCode_SIP_STATUS_UNKNOWN && (c < 400 || c > 699) {
		return ValidationFailure(psrpc.NewErrorf(psrpc.InvalidArgument, "ringing timeout status must be 4xx-6xx, got %d", c))
	}
	if err := validateDefaultCountry(p.DefaultCountry); err != nil {
		return ValidationFailure(err)
	}

	var result ValidationResult
	if err := validateAllowedAddresses(p.AllowedAddresses); err != nil {
		if enforceAddressValidation {
			return ValidationFailure(psrpc.NewError(psrpc.InvalidArgument, err))
		}
		result.softErrs = append(result.softErrs, err)
	}

	result = result.Combine(validateHeaders(p.Headers))
	if !result.OK() {
		return result
	}

	if err := validateAttributesToHeaders(p.AttributesToHeaders); err != nil {
		return result.WithError(err)
	}
	if err := validateHeaderToAttributes(p.HeadersToAttributes); err != nil {
		return result.WithError(err)
	}

	return result
}

// Validate validates the update itself. It does not check allowed_addresses entries; use ValidateAddresses for that.
func (p *SIPInboundTrunkUpdate) Validate() error {
	return p.validate(false)
}

// ValidateAddresses is like Validate, but also rejects invalid allowed_addresses entries being set or added.
func (p *SIPInboundTrunkUpdate) ValidateAddresses() error {
	return p.validate(true)
}

func (p *SIPInboundTrunkUpdate) validate(enforceAddressValidation bool) error {
	if err := p.Numbers.Validate(); err != nil {
		return err
	}
	if err := p.AllowedAddresses.Validate(); err != nil {
		return err
	}
	if enforceAddressValidation && p.AllowedAddresses != nil {
		if err := validateAllowedAddresses(slices.Concat(p.AllowedAddresses.Set, p.AllowedAddresses.Add)); err != nil {
			return psrpc.NewError(psrpc.InvalidArgument, err)
		}
	}
	if err := p.AllowedNumbers.Validate(); err != nil {
		return err
	}
	if err := p.Media.Validate(); err != nil {
		return err
	}
	if err := validateDefaultCountry(p.GetDefaultCountry()); err != nil {
		return err
	}
	return nil
}

var reCountryCode = regexp.MustCompile(`^[A-Z]{2}$`)

// validateDefaultCountry checks only the form of the code. This package does not have the list of
// countries: agent.ValidatePhoneCountry checks that the code is a known one.
func validateDefaultCountry(code string) error {
	if code != "" && !reCountryCode.MatchString(code) {
		return psrpc.NewErrorf(psrpc.InvalidArgument, "default country must be an ISO 3166-1 alpha-2 code in upper case, got %q", code)
	}
	return nil
}

// Apply applies the update to the trunk and validates the result.
// Invalid allowed_addresses entries are not rejected; use ApplyAddresses for that.
func (p *SIPInboundTrunkUpdate) Apply(info *SIPInboundTrunkInfo) error {
	return p.applyResult(info, false).Error()
}

// ApplyResult is like Apply, but returns the full validation result.
func (p *SIPInboundTrunkUpdate) ApplyResult(info *SIPInboundTrunkInfo) ValidationResult {
	return p.applyResult(info, false)
}

// ApplyAddresses is like Apply, but also rejects invalid allowed_addresses entries being set or added.
func (p *SIPInboundTrunkUpdate) ApplyAddresses(info *SIPInboundTrunkInfo) error {
	return p.applyResult(info, true).Error()
}

// ApplyResultAddresses is like ApplyResult, but also rejects invalid allowed_addresses entries being set or added.
func (p *SIPInboundTrunkUpdate) ApplyResultAddresses(info *SIPInboundTrunkInfo) ValidationResult {
	return p.applyResult(info, true)
}

func (p *SIPInboundTrunkUpdate) applyResult(info *SIPInboundTrunkInfo, enforceAddressValidation bool) ValidationResult {
	if err := p.validate(enforceAddressValidation); err != nil {
		return ValidationFailure(err)
	}
	applyListUpdate(&info.Numbers, p.Numbers)
	applyListUpdate(&info.AllowedAddresses, p.AllowedAddresses)
	applyListUpdate(&info.AllowedNumbers, p.AllowedNumbers)
	applyUpdate(&info.AuthUsername, p.AuthUsername)
	applyUpdate(&info.AuthPassword, p.AuthPassword)
	applyUpdate(&info.AuthRealm, p.AuthRealm)
	applyUpdate(&info.Name, p.Name)
	applyUpdate(&info.Metadata, p.Metadata)
	applyUpdate(&info.DefaultCountry, p.DefaultCountry)
	updateMediaConfig(info, &info.Media, &info.MediaEncryption, p.Media, p.MediaEncryption)
	info.Upgrade()
	// New entries were checked by validate above, so entries already on the trunk are only soft errors.
	return info.validateResult(false)
}

type UpdateSIPOutboundTrunkRequestAction interface {
	isUpdateSIPOutboundTrunkRequest_Action
	Apply(info *SIPOutboundTrunkInfo) (*SIPOutboundTrunkInfo, error)
	ApplyResult(info *SIPOutboundTrunkInfo) (*SIPOutboundTrunkInfo, ValidationResult)
}

var (
	_ UpdateSIPOutboundTrunkRequestAction = (*UpdateSIPOutboundTrunkRequest_Replace)(nil)
	_ UpdateSIPOutboundTrunkRequestAction = (*UpdateSIPOutboundTrunkRequest_Update)(nil)
)

func (p *UpdateSIPOutboundTrunkRequest_Replace) Apply(info *SIPOutboundTrunkInfo) (*SIPOutboundTrunkInfo, error) {
	val, result := p.ApplyResult(info)
	if !result.OK() {
		return nil, result.Error()
	}
	return val, nil
}

func (p *UpdateSIPOutboundTrunkRequest_Replace) ApplyResult(info *SIPOutboundTrunkInfo) (*SIPOutboundTrunkInfo, ValidationResult) {
	val := proto.CloneOf(p.Replace)
	if val == nil {
		return nil, ValidationFailure(errors.New("missing trunk"))
	}
	if info.SipTrunkId != "" {
		val.SipTrunkId = info.SipTrunkId
	}
	result := val.ValidateResult()
	if !result.OK() {
		return nil, result
	}
	return val, result
}

func (p *UpdateSIPOutboundTrunkRequest_Update) Apply(info *SIPOutboundTrunkInfo) (*SIPOutboundTrunkInfo, error) {
	val, result := p.ApplyResult(info)
	if !result.OK() {
		return nil, result.Error()
	}
	return val, nil
}

func (p *UpdateSIPOutboundTrunkRequest_Update) ApplyResult(info *SIPOutboundTrunkInfo) (*SIPOutboundTrunkInfo, ValidationResult) {
	diff := p.Update
	if diff == nil {
		return nil, ValidationFailure(errors.New("missing trunk update"))
	}
	val := proto.CloneOf(info)
	result := diff.ApplyResult(val)
	if !result.OK() {
		return nil, result
	}
	return val, ValidationResult{}
}

func (p *SIPOutboundTrunkInfo) Validate() error {
	return p.ValidateResult().Error()
}

func (p *SIPOutboundTrunkInfo) ValidateResult() ValidationResult {
	if len(p.Numbers) == 0 {
		return ValidationFailure(errors.New("no trunk numbers specified"))
	}
	if p.Address == "" {
		return ValidationFailure(errors.New("no outbound address specified"))
	}
	if err := validateHostnameFormat(p.Address, "trunk address"); err != nil {
		return ValidationFailure(err)
	}
	if err := validateHostnameFormat(p.FromHost, "from_host"); err != nil {
		return ValidationFailure(err)
	}

	result := validateHeaders(p.Headers)
	if !result.OK() {
		return result
	}

	if err := validateAttributesToHeaders(p.AttributesToHeaders); err != nil {
		return result.WithError(err)
	}
	if err := validateHeaderToAttributes(p.HeadersToAttributes); err != nil {
		return result.WithError(err)
	}
	if err := p.Media.Validate(); err != nil {
		return result.WithError(err)
	}
	return result
}

func (p *SIPOutboundConfig) Validate() error {
	if p.Hostname == "" {
		return errors.New("no outbound hostname specified")
	}
	if err := validateHostnameFormat(p.Hostname, "trunk hostname"); err != nil {
		return err
	}
	if err := validateHostnameFormat(p.FromHost, "from_host"); err != nil {
		return err
	}
	if err := validateAttributesToHeaders(p.AttributesToHeaders); err != nil {
		return err
	}
	if err := validateHeaderToAttributes(p.HeadersToAttributes); err != nil {
		return err
	}
	return nil
}

func (p *SIPOutboundTrunkUpdate) Validate() error {
	if err := p.Numbers.Validate(); err != nil {
		return err
	}
	if err := p.Media.Validate(); err != nil {
		return err
	}
	return nil
}

func (p *SIPOutboundTrunkUpdate) Apply(info *SIPOutboundTrunkInfo) error {
	return p.ApplyResult(info).Error()
}

func (p *SIPOutboundTrunkUpdate) ApplyResult(info *SIPOutboundTrunkInfo) ValidationResult {
	if err := p.Validate(); err != nil {
		return ValidationFailure(err)
	}
	applyUpdate(&info.Address, p.Address)
	applyUpdate(&info.Transport, p.Transport)
	applyUpdate(&info.DestinationCountry, p.DestinationCountry)
	applyListUpdate(&info.Numbers, p.Numbers)
	applyUpdate(&info.AuthUsername, p.AuthUsername)
	applyUpdate(&info.AuthPassword, p.AuthPassword)
	applyUpdate(&info.Name, p.Name)
	applyUpdate(&info.Metadata, p.Metadata)
	applyUpdate(&info.FromHost, p.FromHost)
	updateMediaConfig(info, &info.Media, &info.MediaEncryption, p.Media, p.MediaEncryption)
	info.Upgrade()
	return info.ValidateResult()
}

type UpdateSIPInboundTrunkRequestAction interface {
	isUpdateSIPInboundTrunkRequest_Action
	Apply(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, error)
	ApplyResult(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, ValidationResult)
	// ApplyAddresses and ApplyResultAddresses also reject invalid allowed_addresses entries.
	// Replace checks the whole new trunk; Update checks only the entries being set or added.
	ApplyAddresses(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, error)
	ApplyResultAddresses(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, ValidationResult)
}

var (
	_ UpdateSIPInboundTrunkRequestAction = (*UpdateSIPInboundTrunkRequest_Replace)(nil)
	_ UpdateSIPInboundTrunkRequestAction = (*UpdateSIPInboundTrunkRequest_Update)(nil)
)

func (p *UpdateSIPInboundTrunkRequest_Replace) Apply(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, error) {
	return resultToError(p.applyResult(info, false))
}

func (p *UpdateSIPInboundTrunkRequest_Replace) ApplyResult(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, ValidationResult) {
	return p.applyResult(info, false)
}

func (p *UpdateSIPInboundTrunkRequest_Replace) ApplyAddresses(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, error) {
	return resultToError(p.applyResult(info, true))
}

func (p *UpdateSIPInboundTrunkRequest_Replace) ApplyResultAddresses(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, ValidationResult) {
	return p.applyResult(info, true)
}

func (p *UpdateSIPInboundTrunkRequest_Replace) applyResult(info *SIPInboundTrunkInfo, enforceAddressValidation bool) (*SIPInboundTrunkInfo, ValidationResult) {
	val := proto.CloneOf(p.Replace)
	if val == nil {
		return nil, ValidationFailure(errors.New("missing trunk"))
	}
	if info.SipTrunkId != "" {
		val.SipTrunkId = info.SipTrunkId
	}
	if result := val.validateResult(enforceAddressValidation); !result.OK() {
		return nil, result
	}
	return val, ValidationResult{}
}

func (p *UpdateSIPInboundTrunkRequest_Update) Apply(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, error) {
	return resultToError(p.applyResult(info, false))
}

func (p *UpdateSIPInboundTrunkRequest_Update) ApplyResult(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, ValidationResult) {
	return p.applyResult(info, false)
}

func (p *UpdateSIPInboundTrunkRequest_Update) ApplyAddresses(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, error) {
	return resultToError(p.applyResult(info, true))
}

func (p *UpdateSIPInboundTrunkRequest_Update) ApplyResultAddresses(info *SIPInboundTrunkInfo) (*SIPInboundTrunkInfo, ValidationResult) {
	return p.applyResult(info, true)
}

func (p *UpdateSIPInboundTrunkRequest_Update) applyResult(info *SIPInboundTrunkInfo, enforceAddressValidation bool) (*SIPInboundTrunkInfo, ValidationResult) {
	diff := p.Update
	if diff == nil {
		return nil, ValidationFailure(errors.New("missing trunk update"))
	}
	val := proto.CloneOf(info)
	if result := diff.applyResult(val, enforceAddressValidation); !result.OK() {
		return nil, result
	}
	return val, ValidationResult{}
}

func resultToError(val *SIPInboundTrunkInfo, result ValidationResult) (*SIPInboundTrunkInfo, error) {
	if !result.OK() {
		return nil, result.Error()
	}
	return val, nil
}

func (p *CreateSIPDispatchRuleRequest) DispatchRuleInfo() *SIPDispatchRuleInfo {
	if p == nil {
		return nil
	}
	if p.DispatchRule != nil {
		return p.DispatchRule
	}
	return &SIPDispatchRuleInfo{
		Rule:            p.Rule,
		TrunkIds:        p.TrunkIds,
		InboundNumbers:  p.InboundNumbers,
		HidePhoneNumber: p.HidePhoneNumber,
		Name:            p.Name,
		Metadata:        p.Metadata,
		Attributes:      p.Attributes,
		RoomPreset:      p.RoomPreset,
		RoomConfig:      p.RoomConfig,
	}
}

func (p *CreateSIPDispatchRuleRequest) Validate() error {
	if p.DispatchRule == nil {
		// legacy
		return p.DispatchRuleInfo().Validate()
	}
	if p.DispatchRule.SipDispatchRuleId != "" {
		return errors.New("rule id must not be set")
	}
	return p.DispatchRule.Validate()
}

func (p *UpdateSIPDispatchRuleRequest) Validate() error {
	if p.SipDispatchRuleId == "" {
		return errors.New("rule id must be set")
	}
	if p.Action == nil {
		return errors.New("missing or unsupported update action")
	}
	switch a := p.Action.(type) {
	default:
		return nil
	case *UpdateSIPDispatchRuleRequest_Replace:
		info := a.Replace
		if info == nil {
			return errors.New("missing dispatch rule")
		}
		if info.SipDispatchRuleId != "" && info.SipDispatchRuleId != p.SipDispatchRuleId {
			return errors.New("rule id in the info must be empty or match the id in the update")
		}
		return info.Validate()
	case *UpdateSIPDispatchRuleRequest_Update:
		diff := a.Update
		if diff == nil {
			return errors.New("missing dispatch rule update")
		}
		return diff.Validate()
	}
}

func (p *SIPDispatchRuleInfo) Validate() error {
	if p.Rule == nil {
		return errors.New("missing rule")
	}
	if err := p.Media.Validate(); err != nil {
		return err
	}
	if p.AgentSplit != nil {
		if err := p.AgentSplit.Validate(); err != nil {
			return err
		}
		// The split selects the agent for each call. A second agent list makes the result unclear.
		if len(p.RoomConfig.GetAgents()) != 0 {
			return errors.New("agent split cannot be set together with agents in room config")
		}
	}
	return nil
}

// maxSIPAgentSplitTargets is the largest number of targets in one SIPAgentSplit.
const maxSIPAgentSplitTargets = 10

func (p *SIPAgentSplit) Validate() error {
	if p == nil {
		return nil
	}
	if len(p.Targets) == 0 {
		return errors.New("agent split must have at least one target")
	}
	if len(p.Targets) > maxSIPAgentSplitTargets {
		return fmt.Errorf("agent split must have at most %d targets", maxSIPAgentSplitTargets)
	}
	for i, t := range p.Targets {
		// A target without an agent name is not dispatched when the project requires explicit dispatch.
		if t.GetAgent().GetAgentName() == "" {
			return fmt.Errorf("agent split target %d: missing agent name", i)
		}
	}
	// A weight of zero is valid: it stops the calls to a target without removing it.
	// But at least one target must be able to get calls.
	if p.totalWeight() == 0 {
		return errors.New("agent split must have at least one target with a positive weight")
	}
	return nil
}

// RoomConfigForCall returns the room config for one call.
// If the rule has an agent split, the result has exactly one agent: a target selected at random by weight.
// The rule itself is not changed.
func (p *SIPDispatchRuleInfo) RoomConfigForCall() *RoomConfiguration {
	conf := p.GetRoomConfig()
	split := p.GetAgentSplit()
	total := split.totalWeight()
	if total == 0 {
		return conf
	}
	target := split.targetAt(rand.Uint64N(total))
	conf = proto.CloneOf(conf)
	if conf == nil {
		conf = &RoomConfiguration{}
	}
	conf.Agents = []*RoomAgentDispatch{proto.CloneOf(target.GetAgent())}
	return conf
}

func (p *SIPAgentSplit) totalWeight() uint64 {
	var total uint64
	for _, t := range p.GetTargets() {
		total += uint64(t.GetWeight())
	}
	return total
}

// targetAt returns the target that owns position n.
// Each target owns a range of positions as large as its weight, in list order.
// n must be less than the total weight.
func (p *SIPAgentSplit) targetAt(n uint64) *SIPAgentSplitTarget {
	for _, t := range p.GetTargets() {
		w := uint64(t.GetWeight())
		if n < w {
			return t
		}
		n -= w
	}
	return nil
}

func (p *SIPDispatchRuleUpdate) Validate() error {
	if err := p.TrunkIds.Validate(); err != nil {
		return err
	}
	if err := p.Media.Validate(); err != nil {
		return err
	}
	return nil
}

func (p *SIPDispatchRuleUpdate) Apply(info *SIPDispatchRuleInfo) error {
	if err := p.Validate(); err != nil {
		return err
	}
	applyListUpdate(&info.TrunkIds, p.TrunkIds)
	applyUpdatePtr(&info.Rule, p.Rule)
	applyUpdate(&info.Name, p.Name)
	applyUpdate(&info.Metadata, p.Metadata)
	applyMapDiff(&info.Attributes, p.Attributes)
	updateMediaConfig(info, &info.Media, &info.MediaEncryption, p.Media, p.MediaEncryption)
	info.Upgrade()
	return info.Validate()
}

type UpdateSIPDispatchRuleRequestAction interface {
	isUpdateSIPDispatchRuleRequest_Action
	Apply(info *SIPDispatchRuleInfo) (*SIPDispatchRuleInfo, error)
}

var (
	_ UpdateSIPDispatchRuleRequestAction = (*UpdateSIPDispatchRuleRequest_Replace)(nil)
	_ UpdateSIPDispatchRuleRequestAction = (*UpdateSIPDispatchRuleRequest_Update)(nil)
)

func (p *UpdateSIPDispatchRuleRequest_Replace) Apply(info *SIPDispatchRuleInfo) (*SIPDispatchRuleInfo, error) {
	val := proto.CloneOf(p.Replace)
	if val == nil {
		return nil, errors.New("missing dispatch rule")
	}
	if info.SipDispatchRuleId != "" {
		val.SipDispatchRuleId = info.SipDispatchRuleId
	}
	if err := val.Validate(); err != nil {
		return nil, err
	}
	return val, nil
}

func (p *UpdateSIPDispatchRuleRequest_Update) Apply(info *SIPDispatchRuleInfo) (*SIPDispatchRuleInfo, error) {
	diff := p.Update
	if diff == nil {
		return nil, errors.New("missing dispatch rule update")
	}
	val := proto.CloneOf(info)
	if err := diff.Apply(val); err != nil {
		return nil, err
	}
	return val, nil
}

func (p *CreateSIPParticipantRequest) Validate() error {
	return p.ValidateResult().Error()
}

func (p *CreateSIPParticipantRequest) ValidateResult() ValidationResult {
	if p.SipTrunkId == "" && p.Trunk == nil && p.SipNumber == "" {
		return ValidationFailure(errors.New("missing sip trunk id and sip number"))
	}
	if p.Trunk != nil {
		if err := p.Trunk.Validate(); err != nil {
			return ValidationFailure(err)
		}
	}
	if p.SipCallTo == "" {
		return ValidationFailure(errors.New("missing sip callee number"))
	} else if strings.Contains(p.SipCallTo, "@") {
		return ValidationFailure(errors.New("SipCallTo should be a phone number or SIP user, not a full SIP URI"))
	}
	if p.ToUserOverride != "" {
		if strings.Contains(p.ToUserOverride, "@") {
			return ValidationFailure(errors.New("ToUserOverride should be a phone number or SIP user, not a full SIP URI"))
		}
		if err := tokenCharacters.Validate(p.ToUserOverride); err != nil {
			return ValidationFailure(fmt.Errorf("ToUserOverride contains invalid characters: %w", err))
		}
	}
	if p.RoomName == "" {
		return ValidationFailure(errors.New("missing room name"))
	}

	// Validate display_name if provided
	if p.DisplayName != nil {
		if len(*p.DisplayName) > 128 {
			return ValidationFailure(errors.New("DisplayName too long (max 128 characters)"))
		}
		if _, err := strconv.Unquote("\"" + *p.DisplayName + "\""); err != nil {
			return ValidationFailure(fmt.Errorf("DisplayName must be a valid quoted string: %w", err))
		}
	}
	// Validate destination if provided
	if err := p.Destination.Validate(); err != nil {
		return ValidationFailure(err)
	}
	result := validateHeaders(p.Headers)
	if !result.OK() {
		return result
	}
	if err := p.Media.Validate(); err != nil {
		return result.WithError(err)
	}
	return result
}

func (d *Destination) Validate() error {
	if d == nil {
		return nil
	}

	// Rule 1: If city is specified, country must be specified
	if d.City != "" && d.Country == "" && d.Region == "" {
		return errors.New("if city is specified, country or region must also be specified")
	}

	// Rule 2: If country is specified, it must be a valid ISO 3166-1 alpha-2 code (2-letter only)
	if d.Country != "" {
		// First check: must be exactly 2 characters
		if len(d.Country) != 2 {
			return errors.New("country must be a valid ISO 3166-1 alpha-2 code (2-letter like 'US', 'IN', 'UK')")
		}

		// Use golang.org/x/text/language to validate 2-letter country codes
		region, err := language.ParseRegion(d.Country)
		if err != nil {
			return errors.New("country must be a valid ISO 3166-1 alpha-2 code (2-letter like 'US', 'IN', 'UK')")
		}

		// Check if the parsed region is actually a valid country
		// This is the most direct way to validate - region.IsCountry() returns true
		// only for actual valid countries, false for invalid codes like "XX"
		if !region.IsCountry() {
			return errors.New("country must be a valid ISO 3166-1 alpha-2 code (2-letter like 'US', 'IN', 'UK')")
		}

		// Additional check: ensure the parsed region matches our input
		// This prevents auto corrections by the library
		if region.String() != d.Country {
			return errors.New("country must be a valid ISO 3166-1 alpha-2 code (2-letter like 'US', 'IN', 'UK')")
		}
	}

	return nil
}

func (p *TransferSIPParticipantRequest) Validate() error {
	return p.ValidateResult().Error()
}

func (p *TransferSIPParticipantRequest) ValidateResult() ValidationResult {
	if p.RoomName == "" {
		return ValidationFailure(errors.New("missing room name"))
	}
	if p.ParticipantIdentity == "" {
		return ValidationFailure(errors.New("missing participant identity"))
	}
	if p.TransferTo == "" {
		return ValidationFailure(errors.New("missing transfer to"))
	}

	// Validate TransferTo URI format and ensure RFC compliance
	var innerURI string
	if strings.HasPrefix(p.TransferTo, "<") && strings.HasSuffix(p.TransferTo, ">") {
		// Extract inner URI for validation
		innerURI = p.TransferTo[1 : len(p.TransferTo)-1]
	} else {
		innerURI = p.TransferTo
	}

	if !strings.HasPrefix(innerURI, "sip:") && !strings.HasPrefix(innerURI, "sips:") && !strings.HasPrefix(innerURI, "tel:") {
		// In theory the Refer-To header can receive the full name-addr.
		// This can make this check inaccurate, but we want to limit to just SIP and TEL URIs.
		return ValidationFailure(errors.New("transfer_to must be a valid SIP(s) or TEL URI (sip:, sips: or tel:)"))
	}

	if strings.HasPrefix(innerURI, "sip:") || strings.HasPrefix(innerURI, "sips:") {
		// addr-spec = sip:...
		// name-addr = [ display-name ] <addr-spec>
		// Both name-addr and addr-spec are allowed in RFC3515 (section-2.1).
		// However, name-addr is more premissive and widely-supported, so we convert.
		p.TransferTo = fmt.Sprintf("<%s>", innerURI)
	} else {
		// tel: URIs are not explicitly allowed in spec, but are generally supported.
		p.TransferTo = innerURI
	}

	return validateHeaders(p.Headers)
}

func filterSlice[T any](arr []T, fnc func(v T) bool) []T {
	var out []T
	for _, v := range arr {
		if fnc(v) {
			out = append(out, v)
		}
	}
	return out
}

func filterIDs[T any, ID comparable](arr []T, ids []ID, get func(v T) ID) []T {
	if len(ids) == 0 {
		return arr
	}
	out := make([]T, len(ids))
	for i, id := range ids {
		j := slices.IndexFunc(arr, func(v T) bool {
			return get(v) == id
		})
		if j >= 0 {
			out[i] = arr[j]
		}
	}
	return out
}

func (p *ListSIPTrunkRequest) Filter(info *SIPTrunkInfo) bool {
	if info == nil {
		return true // for FilterSlice to work correctly with missing IDs
	}
	return true
}

func (p *ListSIPInboundTrunkRequest) Filter(info *SIPInboundTrunkInfo) bool {
	if info == nil {
		return true // for FilterSlice to work correctly with missing IDs
	}
	if len(p.TrunkIds) != 0 && !slices.Contains(p.TrunkIds, info.SipTrunkId) {
		return false
	}
	if len(p.Numbers) != 0 && len(info.Numbers) != 0 {
		ok := false
		for _, num := range info.Numbers {
			if slices.Contains(p.Numbers, num) {
				ok = true
				break
			}
			normalizedNum := NormalizeNumber(num)
			for _, reqNum := range p.Numbers {
				if NormalizeNumber(reqNum) == normalizedNum {
					ok = true
					break
				}
			}
			if ok {
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func (p *ListSIPInboundTrunkRequest) FilterSlice(arr []*SIPInboundTrunkInfo) []*SIPInboundTrunkInfo {
	arr = filterIDs(arr, p.TrunkIds, func(v *SIPInboundTrunkInfo) string {
		return v.SipTrunkId
	})
	return filterSlice(arr, p.Filter)
}

func (p *ListSIPOutboundTrunkRequest) Filter(info *SIPOutboundTrunkInfo) bool {
	if info == nil {
		return true // for FilterSlice to work correctly with missing IDs
	}
	if len(p.TrunkIds) != 0 && !slices.Contains(p.TrunkIds, info.SipTrunkId) {
		return false
	}
	if len(p.Numbers) != 0 && len(info.Numbers) != 0 {
		ok := false
		for _, num := range info.Numbers {
			if slices.Contains(p.Numbers, num) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func (p *ListSIPOutboundTrunkRequest) FilterSlice(arr []*SIPOutboundTrunkInfo) []*SIPOutboundTrunkInfo {
	arr = filterIDs(arr, p.TrunkIds, func(v *SIPOutboundTrunkInfo) string {
		return v.SipTrunkId
	})
	return filterSlice(arr, p.Filter)
}

func (p *ListSIPDispatchRuleRequest) Filter(info *SIPDispatchRuleInfo) bool {
	if info == nil {
		return true // for FilterSlice to work correctly with missing IDs
	}
	if len(p.DispatchRuleIds) != 0 && !slices.Contains(p.DispatchRuleIds, info.SipDispatchRuleId) {
		return false
	}
	if len(p.TrunkIds) != 0 && len(info.TrunkIds) != 0 {
		ok := false
		for _, id := range info.TrunkIds {
			if slices.Contains(p.TrunkIds, id) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func (p *ListSIPDispatchRuleRequest) FilterSlice(arr []*SIPDispatchRuleInfo) []*SIPDispatchRuleInfo {
	arr = filterIDs(arr, p.DispatchRuleIds, func(v *SIPDispatchRuleInfo) string {
		return v.SipDispatchRuleId
	})
	return filterSlice(arr, p.Filter)
}

// NormalizeNumber normalizes a phone number by removing formatting characters and ensuring it starts with a "+".
// If the input is empty, it returns an empty string.
// If the input doesn't match the expected number pattern, it returns the original input unchanged.
func NormalizeNumber(num string) string {
	if num == "" {
		return ""
	}
	if !reNumber.MatchString(num) {
		return num
	}
	num = reNumberRepl.Replace(num)
	if !strings.HasPrefix(num, "+") {
		return "+" + num
	}
	return num
}

var (
	reNumber     = regexp.MustCompile(`^\+?[\d\- ()]+$`)
	reNumberRepl = strings.NewReplacer(
		" ", "",
		"-", "",
		"(", "",
		")", "",
	)
)

func (p *SIPCodec) Validate() error {
	if p.Name == "" {
		return errors.New("missing codec name")
	}
	if strings.ContainsAny(p.Name, " \t\n\r") {
		return errors.New("invalid codec name")
	}
	if strings.Contains(p.Name, "/") {
		return errors.New("codec name must not contain '/'")
	}
	return nil
}

func (p *SIPInboundTrunkInfo) Upgrade() {
	if p == nil {
		return
	}
	p.Media = p.Media.UpgradeWith(p.MediaEncryption)
}

func (p *SIPOutboundTrunkInfo) Upgrade() {
	if p == nil {
		return
	}
	p.Media = p.Media.UpgradeWith(p.MediaEncryption)
}

func (p *SIPDispatchRuleInfo) Upgrade() {
	if p == nil {
		return
	}
	p.Media = p.Media.UpgradeWith(p.MediaEncryption)
}

func (p *CreateSIPParticipantRequest) Upgrade() {
	if p == nil {
		return
	}
	p.Media = p.Media.UpgradeWith(p.MediaEncryption)
	p.Dialtone = UpgradeSIPDialtone(p.Dialtone, p.PlayRingtone || p.PlayDialtone)
}

func (p *TransferSIPParticipantRequest) Upgrade() {
	if p == nil {
		return
	}
	p.Dialtone = UpgradeSIPDialtone(p.Dialtone, p.PlayDialtone)
}

// UpgradeSIPDialtone maps the deprecated play_dialtone flag to SIP_DIALTONE_ETSI when dialtone is unset.
func UpgradeSIPDialtone(tone SIPDialtone, playDialtone bool) SIPDialtone {
	if tone == SIPDialtone_SIP_DIALTONE_DISABLED && playDialtone {
		return SIPDialtone_SIP_DIALTONE_ETSI
	}
	return tone
}

func (p *SIPMediaEncryption) Deref() SIPMediaEncryption {
	if p == nil {
		return SIPMediaEncryption_SIP_MEDIA_ENCRYPT_DISABLE
	}
	return *p
}

func (p *SIPMediaConfig) Validate() error {
	if p == nil { // When optional, p can be nil
		return nil
	}
	for _, c := range p.Codecs {
		if err := c.Validate(); err != nil {
			return err
		}
	}
	if p.MediaTimeout != nil {
		dur := p.MediaTimeout.AsDuration()
		if dur < 0 {
			return errors.New("media_timeout must not be negative")
		}
		// Zero means use default
		if dur > MaxSIPMediaTimeout {
			return fmt.Errorf("media_timeout must not exceed %v", MaxSIPMediaTimeout)
		}
	}
	return nil
}

func (p *SIPMediaConfig) UpgradeWith(enc SIPMediaEncryption) *SIPMediaConfig {
	if p == nil {
		p = new(SIPMediaConfig)
	}
	// Ignore DISABLE as it's a zero value which means "unset".
	if p.Encryption == nil && enc != SIPMediaEncryption_SIP_MEDIA_ENCRYPT_DISABLE {
		p.Encryption = &enc
	}
	return p
}

func (p *SIPMediaConfig) Merge(p2 *SIPMediaConfig) *SIPMediaConfig {
	if p == nil {
		return p2
	}
	if p2 == nil {
		return p
	}
	r := proto.CloneOf(p2)
	r.Encryption = p.Encryption.Merge(p2.Encryption)
	if p2.MediaTimeout == nil {
		r.MediaTimeout = p.MediaTimeout
	}
	if len(p2.Codecs) == 0 {
		r.OnlyListedCodecs = p.OnlyListedCodecs
		r.Codecs = p.Codecs
	}
	return r
}

func updateMediaConfig(
	info interface{ Upgrade() },
	dstMedia **SIPMediaConfig, dstEnc *SIPMediaEncryption,
	media *SIPMediaConfig, enc *SIPMediaEncryption,
) {
	applyUpdatePtr(dstMedia, media) // TODO: Consider applying partial updates
	applyUpdate(dstEnc, enc)
	info.Upgrade()
	// downgrade to a legacy field
	if m := *dstMedia; m != nil {
		*dstEnc = m.Encryption.Deref()
	}
}

func (p *SIPMediaEncryption) Merge(p2 *SIPMediaEncryption) *SIPMediaEncryption {
	if p == nil {
		return p2
	}
	if p2 == nil {
		return p
	}
	v := *p
	v = v.MergeValue(*p2)
	return &v
}

func (p SIPMediaEncryption) MergeValue(p2 SIPMediaEncryption) SIPMediaEncryption {
	if p == p2 {
		return p2
	}
	if p2 == SIPMediaEncryption_SIP_MEDIA_ENCRYPT_DISABLE {
		return p
	}
	return p2
}
