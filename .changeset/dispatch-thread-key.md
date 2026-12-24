---
"github.com/livekit/protocol": patch
---

Add `thread_key` and `thread_ttl` to `CreateAgentDispatchRequest`, so a caller can name the agent thread of a phone number without its ID

Add `agent.NormalizeThreadKey`, which checks a `thread_key` and formats its number as E.164
