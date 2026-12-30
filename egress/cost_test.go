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
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/rpc"
)

func TestCostTableResolve(t *testing.T) {
	table := &CostTable{
		MemoryCost:                      3,
		RoomCompositeCpuCost:            4,
		RoomComposite1080p60CpuCost:     5,
		AudioRoomCompositeCpuCost:       1,
		SDKAudioRoomCompositeCpuCost:    0.5,
		SDKAudioRoomCompositeMemoryCost: 1,
		WebCpuCost:                      4.5,
		AudioWebCpuCost:                 1.5,
		ParticipantCpuCost:              2,
		TrackCompositeCpuCost:           1.5,
		TrackCpuCost:                    0.2,
		TrackMemoryCost:                 0.75,
	}

	roomComposite := func(r *livekit.RoomCompositeEgressRequest) *rpc.StartEgressRequest {
		return &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_RoomComposite{RoomComposite: r}}
	}
	web := func(r *livekit.WebEgressRequest) *rpc.StartEgressRequest {
		return &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_Web{Web: r}}
	}
	v2 := func(r *livekit.StartEgressRequest) *rpc.StartEgressRequest {
		return &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_Egress{Egress: r}}
	}
	template := func(tmpl *livekit.TemplateSource, preset livekit.EncodingOptionsPreset) *rpc.StartEgressRequest {
		return v2(&livekit.StartEgressRequest{
			Source:   &livekit.StartEgressRequest_Template{Template: tmpl},
			Encoding: &livekit.StartEgressRequest_Preset{Preset: preset},
		})
	}
	media := func(m *livekit.MediaSource, preset livekit.EncodingOptionsPreset) *rpc.StartEgressRequest {
		return v2(&livekit.StartEgressRequest{
			Source:   &livekit.StartEgressRequest_Media{Media: m},
			Encoding: &livekit.StartEgressRequest_Preset{Preset: preset},
		})
	}
	videos := func(v *livekit.VideoConfig) *rpc.StartEgressRequest {
		return media(&livekit.MediaSource{Video: &livekit.MediaSource_Videos{Videos: v}}, 0)
	}
	file := func(fileType livekit.EncodedFileType) []*livekit.Output {
		return []*livekit.Output{{Config: &livekit.Output_File{File: &livekit.FileOutput{FileType: fileType}}}}
	}
	mediaFile := func(m *livekit.MediaSource, fileType livekit.EncodedFileType) *rpc.StartEgressRequest {
		return v2(&livekit.StartEgressRequest{
			Source:  &livekit.StartEgressRequest_Media{Media: m},
			Outputs: file(fileType),
		})
	}
	preset := func(p livekit.EncodingOptionsPreset) *livekit.RoomCompositeEgressRequest_Preset {
		return &livekit.RoomCompositeEgressRequest_Preset{Preset: p}
	}
	advanced := func(width, height, framerate int32) *livekit.RoomCompositeEgressRequest_Advanced {
		return &livekit.RoomCompositeEgressRequest_Advanced{
			Advanced: &livekit.EncodingOptions{Width: width, Height: height, Framerate: framerate},
		}
	}

	for _, tc := range []struct {
		name    string
		req     *rpc.StartEgressRequest
		opts    CostOptions
		cost    Cost
		unknown bool
	}{
		{
			name: "room composite video",
			req:  roomComposite(&livekit.RoomCompositeEgressRequest{}),
			cost: Cost{CPU: 4, Memory: 3, Web: true},
		},
		{
			name: "template video matches room composite",
			req:  template(&livekit.TemplateSource{}, 0),
			cost: Cost{CPU: 4, Memory: 3, Web: true},
		},
		{
			name: "room composite 1080p60 preset",
			req: roomComposite(&livekit.RoomCompositeEgressRequest{
				Options: preset(livekit.EncodingOptionsPreset_H264_1080P_60),
			}),
			cost: Cost{CPU: 5, Memory: 3, Web: true},
		},
		{
			name: "room composite advanced 1080p60",
			req:  roomComposite(&livekit.RoomCompositeEgressRequest{Options: advanced(1920, 1080, 60)}),
			cost: Cost{CPU: 5, Memory: 3, Web: true},
		},
		{
			name: "template portrait 1080p60 preset",
			req:  template(&livekit.TemplateSource{}, livekit.EncodingOptionsPreset_PORTRAIT_H264_1080P_60),
			cost: Cost{CPU: 5, Memory: 3, Web: true},
		},
		{
			name: "room composite 1080p30 preset",
			req: roomComposite(&livekit.RoomCompositeEgressRequest{
				Options: preset(livekit.EncodingOptionsPreset_H264_1080P_30),
			}),
			cost: Cost{CPU: 4, Memory: 3, Web: true},
		},
		{
			name: "room composite 720p60 preset",
			req: roomComposite(&livekit.RoomCompositeEgressRequest{
				Options: preset(livekit.EncodingOptionsPreset_H264_720P_60),
			}),
			cost: Cost{CPU: 4, Memory: 3, Web: true},
		},
		{
			name: "room composite advanced 60 fps at default size",
			req:  roomComposite(&livekit.RoomCompositeEgressRequest{Options: advanced(0, 0, 60)}),
			cost: Cost{CPU: 4, Memory: 3, Web: true},
		},
		{
			name: "audio only room composite 1080p60 preset",
			req: roomComposite(&livekit.RoomCompositeEgressRequest{
				AudioOnly: true,
				Layout:    "speaker",
				Options:   preset(livekit.EncodingOptionsPreset_H264_1080P_60),
			}),
			cost: Cost{CPU: 1, Memory: 3, Web: true},
		},
		{
			name: "audio only room composite with custom base url",
			req:  roomComposite(&livekit.RoomCompositeEgressRequest{AudioOnly: true, CustomBaseUrl: "https://example.com"}),
			cost: Cost{CPU: 1, Memory: 3, Web: true},
		},
		{
			name: "audio only room composite on sdk source",
			req:  roomComposite(&livekit.RoomCompositeEgressRequest{AudioOnly: true}),
			cost: Cost{CPU: 0.5, Memory: 1},
		},
		{
			name: "audio only template on sdk source",
			req:  template(&livekit.TemplateSource{AudioOnly: true}, 0),
			cost: Cost{CPU: 0.5, Memory: 1},
		},
		{
			name: "video template on sdk compositor",
			req:  template(&livekit.TemplateSource{Layout: "grid"}, 0),
			opts: CostOptions{TemplateSDK: true},
			cost: Cost{CPU: 4, Memory: 3},
		},
		{
			name: "custom template stays in chrome with sdk compositor enabled",
			req:  template(&livekit.TemplateSource{CustomBaseUrl: "https://example.com"}, 0),
			opts: CostOptions{TemplateSDK: true},
			cost: Cost{CPU: 4, Memory: 3, Web: true},
		},
		{
			name: "audio only template with layout on sdk compositor",
			req:  template(&livekit.TemplateSource{AudioOnly: true, Layout: "speaker"}, 0),
			opts: CostOptions{TemplateSDK: true},
			cost: Cost{CPU: 0.5, Memory: 1},
		},
		{
			name: "web video",
			req:  web(&livekit.WebEgressRequest{Url: "https://example.com"}),
			cost: Cost{CPU: 4.5, Memory: 3, Web: true},
		},
		{
			name: "web audio only",
			req:  web(&livekit.WebEgressRequest{Url: "https://example.com", AudioOnly: true}),
			cost: Cost{CPU: 1.5, Memory: 3, Web: true},
		},
		{
			name: "v2 web audio only",
			req: v2(&livekit.StartEgressRequest{
				Source: &livekit.StartEgressRequest_Web{Web: &livekit.WebSource{AudioOnly: true}},
			}),
			cost: Cost{CPU: 1.5, Memory: 3, Web: true},
		},
		{
			name: "participant",
			req: &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_Participant{
				Participant: &livekit.ParticipantEgressRequest{},
			}},
			cost: Cost{CPU: 2, Memory: 3},
		},
		{
			name: "track composite",
			req: &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_TrackComposite{
				TrackComposite: &livekit.TrackCompositeEgressRequest{},
			}},
			cost: Cost{CPU: 1.5, Memory: 3},
		},
		{
			name: "track",
			req: &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_Track{
				Track: &livekit.TrackEgressRequest{},
			}},
			cost: Cost{CPU: 0.2, Memory: 0.75},
		},
		{
			name: "media passthrough",
			req: media(&livekit.MediaSource{
				Video: &livekit.MediaSource_VideoTrackId{VideoTrackId: "TR_video"},
			}, livekit.EncodingOptionsPreset_PASSTHROUGH),
			cost: Cost{CPU: 0.2, Memory: 0.75},
		},
		{
			name: "media video track",
			req:  media(&livekit.MediaSource{Video: &livekit.MediaSource_VideoTrackId{VideoTrackId: "TR_video"}}, 0),
			cost: Cost{CPU: 1.5, Memory: 3},
		},
		{
			name: "media participant video",
			req: media(&livekit.MediaSource{Video: &livekit.MediaSource_ParticipantVideo{
				ParticipantVideo: &livekit.ParticipantVideo{Identity: "speaker"},
			}}, 0),
			cost: Cost{CPU: 2, Memory: 3},
		},
		{
			name: "media audio only",
			req:  media(&livekit.MediaSource{Audio: &livekit.AudioConfig{CaptureAll: true}}, 0),
			cost: Cost{CPU: 0.5, Memory: 1},
		},
		{
			name: "media data only",
			req:  media(&livekit.MediaSource{Data: &livekit.DataConfig{CaptureAll: true}}, 0),
			cost: Cost{CPU: 0.2, Memory: 0.75},
		},
		{
			name: "media data only with empty audio",
			req: media(&livekit.MediaSource{
				Audio: &livekit.AudioConfig{},
				Data:  &livekit.DataConfig{CaptureAll: true},
			}, 0),
			cost: Cost{CPU: 0.2, Memory: 0.75},
		},
		{
			name: "media data with audio",
			req: media(&livekit.MediaSource{
				Audio: &livekit.AudioConfig{CaptureAll: true},
				Data:  &livekit.DataConfig{CaptureAll: true},
			}, 0),
			cost: Cost{CPU: 0.5, Memory: 1},
		},
		{
			name: "media videos counts including selectors",
			req: videos(&livekit.VideoConfig{Selectors: []*livekit.VideoSelector{
				{TrackName: "camera"},
				{TrackName: "screen"},
				{TrackName: "preview", Exclude: true},
			}}),
			cost: Cost{CPU: 3, Memory: 3},
		},
		{
			name: "media videos capped at room composite",
			req: videos(&livekit.VideoConfig{Selectors: []*livekit.VideoSelector{
				{TrackName: "a"}, {TrackName: "b"}, {TrackName: "c"},
			}}),
			cost: Cost{CPU: 4, Memory: 3},
		},
		{
			name: "media videos capture all",
			req:  videos(&livekit.VideoConfig{CaptureAll: true}),
			cost: Cost{CPU: 4, Memory: 3},
		},
		{
			name: "mcap of every video and audio track copies them",
			req: mediaFile(&livekit.MediaSource{
				Video: &livekit.MediaSource_Videos{Videos: &livekit.VideoConfig{CaptureAll: true}},
				Audio: &livekit.AudioConfig{CaptureAll: true},
			}, livekit.EncodedFileType_MCAP),
			cost: Cost{CPU: 0.2, Memory: 0.75},
		},
		{
			name: "mcap of one participant's video copies it",
			req: mediaFile(&livekit.MediaSource{Video: &livekit.MediaSource_ParticipantVideo{
				ParticipantVideo: &livekit.ParticipantVideo{Identity: "speaker"},
			}}, livekit.EncodedFileType_MCAP),
			cost: Cost{CPU: 0.2, Memory: 0.75},
		},
		{
			name: "mp4 of one video track is transcoded",
			req: mediaFile(&livekit.MediaSource{
				Video: &livekit.MediaSource_VideoTrackId{VideoTrackId: "TR_video"},
			}, livekit.EncodedFileType_MP4),
			cost: Cost{CPU: 1.5, Memory: 3},
		},
		{
			name: "replay mcap",
			req: &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_Replay{
				Replay: &livekit.ExportReplayRequest{
					Source: &livekit.ExportReplayRequest_Media{Media: &livekit.MediaSource{
						Video: &livekit.MediaSource_Videos{Videos: &livekit.VideoConfig{CaptureAll: true}},
					}},
					Outputs: file(livekit.EncodedFileType_MCAP),
				},
			}},
			cost: Cost{CPU: 0.2, Memory: 0.75},
		},
		{
			name: "replay audio only",
			req: &rpc.StartEgressRequest{Request: &rpc.StartEgressRequest_Replay{
				Replay: &livekit.ExportReplayRequest{
					Source: &livekit.ExportReplayRequest_Media{Media: &livekit.MediaSource{}},
				},
			}},
			cost: Cost{CPU: 0.5, Memory: 1},
		},
		{
			name:    "no request",
			req:     &rpc.StartEgressRequest{},
			cost:    Cost{Memory: 3},
			unknown: true,
		},
		{
			name:    "v2 without source",
			req:     v2(&livekit.StartEgressRequest{}),
			cost:    Cost{Memory: 3},
			unknown: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cost, ok := table.Resolve(tc.req, tc.opts)
			require.Equal(t, tc.cost, cost)
			require.Equal(t, !tc.unknown, ok)
		})
	}
}

