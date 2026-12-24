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
		key, err := PhoneThreadKey(in, "")
		require.NoError(t, err, in)
		require.Equal(t, want, key, in)
	}

	for _, in := range invalidThreadKeyNumbers {
		_, err := PhoneThreadKey(in, "")
		require.Error(t, err, in)
	}
}

func TestPhoneThreadKeyDefaultCountry(t *testing.T) {
	for _, c := range []struct {
		number, country, want string
	}{
		{"6465551234", "US", "phone:+16465551234"},
		{"16465551234", "US", "phone:+16465551234"},
		{"(646) 555-1234", "US", "phone:+16465551234"},
		{"02079460958", "GB", "phone:+442079460958"},
		// A Canadian number has the calling code of the US.
		{"6135550123", "US", "phone:+16135550123"},
		// The default country does not apply to a number with a "+".
		{"+442079460958", "US", "phone:+442079460958"},
	} {
		key, err := PhoneThreadKey(c.number, c.country)
		require.NoError(t, err, c.number)
		require.Equal(t, c.want, key, c.number)
	}

	for _, c := range []struct{ number, country string }{
		{"", "US"},
		{"anonymous", "US"},
		{"66600", "US"},
		// A number of another country, without its "+".
		{"442079460958", "US"},
		{"6465551234", "GB"},
		{"6465551234", "us"},
		{"6465551234", "XX"},
		{"+1234", "US"},
	} {
		_, err := PhoneThreadKey(c.number, c.country)
		require.Error(t, err, "%q in %q", c.number, c.country)
	}
}

func TestValidatePhoneCountry(t *testing.T) {
	for _, code := range []string{"US", "GB", "DE"} {
		require.NoError(t, ValidatePhoneCountry(code), code)
	}
	for _, code := range []string{"", "us", "XX", "USA", "001"} {
		require.Error(t, ValidatePhoneCountry(code), code)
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
