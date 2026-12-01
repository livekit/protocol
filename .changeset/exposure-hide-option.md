---
"github.com/livekit/protocol": minor
---

Add the `(exposure.hide)` field option, which tells a generator to leave a field out of the tools that an AI agent calls, or out of the whole public API (`HIDE_AGENT_TOOLS_AND_API`). It is separate from `(logger.sensitivity)`, which controls only the logs. Mark the egress storage and proxy credentials, the stream URLs, and the SIP auth passwords, including the deprecated `SIPTrunkInfo` ones, and `AgentSecret.value` `HIDE_AGENT_TOOLS`.
