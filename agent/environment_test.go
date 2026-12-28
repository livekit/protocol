package agent

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/utils/guid"
)

func TestValidateDeployment(t *testing.T) {
	cases := []struct {
		name       string
		deployment string
		valid      bool
	}{
		{"empty", "", true},
		{"alphanumeric", "production", true},
		{"hyphen and dot", "prod-us.v2", true},
		{"colon", "prod:us", true},
		{"slash", "a/b", true},
		{"non-ascii", "prodüction", true},
		{"triple dot", "...", true},
		{"max length", strings.Repeat("a", MaxDeploymentLength), true},

		{"dot reserved", ".", false},
		{"dot dot reserved", "..", false},
		{"underscore reserved", "prod_us", false},
		{"bare underscore reserved", "_", false},
		{"space", "prod us", false},
		{"tab", "prod\tus", false},
		{"newline", "prod\nus", false},
		{"del", "prod\x7fus", false},
		{"nul", "prod\x00us", false},
		{"invalid utf8", "prod\xff", false},
		{"too long", strings.Repeat("a", MaxDeploymentLength+1), false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateDeployment(c.deployment)
			if c.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestValidateThreadID(t *testing.T) {
	require.NoError(t, ValidateThreadID(""))
	require.NoError(t, ValidateThreadID(guid.New(guid.AgentThreadPrefix)))
	for _, id := range []string{"AT_", "AT_not-valid", "AT_0123456789ab", "RM_" + guid.New("")} {
		require.Error(t, ValidateThreadID(id), id)
	}
}

func TestValidateThreadSessionChannel(t *testing.T) {
	for v := range livekit.ThreadSessionChannel_name {
		require.NoError(t, ValidateThreadSessionChannel(livekit.ThreadSessionChannel(v)), v)
	}
	for _, v := range []int32{-1, int32(len(livekit.ThreadSessionChannel_name))} {
		require.Error(t, ValidateThreadSessionChannel(livekit.ThreadSessionChannel(v)), v)
	}
}

func TestValidateThreadTTL(t *testing.T) {
	cases := []struct {
		name  string
		ttl   *durationpb.Duration
		valid bool
	}{
		{"unset", nil, true},
		{"one second", durationpb.New(time.Second), true},
		{"one year", durationpb.New(365 * 24 * time.Hour), true},

		{"zero", durationpb.New(0), false},
		{"negative", durationpb.New(-time.Second), false},
		{"below one second", durationpb.New(500 * time.Millisecond), false},
		{"fractional seconds", durationpb.New(1500 * time.Millisecond), false},
		{"mixed signs", &durationpb.Duration{Seconds: 1, Nanos: -1}, false},
		{"over the protobuf Duration range", &durationpb.Duration{Seconds: math.MaxInt64}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := ValidateThreadTTL(c.ttl)
			if c.valid {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}
