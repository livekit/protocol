---
"github.com/livekit/protocol": patch
---

Add `requested_at` to `rpc.StartEgressRequest`, the time in unix nanoseconds at which the egress start was requested, so the time an egress takes to start can be measured from the request.
