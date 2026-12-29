// Copyright 2023 LiveKit, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package auth

import (
	"errors"
	"maps"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/exp/slices"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/logger"
	"github.com/livekit/protocol/utils"
	"github.com/livekit/protocol/utils/protojson"
)

type RoomConfiguration livekit.RoomConfiguration

var ErrSensitiveCredentials = errors.New("room configuration should not contain sensitive credentials")

func (c *RoomConfiguration) Clone() *RoomConfiguration {
	if c == nil {
		return nil
	}
	return (*RoomConfiguration)(utils.CloneProto((*livekit.RoomConfiguration)(c)))
}

func (c *RoomConfiguration) MarshalJSON() ([]byte, error) {
	return protojson.Marshal((*livekit.RoomConfiguration)(c))
}

func (c *RoomConfiguration) UnmarshalJSON(data []byte) error {
	return protojson.Unmarshal(data, (*livekit.RoomConfiguration)(c))
}

// CheckCredentials checks if the room configuration contains sensitive credentials
// and returns an error if it does.
//
// This is used to prevent sensitive credentials from being leaked to the client.
// It is not used to validate the credentials themselves, as that is done by the
// egress service.
func (c *RoomConfiguration) CheckCredentials() error {
	if c.Egress == nil {
		return nil
	}

	if c.Egress.Participant != nil {
		for _, output := range c.Egress.Participant.FileOutputs {
			if err := checkOutputForCredentials(output.Output); err != nil {
				return err
			}
		}
		for _, output := range c.Egress.Participant.SegmentOutputs {
			if err := checkOutputForCredentials(output.Output); err != nil {
				return err
			}
		}
	}
	if c.Egress.Room != nil {
		for _, output := range c.Egress.Room.FileOutputs {
			if err := checkOutputForCredentials(output.Output); err != nil {
				return err
			}
		}
		for _, output := range c.Egress.Room.SegmentOutputs {
			if err := checkOutputForCredentials(output.Output); err != nil {
				return err
			}
		}
		for _, output := range c.Egress.Room.ImageOutputs {
			if err := checkOutputForCredentials(output.Output); err != nil {
				return err
			}
		}
		if len(c.Egress.Room.StreamOutputs) > 0 {
			// do not leak stream key
			return ErrSensitiveCredentials
		}
	}
	if c.Egress.Tracks != nil {
		if err := checkOutputForCredentials(c.Egress.Tracks.Output); err != nil {
			return err
		}
	}
	return nil
}

func checkOutputForCredentials(output any) error {
	if output == nil {
		return nil
	}

	switch msg := output.(type) {
	case *livekit.EncodedFileOutput_S3:
		if msg.S3.Secret != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.SegmentedFileOutput_S3:
		if msg.S3.Secret != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.AutoTrackEgress_S3:
		if msg.S3.Secret != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.EncodedFileOutput_Gcp:
		if msg.Gcp.Credentials != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.SegmentedFileOutput_Gcp:
		if msg.Gcp.Credentials != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.AutoTrackEgress_Gcp:
		if msg.Gcp.Credentials != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.EncodedFileOutput_Azure:
		if msg.Azure.AccountKey != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.SegmentedFileOutput_Azure:
		if msg.Azure.AccountKey != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.AutoTrackEgress_Azure:
		if msg.Azure.AccountKey != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.EncodedFileOutput_AliOSS:
		if msg.AliOSS.Secret != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.SegmentedFileOutput_AliOSS:
		if msg.AliOSS.Secret != "" {
			return ErrSensitiveCredentials
		}
	case *livekit.AutoTrackEgress_AliOSS:
		if msg.AliOSS.Secret != "" {
			return ErrSensitiveCredentials
		}
	}
	return nil
}

