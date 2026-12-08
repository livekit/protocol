package livekit

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/utils/xtwirp"
	"github.com/livekit/psrpc"
)

func TestSensitiveInputErrorFrom(t *testing.T) {
	for reason, want := range map[SensitiveInputErrorReason]psrpc.ErrorCode{
		SensitiveInputErrorReason_SIE_DISABLED:            psrpc.FailedPrecondition,
		SensitiveInputErrorReason_SIE_INPUT_STOPPED:       psrpc.FailedPrecondition,
		SensitiveInputErrorReason_SIE_CALL_NOT_ANSWERED:   psrpc.FailedPrecondition,
		SensitiveInputErrorReason_SIE_NO_TELEPHONE_EVENTS: psrpc.FailedPrecondition,
		SensitiveInputErrorReason_SIE_CALL_NOT_FOUND:      psrpc.NotFound,
		SensitiveInputErrorReason_SIE_INPUT_NOT_FOUND:     psrpc.NotFound,
	} {
		err := NewSensitiveInputError(reason)
		code, _ := psrpc.GetErrorCode(err)
		require.Equal(t, want, code, reason)
		twerr := xtwirp.ToError(err)
		require.Equal(t, reason.String(), twerr.Meta("sensitive_input_reason"))
		st, ok := xtwirp.StatusFromError(twerr)
		require.True(t, ok)
		require.Equal(t, reason, SensitiveInputErrorFrom(st.Err()).GetReason())
	}
}
