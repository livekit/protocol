---
"github.com/livekit/protocol": minor
"@livekit/protocol": minor
---

Add sensitive input (LiveKit Cloud only): `StartSIPSensitiveInput`, `StopSIPSensitiveInput`, `ListSIPSensitiveInputs` and their Connector counterparts, the `canReceiveSensitiveData` grant and `DataPacket.metadata`. `logger.Proto` now redacts `SipDTMF` digits.