type ClaimGrants struct {
	Identity      string              `json:"identity,omitempty"`
	Name          string              `json:"name,omitempty"`
	Kind          string              `json:"kind,omitempty"`
	KindDetails   []string            `json:"kindDetails,omitempty"`
	Video         *VideoGrant         `json:"video,omitempty"`
	SIP           *SIPGrant           `json:"sip,omitempty"`
	Messaging     *MessagingGrant     `json:"messaging,omitempty"`
	Agent         *AgentGrant         `json:"agent,omitempty"`
	Inference     *InferenceGrant     `json:"inference,omitempty"`
	Observability *ObservabilityGrant `json:"observability,omitempty"`
	AgentEndpoint *AgentEndpointGrant `json:"agentEndpoint,omitempty"`
	Replay        *ReplayGrant        `json:"replay,omitempty"`
	AgentThread   *AgentThreadGrant   `json:"agentThread,omitempty"`
	AgentDatabase *AgentDatabaseGrant `json:"agentDatabase,omitempty"`
	AgentStream   *AgentStreamGrant   `json:"agentStream,omitempty"`
	// Room configuration to use if this participant initiates the room
	RoomConfig *RoomConfiguration `json:"roomConfig,omitempty"`
	// Cloud-only, config preset to use
	// when both room and roomPreset are set, parameters in room overrides the preset
	RoomPreset string `json:"roomPreset,omitempty"`
	// for verifying integrity of the message body
	Sha256   string `json:"sha256,omitempty"`
	Metadata string `json:"metadata,omitempty"`
	// Key/value attributes to attach to the participant
	Attributes map[string]string `json:"attributes,omitempty"`
}

func (c *ClaimGrants) SetParticipantKind(kind livekit.ParticipantInfo_Kind) {
	c.Kind = kindFromProto(kind)
}

func (c *ClaimGrants) GetParticipantKind() livekit.ParticipantInfo_Kind {
	return kindToProto(c.Kind)
}

func (c *ClaimGrants) SetKindDetail(details ...livekit.ParticipantInfo_KindDetail) {
	c.KindDetails = kindDetailsFromProto(details)
}

func (c *ClaimGrants) GetKindDetails() []livekit.ParticipantInfo_KindDetail {
	return kindDetailsToProto(c.KindDetails)
}

func (c *ClaimGrants) GetRoomConfiguration() *livekit.RoomConfiguration {
	if c.RoomConfig == nil {
		return nil
	}
	return (*livekit.RoomConfiguration)(c.RoomConfig)
}

func (c *ClaimGrants) Clone() *ClaimGrants {
	if c == nil {
		return nil
	}

	clone := *c
	clone.Video = c.Video.Clone()
	clone.SIP = c.SIP.Clone()
	clone.Messaging = c.Messaging.Clone()
	clone.Agent = c.Agent.Clone()
	clone.Inference = c.Inference.Clone()
	clone.Observability = c.Observability.Clone()
	clone.AgentEndpoint = c.AgentEndpoint.Clone()
	clone.Replay = c.Replay.Clone()
	clone.AgentThread = c.AgentThread.Clone()
	clone.AgentDatabase = c.AgentDatabase.Clone()
	clone.AgentStream = c.AgentStream.Clone()
	clone.Attributes = maps.Clone(c.Attributes)
	clone.RoomConfig = c.RoomConfig.Clone()
	if len(c.KindDetails) > 0 {
		clone.KindDetails = append([]string{}, c.KindDetails...)
	}

	return &clone
}

func (c *ClaimGrants) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if c == nil {
		return nil
	}

	e.AddString("Identity", c.Identity)
	e.AddString("Kind", c.Kind)
	zap.Strings("KindDetails", c.KindDetails).AddTo(e)
	e.AddObject("Video", c.Video)
	e.AddObject("SIP", c.SIP)
	e.AddObject("Messaging", c.Messaging)
	e.AddObject("Agent", c.Agent)
	e.AddObject("Inference", c.Inference)
	e.AddObject("Observability", c.Observability)
	e.AddObject("AgentEndpoint", c.AgentEndpoint)
	e.AddObject("Replay", c.Replay)
	e.AddObject("AgentThread", c.AgentThread)
	e.AddObject("AgentDatabase", c.AgentDatabase)
	e.AddObject("AgentStream", c.AgentStream)
	e.AddObject("RoomConfig", logger.Proto((*livekit.RoomConfiguration)(c.RoomConfig)))
	e.AddString("RoomPreset", c.RoomPreset)
	return nil
}

// -------------------------------------------------------------

