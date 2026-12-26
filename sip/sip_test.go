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

package sip

import (
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/dennwc/iters"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/stretchr/testify/require"

	"github.com/livekit/protocol/livekit"
	"github.com/livekit/protocol/rpc"
	"github.com/livekit/protocol/utils/prototest"
)

func TestNormalizeNumber(t *testing.T) {
	cases := []struct {
		name string
		num  string
		exp  string
	}{
		{"empty", "", ""},
		{"number", "123", "+123"},
		{"plus", "+123", "+123"},
		{"user", "user", "user"},
		{"human", "(123) 456 7890", "+1234567890"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.exp, NormalizeNumber(c.num))
		})
	}
}

const (
	sipNumber1  = "1111 1111"
	sipNumber2  = "2222 2222"
	sipNumber3  = "3333 3333"
	sipTrunkID1 = "aaa"
	sipTrunkID2 = "bbb"
)

var trunkCases = []struct {
	name    string
	trunks  []*livekit.SIPTrunkInfo
	exp     int
	expErr  bool
	invalid bool
	from    string
	to      string
	src     string
	host    string
}{
	{
		name:   "empty",
		trunks: nil,
		exp:    -1, // no error; nil result
	},
	{
		name: "one wildcard",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa"},
		},
		exp: 0,
	},
	{
		name: "matching",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber2},
		},
		exp: 0,
	},
	{
		name: "matching inbound",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber2, InboundNumbers: []string{sipNumber1}},
		},
		exp: 0,
	},
	{
		name: "matching regexp",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber2, InboundNumbersRegex: []string{`^\d+ \d+$`}},
		},
		exp: 0,
	},
	{
		name: "not matching",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber3},
		},
		exp: -1,
	},
	{
		name: "not matching inbound",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber2, InboundNumbers: []string{sipNumber1 + "1"}},
		},
		exp: -1,
	},
	{
		name: "one match",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber3},
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2},
		},
		exp: 1,
	},
	{
		name: "many matches",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber3},
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2},
			{SipTrunkId: "ccc", OutboundNumber: sipNumber2},
		},
		expErr:  true,
		invalid: true,
	},
	{
		name: "many matches default",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber3},
			{SipTrunkId: "bbb"},
			{SipTrunkId: "ccc", OutboundNumber: sipNumber2},
			{SipTrunkId: "ddd"},
		},
		exp:     2,
		invalid: true, // it can successfully select "ccc", but the overall configuration is invalid
	},
	{
		name: "inbound",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber3},
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2},
			{SipTrunkId: "ccc", OutboundNumber: sipNumber2, InboundNumbers: []string{sipNumber1 + "1"}},
		},
		exp: 1,
	},
	{
		name: "multiple defaults",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber3},
			{SipTrunkId: "bbb"},
			{SipTrunkId: "ccc"},
		},
		expErr:  true,
		invalid: true,
	},
	{
		name: "inbound with ip exact",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2, InboundAddresses: []string{
				"10.10.10.10",
				"1.1.1.1",
			}},
		},
		exp: 0,
	},
	{
		name: "inbound with ip exact miss",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2, InboundAddresses: []string{
				"10.10.10.10",
			}},
		},
		exp: -1,
	},
	{
		name: "inbound with ip mask",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2, InboundAddresses: []string{
				"10.10.10.0/24",
				"1.1.1.0/24",
			}},
		},
		exp: 0,
	},
	{
		name: "inbound with ip mask miss",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2, InboundAddresses: []string{
				"10.10.10.0/24",
			}},
		},
		exp: -1,
	},
	{
		name: "inbound with host mask",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2, InboundAddresses: []string{
				"10.10.10.0/24",
				"sip.example.com",
			}},
		},
		exp: 0,
	},
	{
		name: "inbound with plus",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: "+" + sipNumber3},
			{SipTrunkId: "bbb", OutboundNumber: "+" + sipNumber2},
		},
		exp: 1,
	},
	{
		name: "inbound without plus",
		trunks: []*livekit.SIPTrunkInfo{
			{SipTrunkId: "aaa", OutboundNumber: sipNumber3},
			{SipTrunkId: "bbb", OutboundNumber: sipNumber2},
		},
		from: "+" + sipNumber1,
		to:   "+" + sipNumber2,
		exp:  1,
	},
}

func toInboundTrunks(trunks []*livekit.SIPTrunkInfo) []*livekit.SIPInboundTrunkInfo {
	out := make([]*livekit.SIPInboundTrunkInfo, 0, len(trunks))
	for _, t := range trunks {
		out = append(out, t.AsInbound())
	}
	return out
}

func TestSIPMatchTrunk(t *testing.T) {
	for _, c := range trunkCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			from, to, src, host := c.from, c.to, c.src, c.host
			if from == "" {
				from = sipNumber1
			}
			if to == "" {
				to = sipNumber2
			}
			if src == "" {
				src = "1.1.1.1"
			}
			if host == "" {
				host = "sip.example.com"
			}
			trunks := toInboundTrunks(c.trunks)
			call := &rpc.SIPCall{
				SipCallId: "test-call-id",
				SourceIp:  src,
				From: &livekit.SIPUri{
					User: from,
					Host: host,
				},
				To: &livekit.SIPUri{
					User: to,
				},
			}
			call.Address = call.To
			got, err := MatchTrunkIter(iters.Slice(trunks), call, WithTrunkConflict(func(t1, t2 *livekit.SIPInboundTrunkInfo, reason TrunkConflictReason) {
				t.Logf("conflict: %v\n%v\nvs\n%v", reason, t1, t2)
			}))
			if c.expErr {
				require.Error(t, err)
				require.Nil(t, got)
				t.Log(err)
			} else {
				var exp *livekit.SIPInboundTrunkInfo
				if c.exp >= 0 {
					exp = trunks[c.exp]
				}
				require.NoError(t, err)
				require.Equal(t, exp, got)
			}
		})
	}
}

// TestSIPMatchTrunkSameTrunkDuplicateNumberForms verifies that a trunk listing
// the same number in both +E.164 and bare forms is not treated as a conflict
// with itself. Regression test for "Multiple SIP Trunks matched" when a user
// configures both "+19793169351" and "19793169351" on one trunk.
func TestSIPMatchTrunkSameTrunkDuplicateNumberForms(t *testing.T) {
	trunks := []*livekit.SIPInboundTrunkInfo{
		{SipTrunkId: "aaa", Numbers: []string{"+" + sipNumber2, sipNumber2}},
	}
	for _, toNum := range []string{sipNumber2, "+" + sipNumber2} {
		t.Run("to="+toNum, func(t *testing.T) {
			call := &rpc.SIPCall{
				SipCallId: "test-call-id",
				SourceIp:  "1.1.1.1",
				From:      &livekit.SIPUri{User: sipNumber1, Host: "sip.example.com"},
				To:        &livekit.SIPUri{User: toNum},
			}
			call.Address = call.To
			got, err := MatchTrunkIter(iters.Slice(trunks), call, WithTrunkConflict(func(t1, t2 *livekit.SIPInboundTrunkInfo, reason TrunkConflictReason) {
				t.Fatalf("unexpected conflict: %v\n%v\nvs\n%v", reason, t1, t2)
			}))
			require.NoError(t, err)
			require.Equal(t, trunks[0], got)
		})
	}
}

