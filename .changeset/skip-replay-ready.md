---
"github.com/livekit/protocol": patch
---

Add `skip_replay_ready` to `rpc.StartEgressRequest`, which tells egress to start a replay export without sending `EgressReady` first, and `started_at`, a start time egress uses instead of the current time for output names and `EgressInfo.started_at`.
