---
"github.com/livekit/protocol": patch
---

Add `GetReplayTimeline` to the `Replay` service: the participant, attribute and track changes of a replay, readable while its room is still recording, with `recorded_until_ms` as the polling cursor

Add `original_identities` to `PlaybackRequest`, to play participants under their recorded identities
