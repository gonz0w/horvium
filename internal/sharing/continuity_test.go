// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func outageControls() continuityControl {
	d := continuityControl{
		deniedContexts: [5][2]uint64{{901, 902}, {903, 904}, {905, 906}, {907, 908}, {909, 910}},
		heldContexts:   [2]uint64{801, 802},
		contexts:       [5][2]uint64{{803, 804}, {805, 806}, {807, 808}, {809, 810}, {811, 812}},
		requested:      true, priorManagement: 4, helper: 13, priorHelper: 7, nextHelper: 9,
		unrelated: 14, incarnation: 6, handles: [2]uint64{81, 82}, heldSessions: [2]uint64{91, 92},
		sessions: [5][2]uint64{{101, 102}, {103, 104}, {105, 106}, {107, 108}, {109, 110}},
	}
	for i := range d.locks {
		d.locks[i] = fixtureOutageLockControls(i)
	}
	for i := range d.logins {
		for j := range d.logins[i] {
			n := uint64(2*i + j)
			d.objects[i][j] = fixtureContinuityObjects(3000 + 8*n)
			d.logins[i][j] = outageLoginControl{session: 2100 + n, context: 2200 + n, anonymous: 2300 + n, admin: 2400 + n}
		}
	}
	return d
}

func outageTrace(c accessControl, r *accessResults) continuityTrace {
	d := outageControls()
	var trace continuityTrace
	for i := range trace {
		s := &trace[i]
		s.elapsedMS = uint64(i * 100)
		s.management = componentObservation{12, 4, componentRunning}
		s.helper = componentObservation{13, 7, componentRunning}
		if i == 1 {
			s.management.state = componentStopped
		}
		if i >= 2 {
			s.management.generation = 5
		}
		if i == 3 {
			s.helper.state = componentStopped
		}
		if i == 4 {
			s.helper.generation = 9
		}
		s.identity = fixtureContinuityIdentity(r.tree[0].scope, restrictedCheckpoint{s.elapsedMS, s.management, s.helper})
		s.policy = fixtureContinuityPermissions(r, d, i, s.identity.checkpoint, c)
		s.exchanges[0] = fixtureContinuityExchange(c, r, d.objects[i][0], d.heldSessions, d.heldContexts, s.identity.checkpoint)
		s.exchanges[1] = fixtureContinuityExchange(c, r, d.objects[i][1], d.sessions[i], d.contexts[i], s.identity.checkpoint)
		s.permissions = c.isolation.permissions
		s.namespace = c.denial.namespace
		controls := c
		for j, login := range d.logins[i] {
			controls.denial.clients[j].session = login.session
			controls.sessions.contexts[j][1] = login.context
			controls.sessions.refused[j] = [3]uint64{login.anonymous, d.deniedContexts[i][j], login.admin}
		}
		s.denials = fixtureDenials(controls, r.tree[0].scope)
		for k := range s.denials {
			row := &s.denials[k]
			j := k / 12
			row.controlSession = d.sessions[i][j]
			row.checkpoint = restrictedCheckpoint{s.elapsedMS, s.management, s.helper}
			if row.login == authenticatedLogin {
				row.effective.checkpoint = i + 1
			}
			row.proof.client.outcome, row.proof.server.outcome = row.denialOutcome, row.denialOutcome
		}
		s.adminDenials = fixtureAdminDenials(controls, s.denials)
		sessions := fixtureSessionEvidence(controls, r)
		refusals := fixtureAccessRefusals(controls, r.tree[0].scope)
		for j, who := range r.exchange.logins {
			a := &s.clients[j]
			a.outsider = sessions[2*j+1]
			a.outsider.effective.checkpoint = i + 1
			a.anonymous, a.admin = refusals[j][0], refusals[j][2]
			a.client = who.client
			a.handle = d.handles[j]
			a.uncached = true
			a.existing = r.attempts[0]
			a.existing.session = d.heldSessions[j]
			if i == 0 {
				a.opened = who.login
				a.opened.scope.managementGeneration = 4
				a.opened.session = d.heldSessions[j]
				a.openedProof = fixtureFileSession(c, clientLogin{a.client, a.opened}, d.heldContexts[j])
				a.openedProof.effective.checkpoint = 1
			} else {
				a.heldIdentity = trace[0].clients[j].openedProof.effective
				a.heldIdentity.checkpoint = i + 1
			}
			a.connected = who.login
			a.connected.scope.managementGeneration = s.management.generation
			a.connected.session = d.sessions[i][j]
			a.connectedProof = fixtureFileSession(c, clientLogin{a.client, a.connected}, d.contexts[i][j])
			a.connectedProof.effective.checkpoint = i + 1
			a.fresh = a.existing
			a.fresh.session = a.connected.session
			a.denied = loginObservation{scope: a.connected.scope, presented: loginIdentity{c.login.file.actor, c.denial.wrongLabel}, service: smbLogin, result: authenticationRefused}
			a.deniedProof = fixtureRefusal(c.sessions.sessionProfiles, a.denied.scope.sampleScope, j, a.denied.presented, d.deniedContexts[i][j])
			step := restrictedCheckpoint{s.elapsedMS, s.management, s.helper}
			s.restricted[j].held = fixtureRestrictedTrace(c, r, j, a.existing.session, d.heldContexts[j], a.handle, step)
			s.restricted[j].fresh = fixtureRestrictedTrace(c, r, j, a.fresh.session, d.contexts[i][j], 0, step)
			a.unrelated = serviceCheck{a.existing.scope, a.client, 14, 6, c.isolation.unrelated, true}
		}
	}
	fixtureOutageLocks(&trace, &d, c, r)
	return trace
}

