package agent

import (
	"fmt"
	"unicode/utf8"

	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/utils/guid"
)

const MaxDeploymentLength = 64

func ValidateDeployment(deployment string) error {
	if deployment == "" {
		return nil
	}
	if deployment == "." || deployment == ".." {
		return fmt.Errorf("deployment %q is reserved", deployment)
	}
	if len(deployment) > MaxDeploymentLength {
		return fmt.Errorf("deployment exceeds %d bytes", MaxDeploymentLength)
	}
	if !utf8.ValidString(deployment) {
		return fmt.Errorf("deployment is not valid UTF-8")
	}
	for i := 0; i < len(deployment); i++ {
		c := deployment[i]
		switch {
		case c == '_':
			return fmt.Errorf("deployment contains reserved character %q", c)
		case c <= ' ' || c == 0x7f:
			return fmt.Errorf("deployment contains whitespace or control byte at position %d", i)
		}
	}
	return nil
}

// ValidateThreadID accepts an empty thread id (the call keeps no durable thread) or an agent
// thread id as guid.New(guid.AgentThreadPrefix) mints it.
func ValidateThreadID(threadID string) error {
	if threadID != "" && !guid.IsValidWithPrefix(guid.AgentThreadPrefix, threadID) {
		return fmt.Errorf("thread id must be an %s agent thread id", guid.AgentThreadPrefix)
	}
	return nil
}

// ValidateThreadSessionChannel accepts a known ThreadSessionChannel, including TSC_UNSPECIFIED. It
// rejects values this build doesn't know, such as one a newer client sends. JSON decoding drops an
// unknown name before this runs, so it arrives as TSC_UNSPECIFIED.
func ValidateThreadSessionChannel(channel livekit.ThreadSessionChannel) error {
	if _, ok := livekit.ThreadSessionChannel_name[int32(channel)]; !ok {
		return fmt.Errorf("unknown thread session channel %d", channel)
	}
	return nil
}

// ValidateThreadTTL accepts an unset TTL (the thread gets the server default) or a positive whole
// number of seconds. A TTL set to zero is an error.
func ValidateThreadTTL(ttl *durationpb.Duration) error {
	if ttl == nil {
		return nil
	}
	if err := ttl.CheckValid(); err != nil {
		return fmt.Errorf("invalid thread ttl: %w", err)
	}
	if ttl.Seconds <= 0 || ttl.Nanos != 0 {
		return fmt.Errorf("thread ttl must be a positive whole number of seconds")
	}
	return nil
}
