// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func fixtureRefusal(p sessionProfiles, scope sampleScope, client int, id loginIdentity, context uint64) refusalEvidence {
	e := refusalObservation{scope: scope, server: p.server, network: p.network, client: p.clients[client].client, identity: id, context: context, result: authenticationRefused}
	return refusalEvidence{profile: p.clients[client], client: e, server: e, cacheClean: true, fresh: true}
}

func fixtureAccessRefusals(c accessControl, scope sampleScope) [2][3]refusalEvidence {
	var rows [2][3]refusalEvidence
	for i := range rows {
		for j, id := range [...]loginIdentity{{}, {c.login.file.actor, c.denial.wrongLabel}, c.login.admin} {
			rows[i][j] = fixtureRefusal(c.sessions.sessionProfiles, scope, i, id, c.sessions.refused[i][j])
		}
	}
	return rows
}

func TestAccessRefusalEvidence(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func(v accessResults) failedCheck { return v.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	if check(r) != "" {
		t.Fatal("baseline")
	}
	for i := range r.refusals {
		for j := range r.refusals[i] {
			for name, change := range map[string]func(*refusalEvidence){
				"missing":     func(a *refusalEvidence) { *a = refusalEvidence{} },
				"duplicate":   func(a *refusalEvidence) { *a = r.refusals[i][(j+1)%3] },
				"peer":        func(a *refusalEvidence) { *a = r.refusals[1-i][j] },
				"build":       func(a *refusalEvidence) { a.profile.build[0]++ },
				"dialect":     func(a *refusalEvidence) { a.profile.dialect = smb300 },
				"cache":       func(a *refusalEvidence) { a.cacheClean = false },
				"stale":       func(a *refusalEvidence) { a.fresh = false },
				"credential":  func(a *refusalEvidence) { a.server.scope.credentialGeneration++ },
				"session":     func(a *refusalEvidence) { a.client.session = 31 },
				"principal":   func(a *refusalEvidence) { a.server.principal = 1 },
				"fallback":    func(a *refusalEvidence) { a.server.result = guestLogin },
				"network":     func(a *refusalEvidence) { a.server.network[0]++; a.client = a.server },
				"server":      func(a *refusalEvidence) { a.client.server[0]++; a.server = a.client },
				"run":         func(a *refusalEvidence) { a.client.scope.run++; a.server = a.client },
				"label":       func(a *refusalEvidence) { a.client.identity.credentialLabel++; a.server = a.client },
				"context":     func(a *refusalEvidence) { a.client.context++; a.server = a.client },
				"unreachable": func(a *refusalEvidence) { a.server.result = transportFailure; a.client = a.server },
			} {
				v := r
				change(&v.refusals[i][j])
				if check(v) != failedLogin {
					t.Fatal(name, i, j)
				}
			}
		}
	}
}

func TestRefusalRotation(t *testing.T) {
	for _, alter := range []func(*rotationRequest){
		func(r *rotationRequest) { r.retiredContexts[0] = 0 },
		func(r *rotationRequest) { r.retiredContexts[1] = r.retiredContexts[0] },
		func(r *rotationRequest) { r.retiredContexts[0] = r.control.sessions.refused[1][0] },
		func(r *rotationRequest) { r.retiredContexts[1] = r.control.contention.trials[7].contexts[2] },
		func(r *rotationRequest) { r.control.sessions.refused[1][2] = r.control.sessions.contexts[0][1] },
		func(r *rotationRequest) { r.control.sessions.refused[0][1] = r.control.sessions.refused[1][2] },
		func(r *rotationRequest) { r.control.sessions.refused[0][0] = 0 },
	} {
		p, b := rotationCase(t)
		alter(&b.approved)
		if p.rotateLocal(b.approved) != rotationRefused || b.retiredCalls != 0 || b.store.writes != 3 {
			t.Fatal("invalid controls")
		}
	}
	op, f, s := operatorCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, s)
	f.approved.retiredContexts[0] += 1000
	if !ok || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("review drift")
	}
	for _, alter := range []func(*cutoverProof){
		func(v *cutoverProof) { v.retiredProof[0] = v.retiredProof[1] },
		func(v *cutoverProof) { v.retiredProof[1].server.scope.epoch.incarnation-- },
		func(v *cutoverProof) { v.retiredProof[0].client.result = authenticatedLogin },
		func(v *cutoverProof) { v.retiredProof[1] = v.access.refusals[1][1] },
		func(v *cutoverProof) { v.access.refusals[0][2].server.session = 17 },
	} {
		p, b := rotationCase(t)
		b.duringCutover = alter
		if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
			t.Fatal("unverified cutover")
		}
	}
}

func TestRefusalOutage(t *testing.T) {
	f := newStricterCase(t)
	c := f.f.accessControl
	r, _ := f.results()
	d := outageControls()
	trace := outageTrace(c, &r)
	for i := range trace {
		for j := range trace[i].clients {
			v := trace
			v[i].clients[j].deniedProof.server.result = transportFailure
			if v.matches(d, c, f.f.tree.grant, 77, &r) {
				t.Fatal("outage", i, j)
			}
		}
	}
	for _, id := range []uint64{0, c.sessions.contexts[1][0], c.sessions.refused[0][2], c.contention.trials[3].contexts[2], d.heldContexts[1], d.contexts[4][1], d.deniedContexts[0][0]} {
		controls, v := d, trace
		controls.deniedContexts[3][1] = id
		a := &v[3].clients[1].deniedProof
		a.client.context, a.server.context = id, id
		if v.matches(controls, c, f.f.tree.grant, 77, &r) {
			t.Fatal("reused", id)
		}
	}
}

func TestRefusalRecovery(t *testing.T) {
	owner, op, f, c := readinessCase(t, rotateAccess)
	f.checks.during = func(v *recoverySamples) { v.results.refusals[1][2].server.result = guestLogin }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedLogin || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedLogin || r.accessRun != 0 {
		t.Fatal("reconcile", r)
	}
	_, g, _ := recoveryCase(t, rotateAccess)
	requestOutage(g)
	supply := g.checks.during
	g.checks.during = func(v *recoverySamples) { supply(v); v.continuity[4].clients[0].deniedProof.cacheClean = false }
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedCollection {
		t.Fatal("startup")
	}
}
