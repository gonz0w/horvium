// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type stricterCase struct {
	inventory     preservationTree
	f             stricterFixture
	e             grantEvidence
	rows          []accessSample
	before, after restrictedFile
	attempts      []fileAttempt
	logins        []loginObservation
}

func newStricterCase(t *testing.T) stricterCase {
	t.Helper()
	tree, e, rows := inheritanceCase(t)
	m := membershipFixture()
	m.revision = 3
	addVisitor(&m)
	e.members = &m
	*e.records() = fixturePublicAccounts()
	e.initialRecords = firstRecords(e.source)
	e.nonmemberDirectory = fixtureDirectoryEvidence(e.lifecycle.epoch(), false, 4)
	e.ids = fixtureIdentifiers().capture()
	e.nonmemberIDs = fixtureVisitorIDs().capture()
	h := smbInventory{complete: true, local: true, membership: 3, epoch: e.lifecycle.epoch(), mappings: []smbMapping{{e.binding.user, true}}, active: []activeBinding{{e.binding.secretBinding, 1}}}
	addVisitorMapping(&h)
	e.mappings = h.capture()
	e.nonmemberRoles = fixtureVisitorRoles(e.lifecycle.epoch())
	e.initialNonmember = e.nonmemberRoles.resolve(3, e.lifecycle.epoch())
	context, logins := loginCase(e)
	for i, row := range rows {
		if row.kind == fileSample {
			rows[i].content[0] = byte(row.id)
		}
	}
	control := &rows[5]
	control.content = [32]byte{1}
	f := stricterFixture{tree: tree, accessControl: accessControl{sessions: fixtureSessions(), nested: fixtureNestedControl(), contention: fixtureContentionControl(), isolation: fixtureIsolationControl(),
		exchange: exchangeControl{precision: clientPrecision{1, 1_000_000_000}, peer: 71, files: [2]exchangeFile{{81, 301}, {82, 302}}}, denial: fixtureDenialControl(), login: context, session: 31, control: control.id, target: 42, targetName: "restricted",
		controlGeneration: control.generation, targetGeneration: 201,
		controlSize: 7, controlContent: control.content, controlACL: [32]byte{2}, targetACL: [32]byte{3}, targetContent: [32]byte{4}}}
	target := *control
	target.id, target.generation, target.content = f.target, f.targetGeneration, f.targetContent
	target.user, target.group, target.inherited = 0, 0, 0
	target.checks.group = target.checks.guest
	target.checks.grantee = target.checks.guest
	before := restrictedFile{target, f.targetACL}
	a := fileAttempt{name: f.denial.name, scope: control.scope, session: f.session, object: f.control, generation: control.generation, authenticated: true, shareAllowed: true,
		operation: readFile, result: readSucceeded, transferred: 7, digest: control.content, acl: f.controlACL}
	attempts := []fileAttempt{a}
	a.name = f.targetName
	a.generation = target.generation
	a.object, a.acl, a.result, a.transferred, a.digest = f.target, f.targetACL, filesystemDenied, 0, [32]byte{}
	for _, op := range []rights{readFile, writeFile, truncateFile} {
		a.operation = op
		attempts = append(attempts, a)
	}
	inventory := fixtureAccessInventory(fixturePreservedTree(control.scope, rows), f.accessControl)
	f.treeDigest = inventory.index().digest()
	return stricterCase{inventory, f, e, rows, before, before, attempts, logins}
}

func (c stricterCase) matches() bool {
	return c.f.matches(c.e, c.rows, c.before, c.after, c.attempts, c.logins)
}

