package agent

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	// EndpointPathPrefix is the public route namespace for agent HTTP endpoints:
	// /agents/{agent_name}/{deployment}/{path...}
	EndpointPathPrefix = "/agents/"

	// UnnamedSegment is the URL segment that addresses an empty agent_name or
	// deployment (production).
	UnnamedSegment = "_"
)

// IsReservedAgentName reports whether agentName cannot address an HTTP
// endpoint. These are RFC 3986 unreserved characters, so percent-encoding
// yields no distinct segment.
func IsReservedAgentName(agentName string) bool {
	return agentName == UnnamedSegment || agentName == "." || agentName == ".."
}

// ValidateEndpointName checks that endpoint can occupy one literal path segment
// under /agents/{agent_name}/{deployment}/{endpoint}.
func ValidateEndpointName(endpoint string) error {
	if endpoint == "" || endpoint == "." || endpoint == ".." {
		return errors.New("endpoint must be a single path segment")
	}
	if !utf8.ValidString(endpoint) {
		return errors.New("endpoint is not valid UTF-8")
	}
	for i := 0; i < len(endpoint); i++ {
		c := endpoint[i]
		if c <= ' ' || c == 0x7f || c == '/' || c == '\\' {
			return errors.New("endpoint must be a single path segment")
		}
	}
	return nil
}

// ValidateEndpointTarget validates the components of an agent HTTP endpoint
// address: /agents/{agent_name}/{deployment}/{endpoint}.
func ValidateEndpointTarget(agentName, deployment, endpoint string) error {
	if agentName == "" {
		return errors.New("agent_name is required")
	}
	if !utf8.ValidString(agentName) {
		return errors.New("agent_name is not valid UTF-8")
	}
	if IsReservedAgentName(agentName) {
		return fmt.Errorf("agent_name %q is reserved", agentName)
	}
	if err := ValidateDeployment(deployment); err != nil {
		return err
	}
	return ValidateEndpointName(endpoint)
}

// EndpointURL builds the base URL for a named agent HTTP endpoint:
// <baseURL>/agents/<agent_name>/<deployment>/<endpoint>.
// An empty deployment encodes as UnnamedSegment ("_").
func EndpointURL(baseURL, agentName, deployment, endpoint string) (string, error) {
	base := strings.TrimSuffix(baseURL, "/")
	if base == "" {
		return "", errors.New("base URL is required")
	}
	if err := ValidateEndpointTarget(agentName, deployment, endpoint); err != nil {
		return "", err
	}
	if deployment == "" {
		deployment = UnnamedSegment
	}
	return base +
		EndpointPathPrefix +
		url.PathEscape(agentName) + "/" +
		url.PathEscape(deployment) + "/" +
		url.PathEscape(endpoint), nil
}
