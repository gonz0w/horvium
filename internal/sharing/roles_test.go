// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureRoles(f *localFixture) roleInventory {
	p := f.roles.privileges()
	return roleInventory{revision: p.revision, complete: p.complete, membership: f.revision, epoch: f.lifecycle.epoch(), principals: slices.Clone(p.rows)}
}

func nestedRoles(h *roleInventory, slot int, grant privilege) {
	const all = hostAdmin | managementAccess | helperAccess | sambaAdmin
	h.roles = []roleDefinition{
		{roleRef{1, 2}, all, 0}, {roleRef{2, 3}, all, 0}, {roleRef{3, 4}, all, 0}, {roleRef{4, 5}, all &^ grant, grant},
		{roleRef{5, 6}, 0, all}, // Unrelated privileged role.
	}
	who := h.principals[slot]
	h.links = []roleAssignment{
		{who.key, 0, who.generation, roleRef{1, 2}},
		{idKey{}, 1, 2, roleRef{2, 3}},
		{idKey{}, 1, 2, roleRef{3, 4}},
		{idKey{}, 2, 3, roleRef{4, 5}},
		{idKey{}, 3, 4, roleRef{4, 5}},
	}
}

func TestRoleResolutionIndirect(t *testing.T) {
	for slot := range 5 {
		for _, bit := range []privilege{0, hostAdmin, managementAccess, helperAccess, sambaAdmin} {
			o, f, s := operatorCase(t, prepareAccess)
			f.adjustRoles = func(h *roleInventory) {
				nestedRoles(h, slot, bit)
				slices.Reverse(h.roles)
				slices.Reverse(h.links)
			}
			r, ok := o.review(prepareAccess, 10, s)
			if bit == 0 {
				if !ok || o.confirm(r) != accessPrepared {
					t.Fatal("safe shared dependency rejected", slot)
				}
			} else if ok || f.store.writes != 0 || f.steps != "" {
				t.Fatal("inherited privilege", slot, bit)
			}
		}
	}
}

func TestRoleResolutionRefusals(t *testing.T) {
	for name, alter := range map[string]func(*roleInventory){
		"partial":             func(h *roleInventory) { h.complete = false },
		"revision":            func(h *roleInventory) { h.revision = 0 },
		"membership":          func(h *roleInventory) { h.membership++ },
		"service":             func(h *roleInventory) { h.epoch.service++ },
		"missing principal":   func(h *roleInventory) { h.principals = h.principals[:4] },
		"duplicate principal": func(h *roleInventory) { h.principals[2] = h.principals[1] },
		"unknown direct":      func(h *roleInventory) { h.principals[0].denied |= 128 },
		"direct access": func(h *roleInventory) {
			h.principals[4].denied &^= helperAccess
			h.principals[4].granted = helperAccess
		},
		"incomplete role":    func(h *roleInventory) { h.roles[1].denied &^= hostAdmin },
		"ambiguous role":     func(h *roleInventory) { h.roles[2].granted = managementAccess },
		"unknown role":       func(h *roleInventory) { h.roles[4].granted |= 128 },
		"duplicate role ID":  func(h *roleInventory) { h.roles[4].ref.id = 1 },
		"zero generation":    func(h *roleInventory) { h.roles[4].ref.generation = 0 },
		"dangling":           func(h *roleInventory) { h.links[3].inherits.id = 7 },
		"stale role":         func(h *roleInventory) { h.links[1].inherits.generation++ },
		"stale principal":    func(h *roleInventory) { h.links[0].generation++ },
		"mixed":              func(h *roleInventory) { h.links[0].role = 1 },
		"duplicate link":     func(h *roleInventory) { h.links = append(h.links, h.links[0]) },
		"cycle":              func(h *roleInventory) { h.links = append(h.links, roleAssignment{idKey{}, 4, 5, roleRef{1, 2}}) },
		"disconnected cycle": func(h *roleInventory) { h.links = append(h.links, roleAssignment{idKey{}, 5, 6, roleRef{5, 6}}) },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := operatorCase(t, prepareAccess)
			f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 0, 0); alter(h) }
			if _, ok := o.review(prepareAccess, 1, s); ok || f.store.writes != 0 {
				t.Fatal("unsafe role evidence")
			}
		})
	}
}

