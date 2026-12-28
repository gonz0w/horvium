// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Snapshot identities before any provider call. A stale pointer cannot
// select a replacement operator for the same installation.
func (o *operationOwner) releaseSelected(c startupCatalog, sources []installationSource, selected []*localOperator) bool {
	if len(selected) == 0 || len(selected) > len(c.pins) || len(selected) > maxOperators {
		return false
	}
	set := make(map[*localOperator]bool, len(selected))
	for _, op := range selected {
		if op == nil || set[op] {
			return false
		}
		set[op] = true
	}
	return o.verifyCatalog(c, sources, catalogPass{release: set})
}

// Called with the owner and active operators locked. Only inspect pointers
// obtained from the catalog, never an untrusted selection directly.
func (o *operationOwner) canReleaseLocked(ops []*localOperator, selected map[*localOperator]bool) bool {
	matched := 0
	for _, op := range ops {
		if !selected[op] {
			continue
		}
		c := op.guard.claim
		if !op.releaseEligible() || c.owner != o || o.held[c] != op || c.proposed != (reviewedResources{}) || c.current != resourcesFor(op.local.journal.review.plan.scope) {
			return false
		}
		matched++
	}
	return matched == len(selected)
}