type VideoGrant struct {
	// actions on rooms
	RoomCreate bool `json:"roomCreate,omitempty"`
	RoomList   bool `json:"roomList,omitempty"`
	RoomRecord bool `json:"roomRecord,omitempty"`

	// actions on a particular room
	RoomAdmin bool   `json:"roomAdmin,omitempty"`
	RoomJoin  bool   `json:"roomJoin,omitempty"`
	Room      string `json:"room,omitempty"`

	// permissions within a room. each is optional and evaluated on its own: an
	// unset (nil) field defaults to granted, so setting only one of these still
	// leaves the others granted. set a field to false to deny it. CanPublishData,
	// when unset, defaults to the effective CanPublish value.
	CanPublish     *bool `json:"canPublish,omitempty"`
	CanSubscribe   *bool `json:"canSubscribe,omitempty"`
	CanPublishData *bool `json:"canPublishData,omitempty"`
	// TrackSource types that a participant may publish.
	// When set, it supersedes CanPublish. Only sources explicitly set here can be published
	CanPublishSources []string `json:"canPublishSources,omitempty"` // keys keep track of each source
	// by default, a participant is not allowed to update its own metadata
	CanUpdateOwnMetadata *bool `json:"canUpdateOwnMetadata,omitempty"`

	// actions on ingresses
	IngressAdmin bool `json:"ingressAdmin,omitempty"` // applies to all ingress

	// participant is not visible to other participants
	Hidden bool `json:"hidden,omitempty"`
	// indicates to the room that current participant is a recorder
	Recorder bool `json:"recorder,omitempty"`
	// indicates that the holder can register as an Agent framework worker
	Agent bool `json:"agent,omitempty"`

	// if a participant can subscribe to metrics
	CanSubscribeMetrics *bool `json:"canSubscribeMetrics,omitempty"`

	// if a participant can manage an agent session via RemoteSession
	CanManageAgentSession *bool `json:"canManageAgentSession,omitempty"`

	// Sensitivity classes of data packets a participant may receive, e.g. ["call_input"] for SC_CALL_INPUT
	CanReceiveSensitiveData []string `json:"canReceiveSensitiveData,omitempty"`

	// destination room which this participant can forward to
	DestinationRoom string `json:"destinationRoom,omitempty"`
}

func (v *VideoGrant) SetCanPublish(val bool) {
	v.CanPublish = &val
}

func (v *VideoGrant) SetCanPublishData(val bool) {
	v.CanPublishData = &val
}

func (v *VideoGrant) SetCanSubscribe(val bool) {
	v.CanSubscribe = &val
}

func (v *VideoGrant) SetCanPublishSources(sources []livekit.TrackSource) {
	v.CanPublishSources = make([]string, 0, len(sources))
	for _, s := range sources {
		v.CanPublishSources = append(v.CanPublishSources, sourceToString(s))
	}
}

func (v *VideoGrant) SetCanUpdateOwnMetadata(val bool) {
	v.CanUpdateOwnMetadata = &val
}

func (v *VideoGrant) SetCanSubscribeMetrics(val bool) {
	v.CanSubscribeMetrics = &val
}

func (v *VideoGrant) SetCanManageAgentSession(val bool) {
	v.CanManageAgentSession = &val
}

func (v *VideoGrant) SetCanReceiveSensitiveData(classes []livekit.SensitivityClass) {
	v.CanReceiveSensitiveData = nil
	for _, c := range normalizeSensitivityClasses(classes) {
		v.CanReceiveSensitiveData = append(v.CanReceiveSensitiveData, sensitivityClassToString(c))
	}
}

func (v *VideoGrant) GetCanPublish() bool {
	if v.CanPublish == nil {
		return true
	}
	return *v.CanPublish
}

func (v *VideoGrant) GetCanPublishSource(source livekit.TrackSource) bool {
	if !v.GetCanPublish() {
		return false
	}
	// don't differentiate between nil and unset, since that distinction doesn't survive serialization
	if len(v.CanPublishSources) == 0 {
		return true
	}
	sourceStr := sourceToString(source)
	for _, s := range v.CanPublishSources {
		if s == sourceStr {
			return true
		}
	}
	return false
}

func (v *VideoGrant) GetCanPublishSources() []livekit.TrackSource {
	if len(v.CanPublishSources) == 0 {
		return nil
	}

	sources := make([]livekit.TrackSource, 0, len(v.CanPublishSources))
	for _, s := range v.CanPublishSources {
		sources = append(sources, sourceToProto(s))
	}
	return sources
}

func (v *VideoGrant) GetCanPublishData() bool {
	if v.CanPublishData == nil {
		return v.GetCanPublish()
	}
	return *v.CanPublishData
}

func (v *VideoGrant) GetCanSubscribe() bool {
	if v.CanSubscribe == nil {
		return true
	}
	return *v.CanSubscribe
}

func (v *VideoGrant) GetCanUpdateOwnMetadata() bool {
	if v.CanUpdateOwnMetadata == nil {
		return false
	}
	return *v.CanUpdateOwnMetadata
}

func (v *VideoGrant) GetCanSubscribeMetrics() bool {
	if v.CanSubscribeMetrics == nil {
		return false
	}
	return *v.CanSubscribeMetrics
}

