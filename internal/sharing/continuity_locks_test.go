// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestContinuityLocks(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	check := func() bool { return trace.matches(d, c, f.f.tree.grant, 77, &r) }
	if !check() {
		t.Fatal("baseline")
	}
	trace[1].locks = trace[2].locks
	if check() {
		t.Fatal("surplus")
	}
	trace[1].locks = nil
	for _, end := range []int{2, 4} {
		rows := trace[end].locks
		trace[end].locks = nil
		if check() {
			t.Fatal("missing", end)
		}
		trace[end].locks = trace[6-end].locks
		if check() {
			t.Fatal("replay", end)
		}
		trace[end].locks = rows
		for i := range rows {
			a := &rows[i]
			for j := range a.evidence {
				e := &a.evidence[j]
				good := *e
				e.client.checkpoint.elapsedMS++
				e.server.lockObservation = e.client
				if check() {
					t.Fatal("checkpoint", end, i, j)
				}
				*e = good
			}
			good := *a
			for name, change := range map[string]func(*lockTrial){
				"holder":         func(x *lockTrial) { x.holder.login.scope.managementGeneration++ },
				"identity":       func(x *lockTrial) { x.sessions[0].effective.checkpoint++ },
				"peer":           func(x *lockTrial) { x.sessions[1].server.encrypted = false },
				"lost owner":     func(x *lockTrial) { x.evidence[1].server.owner = lockClaim{} },
				"queue":          func(x *lockTrial) { x.evidence[2].server.waiter.request++ },
				"stale":          func(x *lockTrial) { x.evidence[5].server.owner = x.evidence[4].server.owner },
				"read":           func(x *lockTrial) { x.evidence[7].uncached = false },
				"early conflict": func(x *lockTrial) { retimeLock(x, 1, 99) },
				"late conflict":  func(x *lockTrial) { retimeLock(x, 1, 200) },
				"early release":  func(x *lockTrial) { retimeLock(x, 2, 199) },
				"late hold":      func(x *lockTrial) { retimeLock(x, 0, 100) },
			} {
				change(a)
				if check() {
					t.Fatal(name, end, i)
				}
				*a = good
			}
			if i%2 == 1 {
				a.sessions[2].effective.checkpoint -= 2
				if check() {
					t.Fatal("stale reconnect", i)
				}
				*a = good
			}
		}
	}
	a := &trace[2].locks[0]
	retimeLock(a, 7, 300)
	if check() {
		t.Fatal("overlap with helper outage")
	}
	retimeLock(a, 7, 299)
	if !check() {
		t.Fatal("before helper outage")
	}
}

func retimeLock(a *lockTrial, i int, ms uint64) {
	a.steps[i].elapsedMS = ms
	a.evidence[i].client.step = a.steps[i]
	a.evidence[i].server.step = a.steps[i]
}

func TestContinuityLockControls(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	for name, change := range map[string]func(*trialControl){
		"file":     func(x *trialControl) { x.file = d.objects[4][1].nested[1].inner },
		"ordinary": func(x *trialControl) { x.file = c.nested[0].outer },
		"trial":    func(x *trialControl) { x.file = d.locks[0].trials[1].file },
		"session":  func(x *trialControl) { x.peer = d.heldSessions[0] },
		"context":  func(x *trialControl) { x.contexts[0] = d.logins[1][0].admin },
		"request":  func(x *trialControl) { x.request = c.contention.trials[2].retry },
		"retry":    func(x *trialControl) { x.retry = d.locks[0].trials[0].request },
	} {
		bad := d
		change(&bad.locks[1].trials[1])
		if bad.sessionsAndObjectsValid(c, &r, r.tree[0].scope) {
			t.Fatal(name)
		}
	}
	d.locks[1].deadlineMS = 201
	if trace.matches(d, c, f.f.tree.grant, 77, &r) {
		t.Fatal("deadline")
	}
}

func TestContinuityLockRecovery(t *testing.T) {
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	requestOutage(f.recoveryFixture)
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[2].locks[3].evidence[1].server.step.committed++ }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedCollection || f.dir.acks != 0 {
		t.Fatal("conflicting write", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.accessRun != 0 || r.continuityRun != 0 || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("hold", r)
	}
	o, g, s := recoveryCase(t, rotateAccess)
	p, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(p) != accessRotated {
		t.Fatal("rotate")
	}
	requestOutage(g)
	supply = g.checks.during
	g.checks.during = func(v *recoverySamples) {
		supply(v)
		v.continuity[4].locks[7].reconnect.login.scope.credentialGeneration--
	}
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedCollection {
		t.Fatal("stale reconnect")
	}
}

func fixtureOutageLockControls(i int) contentionControl {
	c := fixtureContentionControl()
	for j := range c.trials {
		b := &c.trials[j]
		n := uint64(5000 + 100*i + 4*j)
		b.file = exchangeFile{n, n + 1}
		b.holder, b.peer = n, n+1
		b.contexts = [3]uint64{n, n + 1, 0}
		if j%2 == 1 {
			b.reconnect, b.contexts[2] = n+2, n+2
		}
		b.request, b.retry = n, n+1
		if (i+j)%2 == 0 {
			b.retry = 0
		}
	}
	return c
}

func fixtureOutageLocks(t *continuityTrace, d *continuityControl, c accessControl, r *accessResults) {
	for i, control := range d.locks {
		first := 2 * i
		c.contention = control
		rows := fixtureContention(c, r)
		for j := range rows {
			a := &rows[j]
			a.holder.login.scope.managementGeneration = t[first].management.generation
			a.peer.login.scope.managementGeneration = t[first].management.generation
			a.sessions[0].effective.checkpoint = first + 1
			a.sessions[1].effective.checkpoint = first + 1
			if j%2 == 1 {
				a.sessions[2].effective.checkpoint = first + 3
			}
			for k, ms := range [...]uint64{10, 110, 210, 220, 230, 240, 250, 260} {
				retimeLock(a, k, ms)
				stage := first + 2
				if k < 2 {
					stage = first + k
				}
				s := &t[stage]
				step := restrictedCheckpoint{s.elapsedMS, s.management, s.helper}
				a.evidence[k].client.checkpoint = step
				a.evidence[k].server.checkpoint = step
			}
		}
		t[first+2].locks = &rows
	}
}
