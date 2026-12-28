// SPDX-License-Identifier: BSD-3-Clause
package sharing

// A zero row means no resource collision in these journal heads. It says
// nothing about current permissions, service health or restart authority.
type restoreConflicts struct {
	scope, dedicatedGroup, sharedGroup, target bool
}

func (o *operationOwner) restoreAssessment(c startupCatalog, sources []installationSource) (map[uint64]restoreConflicts, bool) {
	view := catalogInspection{conflicts: make(map[uint64]restoreConflicts)}
	if !o.inspectCatalog(c, sources, view) {
		return nil, false
	}
	return view.conflicts, true
}

// Assess the whole pinned set without inserting released claims into the
// live owner. Include even initial scopes in the dedicated group check.
// Unlike admission, retain every applicable category on both sides.
func assessRestoreClaims(pins []installationPin, ops []*localOperator, result map[uint64]restoreConflicts) {
	resources := make([]reviewedResources, len(ops))
	assignments := newGroupAssignments()
	for i, op := range ops {
		resources[i] = resourcesFor(op.local.journal.review.plan.scope)
		assignments.add(resources[i].groups[:])
	}
	for i, p := range pins {
		a := &resources[i]
		row := restoreConflicts{sharedGroup: assignments.conflicts(a.groups[:])}
		for j := range i {
			q := pins[j]
			b := &resources[j]
			other := result[q.scope.installation]
			if p.scope.conflicts(q.scope) {
				row.scope, other.scope = true, true
			}
			if a.groups.includes(q.scope.intent.group) || b.groups.includes(p.scope.intent.group) {
				row.dedicatedGroup, other.dedicatedGroup = true, true
			}
			if a.target.overlaps(b.target) {
				row.target, other.target = true, true
			}
			result[q.scope.installation] = other
		}
		result[p.scope.installation] = row
	}
}
