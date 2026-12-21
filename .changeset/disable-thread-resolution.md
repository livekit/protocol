---
"@livekit/protocol": patch
"github.com/livekit/protocol": patch
---

Add `disable_thread_resolution` to `RoomAgentDispatch`: an inbound SIP call does not give the agent the thread of the caller's phone number. An explicit thread ID still applies
