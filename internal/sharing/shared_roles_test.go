// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

// Both graphs independently exclude administration. A shared group or
// role must still have a single definition and set of inherited roles.
func sharedRoles(h *roleInventory) {
	for i, p := range h.principals {
		if p.key.gid == 3001 {
			nestedRoles(h, i, 0)
			return
		}
	}
	panic("missing shared group")
}

func TestSharedRolesPreview(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for _, mode := range []string{"group", "reverse", "generation", "decision", "edge", "order", "private"} {
			o, f, s := operatorCase(t, action)
			f.adjustRoles = sharedRoles
			f.adjustVisitorRoles = func(h *roleInventory) {
				sharedRoles(h)
				switch mode {
				case "group":
					h.links = h.links[1:]
				case "generation":
					h.roles[4].ref.generation++
				case "decision":
					h.roles[4].granted, h.roles[4].denied = 0, allPrivileges
				case "edge":
					h.links = h.links[:4]
				case "order":
					slices.Reverse(h.links)
					slices.Reverse(h.roles)
					slices.Reverse(h.principals)
				case "private":
					h.roles = h.roles[:4]
					h.links = append(h.links, roleAssignment{key: h.principals[0].key, generation: h.principals[0].generation, inherits: h.roles[0].ref})
				}
			}
			if mode == "reverse" {
				f.adjustRoles = nil
			}
			if _, ok := o.review(action, 10, s); ok != (mode == "order" || mode == "private") || f.store.writes != 3 {
				t.Error(action, mode, ok)
			}
		}
	}
}

func TestSharedRolesAudit(t *testing.T) {
	owner, _, f, c := readinessCase(t, rotateAccess)
	reads := f.checks.reads
	f.adjustVisitorRoles = sharedRoles
	if got := owner.auditAccess(c, nil); !got.possibleExposure || got.reports[42].failure.Check != failedDenials || f.checks.reads != reads || f.dir.events != "" {
		t.Error("collected access with conflicting group assignments", got)
	}
}

func TestSharedRolesOutage(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c := f.f.accessControl
	trace := outageTrace(c, &r)
	for _, step := range trace {
		sharedRoles(&step.identity.visitorRoles)
	}
	check := func() bool { return trace.matches(outageControls(), c, f.f.tree.grant, 77, &r) }
	if check() {
		t.Error("accepted conflicting views throughout outage")
	}
	for _, step := range trace {
		sharedRoles(&step.identity.roles)
	}
	if !check() {
		t.Error("consistent shared inheritance")
	}
}

func TestSharedRolesRecovery(t *testing.T) {
	o, f := isolationCase(t, rotateAccess)
	f.state = observedSuccessor
	f.duringRead = func(v *interruptedSamples) { sharedRoles(&v.nonmemberRoles) }
	if r, ok := o.inspectContainment(); !ok || !r.blocked || !r.possibleExposure || r.interrupted.run != 0 || r.containmentRun != 0 {
		t.Error("interrupted", r)
	}
	s, b := containmentCase(t, true)
	b.sampleGrant = func(v *suspendedSamples) { sharedRoles(&v.identity.visitorRoles) }
	if r, ok := s.inspectContainment(); !ok || !r.blocked || !r.possibleExposure || r.containmentRun != 0 {
		t.Error("suspended", r)
	}
	m, g := completedRemoval(t)
	g.removed.sample = func(v *removedSamples) { sharedRoles(&v.identities.roles) }
	if r, ok := m.reconcile(); !ok || !r.blocked || !r.possibleExposure || r.removalRun != 0 {
		t.Error("removed", r)
	}
}
