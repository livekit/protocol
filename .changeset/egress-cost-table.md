---
"github.com/livekit/protocol": patch
---

Add `egress.CostTable`, the static CPU and memory cost of each kind of egress request, with `ApplyDefaults` and `Resolve`, so egress and the services that route to it price a request the same way. Room composites at 1080p or larger above 30 fps have their own cost, `room_composite_1080p60_cpu_cost`, which defaults to the room composite cost.
