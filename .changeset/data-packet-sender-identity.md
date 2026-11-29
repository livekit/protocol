---
"github.com/livekit/protocol": patch
"@livekit/protocol": patch
---

Add `data_stream_on_behalf_of_identity` and `data_stream_actual_sender_identity` to `DataPacket`, which the SFU sets (from server protocol 20) when an agent sends a packet on behalf of another participant