func TestStricterFile(t *testing.T) {
	c := newStricterCase(t)
	slices.Reverse(c.rows)
	slices.Reverse(c.attempts[1:])
	if !c.matches() {
		t.Fatal("rejected matching evidence")
	}
	for name, change := range map[string]func(*stricterCase){
		"replaced control": func(c *stricterCase) { c.rows[5].generation++ },
		"unknown target generation": func(c *stricterCase) {
			c.f.targetGeneration = 0
			c.before.sample.generation = 0
			c.after = c.before
			for i := 1; i < len(c.attempts); i++ {
				c.attempts[i].generation = 0
			}
		},
		"short control":   func(c *stricterCase) { c.attempts[0].transferred-- },
		"unknown control": func(c *stricterCase) { c.f.control = 99 },
		"reused object": func(c *stricterCase) {
			c.f.target = c.rows[1].id
			c.before.sample.id = c.f.target
			c.after = c.before
			for i := 1; i < len(c.attempts); i++ {
				c.attempts[i].object = c.f.target
			}
		},
		"missing":         func(c *stricterCase) { c.attempts = c.attempts[:3] },
		"extra":           func(c *stricterCase) { c.attempts = append(c.attempts, c.attempts[1]) },
		"duplicate":       func(c *stricterCase) { c.attempts[1] = c.attempts[2] },
		"combined":        func(c *stricterCase) { c.attempts[1].operation |= writeFile },
		"wrong operation": func(c *stricterCase) { c.attempts[1].operation = executeFile },
		"control last":    func(c *stricterCase) { slices.Reverse(c.attempts) },
		"empty control":   func(c *stricterCase) { c.attempts[0].transferred = 0 },
		"wrong bytes":     func(c *stricterCase) { c.attempts[0].digest[0]++ },
		"data returned":   func(c *stricterCase) { c.attempts[1].transferred++ },
		"digest returned": func(c *stricterCase) { c.attempts[1].digest[0]++ },
		"changed data":    func(c *stricterCase) { c.after.sample.content[0]++ },
		"changed ACL":     func(c *stricterCase) { c.after.acl[0]++ },
		"changed owner":   func(c *stricterCase) { c.after.sample.ownerUID++ },
		"bad tree":        func(c *stricterCase) { c.rows[1].group = 0 },
		"withdrawn":       func(c *stricterCase) { c.e.lifecycle.begin(7, testTarget(c.e.lifecycle)) },
		"missing session": func(c *stricterCase) {
			c.f.session = 0
			for i := range c.attempts {
				c.attempts[i].session = 0
			}
		},
		"same ACL": func(c *stricterCase) { c.f.controlACL = c.f.targetACL; c.attempts[0].acl = c.f.controlACL },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			change(&c)
			if c.matches() {
				t.Fatal("accepted invalid stricter-file evidence")
			}
		})
	}
}

func TestStricterBindings(t *testing.T) {
	for name, change := range map[string]func(*fileAttempt){
		"authentication failed": func(a *fileAttempt) { a.authenticated = false },
		"share denied":          func(a *fileAttempt) { a.shareAllowed = false },
		"unknown cause":         func(a *fileAttempt) { a.result = 0 },
		"different session":     func(a *fileAttempt) { a.session++ },
		"stale object":          func(a *fileAttempt) { a.generation++ },
		"wrong file":            func(a *fileAttempt) { a.object++ },
		"wrong ACL":             func(a *fileAttempt) { a.acl[0]++ },
		"other user":            func(a *fileAttempt) { a.scope.subject.uid++ },
		"stale revision":        func(a *fileAttempt) { a.scope.sourceRevision++ },
		"restart":               func(a *fileAttempt) { a.scope.epoch.incarnation++ },
	} {
		t.Run(name, func(t *testing.T) {
			for i := range 4 {
				c := newStricterCase(t)
				change(&c.attempts[i])
				if c.matches() {
					t.Fatalf("accepted mismatched attempt %d", i)
				}
			}
		})
	}
}

