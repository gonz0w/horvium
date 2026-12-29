// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type localFixture struct {
	adjustDirectory    func(*directoryEvidence)
	visitorIDs         identifierInventory
	adjustVisitorRoles func(*roleInventory)
	visitor            bool
	adjustMappings     func(*smbInventory)
	adjustRoles        func(*roleInventory)
	ids                identifierInventory
	alterACL           func(*aclEvaluation)
	journalProvider
	registration permissionIntent
	members      membershipInventory
	revision     uint64
	deny         uint32
	reads        int
	extra        bool
	during       func(int)
}

func (f *localFixture) resolve(localSelection) (permissionIntent, bool) {
	return f.registration, true
}
func (f *localFixture) collect(permissionIntent) (localFacts, bool) {
	f.reads++
	if f.during != nil {
		f.during(f.reads)
	}
	m := f.members
	m.revision = f.revision
	if f.extra {
		m.users = append(m.users, resolvedUser{name: "hidden", uid: 1020, primary: 2001, generation: 1})
	}
	evaluation := fixtureEvaluation(f.registration, f.revision, f.binding.acl, f.lifecycle.epoch())
	if f.alterACL != nil {
		f.alterACL(&evaluation)
	}
	mappings := fixtureMappings(f)
	if f.visitor {
		addVisitorMapping(&mappings)
	}
	if f.adjustMappings != nil {
		f.adjustMappings(&mappings)
	}
	var visitorRoles roleInventory
	if f.visitor {
		visitorRoles = fixtureVisitorRoles(f.lifecycle.epoch())
		if f.adjustVisitorRoles != nil {
			f.adjustVisitorRoles(&visitorRoles)
		}
	}
	directory := fixtureDirectoryEvidence(f.lifecycle.epoch(), false, 4)
	if f.adjustDirectory != nil {
		f.adjustDirectory(&directory)
	}
	return localFacts{nonmemberDirectory: directory, nonmemberIDs: f.visitorIDs, nonmemberRoles: visitorRoles, mappings: mappings, evaluation: evaluation, assignment: f.registration, members: m, unique: true, unprivileged: true, dedicated: true,
		qualifiedGroup: func(g groupRef) bool { return g.gid != f.deny },
		source:         f.source, effective: f.effective, roles: func() roleInventory {
			h := fixtureRoles(f)
			if f.adjustRoles != nil {
				f.adjustRoles(&h)
			}
			return h
		}, ids: f.ids, lifecycle: f.lifecycle,
		target: f.target, inventory: f.inventory, profile: f.expectedProfile, acl: f.binding.acl}, true
}

func localCase() (*localFixture, localSelection) {
	_, f, i := workflowFixture()
	s := &testJournal{data: initialJournal(42)}
	revision := f.binding.group.userGroupsGeneration
	// No preassembled roster, membership, account flags or credential copy.
	f.roster = roster{}
	f.binding = observation{acl: f.binding.acl}
	return &localFixture{visitorIDs: fixtureVisitorIDs(), journalProvider: journalProvider{f, s}, registration: i, ids: fixtureIdentifiers(), members: membershipFixture(), revision: revision},
		localSelection{"reader", "files", i.target}
}

func TestLocalPermissionSelection(t *testing.T) {
	f, s := localCase()
	p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("missing local permission provider")
	}
	r, ok := p.selectLocal(1, s)
	if !ok || r.plan.scope.groupDigest != fixtureGroupDigest() || r.plan.intent != f.registration {
		t.Fatal("could not select local account and group")
	}
	if p.apply(r) != permissionPrepared || f.reads != 4 || f.steps != "W" {
		t.Fatal("missing fresh identity observations or change")
	}
	outcome, gen := readCompletion(f.store, 42, f.store.head(), 1)
	if outcome != permissionPrepared || gen != f.binding.acl.generation {
		t.Fatal("missing result")
	}
}

func TestLocalSupplementaryGrant(t *testing.T) {
	f, s := localCase()
	d := f.effective.(*testDirectory)
	u := d.users["reader"]
	u.primary = 3001
	f.members.users[0].primary = 3001
	f.members.supplementary[0].gid = 2001
	d.users["reader"], d.uids[1001] = u, u
	d.members[1001] = []uint32{3002, 2001, 3001}
	f.records().passwd = "reader:*:1001:3001::/nonexistent:/usr/sbin/nologin\n"
	f.records().group = "files:*:2001:reader\narchive:*:3001:\nphotos:*:3002:reader\n"
	p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	r, ok := p.selectLocal(1, s)
	if !ok || !r.plan.scope.binding.group.supplementary || r.plan.scope.binding.group.primaryGID != 3001 {
		t.Fatal("did not resolve supplementary grant")
	}
	d.members[1001] = []uint32{3001, 3002, 2001}
	if p.apply(r) != permissionPrepared {
		t.Fatal("reordered supplementary grant refused")
	}
	next, ok := p.selectLocal(2, s)
	if !ok || p.apply(next) != permissionUnchanged || f.steps != "W" {
		t.Fatal("repeated group write")
	}
}

