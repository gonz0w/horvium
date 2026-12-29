// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestContinuityDenialMatrix(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	check := func() bool { return trace.matches(d, c, f.f.tree.grant, 77, &r) }
	for i := range trace {
		rows := &trace[i].denials
		slices.Reverse(rows[:])
		if !check() {
			t.Fatal("unordered", i)
		}
		for j := range rows {
			a := &rows[j]
			good := *a
			a.proof.server.context++
			if check() {
				t.Fatal("unpaired", i, j)
			}
			*a = good
			a.returned = 1
			a.proof.client.outcome, a.proof.server.outcome = a.denialOutcome, a.denialOutcome
			if check() {
				t.Fatal("disclosure", i, j)
			}
			*a = good
		}
		for _, change := range []func(*denialAttempt){
			func(a *denialAttempt) { a.checkpoint.elapsedMS++ },
			func(a *denialAttempt) { a.checkpoint.management.generation++ },
			func(a *denialAttempt) { a.checkpoint.helper.state = 0 },
			func(a *denialAttempt) { a.controlSession = d.sessions[i][0] },
			func(a *denialAttempt) { a.after.acl[0]++ },
			func(a *denialAttempt) { a.committed++ },
			func(a *denialAttempt) { a.effective.checkpoint = 0 },
			func(a *denialAttempt) { a.effective.groups[0] = 2001 },
			func(a *denialAttempt) { a.reason = loginRejected },
		} {
			// Client two, authenticated nonmember write after reversing the matrix.
			a := &rows[8]
			good := *a
			change(a)
			a.proof.client.outcome, a.proof.server.outcome = a.denialOutcome, a.denialOutcome
			if check() {
				t.Fatal("contradictory endpoints", i)
			}
			*a = good
		}
		first := rows[0]
		rows[0] = rows[1]
		if check() {
			t.Fatal("duplicate", i)
		}
		rows[0] = first
		if i > 0 {
			rows[0] = trace[i-1].denials[0]
			if check() {
				t.Fatal("replay", i)
			}
			rows[0] = first
		}
	}
}

func TestContinuityDenialLogins(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	for i := range trace {
		for j := range trace[i].clients {
			a := &trace[i].clients[j]
			good := *a
			for _, change := range []func(*continuityClient){
				func(a *continuityClient) { a.outsider.server.signed = false },
				func(a *continuityClient) { a.outsider.client.encrypted = false },
				func(a *continuityClient) { a.outsider.effective.administrator = true },
				func(a *continuityClient) { a.outsider.effective.checkpoint++ },
				func(a *continuityClient) { a.outsider = a.connectedProof },
				func(a *continuityClient) { a.anonymous.server.result = guestLogin },
				func(a *continuityClient) { a.anonymous.cacheClean = false },
				func(a *continuityClient) { a.admin.client.result = transportFailure },
				func(a *continuityClient) { a.admin.server.session = 32 },
				func(a *continuityClient) { a.admin = a.deniedProof },
			} {
				change(a)
				if trace.matches(d, c, f.f.tree.grant, 77, &r) {
					t.Fatal("login", i, j)
				}
				*a = good
			}
		}
	}
	for _, change := range []func(*outageLoginControl){
		func(a *outageLoginControl) { a.session = d.heldSessions[1] },
		func(a *outageLoginControl) { a.session = d.sessions[4][0] },
		func(a *outageLoginControl) { a.session = d.logins[0][1].session },
		func(a *outageLoginControl) { a.context = c.sessions.management.contexts[0] },
		func(a *outageLoginControl) { a.admin = d.deniedContexts[0][0] },
		func(a *outageLoginControl) { a.anonymous = a.context },
		func(a *outageLoginControl) { a.context = 0 },
	} {
		bad := d
		change(&bad.logins[4][1])
		if bad.valid(c, r.tree[0].scope, r.logins) {
			t.Fatal("aliased control")
		}
	}
}

func TestContinuityDenialLifecycle(t *testing.T) {
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	requestOutage(f.recoveryFixture)
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[1].denials[0].effective.user.uid++ }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedCollection || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedCollection || r.continuityRun != 0 || r.accessRun != 0 || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("suspension", r)
	}
	o, g, s := recoveryCase(t, rotateAccess)
	p, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(p) != accessRotated {
		t.Fatal("rotate")
	}
	requestOutage(g)
	supply = g.checks.during
	g.checks.during = func(v *recoverySamples) { supply(v); v.continuity[3].clients[1].admin.fresh = false }
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedCollection {
		t.Fatal("startup")
	}
}
