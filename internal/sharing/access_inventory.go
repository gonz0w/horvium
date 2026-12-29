// SPDX-License-Identifier: BSD-3-Clause
package sharing

// These copies live only as long as the local observation. The reviewed
// grant contains the selected groups and target digest, never other users.
type localInventoryBaseline struct {
	denial  roleInventory
	roles   grantRoleReads
	members membershipInventory
	target  [32]byte
}

// Only recovery needs to bridge the first populated observation and the
// independently supplied denial controls. Never store these rows in a preview.
type recoveryGrant struct {
	identityPins
	grantee, other *identifierCheck
	visitor        directoryEvidence
	records        publicRecords
}

func (p *recoveryGrant) observe(g grantReview, e grantEvidence, suspended bool, checks *recoveryChecks) bool {
	if !p.pinGrant(g, e) {
		return false
	}
	if suspended {
		return true
	}
	p.grantee, p.other = e.ids, e.nonmemberIDs
	p.visitor, p.records = e.nonmemberDirectory, e.initialRecords.records
	return p.retainDenial(e, checks)
}

func (p *recoveryGrant) denialMatches(n nonmemberControl, scope sampleScope) bool {
	return n.matches(scope, &p.members, p.active) && p.visitor.nonmember(scope, p.records, n) &&
		p.grantee.unchanged() && p.other.unchanged() &&
		n.historyMatches(scope, p.members, p.grantee.initial, p.other.initial)
}

// Retain the borrowed inventories without keeping public record text,
// lookup providers or client traces alive through catalog admission.
func (e grantEvidence) inventoryCheck(pins *identityPins, g grantReview) func() bool {
	members, mappings, target, baseline, ids := e.members, e.mappings, e.inventory, e.baseline, e.ids
	return func() bool {
		return baseline != nil && ids.unchanged() && baseline.roles.valid() && pins.roles.sameGraph(baseline.roles.expected) &&
			members != nil && pins.sameMembers(*members) &&
			mappings.unchanged(*members, g.binding.secretBinding, g.epoch) &&
			pins.matches(mappings.live, g.binding.secretBinding) &&
			target.revision == g.inventoryRevision && target.isolated(g.binding.acl) && target.digest() == g.inventoryDigest
	}
}

// Each checkpoint has already passed the full identity comparison.
// Its labels may differ from the ordinary run. Require the same accounts,
// assignments and active bindings before and after admission callbacks.
func (v *recoverySamples) identityCheck(pins *identityPins, g grantReview) func() bool {
	var members [len(v.continuity)]membershipInventory
	var mappings [len(v.continuity)]*mappingCheck
	var grantee, denial [len(v.continuity)]roleInventory
	var identifiers recoveryChecks
	// The trace already compared all five directories against the first.
	if !pins.directory.matches(g.sourceRevision, v.continuity[0].identity.records) {
		return func() bool { return false }
	}
	for i := range v.continuity {
		x := v.continuity[i].identity
		members[i], mappings[i] = x.members, x.mappings.capture()
		grantee[i], denial[i] = x.roles, x.visitorRoles
		identifiers.retain(captureIdentifiers(x.ids, x.visitorIDs))
	}
	return func() bool {
		for i, m := range members {
			if !pins.roles.sameGraph(grantee[i]) || !pins.denial.sameGraph(denial[i]) ||
				!pins.sameMembers(m) || !mappings[i].unchanged(m, g.binding.secretBinding, g.epoch) ||
				!pins.matches(mappings[i].live, g.binding.secretBinding) {
				return false
			}
		}
		return identifiers.valid()
	}
}
