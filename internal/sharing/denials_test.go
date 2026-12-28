// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureDenialControl() denialControl {
	return denialControl{nonmember: fixtureNonmember(), clients: [2]denialClient{{51, 61}, {52, 62}}, outsider: loginIdentity{3, 23}, wrongLabel: 24, name: "sample café.txt", namespace: [32]byte{8}}
}

func fixtureDenials(c accessControl, s sampleScope) [24]denialAttempt {
	var rows [24]denialAttempt
	n := 0
	d := c.denial
	state := denialState{d.namespace, c.controlContent, c.controlACL}
	for i, client := range d.clients {
		for _, id := range []loginIdentity{d.outsider, {}, {c.login.file.actor, d.wrongLabel}} {
			a := denialAttempt{denialOutcome: denialOutcome{scope: s, controlSession: c.session, client: client.id, presented: id, login: authenticationRefused, reason: loginRejected, countsObserved: true, before: state, after: state}}
			context := c.sessions.refused[i][1]
			if id == (loginIdentity{}) {
				context = c.sessions.refused[i][0]
			}
			if id == d.outsider {
				context = c.sessions.contexts[i][1]
				a.login = authenticatedLogin
				a.principal = id.actor
				a.session = client.session
				a.reason = accessRejected
				a.effective = fixtureVisitor(s, client.id, client.session, context)
			}
			for _, op := range []denialOperation{denyConnect, denyList, denyRead, denyWrite} {
				a.operation = op
				a.object, a.generation = s.location.root, s.location.rootGeneration
				if op == denyRead || op == denyWrite {
					a.object, a.generation, a.name = c.control, c.controlGeneration, d.name
				}
				a.proof = fixturePermission(c.sessions.sessionProfiles, i, id, context, a.denialOutcome)
				rows[n] = a
				n++
			}
		}
	}
	return rows
}

func TestAccessDenialsMatrix(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	v, _ := c.results()
	check := func(r accessResults) bool {
		return p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { return r, true })
	}
	slices.Reverse(v.denials[:])
	if !check(v) {
		t.Fatal("valid unordered denials")
	}
	for i := range v.denials {
		bad := v
		bad.denials[i] = bad.denials[(i+1)%24]
		if check(bad) {
			t.Fatal("duplicate replaced required attempt", i)
		}
	}
	for name, alter := range map[string]func(*denialAttempt){
		"other client":     func(a *denialAttempt) { a.client++ },
		"wrong login":      func(a *denialAttempt) { a.presented.credentialLabel++ },
		"guest":            func(a *denialAttempt) { a.login = guestLogin },
		"transport":        func(a *denialAttempt) { a.login = transportFailure },
		"principal":        func(a *denialAttempt) { a.principal++ },
		"session":          func(a *denialAttempt) { a.session++ },
		"positive control": func(a *denialAttempt) { a.controlSession++ },
		"other grant":      func(a *denialAttempt) { a.scope.credentialGeneration++ },
		"other run":        func(a *denialAttempt) { a.scope.run++ },
		"object":           func(a *denialAttempt) { a.object++ },
		"generation":       func(a *denialAttempt) { a.generation++ },
		"name":             func(a *denialAttempt) { a.name = "another" },
		"missing outcome":  func(a *denialAttempt) { a.reason = 0 },
		"unknown counts":   func(a *denialAttempt) { a.countsObserved = false },
		"listing":          func(a *denialAttempt) { a.entries++ },
		"disclosure":       func(a *denialAttempt) { a.returned++ },
		"write":            func(a *denialAttempt) { a.committed++ },
		"namespace":        func(a *denialAttempt) { a.after.namespace[0]++ },
		"ACL":              func(a *denialAttempt) { a.before.acl[0]++ },
		"content":          func(a *denialAttempt) { a.before.content[0]++; a.after.content = a.before.content },
	} {
		t.Run(name, func(t *testing.T) {
			for _, i := range []int{0, 4, 8, 12, 16, 20} {
				bad := v
				alter(&bad.denials[i])
				if check(bad) {
					t.Fatal("accepted contradictory evidence", i)
				}
			}
		})
	}
}

func TestAccessDenialsControls(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	for name, change := range map[string]func(*denialControl){
		"missing client":        func(d *denialControl) { d.clients[0].id = 0 },
		"same client":           func(d *denialControl) { d.clients[1].id = d.clients[0].id },
		"same session":          func(d *denialControl) { d.clients[1].session = d.clients[0].session },
		"management session":    func(d *denialControl) { d.clients[0].session = 32 },
		"file session":          func(d *denialControl) { d.clients[0].session = 31 },
		"file actor":            func(d *denialControl) { d.outsider.actor = 1 },
		"admin actor":           func(d *denialControl) { d.outsider.actor = 2 },
		"correct credential":    func(d *denialControl) { d.wrongLabel = 21 },
		"management credential": func(d *denialControl) { d.outsider.credentialLabel = 22 },
		"shared credential":     func(d *denialControl) { d.wrongLabel = d.outsider.credentialLabel },
		"missing namespace":     func(d *denialControl) { d.namespace = [32]byte{} },
		"path":                  func(d *denialControl) { d.name = "../file" },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			change(&c.f.denial)
			if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
				t.Fatal("bad independent controls")
			}
		})
	}
}

func TestAccessDenialsRecovery(t *testing.T) {
	o, f, s := recoveryCase(t, rotateAccess)
	r, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(r) != accessRotated {
		t.Fatal("rotation")
	}
	f.checks.during = func(v *recoverySamples) {
		a := &v.results.denials[0]
		a.login, a.reason, a.principal, a.session = authenticationRefused, loginRejected, 0, 0
	}
	report, ok := o.reconcile()
	if !ok || report.phase != "suspended" || !report.possibleExposure || report.accessRun != 0 {
		t.Fatal("outsider login failure accepted as authorization denial")
	}
	report, ok = f.restart(t).reconcile()
	if !ok || !report.blocked || f.checks.reads != 1 {
		t.Fatal("automatic clearance")
	}
	_, f, _ = recoveryCase(t, removeAccess)
	f.checks.during = func(v *recoverySamples) { v.results.denials[23].committed = 1 }
	c, src, _, _ := startupCase(f)
	result := new(operationOwner).start(c, src)
	if result.blocked || !result.possibleExposure || result.installations[42].report.phase != "suspended" {
		t.Fatal("startup accepted wrong-credential write")
	}
}

func TestAccessDenialsControlName(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	c.attempts[0].name = "another.txt"
	if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
		t.Fatal("control read used another name")
	}
	c.f.denial.name = "sample.txt:stream"
	c.attempts[0].name = c.f.denial.name
	if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
		t.Fatal("alternate stream")
	}
}
