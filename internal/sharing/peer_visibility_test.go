// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestPeerVisibilityCoverage(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	if check() != "" {
		t.Fatal("baseline")
	}
	for i := range r.nested {
		x := &r.nested[i]
		for _, trace := range []*exchangeTrace{&r.exchange.traces[i], &x.files} {
			for j := range trace {
				a := &trace[j].peer
				good := *a
				*a = peerFile{}
				if check() != failedExchange {
					t.Fatal("missing file view", i, j)
				}
				*a = trace[(j+1)%len(trace)].peer
				if check() != failedExchange {
					t.Fatal("wrong file step", i, j)
				}
				*a = good
				a.state.modifiedNS++
				if check() != failedExchange {
					t.Fatal("file precision", i, j)
				}
				*a = good
			}
		}
		for _, steps := range [][]directoryStep{x.setup[:], x.cleanup[:]} {
			for j := range steps {
				a := &steps[j].peer
				good := *a
				*a = peerDirectory{}
				if check() != failedExchange {
					t.Fatal("missing directory view", i, j)
				}
				*a = good
				a.state.modifiedNS++
				if check() != failedExchange {
					t.Fatal("directory precision", i, j)
				}
				*a = good
			}
		}
	}
}

func TestPeerVisibilityBindings(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	for name, alter := range map[string]func(*accessResults){
		"acting client":      func(v *accessResults) { v.exchange.traces[0][0].peer.profile = f.f.sessions.clients[0] },
		"software":           func(v *accessResults) { v.nested[1].setup[1].peer.profile.software[0]++ },
		"server":             func(v *accessResults) { v.nested[0].files[2].peer.server[0]++ },
		"network":            func(v *accessResults) { v.nested[1].cleanup[0].peer.network[0]++ },
		"outsider":           func(v *accessResults) { v.exchange.traces[1][1].peer.identity = f.f.denial.outsider },
		"actor session":      func(v *accessResults) { a := &v.nested[1].files[3]; a.peer.session = a.session },
		"context":            func(v *accessResults) { v.exchange.traces[0][4].peer.context++ },
		"cached":             func(v *accessResults) { v.nested[0].setup[3].peer.uncached = false },
		"stale":              func(v *accessResults) { v.exchange.traces[1][5].peer.fresh = false },
		"run":                func(v *accessResults) { v.nested[0].files[6].peer.sample.scope.run++ },
		"parent":             func(v *accessResults) { v.nested[1].setup[1].peer.sample.parentGeneration++ },
		"generation":         func(v *accessResults) { v.exchange.traces[1][7].peer.sample.generation++ },
		"owner":              func(v *accessResults) { v.nested[1].files[0].peer.sample.ownerUID++ },
		"inheritance":        func(v *accessResults) { v.nested[0].setup[0].peer.sample.inherited++ },
		"directory":          func(v *accessResults) { v.nested[1].files[2].peer.directory = "" },
		"original":           func(v *accessResults) { v.exchange.traces[0][3].peer.requested = "other" },
		"old file name":      func(v *accessResults) { v.nested[0].files[3].peer.oldNameAbsent = false },
		"old directory name": func(v *accessResults) { v.nested[0].setup[2].peer.oldNameAbsent = false },
		"destination":        func(v *accessResults) { v.nested[1].setup[2].peer.state.name = "different" },
		"length":             func(v *accessResults) { v.exchange.traces[1][2].peer.state.size-- },
		"digest":             func(v *accessResults) { v.nested[1].files[5].peer.state.digest[0]++ },
		"file survives":      func(v *accessResults) { v.exchange.traces[0][7].peer.state.absent = false },
		"directory survives": func(v *accessResults) { v.nested[1].cleanup[1].peer.state.absent = false },
	} {
		v := r
		alter(&v)
		if v.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) != failedExchange {
			t.Fatal(name)
		}
	}
}

func TestPeerVisibilityLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.access.nested[1].files[4].peer.sample.scope.credentialGeneration-- }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(v *recoverySamples) { v.results.nested[0].cleanup[0].peer.state.absent = false }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedExchange || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedExchange || r.accessRun != 0 || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("suspension", r)
	}
	_, g, _ := recoveryCase(t, rotateAccess)
	g.checks.during = func(v *recoverySamples) { v.results.exchange.traces[0][3].peer.oldNameAbsent = false }
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedExchange {
		t.Fatal("startup")
	}
}

func fixturePeer(c accessControl, logins [2]clientLogin, peer int, sample accessSample, name string, absent bool) peerObservation {
	login := logins[peer].login
	return peerObservation{profile: c.sessions.clients[peer], server: c.sessions.server, network: c.sessions.network, identity: login.presented, session: login.session, context: c.sessions.contexts[peer][0], sample: sample, requested: name, oldNameAbsent: absent, fresh: true, uncached: true}
}

func (a *exchangeStep) observePeer(c accessControl, logins [2]clientLogin, peer int) {
	a.peer = peerFile{peerObservation: fixturePeer(c, logins, peer, a.sample, a.requested, a.oldNameAbsent), directory: a.directory, operation: a.operation, state: a.server}
	if q := c.exchange.precision[peer]; q != 0 {
		a.peer.state.modifiedNS = a.server.modifiedNS / q * q
	}
}
