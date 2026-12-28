// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func fixtureFileSession(c accessControl, who clientLogin, context uint64) sessionEvidence {
	p := c.sessions.clients[0]
	if who.client == c.sessions.clients[1].client {
		p = c.sessions.clients[1]
	}
	facts := negotiatedSession{scope: who.login.scope.sampleScope, server: c.sessions.server, network: c.sessions.network, client: who.client, session: who.login.session, identity: who.login.presented, dialect: p.dialect, signed: true, encrypted: true}
	return sessionEvidence{effective: fixtureSessionIdentity(facts, context), client: facts, server: facts, build: p.build, software: p.software, mount: p.mount, options: p.options, context: context, cacheClean: true, fresh: true, principal: who.login.principal}
}

func TestContentionSessionEvidence(t *testing.T) {
	for _, fixture := range []stricterCase{newStricterCase(t), queuedCase(t)} {
		r, _ := fixture.results()
		for i := range r.contention {
			for j := range r.contention[i].sessions {
				for _, change := range []func(*sessionEvidence){
					func(v *sessionEvidence) { v.server.signed = false; v.client.signed = false },
					func(v *sessionEvidence) { v.client.encrypted = false },
					func(v *sessionEvidence) { v.server.scope.run++ },
					func(v *sessionEvidence) { v.client.session++ },
					func(v *sessionEvidence) { v.fresh = false },
					func(v *sessionEvidence) { v.cacheClean = false },
					func(v *sessionEvidence) { v.context++ },
					func(v *sessionEvidence) { v.principal++ },
					func(v *sessionEvidence) { v.options[0]++ },
					func(v *sessionEvidence) { *v = r.sessions[0] },
				} {
					bad := r
					v := &bad.contention[i].sessions[j]
					change(v)
					if *v == r.contention[i].sessions[j] {
						continue
					}
					if bad.failure(fixture.f.tree.grant, 77, fixture.f.accessControl, fixture.e) != failedExchange {
						t.Fatal("lock evidence", i, j)
					}
				}
			}
		}
	}
}

func TestOutageSessionEvidence(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c := f.f.accessControl
	d := outageControls()
	trace := outageTrace(c, &r)
	for i := range trace {
		for j := range trace[i].clients {
			for _, alter := range []func(*continuityClient){
				func(a *continuityClient) { a.connectedProof.server.encrypted = false },
				func(a *continuityClient) { a.connectedProof.client.scope.credentialGeneration++ },
				func(a *continuityClient) { a.connectedProof.context++ },
				func(a *continuityClient) { a.connectedProof.fresh = false },
				func(a *continuityClient) { a.connectedProof = trace[i].clients[1-j].connectedProof },
				func(a *continuityClient) { a.openedProof.client.session++ },
				func(a *continuityClient) { a.openedProof = a.connectedProof },
			} {
				bad := trace
				alter(&bad[i].clients[j])
				if bad.matches(d, c, f.f.tree.grant, 77, &r) {
					t.Fatal("outage", i, j)
				}
			}
		}
	}
	for _, id := range []uint64{0, 101, 102, 103, 104, c.contention.trials[7].contexts[2], d.heldContexts[0], d.contexts[0][1]} {
		bad, controls := trace, d
		controls.contexts[4][1] = id
		bad[4].clients[1].connectedProof.context = id
		if bad.matches(controls, c, f.f.tree.grant, 77, &r) {
			t.Fatal("shared context", id)
		}
	}
}

func TestSessionContinuityLifecycle(t *testing.T) {
	for _, change := range []func(*accessControl){
		func(c *accessControl) { c.contention.trials[0].contexts[0] = 0 },
		func(c *accessControl) { c.contention.trials[0].contexts[2] = 900 },
		func(c *accessControl) { c.contention.trials[1].contexts[2] = c.sessions.contexts[1][1] },
		func(c *accessControl) { c.contention.trials[7].contexts[0] = c.contention.trials[2].contexts[1] },
		func(c *accessControl) { c.contention.trials[3].holder = c.contention.trials[7].reconnect },
	} {
		p, b := rotationCase(t)
		change(&b.approved.control)
		if p.rotateLocal(b.approved) != rotationRefused || b.retiredCalls != 0 || b.store.writes != 3 {
			t.Fatal("invalid preview")
		}
	}
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.access.contention[7].sessions[2].server.scope.credentialGeneration-- }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	requestOutage(f.recoveryFixture)
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[2].clients[0].connectedProof.server.signed = false }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedCollection || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedCollection || r.continuityRun != 0 {
		t.Fatal("reconcile", r)
	}
	_, g, _ := recoveryCase(t, rotateAccess)
	g.checks.during = func(v *recoverySamples) { v.results.contention[4].sessions[1].fresh = false }
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedExchange {
		t.Fatal("startup")
	}
}
