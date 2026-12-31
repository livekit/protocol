# github.com/livekit/protocol

## 1.57.0

### Minor Changes

- Add `livekit_messaging.proto` with the `Messaging` service, `MessagingTrunk`, and `SendMessage`, and add `MessagingGrant` to the access token claims. - [#2036](https://github.com/livekit/protocol/pull/2036) ([@genseric-ghiro](https://github.com/genseric-ghiro))

### Patch Changes

- Add `agent.EndpointPathPrefix`, `agent.UnnamedSegment`, `agent.IsReservedAgentName`, `agent.ValidateEndpointName`, `agent.ValidateEndpointTarget`, and `agent.EndpointURL` for validating and building `/agents/{agent_name}/{deployment}/{endpoint}` URLs, and reject `.`, `..`, and invalid UTF-8 in `agent.ValidateDeployment`. - [#2076](https://github.com/livekit/protocol/pull/2076) ([@u9g](https://github.com/u9g))
- Add AgentStreamGrant, access to durable streams by name or by a name prefix ending in "/", and AgentDB.Wire's Watch, a wait for a database's next durable commit, answered with Done. - [#2061](https://github.com/livekit/protocol/pull/2061) ([@madison-xu-410](https://github.com/madison-xu-410))
- Add `agent.PhoneThreadKey` and `agent.PhoneMessagingThreadKey`, the shared format of the keys that services pass to `ResolveThread` for calls and phone messaging. - [#2065](https://github.com/livekit/protocol/pull/2065) ([@theomonnom](https://github.com/theomonnom))
- Add `keys` and `data_region` to `AgentThread.CreateRequest`, `data_region` to `AgentThread.Thread`, and the messages `AgentThread.GetOrCreateResponse` and `AgentThread.GetByKeyRequest`, to create and find a thread by a key. - [#2084](https://github.com/livekit/protocol/pull/2084) ([@chenghao-mou](https://github.com/chenghao-mou))
- AgentDB.Wire: an exec, query or batch, or a column batch, of 1 KiB or more may travel as `zstd`, a zstd-compressed CompressedRequest or CompressedAnswer beside its request_id; the Hello and every other message never do. - [#2043](https://github.com/livekit/protocol/pull/2043) ([@theomonnom](https://github.com/theomonnom))
- Add `data_stream_on_behalf_of_identity` and `data_stream_actual_sender_identity` to `DataPacket`, which the SFU sets (from server protocol 20) when an agent sends a packet on behalf of another participant - [#1965](https://github.com/livekit/protocol/pull/1965) ([@1egoman](https://github.com/1egoman))
- Add the `ThreadSessionChannel` enum and `thread_session_channel` to `CreateAgentDispatchRequest`, `RoomAgentDispatch`, `AgentDispatch` and `Job`: the channel (voice, chat, phone, SMS, email or A2A) of the thread session a dispatched job's call runs on - [#2054](https://github.com/livekit/protocol/pull/2054) ([@barrust](https://github.com/barrust))
  
  Add `agent.ValidateThreadSessionChannel`, rejecting values the build doesn't know
- Add `egress.CostTable`, the static CPU and memory cost of each kind of egress request, with `ApplyDefaults` and `Resolve`, so egress and the services that route to it price a request the same way. Room composites at 1080p or larger above 30 fps have their own cost, `room_composite_1080p60_cpu_cost`, which defaults to the room composite cost. - [#2060](https://github.com/livekit/protocol/pull/2060) ([@milos-lk](https://github.com/milos-lk))
- Add `egress.CopiesTracks`, which reports whether a media request writes its tracks as received instead of mixing or encoding them: the passthrough preset, or an MCAP file output. `CostTable.Resolve` prices every such request at the track cost. - [#2083](https://github.com/livekit/protocol/pull/2083) ([@milos-lk](https://github.com/milos-lk))
- Add `requested_at` to `rpc.StartEgressRequest`, the time in unix nanoseconds at which the egress start was requested, so the time an egress takes to start can be measured from the request. - [#2072](https://github.com/livekit/protocol/pull/2072) ([@milos-lk](https://github.com/milos-lk))
- Add `enable_thread_resolution` to `RoomAgentDispatch`: an inbound SIP call gives the agent the thread of the caller's phone number. An explicit thread ID still applies - [#2066](https://github.com/livekit/protocol/pull/2066) ([@chenghao-mou](https://github.com/chenghao-mou))
- Add `IngressObservability` to `StartIngressRequest` and `GetIngressInfoResponse` so ingress nodes can route observability data by project. - [#2040](https://github.com/livekit/protocol/pull/2040) ([@barrust](https://github.com/barrust))
- Add `thread_id` and `thread_session_channel` to `UpdateJobStatus`, so a worker can report the agent thread and channel it resolved for a job - [#2059](https://github.com/livekit/protocol/pull/2059) ([@barrust](https://github.com/barrust))
- Add the MMS, RCS, WhatsApp and Messenger values to `MessagingChannel`, and `media_urls` to `SendMessageRequest`. - [#2079](https://github.com/livekit/protocol/pull/2079) ([@genseric-ghiro](https://github.com/genseric-ghiro))
- Add `MessagingDispatchRule` and its Create, Update, Get, List and Delete RPCs to the `Messaging` service. - [#2051](https://github.com/livekit/protocol/pull/2051) ([@genseric-ghiro](https://github.com/genseric-ghiro))
- Remove `numbers` from `MessagingDispatchRule` and `ListMessagingDispatchRuleRequest`. A rule selects messages by messaging trunk only. - [#2057](https://github.com/livekit/protocol/pull/2057) ([@genseric-ghiro](https://github.com/genseric-ghiro))
- Add the `MDR_` and `MSG_` ID prefixes for messaging dispatch rules and messages. - [#2044](https://github.com/livekit/protocol/pull/2044) ([@genseric-ghiro](https://github.com/genseric-ghiro))
- Remove message parts and thread fields from `SendMessageRequest` and `SendMessageResponse`, and add `provider_message_id` to `SendMessageResponse`. - [#2049](https://github.com/livekit/protocol/pull/2049) ([@genseric-ghiro](https://github.com/genseric-ghiro))
- Replace `auth_token` with `webhook_signing_secrets` in `TwilioMessagingConfig`. - [#2039](https://github.com/livekit/protocol/pull/2039) ([@genseric-ghiro](https://github.com/genseric-ghiro))
- Add `netguard.ResolveHost` and `netguard.PinSRTURL`, which resolve a destination host, refuse internal addresses, and rebuild an SRT caller URL around the checked address. A lookup that times out, is canceled or fails temporarily returns `netguard.ErrResolverUnavailable`. Host names with non-ASCII characters are converted to their IDNA ASCII form before they are checked and looked up - [#2045](https://github.com/livekit/protocol/pull/2045) ([@pksgit](https://github.com/pksgit))
- Add `ReportDisk`, `ReportDiskLimit`, `ReportCPUPeriods` and `ReportCPUThrottledPeriods` to the agent worker observability reporters. - [#2056](https://github.com/livekit/protocol/pull/2056) ([@andrewnitu](https://github.com/andrewnitu))
- Regenerate the agent observability reporters for the worker `sdk_version` rollup column. - [#2062](https://github.com/livekit/protocol/pull/2062) ([@barrust](https://github.com/barrust))
- Add `ReportThreadID` to the room session, agent job, SIP call and core call observability reporters, and `ReportSessionChannel` to the room session and agent job reporters, plus `roomobs.ToSessionChannel` to map a dispatch's `ThreadSessionChannel` to the reported value (voice, chat, phone, sms, email, a2a). - [#2053](https://github.com/livekit/protocol/pull/2053) ([@barrust](https://github.com/barrust))
- Record the Agents 1.7.0 renames of `lk.user_transcript` to `lk.pii.user_transcript` and `lk.response.text` to `lk.pii.response.text` in the semconv registry, so `RenamedKeys` / `RENAMED_KEYS`, `NormalizeKey` / `normalizeKey` and `AliasesFor` / `aliasesFor` cover them. - [#2041](https://github.com/livekit/protocol/pull/2041) ([@ocupe](https://github.com/ocupe))
- Allow a default simulated caller model per scenario group and an override per scenario. - [#2069](https://github.com/livekit/protocol/pull/2069) ([@u9g](https://github.com/u9g))
- Add `persona_model` to `SimulationRun.JobMetrics` to report the simulator model used in each job. - [#1976](https://github.com/livekit/protocol/pull/1976) ([@u9g](https://github.com/u9g))
- Add `thread_id` to `SIPCallInfo` and the `sip.threadID` participant attribute name (`livekit.AttrSIPThreadID`), so a SIP call can report the agent thread that it belongs to. - [#2063](https://github.com/livekit/protocol/pull/2063) ([@chenghao-mou](https://github.com/chenghao-mou))
- SIP dispatch rule `numbers` and `inbound_numbers` now match the called and calling numbers after normalization, so a rule with `+12165004656` matches a call to `12165004656`. - [#2055](https://github.com/livekit/protocol/pull/2055) ([@alexfish8](https://github.com/alexfish8))
- Keep the room name of a SIP dispatch rule within the room name limit when the phone number is long. Add WithMaxRoomNameLength to set the limit. - [#2037](https://github.com/livekit/protocol/pull/2037) ([@hechen-eng](https://github.com/hechen-eng))
- Add `thread_ttl` to `RoomAgentDispatch`: the thread that `enable_thread_resolution` creates expires after this long with no activity - [#2066](https://github.com/livekit/protocol/pull/2066) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.56.0

### Minor Changes

- Add the `(exposure.hide)` field option, which tells a generator to leave a field out of the tools that an AI agent calls, or out of the whole public API (`HIDE_AGENT_TOOLS_AND_API`). It is separate from `(logger.sensitivity)`, which controls only the logs. Mark the egress storage and proxy credentials, the stream URLs, and the SIP auth passwords, including the deprecated `SIPTrunkInfo` ones, and `AgentSecret.value` `HIDE_AGENT_TOOLS`. - [#2031](https://github.com/livekit/protocol/pull/2031) ([@rektdeckard](https://github.com/rektdeckard))
- Export the Weaver-generated OTEL telemetry semantic conventions. `@livekit/protocol/semconv` now exposes the TypeScript constants as a dependency-free subpath, and a new Go package `github.com/livekit/protocol/otel/gen/go` exposes the Go constants (attribute keys, enum values, events, spans, checkpoints, metrics) plus `RenamedKeys` and `RenamedValues`, the legacy-key and legacy-value alias maps derived from the registry's `renamed_from` annotations for normalizing older captures. - [#2019](https://github.com/livekit/protocol/pull/2019) ([@ocupe](https://github.com/ocupe))
- Add sensitive input (LiveKit Cloud only): `StartSIPSensitiveInput`, `StopSIPSensitiveInput`, `ListSIPSensitiveInputs` and their Connector counterparts, the `canReceiveSensitiveData` grant and `DataPacket.metadata`. `logger.Proto` now redacts `SipDTMF` digits. - [#2034](https://github.com/livekit/protocol/pull/2034) ([@anunaym14](https://github.com/anunaym14))
- `AgentThreadGrant.CanUpdate` now takes a thread id. A write grant that names the thread may update it, as it may write to it. Before, only a project-wide grant (`all`) could. - [#2023](https://github.com/livekit/protocol/pull/2023) ([@davidzhao](https://github.com/davidzhao))

### Patch Changes

- v2 auto track egress writes each track to its own path, and `RedactUpload` redacts S3 and GCP proxy passwords. - [#2030](https://github.com/livekit/protocol/pull/2030) ([@frostbyte73](https://github.com/frostbyte73))
- Add `join_reported_at` and `join_abandoned_at` to `JobState`, so the room nodes of a job write its join report once. - [#2024](https://github.com/livekit/protocol/pull/2024) ([@boks1971](https://github.com/boks1971))
- Add `last_pong_timestamp` to `JoinRequest` and `StartSession`, so a resuming client can tell the server the last signal it saw. - [#2025](https://github.com/livekit/protocol/pull/2025) ([@boks1971](https://github.com/boks1971))
- `sdp.ExtractICECredential` reads the ICE credentials from the session level, the BUNDLE-tagged section or the first section, as pion does, so an ICE restart offer with a rejected section is accepted. - [#2028](https://github.com/livekit/protocol/pull/2028) ([@boks1971](https://github.com/boks1971))
- Add `agent_split` to `SIPDispatchRuleInfo`, so a dispatch rule can send each call to one of several agents, selected at random by weight. - [#2035](https://github.com/livekit/protocol/pull/2035) ([@hechen-eng](https://github.com/hechen-eng))
- Add `phone_number` to `rpc.SIPCallObservability`: the LiveKit phone number that the telephony fields describe. - [#2029](https://github.com/livekit/protocol/pull/2029) ([@genseric-ghiro](https://github.com/genseric-ghiro))

## 1.55.0

### Minor Changes

- Add `candidate_protocol` to `ConnectionSettings` and `StartSession`, so a client can ask the SFU to prefer TCP or TLS candidates - [#2014](https://github.com/livekit/protocol/pull/2014) ([@boks1971](https://github.com/boks1971))

- Add per-track subscription FEC protection through the optional UpdateTrackSettings.fec field, with disabled, adaptive, fixed, and minimum modes and low, medium, and high levels. - [#1987](https://github.com/livekit/protocol/pull/1987) ([@cloudwebrtc](https://github.com/cloudwebrtc))

### Patch Changes

- Add `ObservabilityGrant.ClientWrite` (`clientWrite`), a grant to publish client SDK telemetry only - [#1883](https://github.com/livekit/protocol/pull/1883) ([@pblazej](https://github.com/pblazej))

## 1.54.2

### Patch Changes

- Update the v1 thread schema for shared partitions, ordered history, and millisecond timestamps. - [#1885](https://github.com/livekit/protocol/pull/1885) ([@theomonnom](https://github.com/theomonnom))

- AgentDB.Wire.Error: a numeric code, its name and a description; what each code means is agent-db's. - [#1983](https://github.com/livekit/protocol/pull/1983) ([@theomonnom](https://github.com/theomonnom))
  AgentDB.Wire: Hello carries client_version; a frame is at most 16 MiB, both ways.

- auth: `VerifyWithKey` verifies a token with the algorithm its key picks, HS256 for a version 1 key and EdDSA for a version 2 key, and `NewAccessTokenWithPrivateKey` signs a token with EdDSA. `ParseAPIToken` accepts EdDSA tokens; `Verify` stays HS256 only. A version 2 token names its API key in the `kid` header and has the `typ` header `livekit-v2+jwt`, and `VerifyWithKey` refuses one that does not. Version 2 keys are not supported by any server yet, so do not use them - [#1985](https://github.com/livekit/protocol/pull/1985) ([@davidzhao](https://github.com/davidzhao))

- Tag `address` on `ClientInfo` as PII, so `logger.Proto` redacts the client IP - [#1999](https://github.com/livekit/protocol/pull/1999) ([@anunaym14](https://github.com/anunaym14))

- Dynacast support for data tracks. - [#1662](https://github.com/livekit/protocol/pull/1662) ([@ladvoc](https://github.com/ladvoc))

- Restore function-call metadata on field 7 for approval identities, resumable tool and delegation state, and provider metadata, keeping incompatible legacy field 6 reserved. - [#1885](https://github.com/livekit/protocol/pull/1885) ([@theomonnom](https://github.com/theomonnom))

- Add `utils/netguard`, a check that refuses internal and reserved addresses, for clients that connect to destinations a caller supplies: `IsBlockedIP`, `CheckHost`, `BlockInternal`, `NewDialControl`, `ParseCIDR`, and `ReportOnly` and `ReportOnlyContext`, which report what a check would refuse and let the connection go ahead. Existing packages are unchanged. - [#2004](https://github.com/livekit/protocol/pull/2004) ([@pksgit](https://github.com/pksgit))

- Raise the SIP header value cap from 1 KB to 4 KB so carrier headers like Twilio's `X-Twilio-CallToken` (Immutable Call Forwarding token with SHAKEN/STIR PASSporTs, >1 KB) pass `CreateSIPParticipant` validation - [#1750](https://github.com/livekit/protocol/pull/1750) ([@rkfshakti](https://github.com/rkfshakti))

- Preserve exact framework A2A task states and optional task labels in thread listings. - [#1885](https://github.com/livekit/protocol/pull/1885) ([@theomonnom](https://github.com/theomonnom))

- Add `TimeoutQueue.Oldest`, when the least recently reset item was reset, so a caller can sleep until it times out instead of polling - [#1988](https://github.com/livekit/protocol/pull/1988) ([@paulwe](https://github.com/paulwe))

- webhook: export `RedactSendError` for a host whose webhook owners are tenants. It gives the same text for a destination the dial guard refuses and one that does not resolve, and in any other error replaces each address in the private and reserved ranges that `BlockInternal` refuses. `SendError` itself is unchanged. `NewDialControl` is exported so a caller can add blocked and allowed ranges. The dial guard refuses any zoned address that is not explicitly allowed. An IPv4-mapped range in `blocked_cidrs` or `allowed_cidrs` matches as its IPv4 range, and one shorter than 96 bits is rejected. A blocked range also catches the IPv4 address that a NAT64, v4-compatible or 6to4 address embeds - [#2000](https://github.com/livekit/protocol/pull/2000) ([@anunaym14](https://github.com/anunaym14))

- Tag `whatsapp_biz_opaque_callback_data` on `DialWhatsAppCallRequest` and `AcceptWhatsAppCallRequest` as PII, so `logger.Proto` redacts it - [#1990](https://github.com/livekit/protocol/pull/1990) ([@anunaym14](https://github.com/anunaym14))

## 1.54.1

### Patch Changes

- Remove `FunctionCall.extra`: livekit-agents 1.7.0 to 1.8.8 fill it from their own `FunctionCall.extra` and fail to encode the session history. - [#1978](https://github.com/livekit/protocol/pull/1978) ([@theomonnom](https://github.com/theomonnom))

- agent_simulation: choose the persona's model per run - [#1968](https://github.com/livekit/protocol/pull/1968) ([@u9g](https://github.com/u9g))

- A `TimeoutQueue` iteration no longer revisits items reset during it, so resetting every item while iterating ends even when the clock has not moved - [#1981](https://github.com/livekit/protocol/pull/1981) ([@theomonnom](https://github.com/theomonnom))

## 1.54.0

### Minor Changes

- SIP inbound trunks: add validation of allowed_addresses and a new strict validation mode for MatchTrunkIter. - [#1961](https://github.com/livekit/protocol/pull/1961) ([@alexfish8](https://github.com/alexfish8))

### Patch Changes

- utils: CloneProtoRedacted no longer panics on unannotated scalar-valued maps - [#1951](https://github.com/livekit/protocol/pull/1951) ([@paulwe](https://github.com/paulwe))

- Add `lk.connector.requestTime` and `lk.connector.answerTime` connector participant attributes, with helpers to set and parse them - [#1956](https://github.com/livekit/protocol/pull/1956) ([@boks1971](https://github.com/boks1971))

- datatrack: size marshalled extensions from the extension list so a stale `ExtensionsSize` cannot corrupt the marshalled header. - [#1944](https://github.com/livekit/protocol/pull/1944) ([@boks1971](https://github.com/boks1971))
  datatrack: reset extensions on each `Unmarshal` and reject packets that repeat an extension ID.

- decodebudget: price protojson well-known types, extensions, numbers, escapes and maps, wire-type mismatches and dynamicpb destinations; cut Estimate's own allocation - [#1950](https://github.com/livekit/protocol/pull/1950) ([@paulwe](https://github.com/paulwe))

- guid: invalid IDs marshal to a sentinel and malformed input unmarshals to the zero ID instead of panicking - [#1952](https://github.com/livekit/protocol/pull/1952) ([@paulwe](https://github.com/paulwe))

- `utils.MetricsBatchBuilder.Merge` rejects out-of-range `str_data` indexes on 32-bit builds. - [#1946](https://github.com/livekit/protocol/pull/1946) ([@boks1971](https://github.com/boks1971))

- auth: UpdateFromPermission and MatchesPermission ignore agent, so a permission update cannot grant it - [#1962](https://github.com/livekit/protocol/pull/1962) ([@boks1971](https://github.com/boks1971))

- `rtputil.RTPConverter` returns a zero duration when the clock rate is 0. - [#1942](https://github.com/livekit/protocol/pull/1942) ([@boks1971](https://github.com/boks1971))

- `sdp.CodecsFromMediaDescription` builds the codec map once and returns each payload type once, even when the m= line repeats it. - [#1941](https://github.com/livekit/protocol/pull/1941) ([@boks1971](https://github.com/boks1971))
  `SDPFragment.PatchICECredentialAndCandidatesIntoSDP` adds the fragment's candidates only to the media section with the fragment's mid.

- `signalling.FromProtoSessionDescription` returns an empty description for a nil input, the same zero value that `ToProtoSessionDescription` maps to nil. - [#1943](https://github.com/livekit/protocol/pull/1943) ([@boks1971](https://github.com/boks1971))

- `SimulationRun.JobMetrics.Turn.entities`: each key-entity saying in the turn, with what the listener heard and whether it was recognized. - [#1894](https://github.com/livekit/protocol/pull/1894) ([@u9g](https://github.com/u9g))
  `SimulationRun.JobMetrics.Turn.item_id`: the agent's chat item id for the turn's first message, so a turn can link to its place in the stored transcript.

- Add `sip_source_call_id` to `CreateSIPParticipantRequest`, to forward the caller ID of a live inbound call (cloud only) - [#1960](https://github.com/livekit/protocol/pull/1960) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- Add the telemetry semantic-conventions registry under `otel/` - [#1866](https://github.com/livekit/protocol/pull/1866) ([@pblazej](https://github.com/pblazej))

- Group generated Python telemetry attribute values in plain classes while preserving string values. - [#1881](https://github.com/livekit/protocol/pull/1881) ([@pblazej](https://github.com/pblazej))

- Group generated TypeScript telemetry attribute values in const objects with matching union types. - [#1872](https://github.com/livekit/protocol/pull/1872) ([@lukasIO](https://github.com/lukasIO))

- webhook: bound each delivery attempt by default (10 s client timeout when none is set) and cap a `Retry-After` wait at `RetryWaitMax`. - [#1945](https://github.com/livekit/protocol/pull/1945) ([@boks1971](https://github.com/boks1971))
  webhook: mask userinfo and query values of the delivery URL in logs and send errors, log `http.StatusText` instead of the endpoint's status text, and cap the response head at 64 KiB.

## 1.53.4

### Patch Changes

- Add `AgentSessionEvent.SessionClosed`, sent when an agent session ends while its host keeps serving requests - [#1888](https://github.com/livekit/protocol/pull/1888) ([@u9g](https://github.com/u9g))

## 1.53.3

### Patch Changes

- AMD v2 in agent session events (`livekit_agent_session.proto`): `AmdCategory` adds `AMD_MACHINE_SCREENING` and `AMD_WAIT`, `AmdPrediction` adds the turn ID, the stage, and the inference time, and a new `AmdCompleted` event reports the final result and the last prediction once per AMD run. - [#1880](https://github.com/livekit/protocol/pull/1880) ([@chenghao-mou](https://github.com/chenghao-mou))

- agent_simulation: dispatch a simulation run to a named agent deployment - [#1932](https://github.com/livekit/protocol/pull/1932) ([@u9g](https://github.com/u9g))

## 1.53.2

### Patch Changes

- Add `Job.created_at`, `JobState.accepted_at`, `JobState.assigned_at` and `AgentDispatchState.trigger`, and the `lk.rtc.joinRequestTime` participant attribute - [#1929](https://github.com/livekit/protocol/pull/1929) ([@boks1971](https://github.com/boks1971))

- Add `UpdateJobStatus.join_timing`, the instants of an agent join on the worker's monotonic clock - [#1900](https://github.com/livekit/protocol/pull/1900) ([@boks1971](https://github.com/boks1971))

- `agentsobs` and `agentsv3obs` report agent join latency per job: the user arrival time, the join outcome, whether the join counts toward the latency figures, the attempts, and the total and attributable latency - [#1927](https://github.com/livekit/protocol/pull/1927) ([@boks1971](https://github.com/boks1971))

- decodebudget: move the protobuf/JSON decoding budgets to `utils/decodebudget` and add a calibrated decoded-allocation estimate (`MaxDecodedBytes`, `Estimate`, `ValidateProtoJSON`) - [#1920](https://github.com/livekit/protocol/pull/1920) ([@paulwe](https://github.com/paulwe))

- decodebudget: charge repeated occurrences of a singular message field against the merged message, closing a quadratic undercount - [#1921](https://github.com/livekit/protocol/pull/1921) ([@paulwe](https://github.com/paulwe))

- Replace `NodeStats.forward_scheduling_delay` with `NodeStats.forward_processing_per_write`, the mean forwarding work per write to a subscriber - [#1895](https://github.com/livekit/protocol/pull/1895) ([@boks1971](https://github.com/boks1971))

- hwstats: ignore LIVEKIT_CPU_REQUEST when measuring whole-host CPU - [#1904](https://github.com/livekit/protocol/pull/1904) ([@boks1971](https://github.com/boks1971))

- hwstats: add WithHostCPU option to measure whole-host CPU from /proc/stat - [#1903](https://github.com/livekit/protocol/pull/1903) ([@boks1971](https://github.com/boks1971))

- webhook: `ResourceURLNotifier.Stop(false)` waits for queued events to be sent, as `URLNotifier.Stop(false)` does - [#1901](https://github.com/livekit/protocol/pull/1901) ([@mnjalale](https://github.com/mnjalale))

- sdp: add CodecsFromSessionDescription and ParseFmtp helpers - [#1899](https://github.com/livekit/protocol/pull/1899) ([@anunaym14](https://github.com/anunaym14))

- agent_simulation: dial a phone number over SIP instead of dispatching an agent - [#1858](https://github.com/livekit/protocol/pull/1858) ([@u9g](https://github.com/u9g))

- Add `SIPDialtone` to select a regional dial tone on CreateSIPParticipant and TransferSIPParticipant; deprecate `play_dialtone` - [#1892](https://github.com/livekit/protocol/pull/1892) ([@dennwc](https://github.com/dennwc))

- sip: add `SIPMediaConfig.drop_audio_during_dtmf` to stop sending audio RTP while DTMF is sent - [#1907](https://github.com/livekit/protocol/pull/1907) ([@alexlivekit](https://github.com/alexlivekit))

- Add `lk.sip.pinEnteredTime` and `lk.sip.answerTime` SIP participant attributes, with helpers to set and parse them - [#1928](https://github.com/livekit/protocol/pull/1928) ([@boks1971](https://github.com/boks1971))

- SIP authentication: compare IP masks against remote address rather than From header. - [#1889](https://github.com/livekit/protocol/pull/1889) ([@alexfish8](https://github.com/alexfish8))

## 1.53.1

### Patch Changes

- Add `agent_job_pending` webhook event, `JS_CANCELLED` job status, and `JobState.reason` (including `JSR_RETRYING`) - [#1860](https://github.com/livekit/protocol/pull/1860) ([@erikhortsch](https://github.com/erikhortsch))

- Add `MigrateJobRequest.jobs`, the jobs a reconnecting agent worker still runs, as they were assigned - [#1893](https://github.com/livekit/protocol/pull/1893) ([@davidzhao](https://github.com/davidzhao))

- Add `livekit.agent.CloseReason`, the agent session close reasons, for agent evals. - [#1887](https://github.com/livekit/protocol/pull/1887) ([@jmcclanahan](https://github.com/jmcclanahan))

- Add `NodeStats.forward_scheduling_delay`, the p90 time from arrival to dequeue for packets that found their forwarder idle - [#1891](https://github.com/livekit/protocol/pull/1891) ([@boks1971](https://github.com/boks1971))

- Add session_summary to MetricsRecordingHeader, for agent evals. - [#1884](https://github.com/livekit/protocol/pull/1884) ([@jmcclanahan](https://github.com/jmcclanahan))

- `SimulationRun.JobMetrics`: how the call ended (`end_reason`), the simulated caller's languages (`caller_language`, `caller_listen_language`), the audio impairments applied to it (`impairments`), and `conversation.backchannel_count`. - [#1867](https://github.com/livekit/protocol/pull/1867) ([@u9g](https://github.com/u9g))

- `SimulationRun.Job.failure_reason`: a machine-readable cause for a failed simulation job, such as the agent never joining the room. - [#1867](https://github.com/livekit/protocol/pull/1867) ([@u9g](https://github.com/u9g))

- `SimulationRun.JobMetrics.Turn.text`: the words of each turn as the simulation's judges read them. - [#1867](https://github.com/livekit/protocol/pull/1867) ([@u9g](https://github.com/u9g))

## 1.53.0

### Minor Changes

- Agent threads, the durable conversation an agent has with a person across channels (`agent/livekit_agent_thread.proto`): `AgentThread` (the thread, its items as `ChatContext.ChatItem`) and `AgentTask` (background work an agent runs in it); the conversation tables in `livekit/agent/thread_schema_v1.sql`; `auth.AgentThreadGrant` under the `agentThread` claim (list and create by scope, read, write and delete by thread id, or every thread of the project with `all`); the `AT_` (thread) and `AST_` (agent stream) id prefixes in `utils/guid`. - [#1841](https://github.com/livekit/protocol/pull/1841) ([@theomonnom](https://github.com/theomonnom))

  The agent-db and thread services are internal gRPC in cloud-protocol, so `AgentDBService` and its Twirp code are removed; the public API is public-api-server. A database lives in its project's data region: `AgentDB.CreateRequest.region` is removed, `DumpRequest`/`DumpResponse` are now `ExportRequest`/`ExportResponse`, and AgentDB times are `google.protobuf.Timestamp` / `Duration`. A batch answers one result per statement, tagged with its 0-based `statement` index on `Columns`, `ColumnBatch` and `ExecResult`.

### Patch Changes

- Add `AgentEndpointGrant`, scoping calls to an agent's non-public HTTP endpoints - [#1728](https://github.com/livekit/protocol/pull/1728) ([@theomonnom](https://github.com/theomonnom))

- `configutil.Observable` gains `ObserveCurrent`, which replays the current config to late subscribers ordered against reloads; `NewAtomic*` use it. Implementations outside this package must add the method - [#1869](https://github.com/livekit/protocol/pull/1869) ([@paulwe](https://github.com/paulwe))

- Report full CPU load in hwstats.GetCPULoad when idle is 0 - [#1835](https://github.com/livekit/protocol/pull/1835) ([@boks1971](https://github.com/boks1971))

- Add data track packet client extensions - [#1834](https://github.com/livekit/protocol/pull/1834) ([@ladvoc](https://github.com/ladvoc))

- `egressobs.GetAudioOnly` reports `true` for v2 egress and replay requests with a `MediaSource` that has no video selector - [#1848](https://github.com/livekit/protocol/pull/1848) ([@milos-lk](https://github.com/milos-lk))

- `egressobs.GetAudioOnly` reports `true` for TrackComposite egress requests without a video track - [#1859](https://github.com/livekit/protocol/pull/1859) ([@erikhortsch](https://github.com/erikhortsch))

- `RTPForwarderState.dependency_descriptor_forwarder` (`DependencyDescriptorForwarderState`) carries the last dependency descriptor frame number a forwarder sent, so a migrated subscriber's frame numbers continue. - [#1855](https://github.com/livekit/protocol/pull/1855) ([@boks1971](https://github.com/boks1971))

- `FunctionCall.extra` (`map<string, string>`, like `ChatMessage.extra`): a function call's extra metadata, such as a delegation's task id and endpoint, survives the threads service. - [#1853](https://github.com/livekit/protocol/pull/1853) ([@theomonnom](https://github.com/theomonnom))

- Add fixed IDs for negotiated data channels - [#1871](https://github.com/livekit/protocol/pull/1871) ([@cnderrauber](https://github.com/cnderrauber))

- Keep loggers derived from medialogutils.OverrideLogger wrapped, so they still demote errors to warnings and report the right caller - [#1842](https://github.com/livekit/protocol/pull/1842) ([@anunaym14](https://github.com/anunaym14))

- Data track extension ID collision: intermediate step. - [#1825](https://github.com/livekit/protocol/pull/1825) ([@boks1971](https://github.com/boks1971))

- Add ringing_timeout_status to SIPInboundTrunkInfo & EvaluateSIPDispatchRulesResponse - [#1819](https://github.com/livekit/protocol/pull/1819) ([@alexlivekit](https://github.com/alexlivekit))

- agent_simulation: rename `SimulationRun.Sampling` to `SimulationRun.SamplingOptions`. Wire-compatible; the `sampling` fields keep their names and numbers. - [#1832](https://github.com/livekit/protocol/pull/1832) ([@u9g](https://github.com/u9g))

- Add sip.IsEmergencyNumber and provider_info on InternalCreateSIPParticipantRequest - [#1850](https://github.com/livekit/protocol/pull/1850) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- Add `ParseSIPNameAddr`, which validates a name-addr value and returns its user part, replacing `sip.URIUser` - [#1864](https://github.com/livekit/protocol/pull/1864) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- `AgentThread.GetItemsRequest.sort_order` (`AgentThread.SortOrder`): `DESC` lists a thread's items from the latest back, so a chat view can load its last page first and page up through older items. Thread listings page like the other lists: `page_token`, `limit` and `next_page_token` (strings: `livekit.agent` cannot use `TokenPagination`) replace `before`/`after`, and `GetTasks` pages too. In `thread_schema_v1.sql`, `items` and `tasks` gain `pos INTEGER PRIMARY KEY AUTOINCREMENT` (insertion order, never reused, so a page token never skips a row), `items` an index on `(lane, pos)`; `id` and `task_id` stay the upsert keys as `TEXT NOT NULL UNIQUE`. - [#1851](https://github.com/livekit/protocol/pull/1851) ([@theomonnom](https://github.com/theomonnom))

- Fix ResourceURLNotifier.QueueNotify keeping its lock after an error - [#1831](https://github.com/livekit/protocol/pull/1831) ([@boks1971](https://github.com/boks1971))

## 1.52.1

### Patch Changes

- Add `configutil.Derive` for narrowing an observable config onto a subtree - [#1795](https://github.com/livekit/protocol/pull/1795) ([@paulwe](https://github.com/paulwe))

- Add `configutil.NewStaticObserver`, which builds an `Observer` over an already-built config with no file to watch, for stubbing observable config in tests. `EmitConfigUpdate` now also stores the config it emits, so `Load` reflects an update pushed by hand. - [#1795](https://github.com/livekit/protocol/pull/1795) ([@paulwe](https://github.com/paulwe))

- Add `configutil.Validator`, an optional builder hook run on every config load after `InitDefaults`. A config that fails validation, or whose `InitDefaults` returns an error, now fails `NewObserver`; on reload the failure is logged and the previous config stays in effect. - [#1795](https://github.com/livekit/protocol/pull/1795) ([@paulwe](https://github.com/paulwe))

- `egressobs.GetAudioOnly` reports v2 `StartEgress` and replay export requests as audio-only when their Template or Web source sets `audio_only`. - [#1816](https://github.com/livekit/protocol/pull/1816) ([@milos-lk](https://github.com/milos-lk))

- Add FlexFEC stats to RTPStats - [#1818](https://github.com/livekit/protocol/pull/1818) ([@chenosaurus](https://github.com/chenosaurus))

- `logger.Config` implements `yaml.Marshaler`, so marshaling a `*Config` snapshots it under the same lock `Update` takes instead of reading fields alongside a concurrent update. - [#1813](https://github.com/livekit/protocol/pull/1813) ([@paulwe](https://github.com/paulwe))

- Update psrpc to v0.8.0 - [#1808](https://github.com/livekit/protocol/pull/1808) ([@paulwe](https://github.com/paulwe))

- agent_simulation: repeat scenarios within a run for pass@k / pass^k, and decide a scenario's verdict from a `Sampling.pass_rate` - [#1799](https://github.com/livekit/protocol/pull/1799) ([@u9g](https://github.com/u9g))

- Add `lk.sip.inviteTime` SIP participant attribute and agents `sip_invite_latency` reporter - [#1815](https://github.com/livekit/protocol/pull/1815) ([@paulwe](https://github.com/paulwe))

- Add `utils/leaftest`, which asserts that a package imports nothing beyond the standard library and an explicit allow list. `leaftest.Assert(t)` names the package from the working directory, so a guarded package's test carries no import path to keep in sync. Test-only imports are not counted. - [#1795](https://github.com/livekit/protocol/pull/1795) ([@paulwe](https://github.com/paulwe))

## 1.52.0

### Minor Changes

- Add new SIPAuthentication error codes. - [#1798](https://github.com/livekit/protocol/pull/1798) ([@alexfish8](https://github.com/alexfish8))

- Replace logger.WithTap with logger.WithTee, which duplicates every log entry to a caller-supplied zaputil.Tee. The tee's core is built from the level each derived logger resolves, so the copy follows component levels rather than carrying a level of its own. - [#1790](https://github.com/livekit/protocol/pull/1790) ([@paulwe](https://github.com/paulwe))

  Replace ZapLogger.WithMinLevel with WithComponentLeveler, which attaches a zaputil.ComponentLeveler to a branch of the logger tree. A leveler owns the per-component level and write-enabler cache for one configuration source and can only widen its parent, so a caller can resolve levels per (tenant, component) without rebuilding loggers on a config change. ZapLogger.Leveler exposes the leveler a branch resolves through, for use as the parent of a derived one.

### Patch Changes

- Add `AgentGrant.DispatchAdmin` - [#1744](https://github.com/livekit/protocol/pull/1744) ([@erikhortsch](https://github.com/erikhortsch))

- Add fuzz test for data track packet deserialization - [#1759](https://github.com/livekit/protocol/pull/1759) ([@ladvoc](https://github.com/ladvoc))

- Add a dotnet field to the ClientInfo to track community dotnet sdk usage - [#1789](https://github.com/livekit/protocol/pull/1789) ([@MaxHeimbrock](https://github.com/MaxHeimbrock))

- Move data track packet serialization from livekit package - [#1757](https://github.com/livekit/protocol/pull/1757) ([@ladvoc](https://github.com/ladvoc))

- Add flexfec-03 codec parameters and mime type helpers - [#1805](https://github.com/livekit/protocol/pull/1805) ([@chenosaurus](https://github.com/chenosaurus))

- Change GRPC code mapping for SIP 480/486 - [#1766](https://github.com/livekit/protocol/pull/1766) ([@ChelseaBradbury](https://github.com/ChelseaBradbury))

- Add psrpc bus compression settings to PSRPCConfig - [#1771](https://github.com/livekit/protocol/pull/1771) ([@paulwe](https://github.com/paulwe))

- sdp: harden SDPFragment.Unmarshal against out-of-range accesses - [#1767](https://github.com/livekit/protocol/pull/1767) ([@boks1971](https://github.com/boks1971))

- agent simulation: merge `accuracy_score` and `experience_score` into a single `overall_score` on `SimulationRun.JobMetrics` and `SimulationRun.RunMetrics`; the old field numbers and names are reserved. - [#1800](https://github.com/livekit/protocol/pull/1800) ([@u9g](https://github.com/u9g))

- Add `SimulationRun.CI` — the provider, commit, ref, pull request, run URL, and actor of the pipeline that started a run — to `SimulationRun.Create.Request` and to `SimulationRun`, so the dashboard can link a run back to the CI job that produced it. - [#1758](https://github.com/livekit/protocol/pull/1758) ([@u9g](https://github.com/u9g))

- Add name field to the phone numbers. - [#1781](https://github.com/livekit/protocol/pull/1781) ([@dennwc](https://github.com/dennwc))

- Add separate inbound and outbound statuses for phone numbers. - [#1784](https://github.com/livekit/protocol/pull/1784) ([@dennwc](https://github.com/dennwc))

- Report SIP transfer failures with a SIPTransferError detail on the error - [#1782](https://github.com/livekit/protocol/pull/1782) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- sip: fix panic in EvaluateDispatchRule on an empty From user part - [#1768](https://github.com/livekit/protocol/pull/1768) ([@hechen-eng](https://github.com/hechen-eng))

## 1.51.0

### Minor Changes

- egress v2: add `passthrough` to the `encoding` oneof on `StartEgressRequest` and `ExportReplayRequest`; remove the unused `EgressHandler.UpdateEgress` RPC and the `livekit.UpdateEgressRequest` message - [#1716](https://github.com/livekit/protocol/pull/1716) ([@frostbyte73](https://github.com/frostbyte73))

- add `RoomEndReason` enum and report it on room-ended telemetry: `AnalyticsEvent.room_end_reason` and `WebhookEvent.room_end_reason` now say why a room ended (`ROOM_END_API_DELETE`, `ROOM_END_IDLE_TIMEOUT`, `ROOM_END_SERVER_SHUTDOWN`, `ROOM_END_SUPERSEDED`, `ROOM_END_OPEN_FAILED`), so room-end volume can be broken down by cause the way participant disconnects already are - [#1748](https://github.com/livekit/protocol/pull/1748) ([@paulwe](https://github.com/paulwe))

- `TransferSIPParticipant` now returns `TransferSIPParticipantResponse` instead of `google.protobuf.Empty`, carrying the transfer id, status, a new `SIPTransferReason` and the SIP status when the outcome came from a SIP response. `SIPTransferInfo` gains the same `reason`. This changes the generated method signature: a transfer that reports a non-successful status without an error means the transfer did not complete. - [#1730](https://github.com/livekit/protocol/pull/1730) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- Moved egress passthrough option to an encoding preset. - [#1718](https://github.com/livekit/protocol/pull/1718) ([@frostbyte73](https://github.com/frostbyte73))

### Patch Changes

- Add `agent_job_started` / `agent_job_ended` webhook events and a `job` field on `WebhookEvent` - [#1711](https://github.com/livekit/protocol/pull/1711) ([@erikhortsch](https://github.com/erikhortsch))

- `utils/list`: mutations involving a node the list does not own — removing or moving an unlinked node, inserting an already-linked node, or inserting relative to an unlinked mark — are now no-ops, as in `container/list`. Previously an unlinked node's zeroed hook made `Remove`/`MoveToFront`/`MoveToBack` clear the list's head and tail, silently stranding every remaining element, and re-inserting a linked node forked the list. - [#1753](https://github.com/livekit/protocol/pull/1753) ([@paulwe](https://github.com/paulwe))

- `utils.Promise` gains `Then(func(T, error))`, registering a callback to run when the promise resolves. Callbacks run on the goroutine that calls `Resolve`, in registration order; registering on an already-resolved promise runs the callback inline on the caller. `NewPromise` no longer allocates the done channel up front — `Done()` already created it lazily. - [#1747](https://github.com/livekit/protocol/pull/1747) ([@paulwe](https://github.com/paulwe))

- Add an `error_code` label to the `livekit_psrpc_error_total` metric. - [#1699](https://github.com/livekit/protocol/pull/1699) ([@paulwe](https://github.com/paulwe))

- Add realtime (speech-to-speech) reporter methods to gatewayobs, regenerated from cloud-observability schema/gateway.yaml realtime billing columns (#502). - [#1663](https://github.com/livekit/protocol/pull/1663) ([@russellmartin-livekit](https://github.com/russellmartin-livekit))

- agent simulation: add `conciseness` and `conversation_progression` to `SimulationRun.RunMetrics` - [#1742](https://github.com/livekit/protocol/pull/1742) ([@u9g](https://github.com/u9g))

- Add `background_noise`, `low_quality_microphone`, and `packet_loss` to `SimulationRun.Create.Request`, so an audio simulation run can impair the simulated user's audio. - [#1723](https://github.com/livekit/protocol/pull/1723) ([@u9g](https://github.com/u9g))

- Add `to_user_override` to `CreateSIPParticipantRequest` to override the user part of the `To` header, and warn when `To`/`Via` are set in the SIP headers map. - [#1717](https://github.com/livekit/protocol/pull/1717) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- Remove extraneous format specifier from log string. - [#1682](https://github.com/livekit/protocol/pull/1682) ([@alexfish8](https://github.com/alexfish8))

- Move the config observer into utils/configutil and drop the stuttering Config prefix. utils.ConfigObserver, utils.ConfigBuilder, utils.ConfigDefaulter and utils.NewConfigObserver remain as aliases. - [#1712](https://github.com/livekit/protocol/pull/1712) ([@paulwe](https://github.com/paulwe))

- Track holder goroutines of stuck locks (all RWMutex readers up to 8) and resolve their current stacks - [#1701](https://github.com/livekit/protocol/pull/1701) ([@erikhortsch](https://github.com/erikhortsch))

- Add data track subscription to sync state - [#1703](https://github.com/livekit/protocol/pull/1703) ([@boks1971](https://github.com/boks1971))

## 1.50.4

### Patch Changes

- feat: add simulation/redaction fields to MetricsRecordingHeader - [#1679](https://github.com/livekit/protocol/pull/1679) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.50.3

### Patch Changes

- agent simulation: homogenizes Turn/Job/Run LLM/TTS/STT/Conversation metrics shapes - [#1673](https://github.com/livekit/protocol/pull/1673) ([@Bobronium](https://github.com/Bobronium))

## 1.50.2

## 1.50.1

### Patch Changes

- Fix recursive call to CreateSIPInboundTrunkRequest.ValidateResult. - [#1669](https://github.com/livekit/protocol/pull/1669) ([@alexfish8](https://github.com/alexfish8))

- agent simulation JobMetrics: add TTS.cer, add STT/TTS words/chars counts, replace `jobs_failed` with `jobs_measured` - [#1670](https://github.com/livekit/protocol/pull/1670) ([@Bobronium](https://github.com/Bobronium))

## 1.50.0

### Minor Changes

- agent: add `llm_node_tps` and `llm_node_ttfs` to `MetricsReport`, and an `AgentFalseInterruption` event to `AgentSessionEvent` - [#1661](https://github.com/livekit/protocol/pull/1661) ([@Bobronium](https://github.com/Bobronium))

- agent_simulations: add JobMetrics/RunMetrics to SimulationRun — per-job quality metrics grouped by - [#1644](https://github.com/livekit/protocol/pull/1644) ([@Bobronium](https://github.com/Bobronium))
  pipeline stage (stt/llm/tts/conversation, plus a per-turn timeline and headline
  accuracy/experience scores) and run-level aggregates. Unset optional fields mean "not measured";

- Add validation method variants that include information about soft errors. - [#1667](https://github.com/livekit/protocol/pull/1667) ([@alexfish8](https://github.com/alexfish8))

### Patch Changes

- add redaction flag in Job - [#1657](https://github.com/livekit/protocol/pull/1657) ([@chenghao-mou](https://github.com/chenghao-mou))

- Add wait_until_answered to ConnectWhatsAppCallRequest. - [#1653](https://github.com/livekit/protocol/pull/1653) ([@anunaym14](https://github.com/anunaym14))

- Relax SIP codec validation. - [#1656](https://github.com/livekit/protocol/pull/1656) ([@dennwc](https://github.com/dennwc))

## 1.49.0

### Minor Changes

- Support cloud agent attributes in CRUD operations - [#1636](https://github.com/livekit/protocol/pull/1636) ([@rektdeckard](https://github.com/rektdeckard))

### Patch Changes

- Relax SIP outbound validation to support carriers. - [#1611](https://github.com/livekit/protocol/pull/1611) ([@dennwc](https://github.com/dennwc))

## 1.48.2

### Patch Changes

- Enabling soft fail for sip validation - [#1650](https://github.com/livekit/protocol/pull/1650) ([@alexlivekit](https://github.com/alexlivekit))

- Use camel case log name in `DataBlobKey` - [#1649](https://github.com/livekit/protocol/pull/1649) ([@ladvoc](https://github.com/ladvoc))

## 1.48.1

### Patch Changes

- Data track schema metadata and storage - [#1553](https://github.com/livekit/protocol/pull/1553) ([@ladvoc](https://github.com/ladvoc))

## 1.48.0

### Minor Changes

- Add PTF_USER_DATA to the PacketTrailerFeature enum for arbitrary per-frame user data. - [#1639](https://github.com/livekit/protocol/pull/1639) ([@chenosaurus](https://github.com/chenosaurus))

- Introduce a participant RPC protobuf registry for well-known LiveKit RPCs. - [#1618](https://github.com/livekit/protocol/pull/1618) ([@dennwc](https://github.com/dennwc))

- Add codec config to inbound and outbound SIP trunks. - [#1620](https://github.com/livekit/protocol/pull/1620) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add capabilities to ParticipantInfo - [#1637](https://github.com/livekit/protocol/pull/1637) ([@1egoman](https://github.com/1egoman))

- agent dev protocol to send down ServerInfo - [#1638](https://github.com/livekit/protocol/pull/1638) ([@davidzhao](https://github.com/davidzhao))

## 1.47.0

### Minor Changes

- agent simulation: add SimulationMode to the Create request and run info, so a - [#1627](https://github.com/livekit/protocol/pull/1627) ([@Bobronium](https://github.com/Bobronium))
  run can request audio mode. Unspecified stays TEXT, so existing callers are
  unaffected.

## 1.46.8

## 1.46.7

### Patch Changes

- Add a feature map to internal SIPCall. - [#1615](https://github.com/livekit/protocol/pull/1615) ([@dennwc](https://github.com/dennwc))

## 1.46.6

### Patch Changes

- Add prometheus metrics to ConfigObserver - [#1602](https://github.com/livekit/protocol/pull/1602) ([@fede1024](https://github.com/fede1024))

## 1.46.5

### Patch Changes

- feat(inference): add default thresholds in session created message - [#1598](https://github.com/livekit/protocol/pull/1598) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.46.4

## 1.46.3

### Patch Changes

- Add custom event protobuf for agent remote session - [#1588](https://github.com/livekit/protocol/pull/1588) ([@toubatbrian](https://github.com/toubatbrian))

## 1.46.2

### Patch Changes

- Allow specifying exact To header and request line for SIP outbound. - [#1577](https://github.com/livekit/protocol/pull/1577) ([@dennwc](https://github.com/dennwc))

## 1.46.1

### Patch Changes

- feat(agents): add function call start event - [#1571](https://github.com/livekit/protocol/pull/1571) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.46.0

### Minor Changes

- Adding ability to specify media timeout per CreateSIPParticipant request and per Dispatch Rule. - [#1534](https://github.com/livekit/protocol/pull/1534) ([@alexlivekit](https://github.com/alexlivekit))

### Patch Changes

- feat(eot): add eot prediction event and usage - [#1566](https://github.com/livekit/protocol/pull/1566) ([@chenghao-mou](https://github.com/chenghao-mou))

- Adding a test for EvaluateDispatchRule - [#1555](https://github.com/livekit/protocol/pull/1555) ([@alexlivekit](https://github.com/alexlivekit))

- Wrap SIP validation errors with typed psrpc codes (`InvalidArgument` for unsupported dispatch rule and inbound trunk auth, `FailedPrecondition` for outbound trunk missing numbers) so Twirp surfaces them as 4xx instead of 500. Also fix `SIPStatus.GRPCStatus()` fallback ladder which compared the wrong variable. - [#1565](https://github.com/livekit/protocol/pull/1565) ([@hechen-eng](https://github.com/hechen-eng))

- Fix SIP trunk-level MediaEncryption being silently dropped on outbound and inbound calls. The early `req.Upgrade()` / `rule.Upgrade()` calls pinned `Media.Encryption` to the (legacy) request/rule field before the trunk's MediaEncryption was merged, causing INVITEs to omit SRTP when only the trunk had it configured. - [#1540](https://github.com/livekit/protocol/pull/1540) ([@hechen-eng](https://github.com/hechen-eng))

- Add optional authentication realm to SIPInboundTrunk. - [#1558](https://github.com/livekit/protocol/pull/1558) ([@dennwc](https://github.com/dennwc))

## 1.45.8

### Patch Changes

- Allow setting a list of SIP codecs for SDP. - [#1530](https://github.com/livekit/protocol/pull/1530) ([@dennwc](https://github.com/dennwc))

- fix: ensure we don't reject tokens on unknown fields - [#1536](https://github.com/livekit/protocol/pull/1536) ([@davidzhao](https://github.com/davidzhao))

## 1.45.7

### Patch Changes

- feat(agents): add session events for amd - [#1526](https://github.com/livekit/protocol/pull/1526) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.45.6

### Patch Changes

- Add turn detection protobufs - [#1485](https://github.com/livekit/protocol/pull/1485) ([@chenghao-mou](https://github.com/chenghao-mou))

- fix change set for eot changes - [#1515](https://github.com/livekit/protocol/pull/1515) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.45.5

## 1.45.4

## 1.45.3

### Patch Changes

- Add SUSPENDED node state. - [#1486](https://github.com/livekit/protocol/pull/1486) ([@boks1971](https://github.com/boks1971))

## 1.45.2

## 1.45.1

### Patch Changes

- Dropping use of an affinity function in CreateSIPParticipant - [#1456](https://github.com/livekit/protocol/pull/1456) ([@alexlivekit](https://github.com/alexlivekit))

## 1.45.0

### Minor Changes

- Add PayloadTrailerFeature to TrackInfo and AddTrackRequest - [#1438](https://github.com/livekit/protocol/pull/1438) ([@chenosaurus](https://github.com/chenosaurus))

### Patch Changes

- Added NoRandomness field to individual dispatch rule" - [#1426](https://github.com/livekit/protocol/pull/1426) ([@alexlivekit](https://github.com/alexlivekit))

## 1.44.1

### Patch Changes

- update text message protocol for http endpoints - [#1407](https://github.com/livekit/protocol/pull/1407) ([@longcw](https://github.com/longcw))

- Adding feature_flags field to InternalTransferSIPParticipantRequest, InternalCreateSIPParticipantRequest, and EvaluateSIPDispatchRulesResponse - [#1382](https://github.com/livekit/protocol/pull/1382) ([@alexlivekit](https://github.com/alexlivekit))

## 1.44.0

### Minor Changes

- Add numbers field to SIPDispatchRuleInfo for filtering calls by called number - [#1351](https://github.com/livekit/protocol/pull/1351) ([@civilcoder55](https://github.com/civilcoder55))

### Patch Changes

- Add auto_subscribe_data_track to StartSession. - [#1366](https://github.com/livekit/protocol/pull/1366) ([@boks1971](https://github.com/boks1971))

- Add TextMessageRequest and TextMessageResponse - [#1349](https://github.com/livekit/protocol/pull/1349) ([@longcw](https://github.com/longcw))

- Add featureinfo nested field for reporting noise cancellation feature specific metadata - [#1367](https://github.com/livekit/protocol/pull/1367) ([@1egoman](https://github.com/1egoman))

- Option to control auto subscribe of data tracks. - [#1365](https://github.com/livekit/protocol/pull/1365) ([@boks1971](https://github.com/boks1971))

- Changing the wording on duplicate dispatch rule error message - [#1343](https://github.com/livekit/protocol/pull/1343) ([@alexlivekit](https://github.com/alexlivekit))

- Allow passing ClientParams to SIP RPC client. - [#1356](https://github.com/livekit/protocol/pull/1356) ([@dennwc](https://github.com/dennwc))

- Add project ID to internal SIPCall info. - [#1346](https://github.com/livekit/protocol/pull/1346) ([@dennwc](https://github.com/dennwc))

- Add helpers for tracing attributes. - [#1363](https://github.com/livekit/protocol/pull/1363) ([@dennwc](https://github.com/dennwc))

- Add helper for setting Jaeger tracing. - [#1355](https://github.com/livekit/protocol/pull/1355) ([@dennwc](https://github.com/dennwc))

- Store repair ssrc in TrackInfo for migration purposes. - [#1348](https://github.com/livekit/protocol/pull/1348) ([@boks1971](https://github.com/boks1971))

## 1.43.4

### Patch Changes

- add tags to agent recording proto - [#1328](https://github.com/livekit/protocol/pull/1328) ([@paulwe](https://github.com/paulwe))

## 1.43.3

### Patch Changes

- Data tracks initial protocol definition. - [#1327](https://github.com/livekit/protocol/pull/1327) ([@boks1971](https://github.com/boks1971))

- Cancellation counts for join/publish/subscribe. - [#1321](https://github.com/livekit/protocol/pull/1321) ([@boks1971](https://github.com/boks1971))

- Add ai coustics feature usage - [#1324](https://github.com/livekit/protocol/pull/1324) ([@lukasIO](https://github.com/lukasIO))

## 1.43.2

## 1.43.1

### Patch Changes

- add option to only use IPv4 for webhooks - [#1296](https://github.com/livekit/protocol/pull/1296) ([@davidzhao](https://github.com/davidzhao))

- Redact metadata, attribute, participant name from logs. - [#1309](https://github.com/livekit/protocol/pull/1309) ([@boks1971](https://github.com/boks1971))

- Adding more SIP return codes and updating SIP-to-grpc return code mapping - [#1305](https://github.com/livekit/protocol/pull/1305) ([@alexlivekit](https://github.com/alexlivekit))

- Switch to new header validation for SIP commands - [#1279](https://github.com/livekit/protocol/pull/1279) ([@alexlivekit](https://github.com/alexlivekit))

## 1.43.0

### Patch Changes

- Added warning prints to SIP headers - [#1238](https://github.com/livekit/protocol/pull/1238) ([@alexlivekit](https://github.com/alexlivekit))

- removed observability field - [#1294](https://github.com/livekit/protocol/pull/1294) ([@davidzhao](https://github.com/davidzhao))

## 1.42.2

### Patch Changes

- Include mid in SessionDescription - [#1257](https://github.com/livekit/protocol/pull/1257) ([@lukasIO](https://github.com/lukasIO))

## 1.42.1

## 1.42.0

### Minor Changes

- rename ListUpdate "del" field to "rename" - [#1203](https://github.com/livekit/protocol/pull/1203) ([@rektdeckard](https://github.com/rektdeckard))

- Utilities for phone number functionality - [#1206](https://github.com/livekit/protocol/pull/1206) ([@nishadmusthafa](https://github.com/nishadmusthafa))

- Adding a call_context field to SIPCallInfo - [#1188](https://github.com/livekit/protocol/pull/1188) ([@nishadmusthafa](https://github.com/nishadmusthafa))

- Added DisplayName field to CreateSIPParticipantRequest - [#1216](https://github.com/livekit/protocol/pull/1216) ([@alexlivekit](https://github.com/alexlivekit))

### Patch Changes

- Adding get and update apis for livekit phone numbers - [#1179](https://github.com/livekit/protocol/pull/1179) ([@nishadmusthafa](https://github.com/nishadmusthafa))

- allow credentials to be stored in SIP tokens - [#1213](https://github.com/livekit/protocol/pull/1213) ([@davidzhao](https://github.com/davidzhao))

- Unifying data types for phone numbers - [#1190](https://github.com/livekit/protocol/pull/1190) ([@nishadmusthafa](https://github.com/nishadmusthafa))

- Adding an rpc to record call context using SipCallInfo - [#1189](https://github.com/livekit/protocol/pull/1189) ([@nishadmusthafa](https://github.com/nishadmusthafa))

## 1.41.0

### Minor Changes

- Adding public apis for Livekit Phone Numbers feature - [#1146](https://github.com/livekit/protocol/pull/1146) ([@nishadmusthafa](https://github.com/nishadmusthafa))

- Add encryption metadata for data packets - [#1127](https://github.com/livekit/protocol/pull/1127) ([@lukasIO](https://github.com/lukasIO))

- Use OpenTelemetry types. Pass tracer options. - [#1177](https://github.com/livekit/protocol/pull/1177) ([@dennwc](https://github.com/dennwc))

- Add a Name helper for SIPTransport. - [#1175](https://github.com/livekit/protocol/pull/1175) ([@dennwc](https://github.com/dennwc))

## 1.40.0

### Minor Changes

- Adding SIP Protocol generated call id to SipCall - [#1119](https://github.com/livekit/protocol/pull/1119) ([@nishadmusthafa](https://github.com/nishadmusthafa))

### Patch Changes

- Store SDP cid in TrackInfo. - [#1164](https://github.com/livekit/protocol/pull/1164) ([@boks1971](https://github.com/boks1971))

- Support per simulcast codec layers. - [#1157](https://github.com/livekit/protocol/pull/1157) ([@boks1971](https://github.com/boks1971))

- Add webhook for aborted participant connection. - [#1166](https://github.com/livekit/protocol/pull/1166) ([@boks1971](https://github.com/boks1971))

- Go SDK support for chat messages. - [#1147](https://github.com/livekit/protocol/pull/1147) ([@dennwc](https://github.com/dennwc))

- Go SDK support for stream data messages. - [#1148](https://github.com/livekit/protocol/pull/1148) ([@dennwc](https://github.com/dennwc))

- Updating how ListSIPInboundTrunkRequest filtering occurs by normalising phone number that are being compared - [#1126](https://github.com/livekit/protocol/pull/1126) ([@nishadmusthafa](https://github.com/nishadmusthafa))

- add hash function to generate common guid - [#1163](https://github.com/livekit/protocol/pull/1163) ([@paulwe](https://github.com/paulwe))

- Allow adding, removing items and clearing list fields. - [#1142](https://github.com/livekit/protocol/pull/1142) ([@dennwc](https://github.com/dennwc))

- Allow clients to specify video layers mode. - [#1158](https://github.com/livekit/protocol/pull/1158) ([@boks1971](https://github.com/boks1971))

## 1.39.3

## 1.39.2

## 1.39.1

### Patch Changes

- adding detailed responses to the trunk match logic which can help with decisions on blocking - [#1101](https://github.com/livekit/protocol/pull/1101) ([@nishadmusthafa](https://github.com/nishadmusthafa))

- E2E reliability for data channel - [#1099](https://github.com/livekit/protocol/pull/1099) ([@cnderrauber](https://github.com/cnderrauber))

- ensure access token do not contain sensitive credentials - [#1097](https://github.com/livekit/protocol/pull/1097) ([@davidzhao](https://github.com/davidzhao))

- WHIP internal signalling to be able to support WHIP in OSS. - [#1091](https://github.com/livekit/protocol/pull/1091) ([@boks1971](https://github.com/boks1971))

## 1.39.0

### Patch Changes

- Add a MEDIA_FAILURE disconnect reason. - [#1085](https://github.com/livekit/protocol/pull/1085) ([@dennwc](https://github.com/dennwc))

## 1.38.0

### Minor Changes

- feat: MoveParticipant API - [#1065](https://github.com/livekit/protocol/pull/1065) ([@cnderrauber](https://github.com/cnderrauber))

## 1.37.1

### Patch Changes

- Deprecate explicit AddTrackRequest fields that can be read from AudioTrackFeatures - [#1058](https://github.com/livekit/protocol/pull/1058) ([@lukasIO](https://github.com/lukasIO))

- Add PreconnectBuffer to AudioTrackFeatures, add AudioTrackFeatures to AddTrackRequest - [#1057](https://github.com/livekit/protocol/pull/1057) ([@lukasIO](https://github.com/lukasIO))

## 1.37.0

### Minor Changes

- Allow updating SIP media encryption. - [#1047](https://github.com/livekit/protocol/pull/1047) ([@dennwc](https://github.com/dennwc))

- Add helper to get SIP call status from an error. - [#1028](https://github.com/livekit/protocol/pull/1028) ([@dennwc](https://github.com/dennwc))

- Add timeout parameter to SIP transfer API. - [#1036](https://github.com/livekit/protocol/pull/1036) ([@dennwc](https://github.com/dennwc))

- Fix SIP update when replacing array fields. - [#1038](https://github.com/livekit/protocol/pull/1038) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add CONNECTION_TIMEOUT disconnect reason - [#1037](https://github.com/livekit/protocol/pull/1037) ([@boks1971](https://github.com/boks1971))

- Add rate for memory use and total. - [#1030](https://github.com/livekit/protocol/pull/1030) ([@boks1971](https://github.com/boks1971))

- Revert cid changes. - [#1029](https://github.com/livekit/protocol/pull/1029) ([@boks1971](https://github.com/boks1971))

- Use cgroup for memory stats. - [#1031](https://github.com/livekit/protocol/pull/1031) ([@boks1971](https://github.com/boks1971))

- Allow '\_' in SIP headers. - [#1048](https://github.com/livekit/protocol/pull/1048) ([@dennwc](https://github.com/dennwc))

- Add more fields to CodecInfo. - [#1024](https://github.com/livekit/protocol/pull/1024) ([@boks1971](https://github.com/boks1971))

- Add client info enum value for unreal - [#1032](https://github.com/livekit/protocol/pull/1032) ([@bcherry](https://github.com/bcherry))

- Rework node stats to split out rate metrics into its own shape. - [#1023](https://github.com/livekit/protocol/pull/1023) ([@boks1971](https://github.com/boks1971))

## 1.36.1

### Patch Changes

- Remove unused kinds - [#1020](https://github.com/livekit/protocol/pull/1020) ([@cnderrauber](https://github.com/cnderrauber))

- Refine backup codec policy - [#1022](https://github.com/livekit/protocol/pull/1022) ([@cnderrauber](https://github.com/cnderrauber))

## 1.36.0

### Minor Changes

- add cloud agents - [#1010](https://github.com/livekit/protocol/pull/1010) ([@real-danm](https://github.com/real-danm))

- sdp.go: add helper functions for simulcast and trackId - [#1018](https://github.com/livekit/protocol/pull/1018) ([@anunaym14](https://github.com/anunaym14))

- Update API for SIP. - [#869](https://github.com/livekit/protocol/pull/869) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Fix incremental SIP dispatch rule update. - [#1014](https://github.com/livekit/protocol/pull/1014) ([@dennwc](https://github.com/dennwc))

## 1.35.0

### Minor Changes

- Add ForwardParticipant to room service - [#1011](https://github.com/livekit/protocol/pull/1011) ([@cnderrauber](https://github.com/cnderrauber))

- Move SIP call dispatch info into s separate type. - [#989](https://github.com/livekit/protocol/pull/989) ([@dennwc](https://github.com/dennwc))

- Handle SIP hostname in address filters. Expose attribute. - [#987](https://github.com/livekit/protocol/pull/987) ([@dennwc](https://github.com/dennwc))

- Expose and improve SIP number normalization. - [#986](https://github.com/livekit/protocol/pull/986) ([@dennwc](https://github.com/dennwc))

- More analytics fields for SIPCallInfo. - [#984](https://github.com/livekit/protocol/pull/984) ([@dennwc](https://github.com/dennwc))

## 1.34.0

### Minor Changes

- Allow passing all SIP trunk options in CreateSIPParticipant. - [#961](https://github.com/livekit/protocol/pull/961) ([@dennwc](https://github.com/dennwc))

- Add egress audio mixing options - [#978](https://github.com/livekit/protocol/pull/978) ([@frostbyte73](https://github.com/frostbyte73))

- Expose hooks for SIP trunk and rule matching. - [#983](https://github.com/livekit/protocol/pull/983) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Fix iteration over empty and unsorted records. - [#971](https://github.com/livekit/protocol/pull/971) ([@dennwc](https://github.com/dennwc))

- Remove SIP outbound number normalization for Telnyx. - [#969](https://github.com/livekit/protocol/pull/969) ([@dennwc](https://github.com/dennwc))

- Remove SIP outbound number normalization for Telnyx. - [#982](https://github.com/livekit/protocol/pull/982) ([@dennwc](https://github.com/dennwc))

## 1.33.0

### Minor Changes

- Use SIP statuses as Go and gRPC errors. - [#960](https://github.com/livekit/protocol/pull/960) ([@dennwc](https://github.com/dennwc))

- Add flag to make CreateSIPParticipant synchronous. - [#952](https://github.com/livekit/protocol/pull/952) ([@dennwc](https://github.com/dennwc))

- Add Twirp options to preserve error details and client timeouts. - [#963](https://github.com/livekit/protocol/pull/963) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add a workaround for invalid IP masks in SIP. - [#956](https://github.com/livekit/protocol/pull/956) ([@dennwc](https://github.com/dennwc))

- Add backup codec policy to AddTrackRequest - [#947](https://github.com/livekit/protocol/pull/947) ([@cnderrauber](https://github.com/cnderrauber))

## 1.32.1

### Patch Changes

- Add nonce to SendDataRequest #953 - [#954](https://github.com/livekit/protocol/pull/954) ([@lukasIO](https://github.com/lukasIO))

## 1.32.0

### Minor Changes

- Use iterators in SIP. - [#943](https://github.com/livekit/protocol/pull/943) ([@dennwc](https://github.com/dennwc))

## 1.31.0

### Minor Changes

- Add media encryption options for SIP. - [#892](https://github.com/livekit/protocol/pull/892) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- include room preset/config in SIP tokens - [#932](https://github.com/livekit/protocol/pull/932) ([@davidzhao](https://github.com/davidzhao))

## 1.30.0

### Minor Changes

- Add filters to SIP list APIs. - [#913](https://github.com/livekit/protocol/pull/913) ([@dennwc](https://github.com/dennwc))

- Add headers for SIP call transfer. - [#926](https://github.com/livekit/protocol/pull/926) ([@dennwc](https://github.com/dennwc))

- Add headers for CreateSipParticipant - [#911](https://github.com/livekit/protocol/pull/911) ([@s-hamdananwar](https://github.com/s-hamdananwar))

- Allow mapping all SIP headers to attributes. - [#920](https://github.com/livekit/protocol/pull/920) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Allow SIP inbound to specify room configuration - [#923](https://github.com/livekit/protocol/pull/923) ([@davidzhao](https://github.com/davidzhao))

- Relax SIP header validation. - [#925](https://github.com/livekit/protocol/pull/925) ([@dennwc](https://github.com/dennwc))

## 1.29.4

## 1.29.3

## 1.29.2

### Patch Changes

- Revert back to Go 1.22 - [#905](https://github.com/livekit/protocol/pull/905) ([@davidzhao](https://github.com/davidzhao))

## 1.29.1

## 1.29.0

### Minor Changes

- Add DataStream support - [#871](https://github.com/livekit/protocol/pull/871) ([@lukasIO](https://github.com/lukasIO))

## 1.28.1

## 1.28.0

### Minor Changes

- Add disconnect reason for SIP failures. - [#845](https://github.com/livekit/protocol/pull/845) ([@dennwc](https://github.com/dennwc))

- Map participant attributes to SIP headers. - [#893](https://github.com/livekit/protocol/pull/893) ([@dennwc](https://github.com/dennwc))

- Allow setting number for SIP outbound. - [#891](https://github.com/livekit/protocol/pull/891) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Annotate SIP errors with Twirp codes. - [#879](https://github.com/livekit/protocol/pull/879) ([@dennwc](https://github.com/dennwc))

- Fix port type for SIPUri. - [#882](https://github.com/livekit/protocol/pull/882) ([@dennwc](https://github.com/dennwc))

- Require number, CIDR or auth for SIP inbound. - [#890](https://github.com/livekit/protocol/pull/890) ([@dennwc](https://github.com/dennwc))

## 1.27.1

### Patch Changes

- Add extra fields to SIP analytics events - [#872](https://github.com/livekit/protocol/pull/872) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.27.0

### Minor Changes

- Support for room configuration and agent dispatches - [#864](https://github.com/livekit/protocol/pull/864) ([@davidzhao](https://github.com/davidzhao))

### Patch Changes

- added manifest details to egress info - [#862](https://github.com/livekit/protocol/pull/862) ([@frostbyte73](https://github.com/frostbyte73))

- Type safe IP checks for SIP Trunks. - [#857](https://github.com/livekit/protocol/pull/857) ([@dennwc](https://github.com/dennwc))

- enable krisp SIP setting - [#866](https://github.com/livekit/protocol/pull/866) ([@frostbyte73](https://github.com/frostbyte73))

## 1.26.0

### Minor Changes

- allow Agents to pass through initial attributes - [#852](https://github.com/livekit/protocol/pull/852) ([@davidzhao](https://github.com/davidzhao))

## 1.25.0

### Minor Changes

- Add ringing timeout and max call duration setting for SIP. - [#844](https://github.com/livekit/protocol/pull/844) ([@dennwc](https://github.com/dennwc))

## 1.24.0

### Minor Changes

- Add disconnect reasons for SIP. - [#828](https://github.com/livekit/protocol/pull/828) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add missing SIP status attribute. - [#833](https://github.com/livekit/protocol/pull/833) ([@dennwc](https://github.com/dennwc))

- Validate SipCallTo in CreateSIPParticipantRequest. - [#823](https://github.com/livekit/protocol/pull/823) ([@dennwc](https://github.com/dennwc))

## 1.23.0

### Patch Changes

- Add protocols for client metrics - [#821](https://github.com/livekit/protocol/pull/821) ([@davidliu](https://github.com/davidliu))

- Add other_sdks field to ClientInfo - [#804](https://github.com/livekit/protocol/pull/804) ([@bcherry](https://github.com/bcherry))

## 1.22.0

### Minor Changes

- Update SIP protocol. Pass headers, project ID and hostname. - [#805](https://github.com/livekit/protocol/pull/805) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add generated flag to ChatMessage - [#813](https://github.com/livekit/protocol/pull/813) ([@lukasIO](https://github.com/lukasIO))

- Add dedicated chat message definition - [#785](https://github.com/livekit/protocol/pull/785) ([@lukasIO](https://github.com/lukasIO))

- Update @bufbuild/protobuf dependency - [#800](https://github.com/livekit/protocol/pull/800) ([@lukasIO](https://github.com/lukasIO))

- Metrics server side timestamp - [#806](https://github.com/livekit/protocol/pull/806) ([@boks1971](https://github.com/boks1971))

## 1.21.0

### Minor Changes

- Add Callee dispatch rule type for SIP. - [#798](https://github.com/livekit/protocol/pull/798) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add SDK values for Unity-Web and NodeJS. - [#797](https://github.com/livekit/protocol/pull/797) ([@bcherry](https://github.com/bcherry))

## 1.20.1

### Patch Changes

- Add fast_publish option to JoinResponse - [#796](https://github.com/livekit/protocol/pull/796) ([@cnderrauber](https://github.com/cnderrauber))

## 1.20.0

### Minor Changes

- Send non-error responses also as part of RequestResponse - [#787](https://github.com/livekit/protocol/pull/787) ([@lukasIO](https://github.com/lukasIO))

### Patch Changes

- Add disconnect reason in participant info. - [#788](https://github.com/livekit/protocol/pull/788) ([@boks1971](https://github.com/boks1971))

- Use multiple webhook workers for each URL to improve parallelism - [#784](https://github.com/livekit/protocol/pull/784) ([@davidzhao](https://github.com/davidzhao))

## 1.19.3

## 1.19.2

### Patch Changes

- Add FilenamePrefix to ImagesInfo - [#751](https://github.com/livekit/protocol/pull/751) ([@frostbyte73](https://github.com/frostbyte73))

- Add experimental replay api - [#755](https://github.com/livekit/protocol/pull/755) ([@frostbyte73](https://github.com/frostbyte73))

- Implement a custom YAML unmarshaller for RoomConfiguration - [#765](https://github.com/livekit/protocol/pull/765) ([@biglittlebigben](https://github.com/biglittlebigben))

- Add AgentDispatchPrefix to guid - [#757](https://github.com/livekit/protocol/pull/757) ([@biglittlebigben](https://github.com/biglittlebigben))

- Ability to set attributes upon job acceptance - [#769](https://github.com/livekit/protocol/pull/769) ([@davidzhao](https://github.com/davidzhao))

- Remove unused fields from RegisterWorkerRequest - [#761](https://github.com/livekit/protocol/pull/761) ([@biglittlebigben](https://github.com/biglittlebigben))

- Integrate feedback on the agents protocol: - [#750](https://github.com/livekit/protocol/pull/750) ([@biglittlebigben](https://github.com/biglittlebigben))

  - Rename JobDescription to AgentDispatch
  - Remove participant_identity entry in the dispatch
  - Deprecate namespace
  - Add an agent_name field to specify what agent workers a job should be dispatched to

  Also allow setting a room configuration in the token.

- add srt output for egress - [#766](https://github.com/livekit/protocol/pull/766) ([@frostbyte73](https://github.com/frostbyte73))

- Internal agent protocol improvements - [#764](https://github.com/livekit/protocol/pull/764) ([@biglittlebigben](https://github.com/biglittlebigben))

- Implement MarshalYAML on RoomConfiguration and related types - [#771](https://github.com/livekit/protocol/pull/771) ([@biglittlebigben](https://github.com/biglittlebigben))

- Use consistent json field name for room configuration grant - [#762](https://github.com/livekit/protocol/pull/762) ([@biglittlebigben](https://github.com/biglittlebigben))

- Added RoomClosed as a DisconnectReason - [#778](https://github.com/livekit/protocol/pull/778) ([@davidzhao](https://github.com/davidzhao))

## 1.19.1

## 1.19.0

### Minor Changes

- Add SIP grants. - [#745](https://github.com/livekit/protocol/pull/745) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Fix typo in SIP Trunk conversion. - [#744](https://github.com/livekit/protocol/pull/744) ([@dennwc](https://github.com/dennwc))

## 1.18.0

### Minor Changes

- Split SIP Trunk configuration to inbound and outbound parts. - [#738](https://github.com/livekit/protocol/pull/738) ([@dennwc](https://github.com/dennwc))

- add Participant attributes key/val storage - [#733](https://github.com/livekit/protocol/pull/733) ([@davidzhao](https://github.com/davidzhao))

### Patch Changes

- Simplify number matching rules for SIP. - [#737](https://github.com/livekit/protocol/pull/737) ([@dennwc](https://github.com/dennwc))

- Added session token option for s3 uploads - [#734](https://github.com/livekit/protocol/pull/734) ([@frostbyte73](https://github.com/frostbyte73))

- Include analytics event ids - [#739](https://github.com/livekit/protocol/pull/739) ([@davidzhao](https://github.com/davidzhao))

## 1.17.0

### Minor Changes

- Add support for additional SIP transports. - [#719](https://github.com/livekit/protocol/pull/719) ([@dennwc](https://github.com/dennwc))

- Add ICERestartWHIPResource to RPC - [#716](https://github.com/livekit/protocol/pull/716) ([@Sean-Der](https://github.com/Sean-Der))

### Patch Changes

- Added error code field to EgressInfo - [#714](https://github.com/livekit/protocol/pull/714) ([@frostbyte73](https://github.com/frostbyte73))

- Include node_id with analytics events - [#727](https://github.com/livekit/protocol/pull/727) ([@davidzhao](https://github.com/davidzhao))

- Match SIP Trunks by source IP or mask. - [#724](https://github.com/livekit/protocol/pull/724) ([@dennwc](https://github.com/dennwc))

- Add notice to use participant identity from DataPacket for transcriptions. - [#706](https://github.com/livekit/protocol/pull/706) ([@dennwc](https://github.com/dennwc))

## 1.16.0

### Minor Changes

- - Add RedactAutoEncodedOutput to support redacting auto egress types - [#712](https://github.com/livekit/protocol/pull/712) ([@biglittlebigben](https://github.com/biglittlebigben))
  - Redact image outputs
  - Support AliOSS uploads for auto egress

- Allow inbound number filtering on SIP Dispatch Rules - [#707](https://github.com/livekit/protocol/pull/707) ([@dennwc](https://github.com/dennwc))

- Move egress request redacting routines to protocol - [#711](https://github.com/livekit/protocol/pull/711) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.15.0

### Minor Changes

- Expose Logger constructor for Zap. - [#701](https://github.com/livekit/protocol/pull/701) ([@dennwc](https://github.com/dennwc))

- Add metadata to SIP trunks, dispatch rules and participants. Change SIP participant identity prefix to `sip_`. - [#696](https://github.com/livekit/protocol/pull/696) ([@dennwc](https://github.com/dennwc))

- Move language into TranscriptionSegment #703 - [#704](https://github.com/livekit/protocol/pull/704) ([@lukasIO](https://github.com/lukasIO))

## 1.14.0

### Minor Changes

- Added real-time Transcription protocol - [#686](https://github.com/livekit/protocol/pull/686) ([@davidzhao](https://github.com/davidzhao))

- WHIP protocol change - [#680](https://github.com/livekit/protocol/pull/680) ([@biglittlebigben](https://github.com/biglittlebigben))

  Deprecate the bypass_transcoding property in all ingress APIs and introduce the optional enable_transcoding property. This property will default to false for WHIP and to true for all other ingress types.

### Patch Changes

- Add SIP participant name. - [#687](https://github.com/livekit/protocol/pull/687) ([@dennwc](https://github.com/dennwc))

## 1.13.0

### Minor Changes

- Add and option to play ringtone for SIP outbound calls. - [#671](https://github.com/livekit/protocol/pull/671) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add initial support for slog. - [#668](https://github.com/livekit/protocol/pull/668) ([@dennwc](https://github.com/dennwc))

## 1.12.0

### Minor Changes

- Moved CPU stats to a separate hwstats package, removing cgo dependency. - [#660](https://github.com/livekit/protocol/pull/660) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Fixed bounds check when masking short SIP numbers. - [#650](https://github.com/livekit/protocol/pull/650) ([@dennwc](https://github.com/dennwc))

- Add signal requests for local track updates - [#651](https://github.com/livekit/protocol/pull/651) ([@lukasIO](https://github.com/lukasIO))

- Allow sending DTMF when creating SIP participant. - [#658](https://github.com/livekit/protocol/pull/658) ([@dennwc](https://github.com/dennwc))

## 1.11.0

### Minor Changes

- Align package version with manually tagged golang module - [#646](https://github.com/livekit/protocol/pull/646) ([@lukasIO](https://github.com/lukasIO))

## 1.10.4

## 1.10.3

## 1.10.2
