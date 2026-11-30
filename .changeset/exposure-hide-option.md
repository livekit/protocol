---
"github.com/livekit/protocol": minor
---

Add the `(exposure.hide)` field option, which tells a generator to leave a field out of the tools that an AI agent calls, or out of those tools and the published API reference. It is separate from `(logger.sensitivity)`, which controls only the logs. Mark the egress storage and proxy credentials, the stream URLs, and the SIP auth passwords `HIDE_AGENT_TOOLS`.
