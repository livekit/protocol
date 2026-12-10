---
"github.com/livekit/protocol": patch
---

Add `netguard.ResolveHost` and `netguard.PinSRTURL`, which resolve a destination host, refuse internal addresses, and rebuild an SRT caller URL around the checked address. A lookup that times out, is canceled or fails temporarily returns `netguard.ErrResolverUnavailable`. Host names with non-ASCII characters are converted to their IDNA ASCII form before they are checked and looked up
