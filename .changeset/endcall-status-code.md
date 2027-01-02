---
"github.com/livekit/protocol": patch
---

Add `status_code` and `status_reason` to the room RPC `EndCallV1Request`, letting an agent choose the final SIP status (for example 403, 480 or 603 instead of the default 486) when it ends an inbound SIP call that has not been answered yet (livekit/sip#1056).
