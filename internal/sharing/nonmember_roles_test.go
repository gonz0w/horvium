// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureVisitorRoles(epoch serviceEpoch) roleInventory {
	u := fixtureNonmember().user
	return roleInventory{revision: 8, membership: 3, epoch: epoch, complete: true, principals: []privilegeRow{
		deniedRow(idKey{uid: u.uid}, u.generation), deniedRow(idKey{sid: u.sid}, u.generation),
		deniedRow(idKey{gid: 3001}, 9), deniedRow(idKey{gid: 3002}, 10),
	}}
}

func TestNonmemberRoles(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	for slot := range 4 {
		for _, bit := range []privilege{0, hostAdmin, managementAccess, helperAccess, sambaAdmin} {
			for _, nested := range []bool{false, true} {
				h := fixtureVisitorRoles(f.e.lifecycle.epoch())
				if nested {
					nestedRoles(&h, slot, bit)
					slices.Reverse(h.links)
				} else {
					h.principals[slot].granted = bit
					h.principals[slot].denied &^= bit
				}
				slices.Reverse(h.principals)
				f.e.nonmemberRoles = h
				got := check()
				if bit == 0 && got != "" || bit != 0 && got != failedDenials {
					t.Fatal(slot, bit, nested, got)
				}
			}
		}
	}
}

func TestNonmemberRolePreconditions(t *testing.T) {
	for name, alter := range map[string]func(*roleInventory){
		"missing":       func(h *roleInventory) { *h = roleInventory{} },
		"partial":       func(h *roleInventory) { h.complete = false },
		"revision":      func(h *roleInventory) { h.revision++ },
		"membership":    func(h *roleInventory) { h.membership++ },
		"epoch":         func(h *roleInventory) { h.epoch.incarnation++ },
		"generation":    func(h *roleInventory) { h.principals[3].generation++ },
		"duplicate":     func(h *roleInventory) { h.principals[0] = h.principals[1] },
		"wrong account": func(h *roleInventory) { h.principals[0].key.uid = 1001 },
		"surplus":       func(h *roleInventory) { h.principals = append(h.principals, deniedRow(idKey{gid: 2001}, 5)) },
		"indirect":      func(h *roleInventory) { nestedRoles(h, 2, managementAccess) },
	} {
		p, f, s := completedLocal(t, true)
		f.target.current.contents = populatedTree
		f.adjustVisitorRoles = alter
		c := newStricterCase(t)
		if got := p.accessFailure(9, s, 77, c.f.accessControl, func() (accessResults, bool) { t.Fatal(name, "collected"); return c.results() }); got != failedDenials {
			t.Fatal(name, got)
		}
		for _, action := range []localAction{rotateAccess, removeAccess} {
			o, b, selection := operatorCase(t, action)
			b.adjustVisitorRoles = alter
			if _, ok := o.review(action, 10, selection); ok || b.store.writes != 3 {
				t.Fatal(name, action)
			}
		}
	}
}

func TestNonmemberRoleLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.afterReplacement = func() { b.adjustVisitorRoles = func(h *roleInventory) { nestedRoles(h, 1, helperAccess) } }
	if p.rotateLocal(b.approved) != rotationUncertain || b.cutoverCalls != 0 || b.lifecycle.phase != reconcile {
		t.Fatal("successor")
	}
	p, b = rotationCase(t)
	b.duringCutover = func(*cutoverProof) { b.adjustVisitorRoles = func(h *roleInventory) { h.revision++ } }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(*recoverySamples) {
		f.adjustVisitorRoles = func(h *roleInventory) { nestedRoles(h, 3, sambaAdmin) }
	}
	got := owner.auditAccess(c, nil)
	if !got.possibleExposure || got.reports[42].failure.Check != failedDenials || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedDenials || op.confirm(preview) != accessRefused {
		t.Fatal("suspension", r)
	}
}

func TestNonmemberRoleRemoval(t *testing.T) {
	for i := range 3 {
		p, b := removalWorkflowCase(t)
		nestedRoles(&b.evidence.access[i].nonmemberRoles, 0, hostAdmin)
		if p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile {
			t.Fatal("stage", i)
		}
		_, b = removalWorkflowCase(t)
		source := finalRemovalSource{b, func() { b.evidence.access[i].nonmemberRoles.principals[2].generation++ }}
		p, ok := openLocalPermissions(source, b.store, 42, b.store.head())
		if !ok || p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile {
			t.Fatal("callback", i)
		}
	}
	o, f := completedRemoval(t)
	f.removed.sample = func(v *removedSamples) { nestedRoles(&v.access.nonmemberRoles, 1, managementAccess) }
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || f.calls != 1 {
		t.Fatal("terminal", r)
	}
}

func TestNonmemberRolesAcrossLookup(t *testing.T) {
	for _, initiallyGranted := range []bool{false, true} {
		o, b, s := operatorCase(t, rotateAccess)
		var row *privilegeRow
		set := func(grant bool) {
			row.granted = 0
			if grant {
				row.granted = helperAccess
			}
			row.denied = allPrivileges &^ row.granted
		}
		b.adjustVisitorRoles = func(h *roleInventory) { row = &h.principals[1]; set(initiallyGranted) }
		b.effective = lookupHook{b.effective, func() { set(!initiallyGranted) }}
		if _, ok := o.review(rotateAccess, 10, s); ok || b.store.writes != 3 {
			t.Fatal("changed decision", initiallyGranted)
		}
	}
}
