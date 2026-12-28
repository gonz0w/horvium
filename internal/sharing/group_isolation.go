// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"unicode"
)

// The journal and planner supply sorted, zero-padded reviewed groups.
// A new generation cannot make an active dedicated name or GID reusable.
type reviewedGroups [maxGroups]groupRef

func (groups *reviewedGroups) includes(dedicated groupRef) bool {
	for _, g := range groups {
		if g.gid == 0 {
			break
		}
		if g.gid == dedicated.gid || strings.EqualFold(g.name, dedicated.name) {
			return true
		}
	}
	return false
}

// Journal names can extend beyond the public record alphabet. Use the
// least rune in each EqualFold cycle so every alias has the same key.
func groupNameKey(name string) string {
	return strings.Map(func(r rune) rune {
		for {
			next := unicode.SimpleFold(r)
			if next <= r {
				return next
			}
			r = next
		}
	}, name)
}

// Keep both keys ambiguous once conflicting observations arrive. A later
// matching observation must not clear the conflict for earlier participants.
type groupAssignments struct {
	byID   map[uint32]groupRef
	byName map[string]groupRef
}

func newGroupAssignments() groupAssignments {
	return groupAssignments{make(map[uint32]groupRef), make(map[string]groupRef)}
}

func (a groupAssignments) add(groups []groupRef) {
	for _, g := range groups {
		if g.gid == 0 {
			break
		}
		name := groupNameKey(g.name)
		if old, ok := a.byID[g.gid]; ok && old != g {
			a.byID[g.gid] = groupRef{}
		} else {
			a.byID[g.gid] = g
		}
		if old, ok := a.byName[name]; ok && old != g {
			a.byName[name] = groupRef{}
		} else {
			a.byName[name] = g
		}
	}
}

func (a groupAssignments) conflicts(groups []groupRef) bool {
	for _, g := range groups {
		if g.gid == 0 {
			break
		}
		if old, ok := a.byID[g.gid]; ok && old != g {
			return true
		}
		if old, ok := a.byName[groupNameKey(g.name)]; ok && old != g {
			return true
		}
	}
	return false
}

// Under owner.mu, include provisional opens and both sides of publication.
// Dedicated conflicts take precedence regardless of table iteration order.
func (c *operationClaim) groupConflictLocked(groups *reviewedGroups) readinessCheck {
	for peer := range c.owner.held {
		if peer != c && groups.includes(peer.scope.intent.group) {
			return checkDedicatedGroup
		}
	}
	a := newGroupAssignments()
	a.add(groups[:])
	if a.conflicts(groups[:]) {
		return checkSharedGroup
	}
	for peer := range c.owner.held {
		if peer != c && (a.conflicts(peer.groups[:]) || a.conflicts(peer.proposed[:])) {
			return checkSharedGroup
		}
	}
	return ""
}

func (c *operationClaim) groupConflict(groups reviewedGroups) readinessCheck {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	return c.groupConflictLocked(&groups)
}

// Check and reserve in one critical section. Never hold the table lock
// across journal callbacks. A failed publication disables the workflow,
// leaving both sets in place until independent recovery.
func (c *operationClaim) stageGroups(groups reviewedGroups) bool {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	if c.groupConflictLocked(&groups) != "" {
		return false
	}
	c.proposed = groups
	return true
}

func (c *operationClaim) commitGroups() {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	c.groups, c.proposed = c.proposed, reviewedGroups{}
}
