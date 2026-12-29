// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestInterruptedTreeBeforeContainment(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f := interruptedCase(t, action)
		f.state = observedDisabled
		f.before.rows[8].content[0]++
		if r, ok := o.reconcile(); !ok || !r.blocked || !r.possibleExposure || r.interrupted.run != 0 {
			t.Fatal("accepted changed tree during recovery", action, r)
		}
	}
}

func (f *recoveryFixture) originalPermissions(scope sampleScope) removalReview {
	b := f.request.baseline
	for i := range b.objects {
		b.objects[i].scope = scope
	}
	return b
}

func (f *recoveryFixture) livePermissions(scope sampleScope, acl rootACL, withdrawn bool) removalSnapshot {
	b := f.originalPermissions(scope)
	if withdrawn {
		b.objects = f.removalBackend.evidence.after.objects
		for i := range b.objects {
			b.objects[i].scope = scope
		}
	}
	slices.Reverse(b.objects[:])
	return removalSnapshot{acl, b.objects[:], b.controls}
}

func TestHeldPermissionStates(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f := isolationCase(t, action)
		end := observedSuccessor
		if action == removeAccess {
			end = observedWithdrawal
		}
		writes := f.store.writes
		for _, state := range []interruptedState{observedPrior, observedDisabled, end} {
			f.state = state
			for name, change := range map[string]func(*interruptedSamples){
				"root": func(v *interruptedSamples) {
					for i, row := range v.objects {
						if row.parent == 0 {
							v.objects[i].group ^= dirRights
						}
					}
				},
				"child":     func(v *interruptedSamples) { v.objects[0].inherited = 0 },
				"decisions": func(v *interruptedSamples) { v.objects[0].checks.outsider.denied = 0 },
				"scope":     func(v *interruptedSamples) { v.objects[0].scope.run-- },
				"duplicate": func(v *interruptedSamples) { v.objects[0] = v.objects[1] },
				"missing":   func(v *interruptedSamples) { v.objects = nil },
				"namespace": func(v *interruptedSamples) { v.controls.namespace[0]++ },
				"tree":      func(v *interruptedSamples) { v.tree.scope.epoch.incarnation++ },
				"lookup": func(v *interruptedSamples) {
					v.effective = lookupHook{v.effective, func() { v.objects[1].complete = false }}
				},
			} {
				f.duringRead = change
				r, ok := o.inspectContainment()
				if !ok || !r.possibleExposure || !r.blocked || r.interrupted.run != 0 || r.containmentRun != 0 || f.store.writes != writes {
					t.Fatal(action, state, name, r)
				}
			}
			f.duringRead = nil
			if r, ok := o.inspectContainment(); !ok || r.interrupted.state != state || r.containmentRun != f.run || !r.blocked || !r.possibleExposure {
				t.Fatal("fresh evidence", action, state, r)
			}
		}
	}
}

func TestHeldPermissionControls(t *testing.T) {
	o, f := isolationCase(t, removeAccess)
	f.state = observedWithdrawal
	f.adjust = func(c *interruptedControls) { c.permissions.objects[2].complete = false }
	if r, ok := o.reconcile(); !ok || f.reads != 0 || r.interrupted.run != 0 || !r.possibleExposure {
		t.Fatal("invalid original", r)
	}
	f.adjust = nil
	f.run--
	if r, ok := o.reconcile(); !ok || f.reads != 0 || r.interrupted.run != 0 {
		t.Fatal("replayed", r)
	}
	f.alterPins = func(p *isolationPins) { p.controls.treeDigest[0]++ }
	if r, ok := o.inspectContainment(); !ok || f.checks != 1 || r.interrupted.state != observedWithdrawal || r.containmentRun != 0 || !r.possibleExposure {
		t.Fatal("conflicting pins", r)
	}
}

func TestSuspendedObjectPermissions(t *testing.T) {
	for _, rotated := range []bool{false, true} {
		o, f := containmentCase(t, rotated)
		f.adjustGrant = func(c *suspendedControls) { c.permissions.objects[1].scope.run-- }
		if r, ok := o.inspectContainment(); !ok || f.reads != 0 || r.containmentRun != 0 || !r.possibleExposure {
			t.Fatal("stale controls", r)
		}
		f.adjustGrant = nil
		for name, change := range map[string]func(*suspendedSamples){
			"child":     func(v *suspendedSamples) { v.objects[0].user = 0 },
			"short":     func(v *suspendedSamples) { v.objects = v.objects[:5] },
			"ACL":       func(v *suspendedSamples) { v.controls.childACLs[0]++ },
			"ownership": func(v *suspendedSamples) { v.objects[2].ownerUID++ },
		} {
			f.sampleGrant = change
			if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || !r.possibleExposure || !r.blocked {
				t.Fatal(name, r)
			}
		}
	}
}

func TestHeldTreeDisagreement(t *testing.T) {
	o, f := isolationCase(t, rotateAccess)
	f.state = observedSuccessor
	other := f.before
	other.rows = slices.Clone(other.rows)
	other.rows[8].name = "unrelated-renamed"
	digest := other.index().digest()
	if digest == [32]byte{} || digest == f.request.treeDigest {
		t.Fatal("fixture")
	}
	f.alterPins = func(p *isolationPins) { p.controls.treeDigest = digest }
	f.alterProof = func(p *isolationProof) { p.samples.tree.rows = other.rows }
	if r, ok := o.inspectContainment(); !ok || r.interrupted.state != observedSuccessor || r.containmentRun != 0 || !r.blocked || !r.possibleExposure {
		t.Fatal("different valid trees", r)
	}
}

func TestHeldPermissionsCatalogCallback(t *testing.T) {
	owner, f, _, c, src := releasedSuspension(t, false)
	var row *accessSample
	f.sampleGrant = func(v *suspendedSamples) { row = &v.objects[1] }
	pin := c.pinned
	c.pinned = func(rev uint64, p []installationPin) bool {
		if row != nil {
			row.complete = false
			row = nil
		}
		return pin(rev, p)
	}
	got := owner.catalogContainment(c, src)
	if !got.blocked || !got.possibleExposure || got.reports != nil || owner.released[42].lastAccessRun != 91 {
		t.Fatal("partial catalog", got)
	}
}