func TestCostTableApplyDefaults(t *testing.T) {
	t.Run("empty table", func(t *testing.T) {
		table := &CostTable{}
		table.ApplyDefaults()
		require.Equal(t, &CostTable{
			RoomCompositeCpuCost:         4,
			RoomComposite1080p60CpuCost:  4,
			AudioRoomCompositeCpuCost:    1,
			SDKAudioRoomCompositeCpuCost: 1,
			WebCpuCost:                   4,
			AudioWebCpuCost:              1,
			ParticipantCpuCost:           2,
			TrackCompositeCpuCost:        1,
			TrackCpuCost:                 0.5,
		}, table)
	})

	t.Run("derived costs follow configured ones", func(t *testing.T) {
		table := &CostTable{
			MemoryCost:                3,
			RoomCompositeCpuCost:      3.5,
			AudioRoomCompositeCpuCost: 0.8,
		}
		table.ApplyDefaults()
		require.Equal(t, 3.5, table.RoomComposite1080p60CpuCost)
		require.Equal(t, 0.8, table.SDKAudioRoomCompositeCpuCost)
		require.Equal(t, 3.0, table.SDKAudioRoomCompositeMemoryCost)
		require.Equal(t, 3.0, table.TrackMemoryCost)
	})

	t.Run("configured costs are kept", func(t *testing.T) {
		table := &CostTable{RoomCompositeCpuCost: 4, RoomComposite1080p60CpuCost: 5}
		table.ApplyDefaults()
		require.Equal(t, 5.0, table.RoomComposite1080p60CpuCost)
	})
}
