// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type removedFixture struct {
	run     uint64
	control func(*removedControls)
	sample  func(*removedSamples)
	reads   int
}

func (f *recoveryFixture) removedControls(k recoveryKey) (removedControls, bool) {
	x := &f.removed
	if x.run == 0 {
		x.run = f.request.run
	}
	x.run++
	c := removedControls{management: fixtureRecoveryManagement(x.run), contexts: fixtureRemovalContexts(1000 + 8*x.run), key: k, run: x.run, request: f.request, original: f.evidence.activity[0], sessions: [2]uint64{2 * x.run, 2*x.run + 1}, members: f.members, mappings: f.evidence.dispositions[0].inventory}
	c.members.revision = f.revision
	c.mappings.epoch = f.request.target.scope.epoch
	if x.control != nil {
		x.control(&c)
	}
	return c, true
}

func (f *recoveryFixture) removedSamples(k recoveryKey, run uint64) (removedSamples, bool) {
	f.removed.reads++
	e := &f.evidence
	v := removedSamples{key: k, run: run, tree: e.tree, activity: e.finalActivity, evaluation: e.evaluation, access: e.access[2], identities: e.removalIdentities}
	v.after = removalSnapshot{e.after.acl, slices.Clone(e.after.objects[:]), e.after.controls}
	for i := range v.after.objects {
		v.after.objects[i].scope.run = run
	}
	v.access.directory.run = run
	v.identities.finalDisposition.scope.run = run
	v.tree.scope.run = run
	v.activity.scope.run = run
	v.target = fixtureTargetProof(v.activity.scope, grantRemoved)
	v.access.management = fixtureManagement(v.activity.scope, grantRemoved, fixtureRecoveryManagement(run))
	v.activity.sessions = slices.Clone(v.activity.sessions)
	v.activity.handles = slices.Clone(v.activity.handles)
	v.activity.observeEndpoints(f.request.target.scope.credentialGeneration)
	for i := range v.access.continuity {
		v.access.continuity[i].scope.run = run
	}
	contexts := fixtureRemovalContexts(1000 + 8*run)
	for i := range v.access.attempts {
		a := &v.access.attempts[i]
		a.scope.run = run
		if a.session != 0 {
			a.session = 2 * run
			if a.client == f.request.access.clients[1] {
				a.session++
			}
		}
		a.fixtureRemovalProof(f.request.access, contexts)
	}
	v.access.logins = fixtureRemovalLogins(f.request.access, v.activity.scope, [2]uint64{2 * run, 2*run + 1}, contexts)
	v.access.fixtureAdminDenials(f.request.access, contexts)
	if f.removed.sample != nil {
		f.removed.sample(&v)
	}
	return v, true
}

func completedRemoval(t *testing.T) (*localOperator, *recoveryFixture) {
	t.Helper()
	o, f, s := recoveryCase(t, removeAccess)
	p, ok := o.review(removeAccess, 10, s)
	if !ok || o.confirm(p) != accessRemoved {
		t.Fatal("setup")
	}
	return o, f
}

func TestRemovedStartupAndLive(t *testing.T) {
	_, f := completedRemoval(t)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	start := owner.start(c, src)
	r := start.installations[42].report
	if start.blocked || start.possibleExposure || r.removalRun != f.request.run+1 || !r.blocked || r.phase != "removed" || r.accessRun != 0 {
		t.Fatal("startup", r)
	}
	f.removed.sample = func(v *removedSamples) { v.access.attempts[23].session = 0 }
	got := owner.reconcileAll(c)
	if got.blocked || !got.possibleExposure || got.reports[42].removalRun != 0 {
		t.Fatal("missed exposure")
	}
	f.removed.sample = nil
	f.removed.run--
	if !owner.reconcileAll(c).possibleExposure || f.removed.reads != 2 {
		t.Fatal("reused failed run")
	}
	got = owner.reconcileAll(c)
	if got.possibleExposure || got.reports[42].removalRun != f.request.run+3 || d.events != "" || f.calls != 1 {
		t.Fatal("fresh review or replay")
	}
}