func TestSIPValidateTrunks(t *testing.T) {
	for _, c := range trunkCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			for i, r := range c.trunks {
				if r.SipTrunkId == "" {
					r.SipTrunkId = strconv.Itoa(i)
				}
			}
			err := ValidateTrunks(toInboundTrunks(c.trunks))
			if c.invalid {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// TestSIPValidateTrunksNormalizedNumbers verifies conflict detection treats different
// forms of the same number as equivalent. A single trunk listing the same number in
// multiple forms must not be flagged against itself; two different trunks listing the
// same number in different forms must be flagged as conflicting.
func TestSIPValidateTrunksNormalizedNumbers(t *testing.T) {
	t.Run("same trunk duplicate Numbers forms", func(t *testing.T) {
		trunks := []*livekit.SIPInboundTrunkInfo{
			{SipTrunkId: "aaa", Numbers: []string{"+" + sipNumber2, sipNumber2}},
		}
		require.NoError(t, ValidateTrunks(trunks))
	})
	t.Run("same trunk duplicate AllowedNumbers forms", func(t *testing.T) {
		trunks := []*livekit.SIPInboundTrunkInfo{
			{SipTrunkId: "aaa", Numbers: []string{sipNumber2}, AllowedNumbers: []string{"+" + sipNumber1, sipNumber1}},
		}
		require.NoError(t, ValidateTrunks(trunks))
	})
	t.Run("different trunks different Numbers forms", func(t *testing.T) {
		trunks := []*livekit.SIPInboundTrunkInfo{
			{SipTrunkId: "aaa", Numbers: []string{"+" + sipNumber2}},
			{SipTrunkId: "bbb", Numbers: []string{sipNumber2}},
		}
		require.Error(t, ValidateTrunks(trunks))
	})
	t.Run("different trunks different AllowedNumbers forms", func(t *testing.T) {
		trunks := []*livekit.SIPInboundTrunkInfo{
			{SipTrunkId: "aaa", Numbers: []string{sipNumber2}, AllowedNumbers: []string{"+" + sipNumber1}},
			{SipTrunkId: "bbb", Numbers: []string{sipNumber2}, AllowedNumbers: []string{sipNumber1}},
		}
		require.Error(t, ValidateTrunks(trunks))
	})
}

func newSIPTrunkDispatch() *livekit.SIPTrunkInfo {
	return &livekit.SIPTrunkInfo{
		SipTrunkId:     sipTrunkID1,
		OutboundNumber: sipNumber2,
	}
}

func newSIPReqDispatch(pin string, noPin bool) *rpc.EvaluateSIPDispatchRulesRequest {
	return &rpc.EvaluateSIPDispatchRulesRequest{
		CallingNumber: sipNumber1,
		CalledNumber:  sipNumber2,
		Pin:           pin,
		//NoPin: noPin, // TODO
	}
}

func newDirectDispatch(room, pin string) *livekit.SIPDispatchRule {
	return &livekit.SIPDispatchRule{
		Rule: &livekit.SIPDispatchRule_DispatchRuleDirect{
			DispatchRuleDirect: &livekit.SIPDispatchRuleDirect{
				RoomName: room, Pin: pin,
			},
		},
	}
}

func newIndividualDispatch(roomPref, pin string, randomize bool) *livekit.SIPDispatchRule {
	return &livekit.SIPDispatchRule{
		Rule: &livekit.SIPDispatchRule_DispatchRuleIndividual{
			DispatchRuleIndividual: &livekit.SIPDispatchRuleIndividual{
				RoomPrefix: roomPref, Pin: pin, NoRandomness: !randomize,
			},
		},
	}
}

var dispatchCases = []struct {
	name    string
	trunk   *livekit.SIPTrunkInfo
	rules   []*livekit.SIPDispatchRuleInfo
	reqPin  string
	noPin   bool
	exp     int
	expErr  bool
	invalid bool
}{
	// These cases just validate that no rules produce an error.
	{
		name:   "empty",
		trunk:  nil,
		rules:  nil,
		expErr: true,
	},
	{
		name:   "only trunk",
		trunk:  newSIPTrunkDispatch(),
		rules:  nil,
		expErr: true,
	},
	// Default rules should work even if no trunk is defined.
	{
		name:  "one rule/no trunk",
		trunk: nil,
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip", "")},
		},
		exp: 0,
	},
	// Default rule should work with a trunk too.
	{
		name:  "one rule/default trunk",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip", "")},
		},
		exp: 0,
	},
	// Rule matching the trunk should be selected.
	{
		name:  "one rule/specific trunk",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: []string{sipTrunkID1, sipTrunkID2}, Rule: newDirectDispatch("sip", "")},
		},
		exp: 0,
	},
	// Rule NOT matching the trunk should NOT be selected.
	{
		name:  "one rule/wrong trunk",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: []string{"zzz"}, Rule: newDirectDispatch("sip", "")},
		},
		expErr: true,
	},
	// Direct rule with a pin should be selected, even if no pin is provided.
	{
		name:  "direct pin/correct",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip", "123")},
			{TrunkIds: []string{sipTrunkID2}, Rule: newDirectDispatch("sip", "456")},
		},
		reqPin: "123",
		exp:    0,
	},
	// Direct rule with a pin should reject wrong pin.
	{
		name:  "direct pin/wrong",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip", "123")},
			{TrunkIds: []string{sipTrunkID2}, Rule: newDirectDispatch("sip", "456")},
		},
		reqPin: "zzz",
		expErr: true,
	},
	// Multiple direct rules with the same pin should result in an error.
	{
		name:  "direct pin/conflict",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip1", "123")},
			{TrunkIds: []string{sipTrunkID1, sipTrunkID2}, Rule: newDirectDispatch("sip2", "123")},
		},
		reqPin:  "123",
		expErr:  true,
		invalid: true,
	},
	// Multiple direct rules with the same pin on different trunks are ok.
	{
		name:  "direct pin/no conflict on different trunk",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip1", "123")},
			{TrunkIds: []string{sipTrunkID2}, Rule: newDirectDispatch("sip2", "123")},
		},
		reqPin: "123",
		exp:    0,
	},
	// Specific direct rules should take priority over default direct rules.
	{
		name:  "direct pin/default and specific",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "123")},
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip2", "123")},
		},
		reqPin: "123",
		exp:    1,
	},
	// Specific direct rules should take priority over default direct rules. No pin.
	{
		name:  "direct/default and specific",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "")},
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip2", "")},
		},
		exp: 1,
	},
	// Specific direct rules should take priority over default direct rules. One with pin, other without.
	{
		name:  "direct/default and specific/mixed 1",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "123")},
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip2", "")},
		},
		exp: 1,
	},
	{
		name:  "direct/default and specific/mixed 2",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "")},
			{TrunkIds: []string{sipTrunkID1}, Rule: newDirectDispatch("sip2", "123")},
		},
		exp: 1,
	},
	// Multiple default direct rules are not allowed.
	{
		name:  "direct/multiple defaults",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip2", "")},
		},
		expErr:  true,
		invalid: true,
	},
	// Rules for specific inbound numbers take priority.
	{
		name:  "direct/inbound number specific",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip2", ""), InboundNumbers: []string{sipNumber1}},
		},
		exp: 1,
	},
	{
		name:  "direct/inbound number specific pin",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "123")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip2", "123"), InboundNumbers: []string{sipNumber1}},
		},
		exp: 1,
	},
	{
		name:  "direct/inbound number specific conflict",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", ""), InboundNumbers: []string{sipNumber1}},
			{TrunkIds: nil, Rule: newDirectDispatch("sip2", ""), InboundNumbers: []string{sipNumber1, sipNumber2}},
		},
		expErr:  true,
		invalid: true,
	},
	// Check the "personal room" use case. Rule that accepts an inbound number without a pin and requires pin for everyone else.
	{
		name:  "direct/open specific vs pin generic",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip1", "123")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip2", ""), InboundNumbers: []string{sipNumber1}},
		},
		exp: 1,
	},
	// Cannot use both direct and individual rules with the same pin setup.
	{
		name:  "direct vs individual/private",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newIndividualDispatch("pref_", "123", true)},
			{TrunkIds: nil, Rule: newDirectDispatch("sip", "123")},
		},
		expErr:  true,
		invalid: true,
	},
	{
		name:  "direct vs individual/open",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newIndividualDispatch("pref_", "", true)},
			{TrunkIds: nil, Rule: newDirectDispatch("sip", "")},
		},
		expErr:  true,
		invalid: true,
	},
	// Direct rules take priority over individual rules.
	{
		name:  "direct vs individual/priority",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newIndividualDispatch("pref_", "123", true)},
			{TrunkIds: nil, Rule: newDirectDispatch("sip", "456")},
		},
		reqPin: "456",
		exp:    1,
	},
	// Rules for specific numbers take priority.
	{
		name:  "direct/number specific",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip_1", "")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip_2", ""), Numbers: []string{sipNumber2}},
		},
		exp: 1,
	},
	{
		name:  "direct/number specific pin",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip_1", "123")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip_2", "123"), Numbers: []string{sipNumber2}},
		},
		exp: 1,
	},
	{
		name:  "direct/number specific conflict",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip_1", ""), Numbers: []string{sipNumber1}},
			{TrunkIds: nil, Rule: newDirectDispatch("sip_2", ""), Numbers: []string{sipNumber1, sipNumber2}},
		},
		expErr:  true,
		invalid: true,
	},
	{
		name:  "direct/number + inbound number specific conflict",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip_1", ""), Numbers: []string{sipNumber1}, InboundNumbers: []string{sipNumber1}},
			{TrunkIds: nil, Rule: newDirectDispatch("sip_2", ""), Numbers: []string{sipNumber1, sipNumber2}, InboundNumbers: []string{sipNumber1}},
		},
		expErr:  true,
		invalid: true,
	},
	// Check the "personal room" use case. Rule that accepts a number without a pin and requires pin for everyone else.
	{
		name:  "direct/open specific vs pin generic",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip_1", "123")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip_2", ""), Numbers: []string{sipNumber2}},
		},
		exp: 1,
	},
	{
		name:  "direct/open specific vs pin generic",
		trunk: newSIPTrunkDispatch(),
		rules: []*livekit.SIPDispatchRuleInfo{
			{TrunkIds: nil, Rule: newDirectDispatch("sip_1", "123")},
			{TrunkIds: nil, Rule: newDirectDispatch("sip_2", ""), Numbers: []string{sipNumber2}, InboundNumbers: []string{sipNumber1}},
		},
		exp: 1,
	},
}

