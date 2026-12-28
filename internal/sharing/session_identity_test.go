// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestEffectiveSessionIdentity(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	slices.Reverse(r.sessions[:])
	if check() != "" {
		t.Fatal("unordered matrix")
	}
	for i := range r.sessions {
		a := &r.sessions[i]
		if a.client.identity == f.f.denial.outsider {
			good := a.effective
			a.effective = fixtureSessionIdentity(a.server, a.context)
			if check() != failedLogin {
				t.Fatal("outsider claimed grantee", i)
			}
			a.effective = good
		}
		good := a.effective
		for name, change := range map[string]func(*sessionIdentity){
			"missing":            func(v *sessionIdentity) { *v = sessionIdentity{} },
			"partial":            func(v *sessionIdentity) { v.complete = false },
			"stale":              func(v *sessionIdentity) { v.fresh = false },
			"guest":              func(v *sessionIdentity) { v.guest = true },
			"admin":              func(v *sessionIdentity) { v.administrator = true },
			"name":               func(v *sessionIdentity) { v.user.name = "other" },
			"uid":                func(v *sessionIdentity) { v.user.uid = 0 },
			"sid":                func(v *sessionIdentity) { v.user.sid.rid++ },
			"account generation": func(v *sessionIdentity) { v.user.generation++ },
			"primary":            func(v *sessionIdentity) { v.primary++ },
			"missing group":      func(v *sessionIdentity) { v.count--; v.groups[v.count] = 0 },
			"extra group":        func(v *sessionIdentity) { v.groups[v.count] = 4001; v.count++ },
			"tail":               func(v *sessionIdentity) { v.groups[maxGroups-1] = 42 },
			"oversize":           func(v *sessionIdentity) { v.count = maxGroups + 1 },
			"duplicate":          func(v *sessionIdentity) { v.groups[1] = v.groups[0] },
			"order":              func(v *sessionIdentity) { v.groups[0], v.groups[1] = v.groups[1], v.groups[0] },
			"membership":         func(v *sessionIdentity) { v.membership-- },
			"credential":         func(v *sessionIdentity) { v.credential++ },
			"epoch":              func(v *sessionIdentity) { v.epoch.incarnation++ },
			"run":                func(v *sessionIdentity) { v.run++ },
			"client":             func(v *sessionIdentity) { v.client++ },
			"session":            func(v *sessionIdentity) { v.session++ },
			"context":            func(v *sessionIdentity) { v.context++ },
		} {
			change(&a.effective)
			if check() != failedLogin {
				t.Fatal(name, i)
			}
			a.effective = good
		}
	}
}

func TestEffectiveSessionRoles(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c := f.f.accessControl
	for i := range r.contention {
		for j := range r.contention[i].sessions {
			a := &r.contention[i].sessions[j].effective
			good := *a
			a.user.uid++
			if r.failure(f.f.tree.grant, 77, c, f.e) != failedExchange {
				t.Fatal("lock session", i, j)
			}
			*a = good
		}
	}
	d := outageControls()
	v := outageTrace(c, &r)
	check := func() bool { return v.matches(d, c, f.f.tree.grant, 77, &r) }
	if !check() {
		t.Fatal("outage baseline")
	}
	for i := range v {
		for j := range v[i].clients {
			a := &v[i].clients[j]
			for _, id := range []*sessionIdentity{&a.openedProof.effective, &a.connectedProof.effective, &a.heldIdentity} {
				good := *id
				id.groups[1]++
				if check() {
					t.Fatal("outage group drift", i, j)
				}
				*id = good
			}
			if i > 1 {
				good := a.heldIdentity
				a.heldIdentity = v[i-1].clients[j].heldIdentity
				if check() {
					t.Fatal("replayed held identity", i, j)
				}
				a.heldIdentity = good
			}
		}
	}
}

func TestEffectiveSessionLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) {
		v.access.sessions[0].effective.credential = b.approved.target.scope.credentialGeneration
	}
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(v *recoverySamples) { v.results.sessions[2].effective.administrator = true }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedLogin || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedLogin || r.accessRun != 0 || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("suspension", r)
	}
	_, g, _ := recoveryCase(t, rotateAccess)
	requestOutage(g)
	supply := g.checks.during
	g.checks.during = func(v *recoverySamples) { supply(v); v.continuity[4].clients[1].heldIdentity.primary = 0 }
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedCollection {
		t.Fatal("startup")
	}
}

func fixtureSessionIdentity(s negotiatedSession, context uint64) sessionIdentity {
	return sessionIdentity{
		user: syntheticGrant().user, primary: 2001, groups: [maxGroups]uint32{2001, 3001, 3002}, count: 3,
		membership: 3, credential: s.scope.credentialGeneration, epoch: s.scope.epoch, run: s.scope.run,
		client: s.client, session: s.session, context: context, complete: true, fresh: true,
	}
}
