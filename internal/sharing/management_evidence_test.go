// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestManagementSeparation(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	if check() != "" {
		t.Fatal("baseline")
	}
	for i := range r.management {
		a := &r.management[i]
		good := *a
		for name, change := range map[string]func(*managementEvidence){
			"missing":    func(v *managementEvidence) { *v = managementEvidence{} },
			"duplicate":  func(v *managementEvidence) { *v = r.management[(i+1)%3] },
			"context":    func(v *managementEvidence) { v.context++ },
			"stage":      func(v *managementEvidence) { v.stage++ },
			"cache":      func(v *managementEvidence) { v.cacheClean = false },
			"fresh":      func(v *managementEvidence) { v.fresh = false },
			"instance":   func(v *managementEvidence) { v.client.scope.managementInstance++ },
			"generation": func(v *managementEvidence) { v.server.scope.managementGeneration++ },
			"credential": func(v *managementEvidence) { v.server.scope.fileCredential.generation++; v.client = v.server },
			"principal":  func(v *managementEvidence) { v.client.principal++ },
			"session":    func(v *managementEvidence) { v.server.session++; v.client = v.server },
			"transport":  func(v *managementEvidence) { v.client.result = transportFailure; v.server = v.client },
			"guest":      func(v *managementEvidence) { v.server.result = guestLogin },
			"run":        func(v *managementEvidence) { v.server.scope.run++ },
			"identity":   func(v *managementEvidence) { v.server.presented.actor++ },
		} {
			change(a)
			if check() != failedLogin {
				t.Fatal(name, i)
			}
			*a = good
		}
	}
	r.logins[1].session++
	if check() != failedLogin {
		t.Fatal("unrelated admin control")
	}
}

func TestManagementApproval(t *testing.T) {
	for _, change := range []func(*rotationRequest){
		func(r *rotationRequest) { r.control.sessions.management.session = r.control.exchange.peer },
		func(r *rotationRequest) { r.control.sessions.management.contexts[1] = r.control.sessions.refused[0][0] },
		func(r *rotationRequest) { r.retiredContexts[2] = r.control.sessions.management.contexts[2] },
		func(r *rotationRequest) { r.control.sessions.management.session = 0 },
	} {
		o, f, s := operatorCase(t, rotateAccess)
		change(&f.approved)
		if _, ok := o.review(rotateAccess, 10, s); ok || f.store.writes != 3 {
			t.Fatal("rotation preview")
		}
	}
	for _, change := range []func(*removalAccessControl){
		func(c *removalAccessControl) { c.login.admin = c.outsider },
		func(c *removalAccessControl) { c.login.managementGeneration = 0 },
		func(c *removalAccessControl) { c.management[1].session = c.management[0].session },
		func(c *removalAccessControl) { c.management[2].session = c.sessions[0][1] },
		func(c *removalAccessControl) { c.management[1].contexts[2] = c.contexts[2][1][3] },
		func(c *removalAccessControl) { c.management[1].contexts[0] = 0 },
	} {
		o, f, s := operatorCase(t, removeAccess)
		change(&f.request.access)
		if _, ok := o.review(removeAccess, 10, s); ok || f.store.writes != 3 {
			t.Fatal("removal preview")
		}
	}
}

func TestManagementLifecycle(t *testing.T) {
	for _, change := range []func(*cutoverProof){
		func(v *cutoverProof) { v.retiredManagement.server.result = authenticatedLogin },
		func(v *cutoverProof) { v.retiredManagement.client.scope.fileCredential.active = true },
		func(v *cutoverProof) { v.retiredManagement.context++ },
		func(v *cutoverProof) { v.access.management[2].server.session = 32 },
	} {
		p, b := rotationCase(t)
		b.duringCutover = change
		if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
			t.Fatal("cutover")
		}
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(v *recoverySamples) { v.results.management[2].client.result = authenticatedLogin }
	got := owner.auditAccess(c, nil)
	if !got.possibleExposure || got.reports[42].failure.Check != failedLogin || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || op.confirm(preview) != accessRefused {
		t.Fatal("suspension", r)
	}
	for _, change := range []func(*removalAccessSample){
		func(a *removalAccessSample) { a.management[0].client.result = authenticationRefused },
		func(a *removalAccessSample) { a.management[1].server.scope.fileCredential.active = true },
		func(a *removalAccessSample) { a.management[2].server.result = authenticatedLogin },
		func(a *removalAccessSample) { a.management[1].stage++ },
		func(a *removalAccessSample) { a.management[0].server.scope.run-- },
		func(a *removalAccessSample) { a.logins[0].refusals[2].server.session = 31 },
		func(a *removalAccessSample) { a.logins[1].refusals[2].client.result = guestLogin },
	} {
		for i := range 3 {
			p, m := removalWorkflowCase(t)
			change(&m.evidence.access[i])
			if p.removeLocal(m.request) != removalUncertain || m.lifecycle.phase != reconcile {
				t.Fatal("stage", i)
			}
		}
		o, g := completedRemoval(t)
		g.removed.sample = func(v *removedSamples) { change(&v.access) }
		if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || g.calls != 1 {
			t.Fatal("terminal", r)
		}
	}
	o, g := completedRemoval(t)
	g.removed.control = func(c *removedControls) { c.management = c.request.access.management[2] }
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || g.removed.reads != 0 {
		t.Fatal("reused controls", r)
	}
}

func fixtureManagementControl(session, base uint64) managementControl {
	return managementControl{session: session, contexts: [3]uint64{base, base + 1, base + 2}}
}

func fixtureManagement(s sampleScope, stage credentialPhase, c managementControl) managementProof {
	var proof managementProof
	for i, id := range [...]loginIdentity{{2, 22}, {1, 21}, {3, 23}} {
		file := credential{s.subject, s.credentialGeneration, stage == activeCredential, true}
		if i == 2 {
			file = credential{fixtureNonmember().user, 4, true, true}
		}
		row := loginObservation{scope: loginScope{s, 12, 5, file}, presented: id, service: managementLogin, result: authenticationRefused}
		if i == 0 {
			row.result, row.principal, row.session = authenticatedLogin, 2, c.session
		}
		proof[i] = managementEvidence{client: row, server: row, context: c.contexts[i], stage: stage, cacheClean: true, fresh: true}
	}
	return proof
}

func fixtureRecoveryManagement(run uint64) managementControl {
	return fixtureManagementControl(5000+run, 10000+3*run)
}

func TestManagementInstanceAndLabels(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for _, alias := range []bool{true, false} {
			o, f, s := operatorCase(t, action)
			if alias {
				f.approved.control.denial.outsider = f.approved.control.login.admin
				f.request.access.outsider = f.request.access.login.admin
			} else {
				f.approved.control.login.managementInstance = f.approved.target.scope.epoch.service
				f.request.access.login.managementInstance = f.request.target.scope.epoch.service
			}
			if _, ok := o.review(action, 10, s); ok || f.store.writes != 3 {
				t.Fatal("ambiguous separation", action, alias)
			}
		}
	}
}
