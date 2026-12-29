// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureSessions() sessionControls {
	return sessionControls{management: fixtureManagementControl(32, 501), refused: [2][3]uint64{{301, 302, 303}, {304, 305, 306}}, contexts: [2][2]uint64{{101, 102}, {103, 104}}, sessionProfiles: sessionProfiles{server: [32]byte{1}, network: [32]byte{2}, clients: [2]clientProfile{
		{client: 51, build: [32]byte{3}, software: [32]byte{4}, mount: [32]byte{5}, options: [32]byte{6}, dialect: smb311},
		{client: 52, build: [32]byte{7}, software: [32]byte{8}, mount: [32]byte{9}, options: [32]byte{10}, dialect: smb302},
	}}}
}

func fixtureSessionEvidence(c accessControl, r *accessResults) [4]sessionEvidence {
	var result [4]sessionEvidence
	for i, who := range r.exchange.logins {
		p := c.sessions.clients[i]
		for j, id := range []loginIdentity{who.login.presented, c.denial.outsider} {
			session := who.login.session
			if j == 1 {
				session = c.denial.clients[i].session
			}
			facts := negotiatedSession{scope: who.login.scope.sampleScope, server: c.sessions.server, network: c.sessions.network, client: who.client, session: session, identity: id, dialect: p.dialect, signed: true, encrypted: true}
			result[2*i+j] = sessionEvidence{client: facts, server: facts, build: p.build, software: p.software, mount: p.mount, options: p.options, context: c.sessions.contexts[i][j], cacheClean: true, fresh: true, principal: id.actor}
			if j == 0 {
				result[2*i+j].effective = fixtureSessionIdentity(facts, c.sessions.contexts[i][j])
			} else {
				result[2*i+j].effective = fixtureVisitor(facts.scope, facts.client, session, c.sessions.contexts[i][j])
			}
		}
	}
	return result
}

func TestSessionEvidence(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	fixture := newStricterCase(t)
	c := fixture.f.accessControl
	r, _ := fixture.results()
	verify := func(v accessResults) bool {
		return p.verifyAccess(9, s, 77, c, func() (accessResults, bool) { return v, true })
	}
	slices.Reverse(r.sessions[:])
	if !verify(r) {
		t.Fatal("unordered")
	}
	for i := range r.sessions {
		for name, change := range map[string]func(*sessionEvidence){
			"missing":             func(v *sessionEvidence) { *v = sessionEvidence{} },
			"duplicate":           func(v *sessionEvidence) { *v = r.sessions[(i+1)%4] },
			"OS":                  func(v *sessionEvidence) { v.build[0]++ },
			"client version":      func(v *sessionEvidence) { v.software[0]++ },
			"mount":               func(v *sessionEvidence) { v.mount[0]++ },
			"options":             func(v *sessionEvidence) { v.options[0]++ },
			"context":             func(v *sessionEvidence) { v.context++ },
			"cached":              func(v *sessionEvidence) { v.cacheClean = false },
			"old login":           func(v *sessionEvidence) { v.fresh = false },
			"principal":           func(v *sessionEvidence) { v.principal++ },
			"client disagreement": func(v *sessionEvidence) { v.client.signed = false },
			"server disagreement": func(v *sessionEvidence) { v.server.encrypted = false },
		} {
			bad := r
			change(&bad.sessions[i])
			if verify(bad) {
				t.Fatal(name, i)
			}
		}
		for name, change := range map[string]func(*negotiatedSession){
			"server":    func(v *negotiatedSession) { v.server[0]++ },
			"network":   func(v *negotiatedSession) { v.network[0]++ },
			"client":    func(v *negotiatedSession) { v.client++ },
			"service":   func(v *negotiatedSession) { v.scope.epoch.incarnation++ },
			"run":       func(v *negotiatedSession) { v.scope.run++ },
			"binding":   func(v *negotiatedSession) { v.scope.credentialGeneration++ },
			"session":   func(v *negotiatedSession) { v.session++ },
			"actor":     func(v *negotiatedSession) { v.identity.actor++ },
			"label":     func(v *negotiatedSession) { v.identity.credentialLabel++ },
			"downgrade": func(v *negotiatedSession) { v.dialect = smb300 },
			"unsigned":  func(v *negotiatedSession) { v.signed = false },
			"plaintext": func(v *negotiatedSession) { v.encrypted = false },
		} {
			bad := r
			v := &bad.sessions[i]
			change(&v.client)
			v.server = v.client
			if verify(bad) {
				t.Fatal(name, i)
			}
		}
	}
}

