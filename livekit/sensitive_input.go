package livekit

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/status"

	"github.com/livekit/protocol/utils/xtwirp"
	"github.com/livekit/psrpc"
)

var (
	_ xtwirp.ErrorMeta = (*SensitiveInputError)(nil)
	_ error            = (*SensitiveInputError)(nil)
)

func NewSensitiveInputError(reason SensitiveInputErrorReason) error {
	code := psrpc.FailedPrecondition
	switch reason {
	case SensitiveInputErrorReason_SIE_CALL_NOT_FOUND, SensitiveInputErrorReason_SIE_INPUT_NOT_FOUND:
		code = psrpc.NotFound
	}
	e := &SensitiveInputError{Reason: reason}
	return psrpc.NewError(code, e, e)
}

func SensitiveInputErrorFrom(err error) *SensitiveInputError {
	if e, ok := errors.AsType[*SensitiveInputError](err); ok {
		return e
	}
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	for _, d := range st.Details() {
		if e, ok := d.(*SensitiveInputError); ok {
			return e
		}
	}
	return nil
}

func (p *SensitiveInputError) Error() string {
	return fmt.Sprintf("sensitive input failed: %s", p.Reason)
}

func (p *SensitiveInputError) TwirpErrorMeta() map[string]string {
	return map[string]string{"sensitive_input_reason": p.Reason.String()}
}