func (v *VideoGrant) GetCanManageAgentSession() bool {
	if v.CanManageAgentSession == nil {
		return false
	}
	return *v.CanManageAgentSession
}

func (v *VideoGrant) GetCanReceiveSensitiveData() []livekit.SensitivityClass {
	var classes []livekit.SensitivityClass
	for _, s := range v.CanReceiveSensitiveData {
		classes = append(classes, sensitivityClassToProto(s))
	}
	return normalizeSensitivityClasses(classes)
}

func (v *VideoGrant) CanReceiveSensitivityClass(c livekit.SensitivityClass) bool {
	if c == livekit.SensitivityClass_SC_NONE {
		return false
	}
	for _, s := range v.CanReceiveSensitiveData {
		if sensitivityClassToProto(s) == c {
			return true
		}
	}
	return false
}

func (v *VideoGrant) MatchesPermission(permission *livekit.ParticipantPermission) bool {
	if permission == nil {
		return false
	}

	if v.GetCanPublish() != permission.CanPublish {
		return false
	}
	if v.GetCanPublishData() != permission.CanPublishData {
		return false
	}
	if v.GetCanSubscribe() != permission.CanSubscribe {
		return false
	}
	if v.GetCanUpdateOwnMetadata() != permission.CanUpdateMetadata {
		return false
	}
	if v.Hidden != permission.Hidden {
		return false
	}
	if v.Recorder != permission.Recorder {
		return false
	}
	// Agent is skipped, it comes only from a signed token
	if !slices.Equal(v.GetCanPublishSources(), permission.CanPublishSources) {
		return false
	}
	if v.GetCanSubscribeMetrics() != permission.CanSubscribeMetrics {
		return false
	}
	if v.GetCanManageAgentSession() != permission.CanManageAgentSession {
		return false
	}
	if !slices.Equal(v.GetCanReceiveSensitiveData(), normalizeSensitivityClasses(permission.CanReceiveSensitiveData)) {
		return false
	}

	return true
}

func (v *VideoGrant) UpdateFromPermission(permission *livekit.ParticipantPermission) {
	if permission == nil {
		return
	}

	v.SetCanPublish(permission.CanPublish)
	v.SetCanPublishData(permission.CanPublishData)
	v.SetCanPublishSources(permission.CanPublishSources)
	v.SetCanSubscribe(permission.CanSubscribe)
	v.SetCanUpdateOwnMetadata(permission.CanUpdateMetadata)
	v.Hidden = permission.Hidden
	v.Recorder = permission.Recorder
	// Agent is skipped, it comes only from a signed token
	v.SetCanSubscribeMetrics(permission.CanSubscribeMetrics)
	v.SetCanManageAgentSession(permission.CanManageAgentSession)
	v.SetCanReceiveSensitiveData(permission.CanReceiveSensitiveData)
}

func (v *VideoGrant) ToPermission() *livekit.ParticipantPermission {
	return &livekit.ParticipantPermission{
		CanPublish:              v.GetCanPublish(),
		CanPublishData:          v.GetCanPublishData(),
		CanSubscribe:            v.GetCanSubscribe(),
		CanPublishSources:       v.GetCanPublishSources(),
		CanUpdateMetadata:       v.GetCanUpdateOwnMetadata(),
		Hidden:                  v.Hidden,
		Recorder:                v.Recorder,
		Agent:                   v.Agent,
		CanSubscribeMetrics:     v.GetCanSubscribeMetrics(),
		CanManageAgentSession:   v.GetCanManageAgentSession(),
		CanReceiveSensitiveData: v.GetCanReceiveSensitiveData(),
	}
}

func (v *VideoGrant) Clone() *VideoGrant {
	if v == nil {
		return nil
	}

	clone := *v

	if v.CanPublish != nil {
		canPublish := *v.CanPublish
		clone.CanPublish = &canPublish
	}

	if v.CanSubscribe != nil {
		canSubscribe := *v.CanSubscribe
		clone.CanSubscribe = &canSubscribe
	}

	if v.CanPublishData != nil {
		canPublishData := *v.CanPublishData
		clone.CanPublishData = &canPublishData
	}

	if v.CanPublishSources != nil {
		clone.CanPublishSources = make([]string, len(v.CanPublishSources))
		copy(clone.CanPublishSources, v.CanPublishSources)
	}

	if v.CanUpdateOwnMetadata != nil {
		canUpdateOwnMetadata := *v.CanUpdateOwnMetadata
		clone.CanUpdateOwnMetadata = &canUpdateOwnMetadata
	}

	if v.CanSubscribeMetrics != nil {
		canSubscribeMetrics := *v.CanSubscribeMetrics
		clone.CanSubscribeMetrics = &canSubscribeMetrics
	}

	if v.CanManageAgentSession != nil {
		canManageAgentSession := *v.CanManageAgentSession
		clone.CanManageAgentSession = &canManageAgentSession
	}

	clone.CanReceiveSensitiveData = slices.Clone(v.CanReceiveSensitiveData)

	return &clone
}

