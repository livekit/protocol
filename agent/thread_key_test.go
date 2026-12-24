package agent

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/utils/guid"
)

var invalidThreadKeyNumbers = []string{
	"",
	"anonymous",
	"restricted",
	"6465551234",
	"+14155552671x123",
	"+1800FLOWERS",
	"+1234",
}

func TestPhoneThreadKey(t *testing.T) {
	for in, want := range map[string]string{
		"+14155552671":      "phone:+14155552671",
		"+1 (415) 555-2671": "phone:+14155552671",
		"+44 20 7946 0958":  "phone:+442079460958",
	} {
		key, err := PhoneThreadKey(in)
		require.NoError(t, err, in)
		require.Equal(t, want, key, in)
	}

	for _, in := range invalidThreadKeyNumbers {
		_, err := PhoneThreadKey(in)
		require.Error(t, err, in)
	}
}

func TestNormalizeThreadKey(t *testing.T) {
	for _, in := range []string{"phone:+14155552671", "phone:+1 (415) 555-2671"} {
		key, err := NormalizeThreadKey(in)
		require.NoError(t, err, in)
		require.Equal(t, "phone:+14155552671", key, in)
	}

	for _, number := range invalidThreadKeyNumbers {
		_, err := NormalizeThreadKey("phone:" + number)
		require.Error(t, err, number)
	}
	for _, in := range []string{
		"",
		"+14155552671",
		"Phone:+14155552671",
		"user:123",
		"phonemessaging:" + guid.New(guid.MessagingTrunkPrefix) + ":+14155552671",
	} {
		_, err := NormalizeThreadKey(in)
		require.Error(t, err, in)
	}
}

func TestPhoneMessagingThreadKey(t *testing.T) {
	trunk := guid.New(guid.MessagingTrunkPrefix)

	key, err := PhoneMessagingThreadKey(trunk, "+1 (415) 555-2671")
	require.NoError(t, err)
	require.Equal(t, "phonemessaging:"+trunk+":+14155552671", key)

	key, err = PhoneMessagingThreadKey(trunk, "12345")
	require.NoError(t, err)
	require.Equal(t, "phonemessaging:"+trunk+":12345", key)

	for _, in := range []string{"", "anonymous", "12", "6465551234", "+14155552671x123", "+1800FLOWERS", "+1234"} {
		_, err := PhoneMessagingThreadKey(trunk, in)
		require.Error(t, err, in)
	}
	for _, id := range []string{"", guid.New(guid.SIPTrunkPrefix), "MT_"} {
		_, err := PhoneMessagingThreadKey(id, "+14155552671")
		require.Error(t, err, id)
	}
}
