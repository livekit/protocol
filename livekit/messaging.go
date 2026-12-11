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

import "slices"

func (p *MessagingTrunk) ID() string {
	if p == nil {
		return ""
	}
	return p.MessagingTrunkId
}

func (p *ListMessagingTrunkRequest) Filter(info *MessagingTrunk) bool {
	if info == nil {
		return true // for FilterSlice to work correctly with missing IDs
	}
	if len(p.MessagingTrunkIds) != 0 && !slices.Contains(p.MessagingTrunkIds, info.MessagingTrunkId) {
		return false
	}
	return true
}

func (p *ListMessagingTrunkRequest) FilterSlice(arr []*MessagingTrunk) []*MessagingTrunk {
	arr = filterIDs(arr, p.MessagingTrunkIds, func(v *MessagingTrunk) string {
		return v.MessagingTrunkId
	})
	return filterSlice(arr, p.Filter)
}

func (p *MessagingDispatchRule) ID() string {
	if p == nil {
		return ""
	}
	return p.MessagingDispatchRuleId
}

func (p *ListMessagingDispatchRuleRequest) Filter(info *MessagingDispatchRule) bool {
	if info == nil {
		return true // for FilterSlice to work correctly with missing IDs
	}
	if len(p.MessagingDispatchRuleIds) != 0 && !slices.Contains(p.MessagingDispatchRuleIds, info.MessagingDispatchRuleId) {
		return false
	}
	// An empty list on the rule means the rule applies to every value.
	if len(p.MessagingTrunkIds) != 0 && len(info.MessagingTrunkIds) != 0 &&
		!slices.ContainsFunc(info.MessagingTrunkIds, func(id string) bool { return slices.Contains(p.MessagingTrunkIds, id) }) {
		return false
	}
	if len(p.Numbers) != 0 && len(info.Numbers) != 0 &&
		!slices.ContainsFunc(info.Numbers, func(n string) bool { return slices.Contains(p.Numbers, n) }) {
		return false
	}
	return true
}

func (p *ListMessagingDispatchRuleRequest) FilterSlice(arr []*MessagingDispatchRule) []*MessagingDispatchRule {
	arr = filterIDs(arr, p.MessagingDispatchRuleIds, func(v *MessagingDispatchRule) string {
		return v.MessagingDispatchRuleId
	})
	return filterSlice(arr, p.Filter)
}