func (v *VideoGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if v == nil {
		return nil
	}

	logBoolPtr := func(prop string, val *bool) {
		if val == nil {
			e.AddString(prop, "not-set")
		} else {
			e.AddBool(prop, *val)
		}
	}

	logBoolPtr("RoomCreate", &v.RoomCreate)
	logBoolPtr("RoomList", &v.RoomList)
	logBoolPtr("RoomRecord", &v.RoomRecord)

	logBoolPtr("RoomAdmin", &v.RoomAdmin)
	logBoolPtr("RoomJoin", &v.RoomJoin)
	e.AddString("Room", v.Room)

	logBoolPtr("CanPublish", v.CanPublish)
	logBoolPtr("CanSubscribe", v.CanSubscribe)
	logBoolPtr("CanPublishData", v.CanPublishData)
	e.AddArray("CanPublishSources", logger.StringSlice(v.CanPublishSources))
	logBoolPtr("CanUpdateOwnMetadata", v.CanUpdateOwnMetadata)

	logBoolPtr("IngressAdmin", &v.IngressAdmin)

	logBoolPtr("Hidden", &v.Hidden)
	logBoolPtr("Recorder", &v.Recorder)
	logBoolPtr("Agent", &v.Agent)

	logBoolPtr("CanSubscribeMetrics", v.CanSubscribeMetrics)
	logBoolPtr("CanManageAgentSession", v.CanManageAgentSession)
	e.AddArray("CanReceiveSensitiveData", logger.StringSlice(v.CanReceiveSensitiveData))
	e.AddString("DestinationRoom", v.DestinationRoom)
	return nil
}

// ----------------------------------------------------------------

type SIPGrant struct {
	// Admin grants access to all SIP features.
	Admin bool `json:"admin,omitempty"`

	// Call allows making outbound SIP calls.
	Call bool `json:"call,omitempty"`
}

func (s *SIPGrant) Clone() *SIPGrant {
	if s == nil {
		return nil
	}

	clone := *s

	return &clone
}

func (s *SIPGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("Admin", s.Admin)
	e.AddBool("Call", s.Call)
	return nil
}

// ------------------------------------------------------------------

type MessagingGrant struct {
	// Admin grants access to all messaging features.
	Admin bool `json:"admin,omitempty"`

	// Send allows sending outbound messages.
	Send bool `json:"send,omitempty"`
}

func (s *MessagingGrant) Clone() *MessagingGrant {
	if s == nil {
		return nil
	}

	clone := *s

	return &clone
}

func (s *MessagingGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("Admin", s.Admin)
	e.AddBool("Send", s.Send)
	return nil
}

// ------------------------------------------------------------------

type AgentGrant struct {
	// Admin grants to create/update/delete Cloud Agents.
	Admin bool `json:"admin,omitempty"`
	// SimulationAdmin grants access to manage simulations and scenarios for evaluating agents.
	SimulationAdmin bool `json:"simulationAdmin,omitempty"`
	// DispatchAdmin grants access to manage a project's agent dispatch queue.
	DispatchAdmin bool `json:"dispatchAdmin,omitempty"`
}

func (s *AgentGrant) Clone() *AgentGrant {
	if s == nil {
		return nil
	}

	clone := *s

	return &clone
}

func (s *AgentGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("Admin", s.Admin)
	e.AddBool("SimulationAdmin", s.SimulationAdmin)
	e.AddBool("DispatchAdmin", s.DispatchAdmin)
	return nil
}

// ------------------------------------------------------------------

type InferenceGrant struct {
	// Perform grants to all inference features (LLM, STT, TTS)
	Perform bool `json:"perform,omitempty"`
}

func (s *InferenceGrant) Clone() *InferenceGrant {
	if s == nil {
		return nil
	}

	clone := *s

	return &clone
}

func (s *InferenceGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("Perform", s.Perform)
	return nil
}

// ------------------------------------------------------------------

