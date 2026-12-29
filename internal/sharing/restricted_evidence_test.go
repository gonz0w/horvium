// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestRestrictedEndpointEvidence(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	for i := range r.restricted {
		x := &r.restricted[i]
		slices.Reverse(x[1:])
		if check() != "" {
			t.Fatal("unordered denials", i)
		}
		for j := range x {
			good := x[j]
			for name, change := range map[string]func(*permissionEvidence[restrictedOutcome]){
				"missing":      func(p *permissionEvidence[restrictedOutcome]) { *p = permissionEvidence[restrictedOutcome]{} },
				"other client": func(p *permissionEvidence[restrictedOutcome]) { *p = r.restricted[1-i][j] },
				"duplicate":    func(p *permissionEvidence[restrictedOutcome]) { *p = x[(j+1)%4] },
				"endpoint":     func(p *permissionEvidence[restrictedOutcome]) { p.server.outcome.acl[0]++ },
				"cache":        func(p *permissionEvidence[restrictedOutcome]) { p.cacheClean = false },
				"stale":        func(p *permissionEvidence[restrictedOutcome]) { p.client.fresh = false },
				"context":      func(p *permissionEvidence[restrictedOutcome]) { p.client.context++; p.server = p.client },
				"profile":      func(p *permissionEvidence[restrictedOutcome]) { p.profile.software[0]++ },
				"cached read":  func(p *permissionEvidence[restrictedOutcome]) { p.client.outcome.uncached = false; p.server = p.client },
				"grant": func(p *permissionEvidence[restrictedOutcome]) {
					p.client.outcome.scope.credentialGeneration++
					p.server = p.client
				},
				"session":    func(p *permissionEvidence[restrictedOutcome]) { p.client.outcome.session++; p.server = p.client },
				"wrong name": func(p *permissionEvidence[restrictedOutcome]) { p.client.outcome.name = "other"; p.server = p.client },
				"object":     func(p *permissionEvidence[restrictedOutcome]) { p.client.outcome.generation++; p.server = p.client },
				"share refused": func(p *permissionEvidence[restrictedOutcome]) {
					p.client.outcome.shareAllowed = false
					p.server = p.client
				},
				"result": func(p *permissionEvidence[restrictedOutcome]) { p.client.outcome.result = 0; p.server = p.client },
				"unknown count": func(p *permissionEvidence[restrictedOutcome]) {
					p.client.outcome.countsObserved = false
					p.server = p.client
				},
				"bytes":   func(p *permissionEvidence[restrictedOutcome]) { p.client.outcome.transferred++; p.server = p.client },
				"content": func(p *permissionEvidence[restrictedOutcome]) { p.client.outcome.after[0]++; p.server = p.client },
			} {
				change(&x[j])
				if check() != failedRestricted {
					t.Fatal(name, i, j)
				}
				x[j] = good
			}
		}
	}
}

func TestRestrictedOutageEvidence(t *testing.T) {
	f := newStricterCase(t)
	c := f.f.accessControl
	r, _ := f.results()
	d := outageControls()
	v := outageTrace(c, &r)
	check := func() bool { return v.matches(d, c, f.f.tree.grant, 77, &r) }
	if !check() {
		t.Fatal("baseline")
	}
	for i := range v {
		for j := range v[i].restricted {
			a := &v[i].restricted[j]
			for _, trace := range []*restrictedTrace{&a.held, &a.fresh} {
				for k := range trace {
					good := trace[k]
					trace[k].client.outcome.name = ""
					trace[k].server = trace[k].client
					if check() {
						t.Fatal("unnamed file", i, j, k)
					}
					trace[k] = good
					trace[k].server.outcome.scope.run++
					if check() {
						t.Fatal("mixed", i, j, k)
					}
					trace[k] = good
				}
			}
			good := *a
			a.held = v[(i+1)%5].restricted[j].held
			if check() {
				t.Fatal("replayed held session", i, j)
			}
			*a = good
			a.fresh = a.held
			if check() {
				t.Fatal("substituted session", i, j)
			}
			*a = good
			a.held[0].client.outcome.handle++
			a.held[0].server = a.held[0].client
			if check() {
				t.Fatal("different handle", i, j)
			}
			*a = good
		}
	}
}

func TestRestrictedEvidenceLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.access.restricted[1][3].server.outcome.result = readSucceeded }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	f.checks.during = func(v *recoverySamples) { v.results.restricted[1][0].server.outcome.digest[0]++ }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedRestricted || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedRestricted || r.accessRun != 0 {
		t.Fatal("suspension", r)
	}
	_, g, _ := recoveryCase(t, rotateAccess)
	requestOutage(g)
	supply := g.checks.during
	g.checks.during = func(v *recoverySamples) {
		supply(v)
		v.continuity[3].restricted[1].fresh[2].client.outcome.transferred++
	}
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	r := start.installations[42].report
	if start.blocked || !start.possibleExposure || r.failure.Check != failedCollection || r.continuityRun != 0 || r.accessRun != 0 {
		t.Fatal("startup", r)
	}
}

func (r *accessResults) fixtureRestricted(c accessControl) {
	for i, login := range r.exchange.logins {
		r.restricted[i] = fixtureRestrictedTrace(c, r, i, login.login.session, c.sessions.contexts[i][0], 0, restrictedCheckpoint{})
	}
}

func fixtureRestrictedTrace(c accessControl, r *accessResults, i int, session, context, handle uint64, step restrictedCheckpoint) (trace restrictedTrace) {
	for j, a := range r.attempts {
		a.session = session
		o := restrictedOutcome{fileAttempt: a, restrictedCheckpoint: step, countsObserved: true, uncached: true, before: r.before.sample.content, after: r.after.sample.content}
		if j == 0 {
			o.handle = handle
			o.before, o.after = a.digest, a.digest
		}
		trace[j] = fixturePermission(c.sessions.sessionProfiles, i, c.login.file, context, o)
	}
	return trace
}

func TestRestrictedNameAtCutover(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) {
		denial := &v.access.restricted[1][3]
		denial.client.outcome.name = "other"
		denial.server = denial.client
	}
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("accepted successor denials for another name")
	}
}
