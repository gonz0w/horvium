// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"testing"
)

func fixtureContentionControl() contentionControl {
	c := contentionControl{deadlineMS: 1000}
	for i := range c.trials {
		n := uint64(i)
		c.trials[i] = trialControl{request: 501 + 2*n, retry: 502 + 2*n, file: exchangeFile{100 + n, 401 + n}, holder: 200 + 3*n, peer: 201 + 3*n}
		c.trials[i].contexts = [3]uint64{700 + 3*n, 701 + 3*n, 0}
		if i%2 == 1 {
			c.trials[i].contexts[2] = 702 + 3*n
			c.trials[i].reconnect = 202 + 3*n
		}
	}
	return c
}

func fixtureContention(c accessControl, r *accessResults) [8]lockTrial {
	var trials [8]lockTrial
	for i, b := range c.contention.trials {
		a := &trials[i]
		a.holder, a.peer = r.exchange.logins[i/4], r.exchange.logins[1-i/4]
		a.holder.login.session, a.peer.login.session = b.holder, b.peer
		reader := a.holder
		release := releasedLock
		if i%2 == 1 {
			reader.login.session = b.reconnect
			a.reconnect = reader
			release = disconnectedLock
		}
		a.sessions[0] = fixtureFileSession(c, a.holder, b.contexts[0])
		a.sessions[1] = fixtureFileSession(c, a.peer, b.contexts[1])
		if i%2 == 1 {
			a.sessions[2] = fixtureFileSession(c, a.reconnect, b.contexts[2])
		}
		a.sample = r.exchange.traces[0][0].sample
		a.sample.id, a.sample.generation = b.file.id, b.file.generation
		a.sample.content = sha256.Sum256([]byte("abcdefgh"))
		a.mode = exclusiveRange
		conflict := rangeConflict
		if i%4 >= 2 {
			a.mode = denyWriteOpen
			conflict = openConflict
		}
		for j, outcome := range []lockOutcome{heldLock, conflict, release, acquiredLock, committedWrite, closedWriter, freshRead, freshRead} {
			who := a.peer
			if j == 0 || j == 2 {
				who = a.holder
			}
			if j == 7 {
				who = reader
			}
			step := lockStep{client: who.client, session: who.login.session, elapsedMS: uint64(10 + j), outcome: outcome, server: a.sample.content, countsObserved: true}
			if j >= 4 {
				step.server = sha256.Sum256([]byte("abcWXYZh"))
			}
			if j <= 3 && a.mode == exclusiveRange {
				step.offset, step.length = 1, 4
				if j == 1 || j == 3 {
					step.offset = 3
				}
			}
			if j == 4 {
				step.offset, step.length, step.committed = 3, 4, 4
			}
			if j >= 6 {
				step.length, step.returned, step.observed = 8, 8, step.server
			}
			switch j {
			case 1:
				step.request = b.request
				if b.retry == 0 {
					step.outcome = waitingLock
				}
			case 2:
				if b.retry == 0 {
					step.pending = b.request
				}
			case 3, 4, 5:
				step.request = b.retry
				if b.retry == 0 {
					step.request = b.request
				}
			}
			step.serverFile = fileMetadata{8, 2345678912}
			if j >= 4 {
				step.serverFile.modifiedNS = 5123456789
			}
			if j >= 6 {
				client := 0
				if who.client == r.exchange.logins[1].client {
					client = 1
				}
				step.clientFile = step.serverFile
				if q := c.exchange.precision[client]; q > 0 {
					step.clientFile.modifiedNS = step.serverFile.modifiedNS / q * q
				}
			}
			a.steps[j] = step
		}
		a.fixtureOwnership(c, i)
	}
	return trials
}

func TestAuthorizedContentionMatrix(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	good, _ := c.results()
	verify := func(v accessResults) bool {
		return p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { return v, true })
	}
	if !verify(good) {
		t.Fatal("complete trials")
	}
	for i, trial := range good.contention {
		for j := range trial.steps {
			v := good
			v.contention[i].steps[j] = lockStep{}
			if verify(v) {
				t.Fatal("missing step", i, j)
			}
		}
		for mutation, alter := range []func(*lockTrial){
			func(a *lockTrial) { a.holder.login.scope.run++ },
			func(a *lockTrial) { a.peer.login.principal++ },
			func(a *lockTrial) { a.reconnect = a.holder },
			func(a *lockTrial) { a.sample.generation++ },
			func(a *lockTrial) { a.sample.inherited = 0 },
			func(a *lockTrial) { a.mode = 0 },
			func(a *lockTrial) { a.steps[1].outcome = acquiredLock },
			func(a *lockTrial) { a.steps[1].countsObserved = false },
			func(a *lockTrial) { a.steps[1].committed = 1 },
			func(a *lockTrial) { a.steps[1].offset = 6 },
			func(a *lockTrial) { a.steps[2].server[0]++ },
			func(a *lockTrial) { a.steps[3].elapsedMS = a.steps[2].elapsedMS },
			func(a *lockTrial) { a.steps[3].session = a.holder.login.session },
			func(a *lockTrial) { a.steps[4].committed-- },
			func(a *lockTrial) { a.steps[5].server[1]++ },
			func(a *lockTrial) { a.steps[6].observed[2]++ },
			func(a *lockTrial) { a.steps[7].client = a.peer.client },
			func(a *lockTrial) { a.steps[7].elapsedMS = 1001 },
		} {
			v := good
			alter(&v.contention[i])
			if verify(v) {
				t.Fatal("accepted invalid trial", i, "mutation", mutation)
			}
		}
	}
}

