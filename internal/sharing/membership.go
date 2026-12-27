// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"cmp"
	"slices"
	"strings"
)

// Synthetic limits. A collector must establish locality and completeness
// independently, including identities missing from the public files.
const maxMembershipRows = 256

type membershipEdge struct{ uid, gid uint32 }

type membershipInventory struct {
	complete, local bool
	revision        uint64
	users           []resolvedUser
	groups          []groupRef
	supplementary   []membershipEdge
}

// Enumerate every primary and supplementary edge before accepting a sole
// member. Disabled users and users without SMB credentials still count.
func (m membershipInventory) project(user account, dedicated groupRef) (uint32, []groupRef, bool) {
	if !localID(user.uid) || !localID(dedicated.gid) || !m.complete || !m.local || m.revision == 0 || len(m.users) == 0 || len(m.users) > maxMembershipRows ||
		len(m.groups) == 0 || len(m.groups) > maxMembershipRows || len(m.supplementary) > len(m.users)*(maxGroups-1) {
		return 0, nil, false
	}
	// Unrelated system rows may use zero. Never admit them to the grant.
	groups := make(map[uint32]groupRef, len(m.groups))
	names := make(map[string]bool, len(m.groups))
	for _, g := range m.groups {
		if !publicName(g.name) || g.gid == ^uint32(0) || g.generation == 0 || groups[g.gid].generation != 0 || names[strings.ToLower(g.name)] {
			return 0, nil, false
		}
		groups[g.gid] = g
		names[strings.ToLower(g.name)] = true
	}
	if groups[dedicated.gid] != dedicated {
		return 0, nil, false
	}

	clear(names)
	counts := make(map[uint32]int, len(m.users))
	seen := make(map[membershipEdge]bool)
	var selected []groupRef
	add := func(edge membershipEdge) bool {
		g, ok := groups[edge.gid]
		if !ok || seen[edge] || counts[edge.uid] >= maxGroups || edge.gid == dedicated.gid && edge.uid != user.uid {
			return false
		}
		seen[edge] = true
		counts[edge.uid]++
		if edge.uid == user.uid {
			if !localID(edge.gid) {
				return false
			}
			selected = append(selected, g)
		}
		return true
	}
	var primary uint32
	for _, u := range m.users {
		if !publicName(u.name) || u.uid == ^uint32(0) || u.generation == 0 || counts[u.uid] != 0 || names[strings.ToLower(u.name)] ||
			!add(membershipEdge{u.uid, u.primary}) {
			return 0, nil, false
		}
		names[strings.ToLower(u.name)] = true
		if u.uid == user.uid {
			if u.name != user.name || u.generation != user.generation || !u.enabled || !u.fileOnly || u.shell != "/usr/sbin/nologin" {
				return 0, nil, false
			}
			primary = u.primary
		}
	}
	for _, edge := range m.supplementary {
		if counts[edge.uid] == 0 || !add(edge) {
			return 0, nil, false
		}
	}
	if !seen[membershipEdge{user.uid, dedicated.gid}] {
		return 0, nil, false
	}
	slices.SortFunc(selected, func(a, b groupRef) int { return cmp.Compare(a.gid, b.gid) })
	return primary, selected, true
}

// Rebuild after provider callbacks. Keep no unrelated accounts in a grant.
func (m membershipInventory) matches(s observation, groups []groupRef) bool {
	g := s.group
	primary, current, ok := m.project(s.user, groupRef{g.group, g.gid, g.groupGeneration})
	return ok && m.revision == g.userGroupsGeneration && primary == g.primaryGID && slices.Equal(current, groups)
}
