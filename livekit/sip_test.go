package livekit

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/livekit/protocol/utils/prototest"
	"github.com/livekit/protocol/utils/xtwirp"
	"github.com/livekit/psrpc"
)

func TestSIPTrunkAs(t *testing.T) {
	t.Run("inbound", func(t *testing.T) {
		in := &SIPInboundTrunkInfo{
			SipTrunkId:       "id",
			Name:             "name",
			Metadata:         "{}",
			Numbers:          []string{"+1"},
			AllowedAddresses: []string{"sip.com"},
			AllowedNumbers:   []string{"+2", "+3"},
			AuthUsername:     "user",
			AuthPassword:     "pass",
		}
		got := in.AsTrunkInfo().AsInbound()
		require.Equal(t, in, got)
	})
	t.Run("outbound", func(t *testing.T) {
		out := &SIPOutboundTrunkInfo{
			SipTrunkId:   "id",
			Name:         "name",
			Metadata:     "{}",
			Address:      "sip.com",
			Transport:    1,
			Numbers:      []string{"+1"},
			AuthUsername: "user",
			AuthPassword: "pass",
		}
		got := out.AsTrunkInfo().AsOutbound()
		require.Equal(t, out, got)
	})
}

func TestSIPValidate(t *testing.T) {
	type validateable interface {
		Validate() error
	}
	type resultValidateable interface {
		ValidateResult() ValidationResult
	}
	type validateTestCase struct {
		name         string
		req          validateable
		exp          bool
		wantSoftErrs bool
	}

	cases := map[string][]validateTestCase{
		"SIPInboundTrunkInfo": {
			{
				name: "inbound empty",
				req:  &SIPInboundTrunkInfo{},
				exp:  false,
			},
			{
				name: "inbound numbers",
				req: &SIPInboundTrunkInfo{
					Numbers: []string{"+1111"},
				},
				exp: true,
			},
			{
				name: "inbound ips",
				req: &SIPInboundTrunkInfo{
					AllowedAddresses: []string{"1.1.1.1"},
				},
				exp: true,
			},
			{
				name: "inbound auth",
				req: &SIPInboundTrunkInfo{
					AuthUsername: "user",
					AuthPassword: "pass",
				},
				exp: true,
			},
			{
				name: "inbound x-header",
				req: &SIPInboundTrunkInfo{
					Numbers: []string{"+1111"},
					HeadersToAttributes: map[string]string{
						"X-Test": "test",
					},
				},
				exp: true,
			},
			{
				name: "inbound other header",
				req: &SIPInboundTrunkInfo{
					Numbers: []string{"+1111"},
					HeadersToAttributes: map[string]string{
						"From": "from",
					},
				},
				exp: true,
			},
			{
				name: "inbound invalid header",
				req: &SIPInboundTrunkInfo{
					Numbers: []string{"+1111"},
					HeadersToAttributes: map[string]string{
						"From ": "from",
					},
				},
				exp: false,
			},
			{
				name: "inbound invalid header value",
				req: &SIPInboundTrunkInfo{
					Numbers: []string{"+1111"},
					Headers: map[string]string{
						"Referred-By": "<sip:u7@example.com", // missing closing bracket
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
			{
				name: "inbound ringing timeout status",
				req: &SIPInboundTrunkInfo{
					Numbers:              []string{"+1111"},
					RingingTimeoutStatus: SIPStatusCode_SIP_STATUS_TEMPORARILY_UNAVAILABLE,
				},
				exp: true,
			},
			{
				name: "inbound ringing timeout status 2xx",
				req: &SIPInboundTrunkInfo{
					Numbers:              []string{"+1111"},
					RingingTimeoutStatus: SIPStatusCode_SIP_STATUS_OK,
				},
				exp: false,
			},
			{
				name: "inbound ringing timeout status out of range",
				req: &SIPInboundTrunkInfo{
					Numbers:              []string{"+1111"},
					RingingTimeoutStatus: SIPStatusCode(700),
				},
				exp: false,
			},
		},
		"SIPOutboundTrunkInfo": {
			{
				name: "outbound empty",
				req:  &SIPOutboundTrunkInfo{},
				exp:  false,
			},
			{
				name: "outbound no numbers",
				req: &SIPOutboundTrunkInfo{
					Address: "sip.example.com",
				},
				exp: false,
			},
			{
				name: "outbound with numbers",
				req: &SIPOutboundTrunkInfo{
					Address: "sip.example.com",
					Numbers: []string{"+2222"},
				},
				exp: true,
			},
			{
				name: "outbound with user",
				req: &SIPOutboundTrunkInfo{
					Address: "user@sip.example.com",
					Numbers: []string{"+2222"},
				},
				exp: false,
			},
			{
				name: "outbound with transport",
				req: &SIPOutboundTrunkInfo{
					Address: "sip.example.com;transport=tcp",
					Numbers: []string{"+2222"},
				},
				exp: false,
			},
			{
				name: "outbound with schema",
				req: &SIPOutboundTrunkInfo{
					Address: "sip:example.com",
					Numbers: []string{"+2222"},
				},
				exp: false,
			},
			{
				name: "outbound with schema (tls)",
				req: &SIPOutboundTrunkInfo{
					Address: "sips:example.com",
					Numbers: []string{"+2222"},
				},
				exp: false,
			},
			{
				name: "outbound x-header",
				req: &SIPOutboundTrunkInfo{
					Address: "sip.example.com",
					Numbers: []string{"+2222"},
					HeadersToAttributes: map[string]string{
						"X-Test": "test",
					},
				},
				exp: true,
			},
			{
				name: "outbound other header",
				req: &SIPOutboundTrunkInfo{
					Address: "sip.example.com",
					Numbers: []string{"+2222"},
					HeadersToAttributes: map[string]string{
						"From": "from",
					},
				},
				exp: true,
			},
			{
				name: "outbound invalid header",
				req: &SIPOutboundTrunkInfo{
					Address: "sip.example.com",
					Numbers: []string{"+2222"},
					HeadersToAttributes: map[string]string{
						"From ": "from",
					},
				},
				exp: false,
			},
			{
				name: "outbound invalid header value",
				req: &SIPOutboundTrunkInfo{
					Address: "sip.example.com",
					Numbers: []string{"+2222"},
					Headers: map[string]string{
						"Referred-By": "<sip:u7@example.com", // missing closing bracket
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
		},
		"SIPMediaConfig": {
			{
				name: "media_timeout_missing",
				req:  &SIPMediaConfig{},
				exp:  true,
			},
			{
				name: "media_timeout_ok",
				req: &SIPMediaConfig{
					MediaTimeout: durationpb.New(5 * time.Minute),
				},
				exp: true,
			},
			{
				name: "media_timeout_negative",
				req: &SIPMediaConfig{
					MediaTimeout: durationpb.New(-1 * time.Minute),
				},
				exp: false,
			},
			{
				name: "media_timeout_zero",
				req: &SIPMediaConfig{
					MediaTimeout: durationpb.New(0 * time.Minute),
				},
				exp: true,
			},
			{
				name: "media_timeout_over_max",
				req: &SIPMediaConfig{
					MediaTimeout: durationpb.New(20 * time.Minute),
				},
				exp: false,
			},
		},
		"CreateSIPDispatchRuleRequest": {
			{
				name: "dispatch_rule_validates_embedded_media_ok",
				req: &CreateSIPDispatchRuleRequest{
					DispatchRule: &SIPDispatchRuleInfo{
						Rule: &SIPDispatchRule{
							Rule: &SIPDispatchRule_DispatchRuleDirect{
								DispatchRuleDirect: &SIPDispatchRuleDirect{RoomName: "r"},
							},
						},
						// Sanity
					},
				},
				exp: true,
			},
			{
				name: "dispatch_rule_validates_embedded_media_timeout_over_max",
				req: &CreateSIPDispatchRuleRequest{
					DispatchRule: &SIPDispatchRuleInfo{
						Rule: &SIPDispatchRule{
							Rule: &SIPDispatchRule_DispatchRuleDirect{
								DispatchRuleDirect: &SIPDispatchRuleDirect{RoomName: "r"},
							},
						},
						// Just here to make sure it links to SIPMediaConfig.Validate()
						Media: &SIPMediaConfig{
							MediaTimeout: durationpb.New(20 * time.Minute),
						},
					},
				},
				exp: false,
			},
		},
		"UpdateSIPDispatchRuleRequest": {
			{
				name: "update_diff_validates_embedded_media_ok",
				req: &UpdateSIPDispatchRuleRequest{
					SipDispatchRuleId: "id",
					Action: &UpdateSIPDispatchRuleRequest_Update{
						Update: &SIPDispatchRuleUpdate{}, // Sanity
					},
				},
				exp: true,
			},
			{
				name: "update_diff_validates_embedded_media_timeout_over_max",
				req: &UpdateSIPDispatchRuleRequest{
					SipDispatchRuleId: "id",
					Action: &UpdateSIPDispatchRuleRequest_Update{
						Update: &SIPDispatchRuleUpdate{
							// Just here to make sure it links to SIPMediaConfig.Validate()
							Media: &SIPMediaConfig{
								MediaTimeout: durationpb.New(20 * time.Minute),
							},
						},
					},
				},
				exp: false,
			},
		},
		"CreateSIPParticipantRequest": {
			{
				name: "participant_validates_embedded_media_ok",
				req: &CreateSIPParticipantRequest{
					SipTrunkId:     "trunk",
					SipCallTo:      "+1000",
					RoomName:       "room",
					ToUserOverride: "+2000",
					// Sanity
				},
				exp: true,
			},
			{
				// Accepted for now, but warns so we can tell who sets it before
				// rejecting. Value is well-formed, so only the deprecation warns.
				name: "participant_deprecated_to_header_warns",
				req: &CreateSIPParticipantRequest{
					SipTrunkId: "trunk",
					SipCallTo:  "+1000",
					RoomName:   "room",
					Headers: map[string]string{
						"To": "<sip:+2000@example.com>",
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
			{
				name: "participant_to_user_override_is_not_a_uri",
				req: &CreateSIPParticipantRequest{
					SipTrunkId:     "trunk",
					SipCallTo:      "+1000",
					RoomName:       "room",
					ToUserOverride: "sip:+2000@example.com",
				},
				exp: false,
			},
			{
				name: "participant_validates_embedded_media_timeout_over_max",
				req: &CreateSIPParticipantRequest{
					SipTrunkId: "trunk",
					SipCallTo:  "+1000",
					RoomName:   "room",
					// Just here to make sure it links to SIPMediaConfig.Validate()
					Media: &SIPMediaConfig{
						MediaTimeout: durationpb.New(20 * time.Minute),
					},
				},
				exp: false,
			},
			{
				name: "invalid_header_value_soft_failure",
				req: &CreateSIPParticipantRequest{
					SipTrunkId: "trunk",
					SipCallTo:  "+1000",
					RoomName:   "room",
					Headers: map[string]string{
						"Referred-By": "<sip:u7@example.com", // missing closing bracket
					},
					// Sanity
				},
				exp:          true,
				wantSoftErrs: true,
			},
		},
		"CreateSIPInboundTrunkRequest": {
			{
				name: "create_inbound_missing_trunk",
				req:  &CreateSIPInboundTrunkRequest{},
				exp:  false,
			},
			{
				name: "create_inbound_trunk_id_set",
				req: &CreateSIPInboundTrunkRequest{
					Trunk: &SIPInboundTrunkInfo{
						SipTrunkId: "id",
						Numbers:    []string{"+1111"},
					},
				},
				exp: false,
			},
			{
				name: "create_inbound_valid",
				req: &CreateSIPInboundTrunkRequest{
					Trunk: &SIPInboundTrunkInfo{
						Numbers: []string{"+1111"},
					},
				},
				exp: true,
			},
			{
				name: "create_inbound_valid_soft_failure",
				req: &CreateSIPInboundTrunkRequest{
					Trunk: &SIPInboundTrunkInfo{
						Numbers: []string{"+1111"},
						Headers: map[string]string{
							"Referred-By": "<sip:u7@example.com", // missing closing bracket
						},
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
		},
		"CreateSIPOutboundTrunkRequest": {
			{
				name: "create_outbound_missing_trunk",
				req:  &CreateSIPOutboundTrunkRequest{},
				exp:  false,
			},
			{
				name: "create_outbound_trunk_id_set",
				req: &CreateSIPOutboundTrunkRequest{
					Trunk: &SIPOutboundTrunkInfo{
						SipTrunkId: "id",
					},
				},
				exp: false,
			},
			{
				name: "create_outbound_valid",
				req: &CreateSIPOutboundTrunkRequest{
					Trunk: &SIPOutboundTrunkInfo{
						Address: "sip.example.com",
						Numbers: []string{"+2222"},
					},
				},
				exp: true,
			},
			{
				name: "create_outbound_valid_soft_failure",
				req: &CreateSIPOutboundTrunkRequest{
					Trunk: &SIPOutboundTrunkInfo{
						Address: "sip.example.com",
						Numbers: []string{"+2222"},
						Headers: map[string]string{
							"Referred-By": "<sip:u7@example.com", // missing closing bracket
						},
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
		},
		"UpdateSIPInboundTrunkRequest": {
			{
				name: "update_inbound_missing_id",
				req:  &UpdateSIPInboundTrunkRequest{},
				exp:  false,
			},
			{
				name: "update_inbound_missing_action",
				req: &UpdateSIPInboundTrunkRequest{
					SipTrunkId: "id",
				},
				exp: false,
			},
			{
				name: "update_inbound_update_ok",
				req: &UpdateSIPInboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPInboundTrunkRequest_Update{
						Update: &SIPInboundTrunkUpdate{},
					},
				},
				exp: true,
			},
			{
				name: "update_inbound_replace_ok",
				req: &UpdateSIPInboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPInboundTrunkRequest_Replace{
						Replace: &SIPInboundTrunkInfo{
							Numbers: []string{"+1111"},
						},
					},
				},
				exp: true,
			},
			{
				name: "update_inbound_replace_ok_soft_failrues",
				req: &UpdateSIPInboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPInboundTrunkRequest_Replace{
						Replace: &SIPInboundTrunkInfo{
							Numbers: []string{"+1111"},
							Headers: map[string]string{
								"Referred-By": "<sip:u7@example.com", // missing closing bracket
							},
						},
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
			{
				name: "update_inbound_replace_id_mismatch",
				req: &UpdateSIPInboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPInboundTrunkRequest_Replace{
						Replace: &SIPInboundTrunkInfo{
							SipTrunkId: "other",
							Numbers:    []string{"+1111"},
						},
					},
				},
				exp: false,
			},
		},
		"UpdateSIPOutboundTrunkRequest": {
			{
				name: "update_outbound_missing id",
				req:  &UpdateSIPOutboundTrunkRequest{},
				exp:  false,
			},
			{
				name: "update_outbound_missing_action",
				req: &UpdateSIPOutboundTrunkRequest{
					SipTrunkId: "id",
				},
				exp: false,
			},
			{
				name: "update_outbound_update_ok",
				req: &UpdateSIPOutboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPOutboundTrunkRequest_Update{
						Update: &SIPOutboundTrunkUpdate{},
					},
				},
				exp: true,
			},
			{
				name: "update_outbound_replace_ok",
				req: &UpdateSIPOutboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPOutboundTrunkRequest_Replace{
						Replace: &SIPOutboundTrunkInfo{
							Address: "sip.example.com",
							Numbers: []string{"+2222"},
						},
					},
				},
				exp: true,
			},
			{
				name: "update_outbound_replace_ok_soft_failures",
				req: &UpdateSIPOutboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPOutboundTrunkRequest_Replace{
						Replace: &SIPOutboundTrunkInfo{
							Address: "sip.example.com",
							Numbers: []string{"+2222"},
							Headers: map[string]string{
								"Referred-By": "<sip:u7@example.com", // missing closing bracket
							},
						},
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
			{
				name: "update_outbound_replace_id_mismatch",
				req: &UpdateSIPOutboundTrunkRequest{
					SipTrunkId: "id",
					Action: &UpdateSIPOutboundTrunkRequest_Replace{
						Replace: &SIPOutboundTrunkInfo{
							SipTrunkId: "other",
							Address:    "sip.example.com",
							Numbers:    []string{"+2222"},
						},
					},
				},
				exp: false,
			},
		},
		"TransferSIPParticipantRequest": {
			{
				name: "transfer_valid",
				req: &TransferSIPParticipantRequest{
					RoomName:            "room1",
					ParticipantIdentity: "participant1",
					TransferTo:          "tel:+15105550100",
				},
				exp: true,
			},
			{
				name: "transfer_valid_soft_failures",
				req: &TransferSIPParticipantRequest{
					RoomName:            "room1",
					ParticipantIdentity: "participant1",
					TransferTo:          "tel:+15105550100",
					Headers: map[string]string{
						"Referred-By": "<sip:u7@example.com", // missing closing bracket
					},
				},
				exp:          true,
				wantSoftErrs: true,
			},
			{
				name: "transfer_missing_room",
				req:  &TransferSIPParticipantRequest{},
				exp:  false,
			},
			{
				name: "transfer_missing_participant",
				req: &TransferSIPParticipantRequest{
					RoomName: "room1",
				},
				exp: false,
			},
			{
				name: "transfer_invalid_uri",
				req: &TransferSIPParticipantRequest{
					RoomName:            "room1",
					ParticipantIdentity: "participant1",
					TransferTo:          "http://example.com",
				},
				exp: false,
			},
		},
	}

	resultValidatableTypes := make(map[string]bool)

	for name, class := range cases {
		t.Run(name, func(t *testing.T) {
			for _, c := range class {
				t.Run(c.name, func(t *testing.T) {
					err := c.req.Validate()
					require.Equal(t, c.exp, err == nil, "error: %v", err)

					if v, ok := c.req.(resultValidateable); ok {
						result := v.ValidateResult()
						require.Equal(t, c.exp, result.Error() == nil, "error: %v", err)
						resultValidatableTypes[fmt.Sprintf("%T", v)] = true

						hasSoftErrs := len(result.SoftErrors()) > 0
						if c.wantSoftErrs {
							require.Equal(t, c.wantSoftErrs, hasSoftErrs, "got zero soft validation errors; want at least one")
						} else {
							require.Equal(t, c.wantSoftErrs, hasSoftErrs, "got at least one soft validation error; want zero; %v", result.SoftErrors())
						}
					}
				})
			}
		})
	}

	wantResultValidateableTypes := map[string]bool{
		"*livekit.CreateSIPInboundTrunkRequest":  true,
		"*livekit.CreateSIPOutboundTrunkRequest": true,
		"*livekit.CreateSIPParticipantRequest":   true,
		"*livekit.SIPInboundTrunkInfo":           true,
		"*livekit.SIPOutboundTrunkInfo":          true,
		"*livekit.TransferSIPParticipantRequest": true,
		"*livekit.UpdateSIPInboundTrunkRequest":  true,
		"*livekit.UpdateSIPOutboundTrunkRequest": true,
	}
	require.Equal(t, wantResultValidateableTypes, resultValidatableTypes)
}

func TestSIPInboundTrunkFilter(t *testing.T) {
	list := []*SIPInboundTrunkInfo{
		0: {SipTrunkId: "A"},
		1: {SipTrunkId: "B", Numbers: []string{"+111", "+222"}},
		2: {SipTrunkId: "C", Numbers: []string{"+333"}},
	}
	cases := []struct {
		name string
		req  *ListSIPInboundTrunkRequest
		exp  []*SIPInboundTrunkInfo
	}{
		{
			name: "all",
			req:  &ListSIPInboundTrunkRequest{},
			exp:  list,
		},
		{
			name: "id",
			req: &ListSIPInboundTrunkRequest{
				TrunkIds: []string{"B"},
			},
			exp: []*SIPInboundTrunkInfo{list[1]},
		},
		{
			name: "ids",
			req: &ListSIPInboundTrunkRequest{
				TrunkIds: []string{"B", "C"},
			},
			exp: []*SIPInboundTrunkInfo{list[1], list[2]},
		},
		{
			name: "ids order",
			req: &ListSIPInboundTrunkRequest{
				TrunkIds: []string{"C", "missing", "B"},
			},
			exp: []*SIPInboundTrunkInfo{list[2], nil, list[1]},
		},
		{
			name: "numbers",
			req: &ListSIPInboundTrunkRequest{
				Numbers: []string{"+222"},
			},
			exp: []*SIPInboundTrunkInfo{list[0], list[1]},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			list := slices.Clone(list)
			got := c.req.FilterSlice(list)
			require.Equal(t, c.exp, got)
		})
	}
}

func TestSIPOutboundTrunkFilter(t *testing.T) {
	list := []*SIPOutboundTrunkInfo{
		0: {SipTrunkId: "A"},
		1: {SipTrunkId: "B", Numbers: []string{"+111", "+222"}},
		2: {SipTrunkId: "C", Numbers: []string{"+333"}},
	}
	cases := []struct {
		name string
		req  *ListSIPOutboundTrunkRequest
		exp  []*SIPOutboundTrunkInfo
	}{
		{
			name: "all",
			req:  &ListSIPOutboundTrunkRequest{},
			exp:  list,
		},
		{
			name: "id",
			req: &ListSIPOutboundTrunkRequest{
				TrunkIds: []string{"B"},
			},
			exp: []*SIPOutboundTrunkInfo{list[1]},
		},
		{
			name: "ids",
			req: &ListSIPOutboundTrunkRequest{
				TrunkIds: []string{"B", "C"},
			},
			exp: []*SIPOutboundTrunkInfo{list[1], list[2]},
		},
		{
			name: "ids order",
			req: &ListSIPOutboundTrunkRequest{
				TrunkIds: []string{"C", "missing", "B"},
			},
			exp: []*SIPOutboundTrunkInfo{list[2], nil, list[1]},
		},
		{
			name: "numbers",
			req: &ListSIPOutboundTrunkRequest{
				Numbers: []string{"+222"},
			},
			exp: []*SIPOutboundTrunkInfo{list[0], list[1]},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			list := slices.Clone(list)
			got := c.req.FilterSlice(list)
			require.Equal(t, c.exp, got)
		})
	}
}

func TestSIPDispatchRuleFilter(t *testing.T) {
	list := []*SIPDispatchRuleInfo{
		0: {SipDispatchRuleId: "A"},
		1: {SipDispatchRuleId: "B", TrunkIds: []string{"T1", "T2"}},
		2: {SipDispatchRuleId: "C", TrunkIds: []string{"T3"}},
	}
	cases := []struct {
		name string
		req  *ListSIPDispatchRuleRequest
		exp  []*SIPDispatchRuleInfo
	}{
		{
			name: "all",
			req:  &ListSIPDispatchRuleRequest{},
			exp:  list,
		},
		{
			name: "id",
			req: &ListSIPDispatchRuleRequest{
				DispatchRuleIds: []string{"B"},
			},
			exp: []*SIPDispatchRuleInfo{list[1]},
		},
		{
			name: "ids",
			req: &ListSIPDispatchRuleRequest{
				DispatchRuleIds: []string{"B", "C"},
			},
			exp: []*SIPDispatchRuleInfo{list[1], list[2]},
		},
		{
			name: "ids order",
			req: &ListSIPDispatchRuleRequest{
				DispatchRuleIds: []string{"C", "missing", "B"},
			},
			exp: []*SIPDispatchRuleInfo{list[2], nil, list[1]},
		},
		{
			name: "numbers",
			req: &ListSIPDispatchRuleRequest{
				TrunkIds: []string{"T2"},
			},
			exp: []*SIPDispatchRuleInfo{list[0], list[1]},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			list := slices.Clone(list)
			got := c.req.FilterSlice(list)
			require.Equal(t, c.exp, got)
		})
	}
}

func TestTransferSIPParticipantRequestValidate(t *testing.T) {
	cases := []struct {
		name        string
		req         *TransferSIPParticipantRequest
		expectError bool
		expectedURI string // Expected TransferTo after validation
	}{
		{
			name: "valid sip URI without brackets",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "sip:+15105550100@sip.telnyx.com",
			},
			expectError: false,
			expectedURI: "<sip:+15105550100@sip.telnyx.com>",
		},
		{
			name: "valid sips URI without brackets",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "sips:+15105550100@sip.telnyx.com",
			},
			expectError: false,
			expectedURI: "<sips:+15105550100@sip.telnyx.com>",
		},
		{
			name: "valid tel URI without brackets",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "tel:+15105550100",
			},
			expectError: false,
			expectedURI: "tel:+15105550100",
		},
		{
			name: "valid sip URI with brackets",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "<sip:+15105550100@sip.telnyx.com>",
			},
			expectError: false,
			expectedURI: "<sip:+15105550100@sip.telnyx.com>",
		},
		{
			name: "valid sips URI with brackets",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "<sips:+15105550100@sip.telnyx.com>",
			},
			expectError: false,
			expectedURI: "<sips:+15105550100@sip.telnyx.com>",
		},
		{
			name: "valid tel URI with brackets",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "<tel:+15105550100>",
			},
			expectError: false,
			expectedURI: "tel:+15105550100",
		},
		{
			name: "invalid URI - http",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "http://example.com",
			},
			expectError: true,
		},
		{
			name: "invalid URI - mailto",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "mailto:test@example.com",
			},
			expectError: true,
		},
		{
			name: "invalid URI - plain text",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "just-a-phone-number",
			},
			expectError: true,
		},
		{
			name: "invalid URI - empty",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "",
			},
			expectError: true,
		},
		{
			name: "missing room name",
			req: &TransferSIPParticipantRequest{
				RoomName:            "",
				ParticipantIdentity: "participant1",
				TransferTo:          "sip:+15105550100@sip.telnyx.com",
			},
			expectError: true,
		},
		{
			name: "missing participant identity",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "",
				TransferTo:          "sip:+15105550100@sip.telnyx.com",
			},
			expectError: true,
		},
		{
			name: "invalid URI with brackets - http",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "<http://example.com>",
			},
			expectError: true,
		},
		{
			name: "complex sip URI with transport",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "sip:+15105550100@my-livekit-demo.pstn.twilio.com;transport=tcp",
			},
			expectError: false,
			expectedURI: "<sip:+15105550100@my-livekit-demo.pstn.twilio.com;transport=tcp>",
		},
		{
			name: "sip URI with user and parameters",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "sip:+15053128762@testdomain.com,123",
			},
			expectError: false,
			expectedURI: "<sip:+15053128762@testdomain.com,123>",
		},
		{
			name: "sip URI with multiple parameters",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "sip:user@example.com;transport=tcp;lr;ttl=60",
			},
			expectError: false,
			expectedURI: "<sip:user@example.com;transport=tcp;lr;ttl=60>",
		},
		{
			name: "sip URI with port",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "sip:+1234567890@example.com:5060",
			},
			expectError: false,
			expectedURI: "<sip:+1234567890@example.com:5060>",
		},
		{
			name: "tel URI with extension",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "tel:+1234567890;ext=123",
			},
			expectError: false,
			expectedURI: "tel:+1234567890;ext=123",
		},
		{
			name: "tel URI with parameters",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "tel:+1234567890;phone-context=example.com",
			},
			expectError: false,
			expectedURI: "tel:+1234567890;phone-context=example.com",
		},
		{
			name: "sip URI with headers",
			req: &TransferSIPParticipantRequest{
				RoomName:            "room1",
				ParticipantIdentity: "participant1",
				TransferTo:          "sip:user@example.com?subject=test&priority=urgent",
			},
			expectError: false,
			expectedURI: "<sip:user@example.com?subject=test&priority=urgent>",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.req.Validate()
			if c.expectError {
				require.Error(t, err, "Expected validation to fail")
			} else {
				require.NoError(t, err, "Expected validation to pass")
				require.Equal(t, c.expectedURI, c.req.TransferTo, "TransferTo should be RFC-compliant after validation")
			}
		})
	}
}

