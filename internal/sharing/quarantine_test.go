// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"slices"
	"testing"
)

func fixtureIdentifiers() identifierInventory {
	empty := referenceInventory{revision: 1, complete: true}
	return identifierInventory{revision: 1, complete: true, files: empty, acls: empty, restorable: empty, assignments: []identifierBinding{
		{idKey{uid: 1001}, "reader", 7, assignedID},
		{idKey{sid: syntheticGrant().user.sid}, "reader", 7, assignedID},
		{idKey{gid: 2001}, "files", 5, assignedID},
		{idKey{gid: 3001}, "archive", 9, assignedID},
		{idKey{gid: 3002}, "photos", 10, assignedID},
	}}
}

func TestIdentifierQuarantineAssignments(t *testing.T) {
	for name, change := range map[string]func(*identifierInventory){
		"incomplete":                 func(h *identifierInventory) { h.complete = false },
		"retired without references": func(h *identifierInventory) { h.assignments[0].state = retiredID },
		"unknown status":             func(h *identifierInventory) { h.assignments[0].state = 0 },
		"different SID":              func(h *identifierInventory) { h.assignments[1].key.sid.rid++ },
		"renamed":                    func(h *identifierInventory) { h.assignments[2].name = "Files" },
		"replaced":                   func(h *identifierInventory) { h.assignments[3].generation++ },
		"compound":                   func(h *identifierInventory) { h.assignments[1].key.uid = 1001 },
		"missing supplementary":      func(h *identifierInventory) { h.assignments = h.assignments[:4] },
		"duplicate":                  func(h *identifierInventory) { h.assignments[4] = h.assignments[0] },
		"reuse": func(h *identifierInventory) {
			old := h.assignments[0]
			old.generation--
			old.state = retiredID
			h.assignments = append(h.assignments, old)
		},
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := operatorCase(t, prepareAccess)
			change(&f.ids)
			if _, ok := o.review(prepareAccess, 1, s); ok || f.store.writes != 0 {
				t.Fatal("reserved unsafe identity")
			}
		})
	}
}

func TestIdentifierQuarantineReferences(t *testing.T) {
	for _, get := range []func(*identifierInventory) *referenceInventory{
		func(h *identifierInventory) *referenceInventory { return &h.files },
		func(h *identifierInventory) *referenceInventory { return &h.acls },
		func(h *identifierInventory) *referenceInventory { return &h.restorable },
	} {
		for _, change := range []func(*referenceInventory){
			func(s *referenceInventory) { s.complete = false },
			func(s *referenceInventory) { s.revision++ },
			func(s *referenceInventory) { s.rows[0].object = 0 },
			func(s *referenceInventory) { s.rows[0].generation = 0 },
			func(s *referenceInventory) { s.rows[0].key = idKey{gid: 9999} },
			func(s *referenceInventory) { s.rows[1] = s.rows[0] },
			func(s *referenceInventory) { s.rows[1].generation-- },
		} {
			o, f, s := operatorCase(t, prepareAccess)
			src := get(&f.ids)
			src.rows = []identifierReference{{idKey{uid: 1001}, 7, 1}, {idKey{uid: 1001}, 7, 2}}
			change(src)
			if _, ok := o.review(prepareAccess, 1, s); ok || f.store.writes != 0 {
				t.Fatal("unsafe references")
			}
		}
	}
}

func TestIdentifierQuarantineJournal(t *testing.T) {
	o, f, s := recoveryCase(t, prepareAccess)
	f.ids.files.rows = []identifierReference{{idKey{uid: 1001}, 7, 1}, {idKey{gid: 2001}, 5, 1}}
	f.ids.acls.rows = []identifierReference{{idKey{sid: f.registration.user.sid}, 7, 1}}
	f.ids.restorable.rows = []identifierReference{{idKey{gid: 3002}, 10, 1}}
	r, ok := o.review(prepareAccess, 1, s)
	if !ok {
		t.Fatal("preview")
	}
	slices.Reverse(f.ids.assignments)
	slices.Reverse(f.ids.files.rows)
	if o.confirm(r) != accessPrepared {
		t.Fatal("reordering invalidated grant")
	}
	record, _, ok := decodeJournal(f.store.data, 42, f.store.head())
	if !ok || record.Review.References[0] != 1 || record.Review.References[1] != 2 || record.Review.References[2] != 1 || record.Review.References[4] != 4 {
		t.Fatal("journal projection")
	}
	f.target.stage = established
	f.ids.restorable.rows[0].generation--
	got, ok := f.restart(t).reconcile()
	if !ok || !got.possibleExposure || got.phase != "suspended" {
		t.Fatal("missed stale restorable copy")
	}
}

