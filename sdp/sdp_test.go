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

package sdp

import (
	"testing"

	pionsdp "github.com/pion/sdp/v3"
	"github.com/pion/webrtc/v4"
	"github.com/stretchr/testify/require"
)

func TestSDPUtilFunctions(t *testing.T) {
	sdp := "v=0\r\no=- 4648475892259889561 3 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\na=group:BUNDLE 0 1\r\na=ice-ufrag:1hhfzwf0ijpzm\r\na=ice-pwd:jm5puo2ab1op3vs59ca53bdk7s\r\na=fingerprint:sha-256 40:42:FB:47:87:52:BF:CB:EC:3A:DF:EB:06:DA:2D:B7:2F:59:42:10:23:7B:9D:4C:C9:58:DD:FF:A2:8F:17:67\r\nm=video 9 UDP/TLS/RTP/SAVPF 96\r\nc=IN IP4 0.0.0.0\r\na=rtcp:9 IN IP4 0.0.0.0\r\na=setup:passive\r\na=mid:0\r\na=sendonly\r\na=rtcp-mux\r\na=rtpmap:96 H264/90000\r\na=rtcp-fb:96 nack\r\na=rtcp-fb:96 goog-remb\r\na=fmtp:96 packetization-mode=1;profile-level-id=42e01f\r\na=ssrc:1505338584 cname:10000000b5810aac\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\nc=IN IP4 0.0.0.0\r\na=rtcp:9 IN IP4 0.0.0.0\r\na=setup:passive\r\na=mid:1\r\na=sendonly\r\na=rtcp-mux\r\na=rtpmap:111 opus/48000/2\r\na=ssrc:697641945 cname:10000000b5810aac\r\n"
	sd := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  sdp,
	}
	parsed, err := sd.Unmarshal()
	require.NoError(t, err)

	require.Equal(t, "0", GetMidValue(parsed.MediaDescriptions[0]))
	require.Equal(t, "1", GetMidValue(parsed.MediaDescriptions[1]))

	fp, alg, err := ExtractFingerprint(parsed)
	require.NoError(t, err)
	require.Equal(t, "40:42:FB:47:87:52:BF:CB:EC:3A:DF:EB:06:DA:2D:B7:2F:59:42:10:23:7B:9D:4C:C9:58:DD:FF:A2:8F:17:67", fp)
	require.Equal(t, "sha-256", alg)

	dtlsRole := ExtractDTLSRole(parsed)
	require.Equal(t, webrtc.DTLSRoleServer, dtlsRole)

	ufrag, pwd, err := ExtractICECredential(parsed)
	require.NoError(t, err)
	require.Equal(t, "1hhfzwf0ijpzm", ufrag)
	require.Equal(t, "jm5puo2ab1op3vs59ca53bdk7s", pwd)

	streamID, found := ExtractStreamID(parsed.MediaDescriptions[0])
	require.False(t, found)
	require.Empty(t, streamID)

	_, ok := GetSimulcastRids(parsed.MediaDescriptions[1])
	require.False(t, ok)

	codecs, err := CodecsFromMediaDescription(parsed.MediaDescriptions[0])
	require.NoError(t, err)
	expectedCodec := pionsdp.Codec{
		PayloadType:  96,
		Name:         "H264",
		ClockRate:    90000,
		Fmtp:         "packetization-mode=1;profile-level-id=42e01f",
		RTCPFeedback: []string{"nack", "goog-remb"},
	}
	require.Equal(t, expectedCodec, codecs[0])

	bundleMid, found := GetBundleMid(parsed)
	require.True(t, found)
	require.Equal(t, "0", bundleMid)
}

