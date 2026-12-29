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

// Retain the borrowed inventories without keeping public record text,
// lookup providers or client traces alive through catalog admission.
func (e grantEvidence) inventoryCheck(pins *identityPins, g grantReview) func() bool {
	members, mappings, target, baseline := e.members, e.mappings, e.inventory, e.baseline
	return func() bool {
		return baseline != nil && baseline.roles.valid() && pins.roles.sameGraph(baseline.roles.expected) &&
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
	for i := range v.continuity {
		x := v.continuity[i].identity
		members[i], mappings[i] = x.members, x.mappings.capture()
		grantee[i], denial[i] = x.roles, x.visitorRoles
	}
	return func() bool {
		for i, m := range members {
			if !pins.roles.sameGraph(grantee[i]) || !pins.denial.sameGraph(denial[i]) ||
				!pins.sameMembers(m) || !mappings[i].unchanged(m, g.binding.secretBinding, g.epoch) ||
				!pins.matches(mappings[i].live, g.binding.secretBinding) {
				return false
			}
		}
		return true
	}
}
