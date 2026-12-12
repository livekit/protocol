---
"@livekit/protocol": patch
"github.com/livekit/protocol": patch
---

AgentDB.Wire: an exec, query or batch, or a column batch, of 1 KiB or more may travel as `zstd`, a zstd-compressed CompressedRequest or CompressedAnswer beside its request_id; the Hello and every other message never do.