func TestRemovedControls(t *testing.T) {
	for name, change := range map[string]func(*removedControls){
		"head":       func(c *removedControls) { c.key.head[0]++ },
		"stale":      func(c *removedControls) { c.run-- },
		"operation":  func(c *removedControls) { c.request.operation++ },
		"grant":      func(c *removedControls) { c.request.preparation++ },
		"selection":  func(c *removedControls) { c.request.selection = localSelection{} },
		"credential": func(c *removedControls) { c.request.target.binding.generation++ },
		"scope":      func(c *removedControls) { c.request.target.scope.run++ },
		"isolation":  func(c *removedControls) { c.original.complete = false },
		"session":    func(c *removedControls) { c.sessions[1] = 60 },
		"prior":      func(c *removedControls) { c.sessions[0] = c.request.access.sessions[1][1] },
	} {
		t.Run(name, func(t *testing.T) {
			o, f := completedRemoval(t)
			f.removed.control = change
			r, ok := o.reconcile()
			if !ok || !r.possibleExposure || r.removalRun != 0 || f.removed.reads != 0 {
				t.Fatal("accepted invalid controls", r)
			}
		})
	}
}

func TestRemovedEvidence(t *testing.T) {
	for name, change := range map[string]func(*removedSamples){
		"old session": func(v *removedSamples) { v.activity.sessions[0].client.scope.run-- },
		"old handle":  func(v *removedSamples) { v.activity.handles[2].server.after[0]++ },
		"key":         func(v *removedSamples) { v.key.operation++ },
		"run":         func(v *removedSamples) { v.run-- },
		"reconnect":   func(v *removedSamples) { v.activity.sessions[1].reconnectDenied = false },
		"handle":      func(v *removedSamples) { v.activity.handles[2].denial.returnedBytes++ },
		"tree":        func(v *removedSamples) { v.tree.rows[8].name = "changed" },
		"child":       func(v *removedSamples) { v.after.controls.childACLs[0]++ },
		"root":        func(v *removedSamples) { v.evaluation.complete = false },
		"generation":  func(v *removedSamples) { v.evaluation.generation-- },
		"service":     func(v *removedSamples) { v.access.continuity[1].healthy = false },
		"binding":     func(v *removedSamples) { v.access.binding.active = true },
		"login":       func(v *removedSamples) { v.access.attempts[0].login = authenticatedLogin },
		"mixed":       func(v *removedSamples) { v.access.attempts[11].scope.run-- },
	} {
		t.Run(name, func(t *testing.T) {
			_, f := completedRemoval(t)
			f.removed.sample = change
			writes := f.store.writes
			r, ok := f.restart(t).reconcile()
			if !ok || !r.possibleExposure || !r.blocked || r.phase != "removed" || r.removalRun != 0 || writes != f.store.writes || f.calls != 1 {
				t.Fatal("unsafe evidence", r)
			}
		})
	}
}

func TestRemovedFences(t *testing.T) {
	for _, mode := range []string{"authority", "head", "session"} {
		o, f := completedRemoval(t)
		f.removed.sample = func(*removedSamples) {
			switch mode {
			case "authority":
				f.policy.revision++
			case "session":
				f.session.session++
			case "head":
				f.store.data = initialJournal(42)
			}
		}
		r, ok := o.reconcile()
		if ok != (mode == "head") || ok && !r.reopenRequired || r.removalRun != 0 {
			t.Fatal(mode, r)
		}
	}
}

func TestRemovedHistoryWithoutProvider(t *testing.T) {
	_, f := completedRemoval(t)
	backend := struct {
		operatorBackend
		recoverySource
	}{f, f}
	o, ok := openOperator(backend, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	got, ok := o.reconcile()
	if !ok || got.phase != "removed" || !got.blocked || !got.possibleExposure || got.removalRun != 0 || got.reopenRequired {
		t.Fatal("history alone cannot verify denial", got)
	}
}