func TestExtractICECredential(t *testing.T) {
	const header = "v=0\r\no=- 1 2 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\n"
	section := func(port, mid, ufrag, pwd string) string {
		return "m=audio " + port + " UDP/TLS/RTP/SAVPF 111\r\nc=IN IP4 0.0.0.0\r\n" +
			"a=ice-ufrag:" + ufrag + "\r\na=ice-pwd:" + pwd + "\r\na=mid:" + mid + "\r\na=rtpmap:111 opus/48000/2\r\n"
	}

	tests := []struct {
		name          string
		sdp           string
		expectedUfrag string
		expectedPwd   string
		expectedErr   error
	}{
		{
			// a browser gives a rejected section its own credentials in an ICE restart offer
			name:          "rejected section outside the bundle",
			sdp:           header + "a=group:BUNDLE 0 2\r\n" + section("9", "0", "new0", "newpwd0") + section("0", "1", "rej1", "rejpwd1") + section("9", "2", "new0", "newpwd0"),
			expectedUfrag: "new0",
			expectedPwd:   "newpwd0",
		},
		{
			name:          "bundle-tagged section is not the first",
			sdp:           header + "a=group:BUNDLE 1 0\r\n" + section("9", "0", "other", "otherpwd") + section("9", "1", "tagged", "taggedpwd"),
			expectedUfrag: "tagged",
			expectedPwd:   "taggedpwd",
		},
		{
			name:          "session-level credentials",
			sdp:           header + "a=group:BUNDLE 0\r\na=ice-ufrag:session\r\na=ice-pwd:sessionpwd\r\n" + section("9", "0", "media", "mediapwd"),
			expectedUfrag: "session",
			expectedPwd:   "sessionpwd",
		},
		{
			name:          "first section without bundle",
			sdp:           header + section("9", "0", "first", "firstpwd") + section("9", "1", "second", "secondpwd"),
			expectedUfrag: "first",
			expectedPwd:   "firstpwd",
		},
		{
			name:        "bundle-tagged section without credentials",
			sdp:         header + "a=group:BUNDLE 1 0\r\n" + section("9", "0", "other", "otherpwd") + "m=audio 9 UDP/TLS/RTP/SAVPF 111\r\nc=IN IP4 0.0.0.0\r\na=mid:1\r\na=rtpmap:111 opus/48000/2\r\n",
			expectedErr: webrtc.ErrSessionDescriptionMissingIceUfrag,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed, err := (&webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: tc.sdp}).Unmarshal()
			require.NoError(t, err)

			ufrag, pwd, err := ExtractICECredential(parsed)
			require.ErrorIs(t, err, tc.expectedErr)
			require.Equal(t, tc.expectedUfrag, ufrag)
			require.Equal(t, tc.expectedPwd, pwd)
		})
	}
}

func TestCodecsFromMediaDescriptionRepeatedFormats(t *testing.T) {
	sd := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  "v=0\r\no=- 1 2 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\nm=video 9 UDP/TLS/RTP/SAVPF 96 97 96 96 97\r\na=mid:0\r\na=rtpmap:96 VP8/90000\r\na=rtpmap:97 H264/90000\r\na=rtcp-fb:96 nack\r\n",
	}
	parsed, err := sd.Unmarshal()
	require.NoError(t, err)

	codecs, err := CodecsFromMediaDescription(parsed.MediaDescriptions[0])
	require.NoError(t, err)
	require.Equal(t, []pionsdp.Codec{
		{PayloadType: 96, Name: "VP8", ClockRate: 90000, RTCPFeedback: []string{"nack"}},
		{PayloadType: 97, Name: "H264", ClockRate: 90000},
	}, codecs)

	// a payload type without an rtpmap is an error
	parsed.MediaDescriptions[0].MediaName.Formats = []string{"96", "98"}
	_, err = CodecsFromMediaDescription(parsed.MediaDescriptions[0])
	require.Error(t, err)
}

