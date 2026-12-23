---
"github.com/livekit/protocol": patch
---

Add the room RPC `lk.sip.SendInfo` (`SendInfoV1Request`/`SendInfoV1Response`) and the `SipInfo` data packet, letting a SIP call leg exchange RFC 2976 INFO messages with the room: agents send an INFO with a content type, body and optional headers and get the peer's final SIP status back, and INFO messages received from the SIP peer are forwarded to the room as `SipInfo` packets (livekit/sip#740).
