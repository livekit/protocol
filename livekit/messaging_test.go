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

package livekit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestListMessagingDispatchRuleFilter(t *testing.T) {
	all := &MessagingDispatchRule{MessagingDispatchRuleId: "MDR_all"}
	trunkA := &MessagingDispatchRule{MessagingDispatchRuleId: "MDR_trunkA", MessagingTrunkIds: []string{"MT_a"}}
	trunkB := &MessagingDispatchRule{MessagingDispatchRuleId: "MDR_trunkB", MessagingTrunkIds: []string{"MT_b"}}
	num1 := &MessagingDispatchRule{MessagingDispatchRuleId: "MDR_num1", Numbers: []string{"+15550000001"}}
	trunkANum2 := &MessagingDispatchRule{
		MessagingDispatchRuleId: "MDR_trunkANum2",
		MessagingTrunkIds:       []string{"MT_a"},
		Numbers:                 []string{"+15550000002"},
	}
	rules := []*MessagingDispatchRule{all, trunkA, trunkB, num1, trunkANum2}

	cases := []struct {
		name string
		req  *ListMessagingDispatchRuleRequest
		exp  []*MessagingDispatchRule
	}{
		{
			name: "no filters",
			req:  &ListMessagingDispatchRuleRequest{},
			exp:  rules,
		},
		{
			name: "ids keep the request order and leave nil for a missing rule",
			req: &ListMessagingDispatchRuleRequest{
				MessagingDispatchRuleIds: []string{"MDR_num1", "MDR_missing", "MDR_all"},
			},
			exp: []*MessagingDispatchRule{num1, nil, all},
		},
		{
			name: "trunk",
			req:  &ListMessagingDispatchRuleRequest{MessagingTrunkIds: []string{"MT_a"}},
			exp:  []*MessagingDispatchRule{all, trunkA, num1, trunkANum2},
		},
		{
			name: "number",
			req:  &ListMessagingDispatchRuleRequest{Numbers: []string{"+15550000001"}},
			exp:  []*MessagingDispatchRule{all, trunkA, trunkB, num1},
		},
		{
			name: "trunk and number",
			req: &ListMessagingDispatchRuleRequest{
				MessagingTrunkIds: []string{"MT_a"},
				Numbers:           []string{"+15550000002"},
			},
			exp: []*MessagingDispatchRule{all, trunkA, trunkANum2},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.exp, c.req.FilterSlice(rules))
		})
	}
}