func TestSIPMatchDispatchRule(t *testing.T) {
	for _, c := range dispatchCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			pins := []string{c.reqPin}
			if !c.expErr && c.reqPin != "" {
				// Should match the same rule, even if no pin is set (so that it can be requested).
				pins = append(pins, "")
			}
			for i, r := range c.rules {
				if r.SipDispatchRuleId == "" {
					r.SipDispatchRuleId = fmt.Sprintf("rule_%d", i)
				}
			}
			for _, pin := range pins {
				pin := pin
				name := pin
				if name == "" {
					name = "no pin"
				}
				t.Run(name, func(t *testing.T) {
					got, err := MatchDispatchRuleIter(c.trunk.AsInbound(), iters.Slice(c.rules), newSIPReqDispatch(pin, c.noPin), WithDispatchRuleConflict(func(r1, r2 *livekit.SIPDispatchRuleInfo, reason DispatchRuleConflictReason) {
						t.Logf("conflict: %v\n%v\nvs\n%v", reason, r1, r2)
					}))
					if c.expErr {
						require.Error(t, err)
						require.Nil(t, got)
						t.Log(err)
					} else {
						var exp *livekit.SIPDispatchRuleInfo
						if c.exp >= 0 {
							exp = c.rules[c.exp]
						}
						require.NoError(t, err)
						require.Equal(t, exp, got)
					}
				})
			}
		})
	}
}

