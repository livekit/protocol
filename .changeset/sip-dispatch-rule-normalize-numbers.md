---
"github.com/livekit/protocol": patch
---

SIP dispatch rule `numbers` and `inbound_numbers` now match the called and calling numbers after normalization, so a rule with `+12165004656` matches a call to `12165004656`.
