---
"github.com/livekit/protocol": patch
---

Add `thread_channel` to `CreateAgentDispatchRequest`, `RoomAgentDispatch`, `AgentDispatch` and `Job`, the free-form channel (such as "sms", "email" or "voice") of the agent thread a dispatched job's call runs on

Add `agent.ValidateThreadChannel`, accepting an empty channel or one of at most `agent.MaxThreadChannelLength` bytes without whitespace or control bytes
