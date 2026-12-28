// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestPermissionEvidenceCoverage(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	if check() != "" {
		t.Fatal("baseline")
	}
	for i := range r.denials {
		a := &r.denials[i]
		good := a.proof
		a.proof = r.denials[(i+1)%len(r.denials)].proof
		if check() != failedDenials {
			t.Fatal("substitution", i)
		}
		a.proof = good
		a.proof.server.outcome.reason = 0
		if check() != failedDenials {
			t.Fatal("server reason", i)
		}
		a.proof = good
	}
	for i := range r.isolation {
		a := &r.isolation[i]
		good := a.proof
		a.proof = r.isolation[(i+1)%len(r.isolation)].proof
		if check() != failedIsolation {
			t.Fatal("route substitution", i)
		}
		a.proof = good
		a.proof.client.outcome.result = aclAllowed
		if check() != failedIsolation {
			t.Fatal("client result", i)
		}
		a.proof = good
	}
}

func TestPermissionEndpointAgreement(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	for name, change := range map[string]func(*permissionEvidence[denialOutcome]){
		"missing":  func(p *permissionEvidence[denialOutcome]) { p.client = permissionObservation[denialOutcome]{} },
		"stale":    func(p *permissionEvidence[denialOutcome]) { p.server.fresh = false },
		"cached":   func(p *permissionEvidence[denialOutcome]) { p.cacheClean = false },
		"profile":  func(p *permissionEvidence[denialOutcome]) { p.profile.options[0]++ },
		"context":  func(p *permissionEvidence[denialOutcome]) { p.client.context++; p.server = p.client },
		"network":  func(p *permissionEvidence[denialOutcome]) { p.server.network[0]++; p.client = p.server },
		"server":   func(p *permissionEvidence[denialOutcome]) { p.client.server[0]++; p.server = p.client },
		"identity": func(p *permissionEvidence[denialOutcome]) { p.server.identity.actor++ },
		"run":      func(p *permissionEvidence[denialOutcome]) { p.client.outcome.scope.run++; p.server = p.client },
		"transport": func(p *permissionEvidence[denialOutcome]) {
			p.client.outcome.login = transportFailure
			p.server = p.client
		},
		"guest":   func(p *permissionEvidence[denialOutcome]) { p.server.outcome.login = guestLogin },
		"session": func(p *permissionEvidence[denialOutcome]) { p.client.outcome.session++ },
		"entries": func(p *permissionEvidence[denialOutcome]) { p.client.outcome.entries++ },
		"counts":  func(p *permissionEvidence[denialOutcome]) { p.server.outcome.countsObserved = false },
		"state":   func(p *permissionEvidence[denialOutcome]) { p.server.outcome.after.acl[0]++ },
	} {
		for _, i := range []int{0, 4, 8, 12, 16, 20} {
			a := &r.denials[i]
			good := a.proof
			change(&a.proof)
			if r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) != failedDenials {
				t.Fatal(name, i)
			}
			a.proof = good
		}
	}
}

func TestPermissionEvidenceLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.access.denials[23].proof.server.outcome.scope.credentialGeneration-- }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	for i := 0; i < 3; i++ {
		m, f := removalWorkflowCase(t)
		a := &f.evidence.access[i]
		a.attempts[0].proof = f.evidence.access[(i+1)%3].attempts[0].proof
		if m.removeLocal(f.request) != removalUncertain || f.lifecycle.phase != reconcile {
			t.Fatal("cross-stage", i)
		}
	}
	o, f := completedRemoval(t)
	f.removed.sample = func(v *removedSamples) { v.access.attempts[23].proof = f.evidence.access[2].attempts[23].proof }
	if r, ok := o.reconcile(); !ok || !r.blocked || !r.possibleExposure || r.removalRun != 0 {
		t.Fatal("terminal replay", r)
	}
	owner, op, g, c := readinessCase(t, rotateAccess)
	g.checks.during = func(v *recoverySamples) { a := &v.results.isolation[63].proof; a.server.context++; a.client = a.server }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedIsolation || g.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedIsolation || r.accessRun != 0 {
		t.Fatal("suspension", r)
	}
	_, h, _ := recoveryCase(t, rotateAccess)
	h.checks.during = func(v *recoverySamples) { v.results.denials[2].proof.client.outcome.returned++ }
	cat, src, _, _ := startupCase(h)
	start := new(operationOwner).start(cat, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedDenials {
		t.Fatal("startup")
	}
}

func fixturePermission[T observedPermission](p sessionProfiles, i int, id loginIdentity, context uint64, v T) permissionEvidence[T] {
	e := permissionObservation[T]{server: p.server, network: p.network, outcome: v, context: context, identity: id, fresh: true}
	return permissionEvidence[T]{client: e, server: e, cacheClean: true, profile: p.clients[i]}
}

func (a *denialAttempt) fixtureRemovalProof(c removalAccessControl, contexts removalContexts) {
	i := 0
	if a.client == c.clients[1] {
		i = 1
	}
	context := contexts[i][2]
	switch a.presented {
	case c.outsider:
		context = contexts[i][0]
		a.effective = fixtureVisitor(a.scope, a.client, a.session, context)
	case c.retired:
		context = contexts[i][1]
	}
	a.proof = fixturePermission(c.profiles, i, a.presented, context, a.denialOutcome)
}

func TestRemovalPermissionEvidenceCoverage(t *testing.T) {
	_, b := removalWorkflowCase(t)
	v := &b.evidence
	old := v.activity[0].baseline(b.request.target, &b.request.baseline)
	if !v.accessVerified(&b.request, old) {
		t.Fatal("baseline")
	}
	for stage := range v.access {
		for i := range v.access[stage].attempts {
			p := &v.access[stage].attempts[i].proof
			good := *p
			p.client.context++
			p.server = p.client
			if v.accessVerified(&b.request, old) {
				t.Fatal("different login", stage, i)
			}
			*p = good
		}
	}
}
