// SPDX-License-Identifier: BSD-3-Clause
package sharing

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
		r.expected = h.detached()
	}
	r.live[r.count] = h
	r.count++
	if !r.valid() {
		return privilegeSnapshot{}
	}
	return p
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
	if e.baseline == nil || e.members == nil || e.mappings == nil || !p.pin(g, *e.members, e.mappings.live) ||
		e.initialRecords == nil || e.initialRecords.revision != g.sourceRevision || !p.directory.observe(g.sourceRevision, e.initialRecords.records) {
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