func TestGRPCStatus(t *testing.T) {
	e := &SIPStatus{Code: SIPStatusCode_SIP_STATUS_BUSY_HERE}
	st, ok := status.FromError(e)
	require.True(t, ok)
	require.Equal(t, codes.FailedPrecondition, st.Code())
	require.Equal(t, "sip status 486: BUSY_HERE", st.Message())
	details := st.Details()
	require.Len(t, details, 1)
	e2, ok := details[0].(*SIPStatus)
	require.True(t, ok)
	require.True(t, proto.Equal(e, e2))
}

func TestInboundTrunkUpdate(t *testing.T) {
	update := func(r *SIPInboundTrunkInfo, u *SIPInboundTrunkUpdate) *SIPInboundTrunkInfo {
		upd := &UpdateSIPInboundTrunkRequest{
			Action: &UpdateSIPInboundTrunkRequest_Update{
				Update: u,
			},
		}
		out, err := upd.Action.(UpdateSIPInboundTrunkRequestAction).Apply(r)
		require.NoError(t, err)
		require.True(t, r != out)
		return out
	}
	r := &SIPInboundTrunkInfo{
		Name:     "Test",
		Numbers:  []string{"T1", "T2"},
		Metadata: "test",
	}
	out := update(r, &SIPInboundTrunkUpdate{
		Name: new("Test2"),
		Numbers: &ListUpdate{
			Set: []string{"T3"},
		},
	})
	prototest.Equals(t, &SIPInboundTrunkInfo{
		Name:     "Test2",
		Numbers:  []string{"T3"},
		Metadata: "test",
		Media:    &SIPMediaConfig{},
	}, out)

	// Update of legacy MediaEncryption propagates to a new SIPMediaConfig.
	out = update(out, &SIPInboundTrunkUpdate{
		MediaEncryption: new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
	})
	prototest.Equals(t, &SIPInboundTrunkInfo{
		Name:            "Test2",
		Numbers:         []string{"T3"},
		Metadata:        "test",
		MediaEncryption: SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE,
		Media: &SIPMediaConfig{
			Encryption: new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
		},
	}, out)

	// Update of a new SIPMediaConfig downgrades to legacy MediaEncryption.
	out = update(out, &SIPInboundTrunkUpdate{
		Media: &SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		},
	})
	prototest.Equals(t, &SIPInboundTrunkInfo{
		Name:            "Test2",
		Numbers:         []string{"T3"},
		Metadata:        "test",
		MediaEncryption: SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW,
		Media: &SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		},
	}, out)

	// The default country is set, kept by an update without it, and cleared.
	out = update(out, &SIPInboundTrunkUpdate{DefaultCountry: new("US")})
	require.Equal(t, "US", out.DefaultCountry)
	out = update(out, &SIPInboundTrunkUpdate{Name: new("Test3")})
	require.Equal(t, "US", out.DefaultCountry)
	out = update(out, &SIPInboundTrunkUpdate{DefaultCountry: new("")})
	require.Empty(t, out.DefaultCountry)

	for _, code := range []string{"us", "USA", "1"} {
		_, err := (&UpdateSIPInboundTrunkRequest_Update{
			Update: &SIPInboundTrunkUpdate{DefaultCountry: new(code)},
		}).Apply(r)
		require.Error(t, err, code)

		bad := proto.CloneOf(r)
		bad.DefaultCountry = code
		require.Error(t, bad.Validate(), code)
	}

	r2 := proto.CloneOf(r)
	r2.Numbers = []string{"T4"}
	upd2 := &UpdateSIPInboundTrunkRequest{
		Action: &UpdateSIPInboundTrunkRequest_Replace{
			Replace: r2,
		},
	}

	out, err := upd2.Action.(UpdateSIPInboundTrunkRequestAction).Apply(r)
	require.NoError(t, err)
	require.True(t, r != out)
	require.True(t, r2 != out)
	prototest.Equals(t, r2, out)
}