func TestContentionIndependentControls(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	for name, alter := range map[string]func(*accessControl){
		"no deadline":   func(c *accessControl) { c.contention.deadlineMS = 0 },
		"unbounded":     func(c *accessControl) { c.contention.deadlineMS = ^uint64(0) },
		"session":       func(c *accessControl) { c.contention.trials[1].peer = c.session },
		"outsider":      func(c *accessControl) { c.contention.trials[1].holder = c.denial.clients[0].session },
		"management":    func(c *accessControl) { c.contention.trials[1].reconnect = 32 },
		"replay":        func(c *accessControl) { c.contention.trials[7].reconnect = c.contention.trials[0].holder },
		"no reconnect":  func(c *accessControl) { c.contention.trials[3].reconnect = 0 },
		"extra session": func(c *accessControl) { c.contention.trials[2].reconnect = 600 },
		"file":          func(c *accessControl) { c.contention.trials[4].file = c.contention.trials[3].file },
		"exchange":      func(c *accessControl) { c.contention.trials[4].file = c.exchange.files[0] },
		"restricted":    func(c *accessControl) { c.contention.trials[4].file.id = c.target },
		"tree":          func(c *accessControl) { c.contention.trials[4].file.id = c.control },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			alter(&c.f.accessControl)
			if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
				t.Fatal("accepted invalid controls")
			}
		})
	}
}

func TestContentionRecovery(t *testing.T) {
	_, f, s := recoveryCase(t, rotateAccess)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	op := owner.start(c, src).installations[42].operator
	preview, ok := op.review(rotateAccess, 10, s)
	if !ok || op.confirm(preview) != accessRotated {
		t.Fatal("rotation")
	}
	c.pins[0].head = d.pin
	if got := owner.reconcileAll(c); got.blocked || got.reports[42].accessRun != 78 {
		t.Fatal("successor", got)
	}
	f.checks.during = func(v *recoverySamples) { v.results.contention[7].peer.login.scope.credentialGeneration-- }
	got := owner.reconcileAll(c)
	r := got.reports[42]
	if got.blocked || !got.possibleExposure || r.accessRun != 0 || r.failure != (suspensionDetail{failedExchange, 79}) || r.phase != "suspended" {
		t.Fatal("stale lock session", got)
	}
	o, f, s := recoveryCase(t, removeAccess)
	pending, ok := o.review(removeAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	f.checks.during = func(v *recoverySamples) { v.results.contention[0].steps[1].committed = 1 }
	if r, ok := o.reconcile(); !ok || !r.blocked || o.confirm(pending) != accessRefused || f.calls != 0 {
		t.Fatal("approval survived", r)
	}
	if r, ok := f.restart(t).reconcile(); !ok || r.failure.Check != failedExchange || f.checks.reads != 1 {
		t.Fatal("hold lost", r)
	}
	_, f, _ = recoveryCase(t, rotateAccess)
	f.checks.during = func(v *recoverySamples) { v.results.contention[5].steps[2].outcome = releasedLock }
	c, src, _, _ = startupCase(f)
	if result := new(operationOwner).start(c, src); result.blocked || result.installations[42].report.failure.Check != failedExchange {
		t.Fatal("disconnect", result)
	}
}

func TestContentionDeadline(t *testing.T) {
	c := newStricterCase(t)
	v, _ := c.results()
	for _, deadline := range []uint64{17, 60000} {
		c.f.contention.deadlineMS = deadline
		v.contention[7].steps[7].elapsedMS = deadline
		v.contention[7].fixtureOwnership(c.f.accessControl, 7)
		if !v.contentionMatches(c.f.accessControl) {
			t.Fatal("refused inclusive deadline", deadline)
		}
		v.contention[7].steps[7].elapsedMS++
		v.contention[7].fixtureOwnership(c.f.accessControl, 7)
		if v.contentionMatches(c.f.accessControl) {
			t.Fatal("accepted late observation", deadline)
		}
	}
	c.f.contention.deadlineMS = 60001
	if v.contentionMatches(c.f.accessControl) {
		t.Fatal("accepted excessive deadline")
	}
}
