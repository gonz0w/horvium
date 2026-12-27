// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func queuedCase(t *testing.T) stricterCase {
	t.Helper()
	c := newStricterCase(t)
	for i := range c.f.contention.trials {
		c.f.contention.trials[i].retry = 0
	}
	return c
}

func TestQueuedContention(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := queuedCase(t)
	good, _ := c.results()
	verify := func(v accessResults) bool {
		return p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { return v, true })
	}
	if !verify(good) {
		t.Fatal("queued trials")
	}
	for i := range good.contention {
		for n, alter := range []func(*[8]lockStep){
			func(a *[8]lockStep) { a[1].outcome = rangeConflict },
			func(a *[8]lockStep) { a[1].request++ },
			func(a *[8]lockStep) { a[1].committed = 1 },
			func(a *[8]lockStep) { a[2].pending = 0 },
			func(a *[8]lockStep) { a[2].outcome = acquiredLock },
			func(a *[8]lockStep) { a[3].request++ },
			func(a *[8]lockStep) { a[3].elapsedMS = a[2].elapsedMS },
			func(a *[8]lockStep) { a[3].session = a[0].session },
			func(a *[8]lockStep) { a[3].outcome = waitingLock },
			func(a *[8]lockStep) { a[4].request++ },
			func(a *[8]lockStep) { a[5].pending = a[1].request },
			func(a *[8]lockStep) { a[7].elapsedMS = 1001 },
		} {
			v := good
			alter(&v.contention[i].steps)
			if verify(v) {
				t.Fatal("accepted invalid wait", i, n)
			}
		}
	}
}

func TestContentionRequestControls(t *testing.T) {
	for name, change := range map[string]func(*contentionControl){
		"missing":               func(d *contentionControl) { d.trials[1].request = 0 },
		"duplicate":             func(d *contentionControl) { d.trials[3].request = d.trials[0].request },
		"retry aliases request": func(d *contentionControl) { d.trials[0].retry = d.trials[0].request },
		"reused retry":          func(d *contentionControl) { d.trials[5].retry = d.trials[2].retry },
		"prior retry":           func(d *contentionControl) { d.trials[6].request = d.trials[1].retry },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			change(&c.f.contention)
			v, _ := c.results()
			if v.contentionMatches(c.f.accessControl) {
				t.Fatal("unbound request")
			}
		})
	}
	c := newStricterCase(t)
	c.f.contention.trials[4].retry = 0
	v, _ := c.results()
	if !v.contentionMatches(c.f.accessControl) {
		t.Fatal("mixed outcomes")
	}
	v.contention[0].steps[3].request = v.contention[0].steps[1].request
	if v.contentionMatches(c.f.accessControl) {
		t.Fatal("reused refused request")
	}
}

func TestExchangeVisibility(t *testing.T) {
	c := newStricterCase(t)
	good, _ := c.results()
	for i, trace := range good.exchange.traces {
		for j := range trace {
			for _, server := range []bool{false, true} {
				v := good
				a := &v.exchange.traces[i][j]
				if server {
					a.server.modifiedNS += 1_000_000_000
				} else {
					a.observed.modifiedNS++
				}
				if v.exchanged(c.f.accessControl) {
					t.Fatal("bad timestamp", i, j, server)
				}
			}
		}
		for _, j := range []int{2, 5} {
			v := good
			a := &v.exchange.traces[i]
			a[j].server.modifiedNS = a[j-1].server.modifiedNS
			a[j].observed.modifiedNS = a[j-1].observed.modifiedNS
			if v.exchanged(c.f.accessControl) {
				t.Fatal("stale write", i, j)
			}
		}
	}
	for _, precision := range []uint64{0, 1_000_000_001, ^uint64(0)} {
		control := c.f.accessControl
		control.exchange.precision[1] = precision
		if good.exchanged(control) || good.contentionMatches(control) {
			t.Fatal("bad precision", precision)
		}
	}
}

func TestLockVisibility(t *testing.T) {
	c := queuedCase(t)
	good, _ := c.results()
	for i, trial := range good.contention {
		for j := range trial.steps {
			for n, alter := range []func(*lockStep){
				func(a *lockStep) { a.serverFile.modifiedNS++ },
				func(a *lockStep) { a.serverFile.size++ },
				func(a *lockStep) { a.clientFile.modifiedNS++ },
				func(a *lockStep) { a.clientFile.size++ },
			} {
				v := good
				alter(&v.contention[i].steps[j])
				if v.contentionMatches(c.f.accessControl) {
					t.Fatal("bad metadata", i, j, n)
				}
			}
		}
	}
}

func TestWriteVisibilityRecovery(t *testing.T) {
	_, f, s := recoveryCase(t, rotateAccess)
	f.checks.sample = queuedCase(t)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	op := owner.start(c, src).installations[42].operator
	preview, ok := op.review(rotateAccess, 10, s)
	if !ok || op.confirm(preview) != accessRotated {
		t.Fatal("rotate")
	}
	c.pins[0].head = d.pin
	if got := owner.reconcileAll(c); got.blocked || got.reports[42].accessRun != 78 {
		t.Fatal("rotated grant", got)
	}
	f.checks.during = func(v *recoverySamples) { v.results.contention[7].steps[2].pending = 0 }
	got := owner.reconcileAll(c)
	r := got.reports[42]
	if got.blocked || !got.possibleExposure || r.failure != (suspensionDetail{failedExchange, 79}) || r.accessRun != 0 {
		t.Fatal("lost waiter", got)
	}
	o, f, s := recoveryCase(t, removeAccess)
	pending, ok := o.review(removeAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	f.checks.during = func(v *recoverySamples) { v.results.exchange.traces[1][4].observed.modifiedNS++ }
	if r, ok := o.reconcile(); !ok || r.failure.Check != failedExchange || o.confirm(pending) != accessRefused || f.calls != 0 {
		t.Fatal("stale approval", r)
	}
	if r, ok := f.restart(t).reconcile(); !ok || !r.blocked || f.checks.reads != 1 {
		t.Fatal("hold lost", r)
	}
	_, f, _ = recoveryCase(t, rotateAccess)
	f.checks.during = func(v *recoverySamples) { v.results.contention[3].steps[7].clientFile.size-- }
	c, src, _, _ = startupCase(f)
	if result := new(operationOwner).start(c, src); result.blocked || result.installations[42].report.failure.Check != failedExchange {
		t.Fatal("wrong size", result)
	}
}

func TestSpacedWritePrecision(t *testing.T) {
	c := newStricterCase(t)
	c.f.exchange.precision = clientPrecision{1_000_000, 1_000_000_000}
	v, _ := c.results()
	if !v.contentionMatches(c.f.accessControl) || !v.exchanged(c.f.accessControl) {
		t.Fatal("valid millisecond and second precision")
	}
	// All samples agree, but only one observer can distinguish the write.
	for j := 4; j < 8; j++ {
		v.contention[0].steps[j].serverFile.modifiedNS = 2_400_000_001
	}
	v.contention[0].steps[6].clientFile.modifiedNS = 2_000_000_000
	v.contention[0].steps[7].clientFile.modifiedNS = 2_400_000_000
	if v.contentionMatches(c.f.accessControl) {
		t.Fatal("indistinguishable locked write")
	}
	for j := 2; j <= 4; j++ {
		v.exchange.traces[0][j].server.modifiedNS = 2_400_000_001
		v.exchange.traces[0][j].observed.modifiedNS = 2_000_000_000
	}
	v.exchange.traces[0][4].observed.modifiedNS = 2_400_000_000
	if v.exchanged(c.f.accessControl) {
		t.Fatal("indistinguishable append")
	}
}