func TestOutboundTrunkUpdate(t *testing.T) {
	update := func(r *SIPOutboundTrunkInfo, u *SIPOutboundTrunkUpdate) *SIPOutboundTrunkInfo {
		upd := &UpdateSIPOutboundTrunkRequest{
			Action: &UpdateSIPOutboundTrunkRequest_Update{
				Update: u,
			},
		}
		out, err := upd.Action.(UpdateSIPOutboundTrunkRequestAction).Apply(r)
		require.NoError(t, err)
		require.True(t, r != out)
		return out
	}
	r := &SIPOutboundTrunkInfo{
		Name:     "Test",
		Address:  "sip.example.com",
		Numbers:  []string{"T1", "T2"},
		Metadata: "test",
	}

	out := update(r, &SIPOutboundTrunkUpdate{
		Name:    new("Test2"),
		Address: new("sip2.example.com"),
		Numbers: &ListUpdate{
			Set: []string{"T3"},
		},
	})
	prototest.Equals(t, &SIPOutboundTrunkInfo{
		Name:     "Test2",
		Address:  "sip2.example.com",
		Numbers:  []string{"T3"},
		Metadata: "test",
		Media:    &SIPMediaConfig{},
	}, out)

	// Update of legacy MediaEncryption propagates to a new SIPMediaConfig.
	out = update(out, &SIPOutboundTrunkUpdate{
		MediaEncryption: new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
	})
	prototest.Equals(t, &SIPOutboundTrunkInfo{
		Name:            "Test2",
		Address:         "sip2.example.com",
		Numbers:         []string{"T3"},
		Metadata:        "test",
		MediaEncryption: SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE,
		Media: &SIPMediaConfig{
			Encryption: new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
		},
	}, out)

	// Update of a new SIPMediaConfig downgrades to legacy MediaEncryption.
	out = update(out, &SIPOutboundTrunkUpdate{
		Media: &SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		},
	})
	prototest.Equals(t, &SIPOutboundTrunkInfo{
		Name:            "Test2",
		Address:         "sip2.example.com",
		Numbers:         []string{"T3"},
		Metadata:        "test",
		MediaEncryption: SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW,
		Media: &SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		},
	}, out)

	r2 := proto.CloneOf(r)
	r2.Numbers = []string{"T4"}
	upd2 := &UpdateSIPOutboundTrunkRequest{
		Action: &UpdateSIPOutboundTrunkRequest_Replace{
			Replace: r2,
		},
	}

	out, err := upd2.Action.(UpdateSIPOutboundTrunkRequestAction).Apply(r)
	require.NoError(t, err)
	require.True(t, r != out)
	require.True(t, r2 != out)
	prototest.Equals(t, r2, out)
}

