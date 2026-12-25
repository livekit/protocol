---
"github.com/livekit/protocol": patch
---

Correct the SIP header value cap comments: RFC 3261 does not bound individual header values, so the 4096-character cap is a local policy limit (no behavior change).
