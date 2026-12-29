// SPDX-License-Identifier: BSD-3-Clause
package sharing

// A pending local preview stores only detached values. Borrowed rows
// belong to one preview or one application, never to a later call.
type preparationChecks struct {
	identities identityPins
	borrowed   recoveryChecks
}

func (p *preparationChecks) observe(plan permissionPlan, e grantEvidence) bool {
	// Direct planner providers can supply a reviewed projection only.
	// Local observations always include both inventories. Never switch
	// a pinned local review to a projection during application.
	if e.members == nil {
		return e.baseline == nil && e.mappings == nil && p.identities.groups == nil
	}
	g := grantReview(plan.scope)
	if !p.identities.pinGrant(g, e) {
		return false
	}
	p.borrowed.retain(g.activeCheck(e.lifecycle))
	p.borrowed.retain(e.inventoryCheck(&p.identities, g))
	return p.borrowed.valid()
}

func (w *permissionWorkflow) clearPreview() {
	w.pending = permissionReview{}
	w.pendingIdentities = identityPins{}
}