func TestSIPValidateDispatchRules(t *testing.T) {
	for _, c := range dispatchCases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			for i, r := range c.rules {
				if r.SipDispatchRuleId == "" {
					r.SipDispatchRuleId = strconv.Itoa(i)
				}
			}
			_, err := ValidateDispatchRulesIter(iters.Slice(c.rules), WithDispatchRuleConflict(func(r1, r2 *livekit.SIPDispatchRuleInfo, reason DispatchRuleConflictReason) {
				t.Logf("conflict: %v\n%v\nvs\n%v", reason, r1, r2)
			}))
			if c.invalid {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestEvaluateDispatchRule(t *testing.T) {
	const projectID = "p_123"
	const caller = "+15551234567"
	const callee = "+3333"
	const prefix = "testPrefix"
	var quotedCaller = regexp.QuoteMeta(caller)

	req := &rpc.EvaluateSIPDispatchRulesRequest{
		SipCallId:     "call-id",
		CallingNumber: caller,
		CallingHost:   "sip.example.com",
		CalledNumber:  callee,
	}
	tr := &livekit.SIPInboundTrunkInfo{SipTrunkId: "trunk"}

	t.Run("Direct", func(t *testing.T) {
		d := &livekit.SIPDispatchRuleInfo{
			SipDispatchRuleId: "rule",
			Rule:              newDirectDispatch("room", ""),
			HidePhoneNumber:   false,
			InboundNumbers:    nil,
			Numbers:           nil,
			Name:              "",
			Metadata:          "rule-meta",
			Attributes: map[string]string{
				"rule-attr": "1",
			},
			MediaEncryption: livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE,
		}
		r := &rpc.EvaluateSIPDispatchRulesRequest{
			SipCallId:     "call-id",
			CallingNumber: "+11112222",
			CallingHost:   "sip.example.com",
			CalledNumber:  "+3333",
			ExtraAttributes: map[string]string{
				"prov-attr": "1",
			},
		}
		tr := &livekit.SIPInboundTrunkInfo{SipTrunkId: "trunk"}
		res, err := EvaluateDispatchRule("p_123", tr, d, r)
		require.NoError(t, err)
		exp := &rpc.EvaluateSIPDispatchRulesResponse{
			ProjectId:           "p_123",
			Result:              rpc.SIPDispatchResult_ACCEPT,
			SipTrunkId:          "trunk",
			SipDispatchRuleId:   "rule",
			RoomName:            "room",
			ParticipantIdentity: "sip_+11112222",
			ParticipantName:     "Phone +11112222",
			ParticipantMetadata: "rule-meta",
			ParticipantAttributes: map[string]string{
				"rule-attr":                   "1",
				"prov-attr":                   "1",
				livekit.AttrSIPCallID:         "call-id",
				livekit.AttrSIPTrunkID:        "trunk",
				livekit.AttrSIPDispatchRuleID: "rule",
				livekit.AttrSIPPhoneNumber:    "+11112222",
				livekit.AttrSIPTrunkNumber:    "+3333",
				livekit.AttrSIPHostName:       "sip.example.com",
			},
			MediaEncryption: livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE,
			Media: &livekit.SIPMediaConfig{
				Encryption: new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
			},
		}
		require.True(t, proto.Equal(exp, res), "%v\nvs\n%v", exp, res)

		d.HidePhoneNumber = true
		d.MediaEncryption = 0
		d.Media = &livekit.SIPMediaConfig{
			Encryption: new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		}
		res, err = EvaluateDispatchRule("p_123", tr, d, r)
		require.NoError(t, err)
		exp = &rpc.EvaluateSIPDispatchRulesResponse{
			ProjectId:           "p_123",
			Result:              rpc.SIPDispatchResult_ACCEPT,
			SipTrunkId:          "trunk",
			SipDispatchRuleId:   "rule",
			RoomName:            "room",
			ParticipantIdentity: "sip_c15a31c71649a522",
			ParticipantName:     "Phone 2222",
			ParticipantMetadata: "rule-meta",
			ParticipantAttributes: map[string]string{
				"rule-attr":                   "1",
				"prov-attr":                   "1",
				livekit.AttrSIPCallID:         "call-id",
				livekit.AttrSIPTrunkID:        "trunk",
				livekit.AttrSIPDispatchRuleID: "rule",
			},
			MediaEncryption: livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW,
			Media: &livekit.SIPMediaConfig{
				Encryption: new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
			},
		}
		require.True(t, proto.Equal(exp, res), "%v\nvs\n%v", exp, res)
	})
	t.Run("HidePhoneNumber", func(t *testing.T) {
		// Masking slices the From user part, which may be empty.
		d := &livekit.SIPDispatchRuleInfo{
			SipDispatchRuleId: "rule",
			Rule:              newDirectDispatch("room", ""),
			HidePhoneNumber:   true,
		}
		for _, c := range []struct{ from, exp string }{
			{"", ""},
			{"1", "1"},
			{"1234", "4"},
			{"12345", "2345"},
			{caller, "4567"},
		} {
			r := &rpc.EvaluateSIPDispatchRulesRequest{
				SipCallId:     "call-id",
				CallingNumber: c.from,
				CalledNumber:  callee,
			}
			res, err := EvaluateDispatchRule(projectID, tr, d, r)
			require.NoError(t, err, "from %q", c.from)
			require.Equal(t, "Phone "+c.exp, res.ParticipantName, "from %q", c.from)
		}
	})
	t.Run("Individual", func(t *testing.T) {
		t.Run("minimal", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch("", "", false),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			require.Equal(t, rpc.SIPDispatchResult_ACCEPT, res.Result)
			require.Equal(t, caller, res.RoomName, "room name should be from")
		})
		t.Run("only prefix", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch(prefix, "", false),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			require.Equal(t, rpc.SIPDispatchResult_ACCEPT, res.Result)
			require.Equal(t, prefix+"_"+caller, res.RoomName)
		})
		t.Run("only randomize", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch("", "", true),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			require.Equal(t, rpc.SIPDispatchResult_ACCEPT, res.Result)
			require.Regexp(t, `^`+regexp.QuoteMeta(caller)+`_[a-zA-Z0-9]+$`, res.RoomName, "room name should be from_guid")
		})
		t.Run("only pin", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch("", "123", false),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			require.Equal(t, rpc.SIPDispatchResult_REQUEST_PIN, res.Result)
			require.Empty(t, res.RoomName, "implementation does not set RoomName when returning REQUEST_PIN")
		})
		t.Run("prefix and randomize", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch(prefix, "", true),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			require.Equal(t, rpc.SIPDispatchResult_ACCEPT, res.Result)
			require.Regexp(t, `^`+prefix+`_`+quotedCaller+`_[a-zA-Z0-9]+$`, res.RoomName, "room name should be prefix_from_guid")
		})
		t.Run("prefix and pin", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch(prefix, "123", false),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			require.Equal(t, rpc.SIPDispatchResult_REQUEST_PIN, res.Result)
			require.Empty(t, res.RoomName, "implementation does not set RoomName when returning REQUEST_PIN")
		})
		t.Run("randomize and pin", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch("", "123", true),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			require.Equal(t, rpc.SIPDispatchResult_REQUEST_PIN, res.Result)
			require.Empty(t, res.RoomName, "implementation does not set RoomName when returning REQUEST_PIN")
		})
		t.Run("all options", func(t *testing.T) {
			testDR := livekit.SIPDispatchRuleInfo{
				SipDispatchRuleId: "rule",
				Rule:              newIndividualDispatch(prefix, "123", true),
			}
			res, err := EvaluateDispatchRule(projectID, tr, &testDR, req)
			require.NoError(t, err)
			// Rule requires PIN; request does not send one, so implementation returns REQUEST_PIN.
			require.Equal(t, rpc.SIPDispatchResult_REQUEST_PIN, res.Result)
			require.Empty(t, res.RoomName, "implementation does not set RoomName when returning REQUEST_PIN")
		})
	})
}

func TestEvaluateDispatchRuleMediaConfig(t *testing.T) {
	newDisp := func() *livekit.SIPDispatchRuleInfo {
		return &livekit.SIPDispatchRuleInfo{
			SipDispatchRuleId: "rule",
			Rule:              newDirectDispatch("room", ""),
		}
	}
	newReq := func() *rpc.EvaluateSIPDispatchRulesRequest {
		return &rpc.EvaluateSIPDispatchRulesRequest{
			SipCallId:     "call-id",
			CallingNumber: "+11112222",
			CallingHost:   "sip.example.com",
			CalledNumber:  "+3333",
		}
	}
	newTrunk := func() *livekit.SIPInboundTrunkInfo {
		return &livekit.SIPInboundTrunkInfo{
			SipTrunkId: "trunk",
		}
	}
	check := func(
		t testing.TB,
		d *livekit.SIPDispatchRuleInfo, tr *livekit.SIPInboundTrunkInfo,
		media *livekit.SIPMediaConfig,
	) {
		r := newReq()
		res, err := EvaluateDispatchRule("p_123", tr, d, r)
		require.NoError(t, err)
		require.Equal(t, media.Encryption.Deref(), res.MediaEncryption)
		require.NotNil(t, res.Media)
		prototest.Equals(t, media, res.Media)
	}

	t.Run("empty", func(t *testing.T) {
		tr := newTrunk()

		d := newDisp()

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{},
		)
	})
	t.Run("trunk only legacy", func(t *testing.T) {
		// Regression: trunk-level MediaEncryption must be honored when the dispatch rule specifies
		// neither MediaEncryption nor Media. A prior version called rule.Upgrade() at the top of
		// EvaluateDispatchRule, which pinned rule.Media.Encryption to rule.MediaEncryption (0)
		// before the trunk was consulted, causing the inbound trunk's encryption setting to be
		// silently dropped.
		tr := newTrunk()
		tr.MediaEncryption = livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE

		d := newDisp()

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				Encryption: new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
			},
		)
	})
	t.Run("dispatch only legacy", func(t *testing.T) {
		tr := newTrunk()

		d := newDisp()
		d.MediaEncryption = livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				Encryption: new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
			},
		)
	})
	t.Run("trunk only media", func(t *testing.T) {
		tr := newTrunk()
		tr.Media = &livekit.SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
		}

		d := newDisp()

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				MediaTimeout: durationpb.New(10 * time.Second),
				Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
			},
		)
	})
	t.Run("dispatch only media", func(t *testing.T) {
		tr := newTrunk()

		d := newDisp()
		d.Media = &livekit.SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
		}

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				MediaTimeout: durationpb.New(10 * time.Second),
				Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
			},
		)
	})
	t.Run("both legacy", func(t *testing.T) {
		tr := newTrunk()
		tr.MediaEncryption = livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE

		d := newDisp()
		d.MediaEncryption = livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				Encryption: new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
			},
		)
	})
	t.Run("both media", func(t *testing.T) {
		tr := newTrunk()
		tr.Media = &livekit.SIPMediaConfig{
			MediaTimeout: durationpb.New(15 * time.Second),
			Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
		}

		d := newDisp()
		d.Media = &livekit.SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		}

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				MediaTimeout: durationpb.New(10 * time.Second),
				Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
			},
		)
	})
	t.Run("trunk legacy and dispatch media", func(t *testing.T) {
		tr := newTrunk()
		tr.MediaEncryption = livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE

		d := newDisp()
		d.Media = &livekit.SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
		}

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				MediaTimeout: durationpb.New(10 * time.Second),
				Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
			},
		)
	})
	t.Run("trunk media and dispatch legacy", func(t *testing.T) {
		tr := newTrunk()
		tr.Media = &livekit.SIPMediaConfig{
			MediaTimeout: durationpb.New(10 * time.Second),
			Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_REQUIRE),
		}

		d := newDisp()
		d.MediaEncryption = livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW

		check(
			t, d, tr,
			&livekit.SIPMediaConfig{
				MediaTimeout: durationpb.New(10 * time.Second),
				Encryption:   new(livekit.SIPMediaEncryption_SIP_MEDIA_ENCRYPT_ALLOW),
			},
		)
	})
}

