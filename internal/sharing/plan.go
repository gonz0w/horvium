// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Select the exact existing principal, dedicated group and enrolled dataset.
type permissionIntent struct {
	user   account
	group  groupRef
	target enrollment
}

// A preview carries the observed generation on both sides. Only a later
// observation can supply the actual generation of a changed ACL.
type permissionPlan struct {
	intent          permissionIntent
	before, desired rootACL
	scope           permissionScope
}

// A projection must never serve as an observed grant.
type permissionScope grantReview

func (intent permissionIntent) matches(e grantEvidence) bool {
	g := e.binding.group
	return e.target.stage == preparing && intent.target == e.target.selected &&
		intent.user == e.binding.user && intent.group == (groupRef{g.group, g.gid, g.groupGeneration})
}

func planPermissions(intent permissionIntent, e grantEvidence) (permissionPlan, bool) {
	plan, failed := assessPlan(intent, e)
	return plan, failed == ""
}

func assessPlan(intent permissionIntent, e grantEvidence) (permissionPlan, readinessCheck) {
	if !intent.matches(e) {
		return permissionPlan{}, checkPreparation
	}

	// Project only the group rights on a private copy. Leave ownership,
	// profile, other access and every identity check to the strict reviewer.
	before := e.binding.acl
	a := &e.binding.acl
	a.root, a.childDirs, a.childFiles = dirRights, dirRights, fileRights
	if before != *a && (before.root != 0 || before.childDirs != 0 ||
		before.childFiles != 0 || before.generation == ^uint64(0)) {
		return permissionPlan{}, checkPreparation
	}
	projected, failed := assessGrant(e)
	if failed != "" {
		return permissionPlan{}, failed
	}
	return permissionPlan{intent, before, *a, permissionScope(projected)}, ""
}

func (p permissionPlan) changes() bool { return p.before != p.desired }

// Recompute the entire preview before any future application.
func (p permissionPlan) current(e grantEvidence) bool {
	fresh, ok := planPermissions(p.intent, e)
	return ok && fresh == p
}

// Require the real observed rights without projection. Compare the entire
// reviewed scope, allowing only the ACL revision to advance on a change.
func (p permissionPlan) confirmed(e grantEvidence) bool {
	if !p.intent.matches(e) {
		return false
	}
	observed, ok := reviewGrant(e)
	return ok && p.matchesObserved(observed)
}

func (p permissionPlan) matchesObserved(observed grantReview) bool {
	if p.changes() {
		locked := p.desired
		locked.root, locked.childDirs, locked.childFiles = 0, 0, 0
		if p.before != locked || observed.binding.acl.generation <= p.before.generation {
			return false
		}
		observed.binding.acl.generation = p.before.generation
	}
	return observed.binding.acl == p.desired && permissionScope(observed) == p.scope
}
