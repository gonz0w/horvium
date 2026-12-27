// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The provider must advance revision for every decision or assignment change.
// An explicit absence describes direct authority only. It cannot veto a grant.
type roleInventory struct {
	revision, membership uint64
	epoch                serviceEpoch
	complete             bool
	principals           []privilegeRow
	roles                []roleDefinition
	links                []roleAssignment
}

type roleRef struct{ id, generation uint64 }
type roleDefinition struct {
	ref             roleRef
	denied, granted privilege
}

// Exactly one of key and role identifies the inheriting subject.
type roleAssignment struct {
	key              idKey
	role, generation uint64
	inherits         roleRef
}

type localRoles struct {
	read       func() roleInventory
	membership uint64
	epoch      serviceEpoch
}

type roleNode struct {
	grants     privilege
	pending    int
	dependents []*roleNode
}

func directDecision(denied, granted privilege) bool {
	return denied|granted == allPrivileges && denied&granted == 0
}

func (s localRoles) privileges() privilegeSnapshot {
	if s.read == nil {
		return privilegeSnapshot{}
	}
	h := s.read()
	if !h.complete || h.revision == 0 || h.membership == 0 || h.membership != s.membership ||
		h.epoch != s.epoch || h.epoch.service == 0 || h.epoch.incarnation == 0 ||
		len(h.principals) < 3 || len(h.principals) > 2+maxGroups || len(h.roles) > 256 || len(h.links) > 4096 {
		return privilegeSnapshot{}
	}
	type subject struct {
		key              idKey
		role, generation uint64
	}
	nodes := make(map[subject]*roleNode, len(h.principals)+len(h.roles))
	rows := make([]privilegeRow, len(h.principals))
	copy(rows, h.principals)
	// excludesAdmin checks exact principal coverage and generations against
	// the independently validated roster on both sides of the lookup.
	for _, p := range rows {
		k := subject{key: p.key, generation: p.generation}
		if p.key == (idKey{}) || p.generation == 0 || nodes[k] != nil || !directDecision(p.denied, p.granted) {
			return privilegeSnapshot{}
		}
		nodes[k] = &roleNode{grants: p.granted}
	}
	ids := make(map[uint64]bool, len(h.roles))
	for _, r := range h.roles {
		if r.ref.id == 0 || ids[r.ref.id] || r.ref.generation == 0 || !directDecision(r.denied, r.granted) {
			return privilegeSnapshot{}
		}
		ids[r.ref.id] = true
		nodes[subject{role: r.ref.id, generation: r.ref.generation}] = &roleNode{grants: r.granted}
	}
	seen := make(map[roleAssignment]bool, len(h.links))
	for _, link := range h.links {
		from := nodes[subject{link.key, link.role, link.generation}]
		to := nodes[subject{role: link.inherits.id, generation: link.inherits.generation}]
		if from == nil || to == nil || seen[link] {
			return privilegeSnapshot{}
		}
		seen[link] = true
		from.pending++
		to.dependents = append(to.dependents, from)
	}
	// Propagate each edge once, even for shared dependencies. Any nodes
	// left unresolved imply a cycle, including in disconnected components.
	ready := make([]*roleNode, 0, len(nodes))
	for _, n := range nodes {
		if n.pending == 0 {
			ready = append(ready, n)
		}
	}
	for i := 0; i < len(ready); i++ {
		n := ready[i]
		for _, d := range n.dependents {
			d.grants |= n.grants
			d.pending--
			if d.pending == 0 {
				ready = append(ready, d)
			}
		}
	}
	if len(ready) != len(nodes) {
		return privilegeSnapshot{}
	}
	for i, p := range rows {
		grants := nodes[subject{key: p.key, generation: p.generation}].grants
		rows[i].granted, rows[i].denied = grants, allPrivileges&^grants
	}
	return privilegeSnapshot{revision: h.revision, complete: true, rows: rows}
}