func TestSDPFragment(t *testing.T) {
	fragment := "a=ice-lite\r\na=ice-options:trickle ice2\r\na=group:BUNDLE 0 1\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:0\r\na=ice-ufrag:ysXw\r\na=ice-pwd:vw5LmwG4y/e6dPP/zAP9Gp5k\r\na=candidate:1387637174 1 udp 2122260223 192.0.2.1 61764 typ host generation 0 ufrag EsAw network-id 1\r\na=candidate:3471623853 1 udp 2122194687 198.51.100.2 61765 typ host generation 0 ufrag EsAw network-id 2\r\na=candidate:473322822 1 tcp 1518280447 192.0.2.1 9 typ host tcptype active generation 0 ufrag EsAw network-id 1\r\na=candidate:2154773085 1 tcp 1518214911 198.51.100.2 9 typ host tcptype active generation 0 ufrag EsAw network-id 2\r\na=candidate:393455558 0 tcp 1518283007 [2401:4900:633c:959f:2037:680c:7c40:b3db] 9 typ host tcptype active\r\n"

	lite := true
	expectedSDPFragment := SDPFragment{
		group: "BUNDLE 0 1",
		ice: &sdpFragmentICE{
			options: "trickle ice2",
			lite:    &lite,
		},
		media: &sdpFragmentMedia{
			info: "audio 9 UDP/TLS/RTP/SAVPF 111",
			mid:  "0",
			ice: &sdpFragmentICE{
				ufrag: "ysXw",
				pwd:   "vw5LmwG4y/e6dPP/zAP9Gp5k",
			},
			candidates: []string{
				"1387637174 1 udp 2122260223 192.0.2.1 61764 typ host generation 0 ufrag EsAw network-id 1",
				"3471623853 1 udp 2122194687 198.51.100.2 61765 typ host generation 0 ufrag EsAw network-id 2",
				"473322822 1 tcp 1518280447 192.0.2.1 9 typ host tcptype active generation 0 ufrag EsAw network-id 1",
				"2154773085 1 tcp 1518214911 198.51.100.2 9 typ host tcptype active generation 0 ufrag EsAw network-id 2",
				"393455558 0 tcp 1518283007 [2401:4900:633c:959f:2037:680c:7c40:b3db] 9 typ host tcptype active",
			},
		},
	}

	sdpFragment := &SDPFragment{}
	err := sdpFragment.Unmarshal(fragment)
	require.NoError(t, err)
	require.Equal(t, expectedSDPFragment, *sdpFragment)

	expectedMarshalled := "a=group:BUNDLE 0 1\r\na=ice-lite\r\na=ice-options:trickle ice2\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:0\r\na=ice-ufrag:ysXw\r\na=ice-pwd:vw5LmwG4y/e6dPP/zAP9Gp5k\r\na=candidate:1387637174 1 udp 2122260223 192.0.2.1 61764 typ host generation 0 ufrag EsAw network-id 1\r\na=candidate:3471623853 1 udp 2122194687 198.51.100.2 61765 typ host generation 0 ufrag EsAw network-id 2\r\na=candidate:473322822 1 tcp 1518280447 192.0.2.1 9 typ host tcptype active generation 0 ufrag EsAw network-id 1\r\na=candidate:2154773085 1 tcp 1518214911 198.51.100.2 9 typ host tcptype active generation 0 ufrag EsAw network-id 2\r\na=candidate:393455558 0 tcp 1518283007 [2401:4900:633c:959f:2037:680c:7c40:b3db] 9 typ host tcptype active\r\n"
	marshalled, err := sdpFragment.Marshal()
	require.NoError(t, err)
	require.Equal(t, expectedMarshalled, marshalled)

	expectedCandidates := []string{
		"1387637174 1 udp 2122260223 192.0.2.1 61764 typ host generation 0 ufrag EsAw network-id 1",
		"3471623853 1 udp 2122194687 198.51.100.2 61765 typ host generation 0 ufrag EsAw network-id 2",
		"473322822 1 tcp 1518280447 192.0.2.1 9 typ host tcptype active generation 0 ufrag EsAw network-id 1",
		"2154773085 1 tcp 1518214911 198.51.100.2 9 typ host tcptype active generation 0 ufrag EsAw network-id 2",
		"393455558 0 tcp 1518283007 [2401:4900:633c:959f:2037:680c:7c40:b3db] 9 typ host tcptype active",
	}

	sdpFragment1 := &SDPFragment{}
	err = sdpFragment1.Unmarshal(marshalled)
	require.NoError(t, err)
	require.Equal(t, expectedSDPFragment, *sdpFragment1)
	require.Equal(t, "0", sdpFragment1.Mid())
	require.Equal(t, expectedCandidates, sdpFragment1.Candidates())
	ufrag, pwd, err := sdpFragment1.ExtractICECredential()
	require.NoError(t, err)
	require.Equal(t, "ysXw", ufrag)
	require.Equal(t, "vw5LmwG4y/e6dPP/zAP9Gp5k", pwd)

	mismatchedMidFragment := "a=ice-options:trickle ice2\r\na=group:BUNDLE 0 1\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:1\r\na=ice-ufrag:ysXw\r\na=ice-pwd:vw5LmwG4y/e6dPP/zAP9Gp5k\r\na=candidate:1387637174 1 udp 2122260223 192.0.2.1 61764 typ host generation 0 ufrag EsAw network-id 1\r\na=candidate:3471623853 1 udp 2122194687 198.51.100.2 61765 typ host generation 0 ufrag EsAw network-id 2\r\na=candidate:473322822 1 tcp 1518280447 192.0.2.1 9 typ host tcptype active generation 0 ufrag EsAw network-id 1\r\na=candidate:2154773085 1 tcp 1518214911 198.51.100.2 9 typ host tcptype active generation 0 ufrag EsAw network-id 2\r\n"
	sdpFragment2 := &SDPFragment{}
	err = sdpFragment2.Unmarshal(mismatchedMidFragment)
	require.Error(t, err)

	sdp := "v=0\r\no=- 4648475892259889561 3 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\na=group:BUNDLE 0 1\r\na=ice-options:trickle ice2\r\na=fingerprint:sha-256 40:42:FB:47:87:52:BF:CB:EC:3A:DF:EB:06:DA:2D:B7:2F:59:42:10:23:7B:9D:4C:C9:58:DD:FF:A2:8F:17:67\r\nm=video 9 UDP/TLS/RTP/SAVPF 96\r\nc=IN IP4 0.0.0.0\r\na=ice-ufrag:1hhfzwf0ijpzm\r\na=ice-pwd:jm5puo2ab1op3vs59ca53bdk7s\r\na=rtcp:9 IN IP4 0.0.0.0\r\na=setup:passive\r\na=mid:0\r\na=sendonly\r\na=rtcp-mux\r\na=rtpmap:96 H264/90000\r\na=rtcp-fb:96 nack\r\na=rtcp-fb:96 goog-remb\r\na=fmtp:96 packetization-mode=1;profile-level-id=42e01f\r\na=ssrc:1505338584 cname:10000000b5810aac\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\nc=IN IP4 0.0.0.0\r\na=rtcp:9 IN IP4 0.0.0.0\r\na=setup:passive\r\na=mid:1\r\na=sendonly\r\na=rtcp-mux\r\na=rtpmap:111 opus/48000/2\r\na=ssrc:697641945 cname:10000000b5810aac\r\n"
	sd := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  sdp,
	}
	parsed, _ := sd.Unmarshal()
	err = sdpFragment1.PatchICECredentialAndCandidatesIntoSDP(parsed)
	require.NoError(t, err)

	ufrag, pwd, err = ExtractICECredential(parsed)
	require.NoError(t, err)
	require.Equal(t, "ysXw", ufrag)
	require.Equal(t, "vw5LmwG4y/e6dPP/zAP9Gp5k", pwd)

	candidates := []string{}
	for _, a := range parsed.MediaDescriptions[0].Attributes {
		if a.IsICECandidate() {
			candidates = append(candidates, a.Value)
		}
	}
	require.Equal(t, expectedCandidates, candidates)

	sdpFragment3, err := ExtractSDPFragment(parsed)
	require.NoError(t, err)

	expectedSDPFragment3 := SDPFragment{
		group: "BUNDLE 0 1",
		ice: &sdpFragmentICE{
			options: "trickle ice2",
		},
		media: &sdpFragmentMedia{
			info: "video 9 UDP/TLS/RTP/SAVPF 96",
			mid:  "0",
			ice: &sdpFragmentICE{
				ufrag: "ysXw",
				pwd:   "vw5LmwG4y/e6dPP/zAP9Gp5k",
			},
			candidates: []string{
				"1387637174 1 udp 2122260223 192.0.2.1 61764 typ host generation 0 ufrag EsAw network-id 1",
				"3471623853 1 udp 2122194687 198.51.100.2 61765 typ host generation 0 ufrag EsAw network-id 2",
				"473322822 1 tcp 1518280447 192.0.2.1 9 typ host tcptype active generation 0 ufrag EsAw network-id 1",
				"2154773085 1 tcp 1518214911 198.51.100.2 9 typ host tcptype active generation 0 ufrag EsAw network-id 2",
				"393455558 0 tcp 1518283007 [2401:4900:633c:959f:2037:680c:7c40:b3db] 9 typ host tcptype active",
			},
		},
	}
	require.Equal(t, expectedSDPFragment3, *sdpFragment3)

	marshalledSDPFragment3, err := sdpFragment3.Marshal()
	require.NoError(t, err)
	expectedMarshalledSDPFragment3 := "a=group:BUNDLE 0 1\r\na=ice-options:trickle ice2\r\nm=video 9 UDP/TLS/RTP/SAVPF 96\r\na=mid:0\r\na=ice-ufrag:ysXw\r\na=ice-pwd:vw5LmwG4y/e6dPP/zAP9Gp5k\r\na=candidate:1387637174 1 udp 2122260223 192.0.2.1 61764 typ host generation 0 ufrag EsAw network-id 1\r\na=candidate:3471623853 1 udp 2122194687 198.51.100.2 61765 typ host generation 0 ufrag EsAw network-id 2\r\na=candidate:473322822 1 tcp 1518280447 192.0.2.1 9 typ host tcptype active generation 0 ufrag EsAw network-id 1\r\na=candidate:2154773085 1 tcp 1518214911 198.51.100.2 9 typ host tcptype active generation 0 ufrag EsAw network-id 2\r\na=candidate:393455558 0 tcp 1518283007 [2401:4900:633c:959f:2037:680c:7c40:b3db] 9 typ host tcptype active\r\n"
	require.Equal(t, expectedMarshalledSDPFragment3, marshalledSDPFragment3)
}

