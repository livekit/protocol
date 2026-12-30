// Copyright 2026 LiveKit, Inc.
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

package egress

import (
	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/rpc"
)

const (
	defaultRoomCompositeCpuCost      = 4
	defaultAudioRoomCompositeCpuCost = 1
	defaultWebCpuCost                = 4
	defaultAudioWebCpuCost           = 1
	defaultParticipantCpuCost        = 2
	defaultTrackCompositeCpuCost     = 1
	defaultTrackCpuCost              = 0.5

	defaultWidth  = 1280
	defaultHeight = 720
)

// CostTable holds the static CPU (cores) and memory (GB) cost of each kind of egress request.
type CostTable struct {
	MemoryCost                      float64 `yaml:"memory_cost"`
	RoomCompositeCpuCost            float64 `yaml:"room_composite_cpu_cost"`
	RoomComposite1080p60CpuCost     float64 `yaml:"room_composite_1080p60_cpu_cost"` // 1080p or larger above 30 fps
	AudioRoomCompositeCpuCost       float64 `yaml:"audio_room_composite_cpu_cost"`
	SDKAudioRoomCompositeCpuCost    float64 `yaml:"sdk_audio_room_composite_cpu_cost"`
	SDKAudioRoomCompositeMemoryCost float64 `yaml:"sdk_audio_room_composite_memory_cost"`
	WebCpuCost                      float64 `yaml:"web_cpu_cost"`
	AudioWebCpuCost                 float64 `yaml:"audio_web_cpu_cost"`
	ParticipantCpuCost              float64 `yaml:"participant_cpu_cost"`
	TrackCompositeCpuCost           float64 `yaml:"track_composite_cpu_cost"`
	TrackCpuCost                    float64 `yaml:"track_cpu_cost"`
	TrackMemoryCost                 float64 `yaml:"track_memory_cost"`
}

// Cost is what a request reserves on a node. Web is set when it runs in Chrome.
type Cost struct {
	CPU    float64
	Memory float64
	Web    bool
}

type CostOptions struct {
	// TemplateSDK is set when templates without a custom base URL run on the SDK compositor.
	TemplateSDK bool
}

type templateSource interface {
	GetLayout() string
	GetAudioOnly() bool
	GetCustomBaseUrl() string
}

type encodingSource interface {
	GetPreset() livekit.EncodingOptionsPreset
	GetAdvanced() *livekit.EncodingOptions
}

type encodedRequest interface {
	EgressRequest
	encodingSource
}

var _ encodedRequest = (*livekit.StartEgressRequest)(nil)
var _ encodedRequest = (*livekit.ExportReplayRequest)(nil)

// ApplyDefaults fills every unset CPU cost. Memory costs default to MemoryCost.
func (t *CostTable) ApplyDefaults() {
	setDefault(&t.RoomCompositeCpuCost, defaultRoomCompositeCpuCost)
	setDefault(&t.RoomComposite1080p60CpuCost, t.RoomCompositeCpuCost)
	setDefault(&t.AudioRoomCompositeCpuCost, defaultAudioRoomCompositeCpuCost)
	setDefault(&t.SDKAudioRoomCompositeCpuCost, t.AudioRoomCompositeCpuCost)
	setDefault(&t.SDKAudioRoomCompositeMemoryCost, t.MemoryCost)
	setDefault(&t.WebCpuCost, defaultWebCpuCost)
	setDefault(&t.AudioWebCpuCost, defaultAudioWebCpuCost)
	setDefault(&t.ParticipantCpuCost, defaultParticipantCpuCost)
	setDefault(&t.TrackCompositeCpuCost, defaultTrackCompositeCpuCost)
	setDefault(&t.TrackCpuCost, defaultTrackCpuCost)
	setDefault(&t.TrackMemoryCost, t.MemoryCost)
}

func setDefault(v *float64, d float64) {
	if *v <= 0 {
		*v = d
	}
}

// Resolve returns the static cost of a request. It reports false, with no CPU cost,
// for a request or source it does not recognize.
func (t *CostTable) Resolve(req *rpc.StartEgressRequest, opts CostOptions) (Cost, bool) {
	switch r := req.GetRequest().(type) {
	case *rpc.StartEgressRequest_Egress:
		return t.encoded(r.Egress, opts)
	case *rpc.StartEgressRequest_Replay:
		return t.encoded(r.Replay, opts)
	case *rpc.StartEgressRequest_RoomComposite:
		return t.template(r.RoomComposite, r.RoomComposite, opts), true
	case *rpc.StartEgressRequest_Web:
		return t.web(r.Web.GetAudioOnly()), true
	case *rpc.StartEgressRequest_Participant:
		return Cost{CPU: t.ParticipantCpuCost, Memory: t.MemoryCost}, true
	case *rpc.StartEgressRequest_TrackComposite:
		return Cost{CPU: t.TrackCompositeCpuCost, Memory: t.MemoryCost}, true
	case *rpc.StartEgressRequest_Track:
		return Cost{CPU: t.TrackCpuCost, Memory: t.TrackMemoryCost}, true
	}
	return t.unknown(), false
}

