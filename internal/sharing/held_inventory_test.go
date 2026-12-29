// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type heldAuthority struct {
	*isolationFixture
	onAuthority func()
}

func (h *heldAuthority) recoveryAuthority(id, operation uint64) (permissionAuthority, uint64) {
	if h.onAuthority != nil {
		h.onAuthority()
		h.onAuthority = nil
	}
	return h.recoveryFixture.recoveryAuthority(id, operation)
}

func TestHeldInventoryInterrupted(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for _, inspect := range []bool{false, true} {
			for _, mode := range []string{"before", "during", "late", "equivalent"} {
				_, f := isolationCase(t, action)
				f.state = observedSuccessor
				if action == removeAccess {
					f.state = observedWithdrawal
				}
				h := &heldAuthority{isolationFixture: f}
				o, ok := openOperator(h, f.store, 42, f.store.head())
				if !ok {
					t.Fatal("open")
				}
				var original *smbMapping
				f.adjust = func(c *interruptedControls) {
					original = &c.mappings.mappings[0]
					if mode == "before" {
						h.onAuthority = func() { c.members.users[1].generation++ }
					}
				}
				f.duringRead = func(v *interruptedSamples) {
					switch mode {
					case "during":
						original.enabled = !original.enabled
					case "late":
						h.onAuthority = func() { v.mappings.active[0].label = 999 }
					case "equivalent":
						slices.Reverse(v.members.users)
						v.mappings.active[0].label = 999
					}
				}
				run := o.reconcile
				if inspect {
					run = o.inspectContainment
				}
				head := f.store.head()
				r, ok := run()
				want := mode == "equivalent"
				if !ok || !r.blocked || !r.possibleExposure || (r.interrupted.run != 0) != want || (r.containmentRun != 0) != (want && inspect) || (f.reads == 0) != (mode == "before") || f.store.head() != head || o.lastAccessRun != f.run {
					t.Errorf("action=%v inspect=%t mode=%s reads=%d report=%v", action, inspect, mode, f.reads, r)
				}
			}
		}
	}
}

func TestHeldInventoryControls(t *testing.T) {
	o, f := containmentCase(t, true)
	var row *activeBinding
	f.adjustGrant = func(c *suspendedControls) { row = &c.mappings.active[0] }
	f.sampleGrant = func(*suspendedSamples) { row.label = 999 }
	if r, ok := o.inspectContainment(); !ok || !r.blocked || !r.possibleExposure || r.containmentRun != 0 || f.reads != 1 {
		t.Error("suspension", r)
	}
	op, b := completedRemoval(t)
	b.removed.control = func(c *removedControls) {
		c.mappings.active = slices.Clone(c.mappings.active)
		row = &c.mappings.active[0]
	}
	b.removed.sample = func(*removedSamples) { row.label = 999 }
	if r, ok := op.reconcile(); !ok || !r.blocked || !r.possibleExposure || r.removalRun != 0 || b.removed.reads != 1 {
		t.Error("terminal", r)
	}
}

func TestHeldInventoryCatalog(t *testing.T) {
	for _, original := range []bool{true, false} {
		owner, f, _, c, src := releasedSuspension(t, false)
		var row *activeBinding
		if original {
			f.adjustGrant = func(x *suspendedControls) { row = &x.mappings.active[0] }
		} else {
			f.sampleGrant = func(x *suspendedSamples) { row = &x.identity.mappings.active[0] }
		}
		changeHeldLabel(&c, &row)
		if got := owner.catalogContainment(c, src); row == nil || !got.blocked || !got.possibleExposure || got.reports != nil {
			t.Errorf("containment original=%t result=%v", original, got)
		}

		active, op, b, cat := readinessCase(t, removeAccess)
		p, ok := op.review(removeAccess, 10, b.request.selection)
		if !ok || op.confirm(p) != accessRemoved {
			t.Fatal("remove")
		}
		cat.pins[0].head = b.dir.pin
		b.removed.run = b.checks.run
		events := b.dir.events
		row = nil
		if original {
			b.removed.control = func(x *removedControls) { row = &x.mappings.active[0] }
		} else {
			b.removed.sample = func(x *removedSamples) { row = &x.identities.finalDisposition.inventory.active[0] }
		}
		changeHeldLabel(&cat, &row)
		if got := active.auditAccess(cat, nil); row == nil || !got.blocked || !got.possibleExposure || got.reports != nil || b.dir.events != events {
			t.Errorf("audit original=%t result=%v", original, got)
		}
	}
}

func changeHeldLabel(c *startupCatalog, row **activeBinding) {
	pin := c.pinned
	c.pinned = func(rev uint64, p []installationPin) bool {
		if *row != nil {
			(*row).label = 999
		}
		return pin(rev, p)
	}
}
