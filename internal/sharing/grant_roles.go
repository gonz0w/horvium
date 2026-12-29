// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// One local grant has exactly two role reads around the effective lookup.
// Only detached, validated rows may outlive that observation in a preview.
type grantRoleReads struct {
	expected roleInventory
	live     [2]roleInventory
	count    int
}

type grantRoleSource struct {
	localRoles
	reads *grantRoleReads
}

func (s grantRoleSource) privileges() privilegeSnapshot {
	r := s.reads
	// Check before the next provider can repair a changed first read.
	if s.read == nil || r.count == len(r.live) || !r.valid() {
		return privilegeSnapshot{}
	}
	h := s.read()
	p := h.resolve(s.membership, s.epoch)
	if !p.complete {
		return privilegeSnapshot{}
	}
	// Resolution bounded the graph and rejected duplicate nodes and edges.
	if r.count == 0 {
		r.expected = h
		r.expected.principals = slices.Clone(h.principals)
		r.expected.roles = slices.Clone(h.roles)
		r.expected.links = slices.Clone(h.links)
	}
	r.live[r.count] = h
	r.count++
	if !r.valid() {
		return privilegeSnapshot{}
	}
	return p
}

// Each read independently validates its service epoch. Rotation can
// advance that epoch without changing the reviewed authorization graph.
func (h roleInventory) sameGraph(other roleInventory) bool {
	return h.complete && other.complete && h.revision == other.revision && h.membership == other.membership &&
		sameInventoryRows(h.principals, other.principals) &&
		sameInventoryRows(h.roles, other.roles) && sameInventoryRows(h.links, other.links)
}

func (r *grantRoleReads) valid() bool {
	for _, h := range r.live[:r.count] {
		if !r.expected.sameGraph(h) {
			return false
		}
	}
	return true
}

func (p *identityPins) pinGrant(g grantReview, e grantEvidence) bool {
	if e.baseline == nil || e.members == nil || e.mappings == nil || !p.pin(g, *e.members, e.mappings.live) {
		return false
	}
	r := &e.baseline.roles
	if r.count != len(r.live) || !r.valid() {
		return false
	}
	if !p.roles.complete {
		p.roles = r.expected
	}
	return p.roles.sameGraph(r.expected)
}
