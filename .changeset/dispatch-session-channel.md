---
"github.com/livekit/protocol": patch
---

Add `session_channel` to `CreateAgentDispatchRequest`, `RoomAgentDispatch`, `AgentDispatch` and `Job`, the free-form channel (such as "sms", "email" or "phone") of the agent session a dispatched job's call runs on

Add `agent.ValidateSessionChannel`, accepting an empty channel or one of at most `agent.MaxSessionChannelLength` bytes without whitespace or control bytes
