---
"github.com/livekit/protocol": patch
---

Add `netguard.ResolveHost` and `netguard.PinSRTURL`, which resolve a destination host, refuse internal addresses, and rebuild an SRT caller URL around the checked address. A lookup that times out or fails temporarily returns `netguard.ErrResolverUnavailable`
