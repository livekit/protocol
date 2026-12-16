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
	trunkA := &MessagingDispatchRule{MessagingDispatchRuleId: "MDR_trunkA", MessagingTrunkIds: []string{"MT_a"}}
	trunkB := &MessagingDispatchRule{MessagingDispatchRuleId: "MDR_trunkB", MessagingTrunkIds: []string{"MT_b"}}
	trunkCD := &MessagingDispatchRule{MessagingDispatchRuleId: "MDR_trunkCD", MessagingTrunkIds: []string{"MT_c", "MT_d"}}
	rules := []*MessagingDispatchRule{trunkA, trunkB, trunkCD}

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
				MessagingDispatchRuleIds: []string{"MDR_trunkB", "MDR_missing", "MDR_trunkA"},
			},
			exp: []*MessagingDispatchRule{trunkB, nil, trunkA},
		},
		{
			name: "trunk",
			req:  &ListMessagingDispatchRuleRequest{MessagingTrunkIds: []string{"MT_d"}},
			exp:  []*MessagingDispatchRule{trunkCD},
		},
		{
			name: "several trunks",
			req:  &ListMessagingDispatchRuleRequest{MessagingTrunkIds: []string{"MT_a", "MT_c"}},
			exp:  []*MessagingDispatchRule{trunkA, trunkCD},
		},
		{
			name: "id and trunk",
			req: &ListMessagingDispatchRuleRequest{
				MessagingDispatchRuleIds: []string{"MDR_trunkA", "MDR_trunkB"},
				MessagingTrunkIds:        []string{"MT_b"},
			},
			exp: []*MessagingDispatchRule{trunkB},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.exp, c.req.FilterSlice(rules))
		})
	}
}
