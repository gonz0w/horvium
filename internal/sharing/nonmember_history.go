// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Keep bounded copies only for one observation. Object tokens are local
// to a source and observation and do not belong in the journal.
type identifierCheck struct {
	initial, live identifierInventory
}

func (h identifierInventory) capture() *identifierCheck {
	if len(h.assignments) > 2+maxGroups || len(h.files.rows) > maxReferences || len(h.acls.rows) > maxReferences || len(h.restorable.rows) > maxReferences {
		return nil
	}
	for _, a := range h.assignments {
		if len(a.name) > maxNameBytes {
			return nil
		}
	}
	c := &identifierCheck{initial: h, live: h}
	c.initial.assignments = slices.Clone(h.assignments)
	c.initial.files.rows = slices.Clone(h.files.rows)
	c.initial.acls.rows = slices.Clone(h.acls.rows)
	c.initial.restorable.rows = slices.Clone(h.restorable.rows)
	return c
}

// A callback can change borrowed rows after projection. Bound names
// again before using them as map keys, and allow enumeration reordering.
func (c *identifierCheck) unchanged() bool {
	if c == nil {
		return false
	}
	a, b := c.initial, c.live
	for _, row := range b.assignments {
		if len(row.name) > maxNameBytes {
			return false
		}
	}
	return sameInventoryRows(b.assignments, a.assignments) && sameInventoryRows(b.files.rows, a.files.rows) &&
		sameInventoryRows(b.acls.rows, a.acls.rows) && sameInventoryRows(b.restorable.rows, a.restorable.rows)
}

// Both inventories have passed projection at the same revision. Only
// overlapping groups must enumerate the same objects in each source.
func (h identifierInventory) agreesOnGroups(other identifierInventory) bool {
	shared := make(map[idKey]bool)
	for _, a := range h.assignments {
		if a.key.gid != 0 {
			shared[a.key] = false
		}
	}
	for _, a := range other.assignments {
		if _, ok := shared[a.key]; ok {
			shared[a.key] = true
		}
	}
	same := func(a, b referenceInventory) bool {
		pending := make(map[identifierReference]bool)
		for _, row := range a.rows {
			if shared[row.key] {
				pending[row] = true
			}
		}
		for _, row := range b.rows {
			if shared[row.key] {
				if !pending[row] {
					return false
				}
				delete(pending, row)
			}
		}
		return len(pending) == 0
	}
	return same(h.files, other.files) && same(h.acls, other.acls) && same(h.restorable, other.restorable)
}

// Membership and grantee history have already been validated. Rebuild the
// sorted group names from the independent membership inventory.
func (n nonmemberControl) historyMatches(scope sampleScope, m membershipInventory, a, b identifierInventory) bool {
	if n.count < 1 || n.count > maxGroups || n.history.revision != scope.history.revision {
		return false
	}
	groups := make([]groupRef, n.count)
	for _, g := range m.groups {
		if i, ok := slices.BinarySearch(n.groups[:n.count], g.gid); ok {
			groups[i] = g
		}
	}
	if assignmentDigest(n.primary, groups) != n.groupDigest {
		return false
	}
	got, ok := b.review(n.user, groups)
	return ok && got == n.history && a.agreesOnGroups(b)
}

// Recheck both views after the final authority and journal callbacks.
// Callers validate the live inventories before comparing the rows.
func (x removalIdentities) captureIdentifiers() func() bool {
	return captureIdentifiers(x.ids, x.nonmemberIDs)
}

func captureIdentifiers(ids, nonmemberIDs identifierInventory) func() bool {
	a, b := ids.capture(), nonmemberIDs.capture()
	return func() bool { return a.unchanged() && b.unchanged() }
}
