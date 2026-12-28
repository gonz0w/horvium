// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "strings"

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

// Under owner.mu, include provisional opens as well as published operators.
// Ordinary groups can be shared. Only a peer's dedicated group is exclusive.
func (c *operationClaim) availableLocked(groups *reviewedGroups) bool {
	for peer := range c.owner.held {
		if peer != c && groups.includes(peer.scope.intent.group) {
			return false
		}
	}
	return true
}

func (c *operationClaim) groupsAvailable(groups reviewedGroups) bool {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	return c.availableLocked(&groups)
}

// Check and reserve in one critical section. Never hold the table lock
// across journal callbacks. A failed publication disables the workflow,
// leaving both sets in place until independent recovery.
func (c *operationClaim) stageGroups(groups reviewedGroups) bool {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	if !c.availableLocked(&groups) {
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
