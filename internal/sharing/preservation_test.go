// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"slices"
	"testing"
)

func (b *removalBackend) preservation(r removalRequest) preservationTree {
	if b.adjustTree != nil {
		b.adjustTree(&b.before)
	}
	return b.before
}

func (b *removalBackend) pinTree(t *testing.T) {
	t.Helper()
	h := fixturePreservedTree(b.request.target.scope, b.request.baseline.objects[:])
	b.before = h
	b.evidence.filesystems = b.stageFiles(h)
	b.evidence.tree = preservationTree{true, b.evidence.scope, slices.Clone(h.rows)}
	b.request.treeDigest = h.index().digest()
	b.pinRemovalAccess()
	b.supplyIdentities()
	if b.request.treeDigest == [32]byte{} {
		t.Fatal("fixture inventory")
	}
}

func fixturePreservedTree(scope sampleScope, rows []accessSample) preservationTree {
	h := preservationTree{complete: true, scope: scope}
	for _, s := range rows {
		o := preservedObject{id: s.id, generation: s.generation, parent: s.parent, parentGeneration: s.parentGeneration, kind: s.kind, uid: s.ownerUID, gid: 2001, content: s.content}
		if s.parent != 0 {
			o.name = fmt.Sprint(s.id)
			o.acl[0] = byte(s.id)
		}
		h.rows = append(h.rows, o)
	}
	h.rows = append(h.rows,
		preservedObject{id: 70, generation: 7, parent: 10, parentGeneration: 101, kind: directorySample, name: "archive", acl: [32]byte{5}},
		preservedObject{id: 80, generation: 8, parent: 70, parentGeneration: 7, kind: fileSample, name: "a", acl: [32]byte{6}, content: [32]byte{9}},
		preservedObject{id: 90, generation: 9, parent: 70, parentGeneration: 7, kind: fileSample, name: "b", acl: [32]byte{7}, content: [32]byte{10}})
	return h
}

func TestRemovalPreservationTopology(t *testing.T) {
	for name, change := range map[string]func([]preservedObject){
		"second root":     func(r []preservedObject) { r[6].parent = 0 },
		"duplicate":       func(r []preservedObject) { r[8].id = 80 },
		"lost parent":     func(r []preservedObject) { r[7].parent = 99 },
		"stale parent":    func(r []preservedObject) { r[7].parentGeneration++ },
		"file parent":     func(r []preservedObject) { r[8].parent = 80; r[8].parentGeneration = 8 },
		"cycle":           func(r []preservedObject) { r[6].parent = 70; r[6].parentGeneration = 7 },
		"same name":       func(r []preservedObject) { r[8].name = "a" },
		"parent name":     func(r []preservedObject) { r[7].name = ".." },
		"path":            func(r []preservedObject) { r[7].name = "sub/file" },
		"nul":             func(r []preservedObject) { r[7].name = "a\x00b" },
		"missing ACL":     func(r []preservedObject) { r[6].acl = [32]byte{} },
		"missing content": func(r []preservedObject) { r[7].content = [32]byte{} },
		"unknown":         func(r []preservedObject) { r[7].kind = 99 },
		"directory data":  func(r []preservedObject) { r[6].content[0] = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			_, b := removalWorkflowCase(t)
			change(b.before.rows)
			if b.before.index().digest() != [32]byte{} {
				t.Fatal("unsafe topology")
			}
		})
	}
}

