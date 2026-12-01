package livekit

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/utils/xtwirp"
	"github.com/livekit/psrpc"
)

func TestSecureInputErrorFrom(t *testing.T) {
	for reason, want := range map[SecureInputErrorReason]psrpc.ErrorCode{
		SecureInputErrorReason_SECURE_INPUT_ERROR_DISABLED:            psrpc.FailedPrecondition,
		SecureInputErrorReason_SECURE_INPUT_ERROR_INPUT_STOPPED:       psrpc.FailedPrecondition,
		SecureInputErrorReason_SECURE_INPUT_ERROR_CALL_NOT_ANSWERED:   psrpc.FailedPrecondition,
		SecureInputErrorReason_SECURE_INPUT_ERROR_NO_TELEPHONE_EVENTS: psrpc.FailedPrecondition,
		SecureInputErrorReason_SECURE_INPUT_ERROR_CALL_NOT_FOUND:      psrpc.NotFound,
		SecureInputErrorReason_SECURE_INPUT_ERROR_INPUT_NOT_FOUND:     psrpc.NotFound,
	} {
		err := NewSecureInputError(reason)
		code, _ := psrpc.GetErrorCode(err)
		require.Equal(t, want, code, reason)
		twerr := xtwirp.ToError(err)
		require.Equal(t, reason.String(), twerr.Meta("secure_input_reason"))
		st, ok := xtwirp.StatusFromError(twerr)
		require.True(t, ok)
		require.Equal(t, reason, SecureInputErrorFrom(st.Err()).GetReason())
	}
}
