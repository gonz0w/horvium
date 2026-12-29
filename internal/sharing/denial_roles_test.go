// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestDenialRolesPreview(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for _, mode := range []string{"lookup", "confirm", "order"} {
			o, f, s := operatorCase(t, action)
			var role *roleDefinition
			f.adjustVisitorRoles = func(h *roleInventory) { nestedRoles(h, 0, 0); role = &h.roles[4] }
			if mode == "lookup" {
				f.effective = lookupHook{f.effective, func() { role.ref.generation++ }}
			}
			p, ok := o.review(action, 10, s)
			if mode == "lookup" {
				if ok || f.store.writes != 3 {
					t.Error("changed during lookup", action)
				}
				continue
			}
			if !ok {
				t.Fatal("preview")
			}
			if mode == "confirm" {
				f.adjustVisitorRoles = func(h *roleInventory) { nestedRoles(h, 1, 0) }
				if o.confirm(p) != accessRefused || f.store.writes != 3 {
					t.Error("changed assignment", action)
				}
				continue
			}
			reorder := func(h *roleInventory) {
				nestedRoles(h, 0, 0)
				slices.Reverse(h.links)
				slices.Reverse(h.principals)
				slices.Reverse(h.roles)
			}
			f.adjustVisitorRoles = reorder
			for i := range f.evidence.identities {
				reorder(&f.evidence.identities[i].visitorRoles)
			}
			for i := range f.evidence.access {
				reorder(&f.evidence.access[i].nonmemberRoles)
			}
			want := accessRotated
			if action == removeAccess {
				want = accessRemoved
			}
			if got := o.confirm(p); got != want {
				t.Error("reorder", action, got)
			}
		}
	}
}

func TestDenialRolesWithdrawal(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for i := range 5 {
			o, f, s := operatorCase(t, action)
			p, ok := o.review(action, 10, s)
			nestedRoles(&f.evidence.identities[i].visitorRoles, 0, 0)
			if !ok || o.confirm(p) != accessUncertain || f.store.writes != 4 || f.lifecycle.phase != reconcile || o.confirm(p) != accessRefused {
				t.Error(action, i)
			}
		}
	}
	for i := range 3 {
		p, f := removalWorkflowCase(t)
		nestedRoles(&f.evidence.access[i].nonmemberRoles, 0, 0)
		if p.removeLocal(f.request) != removalUncertain || f.store.writes != 4 {
			t.Error("denial stage", i)
		}
	}
}

func TestDenialRolesFinal(t *testing.T) {
	for _, mode := range []string{"cutover", "rotation", "removal"} {
		p, f := rotationCase(t)
		f.afterReplacement = func() {
			if mode == "cutover" {
				f.adjustVisitorRoles = func(h *roleInventory) { nestedRoles(h, 0, 0) }
			}
		}
		p.journal.afterPublish = func() bool {
			if f.store.writes == 5 {
				if mode == "removal" {
					f.evidence.access[1].nonmemberRoles.principals[0].generation++
				} else {
					f.evidence.identities[1].visitorRoles.principals[0].generation++
				}
			}
			return true
		}
		if mode == "removal" {
			if p.removeLocal(f.request) != removalUncertain {
				t.Error(mode)
			}
		} else if p.rotateLocal(f.approved) != rotationUncertain {
			t.Error(mode)
		}
		if f.lifecycle.phase != reconcile || p.owner != nil || (f.store.writes == 4) != (mode == "cutover") {
			t.Error("hold", mode)
		}
	}
}

func TestDenialRolesAudit(t *testing.T) {
	for _, mode := range []string{"initial", "after", "checkpoint", "all", "late", "order"} {
		owner, _, f, c := readinessCase(t, rotateAccess)
		start, reads := f.reads, f.checks.reads
		f.adjustVisitorRoles = func(h *roleInventory) {
			if mode == "initial" && f.reads == start+1 || mode == "after" && f.reads == start+3 || mode == "order" {
				nestedRoles(h, 0, 0)
			}
		}
		requestOutage(f.recoveryFixture)
		supply := f.checks.during
		var row *privilegeRow
		f.checks.during = func(v *recoverySamples) {
			supply(v)
			for i, step := range v.continuity {
				h := &step.identity.visitorRoles
				if mode == "checkpoint" && i == 2 || mode == "all" || mode == "order" {
					nestedRoles(h, 0, 0)
					slices.Reverse(h.roles)
					slices.Reverse(h.links)
				}
				row = &h.principals[0]
			}
		}
		pin := c.pinned
		c.pinned = func(rev uint64, p []installationPin) bool {
			if mode == "late" && row != nil {
				row.generation++
			}
			return pin(rev, p)
		}
		got := owner.auditAccess(c, nil)
		if got.possibleExposure != (mode != "order") || got.blocked != (mode == "late") || got.blocked && got.reports != nil || (got.reports[42].continuityRun != 0) != (mode == "order") || (reads == f.checks.reads) != (mode == "initial") || f.dir.events != "" {
			t.Error(mode, got)
		}
	}
}

func TestDenialRolesHeld(t *testing.T) {
	checkHeldRoles(t, func(_, denial *roleInventory) *roleInventory { return denial })
}

func checkHeldRoles(t *testing.T, selectGraph func(*roleInventory, *roleInventory) *roleInventory) {
	t.Helper()
	_, f := isolationCase(t, rotateAccess)
	f.state = observedSuccessor
	h := &heldAuthority{isolationFixture: f}
	op, ok := openOperator(h, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	f.duringRead = func(v *interruptedSamples) {
		roles := selectGraph(&v.roles, &v.nonmemberRoles)
		nestedRoles(roles, 0, 0)
		h.onAuthority = func() { roles.roles[4].ref.generation++ }
	}
	if r, ok := op.inspectContainment(); !ok || !r.possibleExposure || !r.blocked || r.interrupted.run != 0 || r.containmentRun != 0 {
		t.Error("interrupted", r)
	}

	for _, removed := range []bool{false, true} {
		var row *roleDefinition
		var c startupCatalog
		var collect func() liveResult
		borrow := func(h *roleInventory) { nestedRoles(h, 0, 0); row = &h.roles[4] }
		if removed {
			owner, o, b, cat := readinessCase(t, removeAccess)
			p, ok := o.review(removeAccess, 10, b.request.selection)
			if !ok || o.confirm(p) != accessRemoved {
				t.Fatal("remove")
			}
			c = cat
			c.pins[0].head = b.dir.pin
			b.removed.run = b.checks.run
			b.removed.sample = func(v *removedSamples) { borrow(selectGraph(&v.identities.roles, &v.access.nonmemberRoles)) }
			collect = func() liveResult { return owner.auditAccess(c, nil) }
		} else {
			owner, b, _, cat, src := releasedSuspension(t, false)
			c = cat
			b.sampleGrant = func(v *suspendedSamples) { borrow(selectGraph(&v.identity.roles, &v.identity.visitorRoles)) }
			collect = func() liveResult { return owner.catalogContainment(c, src) }
		}
		pin := c.pinned
		c.pinned = func(rev uint64, p []installationPin) bool {
			if row != nil {
				row.ref.generation++
			}
			return pin(rev, p)
		}
		if got := collect(); row == nil || !got.blocked || !got.possibleExposure || got.reports != nil {
			t.Error(removed, got)
		}
	}
}
