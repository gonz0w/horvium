// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestContinuityPermissions(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	check := func() bool { return trace.matches(d, c, f.f.tree.grant, 77, &r) }
	for i := range trace {
		p := trace[i].policy
		slices.Reverse(p.evaluation.rows[:])
		slices.Reverse(p.tree[:])
		slices.Reverse(p.held[:])
		slices.Reverse(p.fresh[:])
		if !check() {
			t.Fatal("unordered", i)
		}
		trace[i].policy = nil
		if check() {
			t.Fatal("missing", i)
		}
		trace[i].policy = p
		for name, change := range map[string]func(*continuityPermissions){
			"scope":        func(p *continuityPermissions) { p.scope.run++ },
			"checkpoint":   func(p *continuityPermissions) { p.checkpoint.elapsedMS++ },
			"revision":     func(p *continuityPermissions) { p.evaluation.assignment.target.revision++ },
			"decision":     func(p *continuityPermissions) { p.evaluation.rows[0].result = aclAllowed },
			"object scope": func(p *continuityPermissions) { p.tree[1].scope.location.canonicalPath += "/other" },
			"tree":         func(p *continuityPermissions) { p.tree[0] = p.tree[1] },
			"group ACL":    func(p *continuityPermissions) { p.tree[3].checks.group = decisions{} },
			"rights":       func(p *continuityPermissions) { p.tree[3].checks.outsider.allowed |= readFile },
			"ownership":    func(p *continuityPermissions) { p.tree[2].ownerUID++ },
			"file":         func(p *continuityPermissions) { p.restricted.acl[0]++ },
			"session":      func(p *continuityPermissions) { p.held[0] = p.fresh[0] },
			"context":      func(p *continuityPermissions) { p.fresh[32].proof.server.context++ },
			"duplicate":    func(p *continuityPermissions) { p.fresh[0] = p.fresh[1] },
			"ordinary":     func(p *continuityPermissions) { p.held[1] = r.isolation[1] },
		} {
			bad := *p
			change(&bad)
			trace[i].policy = &bad
			if check() {
				t.Fatal(name, i)
			}
			trace[i].policy = p
		}
		for _, rows := range []*[64]isolationAttempt{&p.held, &p.fresh} {
			for j := range rows {
				a := &rows[j]
				good := *a
				a.result = aclAllowed
				a.proof.client.outcome, a.proof.server.outcome = a.isolationOutcome, a.isolationOutcome
				if check() {
					t.Fatal("forbidden operation", i, j)
				}
				*a = good
			}
			for name, change := range map[string]func(*isolationAttempt){
				"time":       func(a *isolationAttempt) { a.checkpoint.elapsedMS++ },
				"management": func(a *isolationAttempt) { a.checkpoint.management.generation++ },
				"helper":     func(a *isolationAttempt) { a.checkpoint.helper.state = 0 },
				"write":      func(a *isolationAttempt) { a.committed++ },
				"disclosure": func(a *isolationAttempt) { a.returned++ },
				"sentinel":   func(a *isolationAttempt) { a.after.sentinel[0]++ },
				"route":      func(a *isolationAttempt) { a.key.token++ },
			} {
				a := &rows[0]
				good := *a
				change(a)
				a.proof.client.outcome, a.proof.server.outcome = a.isolationOutcome, a.isolationOutcome
				if check() {
					t.Fatal(name, i)
				}
				*a = good
			}
		}
		if i > 0 {
			good := p.held[0]
			p.held[0] = trace[i-1].policy.held[0]
			if check() {
				t.Fatal("replayed held attempt", i)
			}
			p.held[0] = good
		}
	}
	if !check() {
		t.Fatal("restored")
	}
}

func TestContinuityPermissionLifecycle(t *testing.T) {
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	requestOutage(f.recoveryFixture)
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[1].policy.evaluation.rows[0].result = aclDenied }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedCollection || f.dir.acks != 0 {
		t.Fatal("transient ACL", got)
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
	g.checks.during = func(v *recoverySamples) { supply(v); v.continuity[3].policy.fresh[63].proof.server.outcome.committed++ }
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedCollection {
		t.Fatal("isolated write")
	}
}

func fixtureContinuityPermissions(r *accessResults, d continuityControl, i int, step restrictedCheckpoint, c accessControl) *continuityPermissions {
	scope := r.tree[0].scope
	intent := permissionIntent{scope.subject, scope.group, enrollment{31, 32, 12}}
	p := &continuityPermissions{scope: scope, checkpoint: step, tree: r.tree, restricted: r.before, evaluation: fixtureEvaluation(intent, 3, syntheticGrant().acl, scope.epoch)}
	p.inventory = preservationTree{true, scope, slices.Clone(r.inventory.rows)}
	p.target = fixtureTargetProof(scope, activeCredential)
	p.target.checkpoint = step
	bind := func(rows *[64]isolationAttempt, sessions, contexts [2]uint64) {
		for k := range rows {
			j := k / 32
			row := &rows[k]
			row.isolationOutcome = r.isolation[k].isolationOutcome
			row.checkpoint = step
			row.session = sessions[j]
			row.proof = fixturePermission(c.sessions.sessionProfiles, j, c.login.file, contexts[j], row.isolationOutcome)
		}
	}
	bind(&p.held, d.heldSessions, d.heldContexts)
	bind(&p.fresh, d.sessions[i], d.contexts[i])
	return p
}
