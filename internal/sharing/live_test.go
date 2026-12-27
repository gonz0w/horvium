// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestLiveReconciliationLifecycle(t *testing.T) {
	_, f, s := recoveryCase(t, rotateAccess)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	start := owner.start(c, src)
	a, b := start.installations[42].operator, start.installations[43].operator
	preview, ok := a.review(rotateAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	got := owner.reconcileAll(c)
	r := got.reports[42]
	if got.blocked || got.possibleExposure || len(got.reports) != 2 || !r.pendingReview || r.accessRun != 78 || got.reports[43].phase != "initial" || d.events != "" {
		t.Fatal("live verification", got)
	}
	f.checks.incomplete = true
	got = owner.reconcileAll(c)
	r = got.reports[42]
	if got.blocked || !got.possibleExposure || !r.blocked || r.pendingReview || r.failure != (suspensionDetail{failedCollection, 79}) || d.acks != 1 || a.confirm(preview) != accessRefused || a.release() {
		t.Fatal("hold", got)
	}
	if !owner.reconcileAll(c).blocked {
		t.Fatal("stale pins")
	}
	c.pins[0].head = d.pin
	got = owner.reconcileAll(c)
	if got.blocked || got.reports[42].failure != r.failure || f.checks.reads != 3 || d.acks != 1 || !b.release() || !owner.reconcileAll(c).blocked {
		t.Fatal("hold or release", got)
	}
	if _, ok := owner.open(c.pins[1].scope, src[0].backend, src[0].directory, c.pins[1].head); !ok || owner.reconcileAll(c).blocked {
		t.Fatal("reopened operator missing")
	}
}

func TestLiveReconciliationRefusal(t *testing.T) {
	for _, mode := range []string{"missing", "duplicate", "scope", "head", "revision", "incomplete", "no pin", "busy", "unauthorized", "stale journal", "unopened"} {
		t.Run(mode, func(t *testing.T) {
			_, f, _ := recoveryCase(t, rotateAccess)
			c, src, d, e := startupCase(f)
			var owner operationOwner
			start := owner.start(c, src)
			b := start.installations[43].operator
			f.extra = true
			switch mode {
			case "missing":
				c.pins = c.pins[:1]
			case "duplicate":
				c.pins[1] = c.pins[0]
			case "scope":
				c.pins[1].scope.intent.user.generation++
			case "head":
				c.pins[1].head[0]++
			case "revision":
				c.revision++
			case "incomplete":
				c.complete = false
			case "no pin":
				c.pinned = nil
			case "busy":
				b.mu.Lock()
				defer b.mu.Unlock()
			case "unauthorized":
				f.session.administrator = false
			case "stale journal":
				e.revoked = true
			case "unopened":
				if !b.release() || owner.acquire(c.pins[1].scope) == nil {
					t.Fatal("setup")
				}
			}
			if mode != "revision" && mode != "no pin" {
				c.pinned = func(uint64, []installationPin) bool { return true }
			}
			got := owner.reconcileAll(c)
			if !got.blocked || !got.possibleExposure || got.reports != nil || d.events != "" || f.checks.reads != 1 {
				t.Fatal("partial pass", got)
			}
			f.session.administrator = true
			if _, ok := start.installations[42].operator.reconcile(); !ok {
				t.Fatal("lock leaked")
			}
		})
	}
}

func TestLiveReconciliationLateFailure(t *testing.T) {
	for _, mode := range []string{"catalog", "session", "policy", "head", "lost ack"} {
		t.Run(mode, func(t *testing.T) {
			_, f, s := recoveryCase(t, rotateAccess)
			c, src, d, e := startupCase(f)
			var owner operationOwner
			a := owner.start(c, src).installations[42].operator
			preview, ok := a.review(rotateAccess, 10, s)
			if !ok {
				t.Fatal("preview")
			}
			f.extra = true
			if mode == "lost ack" {
				d.fail = mode
			}
			pin := c.pinned
			c.pinned = func(rev uint64, p []installationPin) bool {
				if d.acks > 0 {
					switch mode {
					case "catalog":
						return false
					case "session":
						f.session.session++
					case "policy":
						f.policy.revision++
					case "head":
						e.revoked = true
					}
				}
				return pin(rev, p)
			}
			got := owner.reconcileAll(c)
			if !got.blocked || !got.possibleExposure || got.reports != nil || d.installed != 1 || a.confirm(preview) != accessRefused || a.release() {
				t.Fatal("partial disclosure or lost hold", got)
			}
		})
	}
}

func TestLiveReconciliationExclusion(t *testing.T) {
	var owner operationOwner
	if !owner.reconcileAll(emptyCatalog()).blocked {
		t.Fatal("uncommissioned")
	}
	_, f, _ := recoveryCase(t, rotateAccess)
	c, src, _, _ := startupCase(f)
	start := owner.start(c, src)
	if !start.installations[43].operator.release() {
		t.Fatal("release")
	}
	free := c.pins[1].scope
	c.pins = c.pins[:1]
	a := start.installations[42].operator
	calls := 0
	c.pinned = func(_ uint64, p []installationPin) bool {
		calls++
		if p[0].scope.installation != 42 || !owner.reconcileAll(c).blocked || owner.acquire(free) != nil || a.release() {
			t.Fatal("reentry")
		}
		p[0] = installationPin{}
		return true
	}
	if owner.reconcileAll(c).blocked || calls != 2 || c.pins[0].scope.installation != 42 || owner.acquire(free) == nil {
		t.Fatal("exclusion or alias")
	}
}

func TestLiveReconciliationConcurrentRotation(t *testing.T) {
	_, f, s := recoveryCase(t, rotateAccess)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	start := owner.start(c, src)
	a, b := start.installations[42].operator, start.installations[43].operator
	approval, ok := a.review(rotateAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	entered, proceed := make(chan struct{}), make(chan struct{})
	f.checks.during = func(*recoverySamples) { close(entered); <-proceed }
	done := make(chan liveResult)
	go func() { done <- owner.reconcileAll(c) }()
	select {
	case <-entered:
	case <-done:
		t.Fatal("skipped verification")
	}
	contended := owner.reconcileAll(c).blocked && !b.release() && a.confirm(approval) == accessRefused
	close(proceed)
	result := <-done
	if !contended || result.blocked || !result.reports[42].pendingReview || a.confirm(approval) != accessRotated {
		t.Fatal("approval raced with verification")
	}
	f.checks.during = nil
	c.pins[0].head = d.pin
	got := owner.reconcileAll(c)
	r := got.reports[42]
	if got.blocked || got.possibleExposure || r.phase != "rotated" || r.operation != 10 || r.credentialGeneration != 3 || r.accessRun != 79 || r.pendingReview || f.calls != 0 || f.retiredCalls != 1 || f.replacementCalls != 1 {
		t.Fatal("successor", got)
	}
}

func TestLiveReconciliationEmpty(t *testing.T) {
	owner := commissionedOwner(t)
	c := emptyCatalog()
	if r := owner.reconcileAll(c); r.blocked || r.possibleExposure || r.reports == nil || len(r.reports) != 0 {
		t.Fatal(r)
	}
	c.revision = 0
	if !owner.reconcileAll(c).blocked {
		t.Fatal("missing revision")
	}
}
