---
"github.com/livekit/protocol": patch
---

Add `agent.EndpointPathPrefix`, `agent.UnnamedSegment`, `agent.IsReservedAgentName`, `agent.ValidateEndpointName`, `agent.ValidateEndpointTarget`, and `agent.EndpointURL` for validating and building `/agents/{agent_name}/{deployment}/{endpoint}` URLs, and reject `.`, `..`, and invalid UTF-8 in `agent.ValidateDeployment`.
