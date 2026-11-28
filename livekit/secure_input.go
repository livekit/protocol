package livekit

import (
	"errors"
	"fmt"

	"google.golang.org/grpc/status"

	"github.com/livekit/protocol/utils/xtwirp"
	"github.com/livekit/psrpc"
)

var (
	_ xtwirp.ErrorMeta = (*SecureInputError)(nil)
	_ error            = (*SecureInputError)(nil)
)

func NewSecureInputError(reason SecureInputErrorReason) error {
	code := psrpc.FailedPrecondition
	switch reason {
	case SecureInputErrorReason_SECURE_INPUT_ERROR_CALL_NOT_FOUND, SecureInputErrorReason_SECURE_INPUT_ERROR_INPUT_NOT_FOUND:
		code = psrpc.NotFound
	}
	e := &SecureInputError{Reason: reason}
	return psrpc.NewError(code, e, e)
}

func SecureInputErrorFrom(err error) *SecureInputError {
	if e, ok := errors.AsType[*SecureInputError](err); ok {
		return e
	}
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	for _, d := range st.Details() {
		if e, ok := d.(*SecureInputError); ok {
			return e
		}
	}
	return nil
}

func (p *SecureInputError) Error() string {
	return fmt.Sprintf("secure input failed: %s", p.Reason)
}

func (p *SecureInputError) TwirpErrorMeta() map[string]string {
	return map[string]string{"secure_input_reason": p.Reason.String()}
}
