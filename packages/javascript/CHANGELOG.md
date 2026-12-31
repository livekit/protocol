# @livekit/protocol

## 1.57.0

### Patch Changes

- Add AgentStreamGrant, access to durable streams by name or by a name prefix ending in "/", and AgentDB.Wire's Watch, a wait for a database's next durable commit, answered with Done. - [#2061](https://github.com/livekit/protocol/pull/2061) ([@madison-xu-410](https://github.com/madison-xu-410))
- Add `keys` and `data_region` to `AgentThread.CreateRequest`, `data_region` to `AgentThread.Thread`, and the messages `AgentThread.GetOrCreateResponse` and `AgentThread.GetByKeyRequest`, to create and find a thread by a key. - [#2084](https://github.com/livekit/protocol/pull/2084) ([@chenghao-mou](https://github.com/chenghao-mou))
- AgentDB.Wire: an exec, query or batch, or a column batch, of 1 KiB or more may travel as `zstd`, a zstd-compressed CompressedRequest or CompressedAnswer beside its request_id; the Hello and every other message never do. - [#2043](https://github.com/livekit/protocol/pull/2043) ([@theomonnom](https://github.com/theomonnom))
- Add `data_stream_on_behalf_of_identity` and `data_stream_actual_sender_identity` to `DataPacket`, which the SFU sets (from server protocol 20) when an agent sends a packet on behalf of another participant - [#1965](https://github.com/livekit/protocol/pull/1965) ([@1egoman](https://github.com/1egoman))
- Add `enable_thread_resolution` to `RoomAgentDispatch`: an inbound SIP call gives the agent the thread of the caller's phone number. An explicit thread ID still applies - [#2066](https://github.com/livekit/protocol/pull/2066) ([@chenghao-mou](https://github.com/chenghao-mou))
- Record the Agents 1.7.0 renames of `lk.user_transcript` to `lk.pii.user_transcript` and `lk.response.text` to `lk.pii.response.text` in the semconv registry, so `RenamedKeys` / `RENAMED_KEYS`, `NormalizeKey` / `normalizeKey` and `AliasesFor` / `aliasesFor` cover them. - [#2041](https://github.com/livekit/protocol/pull/2041) ([@ocupe](https://github.com/ocupe))
- Allow a default simulated caller model per scenario group and an override per scenario. - [#2069](https://github.com/livekit/protocol/pull/2069) ([@u9g](https://github.com/u9g))
- Add `persona_model` to `SimulationRun.JobMetrics` to report the simulator model used in each job. - [#1976](https://github.com/livekit/protocol/pull/1976) ([@u9g](https://github.com/u9g))
- Add `thread_ttl` to `RoomAgentDispatch`: the thread that `enable_thread_resolution` creates expires after this long with no activity - [#2066](https://github.com/livekit/protocol/pull/2066) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.56.0

### Minor Changes

- Export the Weaver-generated OTEL telemetry semantic conventions. `@livekit/protocol/semconv` now exposes the TypeScript constants as a dependency-free subpath, and a new Go package `github.com/livekit/protocol/otel/gen/go` exposes the Go constants (attribute keys, enum values, events, spans, checkpoints, metrics) plus `RenamedKeys` and `RenamedValues`, the legacy-key and legacy-value alias maps derived from the registry's `renamed_from` annotations for normalizing older captures. - [#2019](https://github.com/livekit/protocol/pull/2019) ([@ocupe](https://github.com/ocupe))
- Add sensitive input (LiveKit Cloud only): `StartSIPSensitiveInput`, `StopSIPSensitiveInput`, `ListSIPSensitiveInputs` and their Connector counterparts, the `canReceiveSensitiveData` grant and `DataPacket.metadata`. `logger.Proto` now redacts `SipDTMF` digits. - [#2034](https://github.com/livekit/protocol/pull/2034) ([@anunaym14](https://github.com/anunaym14))

### Patch Changes

- v2 auto-egress config on `RoomEgress` (`room_egress`, `participant_egress`, `track_egress`) and `RoomInternal`, where the participant and track configs carry encoding, outputs, storage and webhooks (plus `prefer_screen_share` and `capture_data` for participants), and `egress.AutoRoomRequest`/`AutoParticipantRequest`/`AutoTrackRequest`/`ValidateRoomEgress` to build egress requests from v1 or v2 config - [#2018](https://github.com/livekit/protocol/pull/2018) ([@frostbyte73](https://github.com/frostbyte73))
- Add `agent_split` to `SIPDispatchRuleInfo`, so a dispatch rule can send each call to one of several agents, selected at random by weight. - [#2035](https://github.com/livekit/protocol/pull/2035) ([@hechen-eng](https://github.com/hechen-eng))

## 1.55.0

### Minor Changes

- Add `candidate_protocol` to `ConnectionSettings` and `StartSession`, so a client can ask the SFU to prefer TCP or TLS candidates - [#2014](https://github.com/livekit/protocol/pull/2014) ([@boks1971](https://github.com/boks1971))

- Add per-track subscription FEC protection through the optional UpdateTrackSettings.fec field, with disabled, adaptive, fixed, and minimum modes and low, medium, and high levels. - [#1987](https://github.com/livekit/protocol/pull/1987) ([@cloudwebrtc](https://github.com/cloudwebrtc))

## 1.54.2

### Patch Changes

- Update the v1 thread schema for shared partitions, ordered history, and millisecond timestamps. - [#1885](https://github.com/livekit/protocol/pull/1885) ([@theomonnom](https://github.com/theomonnom))

- AgentDB.Wire.Error: a numeric code, its name and a description; what each code means is agent-db's. - [#1983](https://github.com/livekit/protocol/pull/1983) ([@theomonnom](https://github.com/theomonnom))
  AgentDB.Wire: Hello carries client_version; a frame is at most 16 MiB, both ways.

- Dynacast support for data tracks. - [#1662](https://github.com/livekit/protocol/pull/1662) ([@ladvoc](https://github.com/ladvoc))

- Restore function-call metadata on field 7 for approval identities, resumable tool and delegation state, and provider metadata, keeping incompatible legacy field 6 reserved. - [#1885](https://github.com/livekit/protocol/pull/1885) ([@theomonnom](https://github.com/theomonnom))

- Add the `DataChannelRpcConnectionClosed` (1506, "Connection closed") data channel RPC error code, used by the client SDKs when the caller's own room disconnects while a call is in flight - [#1973](https://github.com/livekit/protocol/pull/1973) ([@1egoman](https://github.com/1egoman))

- Raise the SIP header value cap from 1 KB to 4 KB so carrier headers like Twilio's `X-Twilio-CallToken` (Immutable Call Forwarding token with SHAKEN/STIR PASSporTs, >1 KB) pass `CreateSIPParticipant` validation - [#1750](https://github.com/livekit/protocol/pull/1750) ([@rkfshakti](https://github.com/rkfshakti))

- Preserve exact framework A2A task states and optional task labels in thread listings. - [#1885](https://github.com/livekit/protocol/pull/1885) ([@theomonnom](https://github.com/theomonnom))

## 1.54.1

### Patch Changes

- Scope agent database access: `agentThread.sql` opens a covered thread's database, whose id is the thread's; `agentDatabase` reads, writes or deletes the standalone databases it lists, and creates or lists the project's. Remove `agent.databaseAdmin` and `AgentThread.Thread.database_id` - [#1969](https://github.com/livekit/protocol/pull/1969) ([@theomonnom](https://github.com/theomonnom))

- Remove `FunctionCall.extra`: livekit-agents 1.7.0 to 1.8.8 fill it from their own `FunctionCall.extra` and fail to encode the session history. - [#1978](https://github.com/livekit/protocol/pull/1978) ([@theomonnom](https://github.com/theomonnom))

- Add SIGNAL node type - [#1979](https://github.com/livekit/protocol/pull/1979) ([@paulwe](https://github.com/paulwe))

- agent_simulation: choose the persona's model per run - [#1968](https://github.com/livekit/protocol/pull/1968) ([@u9g](https://github.com/u9g))

- Remove unused full_snapshot from ParticipantUpdate - [#1971](https://github.com/livekit/protocol/pull/1971) ([@lukasIO](https://github.com/lukasIO))

## 1.54.0

### Minor Changes

- SIP inbound trunks: add validation of allowed_addresses and a new strict validation mode for MatchTrunkIter. - [#1961](https://github.com/livekit/protocol/pull/1961) ([@alexfish8](https://github.com/alexfish8))

### Patch Changes

- Add self-hosted join counts and per-job join values (`origin`, dispatch trigger, worker kind, outcome, scope, latency) to the agents observability schema - [#1966](https://github.com/livekit/protocol/pull/1966) ([@boks1971](https://github.com/boks1971))

- Add `lk.connector.requestTime` and `lk.connector.answerTime` connector participant attributes, with helpers to set and parse them - [#1956](https://github.com/livekit/protocol/pull/1956) ([@boks1971](https://github.com/boks1971))

- Add `CreateJobTokenRequest` and `CreateJobTokenResponse` to the agent worker protocol, for a job to ask the server for an access token - [#1970](https://github.com/livekit/protocol/pull/1970) ([@davidzhao](https://github.com/davidzhao))
  
  Add `agent.ParseJobTokenClaims` and `agent.BuildJobToken`, which read the claims a job asks for strictly and sign a 10-minute job token; neither accepts `sha256` or `video.agent`

- Add `thread_id` to `CreateAgentDispatchRequest`, `RoomAgentDispatch`, `AgentDispatch` and `Job`, the agent thread a dispatched job's call reads and writes - [#1958](https://github.com/livekit/protocol/pull/1958) ([@theomonnom](https://github.com/theomonnom))
  
  Add `guid.IsValidWithPrefix`, a strict check that an id is a prefix followed by exactly `guid.Size` characters of `guid.IDAlphabet`

- Add `attempts`, `first_started_at` and `agent_failed_attempts_ns` to `JobState`, so every node that syncs a job sees how many attempts it took, when the first one started, and how long the attempts the agent's own code failed took - [#1949](https://github.com/livekit/protocol/pull/1949) ([@boks1971](https://github.com/boks1971))

- Add `workers_asked` to `JobState`: how many workers were asked to take the current attempt, the one that took it included - [#1953](https://github.com/livekit/protocol/pull/1953) ([@boks1971](https://github.com/boks1971))

- Add the `no_user` latency scope to the agents observability schema, for an agent join that no user waited for - [#1953](https://github.com/livekit/protocol/pull/1953) ([@boks1971](https://github.com/boks1971))

- Add `full_snapshot` to `ParticipantUpdate`, set when the message lists every visible participant so clients can drop remote participants that are missing from it - [#1967](https://github.com/livekit/protocol/pull/1967) ([@lukasIO](https://github.com/lukasIO))

- `SimulationRun.JobMetrics.Turn.entities`: each key-entity saying in the turn, with what the listener heard and whether it was recognized. - [#1894](https://github.com/livekit/protocol/pull/1894) ([@u9g](https://github.com/u9g))
  `SimulationRun.JobMetrics.Turn.item_id`: the agent's chat item id for the turn's first message, so a turn can link to its place in the stored transcript.

- Add `sip_source_call_id` to `CreateSIPParticipantRequest`, to forward the caller ID of a live inbound call (cloud only) - [#1960](https://github.com/livekit/protocol/pull/1960) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- Add the telemetry semantic-conventions registry under `otel/` - [#1866](https://github.com/livekit/protocol/pull/1866) ([@pblazej](https://github.com/pblazej))

- Group generated Python telemetry attribute values in plain classes while preserving string values. - [#1881](https://github.com/livekit/protocol/pull/1881) ([@pblazej](https://github.com/pblazej))

- Group generated TypeScript telemetry attribute values in const objects with matching union types. - [#1872](https://github.com/livekit/protocol/pull/1872) ([@lukasIO](https://github.com/lukasIO))

## 1.53.4

### Patch Changes

- Add `AgentSessionEvent.SessionClosed`, sent when an agent session ends while its host keeps serving requests - [#1888](https://github.com/livekit/protocol/pull/1888) ([@u9g](https://github.com/u9g))

## 1.53.3

### Patch Changes

- AMD v2 in agent session events (`livekit_agent_session.proto`): `AmdCategory` adds `AMD_MACHINE_SCREENING` and `AMD_WAIT`, `AmdPrediction` adds the turn ID, the stage, and the inference time, and a new `AmdCompleted` event reports the final result and the last prediction once per AMD run. - [#1880](https://github.com/livekit/protocol/pull/1880) ([@chenghao-mou](https://github.com/chenghao-mou))

- add the user turn length in samples to the eot inference start - [#1937](https://github.com/livekit/protocol/pull/1937) ([@chenghao-mou](https://github.com/chenghao-mou))

- `MediaSource.videos` and `MediaSource.data` with `track_name` and `exclude` selector matching, and `EncodedFileType.MCAP`, for multi-track MCAP egress - [#1882](https://github.com/livekit/protocol/pull/1882) ([@frostbyte73](https://github.com/frostbyte73))

- agent_simulation: dispatch a simulation run to a named agent deployment - [#1932](https://github.com/livekit/protocol/pull/1932) ([@u9g](https://github.com/u9g))

## 1.53.2

### Patch Changes

- Add `Job.created_at`, `JobState.accepted_at`, `JobState.assigned_at` and `AgentDispatchState.trigger`, and the `lk.rtc.joinRequestTime` participant attribute - [#1929](https://github.com/livekit/protocol/pull/1929) ([@boks1971](https://github.com/boks1971))

- Add `UpdateJobStatus.join_timing`, the instants of an agent join on the worker's monotonic clock - [#1900](https://github.com/livekit/protocol/pull/1900) ([@boks1971](https://github.com/boks1971))

- `agentsobs` and `agentsv3obs` report agent join latency per job: the user arrival time, the join outcome, whether the join counts toward the latency figures, the attempts, and the total and attributable latency - [#1927](https://github.com/livekit/protocol/pull/1927) ([@boks1971](https://github.com/boks1971))

- Replace `NodeStats.forward_scheduling_delay` with `NodeStats.forward_processing_per_write`, the mean forwarding work per write to a subscriber - [#1895](https://github.com/livekit/protocol/pull/1895) ([@boks1971](https://github.com/boks1971))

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

- `StreamDestination` (`id`, `url`) on `StreamOutput.destinations` and `UpdateStreamRequest.add_destinations`, echoed as `StreamInfo.id`, so a client can tell its streams apart; `RedactStreamKeys` redacts destination URLs - [#1873](https://github.com/livekit/protocol/pull/1873) ([@frostbyte73](https://github.com/frostbyte73))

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

- Add FlexFEC stats to RTPStats - [#1818](https://github.com/livekit/protocol/pull/1818) ([@chenosaurus](https://github.com/chenosaurus))

- `logger.Config` implements `yaml.Marshaler`, so marshaling a `*Config` snapshots it under the same lock `Update` takes instead of reading fields alongside a concurrent update. - [#1813](https://github.com/livekit/protocol/pull/1813) ([@paulwe](https://github.com/paulwe))

- Update psrpc to v0.8.0 - [#1808](https://github.com/livekit/protocol/pull/1808) ([@paulwe](https://github.com/paulwe))

- agent_simulation: repeat scenarios within a run for pass@k / pass^k, and decide a scenario's verdict from a `Sampling.pass_rate` - [#1799](https://github.com/livekit/protocol/pull/1799) ([@u9g](https://github.com/u9g))

- Add `lk.sip.inviteTime` SIP participant attribute and agents `sip_invite_latency` reporter - [#1815](https://github.com/livekit/protocol/pull/1815) ([@paulwe](https://github.com/paulwe))

- Add `utils/leaftest`, which asserts that a package imports nothing beyond the standard library and an explicit allow list. `leaftest.Assert(t)` names the package from the working directory, so a guarded package's test carries no import path to keep in sync. Test-only imports are not counted. - [#1795](https://github.com/livekit/protocol/pull/1795) ([@paulwe](https://github.com/paulwe))

## 1.52.0

### Minor Changes

- Add new SIPAuthentication error codes. - [#1798](https://github.com/livekit/protocol/pull/1798) ([@alexfish8](https://github.com/alexfish8))

### Patch Changes

- Add `AgentGrant.DispatchAdmin` - [#1744](https://github.com/livekit/protocol/pull/1744) ([@erikhortsch](https://github.com/erikhortsch))

- Add fuzz test for data track packet deserialization - [#1759](https://github.com/livekit/protocol/pull/1759) ([@ladvoc](https://github.com/ladvoc))

- Add a dotnet field to the ClientInfo to track community dotnet sdk usage - [#1789](https://github.com/livekit/protocol/pull/1789) ([@MaxHeimbrock](https://github.com/MaxHeimbrock))

- Move data track packet serialization from livekit package - [#1757](https://github.com/livekit/protocol/pull/1757) ([@ladvoc](https://github.com/ladvoc))

- Add flexfec-03 codec parameters and mime type helpers - [#1805](https://github.com/livekit/protocol/pull/1805) ([@chenosaurus](https://github.com/chenosaurus))

- Replace logger.WithTap with logger.WithTee, which duplicates every log entry to a caller-supplied zaputil.Tee. The tee's core is built from the level each derived logger resolves, so the copy follows component levels rather than carrying a level of its own. - [#1790](https://github.com/livekit/protocol/pull/1790) ([@paulwe](https://github.com/paulwe))

  Replace ZapLogger.WithMinLevel with WithComponentLeveler, which attaches a zaputil.ComponentLeveler to a branch of the logger tree. A leveler owns the per-component level and write-enabler cache for one configuration source and can only widen its parent, so a caller can resolve levels per (tenant, component) without rebuilding loggers on a config change. ZapLogger.Leveler exposes the leveler a branch resolves through, for use as the parent of a derived one.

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

- agent simulation: add `conciseness` and `conversation_progression` to `SimulationRun.RunMetrics` - [#1742](https://github.com/livekit/protocol/pull/1742) ([@u9g](https://github.com/u9g))

- Add `background_noise`, `low_quality_microphone`, and `packet_loss` to `SimulationRun.Create.Request`, so an audio simulation run can impair the simulated user's audio. - [#1723](https://github.com/livekit/protocol/pull/1723) ([@u9g](https://github.com/u9g))

- Add `to_user_override` to `CreateSIPParticipantRequest` to override the user part of the `To` header, and warn when `To`/`Via` are set in the SIP headers map. - [#1717](https://github.com/livekit/protocol/pull/1717) ([@genseric-ghiro](https://github.com/genseric-ghiro))

- Remove extraneous format specifier from log string. - [#1682](https://github.com/livekit/protocol/pull/1682) ([@alexfish8](https://github.com/alexfish8))

- Move the config observer into utils/configutil and drop the stuttering Config prefix. utils.ConfigObserver, utils.ConfigBuilder, utils.ConfigDefaulter and utils.NewConfigObserver remain as aliases. - [#1712](https://github.com/livekit/protocol/pull/1712) ([@paulwe](https://github.com/paulwe))

- Add data track subscription to sync state - [#1703](https://github.com/livekit/protocol/pull/1703) ([@boks1971](https://github.com/boks1971))

## 1.50.4

### Patch Changes

- feat: add simulation/redaction fields to MetricsRecordingHeader - [#1679](https://github.com/livekit/protocol/pull/1679) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.50.3

## 1.50.2

### Patch Changes

- Export the agent simulation protos (Scenario, SimulationDispatch, SimulationMode, SimulationRun, ...) from the JS package root - [#1674](https://github.com/livekit/protocol/pull/1674) ([@u9g](https://github.com/u9g))

## 1.50.1

### Patch Changes

- Fix recursive call to CreateSIPInboundTrunkRequest.ValidateResult. - [#1669](https://github.com/livekit/protocol/pull/1669) ([@alexfish8](https://github.com/alexfish8))

## 1.50.0

### Minor Changes

- Add validation method variants that include information about soft errors. - [#1667](https://github.com/livekit/protocol/pull/1667) ([@alexfish8](https://github.com/alexfish8))

### Patch Changes

- add redaction flag in Job - [#1657](https://github.com/livekit/protocol/pull/1657) ([@chenghao-mou](https://github.com/chenghao-mou))

- Add wait_until_answered to ConnectWhatsAppCallRequest. - [#1653](https://github.com/livekit/protocol/pull/1653) ([@anunaym14](https://github.com/anunaym14))

## 1.49.0

### Minor Changes

- Support cloud agent attributes in CRUD operations - [#1636](https://github.com/livekit/protocol/pull/1636) ([@rektdeckard](https://github.com/rektdeckard))

### Patch Changes

- add job id in MetricsRecordingHeader for chat log re-injection - [#1646](https://github.com/livekit/protocol/pull/1646) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.48.2

### Patch Changes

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

## 1.46.8

### Patch Changes

- Add CAP_COMPRESSION_DEFLATE_RAW and data stream fields for compression and inline payloads - [#1621](https://github.com/livekit/protocol/pull/1621) ([@1egoman](https://github.com/1egoman))

## 1.46.7

### Patch Changes

- add backchannel probability to the eot prediction - [#1624](https://github.com/livekit/protocol/pull/1624) ([@chenghao-mou](https://github.com/chenghao-mou))

## 1.46.6

## 1.46.5

## 1.46.4

### Patch Changes

- agent_session: rename `CustomEvent` → `DebugMessage`; drop `type` field, keep only `payload` - [#1593](https://github.com/livekit/protocol/pull/1593) ([@toubatbrian](https://github.com/toubatbrian))

  Renames the agent-session event added in #1588 before any consumer ships it. The
  message is repositioned as an internal debug/trace channel surfaced only to the
  debugger/recorder, not to user code, so the `type` discriminator was unnecessary
  — callers just emit a JSON `payload`.

  Wire-level: `AgentSessionEvent.custom_event` (field 21) → `AgentSessionEvent.debug_message`
  (same field number 21, same type slot, no schema-compat concerns since nothing
  has been built against it yet downstream).

## 1.46.3

## 1.46.2

### Patch Changes

- remove the stale proto export - [#1584](https://github.com/livekit/protocol/pull/1584) ([@chenghao-mou](https://github.com/chenghao-mou))

- Add Krisp Viva to FeatureUsageInfo enum - [#1583](https://github.com/livekit/protocol/pull/1583) ([@lukasIO](https://github.com/lukasIO))

- Allow specifying exact To header and request line for SIP outbound. - [#1577](https://github.com/livekit/protocol/pull/1577) ([@dennwc](https://github.com/dennwc))

## 1.46.1

### Patch Changes

- export missing proto messages - [#1582](https://github.com/livekit/protocol/pull/1582) ([@chenghao-mou](https://github.com/chenghao-mou))

- add logger.UnredactedProto helper that skips field redaction - [#1578](https://github.com/livekit/protocol/pull/1578) ([@paulwe](https://github.com/paulwe))

## 1.46.0

### Patch Changes

- add local protojson with permissive defaults - [#1542](https://github.com/livekit/protocol/pull/1542) ([@paulwe](https://github.com/paulwe))

- Fix SIP trunk-level MediaEncryption being silently dropped on outbound and inbound calls. The early `req.Upgrade()` / `rule.Upgrade()` calls pinned `Media.Encryption` to the (legacy) request/rule field before the trunk's MediaEncryption was merged, causing INVITEs to omit SRTP when only the trunk had it configured. - [#1540](https://github.com/livekit/protocol/pull/1540) ([@hechen-eng](https://github.com/hechen-eng))

- Add optional authentication realm to SIPInboundTrunk. - [#1558](https://github.com/livekit/protocol/pull/1558) ([@dennwc](https://github.com/dennwc))

- Add TokenPagination field to ListEgress API and RPC - [#1556](https://github.com/livekit/protocol/pull/1556) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.45.8

### Patch Changes

- rename agent environment to deployment - [#1532](https://github.com/livekit/protocol/pull/1532) ([@paulwe](https://github.com/paulwe))

- Allow setting a list of SIP codecs for SDP. - [#1530](https://github.com/livekit/protocol/pull/1530) ([@dennwc](https://github.com/dennwc))

## 1.45.7

### Patch Changes

- update observability codegen for ingress/egress - [#1529](https://github.com/livekit/protocol/pull/1529) ([@paulwe](https://github.com/paulwe))

- add agents reporter with env - [#1525](https://github.com/livekit/protocol/pull/1525) ([@paulwe](https://github.com/paulwe))

- Fix the egress results serialization format - [#1521](https://github.com/livekit/protocol/pull/1521) ([@biglittlebigben](https://github.com/biglittlebigben))

- update otel - [#1524](https://github.com/livekit/protocol/pull/1524) ([@paulwe](https://github.com/paulwe))

- Agent env - [#1527](https://github.com/livekit/protocol/pull/1527) ([@paulwe](https://github.com/paulwe))

- codegen observability parent tx accessors - [#1522](https://github.com/livekit/protocol/pull/1522) ([@paulwe](https://github.com/paulwe))

- add duration seconds reporting - [#1528](https://github.com/livekit/protocol/pull/1528) ([@paulwe](https://github.com/paulwe))

## 1.45.6

## 1.45.5

### Patch Changes

- export alphabets used in guids - [#1508](https://github.com/livekit/protocol/pull/1508) ([@paulwe](https://github.com/paulwe))

## 1.45.4

### Patch Changes

- Create room tags - [#1504](https://github.com/livekit/protocol/pull/1504) ([@paulwe](https://github.com/paulwe))

- Export analytics proto - [#1501](https://github.com/livekit/protocol/pull/1501) ([@lukasIO](https://github.com/lukasIO))

- add TimedString proto for word-level alignment metadata in agent - [#1502](https://github.com/livekit/protocol/pull/1502) ([@longcw](https://github.com/longcw))

- move proto options to use lk reserved range - [#1495](https://github.com/livekit/protocol/pull/1495) ([@paulwe](https://github.com/paulwe))

## 1.45.3

### Patch Changes

- Add SUSPENDED node state. - [#1486](https://github.com/livekit/protocol/pull/1486) ([@boks1971](https://github.com/boks1971))

- Add get_framework_info request/response support in agent session protocol and regenerate JavaScript protobuf types. - [#1493](https://github.com/livekit/protocol/pull/1493) ([@toubatbrian](https://github.com/toubatbrian))

## 1.45.2

### Patch Changes

- add room name and start time to agent MetricsRecordingHeader - [#1474](https://github.com/livekit/protocol/pull/1474) ([@paulwe](https://github.com/paulwe))

- feat(rpc/room): add `ListParticipants` and `GetParticipant` - [#1459](https://github.com/livekit/protocol/pull/1459) ([@sohbit](https://github.com/sohbit))

- add `Frame ID` packet trailer feature - [#1453](https://github.com/livekit/protocol/pull/1453) ([@chenosaurus](https://github.com/chenosaurus))

## 1.45.1

### Patch Changes

- add generic list type - [#1449](https://github.com/livekit/protocol/pull/1449) ([@paulwe](https://github.com/paulwe))

- add livekit_agent_simulation service, agent remote session proto & cli dev proto - [#1404](https://github.com/livekit/protocol/pull/1404) ([@theomonnom](https://github.com/theomonnom))

- fix flaky test - [#1445](https://github.com/livekit/protocol/pull/1445) ([@paulwe](https://github.com/paulwe))

- require logger name - [#1444](https://github.com/livekit/protocol/pull/1444) ([@paulwe](https://github.com/paulwe))

- normalize protobuf "id" log field names - [#1451](https://github.com/livekit/protocol/pull/1451) ([@paulwe](https://github.com/paulwe))

- encode monotonic time in wall clock - [#1439](https://github.com/livekit/protocol/pull/1439) ([@paulwe](https://github.com/paulwe))

- Allow sips: scheme in transfer URIs. - [#1446](https://github.com/livekit/protocol/pull/1446) ([@dennwc](https://github.com/dennwc))

- export discard logger - [#1457](https://github.com/livekit/protocol/pull/1457) ([@paulwe](https://github.com/paulwe))

- Rename log field pID to participantID - [#1452](https://github.com/livekit/protocol/pull/1452) ([@paulwe](https://github.com/paulwe))

## 1.45.0

### Minor Changes

- Add PayloadTrailerFeature to TrackInfo and AddTrackRequest - [#1438](https://github.com/livekit/protocol/pull/1438) ([@chenosaurus](https://github.com/chenosaurus))

### Patch Changes

- move out connector protos - [#1429](https://github.com/livekit/protocol/pull/1429) ([@paulwe](https://github.com/paulwe))

- add AGENT_ERROR disconnect reason - [#1434](https://github.com/livekit/protocol/pull/1434) ([@theomonnom](https://github.com/theomonnom))

## 1.44.1

### Patch Changes

- Redact ice server credentials in logs - [#1408](https://github.com/livekit/protocol/pull/1408) ([@biglittlebigben](https://github.com/biglittlebigben))

- remove cloud only methods from reporter interface - [#1423](https://github.com/livekit/protocol/pull/1423) ([@paulwe](https://github.com/paulwe))

- do not log sip auth field lengths - [#1421](https://github.com/livekit/protocol/pull/1421) ([@paulwe](https://github.com/paulwe))

- add stack utility - [#1422](https://github.com/livekit/protocol/pull/1422) ([@paulwe](https://github.com/paulwe))

- Changes for ingress observability support - [#1392](https://github.com/livekit/protocol/pull/1392) ([@biglittlebigben](https://github.com/biglittlebigben))

- remove last cloud only obs method - [#1425](https://github.com/livekit/protocol/pull/1425) ([@paulwe](https://github.com/paulwe))

- update room observability codegen - [#1395](https://github.com/livekit/protocol/pull/1395) ([@paulwe](https://github.com/paulwe))

- Sync schema versions - [#1385](https://github.com/livekit/protocol/pull/1385) ([@paulwe](https://github.com/paulwe))

## 1.44.0

### Patch Changes

- Add auto_subscribe_data_track to StartSession. - [#1366](https://github.com/livekit/protocol/pull/1366) ([@boks1971](https://github.com/boks1971))

- add helper to propagate psrpc request timeout - [#1361](https://github.com/livekit/protocol/pull/1361) ([@paulwe](https://github.com/paulwe))

- skip logging redacted fields with zero values - [#1338](https://github.com/livekit/protocol/pull/1338) ([@paulwe](https://github.com/paulwe))

- redact metadata in agent protos - [#1344](https://github.com/livekit/protocol/pull/1344) ([@paulwe](https://github.com/paulwe))

- Add featureinfo nested field for reporting noise cancellation feature specific metadata - [#1367](https://github.com/livekit/protocol/pull/1367) ([@1egoman](https://github.com/1egoman))

- update observability codegen - [#1335](https://github.com/livekit/protocol/pull/1335) ([@paulwe](https://github.com/paulwe))

- Option to control auto subscribe of data tracks. - [#1365](https://github.com/livekit/protocol/pull/1365) ([@boks1971](https://github.com/boks1971))

- Add project ID to internal SIPCall info. - [#1346](https://github.com/livekit/protocol/pull/1346) ([@dennwc](https://github.com/dennwc))

- feat(whatsapp): add disconnect reason field for disconnect request - [#1341](https://github.com/livekit/protocol/pull/1341) ([@anunaym14](https://github.com/anunaym14))

- redact egress assume_role_external_id in logs - [#1337](https://github.com/livekit/protocol/pull/1337) ([@paulwe](https://github.com/paulwe))

- temporarily move extension ids to avoid etcd conflict - [#1352](https://github.com/livekit/protocol/pull/1352) ([@paulwe](https://github.com/paulwe))

- Store repair ssrc in TrackInfo for migration purposes. - [#1348](https://github.com/livekit/protocol/pull/1348) ([@boks1971](https://github.com/boks1971))

## 1.43.4

### Patch Changes

- Use string constant as parameter to twirp.NewErrorf - [#1326](https://github.com/livekit/protocol/pull/1326) ([@biglittlebigben](https://github.com/biglittlebigben))

- add tags to agent recording proto - [#1328](https://github.com/livekit/protocol/pull/1328) ([@paulwe](https://github.com/paulwe))

## 1.43.3

### Patch Changes

- Data tracks initial protocol definition. - [#1327](https://github.com/livekit/protocol/pull/1327) ([@boks1971](https://github.com/boks1971))

- Cancellation counts for join/publish/subscribe. - [#1321](https://github.com/livekit/protocol/pull/1321) ([@boks1971](https://github.com/boks1971))

- Add ai coustics feature usage - [#1324](https://github.com/livekit/protocol/pull/1324) ([@lukasIO](https://github.com/lukasIO))

## 1.43.2

### Patch Changes

- fix call depth for override logger - [#1313](https://github.com/livekit/protocol/pull/1313) ([@paulwe](https://github.com/paulwe))

- Generate agent protos - [#1318](https://github.com/livekit/protocol/pull/1318) ([@toubatbrian](https://github.com/toubatbrian))

- add missing proto import - [#1317](https://github.com/livekit/protocol/pull/1317) ([@paulwe](https://github.com/paulwe))

## 1.43.1

### Patch Changes

- add session features to room observability - [#1298](https://github.com/livekit/protocol/pull/1298) ([@paulwe](https://github.com/paulwe))

- Redact metadata, attribute, participant name from logs. - [#1309](https://github.com/livekit/protocol/pull/1309) ([@boks1971](https://github.com/boks1971))

- update room observability codegen - [#1307](https://github.com/livekit/protocol/pull/1307) ([@paulwe](https://github.com/paulwe))

- Add redacted field options to egress fields - [#1286](https://github.com/livekit/protocol/pull/1286) ([@biglittlebigben](https://github.com/biglittlebigben))

- update psrpc - [#1303](https://github.com/livekit/protocol/pull/1303) ([@paulwe](https://github.com/paulwe))

- feat(connector): export protos from JS package - [#1311](https://github.com/livekit/protocol/pull/1311) ([@anunaym14](https://github.com/anunaym14))

- add test for client middleware options - [#1306](https://github.com/livekit/protocol/pull/1306) ([@paulwe](https://github.com/paulwe))

- add redact format option - [#1308](https://github.com/livekit/protocol/pull/1308) ([@paulwe](https://github.com/paulwe))

## 1.43.0

### Minor Changes

- feat: initial connector implementation - [#1288](https://github.com/livekit/protocol/pull/1288) ([@anunaym14](https://github.com/anunaym14))

### Patch Changes

- removed observability field - [#1294](https://github.com/livekit/protocol/pull/1294) ([@davidzhao](https://github.com/davidzhao))

- fix pretty-weeks-behave.md - [#1269](https://github.com/livekit/protocol/pull/1269) ([@paulwe](https://github.com/paulwe))

- move rtp converter to separate util package - [#1267](https://github.com/livekit/protocol/pull/1267) ([@paulwe](https://github.com/paulwe))

- add option to redact protobuf fields - [#1284](https://github.com/livekit/protocol/pull/1284) ([@paulwe](https://github.com/paulwe))

## 1.42.2

### Patch Changes

- Include mid in SessionDescription - [#1257](https://github.com/livekit/protocol/pull/1257) ([@lukasIO](https://github.com/lukasIO))

## 1.42.1

### Patch Changes

- Add InputVideo/AudioState to ICERestartWHIPResourceResponse - [#1237](https://github.com/livekit/protocol/pull/1237) ([@biglittlebigben](https://github.com/biglittlebigben))

- Document mono package, support Unix and Parse. - [#1242](https://github.com/livekit/protocol/pull/1242) ([@dennwc](https://github.com/dennwc))

- Fix zero time handling in mono package. - [#1241](https://github.com/livekit/protocol/pull/1241) ([@dennwc](https://github.com/dennwc))

- Setting service - [#1240](https://github.com/livekit/protocol/pull/1240) ([@paulwe](https://github.com/paulwe))

- Enable recording - [#1233](https://github.com/livekit/protocol/pull/1233) ([@paulwe](https://github.com/paulwe))

- handle session timer skips >1 min - [#1227](https://github.com/livekit/protocol/pull/1227) ([@paulwe](https://github.com/paulwe))

## 1.42.0

### Minor Changes

- rename ListUpdate "del" field to "rename" - [#1203](https://github.com/livekit/protocol/pull/1203) ([@rektdeckard](https://github.com/rektdeckard))

### Patch Changes

- update psrpc - [#1204](https://github.com/livekit/protocol/pull/1204) ([@paulwe](https://github.com/paulwe))

- add observability grant setter - [#1214](https://github.com/livekit/protocol/pull/1214) ([@paulwe](https://github.com/paulwe))

- Add feature flags to GetIngressInfoResponse - [#1218](https://github.com/livekit/protocol/pull/1218) ([@biglittlebigben](https://github.com/biglittlebigben))

- Add fields needed for WHIP to SFU support - [#1183](https://github.com/livekit/protocol/pull/1183) ([@biglittlebigben](https://github.com/biglittlebigben))

- Add new TokenSourceRequest / TokenSourceResponse message types - [#1224](https://github.com/livekit/protocol/pull/1224) ([@1egoman](https://github.com/1egoman))

- Suport for simulcast codec of audio. - [#1207](https://github.com/livekit/protocol/pull/1207) ([@boks1971](https://github.com/boks1971))

## 1.41.0

### Minor Changes

- Add encryption metadata for data packets - [#1127](https://github.com/livekit/protocol/pull/1127) ([@lukasIO](https://github.com/lukasIO))

### Patch Changes

- Add SIPHostnamePrefix - [#1155](https://github.com/livekit/protocol/pull/1155) ([@biglittlebigben](https://github.com/biglittlebigben))

- update agents observability codegen - [#1173](https://github.com/livekit/protocol/pull/1173) ([@paulwe](https://github.com/paulwe))

## 1.40.0

### Patch Changes

- Add fields to support AssumeRole in egress S3 uploads - [#1124](https://github.com/livekit/protocol/pull/1124) ([@biglittlebigben](https://github.com/biglittlebigben))

- Store SDP cid in TrackInfo. - [#1164](https://github.com/livekit/protocol/pull/1164) ([@boks1971](https://github.com/boks1971))

- Support per simulcast codec layers. - [#1157](https://github.com/livekit/protocol/pull/1157) ([@boks1971](https://github.com/boks1971))

- Add webhook for aborted participant connection. - [#1166](https://github.com/livekit/protocol/pull/1166) ([@boks1971](https://github.com/boks1971))

- add hash function to generate common guid - [#1163](https://github.com/livekit/protocol/pull/1163) ([@paulwe](https://github.com/paulwe))

- Redact external_id field - [#1152](https://github.com/livekit/protocol/pull/1152) ([@biglittlebigben](https://github.com/biglittlebigben))

- Allow adding, removing items and clearing list fields. - [#1142](https://github.com/livekit/protocol/pull/1142) ([@dennwc](https://github.com/dennwc))

- Add latest CreateRoomRequest fields to RoomConfiguration - [#1132](https://github.com/livekit/protocol/pull/1132) ([@biglittlebigben](https://github.com/biglittlebigben))

- update agent reporter for cloud agents - [#1128](https://github.com/livekit/protocol/pull/1128) ([@paulwe](https://github.com/paulwe))

- Allow clients to specify video layers mode. - [#1158](https://github.com/livekit/protocol/pull/1158) ([@boks1971](https://github.com/boks1971))

## 1.39.3

### Patch Changes

- normalize common os names - [#1118](https://github.com/livekit/protocol/pull/1118) ([@paulwe](https://github.com/paulwe))

- Add client info case for ESP32 - [#1113](https://github.com/livekit/protocol/pull/1113) ([@ladvoc](https://github.com/ladvoc))

## 1.39.2

### Patch Changes

- Add id field to SessionDescription message - [#1105](https://github.com/livekit/protocol/pull/1105) ([@lukasIO](https://github.com/lukasIO))

## 1.39.1

### Patch Changes

- E2E reliability for data channel - [#1099](https://github.com/livekit/protocol/pull/1099) ([@cnderrauber](https://github.com/cnderrauber))

- WHIP internal signalling to be able to support WHIP in OSS. - [#1091](https://github.com/livekit/protocol/pull/1091) ([@boks1971](https://github.com/boks1971))

## 1.39.0

### Minor Changes

- Add destination_country field to CreateSIPParticipant - [#1084](https://github.com/livekit/protocol/pull/1084) ([@biglittlebigben](https://github.com/biglittlebigben))

### Patch Changes

- merge deferred log fields - [#1070](https://github.com/livekit/protocol/pull/1070) ([@paulwe](https://github.com/paulwe))

- add agent jwt helper - [#1075](https://github.com/livekit/protocol/pull/1075) ([@paulwe](https://github.com/paulwe))

- add terminate to agent AvailabilityResponse - [#1088](https://github.com/livekit/protocol/pull/1088) ([@paulwe](https://github.com/paulwe))

- remove agent token - [#1077](https://github.com/livekit/protocol/pull/1077) ([@paulwe](https://github.com/paulwe))

- Add a MEDIA_FAILURE disconnect reason. - [#1085](https://github.com/livekit/protocol/pull/1085) ([@dennwc](https://github.com/dennwc))

- Allow updating trunk destination country - [#1087](https://github.com/livekit/protocol/pull/1087) ([@biglittlebigben](https://github.com/biglittlebigben))

- update mageutil for license - [#1068](https://github.com/livekit/protocol/pull/1068) ([@paulwe](https://github.com/paulwe))

- Add SIPTransferInfo to analytics - [#1063](https://github.com/livekit/protocol/pull/1063) ([@biglittlebigben](https://github.com/biglittlebigben))

- This adds a transfer_id as an easier to implement way to deduplicate transfer requests. It also adds a transfer_status to indicate if the event is for the start of end of a transfer, and if it's been successful. - [#1072](https://github.com/livekit/protocol/pull/1072) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.38.0

### Minor Changes

- feat: MoveParticipant API - [#1065](https://github.com/livekit/protocol/pull/1065) ([@cnderrauber](https://github.com/cnderrauber))

### Patch Changes

- fix memory path for cgroups v2 - [#1060](https://github.com/livekit/protocol/pull/1060) ([@boks1971](https://github.com/boks1971))

- Fix paths and simplify. - [#1062](https://github.com/livekit/protocol/pull/1062) ([@boks1971](https://github.com/boks1971))

## 1.37.1

### Patch Changes

- allow rewriting deferred logger values - [#1053](https://github.com/livekit/protocol/pull/1053) ([@paulwe](https://github.com/paulwe))

- Deprecate explicit AddTrackRequest fields that can be read from AudioTrackFeatures - [#1058](https://github.com/livekit/protocol/pull/1058) ([@lukasIO](https://github.com/lukasIO))

- Add PreconnectBuffer to AudioTrackFeatures, add AudioTrackFeatures to AddTrackRequest - [#1057](https://github.com/livekit/protocol/pull/1057) ([@lukasIO](https://github.com/lukasIO))

## 1.37.0

### Minor Changes

- Allow specifying extra webhooks in egress start requests - [#1040](https://github.com/livekit/protocol/pull/1040) ([@biglittlebigben](https://github.com/biglittlebigben))

- Allow updating SIP media encryption. - [#1047](https://github.com/livekit/protocol/pull/1047) ([@dennwc](https://github.com/dennwc))

- Add timeout parameter to SIP transfer API. - [#1036](https://github.com/livekit/protocol/pull/1036) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- allow calling promise.Resolve more than once - [#1035](https://github.com/livekit/protocol/pull/1035) ([@paulwe](https://github.com/paulwe))

- Add CONNECTION_TIMEOUT disconnect reason - [#1037](https://github.com/livekit/protocol/pull/1037) ([@boks1971](https://github.com/boks1971))

- Add IMAGE_SUFFIX_NONE_OVERWRITE - [#1052](https://github.com/livekit/protocol/pull/1052) ([@biglittlebigben](https://github.com/biglittlebigben))

- Add rate for memory use and total. - [#1030](https://github.com/livekit/protocol/pull/1030) ([@boks1971](https://github.com/boks1971))

- Add IngressID and ResourceID attributes for the ingress participants - [#1042](https://github.com/livekit/protocol/pull/1042) ([@biglittlebigben](https://github.com/biglittlebigben))

- Revert cid changes. - [#1029](https://github.com/livekit/protocol/pull/1029) ([@boks1971](https://github.com/boks1971))

- Export GetEgressNotifyOptions - [#1045](https://github.com/livekit/protocol/pull/1045) ([@biglittlebigben](https://github.com/biglittlebigben))

- Add more fields to CodecInfo. - [#1024](https://github.com/livekit/protocol/pull/1024) ([@boks1971](https://github.com/boks1971))

- Add client info enum value for unreal - [#1032](https://github.com/livekit/protocol/pull/1032) ([@bcherry](https://github.com/bcherry))

## 1.36.1

### Patch Changes

- Refine backup codec policy - [#1022](https://github.com/livekit/protocol/pull/1022) ([@cnderrauber](https://github.com/cnderrauber))

## 1.36.0

### Minor Changes

- add cloud agents - [#1010](https://github.com/livekit/protocol/pull/1010) ([@real-danm](https://github.com/real-danm))

- Update API for SIP. - [#869](https://github.com/livekit/protocol/pull/869) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add KindDetails enum on ParticipantInfo - [#1019](https://github.com/livekit/protocol/pull/1019) ([@lukasIO](https://github.com/lukasIO))

## 1.35.0

### Minor Changes

- Add ForwardParticipant to room service - [#1011](https://github.com/livekit/protocol/pull/1011) ([@cnderrauber](https://github.com/cnderrauber))

- Move SIP call dispatch info into s separate type. - [#989](https://github.com/livekit/protocol/pull/989) ([@dennwc](https://github.com/dennwc))

- Handle SIP hostname in address filters. Expose attribute. - [#987](https://github.com/livekit/protocol/pull/987) ([@dennwc](https://github.com/dennwc))

- More analytics fields for SIPCallInfo. - [#984](https://github.com/livekit/protocol/pull/984) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Move media related logging utilities from egress to protocol - [#990](https://github.com/livekit/protocol/pull/990) ([@biglittlebigben](https://github.com/biglittlebigben))

- Allow selecting the base logger used by the OverrideLogger - [#991](https://github.com/livekit/protocol/pull/991) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.34.0

### Minor Changes

- Allow passing all SIP trunk options in CreateSIPParticipant. - [#961](https://github.com/livekit/protocol/pull/961) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Proto for sending API call details to telemetry. - [#964](https://github.com/livekit/protocol/pull/964) ([@boks1971](https://github.com/boks1971))

## 1.33.0

### Minor Changes

- Add flag to make CreateSIPParticipant synchronous. - [#952](https://github.com/livekit/protocol/pull/952) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Proto to "report" different kinds of data. - [#962](https://github.com/livekit/protocol/pull/962) ([@boks1971](https://github.com/boks1971))

- Add backup codec policy to AddTrackRequest - [#947](https://github.com/livekit/protocol/pull/947) ([@cnderrauber](https://github.com/cnderrauber))

- Add Ingress OutOfNetwork attribute keys. Add the CanUpdateOwnMetadata claim to the ingress token - [#965](https://github.com/livekit/protocol/pull/965) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.32.1

### Patch Changes

- Add nonce to SendDataRequest #953 - [#954](https://github.com/livekit/protocol/pull/954) ([@lukasIO](https://github.com/lukasIO))

## 1.32.0

### Minor Changes

- Use iterators in SIP. - [#943](https://github.com/livekit/protocol/pull/943) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Rename File* related DataStream messages to Byte* - [#948](https://github.com/livekit/protocol/pull/948) ([@lukasIO](https://github.com/lukasIO))

## 1.31.0

### Minor Changes

- Add media encryption options for SIP. - [#892](https://github.com/livekit/protocol/pull/892) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Add "Enabled" flag to ingresses to allow preventing an ingress to become active without deleting it. - [#937](https://github.com/livekit/protocol/pull/937) ([@biglittlebigben](https://github.com/biglittlebigben))

- Add DataStream.Trailer for finalizing streams - [#940](https://github.com/livekit/protocol/pull/940) ([@lukasIO](https://github.com/lukasIO))

- Add SIPCallDirection to SIPCallInfo - [#938](https://github.com/livekit/protocol/pull/938) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.30.0

### Minor Changes

- Add filters to SIP list APIs. - [#913](https://github.com/livekit/protocol/pull/913) ([@dennwc](https://github.com/dennwc))

- Add headers for SIP call transfer. - [#926](https://github.com/livekit/protocol/pull/926) ([@dennwc](https://github.com/dennwc))

- Add headers for CreateSipParticipant - [#911](https://github.com/livekit/protocol/pull/911) ([@s-hamdananwar](https://github.com/s-hamdananwar))

- Allow mapping all SIP headers to attributes. - [#920](https://github.com/livekit/protocol/pull/920) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Allow SIP inbound to specify room configuration - [#923](https://github.com/livekit/protocol/pull/923) ([@davidzhao](https://github.com/davidzhao))

- Add EgressSourceType to EgressInfo - [#894](https://github.com/livekit/protocol/pull/894) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.29.4

### Patch Changes

- Add version declaration file - [#916](https://github.com/livekit/protocol/pull/916) ([@lukasIO](https://github.com/lukasIO))

## 1.29.3

### Patch Changes

- Fix treehaking possibility of individual imports - [#907](https://github.com/livekit/protocol/pull/907) ([@lukasIO](https://github.com/lukasIO))

## 1.29.2

## 1.29.1

### Patch Changes

- Actually downgrade TypeScript - [#902](https://github.com/livekit/protocol/pull/902) ([@lukasIO](https://github.com/lukasIO))

## 1.29.0

### Minor Changes

- Add DataStream support - [#871](https://github.com/livekit/protocol/pull/871) ([@lukasIO](https://github.com/lukasIO))

### Patch Changes

- Downgrade TypeScript to fix incorrect generated typings - [#901](https://github.com/livekit/protocol/pull/901) ([@lukasIO](https://github.com/lukasIO))

## 1.28.1

### Patch Changes

- fix CJS require importing .js - [#897](https://github.com/livekit/protocol/pull/897) ([@nbsp](https://github.com/nbsp))

## 1.28.0

### Minor Changes

- Add disconnect reason for SIP failures. - [#845](https://github.com/livekit/protocol/pull/845) ([@dennwc](https://github.com/dennwc))

- add native CommonJS support (#883) - [#895](https://github.com/livekit/protocol/pull/895) ([@nbsp](https://github.com/nbsp))

- Map participant attributes to SIP headers. - [#893](https://github.com/livekit/protocol/pull/893) ([@dennwc](https://github.com/dennwc))

- Allow setting number for SIP outbound. - [#891](https://github.com/livekit/protocol/pull/891) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Report call enabled features in SIPCallInfo - [#884](https://github.com/livekit/protocol/pull/884) ([@biglittlebigben](https://github.com/biglittlebigben))

- Fix port type for SIPUri. - [#882](https://github.com/livekit/protocol/pull/882) ([@dennwc](https://github.com/dennwc))

## 1.27.1

### Patch Changes

- Include room agent dispatch protobufs in JS export - [#875](https://github.com/livekit/protocol/pull/875) ([@davidzhao](https://github.com/davidzhao))

## 1.27.0

### Minor Changes

- Support for room configuration and agent dispatches - [#864](https://github.com/livekit/protocol/pull/864) ([@davidzhao](https://github.com/davidzhao))

### Patch Changes

- Allow requesting a ringtone during SIP call transfers - [#865](https://github.com/livekit/protocol/pull/865) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.26.0

## 1.25.0

### Minor Changes

- Add SIP analytics events - [#831](https://github.com/livekit/protocol/pull/831) ([@biglittlebigben](https://github.com/biglittlebigben))

- Add ringing timeout and max call duration setting for SIP. - [#844](https://github.com/livekit/protocol/pull/844) ([@dennwc](https://github.com/dennwc))

## 1.24.0

### Minor Changes

- Add disconnect reasons for SIP. - [#828](https://github.com/livekit/protocol/pull/828) ([@dennwc](https://github.com/dennwc))

### Patch Changes

- Expose metrics on javascript package - [#843](https://github.com/livekit/protocol/pull/843) ([@lukasIO](https://github.com/lukasIO))

## 1.23.0

### Minor Changes

- Add RPC types - [#814](https://github.com/livekit/protocol/pull/814) ([@bcherry](https://github.com/bcherry))

- Add TransferParticipant to sip and sip internal services - [#816](https://github.com/livekit/protocol/pull/816) ([@biglittlebigben](https://github.com/biglittlebigben))

### Patch Changes

- Add protocols for client metrics - [#821](https://github.com/livekit/protocol/pull/821) ([@davidliu](https://github.com/davidliu))

- Implement Validate on TransferSIPParticipantRequest - [#818](https://github.com/livekit/protocol/pull/818) ([@biglittlebigben](https://github.com/biglittlebigben))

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

- Add EnabledCodecs to JoinResponse - [#791](https://github.com/livekit/protocol/pull/791) ([@cnderrauber](https://github.com/cnderrauber))

- Add fast_publish option to JoinResponse - [#796](https://github.com/livekit/protocol/pull/796) ([@cnderrauber](https://github.com/cnderrauber))

## 1.20.0

### Minor Changes

- Send non-error responses also as part of RequestResponse - [#787](https://github.com/livekit/protocol/pull/787) ([@lukasIO](https://github.com/lukasIO))

### Patch Changes

- Add disconnect reason in participant info. - [#788](https://github.com/livekit/protocol/pull/788) ([@boks1971](https://github.com/boks1971))

- Add AgentDispatchInternal service. Add JobTerminate to AgentService - [#782](https://github.com/livekit/protocol/pull/782) ([@biglittlebigben](https://github.com/biglittlebigben))

## 1.19.3

### Patch Changes

- Use glob for generating JS proto definitions - [#779](https://github.com/livekit/protocol/pull/779) ([@lukasIO](https://github.com/lukasIO))

## 1.19.2

### Patch Changes

- Ability to set attributes upon job acceptance - [#769](https://github.com/livekit/protocol/pull/769) ([@davidzhao](https://github.com/davidzhao))

- Add track subscribed first time notification - [#752](https://github.com/livekit/protocol/pull/752) ([@cnderrauber](https://github.com/cnderrauber))

- Rename ErrorResponse Reason INVALID_ARGUMENT to LIMIT_EXCEEDED - [#758](https://github.com/livekit/protocol/pull/758) ([@lukasIO](https://github.com/lukasIO))

- Added RoomClosed as a DisconnectReason - [#778](https://github.com/livekit/protocol/pull/778) ([@davidzhao](https://github.com/davidzhao))

## 1.19.1

### Patch Changes

- Add ErrorResponse - [#743](https://github.com/livekit/protocol/pull/743) ([@lukasIO](https://github.com/lukasIO))

## 1.19.0

### Minor Changes

- Add SIP grants. - [#745](https://github.com/livekit/protocol/pull/745) ([@dennwc](https://github.com/dennwc))

## 1.18.0

### Minor Changes

- Split SIP Trunk configuration to inbound and outbound parts. - [#738](https://github.com/livekit/protocol/pull/738) ([@dennwc](https://github.com/dennwc))

- add Participant attributes key/val storage - [#733](https://github.com/livekit/protocol/pull/733) ([@davidzhao](https://github.com/davidzhao))

## 1.17.0

### Minor Changes

- Add support for additional SIP transports. - [#719](https://github.com/livekit/protocol/pull/719) ([@dennwc](https://github.com/dennwc))

- Add ICERestartWHIPResource to RPC - [#716](https://github.com/livekit/protocol/pull/716) ([@Sean-Der](https://github.com/Sean-Der))

### Patch Changes

- Added error code field to EgressInfo - [#714](https://github.com/livekit/protocol/pull/714) ([@frostbyte73](https://github.com/frostbyte73))

- Include node_id with analytics events - [#727](https://github.com/livekit/protocol/pull/727) ([@davidzhao](https://github.com/davidzhao))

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

## 1.12.0

### Patch Changes

- Fixed bounds check when masking short SIP numbers. - [#650](https://github.com/livekit/protocol/pull/650) ([@dennwc](https://github.com/dennwc))

- Add signal requests for local track updates - [#651](https://github.com/livekit/protocol/pull/651) ([@lukasIO](https://github.com/lukasIO))

- Allow sending DTMF when creating SIP participant. - [#658](https://github.com/livekit/protocol/pull/658) ([@dennwc](https://github.com/dennwc))

## 1.11.0

### Minor Changes

- Align package version with manually tagged golang module - [#646](https://github.com/livekit/protocol/pull/646) ([@lukasIO](https://github.com/lukasIO))

## 1.10.4

### Patch Changes

- Fix granular export paths - [#642](https://github.com/livekit/protocol/pull/642) ([@lukasIO](https://github.com/lukasIO))

## 1.10.3

### Patch Changes

- Export room stubs from package - [#640](https://github.com/livekit/protocol/pull/640) ([@lukasIO](https://github.com/lukasIO))

## 1.10.2

### Patch Changes

- Fix import paths - [#635](https://github.com/livekit/protocol/pull/635) ([@lukasIO](https://github.com/lukasIO))