func (t *CostTable) encoded(req encodedRequest, opts CostOptions) (Cost, bool) {
	switch {
	case req.GetTemplate() != nil:
		return t.template(req.GetTemplate(), req, opts), true
	case req.GetWeb() != nil:
		return t.web(req.GetWeb().GetAudioOnly()), true
	case req.GetMedia() != nil:
		if CopiesTracks(req) {
			return Cost{CPU: t.TrackCpuCost, Memory: t.TrackMemoryCost}, true
		}
		return t.media(req.GetMedia()), true
	}
	return t.unknown(), false
}

func (t *CostTable) template(src templateSource, enc encodingSource, opts CostOptions) Cost {
	web := !UsesSDKSource(src, opts)
	switch {
	case !src.GetAudioOnly() && is1080p60(enc):
		return Cost{CPU: t.RoomComposite1080p60CpuCost, Memory: t.MemoryCost, Web: web}
	case !src.GetAudioOnly():
		return Cost{CPU: t.RoomCompositeCpuCost, Memory: t.MemoryCost, Web: web}
	case web:
		return Cost{CPU: t.AudioRoomCompositeCpuCost, Memory: t.MemoryCost, Web: true}
	}
	return Cost{CPU: t.SDKAudioRoomCompositeCpuCost, Memory: t.SDKAudioRoomCompositeMemoryCost}
}

func (t *CostTable) web(audioOnly bool) Cost {
	if audioOnly {
		return Cost{CPU: t.AudioWebCpuCost, Memory: t.MemoryCost, Web: true}
	}
	return Cost{CPU: t.WebCpuCost, Memory: t.MemoryCost, Web: true}
}

func (t *CostTable) media(m *livekit.MediaSource) Cost {
	switch {
	case m.GetVideos() != nil:
		return Cost{CPU: t.videos(m.GetVideos()), Memory: t.MemoryCost}
	case m.GetVideo() == nil && !capturesAudio(m.GetAudio()) && m.GetData() != nil:
		return Cost{CPU: t.TrackCpuCost, Memory: t.TrackMemoryCost}
	case m.GetVideo() == nil:
		return Cost{CPU: t.SDKAudioRoomCompositeCpuCost, Memory: t.SDKAudioRoomCompositeMemoryCost}
	case m.GetParticipantVideo() != nil:
		return Cost{CPU: t.ParticipantCpuCost, Memory: t.MemoryCost}
	}
	return Cost{CPU: t.TrackCompositeCpuCost, Memory: t.MemoryCost}
}

// capturesAudio reports whether an audio config selects any audio. A config with
// no routes and capture_all unset selects none.
func capturesAudio(a *livekit.AudioConfig) bool {
	return a.GetCaptureAll() || len(a.GetRoutes()) > 0
}

// videos prices one track composite per including selector, capped at the room composite cost.
func (t *CostTable) videos(v *livekit.VideoConfig) float64 {
	if v.GetCaptureAll() {
		return t.RoomCompositeCpuCost
	}
	n := 0
	for _, s := range v.GetSelectors() {
		if !s.GetExclude() {
			n++
		}
	}
	return min(float64(max(n, 1))*t.TrackCompositeCpuCost, t.RoomCompositeCpuCost)
}

func (t *CostTable) unknown() Cost {
	return Cost{Memory: t.MemoryCost}
}

// CopiesTracks reports whether a media request writes its tracks as received instead of
// mixing or encoding them. The pipeline and the cost table must agree on it.
func CopiesTracks(req interface {
	GetMedia() *livekit.MediaSource
	GetOutputs() []*livekit.Output
	GetPreset() livekit.EncodingOptionsPreset
}) bool {
	if req.GetMedia() == nil {
		return false
	}
	if req.GetPreset() == livekit.EncodingOptionsPreset_PASSTHROUGH {
		return true
	}
	for _, o := range req.GetOutputs() {
		if o.GetFile().GetFileType() == livekit.EncodedFileType_MCAP {
			return true
		}
	}
	return false
}

// UsesSDKSource reports whether a template request runs on the SDK source instead of Chrome.
func UsesSDKSource(src interface {
	GetLayout() string
	GetAudioOnly() bool
	GetCustomBaseUrl() string
}, opts CostOptions) bool {
	if src.GetCustomBaseUrl() != "" {
		return false
	}
	return opts.TemplateSDK || (src.GetAudioOnly() && src.GetLayout() == "")
}

// is1080p60 reports whether the output is 1080p or larger above 30 fps.
func is1080p60(enc encodingSource) bool {
	if a := enc.GetAdvanced(); a != nil {
		width, height := int64(defaultWidth), int64(defaultHeight)
		if a.Width > 0 {
			width = int64(a.Width)
		}
		if a.Height > 0 {
			height = int64(a.Height)
		}
		return a.Framerate > 30 && width*height >= 1920*1080
	}
	switch enc.GetPreset() {
	case livekit.EncodingOptionsPreset_H264_1080P_60,
		livekit.EncodingOptionsPreset_PORTRAIT_H264_1080P_60:
		return true
	}
	return false
}
