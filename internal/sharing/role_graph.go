// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Copy only after resolution has bounded the graph and rejected duplicates.
func (h roleInventory) detached() roleInventory {
	h.principals = slices.Clone(h.principals)
	h.roles = slices.Clone(h.roles)
	h.links = slices.Clone(h.links)
	return h
}

// A fresh recovery run has no durable role graph. Pin the first validated
// projection for this account only. A workflow with reviewed assignments
// already has a detached graph and must match it at every checkpoint.
func (expected *roleInventory) pinGraph(h roleInventory) bool {
	if !expected.complete {
		*expected = h.detached()
	}
	return expected.sameGraph(h)
}

func (expected roleInventory) retainGraph(h roleInventory, checks *recoveryChecks) bool {
	if !expected.sameGraph(h) {
		return false
	}
	checks.retain(func() bool { return expected.sameGraph(h) })
	return true
}

// Each read independently validates its service epoch. Rotation can
// advance that epoch without changing the reviewed authorization graph.
func (h roleInventory) sameGraph(other roleInventory) bool {
	return h.complete && other.complete && h.revision == other.revision && h.membership == other.membership &&
		sameInventoryRows(h.principals, other.principals) &&
		sameInventoryRows(h.roles, other.roles) && sameInventoryRows(h.links, other.links)
}