type ObservabilityGrant struct {
	// Write grants to publish observability data on all observability routes,
	// including client SDK telemetry (/observability/client/*)
	Write bool `json:"write,omitempty"`
	// ClientWrite grants to publish client SDK telemetry only (/observability/client/*).
	// Write already includes this access.
	ClientWrite bool `json:"clientWrite,omitempty"`
}

func (s *ObservabilityGrant) Clone() *ObservabilityGrant {
	if s == nil {
		return nil
	}

	clone := *s

	return &clone
}

func (s *ObservabilityGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("Write", s.Write)
	e.AddBool("ClientWrite", s.ClientWrite)
	return nil
}

// ------------------------------------------------------------------

type AgentEndpointGrant struct {
	// Call grants to invoke an agent's non-public HTTP endpoints.
	Call bool `json:"call,omitempty"`
	// AgentName restricts the grant to one agent; empty grants every agent in the project.
	AgentName string `json:"agentName,omitempty"`
	// Deployment restricts the grant to one deployment; empty grants every
	// deployment. A worker registered without one is addressed as "default".
	Deployment string `json:"deployment,omitempty"`
}

// Allows reports whether the grant authorizes calling non-public endpoints of
// (agentName, deployment). Matching is exact and case-sensitive; an empty scope
// field matches any value.
func (s *AgentEndpointGrant) Allows(agentName, deployment string) bool {
	if s == nil || !s.Call {
		return false
	}
	if s.AgentName != "" && s.AgentName != agentName {
		return false
	}
	return s.Deployment == "" || s.Deployment == deployment
}

func (s *AgentEndpointGrant) Clone() *AgentEndpointGrant {
	if s == nil {
		return nil
	}

	clone := *s

	return &clone
}

func (s *AgentEndpointGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("Call", s.Call)
	e.AddString("AgentName", s.AgentName)
	e.AddString("Deployment", s.Deployment)
	return nil
}

// ------------------------------------------------------------------

// ReplayGrant gives a token access to the replays of rooms. Each action has
// its own flag, and no flag includes another: an export needs Read and Admin.
type ReplayGrant struct {
	// Read grants to list replays and to play one back into a room.
	Read bool `json:"read,omitempty"`
	// Write grants to record a room for replay.
	Write bool `json:"write,omitempty"`
	// Admin grants to delete a replay and, together with Read, to export one.
	Admin bool `json:"admin,omitempty"`
	// Room restricts the grant to the replays of one room, by room name; empty
	// grants every room in the project.
	Room string `json:"room,omitempty"`
}

// AllowsRoom reports whether the grant covers the replays of room. Matching is
// exact and case-sensitive; an empty Room matches every room. It does not
// check an action: the caller checks the flag of the action too.
func (s *ReplayGrant) AllowsRoom(room string) bool {
	return s != nil && (s.Room == "" || s.Room == room)
}

func (s *ReplayGrant) Clone() *ReplayGrant {
	if s == nil {
		return nil
	}

	clone := *s

	return &clone
}

func (s *ReplayGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("Read", s.Read)
	e.AddBool("Write", s.Write)
	e.AddBool("Admin", s.Admin)
	e.AddString("Room", s.Room)
	return nil
}

// ------------------------------------------------------------------

// AgentThreadGrant gives a token access to threads, across the project's
// agents: list and create within Scope, and read, write and delete the threads
// in ThreadIDs. All extends it to every thread and scope of the project; the
// action flags still apply. SQL opens a covered thread's database, whose id is
// the thread's. It grants thread data only; which endpoints a token may call is
// agentEndpoint's.
type AgentThreadGrant struct {
	All       bool     `json:"all,omitempty"`
	Scope     string   `json:"scope,omitempty"`
	ThreadIDs []string `json:"threadIds,omitempty"`
	List      bool     `json:"list,omitempty"`
	Create    bool     `json:"create,omitempty"`
	Write     bool     `json:"write,omitempty"`
	Read      bool     `json:"read,omitempty"`
	Delete    bool     `json:"delete,omitempty"`
	SQL       bool     `json:"sql,omitempty"`
}

// CanCreate reports whether the holder may create threads in scope. A scoped
// grant creates only in its own scope.
func (s *AgentThreadGrant) CanCreate(scope string) bool {
	return s != nil && s.Create && s.inScope(scope)
}

// CanList reports whether the holder may list the threads of scope.
func (s *AgentThreadGrant) CanList(scope string) bool {
	return s != nil && s.List && s.inScope(scope)
}

// CanUpdate reports whether the holder may change threadID's attributes and
// idle TTL.
func (s *AgentThreadGrant) CanUpdate(threadID string) bool {
	return s != nil && s.Write && s.includes(threadID)
}

