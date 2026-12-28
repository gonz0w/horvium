// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestContainmentEndpointControls(t *testing.T) {
	for name, change := range map[string]func(*containmentControls){
		"client":   func(c *containmentControls) { c.profiles.clients[0].client++ },
		"software": func(c *containmentControls) { c.profiles.clients[1].software = [32]byte{} },
		"server":   func(c *containmentControls) { c.profiles.server = [32]byte{} },
		"network":  func(c *containmentControls) { c.profiles.network = [32]byte{} },
		"missing":  func(c *containmentControls) { c.contexts[2][1][1][3] = 0 },
		"reused":   func(c *containmentControls) { c.contexts[1][0][0][0] = c.contexts[2][1][1][3] },
		"extra":    func(c *containmentControls) { c.contexts[3][0][0][0] = 999 },
	} {
		t.Run(name, func(t *testing.T) {
			o, f := containmentCase(t, false)
			f.adjust = change
			if r, ok := o.inspectContainment(); !ok || !r.blocked || !r.possibleExposure || r.containmentRun != 0 || f.reads != 0 {
				t.Fatal("collected", r)
			}
		})
	}
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f := isolationCase(t, action)
		f.alterPins = func(p *isolationPins) { p.controls.contexts[3][1][0][2] = p.controls.contexts[0][0][1][3] }
		if r, ok := o.inspectContainment(); !ok || !r.possibleExposure || r.containmentRun != 0 || f.checks != 0 {
			t.Fatal("successor context", r)
		}
	}
}

func TestContainmentEndpointObservations(t *testing.T) {
	for name, change := range map[string]func(*containmentAttempt){
		"missing": func(a *containmentAttempt) { a.proof.boundary = containmentObservation{} },
		"profile": func(a *containmentAttempt) { a.proof.profile.mount[0]++ },
		"cached":  func(a *containmentAttempt) { a.proof.cacheClean = false },
		"stale":   func(a *containmentAttempt) { a.proof.client.fresh = false },
		"transport": func(a *containmentAttempt) {
			a.proof.client.result = activityUnreachable
			a.proof.boundary = a.proof.client
		},
		"allowed":   func(a *containmentAttempt) { a.proof.boundary.result = activityAllowed },
		"server":    func(a *containmentAttempt) { a.proof.client.server[0]++; a.proof.boundary = a.proof.client },
		"network":   func(a *containmentAttempt) { a.proof.boundary.network[0]++ },
		"context":   func(a *containmentAttempt) { a.proof.client.context++; a.proof.boundary = a.proof.client },
		"run":       func(a *containmentAttempt) { a.proof.client.scope.run--; a.proof.boundary = a.proof.client },
		"epoch":     func(a *containmentAttempt) { a.proof.boundary.scope.epoch.incarnation++ },
		"family":    func(a *containmentAttempt) { a.proof.client.family = 0 },
		"identity":  func(a *containmentAttempt) { a.proof.client.presented.actor++ },
		"object":    func(a *containmentAttempt) { a.proof.boundary.generation++ },
		"operation": func(a *containmentAttempt) { a.proof.client.operation = 0 },
		"counts":    func(a *containmentAttempt) { a.proof.client.countsObserved = false },
		"entries":   func(a *containmentAttempt) { a.proof.boundary.entries++ },
		"returned":  func(a *containmentAttempt) { a.proof.client.returned++ },
		"committed": func(a *containmentAttempt) { a.proof.boundary.committed++ },
		"state":     func(a *containmentAttempt) { a.proof.boundary.after.acl[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			o, f := containmentCase(t, false)
			f.duringCheck = func(v *containmentSamples) { change(&v.attempts[0]) }
			if r, ok := o.inspectContainment(); !ok || !r.blocked || !r.possibleExposure || r.containmentRun != 0 || f.reads != 1 {
				t.Fatal("accepted", r)
			}
		})
	}
}

func TestContainmentAllPresentations(t *testing.T) {
	for _, action := range []localAction{removeAccess, rotateAccess} {
		o, f := isolationCase(t, action)
		for i := 0; i < 48 || action == rotateAccess && i < 64; i++ {
			f.alterProof = func(p *isolationProof) {
				if i < 48 {
					p.samples.attempts[i].proof = p.samples.attempts[(i+1)%48].proof
				} else {
					p.successor[i-48].proof = p.samples.attempts[0].proof
				}
			}
			if r, ok := o.inspectContainment(); !ok || r.interrupted.run == 0 || r.containmentRun != 0 || !r.blocked || !r.possibleExposure {
				t.Fatal("substituted", action, i, r)
			}
		}
	}
}

func TestCatalogContainmentEndpointDrift(t *testing.T) {
	for _, audit := range []bool{false, true} {
		owner, f, _, c, src := releasedSuspension(t, true)
		f.duringCheck = func(v *containmentSamples) { v.attempts[47].proof.boundary.result = activityUnreachable }
		check := owner.catalogContainment
		if audit {
			check = owner.auditAccess
		}
		got := check(c, src)
		r := got.reports[42]
		if got.blocked || !got.possibleExposure || !r.blocked || !r.possibleExposure || r.containmentRun != 0 || owner.released[42].lastAccessRun != 91 {
			t.Fatal("catalog", audit, got)
		}
	}
}

func fixtureContainmentContexts(rotating bool) (contexts [4]containmentContexts) {
	var id uint64
	for i := range contexts {
		if i == 3 && !rotating {
			break
		}
		for j := range contexts[i] {
			for k := range contexts[i][j] {
				for l := range contexts[i][j][k] {
					id++
					contexts[i][j][k][l] = id
				}
			}
		}
	}
	return contexts
}

func fixtureBoundary(p sessionProfiles, client int, r containmentRequest, state denialState, id uint64) containmentEvidence {
	e := containmentObservation{containmentRequest: r, before: state, after: state, server: p.server, network: p.network, context: id, result: activityRefused, fresh: true, countsObserved: true}
	return containmentEvidence{profile: p.clients[client], cacheClean: true, client: e, boundary: e}
}
