// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func completedLocal(t *testing.T, change bool) (*localPermissions, *localFixture, localSelection) {
	t.Helper()
	f, s := localCase()
	f.visitor = true
	*f.records() = fixturePublicAccounts()
	addVisitor(&f.members)
	if change {
		f.binding.acl.generation--
	} else {
		f.binding.acl = syntheticGrant().acl
	}
	p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	r, ok := p.selectLocal(9, s)
	want := permissionUnchanged
	if change {
		want = permissionPrepared
	}
	if !ok || p.apply(r) != want {
		t.Fatal("prepare")
	}
	f.target.stage = established
	// A completed grant must outlive the transient approval.
	f.now = f.auth.expires
	p, ok = openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("restart")
	}
	return p, f, s
}

func (c stricterCase) results() (accessResults, bool) {
	r := accessResults{denials: fixtureDenials(c.f.accessControl, c.before.sample.scope), tree: [6]accessSample(c.rows), before: c.before, after: c.after,
		attempts: [4]fileAttempt(c.attempts), logins: [4]loginObservation(c.logins)}
	r.permissions = fixtureAccessPermissions(c.before.sample.scope)
	r.inventory = preservationTree{c.inventory.complete, c.before.sample.scope, slices.Clone(c.inventory.rows)}
	r.target = fixtureTargetProof(c.before.sample.scope, activeCredential)
	r.adminDenials = fixtureAdminDenials(c.f.accessControl, r.denials)
	r.management = fixtureManagement(c.before.sample.scope, activeCredential, c.f.sessions.management)
	r.exchange = fixtureExchange(c.f.accessControl, &r)
	r.fixtureRestricted(c.f.accessControl)
	r.refusals = fixtureAccessRefusals(c.f.accessControl, c.before.sample.scope)
	r.sessions = fixtureSessionEvidence(c.f.accessControl, &r)
	r.nested = fixtureNested(c.f.accessControl, &r)
	r.contention = fixtureContention(c.f.accessControl, &r)
	r.isolation = fixtureIsolation(c.f.accessControl, &r)
	return r, true
}

func TestEstablishedLocalAccess(t *testing.T) {
	for _, change := range []bool{true, false} {
		p, f, s := completedLocal(t, change)
		c := newStricterCase(t)
		head, writes, steps := f.store.head(), f.store.writes, f.steps
		if grant, ok := p.establishedGrant(9, s); !ok || grant != c.f.tree.grant {
			t.Fatal("lost established grant on empty tree")
		}
		if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
			t.Fatal("file samples on empty tree")
		}
		f.target.current.contents = populatedTree
		if !p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
			t.Fatal("failed complete access run")
		}
		if head != f.store.head() || writes != f.store.writes || steps != f.steps {
			t.Fatal("verification wrote state")
		}
	}
}

func TestEstablishedContinuity(t *testing.T) {
	for name, change := range map[string]func(*localFixture, *localSelection){
		"selection":        func(_ *localFixture, s *localSelection) { s.group = "archive" },
		"wrong enrollment": func(_ *localFixture, s *localSelection) { s.target.revision++ },
		"not established":  func(f *localFixture, _ *localSelection) { f.target.stage = preparing },
		"new root ACL":     func(f *localFixture, _ *localSelection) { f.binding.acl.generation++ },
		"membership":       func(f *localFixture, _ *localSelection) { f.revision++ },
		"extra member":     func(f *localFixture, _ *localSelection) { f.extra = true },
		"history": func(f *localFixture, _ *localSelection) {
			f.ids.revision++
			f.ids.files.revision++
			f.ids.acls.revision++
			f.ids.restorable.revision++
		},
		"withdrawal": func(f *localFixture, _ *localSelection) { f.lifecycle.phase = withdrawing },
		"journal":    func(f *localFixture, _ *localSelection) { f.store.data = initialJournal(42) },
	} {
		t.Run(name, func(t *testing.T) {
			p, f, s := completedLocal(t, true)
			change(f, &s)
			if g, ok := p.establishedGrant(9, s); ok || g != (grantReview{}) {
				t.Fatal("accepted drift")
			}
		})
	}
}

func TestAccessRunRefusals(t *testing.T) {
	for name, change := range map[string]func(*localFixture, *stricterCase){
		"ACL":        func(_ *localFixture, c *stricterCase) { c.rows[1].checks.outsider.denied = 0 },
		"login":      func(_ *localFixture, c *stricterCase) { c.logins[2].result = authenticatedLogin },
		"session":    func(_ *localFixture, c *stricterCase) { c.attempts[0].session++ },
		"denial":     func(_ *localFixture, c *stricterCase) { c.attempts[1].result = readSucceeded },
		"after":      func(_ *localFixture, c *stricterCase) { c.after.acl[0]++ },
		"credential": func(f *localFixture, _ *stricterCase) { f.lifecycle.phase = retired },
		"head":       func(f *localFixture, _ *stricterCase) { f.store.data = initialJournal(42) },
		"target":     func(f *localFixture, _ *stricterCase) { f.target.current.contents = emptyTree },
	} {
		t.Run(name, func(t *testing.T) {
			p, f, s := completedLocal(t, true)
			f.target.current.contents = populatedTree
			c := newStricterCase(t)
			called := false
			ok := p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) {
				called = true
				if _, ok := p.establishedGrant(9, s); ok {
					t.Fatal("reentered owner")
				}
				change(f, &c)
				return c.results()
			})
			if ok || !called {
				t.Fatal("missing run or accepted invalid evidence")
			}
		})
	}
}

func TestAccessRequiresCompletion(t *testing.T) {
	p, f, s := completedLocal(t, true)
	c := newStricterCase(t)
	f.target.current.contents = populatedTree
	if p.verifyAccess(8, s, 77, c.f.accessControl, c.results) || p.verifyAccess(9, s, 78, c.f.accessControl, c.results) ||
		p.verifyAccess(9, s, 77, c.f.accessControl, nil) || p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { v, _ := c.results(); return v, false }) {
		t.Fatal("accepted wrong operation, run or unavailable evidence")
	}
	f.now = 10
	f.target.stage = preparing
	f.target.current = f.target.initial
	r, ok := p.selectLocal(10, s)
	if !ok {
		t.Fatal("reserve")
	}
	f.target.stage = established
	if _, ok := p.establishedGrant(10, s); ok {
		t.Fatal("reservation became grant")
	}
	f.target.stage = preparing
	f.store.fail = f.store.writes + 2
	if p.apply(r) != permissionUncertain {
		t.Fatal("expected unresolved intent")
	}
	f.target.stage = established
	if _, ok := p.establishedGrant(10, s); ok {
		t.Fatal("intent became grant")
	}
}