func TestDispatchRuleUpdate(t *testing.T) {
	update := func(r *SIPDispatchRuleInfo, u *SIPDispatchRuleUpdate) *SIPDispatchRuleInfo {
		upd := &UpdateSIPDispatchRuleRequest{
			Action: &UpdateSIPDispatchRuleRequest_Update{
				Update: u,
			},
		}
		out, err := upd.Action.(UpdateSIPDispatchRuleRequestAction).Apply(r)
		require.NoError(t, err)
		require.True(t, r != out)
		return out
	}
	r := &SIPDispatchRuleInfo{
		Name:     "Test",
		TrunkIds: []string{"T1", "T2"},
		Rule: &SIPDispatchRule{
			Rule: &SIPDispatchRule_DispatchRuleDirect{
				DispatchRuleDirect: &SIPDispatchRuleDirect{RoomName: "test"},
			},
		},
	}

	out := update(r, &SIPDispatchRuleUpdate{
		Name: new("Test2"),
		TrunkIds: &ListUpdate{
			Set: []string{"T3"},
		},
	})
	prototest.Equals(t, &SIPDispatchRuleInfo{
		Name:     "Test2",
		TrunkIds: []string{"T3"},
		Rule: &SIPDispatchRule{
			Rule: &SIPDispatchRule_DispatchRuleDirect{
				DispatchRuleDirect: &SIPDispatchRuleDirect{RoomName: "test"},
			},
		},
		Media: &SIPMediaConfig{},
	}, out)

	// Update of legacy MediaEncryption propagates to a new SIPMediaConfig.
	out = update(out, &SIPDispatchRuleUpdate{
		MediaEncryption: new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
	})
	prototest.Equals(t, &SIPDispatchRuleInfo{
		Name:     "Test2",
		TrunkIds: []string{"T3"},
		Rule: &SIPDispatchRule{
			Rule: &SIPDispatchRule_DispatchRuleDirect{
				DispatchRuleDirect: &SIPDispatchRuleDirect{RoomName: "test"},
			},
		},
		MediaEncryption: SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE,
		Media: &SIPMediaConfig{
			Encryption: new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
		},
	}, out)

	// Update of a new SIPMediaConfig downgrades to legacy MediaEncryption.
	out = update(out, &SIPDispatchRuleUpdate{
		Media: &SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		},
	})
	prototest.Equals(t, &SIPDispatchRuleInfo{
		Name:     "Test2",
		TrunkIds: []string{"T3"},
		Rule: &SIPDispatchRule{
			Rule: &SIPDispatchRule_DispatchRuleDirect{
				DispatchRuleDirect: &SIPDispatchRuleDirect{RoomName: "test"},
			},
		},
		MediaEncryption: SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW,
		Media: &SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		},
	}, out)

	r2 := proto.CloneOf(r)
	r2.TrunkIds = []string{"T4"}
	upd2 := &UpdateSIPDispatchRuleRequest{
		Action: &UpdateSIPDispatchRuleRequest_Replace{
			Replace: r2,
		},
	}

	out, err := upd2.Action.(UpdateSIPDispatchRuleRequestAction).Apply(r)
	require.NoError(t, err)
	require.True(t, r != out)
	require.True(t, r2 != out)
	require.True(t, proto.Equal(r2, out))
}

