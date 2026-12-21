package agent

import (
	"testing"

	"github.com/stretchr/testify/require"
)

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

	for _, in := range []string{
		"",
		"anonymous",
		"restricted",
		"6465551234", // national: "+6465551234" is another person
		"+14155552671x123",
		"+1800FLOWERS",
		"+1234", // too short to be valid
	} {
		_, err := PhoneThreadKey(in)
		require.Error(t, err, in)
	}
}

func TestEmailThreadKey(t *testing.T) {
	for in, want := range map[string]string{
		"ana@example.com":       "email:ana@example.com",
		"Ana@Example.COM":       "email:ana@example.com",
		"Ana <Ana@Example.com>": "email:ana@example.com",
		" ana@example.com ":     "email:ana@example.com",
	} {
		key, err := EmailThreadKey(in)
		require.NoError(t, err, in)
		require.Equal(t, want, key, in)
	}

	for _, in := range []string{"", "ana", "ana@", "<>"} {
		_, err := EmailThreadKey(in)
		require.Error(t, err, in)
	}
}
