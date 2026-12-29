// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestRotationUnopenedFileContent(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) {
		for i, row := range v.access.tree {
			if row.kind == fileSample && row.id != b.approved.target.file && row.id != b.approved.control.control {
				v.access.tree[i].content[0]++
				return
			}
		}
		t.Fatal("missing independent file")
	}
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
		t.Fatal("published rotation with changed file contents")
	}
}

func (b *rotationFixture) pinRotationTree() {
	h := fixtureAccessInventory(b.before, b.approved.control)
	b.rotationInventory = h
	b.approved.control.treeDigest = h.index().digest()
}

func fixtureAccessInventory(h preservationTree, c accessControl) preservationTree {
	h.rows = slices.Clone(h.rows)
	for i := range h.rows {
		row := &h.rows[i]
		if row.id == c.control {
			row.name, row.acl, row.content = c.denial.name, c.controlACL, c.controlContent
			sibling := *row
			sibling.id, sibling.generation, sibling.name = c.target, c.targetGeneration, c.targetName
			sibling.acl, sibling.content = c.targetACL, c.targetContent
			h.rows = append(h.rows, sibling)
		}
	}
	return h
}

func (b *rotationFixture) rotationTree(r rotationRequest) preservationTree {
	if r != b.approved {
		return preservationTree{}
	}
	if b.adjustInventory != nil {
		b.adjustInventory(&b.rotationInventory)
	}
	return b.rotationInventory
}

func TestRotationTreeReview(t *testing.T) {
	for name, change := range map[string]func(*rotationFixture){
		"missing":         func(b *rotationFixture) { b.rotationInventory.complete = false },
		"root":            func(b *rotationFixture) { b.rotationInventory.rows[0].gid++ },
		"handle":          func(b *rotationFixture) { b.rotationInventory.rows[1].content[0]++ },
		"known name":      func(b *rotationFixture) { b.rotationInventory.rows[5].name = "wrong" },
		"restricted ACL":  func(b *rotationFixture) { b.rotationInventory.rows[9].acl[0]++ },
		"renamed sibling": func(b *rotationFixture) { b.rotationInventory.rows[9].name = "other" },
		"not siblings": func(b *rotationFixture) {
			b.rotationInventory.rows[9].parent = 10
			b.rotationInventory.rows[9].parentGeneration = 101
		},
		"exchange": func(b *rotationFixture) { b.approved.control.exchange.files[0].id = 90 },
		"nested":   func(b *rotationFixture) { b.approved.control.nested[1].inner.id = 70 },
		"lock":     func(b *rotationFixture) { b.approved.control.contention.trials[0].file.id = 90 },
	} {
		o, b, s := operatorCase(t, rotateAccess)
		change(b.rotationFixture)
		b.approved.control.treeDigest = b.rotationInventory.index().digest()
		if _, ok := o.review(rotateAccess, 10, s); ok || b.store.writes != 3 || b.retiredCalls != 0 {
			t.Fatal(name)
		}
	}
}

func TestRotationTreeBoundaries(t *testing.T) {
	for _, afterIntent := range []bool{false, true} {
		p, b := rotationCase(t)
		reads := 0
		b.adjustInventory = func(h *preservationTree) {
			reads++
			if (reads == 2) == afterIntent {
				h.rows[8].name = "changed"
			}
		}
		got := p.rotateLocal(b.approved)
		if b.retiredCalls != 0 || b.replacementCalls != 0 || afterIntent && (got != rotationUncertain || b.store.writes != 4) || !afterIntent && (got != rotationRefused || b.store.writes != 3) {
			t.Fatal(afterIntent, got)
		}
	}
	p, b := rotationCase(t)
	b.beforeReplacement = func() { b.rotationInventory.rows[7].content[0]++ }
	if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 0 || b.lifecycle.phase != reconcile {
		t.Fatal("borrowed tree")
	}
}

func TestRotationPreservedCutover(t *testing.T) {
	for name, change := range map[string]func(*rotationFixture, *cutoverProof){
		"scope":      func(_ *rotationFixture, v *cutoverProof) { v.access.inventory.scope.epoch.incarnation-- },
		"unrelated":  func(_ *rotationFixture, v *cutoverProof) { v.access.inventory.rows[8].name = "renamed" },
		"handle":     func(_ *rotationFixture, v *cutoverProof) { v.access.inventory.rows[7].content[0]++ },
		"restricted": func(_ *rotationFixture, v *cutoverProof) { v.access.inventory.rows[9].acl[0]++ },
		"lookup": func(b *rotationFixture, v *cutoverProof) {
			b.localFixture.during = func(int) { v.access.inventory.rows[8].uid++ }
		},
	} {
		p, b := rotationCase(t)
		b.duringCutover = func(v *cutoverProof) { change(b, v) }
		if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 || b.open(t).rotateLocal(b.approved) != rotationRefused || b.replacementCalls != 1 {
			t.Fatal(name)
		}
	}
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { slices.Reverse(v.access.inventory.rows) }
	if p.rotateLocal(b.approved) != rotationComplete {
		t.Fatal("reordered")
	}
}

func TestRotationIndependentTreeControls(t *testing.T) {
	o, b, s := operatorCase(t, rotateAccess)
	preview, ok := o.review(rotateAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	b.rotationInventory.rows[8].name = "new"
	b.approved.control.treeDigest = b.rotationInventory.index().digest()
	if o.confirm(preview) != accessRefused || b.retiredCalls != 0 || b.store.writes != 3 {
		t.Fatal("changed approval")
	}

	p, f := rotationCase(t)
	f.rotationInventory.rows[7].generation++
	f.approved.control.treeDigest = f.rotationInventory.index().digest()
	if p.rotateLocal(f.approved) != rotationUncertain || f.retiredCalls != 1 || f.replacementCalls != 0 || f.lifecycle.phase != reconcile {
		t.Fatal("uncorroborated second handle")
	}

	p, f = rotationCase(t)
	f.approved.control.nested[0].inner.id = f.approved.control.exchange.files[0].id
	if p.rotateLocal(f.approved) != rotationRefused || f.store.writes != 3 {
		t.Fatal("temporary ID reuse")
	}
}