func requestOutage(f *recoveryFixture) {
	f.checks.adjust = func(c *recoveryControls) { c.continuity = outageControls() }
	f.checks.during = func(v *recoverySamples) { v.continuity = outageTrace(f.checks.sample.f.accessControl, &v.results) }
}

func TestContinuityStartupAndLive(t *testing.T) {
	o, f, s := recoveryCase(t, rotateAccess)
	if r, ok := o.reconcile(); !ok || r.accessRun != 77 || r.continuityRun != 0 {
		t.Fatal("ordinary comparison", r)
	}
	requestOutage(f)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	start := owner.start(c, src)
	x := start.installations[42]
	if start.blocked || start.possibleExposure || x.report.continuityRun != 78 || x.report.accessRun != 78 || d.events != "" {
		t.Fatal("startup", x.report)
	}
	preview, ok := x.operator.review(rotateAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	live := owner.reconcileAll(c)
	r := live.reports[42]
	if live.blocked || live.possibleExposure || r.continuityRun != 79 || !r.pendingReview || d.events != "" {
		t.Fatal("live", r)
	}
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[3].clients[1].existing.transferred-- }
	live = owner.reconcileAll(c)
	r = live.reports[42]
	if live.blocked || !live.possibleExposure || r.phase != "suspended" || r.continuityRun != 0 || r.accessRun != 0 || r.failure != (suspensionDetail{failedCollection, 80}) || x.operator.confirm(preview) != accessRefused || f.retiredCalls != 0 || d.acks != 1 {
		t.Fatal("no hold", r)
	}
	c.pins[0].head = d.pin
	if again := owner.reconcileAll(c); again.reports[42].failure != r.failure || f.checks.reads != 4 || d.acks != 1 {
		t.Fatal("replay")
	}
}

func TestContinuityAfterRotation(t *testing.T) {
	o, f, s := recoveryCase(t, rotateAccess)
	p, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(p) != accessRotated {
		t.Fatal("rotation")
	}
	requestOutage(f)
	if r, ok := f.restart(t).reconcile(); !ok || r.continuityRun != 77 || r.credentialGeneration != 3 || r.phase != "rotated" {
		t.Fatal("successor", r)
	}
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) {
		supply(v)
		v.continuity[1].clients[0].connected.scope.fileCredential.generation--
	}
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.continuityRun != 0 {
		t.Fatal("stale credential", r)
	}
}

func TestContinuityControls(t *testing.T) {
	for name, change := range map[string]func(*continuityControl){
		"missing":         func(d *continuityControl) { *d = continuityControl{} },
		"unsolicited":     func(d *continuityControl) { d.requested = false },
		"same generation": func(d *continuityControl) { d.priorManagement = 5 },
		"helper rollback": func(d *continuityControl) { d.nextHelper = 6 },
		"helper alias":    func(d *continuityControl) { d.helper = 12 },
		"service alias":   func(d *continuityControl) { d.unrelated = 11 },
		"handle alias":    func(d *continuityControl) { d.handles[1] = d.handles[0] },
		"zero":            func(d *continuityControl) { d.sessions[1][0] = 0 },
		"duplicate":       func(d *continuityControl) { d.sessions[4][1] = d.sessions[0][0] },
		"existing":        func(d *continuityControl) { d.sessions[2][1] = 71 },
		"outsider":        func(d *continuityControl) { d.sessions[3][0] = 61 },
		"management":      func(d *continuityControl) { d.sessions[0][0] = 32 },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, _ := recoveryCase(t, rotateAccess)
			requestOutage(f)
			f.checks.adjust = func(c *recoveryControls) { c.continuity = outageControls(); change(&c.continuity) }
			if r, ok := o.reconcile(); !ok || r.phase != "suspended" || r.continuityRun != 0 {
				t.Fatal("invalid controls", r)
			}
		})
	}
}

