// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestInterruptedFilesystem(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f := isolationCase(t, action)
		end := observedSuccessor
		if action == removeAccess {
			end = observedWithdrawal
		}
		writes := f.store.writes
		for _, state := range []interruptedState{observedPrior, observedDisabled, end} {
			f.state = state
			f.duringRead = func(v *interruptedSamples) { v.target.mounts[0].generation++ }
			if r, ok := o.reconcile(); !ok || r.interrupted != (interruptedObservation{}) || !r.blocked || !r.possibleExposure {
				t.Fatal("remount", action, state, r)
			}
			f.duringRead = func(v *interruptedSamples) { v.target.stage = denialVerified }
			if r, ok := o.inspectContainment(); !ok || r.interrupted.run != 0 || r.containmentRun != 0 || !r.possibleExposure {
				t.Fatal("wrong stage", action, state, r)
			}
			f.duringRead = nil
			f.alterProof = func(v *isolationProof) { v.samples.target.scope.run-- }
			if r, ok := o.inspectContainment(); !ok || r.interrupted.state != state || r.containmentRun != 0 || !r.blocked || !r.possibleExposure {
				t.Fatal("lost separate diagnosis", action, state, r)
			}
			f.alterProof = nil
		}
		if f.store.writes != writes {
			t.Fatal("published result")
		}
	}
}

func TestSuspendedFilesystem(t *testing.T) {
	o, f := containmentCase(t, true)
	writes := f.store.writes
	f.adjust = func(c *containmentControls) { c.treeDigest = [32]byte{} }
	if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || f.reads != 0 {
		t.Fatal("missing digest")
	}
	f.adjust = nil
	for name, change := range map[string]func(*containmentSamples){
		"stale target": func(v *containmentSamples) { v.target.scope.run-- },
		"overlap": func(v *containmentSamples) {
			v.target.exportCount = 1
			v.target.exports[0] = exportRecord{31, 32, "/fixture/files"}
		},
		"mount":      func(v *containmentSamples) { v.target.mounts[0].generation++ },
		"underlay":   func(v *containmentSamples) { v.target.dataset.underlayInaccessible = false },
		"partial":    func(v *containmentSamples) { v.tree.complete = false },
		"scope":      func(v *containmentSamples) { v.tree.scope.epoch.incarnation-- },
		"owner":      func(v *containmentSamples) { v.tree.rows[0].uid++ },
		"generation": func(v *containmentSamples) { v.tree.rows[1].generation++ },
		"child ACL":  func(v *containmentSamples) { v.tree.rows[2].acl[0]++ },
		"handle":     func(v *containmentSamples) { v.tree.rows[7].content[0]++ },
		"unrelated":  func(v *containmentSamples) { v.tree.rows[8].name = "changed" },
	} {
		f.duringCheck = change
		r, ok := o.inspectContainment()
		if !ok || r.containmentRun != 0 || !r.blocked || !r.possibleExposure || o.lastAccessRun != f.run {
			t.Fatal(name, r)
		}
	}
	f.duringCheck = func(v *containmentSamples) { slices.Reverse(v.tree.rows) }
	if r, ok := o.inspectContainment(); !ok || r.containmentRun != f.run || !r.blocked || !r.possibleExposure || f.store.writes != writes {
		t.Fatal("reordered", r)
	}
}

type treeCallbackFixture struct {
	*containmentFixture
	after func()
}

func (f *treeCallbackFixture) recoveryAuthority(id, operation uint64) (permissionAuthority, uint64) {
	if f.after != nil {
		f.after()
		f.after = nil
	}
	return f.recoveryFixture.recoveryAuthority(id, operation)
}

func TestSuspendedTreeCallbacks(t *testing.T) {
	for _, repair := range []bool{false, true} {
		_, b := containmentCase(t, false)
		f := &treeCallbackFixture{containmentFixture: b}
		o, ok := openOperator(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		f.duringCheck = func(v *containmentSamples) {
			row := &v.tree.rows[8]
			if repair {
				row.uid++
			}
			f.after = func() {
				if repair {
					row.uid--
				} else {
					row.uid++
				}
			}
		}
		if r, ok := o.inspectContainment(); !ok || f.after != nil || r.containmentRun != 0 || !r.possibleExposure {
			t.Fatal("borrowed tree", repair, r)
		}
	}
	owner, f, _, c, src := releasedSuspension(t, false)
	var row *preservedObject
	f.duringCheck = func(v *containmentSamples) { row = &v.tree.rows[7] }
	pin := c.pinned
	c.pinned = func(rev uint64, p []installationPin) bool {
		if row != nil {
			row.content[0]++
			row = nil
		}
		return pin(rev, p)
	}
	got := owner.catalogContainment(c, src)
	if !got.blocked || !got.possibleExposure || got.reports != nil || owner.released[42].lastAccessRun != 91 {
		t.Fatal("partial catalog", got)
	}
}

func TestSuspendedTreeIndependentControls(t *testing.T) {
	for name, change := range map[string]func([]preservedObject){
		"root":       func(rows []preservedObject) { rows[0].gid++ },
		"handle":     func(rows []preservedObject) { rows[7].content[0]++ },
		"known ACL":  func(rows []preservedObject) { rows[1].acl[0]++ },
		"known name": func(rows []preservedObject) { rows[1].name = "renamed" },
	} {
		o, f := containmentCase(t, false)
		f.adjust = func(c *containmentControls) {
			tree := f.before
			tree.rows = slices.Clone(tree.rows)
			change(tree.rows)
			c.treeDigest = tree.index().digest()
			if c.treeDigest == [32]byte{} {
				t.Fatal(name, "invalid fixture")
			}
		}
		f.duringCheck = func(v *containmentSamples) { change(v.tree.rows) }
		if r, ok := o.inspectContainment(); !ok || f.reads != 1 || r.containmentRun != 0 || !r.possibleExposure {
			t.Fatal(name, r)
		}
	}
}