func TestRestrictedSibling(t *testing.T) {
	for name, change := range map[string]func(*accessSample){
		"replaced file":  func(s *accessSample) { s.generation++ },
		"not sibling":    func(s *accessSample) { s.parent = 10 },
		"directory":      func(s *accessSample) { s.kind = directorySample },
		"other owner":    func(s *accessSample) { s.ownerUID++ },
		"other run":      func(s *accessSample) { s.scope.run++ },
		"omitted denial": func(s *accessSample) { s.checks.grantee.denied &^= readFile },
		"group access":   func(s *accessSample) { s.group = fileRights },
		"other content":  func(s *accessSample) { s.content[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			change(&c.before.sample)
			c.after = c.before
			if c.matches() {
				t.Fatal("accepted wrong restricted file")
			}
		})
	}
}

func TestStricterAttemptsDuringReview(t *testing.T) {
	for name, change := range map[string]func([]fileAttempt){
		"control last":     func(a []fileAttempt) { slices.Reverse(a) },
		"data returned":    func(a []fileAttempt) { a[1].transferred++ },
		"missing denial":   func(a []fileAttempt) { a[2].result = 0 },
		"duplicate denial": func(a []fileAttempt) { a[2] = a[1] },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			good := slices.Clone(c.attempts)
			change(c.attempts)
			c.e.effective = lookupHook{c.e.effective, func() { copy(c.attempts, good) }}
			if c.matches() {
				t.Fatal("accepted repaired file attempts")
			}
			c = newStricterCase(t)
			c.e.effective = lookupHook{c.e.effective, func() { change(c.attempts) }}
			if c.matches() {
				t.Fatal("accepted altered file attempts")
			}
		})
	}
	c := newStricterCase(t)
	c.e.effective = lookupHook{c.e.effective, func() { slices.Reverse(c.rows); slices.Reverse(c.attempts[1:]) }}
	if !c.matches() {
		t.Fatal("refused equivalent reordered samples or denials")
	}
}

func TestStricterLoginSession(t *testing.T) {
	for name, change := range map[string]func(*stricterCase){
		"another SMB session": func(c *stricterCase) { c.logins[0].session = 33 },
		"management session": func(c *stricterCase) {
			c.f.session = 32
			for i := range c.attempts {
				c.attempts[i].session = 32
			}
		},
		"another run": func(c *stricterCase) {
			for i := range c.logins {
				c.logins[i].scope.run++
			}
		},
		"missing refusals": func(c *stricterCase) { c.logins = c.logins[:2] },
		"guest":            func(c *stricterCase) { c.logins[0].result = guestLogin },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			change(&c)
			if c.matches() {
				t.Fatal("accepted file evidence without matching login")
			}
		})
	}
}

func TestStricterLoginRecheck(t *testing.T) {
	c := newStricterCase(t)
	calls := 0
	c.e.effective = lookupHook{c.e.effective, func() {
		calls++
		slices.Reverse(c.logins)
		slices.Reverse(c.rows)
		slices.Reverse(c.attempts[1:])
	}}
	if !c.matches() || calls != 1 {
		t.Fatal("expected a single review with equivalent reordering")
	}
	c = newStricterCase(t)
	c.logins[0].session = 99
	c.e.effective = lookupHook{c.e.effective, func() { c.logins[0].session = c.f.session }}
	if c.matches() {
		t.Fatal("accepted login repaired during grant recheck")
	}
}

func TestRestrictedNames(t *testing.T) {
	for _, name := range []string{"", "SAMPLE CAFÉ.TXT", "file:stream", "sub/file", "private café.txt"} {
		c := newStricterCase(t)
		c.f.targetName = name
		for i := range c.attempts[1:] {
			c.attempts[i+1].name = name
		}
		if c.matches() != (name == "private café.txt") {
			t.Errorf("unexpected decision for %q", name)
		}
	}
	for i := 1; i <= 3; i++ {
		c := newStricterCase(t)
		c.attempts[i].name = "RESTRICTED"
		if c.matches() {
			t.Errorf("accepted changed spelling at %d", i)
		}
	}
}
