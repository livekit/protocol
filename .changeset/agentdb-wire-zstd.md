---
"@livekit/protocol": patch
"github.com/livekit/protocol": patch
---

AgentDB.Wire: a ClientMessage or ServerMessage of 1 KiB or more travels as `zstd`, its fields but request_id zstd-compressed.