func TestLocalSelectionRefusals(t *testing.T) {
	for name, alter := range map[string]func(*localFixture, *localSelection){
		"case":                   func(_ *localFixture, s *localSelection) { s.user = "Reader" },
		"group":                  func(_ *localFixture, s *localSelection) { s.group = "archive" },
		"enrollment":             func(_ *localFixture, s *localSelection) { s.target.revision++ },
		"malformed":              func(f *localFixture, s *localSelection) { s.user = "bad:name"; f.registration.user.name = s.user },
		"stale assignment":       func(f *localFixture, _ *localSelection) { f.registration.group.generation++ },
		"unknown member":         func(f *localFixture, _ *localSelection) { f.extra = true },
		"unqualified group":      func(f *localFixture, _ *localSelection) { f.deny = 3002 },
		"no membership revision": func(f *localFixture, _ *localSelection) { f.revision = 0 },
		"extra primary":          func(f *localFixture, _ *localSelection) { f.records().passwd += "other:*:2002:2001::/:/bin/sh\n" },
		"hidden membership":      func(f *localFixture, _ *localSelection) { f.records().group += "other:*:4000:reader\n" },
		"alias":                  func(f *localFixture, _ *localSelection) { f.records().group += "FILES:*:4000:\n" },
		"incomplete":             func(f *localFixture, _ *localSelection) { f.records().complete = false },
		"duplicate": func(f *localFixture, _ *localSelection) {
			f.effective.(*testDirectory).members[1001] = []uint32{2001, 3001, 3002, 3002}
		},
		"oversize": func(f *localFixture, _ *localSelection) {
			f.effective.(*testDirectory).members[1001] = make([]uint32, maxGroups+1)
		},
		"unmapped":      func(f *localFixture, _ *localSelection) { delete(f.effective.(*testDirectory).gids, 3001) },
		"missing samba": func(f *localFixture, _ *localSelection) { delete(f.effective.(*testDirectory).sids, testSID) },
		"privileged":    func(f *localFixture, _ *localSelection) { f.roles.(*privilegeSnapshot).rows[0].granted = hostAdmin },
		"withdrawn":     func(f *localFixture, _ *localSelection) { f.lifecycle.phase = withdrawing },
		"history":       func(f *localFixture, _ *localSelection) { f.ids.complete = false },
		"target":        func(f *localFixture, _ *localSelection) { f.target.current.contents = populatedTree },
		"between reads": func(f *localFixture, _ *localSelection) {
			f.effective = lookupHook{f.effective, func() { f.records().passwd += "# changed\n" }}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, s := localCase()
			alter(f, &s)
			p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
			if !ok {
				t.Fatal("open")
			}
			if _, ok := p.selectLocal(1, s); ok || f.store.writes != 0 || f.steps != "" {
				t.Fatal("unsafe selection reserved")
			}
		})
	}
}

func TestLocalIdentityDrift(t *testing.T) {
	for _, tc := range []struct {
		at     int
		result permissionOutcome
		writes string
	}{
		{2, permissionRefused, ""},
		{3, permissionUncertain, ""},
		{4, permissionUncertain, "W"},
	} {
		f, s := localCase()
		f.during = func(n int) {
			if n == tc.at {
				f.revision++
			}
		}
		p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		r, ok := p.selectLocal(9, s)
		if !ok || p.apply(r) != tc.result || f.steps != tc.writes {
			t.Fatalf("drift at observation %d", tc.at)
		}
		if tc.result != permissionUncertain {
			continue
		}
		restart, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok || restart.inspect(9) != permissionUnknown {
			t.Fatal("stale recovery")
		}
		f.revision--
		want := permissionPrior
		if tc.writes == "W" {
			want = permissionDesired
		}
		if restart.inspect(9) != want {
			t.Fatal("missing refreshed recovery observation")
		}
		if _, ok := restart.selectLocal(10, s); ok || f.steps != tc.writes {
			t.Fatal("replayed unresolved change")
		}
	}
}
