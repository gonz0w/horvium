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

// The independent denial account has its own projection. Validate each
// checkpoint's epoch and privilege exclusions before comparing its graph.
func (p *identityPins) pinDenial(h roleInventory) bool {
	if !p.denial.complete {
		p.denial = h.detached()
	}
	return p.denial.sameGraph(h)
}

// The initial populated grant is observed before access controls arrive.
// Its role graph must survive lookup and agree with the later denial checks.
// Preparation and empty grants do not need a denial account.
func (p *identityPins) localDenial(e grantEvidence, checks *recoveryChecks) bool {
	if e.baseline == nil || !e.baseline.denial.sameGraph(e.nonmemberRoles) {
		return false
	}
	if !p.denial.complete {
		p.denial = e.baseline.denial
	}
	return p.retainDenial(e.nonmemberRoles, checks)
}

func (p *identityPins) retainDenial(h roleInventory, checks *recoveryChecks) bool {
	if !p.denial.sameGraph(h) {
		return false
	}
	checks.retain(func() bool { return p.denial.sameGraph(h) })
	return true
}
