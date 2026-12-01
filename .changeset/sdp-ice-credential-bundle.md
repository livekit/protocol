---
"github.com/livekit/protocol": patch
---

`sdp.ExtractICECredential` reads the ICE credentials from the session level, the BUNDLE-tagged section or the first section, as pion does, so an ICE restart offer with a rejected section is accepted.
