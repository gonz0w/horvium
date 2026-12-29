// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Supplied together at one checkpoint. The first checkpoint pins the
// complete local inventories for the exercise. Each checkpoint must also
// independently match both reviewed accounts, including the successor
// credential when the established grant has already rotated.
type continuityIdentity struct {
	scope               sampleScope
	checkpoint          restrictedCheckpoint
	members             membershipInventory
	mappings            smbInventory
	records             publicRecords
	file, visitor       directoryEvidence
	roles, visitorRoles roleInventory
	ids, visitorIDs     identifierInventory
}

func (x *continuityIdentity) matches(p *identityPins, g grantReview, n nonmemberControl, scope sampleScope, step restrictedCheckpoint) bool {
	if x == nil || x.scope != scope || x.checkpoint != step || !p.pin(g, x.members, x.mappings) {
		return false
	}
	return n.matches(scope, &x.members, x.mappings.active) &&
		x.file.matches(scope, x.records, scope.subject, scope.credentialGeneration, scope.groupDigest, false) &&
		x.visitor.nonmember(scope, x.records, n) && p.directory.observe(scope.sourceRevision, x.records) &&
		p.sameAuthority(x.ids, x.roles, scope, g) && n.unprivileged(scope, x.visitorRoles) && p.pinDenial(x.visitorRoles) &&
		n.historyMatches(scope, x.members, x.ids, x.visitorIDs)
}