func TestEvaluateDispatchRule_RespectsRuleMediaTimeout(t *testing.T) {
	d := &livekit.SIPDispatchRuleInfo{
		SipDispatchRuleId: "rule",
		Rule:              newDirectDispatch("room", ""),
		Media: &livekit.SIPMediaConfig{
			MediaTimeout: durationpb.New(5 * time.Minute),
		},
	}
	r := &rpc.EvaluateSIPDispatchRulesRequest{
		SipCallId:     "call-id",
		CallingNumber: "+11112222",
		CallingHost:   "sip.example.com",
		CalledNumber:  "+3333",
	}
	tr := &livekit.SIPInboundTrunkInfo{SipTrunkId: "trunk"}
	res, err := EvaluateDispatchRule("p_123", tr, d, r)
	require.NoError(t, err)
	require.NotNil(t, res.Media)
	require.NotNil(t, res.Media.MediaTimeout)
	require.Equal(t, 5*time.Minute, res.Media.MediaTimeout.AsDuration())
}

func TestParseIPMask(t *testing.T) {
	cases := []struct {
		mask string
		exp  string // empty if not an IP mask
	}{
		{mask: "192.168.0.10", exp: "192.168.0.10/32"},
		{mask: "192.168.0.0/24", exp: "192.168.0.0/24"},
		{mask: "2001:db8::1", exp: "2001:db8::1/128"},
		{mask: "[2001:db8::1]", exp: "2001:db8::1/128"},
		{mask: "[2001:db8::]/32", exp: "2001:db8::/32"},
		{mask: "[::]", exp: "::/128"},
		{mask: "[::]/0", exp: "::/0"},

		// Not IP masks: treated as hostnames.
		{mask: "sip.example.com"},
		{mask: "sip.example.com/24"},
		{mask: "192.168.0.10/33"},
		{mask: "192.168.0.10/"},
		{mask: "[192.168.0.10"},
		{mask: "[2001:db8::1]:5060"},
		{mask: "[[2001:db8::1]]"},
	}
	for _, c := range cases {
		t.Run(c.mask, func(t *testing.T) {
			pref, ok := parseIPMask(c.mask)
			if c.exp == "" {
				require.False(t, ok)
				return
			}
			require.True(t, ok)
			require.Equal(t, netip.MustParsePrefix(c.exp), pref)
		})
	}
}

func TestMatchMasks(t *testing.T) {
	cases := []struct {
		name  string
		addr  string
		host  string
		masks []string
		exp   bool
	}{
		{
			name:  "no masks",
			addr:  "192.168.0.10",
			masks: nil,
			exp:   true,
		},
		{
			name: "single ip",
			addr: "192.168.0.10",
			masks: []string{
				"192.168.0.10",
			},
			exp: true,
		},
		{
			name: "wrong ip",
			addr: "192.168.0.10",
			masks: []string{
				"192.168.0.11",
			},
			exp: false,
		},
		{
			name: "ip mask",
			addr: "192.168.0.10",
			masks: []string{
				"192.168.0.0/24",
			},
			exp: true,
		},
		{
			name: "wrong mask",
			addr: "192.168.0.10",
			masks: []string{
				"192.168.1.0/24",
			},
			exp: false,
		},
		{
			name: "hostname",
			addr: "192.168.0.10",
			host: "sip.example.com",
			masks: []string{
				"sip.example.com",
			},
			exp: true,
		},
		{
			name: "invalid hostname",
			addr: "192.168.0.10",
			host: "sip.example.com",
			masks: []string{
				"some.domain",
			},
			exp: false,
		},
		{
			name: "invalid and valid range",
			addr: "192.168.0.10",
			masks: []string{
				"some.domain,192.168.0.10/24",
				"192.168.0.0/24",
			},
			exp: true,
		},
		{
			name: "invalid and wrong range",
			addr: "192.168.0.10",
			masks: []string{
				"some.domain",
				"192.168.1.0/24",
			},
			exp: false,
		},
		{
			name: "domain name",
			addr: "192.168.0.10",
			host: "sip.example.com",
			masks: []string{
				"some.domain",
				"192.168.1.0/24",
				"sip.example.com",
			},
			exp: true,
		},
		{
			name: "ip spoofed in from host",
			addr: "203.0.113.5",
			host: "192.168.0.10",
			masks: []string{
				"192.168.0.10",
			},
			exp: false,
		},
		{
			name: "ip range spoofed in from host",
			addr: "203.0.113.5",
			host: "192.168.0.0/24",
			masks: []string{
				"192.168.0.0/24",
			},
			exp: false,
		},
		{
			name: "ipv6 spoofed in from host",
			addr: "203.0.113.5",
			host: "[2001:db8::1]",
			masks: []string{
				"[2001:db8::1]",
			},
			exp: false,
		},
		{
			name: "ipv6 bracketed",
			addr: "2001:db8::1",
			host: "sip.example.com",
			masks: []string{
				"[2001:db8::1]",
			},
			exp: true,
		},
		{
			name: "ipv6 bracketed range",
			addr: "2001:db8::1",
			masks: []string{
				"[2001:db8::]/32",
			},
			exp: true,
		},
		{
			name: "ip matches source, from host differs",
			addr: "192.168.0.10",
			host: "sip.example.com",
			masks: []string{
				"192.168.0.10",
			},
			exp: true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := matchAddrMasks(c.addr, c.host, c.masks)
			require.Equal(t, c.exp, got)
		})
	}
}

