---
"github.com/livekit/protocol": minor
"@livekit/protocol": minor
---

Add secure input (LiveKit Cloud only): `StartSIPSecureInput`, `StopSIPSecureInput`, `ListSIPSecureInputs` and their Connector counterparts, the `canReceiveSensitiveData` grant and `DataPacket.metadata`. `logger.Proto` now redacts `SipDTMF` digits.
