// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Each workflow owns one comparison. Keep the first complete membership
// through successor activation, but check each grant's mapping snapshot
// against its own credential generation and service epoch.
type withdrawalPins struct {
	identityPins
	grants recoveryChecks
}

func (p *withdrawalPins) checkGrant(g grantReview, e grantEvidence) bool {
	if !p.pinGrant(g, e) || !p.localDenial(e, &p.grants) {
		return false
	}
	p.grants.retain(e.inventoryCheck(&p.identityPins, g))
	return p.grants.valid()
}

type withdrawalIdentity struct {
	stage               credentialPhase
	scope               sampleScope
	members             membershipInventory
	ids, visitorIDs     identifierInventory
	roles, visitorRoles roleInventory
}

func (x *withdrawalIdentity) matches(p *withdrawalPins, g grantReview, n nonmemberControl, scope sampleScope, stage credentialPhase) bool {
	return x.stage == stage && x.scope == scope && p.sameMembers(x.members) &&
		p.sameAuthority(x.ids, x.roles, scope, g) && n.unprivileged(scope, x.visitorRoles) && p.denial.sameGraph(x.visitorRoles) &&
		n.historyMatches(scope, x.members, x.ids, x.visitorIDs)
}