func TestSDPFragmentPatchCandidatesIntoMatchingMidOnly(t *testing.T) {
	section := func(mid string) string {
		return "m=audio 9 UDP/TLS/RTP/SAVPF 111\r\nc=IN IP4 0.0.0.0\r\na=mid:" + mid + "\r\na=ice-ufrag:old\r\na=ice-pwd:oldpwd\r\na=candidate:1 1 udp 1 192.0.2.9 9 typ host\r\n"
	}
	// the repeated mid 0 must not get a second copy of the candidates
	sd := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  "v=0\r\no=- 1 1 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\na=group:BUNDLE 0 1\r\n" + section("0") + section("1") + section("0"),
	}
	parsed, err := sd.Unmarshal()
	require.NoError(t, err)

	fragment := &SDPFragment{}
	require.NoError(t, fragment.Unmarshal("a=group:BUNDLE 0 1\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:0\r\na=ice-ufrag:new\r\na=ice-pwd:newpwd\r\na=candidate:1 1 udp 2122260223 192.0.2.1 61764 typ host\r\na=candidate:2 1 udp 2122194687 198.51.100.2 61765 typ host\r\n"))
	require.NoError(t, fragment.PatchICECredentialAndCandidatesIntoSDP(parsed))

	for i, md := range parsed.MediaDescriptions {
		ufrag, _ := md.Attribute("ice-ufrag")
		require.Equal(t, "new", ufrag)
		pwd, _ := md.Attribute("ice-pwd")
		require.Equal(t, "newpwd", pwd)

		var candidates []string
		for _, a := range md.Attributes {
			if a.IsICECandidate() {
				candidates = append(candidates, a.Value)
			}
		}
		if i == 0 {
			require.Equal(t, fragment.Candidates(), candidates)
		} else {
			require.Empty(t, candidates)
		}
	}
}

