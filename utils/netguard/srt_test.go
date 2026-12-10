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
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"
)

type fakeResolver map[string][]string

func (f fakeResolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	if addr, err := netip.ParseAddr(host); err == nil {
		return []netip.Addr{addr}, nil
	}
	switch host {
	case "timeout.example":
		return nil, &net.DNSError{Err: "i/o timeout", Name: host, IsTimeout: true}
	case "servfail.example":
		return nil, &net.DNSError{Err: "server misbehaving", Name: host, IsTemporary: true}
	case "nxdomain.example":
		return nil, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	answers, ok := f[host]
	if !ok {
		return nil, errors.New("no such host")
	}
	addrs := make([]netip.Addr, 0, len(answers))
	for _, a := range answers {
		addrs = append(addrs, netip.MustParseAddr(a))
	}
	return addrs, nil
}

var testResolver = fakeResolver{
	"public.example":   {"93.184.216.34", "2606:2800:220:1:248:1893:25c8:1946"},
	"public6.example":  {"2606:2800:220:1:248:1893:25c8:1946"},
	"internal.example": {"10.96.0.10"},
	"metadata.example": {"169.254.169.254"},
	"mixed.example":    {"93.184.216.34", "10.0.0.7"},
	"mapped.example":   {"::ffff:127.0.0.1"},
	"zoned.example":    {"2606:2800:220:1:248:1893:25c8:1946%eth0"},
	"empty.example":    {},

	"xn--mnchen-3ya.example":  {"93.184.216.34"},
	"xn--intrnal-dya.example": {"10.96.0.10"},
}

func TestResolveHost(t *testing.T) {
	for _, tc := range []struct {
		host string
		want string
		err  error
	}{
		{host: "public.example", want: "93.184.216.34"},
		{host: "public6.example", want: "2606:2800:220:1:248:1893:25c8:1946"},
		{host: "93.184.216.34", want: "93.184.216.34"},
		{host: "localhost", err: ErrBlockedAddress},
		{host: "stream.localhost", err: ErrBlockedAddress},
		{host: "127.0.0.1", err: ErrBlockedAddress},
		{host: "internal.example", err: ErrBlockedAddress},
		{host: "metadata.example", err: ErrBlockedAddress},
		{host: "mixed.example", err: ErrBlockedAddress},
		{host: "mapped.example", err: ErrBlockedAddress},
		{host: "zoned.example", err: ErrBlockedAddress},
		{host: "unknown.example", err: ErrUnresolvedHost},
		{host: "nxdomain.example", err: ErrUnresolvedHost},
		{host: "timeout.example", err: ErrResolverUnavailable},
		{host: "servfail.example", err: ErrResolverUnavailable},
		{host: "empty.example", err: ErrUnresolvedHost},
		{host: "münchen.example", want: "93.184.216.34"},
		{host: "MÜNCHEN.example", want: "93.184.216.34"},
		{host: "xn--mnchen-3ya.example", want: "93.184.216.34"},
		{host: "intérnal.example", err: ErrBlockedAddress},
		{host: "ｌｏｃａｌｈｏｓｔ", err: ErrBlockedAddress},
		{host: "stream.ｌｏｃａｌｈｏｓｔ", err: ErrBlockedAddress},
	} {
		addr, err := ResolveHost(context.Background(), testResolver, tc.host)
		if tc.err != nil {
			if !errors.Is(err, tc.err) {
				t.Errorf("ResolveHost(%q) error = %v, want %v", tc.host, err, tc.err)
			}
			continue
		}
		if err != nil || addr.String() != tc.want {
			t.Errorf("ResolveHost(%q) = %v, %v, want %s", tc.host, addr, err, tc.want)
		}
	}
}

func TestResolveHostHonoursContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	blocking := resolverFunc(func(ctx context.Context, _, _ string) ([]netip.Addr, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	for name, r := range map[string]Resolver{"fake": blocking, "default": nil} {
		_, err := ResolveHost(ctx, r, "unresolved.invalid")
		if !errors.Is(err, ErrResolverUnavailable) || !errors.Is(err, context.Canceled) || errors.Is(err, ErrUnresolvedHost) {
			t.Errorf("%s resolver: ResolveHost with a canceled context = %v, want %v wrapping %v", name, err, ErrResolverUnavailable, context.Canceled)
		}
	}
}

func TestResolveHostRefusesInvalidIDNA(t *testing.T) {
	noLookup := resolverFunc(func(_ context.Context, _, host string) ([]netip.Addr, error) {
		t.Errorf("looked up %q", host)
		return nil, errors.New("no such host")
	})
	for _, host := range []string{"a\u200db.example", "-münchen.example"} {
		if _, err := ResolveHost(context.Background(), noLookup, host); !errors.Is(err, ErrUnresolvedHost) {
			t.Errorf("ResolveHost(%q) error = %v, want %v", host, err, ErrUnresolvedHost)
		}
	}
}

type resolverFunc func(ctx context.Context, network, host string) ([]netip.Addr, error)

func (f resolverFunc) LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error) {
	return f(ctx, network, host)
}

func TestPinSRTURL(t *testing.T) {
	for _, tc := range []struct {
		url  string
		want string
	}{
		{"srt://public.example:9000", "srt://93.184.216.34:9000"},
		{"srt://public.example", "srt://93.184.216.34"},
		{"srt://public6.example:9000?streamid=a", "srt://[2606:2800:220:1:248:1893:25c8:1946]:9000?streamid=a"},
		{"srt://public6.example?streamid=a", "srt://[2606:2800:220:1:248:1893:25c8:1946]?streamid=a"},
		{"srt://93.184.216.34:9000", "srt://93.184.216.34:9000"},
		{
			"srt://public.example:9000?mode=caller&streamid=a%26b&passphrase=p+q&latency=200",
			"srt://93.184.216.34:9000?mode=caller&streamid=a%26b&passphrase=p%2Bq&latency=200",
		},
		{"srt://public.example:9000?streamid=a&pkt_size=1316", "srt://93.184.216.34:9000?streamid=a"},
		{"srt://public.example:9000/path?streamid=a", "srt://93.184.216.34:9000?streamid=a"},
		{"srt://münchen.example:9000?streamid=a", "srt://93.184.216.34:9000?streamid=a"},
	} {
		got, err := PinSRTURL(context.Background(), testResolver, tc.url)
		if err != nil || got != tc.want {
			t.Errorf("PinSRTURL(%q) = %q, %v, want %q", tc.url, got, err, tc.want)
		}
	}

	for _, tc := range []struct {
		url string
		err error
	}{
		{"srt://:9000", ErrInvalidSRTURL},
		{"rtmp://public.example/live/key", ErrInvalidSRTURL},
		{"srt://public.example:9000?mode=listener", ErrInvalidSRTURL},
		{"srt://public.example:9000?mode=rendezvous", ErrInvalidSRTURL},
		{"srt://public.example:9000?localport=7888", ErrInvalidSRTURL},
		{"srt://public.example:9000?localaddress=10.0.0.1", ErrInvalidSRTURL},
		{"srt://public.example:9000?bindtodevice=eth0", ErrInvalidSRTURL},
		{"srt://public.example:9000?poll-timeout=1", ErrInvalidSRTURL},
		{"srt://public.example:9000?streamid=a&streamid=b", ErrInvalidSRTURL},
		{"srt://public.example:9000?pkt_size=1316&pkt_size=1316", ErrInvalidSRTURL},
		{"srt://public.example:9000?streamid", ErrInvalidSRTURL},
		{"srt://public.example:9000?streamid=%00", ErrInvalidSRTURL},
		{"srt://public.example:9000?streamid=%zz", ErrInvalidSRTURL},
		{"srt://127.0.0.1:9000", ErrBlockedAddress},
		{"srt://localhost:9000", ErrBlockedAddress},
		{"srt://internal.example:9000?streamid=a", ErrBlockedAddress},
		{"srt://mixed.example:9000", ErrBlockedAddress},
		{"srt://unknown.example:9000", ErrUnresolvedHost},
		{"srt://timeout.example:9000", ErrResolverUnavailable},
	} {
		got, err := PinSRTURL(context.Background(), testResolver, tc.url)
		if !errors.Is(err, tc.err) {
			t.Errorf("PinSRTURL(%q) = %q, %v, want %v", tc.url, got, err, tc.err)
		}
	}
}

func TestPinSRTURLErrorsOmitSecrets(t *testing.T) {
	for _, rawURL := range []string{
		"srt://public.example:port?streamid=publish:SECRET&passphrase=SECRET",
		"srt://public example:9000?streamid=publish:SECRET&passphrase=SECRET",
		"srt://public.example:9000?passphrase:SECRET",
	} {
		_, err := PinSRTURL(context.Background(), testResolver, rawURL)
		if !errors.Is(err, ErrInvalidSRTURL) {
			t.Errorf("PinSRTURL(%q) error = %v, want %v", rawURL, err, ErrInvalidSRTURL)
		} else if strings.Contains(err.Error(), "SECRET") {
			t.Errorf("PinSRTURL(%q) error %q contains the URL's secrets", rawURL, err)
		}
	}
}

func TestResolveHostTimesOut(t *testing.T) {
	blocking := resolverFunc(func(ctx context.Context, _, _ string) ([]netip.Addr, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	done := make(chan error, 1)
	go func() {
		_, err := ResolveHost(context.Background(), blocking, "public.example")
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, ErrResolverUnavailable) {
			t.Fatalf("ResolveHost with a stalled lookup = %v, want %v", err, ErrResolverUnavailable)
		}
	case <-time.After(LookupTimeout + 5*time.Second):
		t.Fatal("ResolveHost did not time out a stalled lookup")
	}
}
