// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func fixtureRemovalContexts(base uint64) removalContexts {
	return removalContexts{{base, base + 1, base + 2, base + 3}, {base + 4, base + 5, base + 6, base + 7}}
}

func fixtureRemovalLogins(c removalAccessControl, scope sampleScope, sessions [2]uint64, contexts removalContexts) [2]removalLogin {
	var rows [2]removalLogin
	for i, client := range c.clients {
		p := c.profiles.clients[i]
		facts := negotiatedSession{scope: scope, server: c.profiles.server, network: c.profiles.network, client: client, session: sessions[i], identity: c.outsider, dialect: p.dialect, signed: true, encrypted: true}
		rows[i].outsider = sessionEvidence{client: facts, server: facts, build: p.build, software: p.software, mount: p.mount, options: p.options, context: contexts[i][0], cacheClean: true, fresh: true, principal: c.outsider.actor}
		rows[i].outsider.effective = fixtureVisitor(scope, client, sessions[i], contexts[i][0])
		for j, id := range [...]loginIdentity{c.retired, {}, c.login.admin} {
			event := refusalObservation{scope: scope, server: c.profiles.server, network: c.profiles.network, client: client, identity: id, context: contexts[i][1+j], result: authenticationRefused}
			rows[i].refusals[j] = refusalEvidence{profile: p, client: event, server: event, cacheClean: true, fresh: true}
		}
	}
	return rows
}

func TestRemovalLoginPreview(t *testing.T) {
	for name, alter := range map[string]func(*removalAccessControl){
		"server":         func(c *removalAccessControl) { c.profiles.server = [32]byte{} },
		"network":        func(c *removalAccessControl) { c.profiles.network = [32]byte{} },
		"client":         func(c *removalAccessControl) { c.profiles.clients[1].client++ },
		"dialect":        func(c *removalAccessControl) { c.profiles.clients[0].dialect = 99 },
		"build":          func(c *removalAccessControl) { c.profiles.clients[1].build = [32]byte{} },
		"empty context":  func(c *removalAccessControl) { c.contexts[2][1][0] = 0 },
		"shared context": func(c *removalAccessControl) { c.contexts[1][1][2] = c.contexts[0][0][0] },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := operatorCase(t, removeAccess)
			alter(&f.request.access)
			if _, ok := o.review(removeAccess, 10, s); ok || f.calls != 0 || f.store.writes != 3 {
				t.Fatal("invalid preview")
			}
		})
	}
	o, f, s := operatorCase(t, removeAccess)
	p, ok := o.review(removeAccess, 10, s)
	f.request.access.profiles.clients[1].options[0]++
	if !ok || o.confirm(p) != accessRefused || f.calls != 0 || f.store.writes != 3 {
		t.Fatal("changed controls")
	}
}