// CanRead reports whether the holder may read threadID.
func (s *AgentThreadGrant) CanRead(threadID string) bool {
	return s != nil && s.Read && s.includes(threadID)
}

// CanWrite reports whether the holder may send to threadID.
func (s *AgentThreadGrant) CanWrite(threadID string) bool {
	return s != nil && s.Write && s.includes(threadID)
}

// CanDelete reports whether the holder may delete threadID.
func (s *AgentThreadGrant) CanDelete(threadID string) bool {
	return s != nil && s.Delete && s.includes(threadID)
}

// CanSQL reports whether the holder may open threadID's database.
func (s *AgentThreadGrant) CanSQL(threadID string) bool {
	return s != nil && s.SQL && s.includes(threadID)
}

func (s *AgentThreadGrant) inScope(scope string) bool {
	return s.All || (s.Scope != "" && s.Scope == scope)
}

func (s *AgentThreadGrant) includes(threadID string) bool {
	return threadID != "" && (s.All || slices.Contains(s.ThreadIDs, threadID))
}

func (s *AgentThreadGrant) Clone() *AgentThreadGrant {
	if s == nil {
		return nil
	}

	clone := *s
	if len(s.ThreadIDs) > 0 {
		clone.ThreadIDs = append([]string{}, s.ThreadIDs...)
	}

	return &clone
}

func (s *AgentThreadGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	e.AddBool("All", s.All)
	e.AddString("Scope", s.Scope)
	zap.Strings("ThreadIDs", s.ThreadIDs).AddTo(e)
	e.AddBool("List", s.List)
	e.AddBool("Create", s.Create)
	e.AddBool("Write", s.Write)
	e.AddBool("Read", s.Read)
	e.AddBool("Delete", s.Delete)
	e.AddBool("SQL", s.SQL)
	return nil
}

// ------------------------------------------------------------------

// AgentDatabaseGrant gives a token access to standalone agent databases
// ("DB_..."): Read, Write and Delete apply to the databases in DatabaseIDs,
// Create and List to the project. A thread's own database is agentThread's,
// with SQL.
type AgentDatabaseGrant struct {
	DatabaseIDs []string `json:"databaseIds,omitempty"`
	Read        bool     `json:"read,omitempty"`
	Write       bool     `json:"write,omitempty"`
	Delete      bool     `json:"delete,omitempty"`
	Create      bool     `json:"create,omitempty"`
	List        bool     `json:"list,omitempty"`
}

// CanRead reports whether the holder may read databaseID.
func (s *AgentDatabaseGrant) CanRead(databaseID string) bool {
	return s != nil && s.Read && s.includes(databaseID)
}

// CanWrite reports whether the holder may write databaseID.
func (s *AgentDatabaseGrant) CanWrite(databaseID string) bool {
	return s != nil && s.Write && s.includes(databaseID)
}

// CanDelete reports whether the holder may delete databaseID.
func (s *AgentDatabaseGrant) CanDelete(databaseID string) bool {
	return s != nil && s.Delete && s.includes(databaseID)
}

// CanCreate reports whether the holder may create databases.
func (s *AgentDatabaseGrant) CanCreate() bool {
	return s != nil && s.Create
}

// CanList reports whether the holder may list the project's databases.
func (s *AgentDatabaseGrant) CanList() bool {
	return s != nil && s.List
}

func (s *AgentDatabaseGrant) includes(databaseID string) bool {
	return databaseID != "" && slices.Contains(s.DatabaseIDs, databaseID)
}

func (s *AgentDatabaseGrant) Clone() *AgentDatabaseGrant {
	if s == nil {
		return nil
	}

	clone := *s
	if len(s.DatabaseIDs) > 0 {
		clone.DatabaseIDs = append([]string{}, s.DatabaseIDs...)
	}

	return &clone
}

func (s *AgentDatabaseGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	zap.Strings("DatabaseIDs", s.DatabaseIDs).AddTo(e)
	e.AddBool("Read", s.Read)
	e.AddBool("Write", s.Write)
	e.AddBool("Delete", s.Delete)
	e.AddBool("Create", s.Create)
	e.AddBool("List", s.List)
	return nil
}

// ------------------------------------------------------------------