func TestDestinationValidation(t *testing.T) {
	tests := []struct {
		name        string
		destination *Destination
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil destination should pass",
			destination: nil,
			expectError: false,
		},
		{
			name:        "empty destination should pass",
			destination: &Destination{},
			expectError: false,
		},
		{
			name: "valid country only",
			destination: &Destination{
				Country: "US",
			},
			expectError: false,
		},
		{
			name: "valid country and city",
			destination: &Destination{
				Country: "US",
				City:    "New York",
			},
			expectError: false,
		},
		{
			name: "valid country and region",
			destination: &Destination{
				Country: "US",
				Region:  "us-east-1",
			},
			expectError: false,
		},
		{
			name: "city without country or region should fail",
			destination: &Destination{
				City: "New York",
			},
			expectError: true,
			errorMsg:    "if city is specified, country or region must also be specified",
		},
		{
			name: "invalid country code - 3 letters",
			destination: &Destination{
				Country: "USA",
			},
			expectError: true,
			errorMsg:    "country must be a valid ISO 3166-1 alpha-2 code",
		},
		{
			name: "invalid country code - 1 letter",
			destination: &Destination{
				Country: "U",
			},
			expectError: true,
			errorMsg:    "country must be a valid ISO 3166-1 alpha-2 code",
		},
		{
			name: "invalid country code - XX (should fail with IsCountry check)",
			destination: &Destination{
				Country: "XX",
			},
			expectError: true,
			errorMsg:    "country must be a valid ISO 3166-1 alpha-2 code",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.destination.Validate()

			if tt.expectError {
				require.Error(t, err)
				if tt.errorMsg != "" {
					require.Contains(t, err.Error(), tt.errorMsg)
				}
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestValidationResultCombine(t *testing.T) {
	type testCase struct {
		name     string
		source   ValidationResult
		other    ValidationResult
		expected ValidationResult
	}

	sourceErr := errors.New("source error")
	otherErr := errors.New("other error")

	testCases := []testCase{
		{
			name:     "empty source and other",
			source:   ValidationResult{},
			other:    ValidationResult{},
			expected: ValidationResult{},
		},
		{
			name:     "empty source",
			source:   ValidationResult{nil, nil},
			other:    ValidationResult{otherErr, nil},
			expected: ValidationResult{otherErr, nil},
		},
		{
			name:     "empty other",
			source:   ValidationResult{sourceErr, nil},
			other:    ValidationResult{},
			expected: ValidationResult{sourceErr, nil},
		},
		{
			name:     "both non-empty",
			source:   ValidationResult{sourceErr, nil},
			other:    ValidationResult{otherErr, nil},
			expected: ValidationResult{errors.Join(errors.Join(sourceErr, otherErr)), nil},
		},
		{
			name:   "soft errors",
			source: ValidationResult{nil, []error{errors.New("soft error 1"), errors.New("soft error 2")}},
			other:  ValidationResult{nil, []error{errors.New("soft error 3"), errors.New("soft error 4")}},
			expected: ValidationResult{nil, []error{
				errors.New("soft error 1"),
				errors.New("soft error 2"),
				errors.New("soft error 3"),
				errors.New("soft error 4"),
			}},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := testCase.source.Combine(testCase.other)
			if testCase.source.Error() != nil {
				require.ErrorContains(t, result.Error(), testCase.source.Error().Error())
			}
			if testCase.other.Error() != nil {
				require.ErrorContains(t, result.Error(), testCase.other.Error().Error())
			}
			require.Equal(t, result.SoftErrors(), testCase.expected.SoftErrors())
		})
	}
}

func errMsgs(errs []error) []string {
	ret := make([]string, 0, len(errs))
	for _, err := range errs {
		ret = append(ret, err.Error())
	}
	return ret
}

func TestValidateHeaders(t *testing.T) {
	type testCase struct {
		name     string
		headers  map[string]string
		expected ValidationResult
	}

	testCases := []testCase{
		{
			name:     "empty headers",
			headers:  map[string]string{},
			expected: ValidationResult{},
		},
		{
			name: "valid header",
			headers: map[string]string{
				"Reffered-By": "<sip:u7@example.com",
			},
			expected: ValidationResult{},
		},
		{
			name: "multiple soft failures",
			headers: map[string]string{
				"P-Asserted-Identity": "<",
				"Referred-By":         "<",
			},
			expected: ValidationResult{softErrs: []error{
				errors.New("header P-Asserted-Identity: value: mismatched angle brackets"),
				errors.New("header Referred-By: value: mismatched angle brackets"),
			}},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result := validateHeaders(testCase.headers)
			if testCase.expected.Error() != nil {
				require.Error(t, result.Error())
			} else {
				require.NoError(t, result.Error())
			}
			require.Equal(t, len(testCase.expected.SoftErrors()), len(result.SoftErrors()), "soft error slice lengths differ; got soft errors: %v", result.SoftErrors())
		})
	}
}

func TestSIPTransferErrorFrom(t *testing.T) {
	sipStatus := &SIPStatus{
		Code:   SIPStatusCode_SIP_STATUS_BUSY_HERE,
		Status: "Busy Here",
	}
	transferErr := &SIPTransferError{
		TransferId: "STR_test",
		Reason:     SIPTransferReason_STR_REJECTED,
		SipStatus:  sipStatus,
	}
	// One detail carries the whole outcome, SIP status included.
	err := psrpc.NewError(psrpc.UpstreamClientError, errors.New("call transfer failed"), transferErr)

	require.True(t, proto.Equal(transferErr, SIPTransferErrorFrom(err)))
	// SIPStatusFrom still finds the status nested inside it.
	require.True(t, proto.Equal(sipStatus, SIPStatusFrom(err)))

	// The same round trip the API boundary performs: psrpc error -> twirp error
	// with the details in metadata -> status with the details back.
	twerr := xtwirp.ToError(err)
	require.Equal(t, "STR_REJECTED", twerr.Meta("sip_transfer_reason"))
	require.Equal(t, "STR_test", twerr.Meta("sip_transfer_id"))
	require.Equal(t, "486", twerr.Meta("sip_status_code"))

	st, ok := xtwirp.StatusFromError(twerr)
	require.True(t, ok)
	require.True(t, proto.Equal(transferErr, SIPTransferErrorFrom(st.Err())))
	require.True(t, proto.Equal(sipStatus, SIPStatusFrom(st.Err())))
}

func TestSIPTransferErrorFromNotFound(t *testing.T) {
	require.Nil(t, SIPTransferErrorFrom(errors.New("plain")))
	require.Nil(t, SIPTransferErrorFrom(psrpc.NewErrorf(psrpc.Internal, "no details")))
}

func TestSIPTransferErrorAsError(t *testing.T) {
	sipStatus := &SIPStatus{Code: SIPStatusCode_SIP_STATUS_BUSY_HERE, Status: "Busy Here"}
	rejected := &SIPTransferError{
		TransferId: "STR_test",
		Reason:     SIPTransferReason_STR_REJECTED,
		SipStatus:  sipStatus,
	}
	timedOut := &SIPTransferError{
		TransferId: "STR_test",
		Reason:     SIPTransferReason_STR_RINGING_TIMEOUT,
	}

	require.EqualError(t, rejected, "sip transfer failed: STR_REJECTED: sip status: 486: Busy Here")
	require.EqualError(t, timedOut, "sip transfer failed: STR_RINGING_TIMEOUT")

	// Unwrap exposes the SIP status to the errors package.
	require.Equal(t, sipStatus, errors.Unwrap(rejected))
	require.NoError(t, errors.Unwrap(timedOut))

	// GRPCStatus takes the code from the SIP status and keeps the reason.
	st := rejected.GRPCStatus()
	require.Equal(t, sipStatus.GRPCStatus().Code(), st.Code())
	require.True(t, proto.Equal(rejected, SIPTransferErrorFrom(st.Err())))

	st2 := timedOut.GRPCStatus()
	require.Equal(t, codes.Unknown, st2.Code())
	require.True(t, proto.Equal(timedOut, SIPTransferErrorFrom(st2.Err())))
}

func TestValidateAllowedAddressEntry(t *testing.T) {
	cases := []struct {
		name  string
		entry string
		valid bool
	}{
		{"ipv4", "192.0.2.10", true},
		{"ipv4 cidr", "192.0.2.0/24", true},
		{"ipv4 cidr host bits set", "192.0.2.10/24", true},
		{"ipv4 single host cidr", "192.0.2.10/32", true},
		{"ipv4 allow all", "0.0.0.0/0", true},
		{"ipv6", "2001:db8::1", true},
		{"ipv6 cidr", "2001:db8::/32", true},
		{"ipv6 allow all", "::/0", true},
		{"ipv6 loopback", "::1", true},

		{"empty", "", false},
		{"hostname", "sip.twilio.com", false},
		{"hostname with port", "sip.twilio.com:5060", false},
		{"ipv4 with port", "192.0.2.10:5060", false},
		{"quoted", `"0.0.0.0/0"`, false},
		{"leading space", " 192.0.2.10", false},
		{"trailing space", "192.0.2.10 ", false},
		{"comma separated", "192.0.2.10,192.0.2.11", false},
		{"ipv4 leading zeros", "192.000.002.010", false},
		{"ipv4 out of range", "192.0.2.256", false},
		{"ipv4 short", "192.0.2", false},
		{"ipv4 range", "192.0.2.10-192.0.2.20", false},
		{"ipv4 prefix too long", "192.0.2.0/33", false},
		{"ipv4 prefix missing", "192.0.2.0/", false},
		{"ipv4 wildcard", "192.0.2.*", false},
		{"ipv6 bracketed", "[2001:db8::1]", false},
		{"ipv6 bracketed cidr", "[2001:db8::]/32", false},
		{"ipv6 zone", "fe80::1%eth0", false},
		{"ipv6 cidr zone", "fe80::%eth0/64", false},
		{"ipv6 prefix too long", "2001:db8::/129", false},
		{"ipv4-mapped ipv6", "::ffff:192.0.2.10", false},
		{"ipv4-mapped ipv6 cidr", "::ffff:192.0.2.0/120", false},
		{"url", "sip://192.0.2.10", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validateAllowedAddressEntry(c.entry)
			if c.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestValidateAllowedAddresses(t *testing.T) {
	require.NoError(t, validateAllowedAddresses(nil))
	require.NoError(t, validateAllowedAddresses([]string{"192.0.2.10", "2001:db8::/32"}))

	err := validateAllowedAddresses([]string{"192.0.2.10", "sip.twilio.com", `"0.0.0.0/0"`})
	require.Error(t, err)
	require.ErrorContains(t, err, `"sip.twilio.com"`)
	require.ErrorContains(t, err, `"\"0.0.0.0/0\""`)
	require.NotContains(t, err.Error(), `"192.0.2.10"`)
}

func TestSIPInboundTrunkAllowedAddressesValidation(t *testing.T) {
	trunk := func(addrs ...string) *SIPInboundTrunkInfo {
		return &SIPInboundTrunkInfo{
			Numbers:          []string{"+15550100"},
			AllowedAddresses: addrs,
		}
	}
	requireInvalidArgument := func(t *testing.T, err error) {
		t.Helper()
		var perr psrpc.Error
		require.ErrorAs(t, err, &perr)
		require.Equal(t, psrpc.InvalidArgument, perr.Code())
	}

	t.Run("trunk", func(t *testing.T) {
		t.Run("valid entries", func(t *testing.T) {
			tr := trunk("192.0.2.10", "192.0.2.0/24", "2001:db8::1", "2001:db8::/32")
			require.NoError(t, tr.Validate())
			require.NoError(t, tr.validateResult(true).Error())
			res := tr.validateResult(true)
			require.True(t, res.OK())
			require.Empty(t, res.SoftErrors())
		})
		t.Run("no entries", func(t *testing.T) {
			require.NoError(t, trunk().validateResult(true).Error())
		})
		t.Run("allowed addresses alone satisfy the security check", func(t *testing.T) {
			require.NoError(t, (&SIPInboundTrunkInfo{AllowedAddresses: []string{"192.0.2.10"}}).validateResult(true).Error())
		})
		t.Run("default: invalid entry is a soft error", func(t *testing.T) {
			tr := trunk("192.0.2.10", "sip.twilio.com")
			require.NoError(t, tr.Validate())
			res := tr.ValidateResult()
			require.True(t, res.OK())
			require.Len(t, res.SoftErrors(), 1)
			require.ErrorContains(t, res.SoftErrors()[0], `"sip.twilio.com"`)
		})
		t.Run("default: valid entries have no soft errors", func(t *testing.T) {
			require.Empty(t, trunk("192.0.2.10").ValidateResult().SoftErrors())
		})
		t.Run("default: other errors still fail and keep the soft error", func(t *testing.T) {
			tr := trunk("sip.twilio.com")
			tr.Headers = map[string]string{"bad header name": "x"}
			res := tr.ValidateResult()
			require.False(t, res.OK())
			require.Len(t, res.SoftErrors(), 1)
		})
		t.Run("addresses: invalid entry is a hard error", func(t *testing.T) {
			tr := trunk("192.0.2.10", "sip.twilio.com")
			err := tr.validateResult(true).Error()
			require.ErrorContains(t, err, `"sip.twilio.com"`)
			requireInvalidArgument(t, err)
			res := tr.validateResult(true)
			require.False(t, res.OK())
			requireInvalidArgument(t, res.Error())
		})
	})

	t.Run("create request", func(t *testing.T) {
		req := &CreateSIPInboundTrunkRequest{Trunk: trunk("sip.twilio.com")}
		require.NoError(t, req.Validate())
		require.Len(t, req.ValidateResult().SoftErrors(), 1)
		err := req.ValidateAddresses()
		require.ErrorContains(t, err, `"sip.twilio.com"`)
		requireInvalidArgument(t, err)
		requireInvalidArgument(t, req.ValidateResultAddresses().Error())
		require.NoError(t, (&CreateSIPInboundTrunkRequest{Trunk: trunk("192.0.2.0/24")}).ValidateAddresses())

		require.Error(t, (&CreateSIPInboundTrunkRequest{}).ValidateAddresses())
		require.Error(t, (&CreateSIPInboundTrunkRequest{Trunk: &SIPInboundTrunkInfo{SipTrunkId: "ST_1", AllowedAddresses: []string{"192.0.2.10"}}}).ValidateAddresses())

		t.Run("valid entries", func(t *testing.T) {
			req := &CreateSIPInboundTrunkRequest{Trunk: trunk("192.0.2.10", "192.0.2.0/24", "2001:db8::1", "2001:db8::/32")}
			require.NoError(t, req.Validate())
			require.Empty(t, req.ValidateResult().SoftErrors())
			require.NoError(t, req.ValidateAddresses())
			res := req.ValidateResultAddresses()
			require.True(t, res.OK())
			require.Empty(t, res.SoftErrors())
		})
	})

	t.Run("update request", func(t *testing.T) {
		replace := func(info *SIPInboundTrunkInfo) *UpdateSIPInboundTrunkRequest {
			return &UpdateSIPInboundTrunkRequest{SipTrunkId: "ST_1", Action: &UpdateSIPInboundTrunkRequest_Replace{Replace: info}}
		}
		update := func(u *SIPInboundTrunkUpdate) *UpdateSIPInboundTrunkRequest {
			return &UpdateSIPInboundTrunkRequest{SipTrunkId: "ST_1", Action: &UpdateSIPInboundTrunkRequest_Update{Update: u}}
		}

		t.Run("replace", func(t *testing.T) {
			req := replace(trunk("sip.twilio.com"))
			require.NoError(t, req.Validate())
			require.Len(t, req.ValidateResult().SoftErrors(), 1)
			requireInvalidArgument(t, req.ValidateAddresses())
			require.NoError(t, replace(trunk("192.0.2.0/24")).ValidateAddresses())
		})
		t.Run("update add", func(t *testing.T) {
			req := update(&SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Add: []string{"sip.twilio.com"}}})
			require.NoError(t, req.Validate())
			requireInvalidArgument(t, req.ValidateAddresses())
		})
		t.Run("update set", func(t *testing.T) {
			req := update(&SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Set: []string{"192.0.2.10", "[2001:db8::1]"}}})
			require.NoError(t, req.Validate())
			requireInvalidArgument(t, req.ValidateAddresses())
		})
		t.Run("update remove is not checked", func(t *testing.T) {
			req := update(&SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Remove: []string{"sip.twilio.com"}}})
			require.NoError(t, req.ValidateAddresses())
		})
		t.Run("update without addresses", func(t *testing.T) {
			name := "renamed"
			require.NoError(t, update(&SIPInboundTrunkUpdate{Name: &name}).ValidateAddresses())
		})
		t.Run("valid entries", func(t *testing.T) {
			valid := []string{"192.0.2.10", "192.0.2.0/24", "2001:db8::1", "2001:db8::/32"}
			for name, req := range map[string]*UpdateSIPInboundTrunkRequest{
				"replace": replace(trunk(valid...)),
				"set":     update(&SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Set: valid}}),
				"add":     update(&SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Add: valid}}),
			} {
				t.Run(name, func(t *testing.T) {
					require.NoError(t, req.Validate())
					require.Empty(t, req.ValidateResult().SoftErrors())
					require.NoError(t, req.ValidateAddresses())
					res := req.ValidateResultAddresses()
					require.True(t, res.OK())
					require.Empty(t, res.SoftErrors())

					val, res := req.Action.(UpdateSIPInboundTrunkRequestAction).ApplyResultAddresses(trunk("192.0.2.10"))
					require.True(t, res.OK())
					require.Empty(t, res.SoftErrors())
					require.Subset(t, val.AllowedAddresses, valid)
				})
			}
		})
	})

	t.Run("replace action", func(t *testing.T) {
		act := &UpdateSIPInboundTrunkRequest_Replace{Replace: trunk("sip.twilio.com")}
		val, err := act.Apply(trunk("192.0.2.10"))
		require.NoError(t, err)
		require.Equal(t, []string{"sip.twilio.com"}, val.AllowedAddresses)

		_, err = act.ApplyAddresses(trunk("192.0.2.10"))
		requireInvalidArgument(t, err)

		_, res := act.ApplyResultAddresses(trunk("192.0.2.10"))
		require.False(t, res.OK())

		val, err = (&UpdateSIPInboundTrunkRequest_Replace{Replace: trunk("192.0.2.0/24")}).ApplyAddresses(trunk("sip.twilio.com"))
		require.NoError(t, err)
		require.Equal(t, []string{"192.0.2.0/24"}, val.AllowedAddresses)
	})

	t.Run("update action", func(t *testing.T) {
		apply := func(t *testing.T, u *SIPInboundTrunkUpdate, tr *SIPInboundTrunkInfo, strict bool) (*SIPInboundTrunkInfo, error) {
			t.Helper()
			act := &UpdateSIPInboundTrunkRequest_Update{Update: u}
			if strict {
				return act.ApplyAddresses(tr)
			}
			return act.Apply(tr)
		}

		t.Run("adding an invalid entry", func(t *testing.T) {
			u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Add: []string{"sip.twilio.com"}}}
			val, err := apply(t, u, trunk("192.0.2.10"), false)
			require.NoError(t, err)
			require.Equal(t, []string{"192.0.2.10", "sip.twilio.com"}, val.AllowedAddresses)

			_, err = apply(t, u, trunk("192.0.2.10"), true)
			requireInvalidArgument(t, err)
		})
		t.Run("setting an invalid list", func(t *testing.T) {
			u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Set: []string{"192.0.2.10", "[2001:db8::1]"}}}
			_, err := apply(t, u, trunk(), false)
			require.NoError(t, err)
			_, err = apply(t, u, trunk(), true)
			requireInvalidArgument(t, err)
		})
		t.Run("adding a valid entry", func(t *testing.T) {
			u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Add: []string{"2001:db8::/32"}}}
			val, err := apply(t, u, trunk("192.0.2.10"), true)
			require.NoError(t, err)
			require.Equal(t, []string{"192.0.2.10", "2001:db8::/32"}, val.AllowedAddresses)
		})
		t.Run("removing a legacy invalid entry", func(t *testing.T) {
			u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Remove: []string{"sip.twilio.com"}}}
			val, err := apply(t, u, trunk("192.0.2.10", "sip.twilio.com"), true)
			require.NoError(t, err)
			require.Equal(t, []string{"192.0.2.10"}, val.AllowedAddresses)
		})
		t.Run("clearing a legacy invalid list", func(t *testing.T) {
			u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Clear: true}}
			val, err := apply(t, u, trunk("sip.twilio.com"), true)
			require.NoError(t, err)
			require.Empty(t, val.AllowedAddresses)
		})

		t.Run("unrelated change on a trunk with a legacy invalid entry", func(t *testing.T) {
			name := "renamed"
			u := &SIPInboundTrunkUpdate{Name: &name}
			val, err := apply(t, u, trunk("sip.twilio.com"), false)
			require.NoError(t, err)
			require.Equal(t, "renamed", val.Name)

			val, err = apply(t, u, trunk("sip.twilio.com"), true)
			require.NoError(t, err)
			require.Equal(t, "renamed", val.Name)
			require.Equal(t, []string{"sip.twilio.com"}, val.AllowedAddresses)

			res := u.ApplyResultAddresses(trunk("sip.twilio.com"))
			require.True(t, res.OK())
			require.Len(t, res.SoftErrors(), 1)
		})
		t.Run("adding a valid entry to a trunk with a legacy invalid entry", func(t *testing.T) {
			u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Add: []string{"192.0.2.10"}}}
			val, err := apply(t, u, trunk("sip.twilio.com"), true)
			require.NoError(t, err)
			require.Equal(t, []string{"sip.twilio.com", "192.0.2.10"}, val.AllowedAddresses)
		})
		t.Run("does not modify the input trunk", func(t *testing.T) {
			tr := trunk("192.0.2.10")
			u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Add: []string{"sip.twilio.com"}}}
			_, err := apply(t, u, tr, true)
			requireInvalidArgument(t, err)
			require.Equal(t, []string{"192.0.2.10"}, tr.AllowedAddresses)
		})
	})

	t.Run("trunk update", func(t *testing.T) {
		u := &SIPInboundTrunkUpdate{AllowedAddresses: &ListUpdate{Add: []string{"sip.twilio.com"}}}
		require.NoError(t, u.Validate())
		requireInvalidArgument(t, u.ValidateAddresses())

		tr := trunk("192.0.2.10")
		require.NoError(t, u.Apply(tr))
		require.Len(t, u.ApplyResult(trunk("192.0.2.10")).SoftErrors(), 1)
		requireInvalidArgument(t, u.ApplyAddresses(trunk("192.0.2.10")))
		require.False(t, u.ApplyResultAddresses(trunk("192.0.2.10")).OK())
	})
}