func TestMatchMasksStrict(t *testing.T) {
	cases := []struct {
		name  string
		addr  string
		masks []string
		exp   bool
	}{
		{name: "no masks", addr: "192.168.0.10", masks: nil, exp: true},
		{name: "empty masks", addr: "192.168.0.10", masks: []string{}, exp: true},
		{name: "no masks, invalid source", addr: "", masks: nil, exp: true},
		{name: "single ip", addr: "192.168.0.10", masks: []string{"192.168.0.10"}, exp: true},
		{name: "wrong ip", addr: "192.168.0.10", masks: []string{"192.168.0.11"}, exp: false},
		{name: "ip mask", addr: "192.168.0.10", masks: []string{"192.168.0.0/24"}, exp: true},
		{name: "unmasked cidr", addr: "192.168.0.10", masks: []string{"192.168.0.1/24"}, exp: true},
		{name: "wrong mask", addr: "192.168.0.10", masks: []string{"192.168.1.0/24"}, exp: false},
		{name: "ipv6", addr: "2001:db8::1", masks: []string{"2001:db8::1"}, exp: true},
		{name: "ipv6 mask", addr: "2001:db8::1", masks: []string{"2001:db8::/32"}, exp: true},
		{name: "ipv4 mapped source", addr: "::ffff:192.168.0.10", masks: []string{"192.168.0.0/24"}, exp: true},
		{name: "ipv4 source, ipv6 mask", addr: "192.168.0.10", masks: []string{"::/0"}, exp: false},
		{name: "invalid source", addr: "", masks: []string{"0.0.0.0/0"}, exp: false},
		{name: "unparseable source", addr: "sip.example.com", masks: []string{"0.0.0.0/0"}, exp: false},
		{name: "valid after invalid", addr: "192.168.0.10", masks: []string{"sip.example.com", "192.168.0.0/24"}, exp: true},

		// Entries that fail inbound trunk validation never match.
		{name: "hostname", addr: "192.168.0.10", masks: []string{"sip.example.com"}, exp: false},
		{name: "wildcard", addr: "192.168.0.10", masks: []string{"*"}, exp: false},
		{name: "wildcard domain", addr: "192.168.0.10", masks: []string{"*.example.com"}, exp: false},
		{name: "empty entry", addr: "192.168.0.10", masks: []string{""}, exp: false},
		{name: "comma separated", addr: "192.168.0.10", masks: []string{"192.168.0.10,192.168.0.11"}, exp: false},
		{name: "space separated", addr: "192.168.0.10", masks: []string{"192.168.0.10 192.168.0.11"}, exp: false},
		{name: "with port", addr: "192.168.0.10", masks: []string{"192.168.0.10:5060"}, exp: false},
		{name: "truncated ip", addr: "192.168.0.10", masks: []string{"192.168.0"}, exp: false},
		{name: "url", addr: "192.168.0.10", masks: []string{"sip://192.168.0.10"}, exp: false},
		{name: "ipv6 bracketed", addr: "2001:db8::1", masks: []string{"[2001:db8::1]"}, exp: false},
		{name: "ipv6 bracketed range", addr: "2001:db8::1", masks: []string{"[2001:db8::]/32"}, exp: false},
		{name: "ipv6 zone", addr: "fe80::1", masks: []string{"fe80::1%eth0"}, exp: false},
		{name: "ipv4 mapped entry", addr: "192.168.0.10", masks: []string{"::ffff:192.168.0.10"}, exp: false},
		{name: "ipv4 mapped entry range", addr: "::ffff:192.168.0.10", masks: []string{"::ffff:192.168.0.0/120"}, exp: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := matchAddrMasksStrict(c.addr, c.masks)
			require.Equal(t, c.exp, got)
		})
	}
}

func TestMatchTrunkStrictAddresses(t *testing.T) {
	call := &rpc.SIPCall{
		SourceIp: "203.0.113.5",
		From:     &livekit.SIPUri{User: sipNumber1, Host: "sip.example.com"},
		To:       &livekit.SIPUri{User: sipNumber2},
	}
	for _, c := range []struct {
		name    string
		allowed []string
		exp     bool
	}{
		{name: "no list", allowed: nil, exp: true},
		{name: "source ip", allowed: []string{"203.0.113.5"}, exp: true},
		{name: "source range", allowed: []string{"203.0.113.0/24"}, exp: true},
		{name: "other ip", allowed: []string{"198.51.100.1"}, exp: false},
		{name: "from host", allowed: []string{"sip.example.com"}, exp: false},
		{name: "only invalid entries", allowed: []string{"*", "*.example.com"}, exp: false},
		{name: "ip with port", allowed: []string{"203.0.113.5:5060"}, exp: false},
	} {
		t.Run(c.name, func(t *testing.T) {
			trunk := &livekit.SIPInboundTrunkInfo{SipTrunkId: "aaa", Numbers: []string{sipNumber2}, AllowedAddresses: c.allowed}

			var filtered []TrunkFilteredReason
			got, err := MatchTrunkIter(iters.Slice([]*livekit.SIPInboundTrunkInfo{trunk}), call,
				WithStrictAddressMatching(),
				WithTrunkFiltered(func(_ *livekit.SIPInboundTrunkInfo, reason TrunkFilteredReason) bool {
					filtered = append(filtered, reason)
					return false
				}),
			)
			require.NoError(t, err)
			require.Equal(t, c.exp, got != nil)
			if c.exp {
				require.Empty(t, filtered)
			} else {
				require.Equal(t, []TrunkFilteredReason{TrunkFilteredSourceAddressDisallowed}, filtered)
			}
		})
	}
}

func TestMatchTrunkDetailed(t *testing.T) {
	for _, c := range []struct {
		name            string
		trunks          []*livekit.SIPInboundTrunkInfo
		expMatchType    TrunkMatchType
		expTrunkID      string
		expDefaultCount int
		expErr          bool
		from            string
		to              string
		src             string
		host            string
	}{
		{
			name:         "empty",
			trunks:       nil,
			expMatchType: TrunkMatchEmpty,
			expTrunkID:   "",
			expErr:       false,
		},
		{
			name: "one wildcard",
			trunks: []*livekit.SIPInboundTrunkInfo{
				{SipTrunkId: "aaa"},
			},
			expMatchType:    TrunkMatchDefault,
			expTrunkID:      "aaa",
			expDefaultCount: 1,
			expErr:          false,
		},
		{
			name: "specific match",
			trunks: []*livekit.SIPInboundTrunkInfo{
				{SipTrunkId: "aaa", Numbers: []string{sipNumber2}},
			},
			expMatchType:    TrunkMatchSpecific,
			expTrunkID:      "aaa",
			expDefaultCount: 0,
			expErr:          false,
		},
		{
			name: "no match with trunks",
			trunks: []*livekit.SIPInboundTrunkInfo{
				{SipTrunkId: "aaa", Numbers: []string{sipNumber3}},
			},
			expMatchType:    TrunkMatchNone,
			expTrunkID:      "",
			expDefaultCount: 0,
			expErr:          false,
		},
		{
			name: "multiple defaults",
			trunks: []*livekit.SIPInboundTrunkInfo{
				{SipTrunkId: "aaa"},
				{SipTrunkId: "bbb"},
			},
			expMatchType:    TrunkMatchDefault,
			expTrunkID:      "aaa",
			expDefaultCount: 2,
			expErr:          true,
		},
		{
			name: "specific over default",
			trunks: []*livekit.SIPInboundTrunkInfo{
				{SipTrunkId: "aaa"},
				{SipTrunkId: "bbb", Numbers: []string{sipNumber2}},
			},
			expMatchType:    TrunkMatchSpecific,
			expTrunkID:      "bbb",
			expDefaultCount: 1,
			expErr:          false,
		},
		{
			name: "multiple specific",
			trunks: []*livekit.SIPInboundTrunkInfo{
				{SipTrunkId: "aaa", Numbers: []string{sipNumber2}},
				{SipTrunkId: "bbb", Numbers: []string{sipNumber2}},
			},
			expMatchType:    TrunkMatchSpecific,
			expTrunkID:      "aaa",
			expDefaultCount: 0,
			expErr:          true,
		},
	} {
		c := c
		t.Run(c.name, func(t *testing.T) {
			from, to, src, host := c.from, c.to, c.src, c.host
			if from == "" {
				from = sipNumber1
			}
			if to == "" {
				to = sipNumber2
			}
			if src == "" {
				src = "1.1.1.1"
			}
			if host == "" {
				host = "sip.example.com"
			}
			call := &rpc.SIPCall{
				SipCallId: "test-call-id",
				SourceIp:  src,
				From: &livekit.SIPUri{
					User: from,
					Host: host,
				},
				To: &livekit.SIPUri{
					User: to,
				},
			}
			call.Address = call.To

			var conflicts []string
			result, err := MatchTrunkDetailed(iters.Slice(c.trunks), call, WithTrunkConflict(func(t1, t2 *livekit.SIPInboundTrunkInfo, reason TrunkConflictReason) {
				conflicts = append(conflicts, fmt.Sprintf("%v: %v vs %v", reason, t1.SipTrunkId, t2.SipTrunkId))
			}))

			if c.expErr {
				require.Error(t, err)
				require.NotEmpty(t, conflicts, "expected conflicts but got none")
			} else {
				require.NoError(t, err)
				require.Empty(t, conflicts, "unexpected conflicts: %v", conflicts)

				if c.expTrunkID == "" {
					require.Nil(t, result.Trunk)
				} else {
					require.NotNil(t, result.Trunk)
					require.Equal(t, c.expTrunkID, result.Trunk.SipTrunkId)
				}

				require.Equal(t, c.expMatchType, result.MatchType)
				require.Equal(t, c.expDefaultCount, result.DefaultTrunkCount)
			}
		})
	}
}

