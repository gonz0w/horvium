// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestTerminalPermissionEvidence(t *testing.T) {
	for name, change := range map[string]func(*removalReview){
		"root grant":  func(x *removalReview) { x.acl.root = dirRights },
		"inheritance": func(x *removalReview) { x.acl.childFiles = fileRights },
		"duplicate":   func(x *removalReview) { x.objects[0] = x.objects[1] },
		"contents":    func(x *removalReview) { x.objects[2].content[0]++ },
	} {
		o, f := completedRemoval(t)
		change(&f.evidence.after)
		r, ok := o.reconcile()
		if !ok || !r.blocked || !r.possibleExposure || r.removalRun != 0 || r.phase != "removed" {
			t.Fatal(name, r)
		}
	}
}

func TestTerminalOriginalPermissions(t *testing.T) {
	o, f := completedRemoval(t)
	f.removed.control = func(c *removedControls) {
		c.request.baseline.objects[1].complete = false
	}
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || !r.blocked || r.removalRun != 0 || f.removed.reads != 0 {
		t.Fatal("collected against invalid baseline", r)
	}
	f.removed.run--
	f.removed.control = nil
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || f.removed.reads != 0 {
		t.Fatal("replayed rejected run", r)
	}
}

func TestTerminalPermissionRestartAndLive(t *testing.T) {
	_, f := completedRemoval(t)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	f.removed.sample = func(v *removedSamples) { v.after.objects[1].scope.run-- }
	start := owner.start(c, src)
	r := start.installations[42].report
	if start.blocked || !start.possibleExposure || !r.blocked || r.removalRun != 0 {
		t.Fatal("stale restart", r)
	}
	for name, change := range map[string]func(*removedSamples){
		"missing":    func(v *removedSamples) { v.after.objects = v.after.objects[:5] },
		"extra":      func(v *removedSamples) { v.after.objects = append(v.after.objects, v.after.objects[0]) },
		"guest":      func(v *removedSamples) { v.after.objects[1].guest = readFile },
		"generation": func(v *removedSamples) { v.after.acl.generation-- },
		"decisions":  func(v *removedSamples) { v.after.objects[2].checks.outsider.denied = 0 },
		"root": func(v *removedSamples) {
			for i, row := range v.after.objects {
				if row.parent == 0 {
					v.after.objects[i].user = dirRights
				}
			}
		},
	} {
		f.removed.sample = change
		got := owner.reconcileAll(c)
		if got.blocked || !got.possibleExposure || !got.reports[42].blocked || got.reports[42].removalRun != 0 {
			t.Fatal(name, got)
		}
	}
	f.removed.sample = func(v *removedSamples) { slices.Reverse(v.after.objects) }
	if got := owner.reconcileAll(c); got.blocked || got.possibleExposure || got.reports[42].removalRun != f.removed.run || d.events != "" || f.calls != 1 {
		t.Fatal("fresh reordered proof", got)
	}
}

type terminalCallbackFixture struct {
	*recoveryFixture
	after func()
}

func (f *terminalCallbackFixture) recoveryAuthority(id, operation uint64) (permissionAuthority, uint64) {
	if f.after != nil {
		f.after()
		f.after = nil
	}
	return f.recoveryFixture.recoveryAuthority(id, operation)
}

func TestTerminalPermissionCallbacks(t *testing.T) {
	for _, repair := range []bool{false, true} {
		_, b := completedRemoval(t)
		f := &terminalCallbackFixture{recoveryFixture: b}
		o, ok := openOperator(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		f.removed.sample = func(v *removedSamples) {
			row := &v.after.objects[0]
			row.complete = !repair
			f.after = func() { row.complete = repair }
		}
		if r, ok := o.reconcile(); !ok || f.after != nil || !r.possibleExposure || !r.blocked || r.removalRun != 0 {
			t.Fatal("borrowed evidence", repair, r)
		}
	}
}

func TestTerminalCatalogPermissions(t *testing.T) {
	owner, op, f, c := readinessCase(t, removeAccess)
	p, ok := op.review(removeAccess, 10, f.request.selection)
	if !ok || op.confirm(p) != accessRemoved || !op.release() {
		t.Fatal("remove")
	}
	c.pins[0].head = f.dir.pin
	src := []installationSource{{42, f, f.dir}}
	f.removed.run = f.checks.run
	events := f.dir.events
	var row *accessSample
	f.removed.sample = func(v *removedSamples) { row = &v.after.objects[3] }
	pin := c.pinned
	c.pinned = func(rev uint64, pins []installationPin) bool {
		if row != nil {
			row.ownerUID++
			row = nil
		}
		return pin(rev, pins)
	}
	got := owner.auditAccess(c, src)
	if !got.blocked || !got.possibleExposure || got.reports != nil || owner.released[42].lastAccessRun != f.removed.run || f.dir.events != events {
		t.Fatal("partial audit", got)
	}
}
