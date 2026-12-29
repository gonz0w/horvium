// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Both projections have independently passed bounded graph resolution.
// Match by subject before comparing generations, so a replacement does
// not turn a shared subject into two apparently private ones.
func (h roleInventory) agreesOnAuthority(other roleInventory) bool {
	if !h.complete || !other.complete || h.revision != other.revision || h.membership != other.membership || h.epoch != other.epoch {
		return false
	}
	principals := make(map[idKey]privilegeRow, len(h.principals))
	for _, p := range h.principals {
		principals[p.key] = p
	}
	sharedKeys := make(map[idKey]bool)
	for _, p := range other.principals {
		if expected, ok := principals[p.key]; ok {
			if expected != p {
				return false
			}
			sharedKeys[p.key] = true
		}
	}

	roles := make(map[uint64]roleDefinition, len(h.roles))
	for _, r := range h.roles {
		roles[r.ref.id] = r
	}
	sharedRoles := make(map[uint64]bool)
	for _, r := range other.roles {
		if expected, ok := roles[r.ref.id]; ok {
			if expected != r {
				return false
			}
			sharedRoles[r.ref.id] = true
		}
	}

	// Compare outgoing edges, including edges to a role missing from
	// the other projection. Private subjects may inherit a shared role.
	shared := func(link roleAssignment) bool {
		return sharedKeys[link.key] || sharedRoles[link.role]
	}
	pending := make(map[roleAssignment]bool)
	for _, link := range h.links {
		if shared(link) {
			pending[link] = true
		}
	}
	for _, link := range other.links {
		if shared(link) {
			if !pending[link] {
				return false
			}
			delete(pending, link)
		}
	}
	return len(pending) == 0
}

// A fresh recovery run pins the grantee graph first. Each account's
// epoch is checked against its sample even when a rotation advances it.
func (p *identityPins) pinDenial(h roleInventory) bool {
	return p.roles.agreesOnAuthority(h) && p.denial.pinGraph(h)
}
