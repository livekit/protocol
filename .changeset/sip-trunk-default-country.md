---
"github.com/livekit/protocol": minor
---

Add `default_country` to the SIP inbound trunk: the country of the caller numbers that arrive without a "+". `agent.PhoneThreadKey` takes it as a second argument and uses it to read such a number, so a caller with a national number can get an agent thread. With no country, a number without a "+" has no key, as before.
