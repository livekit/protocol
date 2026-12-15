package roomobs

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/livekit"
)

func TestTrackLayer(t *testing.T) {
	x, y := UnpackTrackLayer(PackTrackLayer(1920, 1080))
	require.Equal(t, 1920, x)
	require.Equal(t, 1080, y)
}

func TestCountryCode(t *testing.T) {
	require.Equal(t, "us", UnpackCountryCode(PackCountryCode("us")))
}

func TestTag(t *testing.T) {
	tag := ToTag("region", "us-west")

	key, value := tag.KeyValue()
	require.Equal(t, "region", key)
	require.Equal(t, "us-west", value)
	require.Equal(t, Tag("region\x1eus-west"), tag)
}

func TestToSessionChannel(t *testing.T) {
	for in, want := range map[livekit.ThreadSessionChannel]SessionChannel{
		livekit.ThreadSessionChannel_TSC_UNSPECIFIED: SessionChannelUndefined,
		livekit.ThreadSessionChannel_TSC_VOICE:       SessionChannelVoice,
		livekit.ThreadSessionChannel_TSC_CHAT:        SessionChannelChat,
		livekit.ThreadSessionChannel_TSC_PHONE:       SessionChannelPhone,
		livekit.ThreadSessionChannel_TSC_SMS:         SessionChannelSMS,
		livekit.ThreadSessionChannel_TSC_EMAIL:       SessionChannelEmail,
		livekit.ThreadSessionChannel_TSC_A2A:         SessionChannelA2A,
		-1:                                           SessionChannelUndefined,
		livekit.ThreadSessionChannel(len(livekit.ThreadSessionChannel_name)): SessionChannelUndefined,
	} {
		require.Equal(t, want, ToSessionChannel(in), in)
	}
	// every known channel maps to a defined value
	for v := range livekit.ThreadSessionChannel_name {
		if c := livekit.ThreadSessionChannel(v); c != livekit.ThreadSessionChannel_TSC_UNSPECIFIED {
			require.NotEqual(t, SessionChannelUndefined, ToSessionChannel(c), c)
		}
	}
}
