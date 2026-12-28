// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The journal and planner supply the same validated binding. Initial
// journals have neither membership nor a target until the first reservation.
type reviewedResources struct {
	groups reviewedGroups
	target aclLocation
}

func resourcesFor(s permissionScope) reviewedResources {
	return reviewedResources{s.groups, s.binding.acl.location}
}

// A root object number is scoped to its filesystem. Mount IDs and paths
// are shared across the catalog, even after a generation change.
func (l aclLocation) overlaps(other aclLocation) bool {
	return l.mount != 0 && other.mount != 0 && (l.mount == other.mount ||
		containsPath(l.canonicalPath, other.canonicalPath) ||
		containsPath(other.canonicalPath, l.canonicalPath))
}

func (c *operationClaim) conflictLocked(r *reviewedResources) readinessCheck {
	if failed := c.groupConflictLocked(&r.groups); failed != "" {
		return failed
	}
	for peer := range c.owner.held {
		if peer != c && (r.target.overlaps(peer.current.target) || r.target.overlaps(peer.proposed.target)) {
			return checkACLTarget
		}
	}
	return ""
}

func (c *operationClaim) resourceConflict(r reviewedResources) readinessCheck {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	return c.conflictLocked(&r)
}

// Stage the complete proposal without holding the table lock across journal
// callbacks. An ambiguous reply leaves both sets held for recovery.
func (c *operationClaim) stageResources(r reviewedResources) bool {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	if c.conflictLocked(&r) != "" {
		return false
	}
	c.proposed = r
	return true
}

func (c *operationClaim) commitResources() {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	c.current, c.proposed = c.proposed, reviewedResources{}
}

// Compare every eligible pair before redacting any row. A single ancestor
// can overlap several siblings that do not overlap one another.
func checkProspectiveTargets(rows []readinessSample) {
	conflict := make([]bool, len(rows))
	for i := range rows {
		if rows[i].report.failed != "" {
			continue
		}
		for j := range i {
			if rows[j].report.failed == "" && rows[i].grant.binding.acl.location.overlaps(rows[j].grant.binding.acl.location) {
				conflict[i], conflict[j] = true, true
			}
		}
	}
	for i, found := range conflict {
		if found {
			rows[i].report = readinessReport{phase: rows[i].report.phase, failed: checkACLTarget}
		}
	}
}