func TestIdentifierQuarantineLifecycle(t *testing.T) {
	o, f, s := operatorCase(t, prepareAccess)
	f.ids.acls.rows = []identifierReference{{idKey{uid: 1001}, 7, 1}}
	f.effective = lookupHook{f.effective, func() { f.ids.acls.rows[0].generation = 5 }}
	if _, ok := o.review(prepareAccess, 1, s); ok {
		t.Fatal("callback changed assignment")
	}
	p, b := rotationCase(t)
	b.afterReplacement = func() { b.ids.assignments[1].state = retiredID }
	if p.rotateLocal(b.approved) != rotationUncertain || b.store.writes != 4 {
		t.Fatal("reused retired SID")
	}
	p, m := removalWorkflowCase(t)
	m.localFixture.during = func(int) {
		if m.store.writes == 4 {
			m.ids.restorable.rows = []identifierReference{{idKey{gid: 3001}, 8, 1}}
		}
	}
	if p.removeLocal(m.request) != removalUncertain || m.calls != 0 {
		t.Fatal("stale inventory after intent")
	}
}

func TestIdentifierQuarantineLimits(t *testing.T) {
	h := fixtureIdentifiers()
	u := syntheticGrant().user
	groups := []groupRef{{"files", 2001, 5}, {"archive", 3001, 9}, {"photos", 3002, 10}}
	for n := len(groups); n < 64; n++ {
		g := groupRef{fmt.Sprintf("group%d", n), uint32(998 + n), 1}
		groups = append(groups, g)
		h.assignments = append(h.assignments, identifierBinding{idKey{gid: g.gid}, g.name, g.generation, assignedID})
	}
	for n := range 4096 {
		h.files.rows = append(h.files.rows, identifierReference{idKey{uid: 1001}, 7, uint64(n + 1)})
		h.acls.rows = append(h.acls.rows, identifierReference{idKey{gid: 1001}, 1, uint64(n + 1)})
	}
	h.restorable.rows = slices.Clone(h.files.rows)
	r, ok := h.review(u, groups)
	if !ok || !r.sources[0].files || r.sources[0].acls || !r.sources[5].acls || !r.sources[0].restorable {
		t.Fatal("full inventories or UID/GID separation")
	}
	h.restorable.rows = append(h.restorable.rows, identifierReference{idKey{uid: 1001}, 7, 4097})
	if _, ok := h.review(u, groups); ok {
		t.Fatal("oversize source")
	}
}

func TestIdentifierQuarantineProviderChanges(t *testing.T) {
	for _, reorder := range []bool{false, true} {
		o, f, s := operatorCase(t, prepareAccess)
		f.ids.files.rows = []identifierReference{{idKey{uid: 1001}, 7, 81}, {idKey{gid: 2001}, 5, 82}}
		source := f.source
		f.source = pairFunc(func() publicPair {
			if reorder {
				slices.Reverse(f.ids.assignments)
				slices.Reverse(f.ids.files.rows)
			} else {
				// Both sets are individually valid. The new set attributes the file
				// to a different namespace without changing the advertised revision.
				f.ids.files.rows[0].key = idKey{sid: f.registration.user.sid}
			}
			return source.snapshot()
		})
		if _, ok := o.review(prepareAccess, 1, s); ok != reorder {
			t.Fatal("incorrect reference comparison", reorder)
		}
	}
}

func TestIdentifierQuarantinePreparation(t *testing.T) {
	for _, at := range []int{2, 3, 4} {
		o, f, s := recoveryCase(t, prepareAccess)
		r, ok := o.review(prepareAccess, 1, s)
		if !ok {
			t.Fatal("preview")
		}
		f.localFixture.during = func(n int) {
			if n == at {
				f.ids.restorable.rows = []identifierReference{{idKey{gid: 3002}, 10, 321}}
			}
		}
		got := o.confirm(r)
		if at == 2 {
			if got != accessRefused || f.steps != "" || f.store.writes != 1 {
				t.Fatal("change before intent")
			}
			continue
		}
		if got != accessUncertain || f.store.writes != 2 || (f.steps == "W") != (at == 4) {
			t.Fatal("reference changed after intent", at)
		}
		if report, ok := f.restart(t).reconcile(); !ok || !report.blocked || report.finding != permissionUnknown {
			t.Fatal("lost reference change")
		}
	}
}
