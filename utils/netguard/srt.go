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

package netguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// ErrInvalidSRTURL marks an SRT URL PinSRTURL does not accept.
var ErrInvalidSRTURL = errors.New("invalid srt url")

var allowedSRTOptions = map[string]bool{
	"mode":               true,
	"streamid":           true,
	"passphrase":         true,
	"pbkeylen":           true,
	"latency":            true,
	"rcvlatency":         true,
	"peerlatency":        true,
	"enforcedencryption": true,
	"conntimeo":          true,
}

// droppedSRTOptions are accepted but left out of the pinned URL, since GStreamer's
// SRT elements do not read them.
var droppedSRTOptions = map[string]bool{
	"pkt_size": true,
}

// PinSRTURL checks an SRT caller URL and returns it with the host replaced by
// its resolved address, so the connection goes to the address ResolveHost
// accepted. Only caller mode and a fixed set of options are accepted. It fails
// with ErrInvalidSRTURL, or with an error from ResolveHost.
func PinSRTURL(ctx context.Context, r Resolver, rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		// url.Error quotes the whole URL, including its streamid and passphrase.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return "", fmt.Errorf("%w: %w", ErrInvalidSRTURL, err)
	}
	if u.Scheme != "srt" {
		return "", fmt.Errorf("%w: scheme %q", ErrInvalidSRTURL, u.Scheme)
	}
	query, err := parseSRTQuery(u.RawQuery)
	if err != nil {
		return "", err
	}
	host := u.Hostname()
	if host == "" {
		return "", fmt.Errorf("%w: missing host", ErrInvalidSRTURL)
	}

	addr, err := ResolveHost(ctx, r, host)
	if err != nil {
		return "", err
	}

	// SRT checks no host name: encryption uses a shared passphrase and the handshake
	// carries no server name, so connecting to the IP literal changes nothing for the peer.
	pinned := addr.String()
	if port := u.Port(); port != "" {
		pinned = net.JoinHostPort(pinned, port)
	} else if addr.Is6() {
		pinned = "[" + pinned + "]"
	}

	out := "srt://" + pinned
	if len(query) > 0 {
		out += "?" + strings.Join(query, "&")
	}
	return out, nil
}

// GStreamer's SRT elements split the query on '&' only, keep the last duplicate
// key and leave '+' undecoded, so the URL is rebuilt from the checked parts.
func parseSRTQuery(rawQuery string) ([]string, error) {
	var query []string
	seen := make(map[string]bool)
	for _, part := range strings.Split(rawQuery, "&") {
		if part == "" {
			continue
		}
		rawKey, rawValue, ok := strings.Cut(part, "=")
		if !ok {
			return nil, fmt.Errorf("%w: option has no value", ErrInvalidSRTURL)
		}
		key, err := url.PathUnescape(rawKey)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidSRTURL, err)
		}
		value, err := url.PathUnescape(rawValue)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalidSRTURL, err)
		}
		switch {
		case strings.ContainsRune(value, 0):
			return nil, fmt.Errorf("%w: option %q is invalid", ErrInvalidSRTURL, key)
		case !allowedSRTOptions[key] && !droppedSRTOptions[key]:
			return nil, fmt.Errorf("%w: option %q is not supported", ErrInvalidSRTURL, key)
		case seen[key]:
			return nil, fmt.Errorf("%w: option %q is repeated", ErrInvalidSRTURL, key)
		case key == "mode" && value != "caller":
			return nil, fmt.Errorf("%w: mode %q is not supported", ErrInvalidSRTURL, value)
		}
		seen[key] = true
		if !droppedSRTOptions[key] {
			query = append(query, key+"="+escapeSRTQueryValue(value))
		}
	}
	return query, nil
}

func escapeSRTQueryValue(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~' {
			b.WriteByte(c)
		} else {
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}
