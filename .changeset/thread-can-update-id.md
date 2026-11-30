---
"github.com/livekit/protocol": minor
---

`AgentThreadGrant.CanUpdate` now takes a thread id. A write grant that names the thread may update it, as it may write to it. Before, only a project-wide grant (`all`) could.
