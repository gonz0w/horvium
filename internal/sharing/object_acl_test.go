// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureAccessPermissions(scope sampleScope) accessPermissions {
	intent := permissionIntent{scope.subject, scope.group, enrollment{31, 32, 12}}
	return accessPermissions{scope, fixtureEvaluation(intent, 3, syntheticGrant().acl, scope.epoch)}
}

func TestObjectACLGroup(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	for i, original := range rows {
		for _, bad := range []decisions{{}, original.checks.guest, {allowed: original.group | editACL}, {allowed: original.group, denied: original.group}} {
			rows[i].checks.group = bad
			if f.matches(e, rows) {
				t.Fatalf("accepted missing or inconsistent group decisions on object %d", i)
			}
		}
		rows[i] = original
	}
}

func TestObjectACLAccess(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	slices.Reverse(r.permissions.evaluation.rows[:])
	if got := check(); got != "" {
		t.Fatal("reordered", got)
	}
	original := r.permissions
	for i := range original.evaluation.rows {
		r.permissions = original
		r.permissions.evaluation.rows[i].result = 0
		if got := check(); got != failedInheritance {
			t.Fatal("omission", i, got)
		}
	}
}

func TestObjectACLAudit(t *testing.T) {
	for name, alter := range map[string]func(*accessPermissions){
		"missing":    func(p *accessPermissions) { *p = accessPermissions{} },
		"run":        func(p *accessPermissions) { p.scope.run-- },
		"credential": func(p *accessPermissions) { p.scope.credentialGeneration++ },
		"membership": func(p *accessPermissions) { p.evaluation.membership++ },
		"root":       func(p *accessPermissions) { p.evaluation.location.rootGeneration++ },
		"extra":      func(p *accessPermissions) { p.evaluation.rows[107].result = aclAllowed },
	} {
		owner, op, f, c := readinessCase(t, rotateAccess)
		f.checks.during = func(v *recoverySamples) { alter(&v.results.permissions) }
		got := owner.auditAccess(c, nil)
		if !got.possibleExposure || got.reports[42].failure.Check != failedInheritance || got.reports[42].accessRun != 0 || f.dir.events != "" {
			t.Error("catalog", name)
		}
		if r, ok := op.reconcile(); !ok || !r.possibleExposure || r.phase != "suspended" || r.failure.Check != failedInheritance {
			t.Error("suspension", name)
		}
	}
}

func TestObjectACLReplacement(t *testing.T) {
	p, b := rotationCase(t)
	old := b.lifecycle.epoch()
	b.duringCutover = func(v *cutoverProof) { v.access.permissions.evaluation.epoch = old }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 || p.rotateLocal(b.approved) != rotationRefused {
		t.Fatal("accepted previous ACL observation")
	}
}

func TestObjectACLRestrictedAndDerived(t *testing.T) {
	f := newStricterCase(t)
	for name, change := range map[string]func(*accessResults){
		"restricted": func(r *accessResults) {
			r.before.sample.checks.group.allowed |= readFile
			r.after = r.before
		},
		"exchange": func(r *accessResults) { r.exchange.traces[0][1].sample.checks.group = decisions{} },
		"peer":     func(r *accessResults) { r.exchange.traces[1][2].peer.sample.checks.group = decisions{} },
		"nested":   func(r *accessResults) { r.nested[0].setup[1].sample.checks.group = decisions{} },
	} {
		r, _ := f.results()
		change(&r)
		if r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) == "" {
			t.Error(name)
		}
	}
}

func TestObjectACLRemoval(t *testing.T) {
	for i := range 6 {
		p, f := removalWorkflowCase(t)
		f.evidence.after.objects[i].checks.group = decisions{}
		if p.removeLocal(f.request) != removalUncertain || f.lifecycle.phase != reconcile || f.store.writes != 4 {
			t.Error("withdrawal", i)
		}
		o, b := completedRemoval(t)
		b.removed.sample = func(v *removedSamples) {
			v.after.objects[i].checks.group = decisions{}
		}
		if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || b.calls != 1 {
			t.Error("terminal", i)
		}
	}
}
