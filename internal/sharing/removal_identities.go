// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// The provider supplies these together for the final removal scope.
// Only the selected SMB mapping and its active credential may change.
type removalIdentities struct {
	nonmemberIDs     identifierInventory
	members          membershipInventory
	ids              identifierInventory
	roles            roleInventory
	finalDisposition mappingDisposition
}

// Preserve independent, bounded copies across callbacks. Recovery must
// obtain the original inventories separately from the fresh observations.
type identityPins struct {
	retirementBindings
	denial  roleInventory
	roles   roleInventory
	members membershipInventory
	groups  []groupRef
}

func (p *identityPins) pin(g grantReview, m membershipInventory, h smbInventory) bool {
	b := g.binding
	primary, groups, ok := m.project(b.user, groupRef{b.group.group, b.group.gid, b.group.groupGeneration})
	if !ok || m.revision != b.group.userGroupsGeneration || primary != b.group.primaryGID ||
		assignmentDigest(primary, groups) != g.groupDigest || !slices.Equal(groups, g.groups[:len(groups)]) ||
		!h.matches(m, b.secretBinding, g.epoch) {
		return false
	}
	if p.groups != nil {
		return p.sameMembers(m) && p.matches(h, b.secretBinding)
	}
	members, ok := m.snapshot()
	if !ok {
		return false
	}
	p.groups = groups
	p.members = members
	p.mappings = slices.Clone(h.mappings)
	p.active = slices.Clone(h.active)
	return true
}

// Original controls remain borrowed through admission. Compare them to
// the validated copies even when the fresh sample uses separate storage.
func (p *identityPins) sameControls(m membershipInventory, h smbInventory) bool {
	return p.sameMembers(m) && slices.Equal(h.mappings, p.mappings) && slices.Equal(h.active, p.active)
}

// The original projection has already rejected duplicate users, groups
// and edges. Consume each exactly once regardless of enumeration order.
func sameInventoryRows[T comparable](original, current []T) bool {
	if len(original) != len(current) {
		return false
	}
	pending := make(map[T]bool, len(original))
	for _, row := range original {
		pending[row] = true
	}
	for _, row := range current {
		if !pending[row] {
			return false
		}
		delete(pending, row)
	}
	return true
}

func (p *identityPins) sameMembers(m membershipInventory) bool {
	return p.members.sameRows(m)
}

// Call only after project has validated row counts, names and edges.
func (m membershipInventory) snapshot() (membershipInventory, bool) {
	for _, u := range m.users {
		if len(u.shell) > maxPublicLine {
			return membershipInventory{}, false
		}
	}
	m.users = slices.Clone(m.users)
	m.groups = slices.Clone(m.groups)
	m.supplementary = slices.Clone(m.supplementary)
	return m, true
}

func (original membershipInventory) sameRows(m membershipInventory) bool {
	// Bound incoming strings before using whole rows as map keys.
	if len(m.users) != len(original.users) || len(m.groups) != len(original.groups) {
		return false
	}
	for _, u := range m.users {
		if len(u.name) > maxNameBytes || len(u.shell) > maxPublicLine {
			return false
		}
	}
	for _, g := range m.groups {
		if len(g.name) > maxNameBytes {
			return false
		}
	}
	return m.complete && m.local && m.revision == original.revision &&
		sameInventoryRows(original.users, m.users) && sameInventoryRows(original.groups, m.groups) &&
		sameInventoryRows(original.supplementary, m.supplementary)
}

func (p *identityPins) preserved(x removalIdentities, scope sampleScope, g grantReview, n nonmemberControl) bool {
	if !p.sameMembers(x.members) || !p.checkStep(x.finalDisposition, grantRemoved, scope, g.binding.secretBinding) {
		return false
	}
	return p.sameAuthority(x.ids, x.roles, scope, g) && n.historyMatches(scope, p.members, x.ids, x.nonmemberIDs)
}

func (p *identityPins) sameAuthority(ids identifierInventory, roles roleInventory, scope sampleScope, g grantReview) bool {
	history, ok := ids.review(g.binding.user, p.groups)
	if !ok || history != g.history {
		return false
	}
	source := localRoles{func() roleInventory { return roles }, scope.userGroupsGeneration, scope.epoch}
	privileges := source.privileges()
	return privileges.revision == g.privilegeRevision && privileges.excludesAdmin(g.binding.user, p.groups)
}
