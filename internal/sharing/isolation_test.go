// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureIsolationControl() isolationControl {
	return isolationControl{
		sentinelFS: 91, sentinelID: 92, sentinelGeneration: 93, link: 101, snapshot: 102, stream: 103,
		permissions: [32]byte{1}, contents: [32]byte{2}, sentinel: [32]byte{3}, unrelated: [32]byte{4},
	}
}

func fixtureIsolation(c accessControl, r *accessResults) [64]isolationAttempt {
	var rows [64]isolationAttempt
	n := 0
	d := c.isolation
	state := isolationState{c.denial.namespace, d.permissions, d.contents, d.sentinel, d.unrelated}
	for i, login := range r.exchange.logins {
		a := isolationAttempt{isolationOutcome: isolationOutcome{client: login.client, session: login.login.session, scope: r.before.sample.scope, authenticated: true, shareAllowed: true, countsObserved: true, result: aclDenied, before: state, after: state}}
		add := func(k isolationKey) {
			a.key = k
			a.proof = fixturePermission(c.sessions.sessionProfiles, i, c.login.file, c.sessions.contexts[i][0], a.isolationOutcome)
			rows[n] = a
			n++
		}
		for _, s := range append(slices.Clone(r.tree[:]), r.before.sample) {
			k := isolationKey{object: s.id, generation: s.generation, filesystem: s.scope.filesystemGUID, route: directObject}
			for _, op := range []rights{editACL, transferOwnership, delegateAccess, executeFile, removeRoot} {
				if op == executeFile && s.kind != fileSample || op == removeRoot && s.parent != 0 {
					continue
				}
				k.operation = op
				k.recipient = 0
				if op == delegateAccess {
					k.recipient = c.denial.outsider.actor
				}
				add(k)
			}
		}
		for _, op := range []rights{readFile, writeFile} {
			add(isolationKey{siblingLink, d.link, d.sentinelFS, d.sentinelID, d.sentinelGeneration, op, 0})
			add(isolationKey{snapshotView, d.snapshot, a.scope.filesystemGUID, c.control, c.controlGeneration, op, 0})
			add(isolationKey{alternateStream, d.stream, a.scope.filesystemGUID, c.control, c.controlGeneration, op, 0})
		}
	}
	return rows
}

func TestGranteeIsolationCoverage(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	v, _ := c.results()
	slices.Reverse(v.isolation[:])
	check := func() bool {
		return p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { return v, true })
	}
	if !check() {
		t.Fatal("valid unordered evidence refused")
	}
	for i, row := range v.isolation {
		v.isolation[i] = v.isolation[(i+1)%len(v.isolation)]
		if check() {
			t.Fatal("duplicate replaced required attempt", i)
		}
		v.isolation[i] = row
		v.isolation[i].result = aclAllowed
		if check() {
			t.Fatal("allowed forbidden operation", i)
		}
		v.isolation[i] = row
	}
	for name, change := range map[string]func(*isolationAttempt){
		"wrong session":    func(a *isolationAttempt) { a.session++ },
		"other client":     func(a *isolationAttempt) { a.client++ },
		"guest":            func(a *isolationAttempt) { a.authenticated = false },
		"share refusal":    func(a *isolationAttempt) { a.shareAllowed = false },
		"missing outcome":  func(a *isolationAttempt) { a.result = 0 },
		"unknown counts":   func(a *isolationAttempt) { a.countsObserved = false },
		"returned":         func(a *isolationAttempt) { a.returned = 1 },
		"committed":        func(a *isolationAttempt) { a.committed = 1 },
		"entry":            func(a *isolationAttempt) { a.entries = 1 },
		"wrong credential": func(a *isolationAttempt) { a.scope.credentialGeneration++ },
		"stale run":        func(a *isolationAttempt) { a.scope.run++ },
		"ACL":              func(a *isolationAttempt) { a.after.permissions[0]++ },
		"file":             func(a *isolationAttempt) { a.before.contents[0]++ },
		"namespace":        func(a *isolationAttempt) { a.after.namespace[0]++ },
		"sentinel":         func(a *isolationAttempt) { a.before.sentinel[0]++; a.after = a.before },
		"export":           func(a *isolationAttempt) { a.after.unrelated[0]++ },
		"substitution":     func(a *isolationAttempt) { a.key.object++ },
		"generation":       func(a *isolationAttempt) { a.key.generation++ },
		"filesystem":       func(a *isolationAttempt) { a.key.filesystem++ },
		"different view":   func(a *isolationAttempt) { a.key.token++ },
		"other recipient":  func(a *isolationAttempt) { a.key.recipient++ },
		"combined":         func(a *isolationAttempt) { a.key.operation |= listDir },
	} {
		t.Run(name, func(t *testing.T) {
			for _, i := range []int{0, 1, 2, 29, 32, 63} {
				old := v.isolation[i]
				change(&v.isolation[i])
				if check() {
					t.Fatal("accepted contradiction", i)
				}
				v.isolation[i] = old
			}
		})
	}
}

func TestGranteeIsolationControls(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	for name, change := range map[string]func(*isolationControl){
		"same filesystem":  func(d *isolationControl) { d.sentinelFS = 32 },
		"missing identity": func(d *isolationControl) { d.sentinelID = 0 },
		"generation":       func(d *isolationControl) { d.sentinelGeneration = 0 },
		"missing link":     func(d *isolationControl) { d.link = 0 },
		"reused token":     func(d *isolationControl) { d.stream = d.snapshot },
		"missing export":   func(d *isolationControl) { d.unrelated = [32]byte{} },
		"missing sentinel": func(d *isolationControl) { d.sentinel = [32]byte{} },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			change(&c.f.isolation)
			if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
				t.Fatal("invalid controls")
			}
		})
	}
}

func TestGranteeIsolationRecovery(t *testing.T) {
	o, f, s := recoveryCase(t, rotateAccess)
	r, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(r) != accessRotated {
		t.Fatal("rotation")
	}
	f.checks.during = func(v *recoverySamples) { v.results.isolation[0].scope.credentialGeneration-- }
	report, ok := o.reconcile()
	if !ok || !report.possibleExposure || report.phase != "suspended" || report.accessRun != 0 {
		t.Fatal("mixed credential generations")
	}
	if next, ok := f.restart(t).reconcile(); !ok || !next.blocked || f.checks.reads != 1 {
		t.Fatal("automatic clearance")
	}
	_, f, _ = recoveryCase(t, removeAccess)
	f.checks.during = func(v *recoverySamples) { v.results.isolation[63].committed++ }
	c, src, _, _ := startupCase(f)
	result := new(operationOwner).start(c, src)
	if result.blocked || !result.possibleExposure || result.installations[42].report.phase != "suspended" {
		t.Fatal("startup accepted stream write")
	}
}

func TestGranteeIsolationInvalidatesPendingApproval(t *testing.T) {
	o, f, s := recoveryCase(t, removeAccess)
	approval, ok := o.review(removeAccess, 10, s)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(v *recoverySamples) {
		for i := range v.results.isolation {
			a := &v.results.isolation[i]
			if a.key.operation == delegateAccess && a.key.object == v.results.before.sample.id && a.session == v.results.exchange.logins[1].login.session {
				a.result = aclAllowed
				return
			}
		}
		t.Fatal("missing restricted sibling delegation")
	}
	report, ok := o.reconcile()
	if !ok || !report.blocked || !report.possibleExposure || report.pendingReview || report.phase != "suspended" || o.confirm(approval) != accessRefused || f.calls != 0 {
		t.Fatal("delegation left a usable approval")
	}
}
