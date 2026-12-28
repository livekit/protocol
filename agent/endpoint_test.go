package agent

import (
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsReservedAgentName(t *testing.T) {
	for _, n := range []string{"_", ".", ".."} {
		require.True(t, IsReservedAgentName(n), n)
	}
	for _, n := range []string{"", "a", "_x", "x_", "...", "LODHA Vayam Agent", "models/gemma/v2", "%5F"} {
		require.False(t, IsReservedAgentName(n), n)
	}
}

func TestValidateEndpointTarget(t *testing.T) {
	type inputCase struct {
		name  string
		value string
		valid bool
	}

	agentNames := []inputCase{
		{"plain", "desk", true},
		{"underscore", "my_agent", true},
		{"spaces", "LODHA Vayam Agent", true},
		{"slash", "models/gemma/v2", true},
		{"non-ascii", "Sehhaty الصحة", true},
		{"triple dot", "...", true},
		{"empty", "", false},
		{"unnamed sentinel", "_", false},
		{"dot", ".", false},
		{"dot dot", "..", false},
		{"invalid utf8", "agent\xff", false},
	}

	deployments := []inputCase{
		{"empty production", "", true},
		{"plain", "staging", true},
		{"hyphen and dot", "prod-us.v2", true},
		{"slash", "a/b", true},
		{"triple dot", "...", true},
		{"bare underscore", "_", false},
		{"underscore", "prod_us", false},
		{"dot", ".", false},
		{"dot dot", "..", false},
		{"space", "prod us", false},
		{"invalid utf8", "prod\xff", false},
		{"too long", strings.Repeat("a", MaxDeploymentLength+1), false},
	}

	endpoints := []inputCase{
		{"plain", "chat", true},
		{"hyphen", "travel-desk", true},
		{"underscore", "_", true},
		{"triple dot", "...", true},
		{"empty", "", false},
		{"dot", ".", false},
		{"dot dot", "..", false},
		{"slash", "a/b", false},
		{"backslash", `a\b`, false},
		{"space", "my chat", false},
		{"tab", "chat\t1", false},
		{"nul", "chat\x00", false},
		{"del", "chat\x7f", false},
		{"invalid utf8", "chat\xff", false},
	}

	// Exhaustive truth table: valid iff every component is valid.
	for _, a := range agentNames {
		for _, d := range deployments {
			for _, e := range endpoints {
				err := ValidateEndpointTarget(a.value, d.value, e.value)
				wantValid := a.valid && d.valid && e.valid
				if wantValid {
					require.NoError(t, err, "agent=%s deployment=%s endpoint=%s", a.name, d.name, e.name)
				} else {
					require.Error(t, err, "agent=%s deployment=%s endpoint=%s", a.name, d.name, e.name)
				}
			}
		}
	}
}

func TestEndpointURL(t *testing.T) {
	cases := []struct {
		name       string
		baseURL    string
		agentName  string
		deployment string
		endpoint   string
		want       string
	}{
		{
			name:      "production default deployment",
			baseURL:   "https://proj.livekit.cloud",
			agentName: "support-agent",
			endpoint:  "chat",
			want:      "https://proj.livekit.cloud/agents/support-agent/_/chat",
		},
		{
			name:       "trailing slash on base URL",
			baseURL:    "https://proj.livekit.cloud/",
			agentName:  "support-agent",
			deployment: "staging",
			endpoint:   "travel-desk",
			want:       "https://proj.livekit.cloud/agents/support-agent/staging/travel-desk",
		},
		{
			name:       "escapes spaces and slashes in agent name and deployment",
			baseURL:    "https://proj.livekit.cloud",
			agentName:  "models/gemma v2",
			deployment: "us/east",
			endpoint:   "chat",
			want:       "https://proj.livekit.cloud/agents/models%2Fgemma%20v2/us%2Feast/chat",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := EndpointURL(c.baseURL, c.agentName, c.deployment, c.endpoint)
			require.NoError(t, err)
			require.Equal(t, c.want, got)

			// Verify round-trip matches livekit-server's EscapedPath split before unescape.
			u, err := url.ParseRequestURI(got)
			require.NoError(t, err)
			rest, ok := strings.CutPrefix(u.EscapedPath(), EndpointPathPrefix)
			require.True(t, ok)
			parts := strings.Split(rest, "/")
			require.Len(t, parts, 3)

			gotAgent, err := url.PathUnescape(parts[0])
			require.NoError(t, err)
			require.Equal(t, c.agentName, gotAgent)

			gotDep, err := url.PathUnescape(parts[1])
			require.NoError(t, err)
			if c.deployment == "" {
				require.Equal(t, UnnamedSegment, gotDep)
			} else {
				require.Equal(t, c.deployment, gotDep)
			}

			gotEp, err := url.PathUnescape(parts[2])
			require.NoError(t, err)
			require.Equal(t, c.endpoint, gotEp)
		})
	}

	for _, base := range []string{"", "/"} {
		_, err := EndpointURL(base, "desk", "", "chat")
		require.Error(t, err, "base=%q", base)
	}
	_, err := EndpointURL("https://proj.livekit.cloud", "..", "", "chat")
	require.Error(t, err)
}