func TestContinuityEvidence(t *testing.T) {
	for name, change := range map[string]func(*recoverySamples){
		"reopened":         func(v *recoverySamples) { v.continuity[2].clients[1].opened = v.continuity[0].clients[1].opened },
		"missing baseline": func(v *recoverySamples) { v.continuity[0].clients[0].opened = loginObservation{} },
		"absent":           func(v *recoverySamples) { v.continuity = continuityTrace{} },
		"order":            func(v *recoverySamples) { v.continuity[2].elapsedMS = 100 },
		"management":       func(v *recoverySamples) { v.continuity[1].management.state = componentRunning },
		"both down":        func(v *recoverySamples) { v.continuity[3].management.state = componentStopped },
		"helper":           func(v *recoverySamples) { v.continuity[4].helper.generation-- },
		"permissions":      func(v *recoverySamples) { v.continuity[1].permissions[0]++ },
		"namespace":        func(v *recoverySamples) { v.continuity[4].namespace[0]++ },
		"stale run":        func(v *recoverySamples) { v.continuity[2].clients[0].fresh.scope.run-- },
		"restart":          func(v *recoverySamples) { v.continuity[3].clients[0].existing.scope.epoch.incarnation++ },
		"cached":           func(v *recoverySamples) { v.continuity[2].clients[1].uncached = false },
		"new handle":       func(v *recoverySamples) { v.continuity[1].clients[0].handle++ },
		"wrong client":     func(v *recoverySamples) { v.continuity[4].clients[0] = v.continuity[4].clients[1] },
		"replacement":      func(v *recoverySamples) { v.continuity[3].clients[1].existing.session++ },
		"guest":            func(v *recoverySamples) { v.continuity[0].clients[1].connected.result = guestLogin },
		"short":            func(v *recoverySamples) { v.continuity[1].clients[0].fresh.transferred-- },
		"changed":          func(v *recoverySamples) { v.continuity[3].clients[0].fresh.digest[0]++ },
		"transport":        func(v *recoverySamples) { v.continuity[1].clients[1].denied.result = transportFailure },
		"session":          func(v *recoverySamples) { v.continuity[3].clients[1].denied.session = 1 },
		"unrelated":        func(v *recoverySamples) { v.continuity[4].clients[1].unrelated.healthy = false },
		"access":           func(v *recoverySamples) { v.results.denials[1].returned++ },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, _ := recoveryCase(t, rotateAccess)
			requestOutage(f)
			supply := f.checks.during
			f.checks.during = func(v *recoverySamples) { supply(v); change(v) }
			r, ok := o.reconcile()
			if !ok || r.phase != "suspended" || !r.possibleExposure || r.accessRun != 0 || r.continuityRun != 0 {
				t.Fatal("accepted bad trace", r)
			}
			if next, ok := f.restart(t).reconcile(); !ok || next.failure != r.failure || f.checks.reads != 1 {
				t.Fatal("lost hold")
			}
		})
	}
}

func TestContinuitySessionSeparation(t *testing.T) {
	c := newStricterCase(t)
	results, _ := c.results()
	for _, id := range []uint64{0, 31, 32, 61, 62, 71, 91, 92, 101, 109, 200, 201, 205} {
		d := outageControls()
		d.sessions[4][1] = id
		trace := outageTrace(c.f.accessControl, &results)
		last := &trace[4].clients[1]
		last.connected.session, last.fresh.session = id, id
		last.connectedProof.client.session, last.connectedProof.server.session = id, id
		if trace.matches(d, c.f.accessControl, c.f.tree.grant, c.f.tree.run, &results) {
			t.Fatal("accepted colliding login even with matching controls", id)
		}
	}
}

func TestContinuityRecoveryFences(t *testing.T) {
	for _, mode := range []string{"authority", "head", "membership", "run"} {
		o, f, _ := recoveryCase(t, rotateAccess)
		requestOutage(f)
		supply := f.checks.during
		f.checks.during = func(v *recoverySamples) {
			supply(v)
			switch mode {
			case "authority":
				f.policy.revision++
			case "head":
				f.store.data = initialJournal(42)
			case "membership":
				f.extra = true
			case "run":
				v.run--
			}
		}
		r, ok := o.reconcile()
		if r.continuityRun != 0 || r.accessRun != 0 {
			t.Fatal("reported after drift", mode)
		}
		switch mode {
		case "authority":
			if ok || !o.reopenRequired {
				t.Fatal("authority")
			}
		case "head":
			if !ok || !r.reopenRequired {
				t.Fatal("head")
			}
		default:
			if !ok || r.phase != "suspended" || !r.possibleExposure {
				t.Fatal("missing hold", mode)
			}
		}
	}
}
