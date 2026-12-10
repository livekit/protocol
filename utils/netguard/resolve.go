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
	"net/netip"
	"time"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

// LookupTimeout bounds the host lookup in ResolveHost.
const LookupTimeout = 5 * time.Second

// ErrUnresolvedHost marks a host name that did not resolve to any address.
var ErrUnresolvedHost = errors.New("host did not resolve")

// ErrResolverUnavailable marks a lookup that timed out, was canceled or failed
// temporarily, so the same host may resolve on a later attempt.
var ErrResolverUnavailable = errors.New("host lookup unavailable")

// Resolver looks up host names. *net.Resolver satisfies it.
type Resolver interface {
	LookupNetIP(ctx context.Context, network, host string) ([]netip.Addr, error)
}

// ResolveHost resolves host and returns its first address. It fails with
// ErrBlockedAddress if host fails CheckHost or any address is blocked, with
// ErrResolverUnavailable if the lookup timed out, was canceled or failed
// temporarily, and with ErrUnresolvedHost if it failed otherwise or returned
// nothing. A nil r uses net.DefaultResolver. A host name with non-ASCII
// characters is converted to its IDNA ASCII form before it is checked and
// looked up, as GLib's resolver does.
func ResolveHost(ctx context.Context, r Resolver, host string) (netip.Addr, error) {
	host, err := asciiHost(host)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("%w: %w", ErrUnresolvedHost, err)
	}
	if err := CheckHost(host); err != nil {
		return netip.Addr{}, err
	}
	if r == nil {
		r = net.DefaultResolver
	}

	ctx, cancel := context.WithTimeout(ctx, LookupTimeout)
	defer cancel()
	addrs, err := r.LookupNetIP(ctx, "ip", host)
	if err != nil {
		if isTemporaryLookupError(err) {
			return netip.Addr{}, fmt.Errorf("%w: %w", ErrResolverUnavailable, err)
		}
		return netip.Addr{}, fmt.Errorf("%w: %w", ErrUnresolvedHost, err)
	}
	if len(addrs) == 0 {
		return netip.Addr{}, fmt.Errorf("%w: %s", ErrUnresolvedHost, host)
	}
	for _, addr := range addrs {
		if addr.Zone() != "" || isBlocked(addr.Unmap()) {
			return netip.Addr{}, fmt.Errorf("%w: %s", ErrBlockedAddress, addr)
		}
	}
	return addrs[0].Unmap(), nil
}

func isTemporaryLookupError(err error) bool {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) && (dnsErr.IsTimeout || dnsErr.IsTemporary) {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)
}

func asciiHost(host string) (string, error) {
	for i := 0; i < len(host); i++ {
		if host[i] >= utf8.RuneSelf {
			return idna.Lookup.ToASCII(host)
		}
	}
	return host, nil
}
