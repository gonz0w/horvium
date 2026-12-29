// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestGrantRolesLookup(t *testing.T) {
	for _, mode := range []string{"definition", "assignment", "borrowed", "reorder"} {
		o, f, s := operatorCase(t, prepareAccess)
		var first *roleInventory
		f.adjustRoles = func(h *roleInventory) {
			nestedRoles(h, 0, 0)
			if first == nil {
				first = h
				return
			}
			switch mode {
			case "definition":
				h.roles[4].ref.generation++
			case "assignment":
				h.links = h.links[1:]
			case "borrowed":
				first.principals[0].granted = hostAdmin
			case "reorder":
				slices.Reverse(h.principals)
				slices.Reverse(h.roles)
				slices.Reverse(h.links)
			}
		}
		if _, ok := o.review(prepareAccess, 10, s); ok != (mode == "reorder") || !ok && f.store.writes != 0 {
			t.Error(mode, ok)
		}
	}
}

func TestGrantRolesConfirmation(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, f, s := operatorCase(t, action)
		f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 0, 0) }
		p, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("review", action)
		}
		writes := f.store.writes
		f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 1, 0) }
		if o.confirm(p) != accessRefused || f.store.writes != writes || o.confirm(p) != accessRefused {
			t.Error("changed role assignment", action)
		}
	}
}

func TestGrantRolesPublication(t *testing.T) {
	for _, stage := range []string{"intent", "replacement", "removal"} {
		p, f := rotationCase(t)
		var row *privilegeRow
		f.adjustRoles = func(h *roleInventory) {
			if row == nil {
				row = &h.principals[0]
			}
		}
		change := func() { row.granted = managementAccess; row.denied &^= managementAccess }
		switch stage {
		case "intent":
			p.journal.afterPublish = func() bool {
				if f.store.writes == 4 {
					change()
				}
				return true
			}
		case "replacement":
			f.afterReplacement = change
		case "removal":
			f.finalWithdrawalCheck = change
			if p.removeLocal(f.request) != removalUncertain || f.store.writes != 4 {
				t.Error(stage)
			}
			continue
		}
		if p.rotateLocal(f.approved) != rotationUncertain || f.store.writes != 4 || stage == "intent" && f.retiredCalls != 0 {
			t.Error(stage)
		}
	}
}

func TestGrantRolesReadiness(t *testing.T) {
	for _, release := range []bool{false, true} {
		f, c, src := historyCatalog(t, prepareAccess)
		owner := &operationOwner{requireHistory: true}
		op := owner.start(c, src).installations[42].operator
		if op == nil || release && !op.release() {
			t.Fatal("setup")
		}
		start := f.reads
		f.adjustRoles = func(h *roleInventory) { nestedRoles(h, f.reads-start, 0) }
		if release {
			if opened, rows, ok := owner.restoreSelected(c, src, []uint64{42}); ok || rows != nil || opened != nil || len(owner.held) != 0 {
				t.Error("opened")
			}
		} else if rows, ok := owner.permissionReadiness(c); ok || rows != nil {
			t.Error("ready")
		}
	}
}

func TestGrantRolesRecovery(t *testing.T) {
	for _, mode := range []string{"before", "after", "late"} {
		owner, _, f, c := readinessCase(t, rotateAccess)
		start, reads := f.reads, f.checks.reads
		var last *roleDefinition
		f.adjustRoles = func(h *roleInventory) {
			nestedRoles(h, 0, 0)
			last = &h.roles[4]
			if mode == "before" && f.reads >= start+2 || mode == "after" && f.reads >= start+3 {
				last.ref.generation++
			}
		}
		if mode == "late" {
			pin := c.pinned
			c.pinned = func(rev uint64, p []installationPin) bool {
				if last != nil {
					last.ref.generation++
				}
				return pin(rev, p)
			}
		}
		got := owner.auditAccess(c, nil)
		if !got.possibleExposure || got.blocked != (mode == "late") || got.blocked && got.reports != nil || got.reports[42].accessRun != 0 || (f.checks.reads == reads) != (mode == "before") || f.dir.events != "" {
			t.Error(mode, got)
		}
	}
}

func TestGrantRolesReservation(t *testing.T) {
	owner, o, f, c := readinessCase(t, prepareAccess)
	r, ok := o.review(prepareAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	c.pins[0].head = f.dir.pin
	f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 0, 0) }
	rows, ok := owner.permissionReadiness(c)
	if !ok || rows[42].failed != checkReservation || !o.cancel(r) || o.local.pendingIdentities.roles.complete {
		t.Fatal("stale or retained preview", rows)
	}
}

func TestGrantRolesPreparePublication(t *testing.T) {
	f, s := localCase()
	o, ok := openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	var link *roleAssignment
	f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 0, 0); link = &h.links[0] }
	o.journal.afterPublish = func() bool {
		if f.store.writes == 3 {
			link.inherits.generation++
		}
		return true
	}
	p, ok := o.selectLocal(10, s)
	if !ok || o.apply(p) != permissionUncertain || o.apply(p) != permissionRefused || f.store.writes != 3 || f.steps != "W" {
		t.Fatal("changed assignment at completion")
	}
}

func TestGrantRolesLookupRepair(t *testing.T) {
	o, f, s := operatorCase(t, prepareAccess)
	var first *roleDefinition
	f.adjustRoles = func(h *roleInventory) {
		nestedRoles(h, 0, 0)
		if first == nil {
			first = &h.roles[4]
		} else {
			first.ref.generation = 6
		}
	}
	f.effective = lookupHook{f.effective, func() { first.ref.generation = 7 }}
	if _, ok := o.review(prepareAccess, 10, s); ok || f.store.writes != 0 {
		t.Fatal("second read repaired borrowed rows")
	}
}

func TestGrantRolesFinalPublication(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		p, f := rotationCase(t)
		var first *privilegeRow
		f.adjustRoles = func(h *roleInventory) {
			if first == nil {
				first = &h.principals[0]
			}
		}
		p.journal.afterPublish = func() bool {
			if f.store.writes == 5 {
				first.generation++
			}
			return true
		}
		if action == rotateAccess {
			if p.rotateLocal(f.approved) != rotationUncertain || p.journal.current.Phase != "rotated" || p.rotateLocal(f.approved) != rotationRefused {
				t.Error("rotation reported success or replayed")
			}
		} else if p.removeLocal(f.request) != removalUncertain || p.journal.current.Phase != "removed" || p.removeLocal(f.request) != removalRefused {
			t.Error("removal reported success or replayed")
		}
		if f.lifecycle.phase != reconcile || p.owner != nil || f.store.writes != 5 || f.retiredCalls+f.calls != 1 {
			t.Error("missing hold or replay", action)
		}
	}
}
