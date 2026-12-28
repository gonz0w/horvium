// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Reopen every released installation in the pinned catalog. This is a
// separate request from inspection. No reconciliation or approval replay.
func (o *operationOwner) reopenReleased(c startupCatalog, sources []installationSource) (map[uint64]*localOperator, bool) {
	if len(sources) == 0 {
		return nil, false
	}
	opened := make(map[uint64]*localOperator)
	if !o.verifyCatalog(c, sources, catalogPass{reopened: opened}) {
		return nil, false
	}
	return opened, true
}

// The private admission table checked every pinned scope and journal together.
// Existing claims must still represent those exact resources. In particular,
// never discard an alternative held after ambiguous publication.
func (o *operationOwner) activeClaimsMatchLocked(ops []*localOperator) bool {
	for _, op := range ops {
		claim := op.guard.claim
		if _, released := o.released[claim.scope.installation]; released {
			continue
		}
		if o.held[claim] != op || claim.proposed != (reviewedResources{}) || claim.current != resourcesFor(op.local.journal.review.plan.scope) {
			return false
		}
	}
	return true
}