func TestEvaluateDispatchRuleAgentSplit(t *testing.T) {
	newReq := func() *rpc.EvaluateSIPDispatchRulesRequest {
		return &rpc.EvaluateSIPDispatchRulesRequest{
			SipCallId:     "call-id",
			CallingNumber: "+11112222",
			CallingHost:   "sip.example.com",
			CalledNumber:  "+3333",
		}
	}
	tr := &livekit.SIPInboundTrunkInfo{SipTrunkId: "trunk"}
	newSplit := func(weights map[string]uint32, order ...string) *livekit.SIPAgentSplit {
		split := &livekit.SIPAgentSplit{}
		for _, name := range order {
			split.Targets = append(split.Targets, &livekit.SIPAgentSplitTarget{
				Agent:  &livekit.RoomAgentDispatch{AgentName: name, Deployment: "dep-" + name, Metadata: "meta-" + name},
				Weight: weights[name],
			})
		}
		return split
	}

	t.Run("no split keeps room config", func(t *testing.T) {
		conf := &livekit.RoomConfiguration{
			Agents: []*livekit.RoomAgentDispatch{{AgentName: "a"}, {AgentName: "b"}},
		}
		d := &livekit.SIPDispatchRuleInfo{
			SipDispatchRuleId: "rule",
			Rule:              newDirectDispatch("room", ""),
			RoomConfig:        conf,
		}
		res, err := EvaluateDispatchRule("p_123", tr, d, newReq())
		require.NoError(t, err)
		prototest.Equals(t, conf, res.RoomConfig)
	})

	t.Run("one agent for each call", func(t *testing.T) {
		d := &livekit.SIPDispatchRuleInfo{
			SipDispatchRuleId: "rule",
			Rule:              newDirectDispatch("room", ""),
			RoomConfig:        &livekit.RoomConfiguration{EmptyTimeout: 30},
			AgentSplit:        newSplit(map[string]uint32{"a": 90, "b": 10}, "a", "b"),
		}
		// EvaluateDispatchRule upgrades the rule in place. Upgrade first, so that
		// the check below only finds changes from the split.
		d.Upgrade()
		orig := proto.CloneOf(d)

		const calls = 20000
		counts := make(map[string]int)
		for range calls {
			res, err := EvaluateDispatchRule("p_123", tr, d, newReq())
			require.NoError(t, err)
			require.Len(t, res.RoomConfig.Agents, 1)
			agent := res.RoomConfig.Agents[0]
			// The other fields of the target and of the room config stay as they are.
			require.Equal(t, "dep-"+agent.AgentName, agent.Deployment)
			require.Equal(t, "meta-"+agent.AgentName, agent.Metadata)
			require.EqualValues(t, 30, res.RoomConfig.EmptyTimeout)
			counts[agent.AgentName]++
		}
		// Expected 10% for b. The limits are more than 10 standard deviations away.
		require.InDelta(t, calls/10, counts["b"], calls/40)
		require.Equal(t, calls, counts["a"]+counts["b"])
		// The rule itself must not change.
		prototest.Equals(t, orig, d)
	})

	t.Run("split without room config", func(t *testing.T) {
		d := &livekit.SIPDispatchRuleInfo{
			SipDispatchRuleId: "rule",
			Rule:              newDirectDispatch("room", ""),
			AgentSplit:        newSplit(map[string]uint32{"a": 1}, "a"),
		}
		res, err := EvaluateDispatchRule("p_123", tr, d, newReq())
		require.NoError(t, err)
		require.Len(t, res.RoomConfig.GetAgents(), 1)
		require.Equal(t, "a", res.RoomConfig.Agents[0].AgentName)
		require.Nil(t, d.RoomConfig)
	})

	t.Run("zero total weight is ignored", func(t *testing.T) {
		conf := &livekit.RoomConfiguration{Agents: []*livekit.RoomAgentDispatch{{AgentName: "x"}}}
		d := &livekit.SIPDispatchRuleInfo{
			SipDispatchRuleId: "rule",
			Rule:              newDirectDispatch("room", ""),
			RoomConfig:        conf,
			AgentSplit:        newSplit(map[string]uint32{"a": 0}, "a"),
		}
		res, err := EvaluateDispatchRule("p_123", tr, d, newReq())
		require.NoError(t, err)
		prototest.Equals(t, conf, res.RoomConfig)
	})
}