// AgentStreamGrant gives a token access to durable streams by name. A name in
// Streams covers that stream; one ending in "/" covers every stream whose name
// starts with it, so one token can follow a whole session ("booking/42/").
// Read, Write, Create and Delete apply to the streams covered, List to the
// project.
type AgentStreamGrant struct {
	Streams []string `json:"streams,omitempty"`
	Read    bool     `json:"read,omitempty"`
	Write   bool     `json:"write,omitempty"`
	Create  bool     `json:"create,omitempty"`
	Delete  bool     `json:"delete,omitempty"`
	List    bool     `json:"list,omitempty"`
}

// CanRead reports whether the holder may read stream name.
func (s *AgentStreamGrant) CanRead(name string) bool {
	return s != nil && s.Read && s.includes(name)
}

// CanWrite reports whether the holder may append to and close stream name.
func (s *AgentStreamGrant) CanWrite(name string) bool {
	return s != nil && s.Write && s.includes(name)
}

// CanCreate reports whether the holder may create stream name.
func (s *AgentStreamGrant) CanCreate(name string) bool {
	return s != nil && s.Create && s.includes(name)
}

// CanDelete reports whether the holder may delete stream name.
func (s *AgentStreamGrant) CanDelete(name string) bool {
	return s != nil && s.Delete && s.includes(name)
}

// CanList reports whether the holder may list the project's streams.
func (s *AgentStreamGrant) CanList() bool {
	return s != nil && s.List
}

func (s *AgentStreamGrant) includes(name string) bool {
	if name == "" {
		return false
	}
	for _, g := range s.Streams {
		if g == name || strings.HasSuffix(g, "/") && len(name) > len(g) && strings.HasPrefix(name, g) {
			return true
		}
	}
	return false
}

func (s *AgentStreamGrant) Clone() *AgentStreamGrant {
	if s == nil {
		return nil
	}

	clone := *s
	if len(s.Streams) > 0 {
		clone.Streams = append([]string{}, s.Streams...)
	}

	return &clone
}

func (s *AgentStreamGrant) MarshalLogObject(e zapcore.ObjectEncoder) error {
	if s == nil {
		return nil
	}

	zap.Strings("Streams", s.Streams).AddTo(e)
	e.AddBool("Read", s.Read)
	e.AddBool("Write", s.Write)
	e.AddBool("Create", s.Create)
	e.AddBool("Delete", s.Delete)
	e.AddBool("List", s.List)
	return nil
}

// ------------------------------------------------------------------

func sourceToString(source livekit.TrackSource) string {
	return strings.ToLower(source.String())
}

func sourceToProto(sourceStr string) livekit.TrackSource {
	if val, ok := livekit.TrackSource_value[strings.ToUpper(sourceStr)]; ok {
		return livekit.TrackSource(val)
	}
	return livekit.TrackSource_UNKNOWN
}

const sensitivityClassPrefix = "SC_"

func sensitivityClassToString(c livekit.SensitivityClass) string {
	return strings.ToLower(strings.TrimPrefix(c.String(), sensitivityClassPrefix))
}

func sensitivityClassToProto(s string) livekit.SensitivityClass {
	for v, name := range livekit.SensitivityClass_name {
		if strings.EqualFold(strings.TrimPrefix(name, sensitivityClassPrefix), s) {
			return livekit.SensitivityClass(v)
		}
	}
	return livekit.SensitivityClass_SC_NONE
}

func normalizeSensitivityClasses(classes []livekit.SensitivityClass) []livekit.SensitivityClass {
	var out []livekit.SensitivityClass
	for _, c := range classes {
		if _, known := livekit.SensitivityClass_name[int32(c)]; known && c != livekit.SensitivityClass_SC_NONE {
			out = append(out, c)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func kindFromProto(source livekit.ParticipantInfo_Kind) string {
	return strings.ToLower(source.String())
}

func kindToProto(sourceStr string) livekit.ParticipantInfo_Kind {
	if val, ok := livekit.ParticipantInfo_Kind_value[strings.ToUpper(sourceStr)]; ok {
		return livekit.ParticipantInfo_Kind(val)
	}
	return livekit.ParticipantInfo_STANDARD
}

func kindDetailsFromProto(details []livekit.ParticipantInfo_KindDetail) []string {
	result := make([]string, 0, len(details))
	for _, d := range details {
		result = append(result, strings.ToLower(d.String()))
	}
	return result
}

func kindDetailsToProto(details []string) []livekit.ParticipantInfo_KindDetail {
	result := make([]livekit.ParticipantInfo_KindDetail, 0, len(details))
	for _, d := range details {
		if val, ok := livekit.ParticipantInfo_KindDetail_value[strings.ToUpper(d)]; ok {
			result = append(result, livekit.ParticipantInfo_KindDetail(val))
		}
	}
	return result
}
