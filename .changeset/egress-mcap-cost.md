---
"github.com/livekit/protocol": patch
---

Add `egress.CopiesTracks`, which reports whether a media request writes its tracks as received instead of mixing or encoding them: the passthrough preset, or an MCAP file output. `CostTable.Resolve` prices every such request at the track cost.