func TestSIPDispatchRuleAgentSplitValidate(t *testing.T) {
	target := func(name string, weight uint32) *SIPAgentSplitTarget {
		return &SIPAgentSplitTarget{Agent: &RoomAgentDispatch{AgentName: name}, Weight: weight}
	}
	newRule := func(split *SIPAgentSplit, conf *RoomConfiguration) *SIPDispatchRuleInfo {
		return &SIPDispatchRuleInfo{
			Rule: &SIPDispatchRule{Rule: &SIPDispatchRule_DispatchRuleIndividual{
				DispatchRuleIndividual: &SIPDispatchRuleIndividual{RoomPrefix: "call"},
			}},
			RoomConfig: conf,
			AgentSplit: split,
		}
	}
	var tooMany []*SIPAgentSplitTarget
	for i := 0; i <= maxSIPAgentSplitTargets; i++ {
		tooMany = append(tooMany, target(fmt.Sprintf("agent-%d", i), 1))
	}
	cases := []struct {
		name  string
		split *SIPAgentSplit
		conf  *RoomConfiguration
		err   bool
	}{
		{name: "no split"},
		{name: "valid", split: &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("a", 90), target("b", 10)}}},
		{
			name:  "valid with room config",
			split: &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("a", 1)}},
			conf:  &RoomConfiguration{EmptyTimeout: 30},
		},
		{name: "no targets", split: &SIPAgentSplit{}, err: true},
		{name: "too many targets", split: &SIPAgentSplit{Targets: tooMany}, err: true},
		{name: "zero weight", split: &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("a", 1), target("b", 0)}}},
		{name: "all weights zero", split: &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("a", 0), target("b", 0)}}, err: true},
		{name: "no agent", split: &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{{Weight: 1}}}, err: true},
		{name: "no agent name", split: &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("", 1)}}, err: true},
		{
			name:  "agents in room config",
			split: &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("a", 1)}},
			conf:  &RoomConfiguration{Agents: []*RoomAgentDispatch{{AgentName: "c"}}},
			err:   true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			info := newRule(c.split, c.conf)
			err := info.Validate()
			if c.err {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			// Create and replace requests use the same rule validation.
			err = (&CreateSIPDispatchRuleRequest{DispatchRule: info}).Validate()
			if c.err {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSIPAgentSplitTargetAt(t *testing.T) {
	names := func(split *SIPAgentSplit) []string {
		var got []string
		for n := range split.totalWeight() {
			got = append(got, split.targetAt(n).Agent.AgentName)
		}
		return got
	}
	target := func(name string, weight uint32) *SIPAgentSplitTarget {
		return &SIPAgentSplitTarget{Agent: &RoomAgentDispatch{AgentName: name}, Weight: weight}
	}

	t.Run("target ranges follow weights", func(t *testing.T) {
		split := &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("a", 2), target("b", 1), target("c", 3)}}
		require.EqualValues(t, 6, split.totalWeight())
		require.Equal(t, []string{"a", "a", "b", "c", "c", "c"}, names(split))
	})

	t.Run("zero weight gets no calls", func(t *testing.T) {
		split := &SIPAgentSplit{Targets: []*SIPAgentSplitTarget{target("a", 0), target("b", 2), target("c", 0), target("d", 1)}}
		require.EqualValues(t, 3, split.totalWeight())
		require.Equal(t, []string{"b", "b", "d"}, names(split))
	})
}
