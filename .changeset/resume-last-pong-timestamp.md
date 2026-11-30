---
"github.com/livekit/protocol": patch
---

Add `last_pong_timestamp` to `JoinRequest` and `StartSession`, so a resuming client can tell the server the last signal it saw.
