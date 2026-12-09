---
"github.com/livekit/protocol": patch
---

Add `skip_replay_ready` to `rpc.StartEgressRequest`, which tells egress to start a replay export without sending `EgressReady` first.