func TestRemovalLoginEvidence(t *testing.T) {
	_, b := removalWorkflowCase(t)
	old := b.evidence.activity[0].baseline(b.request.target, &b.request.baseline)
	if !b.evidence.accessVerified(&b.request, old) {
		t.Fatal("baseline")
	}
	for i := range b.evidence.access {
		for j := range b.evidence.access[i].logins {
			for name, alter := range map[string]func(*removalLogin){
				"missing":           func(a *removalLogin) { *a = removalLogin{} },
				"other client":      func(a *removalLogin) { *a = b.evidence.access[i].logins[1-j] },
				"other stage":       func(a *removalLogin) { *a = b.evidence.access[(i+1)%3].logins[j] },
				"cached":            func(a *removalLogin) { a.outsider.cacheClean = false },
				"guest":             func(a *removalLogin) { a.outsider.principal = 0 },
				"unsigned":          func(a *removalLogin) { a.outsider.server.signed = false },
				"plaintext":         func(a *removalLogin) { a.outsider.client.encrypted = false; a.outsider.server.encrypted = false },
				"session":           func(a *removalLogin) { a.outsider.client.session++ },
				"profile":           func(a *removalLogin) { a.outsider.mount[0]++ },
				"downgrade":         func(a *removalLogin) { a.outsider.client.dialect = smb300; a.outsider.server.dialect = smb300 },
				"refused build":     func(a *removalLogin) { a.refusals[0].profile.build[0]++ },
				"anonymous options": func(a *removalLogin) { a.refusals[1].profile.options[0]++ },
				"refusal network":   func(a *removalLogin) { a.refusals[0].client.network[0]++; a.refusals[0].server = a.refusals[0].client },
				"refusal server":    func(a *removalLogin) { a.refusals[1].server.server[0]++ },
				"duplicate":         func(a *removalLogin) { a.refusals[1] = a.refusals[0] },
				"issued":            func(a *removalLogin) { a.refusals[0].server.session = 71 },
				"fallback":          func(a *removalLogin) { a.refusals[1].client.result = guestLogin },
				"outage": func(a *removalLogin) {
					a.refusals[0].client.result = transportFailure
					a.refusals[0].server.result = transportFailure
				},
				"actor":   func(a *removalLogin) { a.refusals[1].server.principal = 1 },
				"run":     func(a *removalLogin) { a.refusals[1].server.scope.run++ },
				"context": func(a *removalLogin) { a.refusals[0].client.context++ },
				"cache":   func(a *removalLogin) { a.refusals[0].cacheClean = false },
				"fresh":   func(a *removalLogin) { a.refusals[1].fresh = false },
			} {
				v := b.evidence
				alter(&v.access[i].logins[j])
				if v.accessVerified(&b.request, old) {
					t.Fatal(name, i, j)
				}
			}
		}
		p, f := removalWorkflowCase(t)
		f.evidence.access[i].logins[1].refusals[0].server.identity.credentialLabel++
		if p.removeLocal(f.request) != removalUncertain || f.lifecycle.phase != reconcile || f.calls != 1 || f.store.writes != 4 {
			t.Fatal("completion", i)
		}
	}
}

func TestRemovalLoginRecovery(t *testing.T) {
	for _, alter := range []func(*removedControls){
		func(c *removedControls) { c.contexts[0][0] = c.request.access.contexts[2][1][2] },
		func(c *removedControls) { c.contexts[1][2] = c.contexts[0][1] },
		func(c *removedControls) { c.contexts[0][2] = 0 },
		func(c *removedControls) { c.request.access.profiles.clients[0].mount = [32]byte{} },
	} {
		o, f := completedRemoval(t)
		f.removed.control = alter
		if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || f.removed.reads != 0 {
			t.Fatal("recovery controls", r)
		}
	}
	_, f := completedRemoval(t)
	c, src, d, _ := startupCase(f)
	f.removed.sample = func(v *removedSamples) { v.access.logins = f.evidence.access[2].logins }
	result := new(operationOwner).start(c, src)
	r := result.installations[42].report
	if result.blocked || !result.possibleExposure || !r.blocked || r.removalRun != 0 || d.events != "" || f.calls != 1 {
		t.Fatal("replayed terminal proof", r)
	}
	owner, op, g, c := readinessCase(t, removeAccess)
	p, ok := op.review(removeAccess, 10, g.request.selection)
	if !ok || op.confirm(p) != accessRemoved || !op.release() {
		t.Fatal("release")
	}
	c.pins[0].head = g.dir.pin
	g.removed.run = g.checks.run
	src = []installationSource{{42, g, g.dir}}
	events := g.dir.events
	g.removed.sample = func(v *removedSamples) { v.access.logins[0].refusals[1].server.result = authenticatedLogin }
	got := owner.auditAccess(c, src)
	if got.blocked || !got.possibleExposure || got.reports[42].removalRun != 0 || g.removed.reads != 1 {
		t.Fatal("missed warning", got)
	}
	g.removed.sample = nil
	g.removed.run--
	if !owner.auditAccess(c, src).possibleExposure || g.removed.reads != 1 {
		t.Fatal("replay")
	}
	fresh := owner.auditAccess(c, src)
	if fresh.blocked || fresh.possibleExposure || fresh.reports[42].removalRun == 0 || !fresh.reports[42].blocked || g.dir.events != events || g.calls != 1 || len(owner.held) != 0 {
		t.Fatal("fresh", fresh)
	}
}
