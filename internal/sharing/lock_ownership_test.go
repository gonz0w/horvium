// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestLockOwnershipCoverage(t *testing.T) {
	for _, f := range []stricterCase{newStricterCase(t), queuedCase(t)} {
		r, _ := f.results()
		check := func() bool { return r.contentionMatches(f.f.accessControl) }
		if !check() {
			t.Fatal("baseline")
		}
		for i := range r.contention {
			a := &r.contention[i]
			for j := range a.evidence {
				p := &a.evidence[j]
				good := *p
				*p = lockEvidence{}
				if check() {
					t.Fatal("missing", i, j)
				}
				*p = a.evidence[(j+1)%8]
				if check() {
					t.Fatal("replayed", i, j)
				}
				*p = good
				p.server.owner.session++
				if check() {
					t.Fatal("wrong owner", i, j)
				}
				*p = good
				p.server.waiter.request++
				if check() {
					t.Fatal("wrong waiter", i, j)
				}
				*p = good
				p.client.step.elapsedMS++
				if check() {
					t.Fatal("elapsed", i, j)
				}
				*p = good
			}
			for name, alter := range map[string]func(*[8]lockEvidence){
				"early acquisition":    func(e *[8]lockEvidence) { e[1].server.owner = e[3].server.owner },
				"holder after release": func(e *[8]lockEvidence) { e[2].server.owner = e[0].server.owner },
				"wrong range":          func(e *[8]lockEvidence) { e[0].server.owner.offset++ },
				"lost writer":          func(e *[8]lockEvidence) { e[4].server.owner = lockClaim{} },
				"wrong request":        func(e *[8]lockEvidence) { e[3].server.owner.request++ },
				"lingering writer":     func(e *[8]lockEvidence) { e[5].server.owner = e[4].server.owner },
				"incomplete":           func(e *[8]lockEvidence) { e[6].server.complete = false },
				"cached":               func(e *[8]lockEvidence) { e[7].uncached = false },
				"stale client":         func(e *[8]lockEvidence) { e[1].client.fresh = false },
				"stale server":         func(e *[8]lockEvidence) { e[3].server.fresh = false },
				"client build":         func(e *[8]lockEvidence) { e[6].profile.build[0]++ },
				"context":              func(e *[8]lockEvidence) { e[7].client.context++; e[7].server.lockObservation = e[7].client },
				"network":              func(e *[8]lockEvidence) { e[1].server.network[0]++ },
				"server":               func(e *[8]lockEvidence) { e[0].client.server[0]++ },
				"credential":           func(e *[8]lockEvidence) { e[2].server.scope.credentialGeneration++ },
				"file":                 func(e *[8]lockEvidence) { e[4].client.file.generation++; e[4].server.lockObservation = e[4].client },
				"mode":                 func(e *[8]lockEvidence) { e[1].client.mode = 0 },
				"conflicting write":    func(e *[8]lockEvidence) { e[1].server.step.committed++ },
				"reader":               func(e *[8]lockEvidence) { e[7].client.step.session = e[6].client.step.session },
			} {
				good := a.evidence
				alter(&a.evidence)
				if check() {
					t.Fatal(name, i)
				}
				a.evidence = good
			}
			if f.f.contention.trials[i].retry == 0 {
				for _, j := range []int{1, 2} {
					good := a.evidence[j]
					a.evidence[j].server.waiter = lockClaim{}
					if check() {
						t.Fatal("lost queued request", i, j)
					}
					a.evidence[j] = good
				}
			}
		}
	}
}

func TestLockOwnershipLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { e := &v.access.contention[7].evidence; e[5].server.owner = e[3].server.owner }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(v *recoverySamples) { v.results.contention[1].evidence[2].server.complete = false }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedExchange || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedExchange || r.accessRun != 0 || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("suspension", r)
	}
	_, g, _ := recoveryCase(t, rotateAccess)
	g.checks.during = func(v *recoverySamples) { v.results.contention[3].evidence[7].uncached = false }
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedExchange {
		t.Fatal("startup")
	}
}

func (a *lockTrial) fixtureOwnership(c accessControl, i int) {
	claim := func(s lockStep) lockClaim {
		return lockClaim{s.client, s.session, s.request, s.offset, s.length}
	}
	for j, step := range a.steps {
		client, role := 1-i/4, 1
		if j == 0 || j == 2 || j == 7 {
			client, role = i/4, 0
			if j == 7 && i%2 == 1 {
				role = 2
			}
		}
		event := lockObservation{
			scope: a.sample.scope, file: exchangeFile{a.sample.id, a.sample.generation}, mode: a.mode,
			server: c.sessions.server, network: c.sessions.network, identity: a.sessions[role].client.identity,
			context: a.sessions[role].context, step: step, fresh: true,
		}
		v := lockInventory{lockObservation: event, complete: true}
		if j < 2 {
			v.owner = claim(a.steps[0])
		}
		if (j == 1 || j == 2) && a.steps[1].outcome == waitingLock {
			v.waiter = claim(a.steps[1])
		}
		if j == 3 || j == 4 {
			v.owner = claim(a.steps[3])
		}
		a.evidence[j] = lockEvidence{profile: c.sessions.clients[client], client: event, server: v, uncached: j >= 6}
	}
}
