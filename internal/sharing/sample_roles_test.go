// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestSampleRolesHeld(t *testing.T) {
	checkHeldRoles(t, func(grantee, _ *roleInventory) *roleInventory { return grantee })
}

func TestSampleRolesOutage(t *testing.T) {
	for _, mode := range []string{"one", "all", "late", "order"} {
		owner, _, f, c := readinessCase(t, rotateAccess)
		requestOutage(f.recoveryFixture)
		supply := f.checks.during
		var role *roleDefinition
		if mode != "all" {
			f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 0, 0) }
		}
		f.checks.during = func(v *recoverySamples) {
			supply(v)
			for i, step := range v.continuity {
				h := &step.identity.roles
				nestedRoles(h, 0, 0)
				if mode == "one" && i == 3 {
					h.links = h.links[1:]
				}
				slices.Reverse(h.principals)
				slices.Reverse(h.links)
				slices.Reverse(h.roles)
				role = &h.roles[0]
			}
		}
		pin := c.pinned
		c.pinned = func(rev uint64, p []installationPin) bool {
			if mode == "late" && role != nil {
				role.ref.generation++
			}
			return pin(rev, p)
		}
		got := owner.auditAccess(c, nil)
		r := got.reports[42]
		if got.possibleExposure != (mode != "order") || got.blocked != (mode == "late") || got.blocked && got.reports != nil || (r.continuityRun != 0) != (mode == "order") || f.dir.events != "" {
			t.Error(mode, got)
		}
	}
}

func TestSampleRolesWithdrawal(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for i := range 6 {
			o, f, s := operatorCase(t, action)
			p, ok := o.review(action, 10, s)
			if !ok {
				t.Fatal("review")
			}
			if i < 5 {
				nestedRoles(&f.evidence.identities[i].roles, 0, 0)
			} else if action == removeAccess {
				nestedRoles(&f.evidence.roles, 0, 0)
			} else {
				f.duringCutover = func(*cutoverProof) { f.evidence.identities[2].roles.principals[0].generation++ }
			}
			if o.confirm(p) != accessUncertain || f.store.writes != 4 || f.lifecycle.phase != reconcile || o.confirm(p) != accessRefused || i < 5 && f.replacementCalls != 0 {
				t.Error(action, i)
			}
		}
	}
}

func TestSampleRolesFinal(t *testing.T) {
	for _, mode := range []string{"rotation", "removal", "final"} {
		p, f := rotationCase(t)
		p.journal.afterPublish = func() bool {
			if f.store.writes == 5 {
				h := &f.evidence.identities[1].roles
				if mode == "final" {
					h = &f.evidence.roles
				}
				h.principals[0].generation++
			}
			return true
		}
		if mode == "rotation" {
			if p.rotateLocal(f.approved) != rotationUncertain || p.journal.current.Phase != "rotated" || p.rotateLocal(f.approved) != rotationRefused {
				t.Error(mode)
			}
		} else if p.removeLocal(f.request) != removalUncertain || p.journal.current.Phase != "removed" || p.removeLocal(f.request) != removalRefused {
			t.Error(mode)
		}
		if f.lifecycle.phase != reconcile || p.owner != nil || f.store.writes != 5 || f.calls+f.retiredCalls != 1 {
			t.Error("hold", mode)
		}
	}
}

// A fresh inspection has no durable copy of an earlier run's graph.
// Require a full independent comparison without carrying forward approval.
func TestSampleRolesIndependentRuns(t *testing.T) {
	suspended, hold := containmentCase(t, true)
	removed, terminal := completedRemoval(t)
	for _, slot := range []int{0, 1} {
		hold.sampleGrant = func(v *suspendedSamples) { nestedRoles(&v.identity.roles, slot, 0) }
		terminal.removed.sample = func(v *removedSamples) { nestedRoles(&v.identities.roles, slot, 0) }
		if r, ok := suspended.inspectContainment(); !ok || !r.blocked || !r.possibleExposure || r.containmentRun != hold.run {
			t.Fatal("suspension", slot, r)
		}
		if r, ok := removed.reconcile(); !ok || !r.blocked || r.possibleExposure || r.removalRun != terminal.removed.run {
			t.Fatal("removal", slot, r)
		}
	}
}