func TestRemovalPreservationReview(t *testing.T) {
	o, f, s := recoveryCase(t, removeAccess)
	f.before.complete = false
	if _, ok := o.review(removeAccess, 10, s); ok {
		t.Fatal("partial tree")
	}
	f.before.complete = true
	r, ok := o.review(removeAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	f.before.rows[8].name = "renamed"
	if o.confirm(r) != accessRefused || f.calls != 0 || f.store.writes != 3 {
		t.Fatal("review drift")
	}
	p, b := removalWorkflowCase(t)
	b.before.rows[1].uid++
	b.request.treeDigest = b.before.index().digest()
	if p.removeLocal(b.request) != removalRefused || b.store.writes != 3 {
		t.Fatal("sample mismatch")
	}
	p, b = removalWorkflowCase(t)
	b.adjustTree = func(h *preservationTree) {
		if b.store.writes == 4 {
			h.rows[8].acl[0]++
		}
	}
	if p.removeLocal(b.request) != removalUncertain || b.calls != 0 {
		t.Fatal("continued after intent drift")
	}
}

func TestRemovalPreservationAfter(t *testing.T) {
	for name, change := range map[string]func(*preservationTree){
		"incomplete":  func(h *preservationTree) { h.complete = false },
		"stale":       func(h *preservationTree) { h.scope.aclGeneration-- },
		"wrong epoch": func(h *preservationTree) { h.scope.epoch.incarnation-- },
		"lost file":   func(h *preservationTree) { h.rows = h.rows[:8] },
		"renamed":     func(h *preservationTree) { h.rows[8].name = "c" },
		"moved":       func(h *preservationTree) { h.rows[8].parent = 10; h.rows[8].parentGeneration = 101 },
		"replaced":    func(h *preservationTree) { h.rows[8].generation++ },
		"owner":       func(h *preservationTree) { h.rows[8].uid++ },
		"group":       func(h *preservationTree) { h.rows[8].gid++ },
		"contents":    func(h *preservationTree) { h.rows[8].content[0]++ },
		"permissions": func(h *preservationTree) { h.rows[8].acl[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := recoveryCase(t, removeAccess)
			r, ok := o.review(removeAccess, 10, s)
			change(&f.evidence.tree)
			if !ok || o.confirm(r) != accessUncertain || f.store.writes != 4 || f.lifecycle.phase != reconcile {
				t.Fatal("unsafe completion")
			}
			report, ok := f.restart(t).reconcile()
			if !ok || !report.blocked || !report.possibleExposure || report.phase != "removing" || f.calls != 1 {
				t.Fatal("lost hold")
			}
		})
	}
}

func TestRemovalPreservationHandles(t *testing.T) {
	p, b := removalWorkflowCase(t)
	for _, a := range b.evidence.activity {
		a.handles[2].record.file = 81
	}
	b.evidence.finalActivity.handles[2].record.file = 81
	if p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("unlisted file")
	}
}

func TestRemovalPreservationBounds(t *testing.T) {
	p, b := removalWorkflowCase(t)
	h := &b.before
	for len(h.rows) < 4096 {
		o := h.rows[6]
		o.id = uint64(100 + len(h.rows))
		if len(h.rows) > 9 {
			o.parent = o.id - 1
			o.parentGeneration = 7
		}
		o.name = fmt.Sprint(o.id)
		h.rows = append(h.rows, o)
	}
	b.request.treeDigest = h.index().digest()
	b.evidence.filesystems = b.stageFiles(*h)
	for i := range b.evidence.filesystems {
		slices.Reverse(b.evidence.filesystems[i].tree.rows)
		slices.Reverse(b.evidence.filesystems[i].objects[:])
	}
	b.evidence.tree.rows = slices.Clone(h.rows)
	slices.Reverse(b.evidence.tree.rows)
	if p.removeLocal(b.request) != removalComplete {
		t.Fatal("unordered deep tree")
	}
	o := h.rows[6]
	o.id = 9000
	o.name = "another"
	h.rows = append(h.rows, o)
	if h.index().digest() != [32]byte{} {
		t.Fatal("unbounded")
	}
}

func TestRemovalPreservationCallbacks(t *testing.T) {
	p, b := removalWorkflowCase(t)
	b.adjustTree = func(*preservationTree) {
		if b.store.writes == 4 {
			b.extra = true
		}
	}
	if p.removeLocal(b.request) != removalUncertain || b.calls != 0 {
		t.Fatal("membership changed during inventory collection")
	}
	p, b = removalWorkflowCase(t)
	b.effective = lookupHook{b.effective, func() { b.before.rows[8].uid++ }}
	if p.removeLocal(b.request) != removalRefused || b.calls != 0 {
		t.Fatal("inventory changed during membership check")
	}
}

func TestRemovalPreservationRootGroup(t *testing.T) {
	p, b := removalWorkflowCase(t)
	b.before.rows[0].gid++
	b.evidence.tree.rows[0].gid++
	b.request.treeDigest = b.before.index().digest()
	if p.removeLocal(b.request) != removalRefused || b.calls != 0 || b.store.writes != 3 {
		t.Fatal("inventory contradicted reviewed root group")
	}
}