func TestEvaluateDispatchRuleLongNumber(t *testing.T) {
	// Some carriers put long data in the user part of the From URI.
	long := "+15551234567&&" + strings.Repeat("a1b2c3d4", 30)
	tr := &livekit.SIPInboundTrunkInfo{SipTrunkId: "trunk"}
	eval := func(t *testing.T, rule *livekit.SIPDispatchRule, from, to string, opts ...EvaluateDispatchRuleOpt) string {
		t.Helper()
		res, err := EvaluateDispatchRule("p_123", tr, &livekit.SIPDispatchRuleInfo{SipDispatchRuleId: "rule", Rule: rule}, &rpc.EvaluateSIPDispatchRulesRequest{
			SipCallId:     "call-id",
			CallingNumber: from,
			CallingHost:   "sip.example.com",
			CalledNumber:  to,
		}, opts...)
		require.NoError(t, err)
		require.Equal(t, rpc.SIPDispatchResult_ACCEPT, res.Result)
		return res.RoomName
	}
	individual := func(pref string, noRandom bool) *livekit.SIPDispatchRule {
		return &livekit.SIPDispatchRule{Rule: &livekit.SIPDispatchRule_DispatchRuleIndividual{
			DispatchRuleIndividual: &livekit.SIPDispatchRuleIndividual{RoomPrefix: pref, NoRandomness: noRandom},
		}}
	}
	callee := func(pref string, random bool) *livekit.SIPDispatchRule {
		return &livekit.SIPDispatchRule{Rule: &livekit.SIPDispatchRule_DispatchRuleCallee{
			DispatchRuleCallee: &livekit.SIPDispatchRuleCallee{RoomPrefix: pref, Randomize: random},
		}}
	}

	t.Run("short number is not changed", func(t *testing.T) {
		require.Equal(t, "pref_+15551234567", eval(t, individual("pref", true), "+15551234567", "+3333"))
		require.Equal(t, "pref_+3333", eval(t, callee("pref", false), "+15551234567", "+3333"))
	})
	t.Run("individual", func(t *testing.T) {
		room := eval(t, individual("pref", false), long, "+3333")
		require.LessOrEqual(t, len(room), DefaultMaxRoomNameLength)
		require.True(t, strings.HasPrefix(room, "pref_+15551234567&&"), room)
	})
	t.Run("individual without randomness", func(t *testing.T) {
		room := eval(t, individual("pref", true), long, "+3333")
		require.Len(t, room, DefaultMaxRoomNameLength)
		// The same caller gets the same room, and a different caller a different one.
		require.Equal(t, room, eval(t, individual("pref", true), long, "+3333"))
		require.NotEqual(t, room, eval(t, individual("pref", true), long+"x", "+3333"))
	})
	t.Run("callee", func(t *testing.T) {
		room := eval(t, callee("pref", true), "+15551234567", long)
		require.LessOrEqual(t, len(room), DefaultMaxRoomNameLength)
		require.True(t, strings.HasPrefix(room, "pref_+15551234567&&"), room)
	})
	t.Run("custom limit", func(t *testing.T) {
		room := eval(t, individual("pref", true), long, "+3333", WithMaxRoomNameLength(64))
		require.Len(t, room, 64)
		require.True(t, strings.HasPrefix(room, "pref_+15551234567&&"), room)
	})
	t.Run("no limit", func(t *testing.T) {
		require.Equal(t, "pref_"+long, eval(t, individual("pref", true), long, "+3333", WithMaxRoomNameLength(0)))
	})
	t.Run("multi-byte characters", func(t *testing.T) {
		room := eval(t, individual("", true), strings.Repeat("é", 200), "+3333")
		require.LessOrEqual(t, len(room), DefaultMaxRoomNameLength)
		require.True(t, utf8.ValidString(room))
	})
}

func TestEvaluateDispatchRuleLongCallerParticipant(t *testing.T) {
	// Some carriers put long data in the user part of the From URI.
	long := "+15551234567&&" + strings.Repeat("a1b2c3d4", 40)
	tr := &livekit.SIPInboundTrunkInfo{SipTrunkId: "trunk"}
	rule := &livekit.SIPDispatchRuleInfo{SipDispatchRuleId: "rule", Rule: &livekit.SIPDispatchRule{
		Rule: &livekit.SIPDispatchRule_DispatchRuleIndividual{DispatchRuleIndividual: &livekit.SIPDispatchRuleIndividual{RoomPrefix: "pref"}},
	}}
	eval := func(t *testing.T, from string, opts ...EvaluateDispatchRuleOpt) *rpc.EvaluateSIPDispatchRulesResponse {
		t.Helper()
		res, err := EvaluateDispatchRule("p_123", tr, rule, &rpc.EvaluateSIPDispatchRulesRequest{
			SipCallId:     "call-id",
			CallingNumber: from,
			CallingHost:   "sip.example.com",
			CalledNumber:  "+3333",
		}, opts...)
		require.NoError(t, err)
		require.Equal(t, rpc.SIPDispatchResult_ACCEPT, res.Result)
		return res
	}

	t.Run("short number is not changed", func(t *testing.T) {
		res := eval(t, "+15551234567")
		require.Equal(t, "sip_+15551234567", res.ParticipantIdentity)
		require.Equal(t, "Phone +15551234567", res.ParticipantName)
	})
	t.Run("long number", func(t *testing.T) {
		res := eval(t, long)
		require.Len(t, res.ParticipantIdentity, DefaultMaxParticipantIdentityLength)
		require.Len(t, res.ParticipantName, DefaultMaxParticipantNameLength)
		require.True(t, strings.HasPrefix(res.ParticipantIdentity, "sip_+15551234567&&"), res.ParticipantIdentity)
		require.True(t, strings.HasPrefix(res.ParticipantName, "Phone +15551234567&&"), res.ParticipantName)
		// A different caller gets a different identity.
		require.NotEqual(t, res.ParticipantIdentity, eval(t, long+"x").ParticipantIdentity)
	})
	t.Run("custom limits", func(t *testing.T) {
		res := eval(t, long, WithMaxParticipantIdentityLength(64), WithMaxParticipantNameLength(48))
		require.Len(t, res.ParticipantIdentity, 64)
		require.Len(t, res.ParticipantName, 48)
	})
	t.Run("no limits", func(t *testing.T) {
		res := eval(t, long, WithMaxParticipantIdentityLength(0), WithMaxParticipantNameLength(0))
		require.Equal(t, "sip_"+long, res.ParticipantIdentity)
		require.Equal(t, "Phone "+long, res.ParticipantName)
	})
}

func TestSIPMatchDispatchRuleNormalizedNumbers(t *testing.T) {
	trunk := &livekit.SIPInboundTrunkInfo{SipTrunkId: sipTrunkID1}
	cases := []struct {
		name    string
		rule    *livekit.SIPDispatchRuleInfo
		calling string
		called  string
		match   bool
	}{
		{
			name:    "numbers e164, called without plus",
			rule:    &livekit.SIPDispatchRuleInfo{TrunkIds: []string{sipTrunkID1}, Numbers: []string{"+12165004656"}},
			calling: "+15550001111",
			called:  "12165004656",
			match:   true,
		},
		{
			name:    "numbers without plus, called e164",
			rule:    &livekit.SIPDispatchRuleInfo{TrunkIds: []string{sipTrunkID1}, Numbers: []string{"12165004656"}},
			calling: "+15550001111",
			called:  "+12165004656",
			match:   true,
		},
		{
			name:    "inbound numbers e164, calling without plus",
			rule:    &livekit.SIPDispatchRuleInfo{TrunkIds: []string{sipTrunkID1}, InboundNumbers: []string{"+15550001111"}},
			calling: "15550001111",
			called:  "+12165004656",
			match:   true,
		},
		{
			name:    "different number",
			rule:    &livekit.SIPDispatchRuleInfo{TrunkIds: []string{sipTrunkID1}, Numbers: []string{"+12165004657"}},
			calling: "+15550001111",
			called:  "12165004656",
			match:   false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.rule.SipDispatchRuleId = "rule"
			c.rule.Rule = newDirectDispatch("room", "")
			req := &rpc.EvaluateSIPDispatchRulesRequest{CallingNumber: c.calling, CalledNumber: c.called}
			got, err := MatchDispatchRuleIter(trunk, iters.Slice([]*livekit.SIPDispatchRuleInfo{c.rule}), req)
			if !c.match {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.rule, got)
		})
	}
}
