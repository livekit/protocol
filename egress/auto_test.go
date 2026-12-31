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
)

func TestAutoTrackRequestFilepath(t *testing.T) {
	// v1 requests keep the {track_id} placeholder, v2 requests have the track ID written in
	tests := []struct {
		name     string
		filepath string
		v1       string
		v2       string
	}{
		{"extension", "rec/track.ogg", "rec/track-{track_id}.ogg", "rec/track-TR_1.ogg"},
		{"no extension", "rec/track", "rec/track-{track_id}", "rec/track-TR_1"},
		{"multiple extensions", "rec/a.tar.gz", "rec/a-{track_id}.tar.gz", "rec/a-TR_1.tar.gz"},
		{"dot in directory", "rec/v1.2/track.ogg", "rec/v1.2/track-{track_id}.ogg", "rec/v1.2/track-TR_1.ogg"},
		{"dot in directory, no extension", "rec/v1.2/track", "rec/v1.2/track-{track_id}", "rec/v1.2/track-TR_1"},
		{"relative path", "./rec/track.ogg", "./rec/track-{track_id}.ogg", "./rec/track-TR_1.ogg"},
		{"directory only", "rec/v1.2/", "rec/v1.2/", "rec/v1.2/"},
		{"hidden file", "rec/v1.2/.track", "rec/v1.2/-{track_id}.track", "rec/v1.2/-TR_1.track"},
		{"placeholder", "rec/v1.2/{track_id}/a.ogg", "rec/v1.2/{track_id}/a.ogg", "rec/v1.2/TR_1/a.ogg"},
		{"empty", "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v1 := AutoTrackRequest(&livekit.RoomInternal{
				TrackEgress: &livekit.AutoTrackEgress{Filepath: tt.filepath},
			}, "room", "TR_1", livekit.TrackType_AUDIO)
			require.Equal(t, tt.v1, v1.GetTrack().GetFile().GetFilepath())

			v2 := AutoTrackRequest(&livekit.RoomInternal{
				TrackEgressConfig: &livekit.TrackEgressConfig{
					Outputs: []*livekit.Output{
						{Config: &livekit.Output_File{File: &livekit.FileOutput{Filepath: tt.filepath}}},
						{Config: &livekit.Output_Segments{Segments: &livekit.SegmentedFileOutput{FilenamePrefix: tt.filepath}}},
					},
				},
			}, "room", "TR_1", livekit.TrackType_AUDIO)
			outputs := v2.GetEgress().GetOutputs()
			require.Equal(t, tt.v2, outputs[0].GetFile().GetFilepath())
			require.Equal(t, tt.v2, outputs[1].GetSegments().GetFilenamePrefix())
		})
	}
}
