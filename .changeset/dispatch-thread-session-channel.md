---
"github.com/livekit/protocol": patch
---

Add the `ThreadSessionChannel` enum and `thread_session_channel` to `CreateAgentDispatchRequest`, `RoomAgentDispatch`, `AgentDispatch` and `Job`: the channel (voice, chat, phone, SMS or email) of the thread session a dispatched job's call runs on

Add `agent.ValidateThreadSessionChannel`, rejecting values the build doesn't know
