// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestAdministratorOperations(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	rows := &r.adminDenials
	slices.Reverse(rows[:])
	if check() != "" {
		t.Fatal("unordered")
	}
	for i := range rows {
		a := &rows[i]
		good := *a
		for name, change := range map[string]func(*denialAttempt){
			"duplicate":          func(a *denialAttempt) { *a = rows[(i+1)%len(rows)] },
			"other presentation": func(a *denialAttempt) { *a = r.denials[4+i%4+12*(i/4)] },
			"issued session":     func(a *denialAttempt) { a.session++ },
			"principal":          func(a *denialAttempt) { a.principal++ },
			"effective":          func(a *denialAttempt) { a.effective.user.uid++ },
			"transport":          func(a *denialAttempt) { a.login = transportFailure },
			"reason":             func(a *denialAttempt) { a.reason = accessRejected },
			"context":            func(a *denialAttempt) { a.proof.server.context++; a.proof.client.context++ },
			"cache":              func(a *denialAttempt) { a.proof.cacheClean = false },
			"file":               func(a *denialAttempt) { a.generation++ },
			"control":            func(a *denialAttempt) { a.controlSession++ },
			"counts":             func(a *denialAttempt) { a.countsObserved = false },
			"listing":            func(a *denialAttempt) { a.entries++ },
			"read":               func(a *denialAttempt) { a.returned++ },
			"write":              func(a *denialAttempt) { a.committed++ },
			"acl":                func(a *denialAttempt) { a.after.acl[0]++ },
			"namespace":          func(a *denialAttempt) { a.before.namespace[0]++ },
			"content":            func(a *denialAttempt) { a.after.content[0]++ },
		} {
			change(a)
			a.proof.client.outcome, a.proof.server.outcome = a.denialOutcome, a.denialOutcome
			if check() != failedDenials {
				t.Fatal(i, name)
			}
			*a = good
		}
	}
}

func TestAdministratorOutageOperations(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	for i := range trace {
		for j := range trace[i].adminDenials {
			a := &trace[i].adminDenials[j]
			good := *a
			a.checkpoint.elapsedMS++
			a.proof.client.outcome, a.proof.server.outcome = a.denialOutcome, a.denialOutcome
			if trace.matches(d, c, f.f.tree.grant, 77, &r) {
				t.Fatal("mixed step", i, j)
			}
			*a = good
		}
	}
}

func TestCutoverCredentialOperations(t *testing.T) {
	for _, change := range []func(*cutoverProof){
		func(v *cutoverProof) { v.access.adminDenials[5].proof.server.context++ },
		func(v *cutoverProof) { v.retiredDenials = v.access.adminDenials },
		func(v *cutoverProof) { v.retiredDenials[0] = v.access.denials[8] },
		func(v *cutoverProof) { v.retiredDenials[6].proof.client.outcome.scope.credentialGeneration-- },
		func(v *cutoverProof) { v.retiredDenials[7].proof.server.outcome.committed++ },
	} {
		p, b := rotationCase(t)
		b.duringCutover = change
		if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 || b.cutoverCalls != 1 {
			t.Fatal("unverified replacement")
		}
		if b.open(t).rotateLocal(b.approved) != rotationRefused || b.replacementCalls != 1 {
			t.Fatal("replay")
		}
	}
}

func TestRemovalAdministratorOperations(t *testing.T) {
	for i := range 3 {
		p, b := removalWorkflowCase(t)
		b.evidence.access[i].adminDenials = b.evidence.access[(i+1)%3].adminDenials
		if p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile || b.calls != 1 {
			t.Fatal("mixed stage", i)
		}
	}
	_, f := completedRemoval(t)
	f.removed.sample = func(v *removedSamples) { v.access.adminDenials[7].proof.server.context++ }
	c, src, _, _ := startupCase(f)
	start := new(operationOwner).start(c, src)
	if !start.possibleExposure || start.installations[42].report.removalRun != 0 || f.calls != 1 {
		t.Fatal("stale recovery")
	}
}

func fixtureAdminDenials(c accessControl, rows [24]denialAttempt) [8]denialAttempt {
	return fixtureCredentialDenials(rows, c.sessions.sessionProfiles, c.login.admin, [2]uint64{c.sessions.refused[0][2], c.sessions.refused[1][2]})
}

func (a *removalAccessSample) fixtureAdminDenials(c removalAccessControl, contexts removalContexts) {
	a.adminDenials = fixtureCredentialDenials(a.attempts, c.profiles, c.login.admin, [2]uint64{contexts[0][3], contexts[1][3]})
}

// Start from the same root and file attempts as the anonymous client.
func fixtureCredentialDenials(rows [24]denialAttempt, profiles sessionProfiles, id loginIdentity, contexts [2]uint64) [8]denialAttempt {
	var result [8]denialAttempt
	n := 0
	for _, a := range rows {
		if a.presented != (loginIdentity{}) {
			continue
		}
		j := 0
		if a.client == profiles.clients[1].client {
			j = 1
		}
		a.presented = id
		a.proof = fixturePermission(profiles, j, id, contexts[j], a.denialOutcome)
		result[n] = a
		n++
	}
	return result
}