func TestSDPFragmentUnmarshalMalformed(t *testing.T) {
	// malformed fragments should error out, not panic
	malformed := []string{
		"",
		"m",
		"a",
		"m\r\n",
		"a\r\n",
		"m=",
		"a=",
		"mx=audio 9 UDP/TLS/RTP/SAVPF 111",
		"m=audio 9 UDP/TLS/RTP/SAVPF 111\r\na",
		"m=audio 9 UDP/TLS/RTP/SAVPF 111\r\nax\r\n",
		"m=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:0\r\nm=video 9 UDP/TLS/RTP/SAVPF 96\r\n",
		"a=ice-lite\r\na=ice-ufrag:ysXw\r\n",
	}
	for _, frag := range malformed {
		sdpFragment := &SDPFragment{}
		require.Error(t, sdpFragment.Unmarshal(frag), "fragment: %q", frag)
	}
}

func FuzzSDPFragmentUnmarshal(f *testing.F) {
	f.Add("a=group:BUNDLE 0\r\na=ice-lite\r\na=ice-options:trickle ice2\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:0\r\na=ice-ufrag:ysXw\r\na=ice-pwd:vw5LmwG4y/e6dPP/zAP9Gp5k\r\na=candidate:1387637174 1 udp 2122260223 192.0.2.1 61764 typ host\r\na=end-of-candidates\r\n")
	f.Add("m=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:0\r\n")
	f.Add("m")
	f.Add("a")
	f.Add("a=")
	f.Add("m=\na")

	f.Fuzz(func(t *testing.T, frag string) {
		sdpFragment := &SDPFragment{}
		if err := sdpFragment.Unmarshal(frag); err != nil {
			return
		}

		// accessors and marshalling of anything that parsed should be safe too
		sdpFragment.Mid()
		sdpFragment.Candidates()
		sdpFragment.ExtractICECredential()
		marshalled, err := sdpFragment.Marshal()
		if err != nil {
			t.Fatalf("marshal of parsed fragment %q failed: %v", frag, err)
		}

		// marshalling a parsed fragment should produce something that parses back the same
		reparsed := &SDPFragment{}
		if err := reparsed.Unmarshal(marshalled); err != nil {
			t.Fatalf("re-unmarshal of %q (from %q) failed: %v", marshalled, frag, err)
		}
		require.Equal(t, sdpFragment, reparsed, "fragment: %q", frag)
	})
}