func TestRoleResolutionDrift(t *testing.T) {
	for _, at := range []int{1, 2, 3, 4} {
		o, f, s := operatorCase(t, prepareAccess)
		f.adjustRoles = func(h *roleInventory) {
			if f.reads == at {
				nestedRoles(h, 4, hostAdmin)
			}
		}
		r, ok := o.review(prepareAccess, 10, s)
		if at == 1 {
			if ok {
				t.Fatal("preview")
			}
			continue
		}
		if !ok {
			t.Fatal("unexpected refusal")
		}
		got := o.confirm(r)
		if at == 2 {
			if got != accessRefused || f.store.writes != 1 || f.steps != "" {
				t.Fatal("precondition")
			}
		} else if got != accessUncertain || f.store.writes != 2 || (f.steps == "W") != (at == 4) {
			t.Fatal("unreported ambiguity", at)
		}
	}
	for _, revision := range []bool{false, true} {
		o, f, s := operatorCase(t, prepareAccess)
		f.effective = lookupHook{f.effective, func() {
			f.adjustRoles = func(h *roleInventory) {
				if revision {
					h.revision++
				} else {
					nestedRoles(h, 1, sambaAdmin)
				}
			}
		}}
		if _, ok := o.review(prepareAccess, 10, s); ok || f.store.writes != 0 {
			t.Fatal("privileges drifted during lookup")
		}
	}
}

func TestRoleResolutionLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.afterReplacement = func() { b.adjustRoles = func(h *roleInventory) { h.epoch.incarnation-- } }
	if p.rotateLocal(b.approved) != rotationUncertain || b.store.writes != 4 {
		t.Fatal("stale role epoch")
	}
	p, m := removalWorkflowCase(t)
	m.adjustRoles = func(h *roleInventory) {
		if m.store.writes == 4 {
			nestedRoles(h, 2, managementAccess)
		}
	}
	if p.removeLocal(m.request) != removalUncertain || m.calls != 0 {
		t.Fatal("withdrawal after role drift")
	}
	_, f, _ := recoveryCase(t, rotateAccess)
	f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 0, helperAccess) }
	c, src, _, _ := startupCase(f)
	result := new(operationOwner).start(c, src)
	if result.blocked || !result.possibleExposure || result.installations[42].report.phase != "suspended" || f.checks.reads != 0 {
		t.Fatal("startup admitted administrator")
	}
}

func TestRoleResolutionBounds(t *testing.T) {
	f, _ := localCase()
	h := fixtureRoles(f)
	for len(h.principals) < 66 {
		h.principals = append(h.principals, privilegeRow{key: idKey{gid: uint32(5000 + len(h.principals))}, generation: 1, denied: allPrivileges})
	}
	s := localRoles{func() roleInventory { return h }, h.membership, h.epoch}
	p := h.principals[0]
	h.links = []roleAssignment{{p.key, 0, p.generation, roleRef{1, 1}}}
	for id := uint64(1); id <= 256; id++ {
		h.roles = append(h.roles, roleDefinition{roleRef{id, 1}, allPrivileges, 0})
	}
	for gap := uint64(1); len(h.links) < 4097; gap++ {
		for id := uint64(1); id+gap <= 256 && len(h.links) < 4097; id++ {
			h.links = append(h.links, roleAssignment{idKey{}, id, 1, roleRef{id + gap, 1}})
		}
	}
	if s.privileges().complete {
		t.Fatal("excess assignments")
	}
	h.links = h.links[:4096]
	if !s.privileges().complete {
		t.Fatal("exact limits")
	}
	h.roles[255].granted = hostAdmin
	h.roles[255].denied &^= hostAdmin
	if got := s.privileges(); !got.complete || got.rows[0].granted != hostAdmin || h.principals[0].granted != 0 {
		t.Fatal("deep inheritance or input mutation")
	}
	h.roles = append(h.roles, roleDefinition{roleRef{257, 1}, allPrivileges, 0})
	if s.privileges().complete {
		t.Fatal("excess roles")
	}
	h.roles = h.roles[:256]
	h.principals = append(h.principals, privilegeRow{key: idKey{gid: 6000}, generation: 1, denied: allPrivileges})
	if s.privileges().complete {
		t.Fatal("excess principals")
	}
}
