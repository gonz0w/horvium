// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureVisitorIDs() identifierInventory {
	h := fixtureIdentifiers()
	u := fixtureNonmember().user
	h.assignments = []identifierBinding{
		{idKey{uid: u.uid}, u.name, u.generation, assignedID},
		{idKey{sid: u.sid}, u.name, u.generation, assignedID},
		h.assignments[3], h.assignments[4],
	}
	return h
}

func TestNonmemberHistoryControls(t *testing.T) {
	for name, change := range map[string]func(*identifierInventory){
		"missing": func(h *identifierInventory) { *h = identifierInventory{} },
		"retired": func(h *identifierInventory) { h.assignments[0].state = retiredID },
		"old SID": func(h *identifierInventory) { h.assignments[1].generation-- },
		"renamed": func(h *identifierInventory) { h.assignments[2].name = "other" },
		"reused":  func(h *identifierInventory) { h.assignments = append(h.assignments, h.assignments[0]) },
		"revision": func(h *identifierInventory) {
			h.revision++
			h.files.revision++
			h.acls.revision++
			h.restorable.revision++
		},
		"incomplete": func(h *identifierInventory) { h.restorable.complete = false },
		"stale":      func(h *identifierInventory) { h.acls.rows = []identifierReference{{idKey{uid: 1002}, 7, 3}} },
		"unreviewed": func(h *identifierInventory) { h.files.rows = []identifierReference{{idKey{uid: 1002}, 8, 3}} },
	} {
		for _, action := range []localAction{rotateAccess, removeAccess} {
			o, f, s := operatorCase(t, action)
			change(&f.visitorIDs)
			if _, ok := o.review(action, 10, s); ok || f.store.writes != 3 {
				t.Fatal(name, action)
			}
		}
	}
}

func TestNonmemberSharedReferences(t *testing.T) {
	for _, source := range []func(*identifierInventory) *referenceInventory{
		func(h *identifierInventory) *referenceInventory { return &h.files },
		func(h *identifierInventory) *referenceInventory { return &h.acls },
		func(h *identifierInventory) *referenceInventory { return &h.restorable },
	} {
		a, b := fixtureIdentifiers(), fixtureVisitorIDs()
		row := identifierReference{idKey{gid: 3002}, 10, 51}
		source(&a).rows = []identifierReference{row, {idKey{uid: 1001}, 7, 51}, {row.key, 10, 52}}
		source(&b).rows = []identifierReference{{row.key, 10, 52}, row, {idKey{uid: 1002}, 8, 51}}
		if !a.agreesOnGroups(b) {
			t.Fatal("valid independent order")
		}
		source(&b).rows[0].object++
		if a.agreesOnGroups(b) {
			t.Fatal("different object")
		}
		source(&b).rows = source(&b).rows[1:]
		if a.agreesOnGroups(b) || b.agreesOnGroups(a) {
			t.Fatal("partial overlap")
		}
	}
}

func TestIdentifierTokensAcrossLookup(t *testing.T) {
	for _, visitor := range []bool{true, false} {
		for _, reorder := range []bool{true, false} {
			action := prepareAccess
			if visitor {
				action = rotateAccess
			}
			o, f, s := operatorCase(t, action)
			h := &f.ids
			uid, generation := uint32(1001), uint64(7)
			if visitor {
				h = &f.visitorIDs
				uid, generation = 1002, 8
				f.approved.control.denial.nonmember.history.sources[0].files = true
			}
			h.files.rows = []identifierReference{{idKey{uid: uid}, generation, 31}, {idKey{uid: uid}, generation, 32}}
			f.effective = lookupHook{f.effective, func() {
				if reorder {
					slices.Reverse(h.files.rows)
					slices.Reverse(h.assignments)
				} else {
					h.files.rows[0].object = 43
				}
			}}
			if _, ok := o.review(action, 10, s); ok != reorder {
				t.Fatal(visitor, reorder)
			}
		}
	}
}

func TestNonmemberHistoryLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(*cutoverProof) { b.visitorIDs.assignments[1].state = retiredID }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	f.checks.during = func(*recoverySamples) { f.visitorIDs.files.complete = false }
	got := owner.auditAccess(c, nil)
	if !got.possibleExposure || got.reports[42].failure.Check != failedDenials || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || op.confirm(preview) != accessRefused {
		t.Fatal("reconcile", r)
	}
	_, m := removalWorkflowCase(t)
	source := finalRemovalSource{m, func() { m.evidence.nonmemberIDs.assignments[0].generation++ }}
	p, ok = openLocalPermissions(source, m.store, 42, m.store.head())
	if !ok || p.removeLocal(m.request) != removalUncertain || m.lifecycle.phase != reconcile {
		t.Fatal("final callback")
	}
	o, g := completedRemoval(t)
	g.removed.sample = func(v *removedSamples) { v.identities.nonmemberIDs.restorable.complete = false }
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || g.calls != 1 {
		t.Fatal("terminal", r)
	}
}

func TestRemovalReferenceReplacement(t *testing.T) {
	_, b := removalWorkflowCase(t)
	b.request.access.nonmember.history.sources[0].acls = true
	row := identifierReference{idKey{uid: 1002}, 8, 81}
	b.visitorIDs.acls.rows = []identifierReference{row}
	b.evidence.nonmemberIDs.acls.rows = []identifierReference{row}
	source := finalRemovalSource{b, func() { b.evidence.nonmemberIDs.acls.rows[0].object++ }}
	p, ok := openLocalPermissions(source, b.store, 42, b.store.head())
	if !ok || p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("replaced object at final callback")
	}
}

func TestNonmemberSharedHistory(t *testing.T) {
	f := newStricterCase(t)
	scope := f.f.tree.grant.sampleScope(77)
	a, b := fixtureIdentifiers(), fixtureVisitorIDs()
	n := fixtureNonmember()
	row := identifierReference{idKey{gid: 3001}, 9, 22}
	a.restorable.rows = []identifierReference{row}
	b.restorable.rows = []identifierReference{row}
	scope.history.sources[3].restorable = true
	n.history.sources[2].restorable = true
	check := func() bool { return n.historyMatches(scope, *f.e.members, a, b) }
	if !check() {
		t.Fatal("matching shared reference")
	}
	b.restorable.rows[0].object++
	if check() {
		t.Fatal("contradictory shared reference")
	}
	b.restorable.rows[0] = row
	n.groupDigest[0]++
	if check() {
		t.Fatal("unreviewed group names")
	}
}