func TestSDPFragmentEndOfCandidates(t *testing.T) {
	fragment := "a=group:BUNDLE 0\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\na=mid:0\r\na=ice-ufrag:ysXw\r\na=ice-pwd:vw5LmwG4y/e6dPP/zAP9Gp5k\r\na=candidate:1387637174 1 udp 2122260223 192.0.2.1 61764 typ host\r\na=end-of-candidates\r\n"

	sdpFragment := &SDPFragment{}
	require.NoError(t, sdpFragment.Unmarshal(fragment))

	marshalled, err := sdpFragment.Marshal()
	require.NoError(t, err)
	require.Equal(t, fragment, marshalled)

	offer := "v=0\r\no=- 4648475892259889561 3 IN IP4 127.0.0.1\r\ns=-\r\nt=0 0\r\na=group:BUNDLE 0\r\nm=audio 9 UDP/TLS/RTP/SAVPF 111\r\nc=IN IP4 0.0.0.0\r\na=ice-ufrag:1hhfzwf0ijpzm\r\na=ice-pwd:jm5puo2ab1op3vs59ca53bdk7s\r\na=setup:passive\r\na=mid:0\r\na=sendonly\r\na=rtcp-mux\r\na=rtpmap:111 opus/48000/2\r\n"
	parsed, err := (&webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offer}).Unmarshal()
	require.NoError(t, err)
	require.NoError(t, sdpFragment.PatchICECredentialAndCandidatesIntoSDP(parsed))

	_, found := parsed.MediaDescriptions[0].Attribute(pionsdp.AttrKeyEndOfCandidates)
	require.True(t, found)
}
