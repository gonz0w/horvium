// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func changeAfterGrant(f *localFixture, kind string) {
	start := f.reads
	addOther(f)
	f.during = func(i int) {
		if i != start+2 {
			return
		}
		adjust := f.adjustMappings
		switch kind {
		case "membership":
			f.members.users = slices.Clone(f.members.users)
			f.members.users[1].shell = "/bin/sh"
		case "mapping":
			f.adjustMappings = nil
		case "binding":
			f.adjustMappings = func(h *smbInventory) {
				adjust(h)
				h.active[2].binding.generation++
			}
		case "equivalent":
			f.members.users = slices.Clone(f.members.users)
			slices.Reverse(f.members.users)
			f.adjustMappings = func(h *smbInventory) {
				adjust(h)
				slices.Reverse(h.mappings)
				slices.Reverse(h.active)
				h.active[0].label = 99
			}
		}
	}
}

func TestRecoveryInventoryComparison(t *testing.T) {
	for _, kind := range []string{"membership", "mapping", "binding", "equivalent"} {
		t.Run(kind, func(t *testing.T) {
			o, f, _ := recoveryCase(t, rotateAccess)
			changeAfterGrant(f.localFixture, kind)
			writes, steps := f.store.writes, f.steps
			r, ok := o.reconcile()
			if kind == "equivalent" {
				if !ok || r.accessRun == 0 || r.blocked || f.store.writes != writes {
					t.Fatal("equivalent inventory refused", r)
				}
				return
			}
			if !ok || r.phase != "suspended" || !r.possibleExposure || r.failure.Check != failedPreconditions || f.checks.reads != 0 || f.store.writes != writes+1 || f.steps != steps {
				t.Fatal("inconsistent recovery", r)
			}
		})
	}
}

func TestRecoveryInventoryCatalog(t *testing.T) {
	_, f, _ := recoveryCase(t, rotateAccess)
	c, src, d, _ := startupCase(f)
	changeAfterGrant(f.localFixture, "membership")
	var owner operationOwner
	got := owner.start(c, src)
	if got.blocked || !got.possibleExposure || got.installations[42].report.phase != "suspended" || d.acks != 1 || f.checks.reads != 0 {
		t.Error("startup did not suspend")
	}
	for _, audit := range []bool{true, false} {
		active, _, h, cat := readinessCase(t, rotateAccess)
		changeAfterGrant(h.localFixture, "binding")
		reads := h.checks.reads
		var result liveResult
		if audit {
			result = active.auditAccess(cat, nil)
		} else {
			result = active.reconcileAll(cat)
		}
		r := result.reports[42]
		if result.blocked || !result.possibleExposure || r.failure.Check != failedPreconditions || !r.blocked || r.accessRun != 0 || h.checks.reads != reads ||
			audit && (r.phase != "complete" || h.dir.events != "") || !audit && r.phase != "suspended" {
			t.Errorf("audit=%t result=%v", audit, result)
		}
	}
}

func TestRecoveryInventoryFinalAdmission(t *testing.T) {
	for _, phase := range []string{"empty", "prior", "desired", "populated", "held"} {
		t.Run(phase, func(t *testing.T) {
			action := prepareAccess
			if phase == "populated" || phase == "held" {
				action = rotateAccess
			}
			owner, op, f, c := readinessCase(t, action)
			if action == prepareAccess {
				f.skip, f.writeLost = phase == "prior", phase != "empty"
				p, ok := op.review(action, 10, f.request.selection)
				if !ok || op.confirm(p) == accessRefused {
					t.Fatal("prepare")
				}
			} else if phase == "held" {
				f.extra = true
				if r, ok := op.reconcile(); !ok || r.phase != "suspended" {
					t.Fatal("hold")
				}
				f.extra = false
			}
			c.pins[0].head = f.dir.pin
			events, steps := f.dir.events, f.steps
			var first *activeBinding
			f.adjustMappings = func(h *smbInventory) {
				if first == nil {
					first = &h.active[0]
				}
			}
			pin := c.pinned
			c.pinned = func(rev uint64, p []installationPin) bool {
				if first != nil {
					first.binding.generation++
				}
				return pin(rev, p)
			}
			got := owner.reconcileAll(c)
			if first == nil || !got.blocked || !got.possibleExposure || got.reports != nil || f.dir.events != events || f.steps != steps {
				t.Fatal("late change", first != nil, got)
			}
		})
	}
}