func TestSessionEvidenceControls(t *testing.T) {
	for name, change := range map[string]func(*sessionControls){
		"server":          func(c *sessionControls) { c.server = [32]byte{} },
		"network":         func(c *sessionControls) { c.network = [32]byte{} },
		"wrong client":    func(c *sessionControls) { c.clients[0].client++ },
		"OS":              func(c *sessionControls) { c.clients[0].build = [32]byte{} },
		"software":        func(c *sessionControls) { c.clients[1].software = [32]byte{} },
		"mount":           func(c *sessionControls) { c.clients[1].mount = [32]byte{} },
		"options":         func(c *sessionControls) { c.clients[0].options = [32]byte{} },
		"unknown dialect": func(c *sessionControls) { c.clients[0].dialect = 99 },
		"empty context":   func(c *sessionControls) { c.contexts[0][0] = 0 },
		"shared context":  func(c *sessionControls) { c.contexts[1][1] = c.contexts[0][0] },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := rotationCase(t)
			change(&b.approved.control.sessions)
			if p.rotateLocal(b.approved) != rotationRefused || b.retiredCalls != 0 || b.store.writes != 3 {
				t.Fatal("intent")
			}
			fixture := newStricterCase(t)
			change(&fixture.f.sessions)
			r, _ := fixture.results()
			if r.failure(fixture.f.tree.grant, 77, fixture.f.accessControl, fixture.e) != failedLogin {
				t.Fatal("matching invalid controls")
			}
		})
	}
}

func TestSessionEvidenceLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.access.sessions[3].server.scope.credentialGeneration-- }
	if p.rotateLocal(b.approved) != rotationUncertain || b.store.writes != 4 || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	op, backend, s := operatorCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, s)
	backend.approved.control.sessions.clients[1].options[0]++
	if !ok || op.confirm(preview) != accessRefused || backend.retiredCalls != 0 {
		t.Fatal("changed review")
	}
	owner, o, f, c := readinessCase(t, rotateAccess)
	f.checks.during = func(v *recoverySamples) { v.results.sessions[1].fresh = false }
	audit := owner.auditAccess(c, nil)
	if audit.blocked || !audit.possibleExposure || audit.reports[42].failure.Check != failedLogin || f.dir.acks != 0 {
		t.Fatal("audit", audit)
	}
	if r, ok := o.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedLogin || r.accessRun != 0 || f.dir.acks != 1 {
		t.Fatal("reconciliation", r)
	}
	_, g, _ := recoveryCase(t, rotateAccess)
	g.checks.during = func(v *recoverySamples) { v.results.sessions[2].client.encrypted = false }
	catalog, src, d, _ := startupCase(g)
	result := new(operationOwner).start(catalog, src)
	if result.blocked || !result.possibleExposure || result.installations[42].report.failure.Check != failedLogin || d.acks != 1 {
		t.Fatal("startup")
	}
}

func TestSessionEvidenceDialectAndSeparation(t *testing.T) {
	for _, d := range []smbDialect{smb300, smb302, smb311} {
		fixture := newStricterCase(t)
		fixture.f.sessions.clients[1].dialect = d
		r, _ := fixture.results()
		if check := r.failure(fixture.f.tree.grant, 77, fixture.f.accessControl, fixture.e); check != "" {
			t.Fatal(d, check)
		}
	}
	for _, session := range []uint64{0, 31, 71, 61} {
		p, b := rotationCase(t)
		b.approved.control.denial.clients[1].session = session
		if p.rotateLocal(b.approved) != rotationRefused || b.store.writes != 3 || b.retiredCalls != 0 {
			t.Fatal("invalid nonmember session", session)
		}
	}
}
