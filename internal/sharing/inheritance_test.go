// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func inheritanceCase(t *testing.T) (inheritanceFixture, grantEvidence, []accessSample) {
	t.Helper()
	e := multiGroup()
	grant, ok := reviewGrant(e)
	if !ok {
		t.Fatal("fixture grant rejected")
	}
	f := inheritanceFixture{grant: grant, run: 77, root: 10}
	scope := sampleScope{use: targetUse{12, established},
		history: retirementReview{revision: 1}, profile: fixtureProfile(), groupDigest: fixtureGroupDigest(),
		sourceRevision: 1, privilegeRevision: 8, inventoryRevision: 9, inventoryDigest: e.inventory.digest(), epoch: serviceEpoch{service: 11, incarnation: 20},
		run: 77, location: fixtureLocation(), poolGUID: 31, filesystemGUID: 32, aclGeneration: 6,
		subject: e.binding.user, group: groupRef{"files", 2001, 5}, credentialGeneration: 2, userGroupsGeneration: 3}
	const control = editACL | transferOwnership | delegateAccess
	rootDenied := decisions{denied: dirRights | control | removeRoot}
	dirDenied := decisions{denied: dirRights | control}
	fileDenied := decisions{denied: fileRights | control | executeFile}
	dir := accessSample{
		checks: aclDecisions{grantee: decisions{dirRights, control | removeRoot}, group: decisions{dirRights, control | removeRoot}, guest: rootDenied, outsider: rootDenied},
		scope:  scope, kind: directorySample, complete: true,
		id: 10, generation: 101, user: dirRights, group: dirRights}
	file := accessSample{
		checks: aclDecisions{grantee: decisions{fileRights, control | executeFile}, group: decisions{fileRights, control | executeFile}, guest: fileDenied, outsider: fileDenied},
		scope:  scope, kind: fileSample, complete: true, ownerUID: 1001,
		id: 11, generation: 102, parent: 10, parentGeneration: 101, user: fileRights, group: fileRights, inherited: fileRights}
	rows := []accessSample{dir, file}
	for _, id := range []uint64{20, 30} {
		dir.checks = aclDecisions{grantee: decisions{dirRights, control}, group: decisions{dirRights, control}, guest: dirDenied, outsider: dirDenied}
		dir.parent, dir.parentGeneration = dir.id, dir.generation
		dir.id, dir.generation = id, id+100
		dir.ownerUID, dir.inherited = 1001, dirRights
		file.parent, file.parentGeneration, file.id = id, dir.generation, id+1
		rows = append(rows, dir, file)
	}
	return f, e, rows
}

func TestInheritanceTree(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	slices.Reverse(rows)
	if !f.matches(e, rows) {
		t.Fatal("valid unordered evidence refused")
	}
	if rows[0].id != 31 {
		t.Fatal("input reordered")
	}
	if f.matches(e, rows[1:]) || f.matches(e, append(rows, rows[0])) {
		t.Fatal("accepted wrong sample count")
	}
	for name, change := range map[string]func([]accessSample){
		"empty ID":               func(r []accessSample) { r[1].id = 0 },
		"wrong root":             func(r []accessSample) { r[0].id = 99 },
		"root parent":            func(r []accessSample) { r[0].parent = 30 },
		"duplicate ID":           func(r []accessSample) { r[5].id = r[0].id },
		"orphan":                 func(r []accessSample) { r[1].parent = 99 },
		"file as parent":         func(r []accessSample) { r[4].parent = 21 },
		"self cycle":             func(r []accessSample) { r[4].parent = 30 },
		"disconnected cycle":     func(r []accessSample) { r[2].parent = 30 },
		"siblings":               func(r []accessSample) { r[4].parent = 10 },
		"two files at one level": func(r []accessSample) { r[5].parent = 20 },
		"unknown kind":           func(r []accessSample) { r[3].kind = 0 },
		"root replaced by file":  func(r []accessSample) { r[0].kind = fileSample },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, r := inheritanceCase(t)
			change(r)
			if f.matches(e, r) {
				t.Fatal("accepted invalid topology")
			}
		})
	}
}

func TestInheritanceRights(t *testing.T) {
	for name, change := range map[string]func(*accessSample){
		"missing object generation":   func(s *accessSample) { s.generation = 0 },
		"incomplete":                  func(s *accessSample) { s.complete = false },
		"wrong owner":                 func(s *accessSample) { s.ownerUID++ },
		"guest":                       func(s *accessSample) { s.guest = listDir },
		"outsider":                    func(s *accessSample) { s.other = readFile },
		"missing effective access":    func(s *accessSample) { s.user = 0 },
		"missing group access":        func(s *accessSample) { s.group = 0 },
		"unexpected inherited access": func(s *accessSample) { s.inherited |= 1 << 15 },
		"creator delegation":          func(s *accessSample) { s.user |= delegateAccess },
		"unmapped group right":        func(s *accessSample) { s.group |= 1 << 15 },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, r := inheritanceCase(t)
			for i, before := range r {
				change(&r[i])
				if f.matches(e, r) {
					t.Fatalf("accepted unsafe record %d", i)
				}
				r[i] = before
			}
		})
	}
	f, e, r := inheritanceCase(t)
	for i := 1; i < len(r); i++ {
		before := r[i]
		r[i].inherited = 0
		if f.matches(e, r) {
			t.Fatalf("accepted explicit replacement for inheritance at %d", i)
		}
		r[i] = before
	}
	r[5].user |= traverse
	if f.matches(e, r) {
		t.Fatal("accepted executable nested file")
	}
}

func TestInheritanceScope(t *testing.T) {
	for name, change := range map[string]func(*sampleScope){
		"service":            func(s *sampleScope) { s.epoch.service++ },
		"incarnation":        func(s *sampleScope) { s.epoch.incarnation++ },
		"operation":          func(s *sampleScope) { s.epoch.operation++ },
		"run":                func(s *sampleScope) { s.run++ },
		"mount":              func(s *sampleScope) { s.location.mount++ },
		"path":               func(s *sampleScope) { s.location.canonicalPath = "/fixture/other" },
		"root generation":    func(s *sampleScope) { s.location.rootGeneration++ },
		"root":               func(s *sampleScope) { s.location.root++ },
		"pool":               func(s *sampleScope) { s.poolGUID++ },
		"filesystem":         func(s *sampleScope) { s.filesystemGUID++ },
		"ACL":                func(s *sampleScope) { s.aclGeneration++ },
		"creator":            func(s *sampleScope) { s.subject.generation++ },
		"SID":                func(s *sampleScope) { s.subject.sid.rid++ },
		"dedicated group":    func(s *sampleScope) { s.group.generation++ },
		"credential":         func(s *sampleScope) { s.credentialGeneration++ },
		"mount inventory":    func(s *sampleScope) { s.inventoryRevision++ },
		"privilege revision": func(s *sampleScope) { s.privilegeRevision++ },
		"identity revision":  func(s *sampleScope) { s.sourceRevision++ },
		"membership":         func(s *sampleScope) { s.userGroupsGeneration++ },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, r := inheritanceCase(t)
			change(&r[5].scope)
			if f.matches(e, r) {
				t.Fatal("accepted mixed observations")
			}
			for i := range r {
				r[i].scope = r[5].scope
			}
			if f.matches(e, r) {
				t.Fatal("accepted uniformly stale observations")
			}
		})
	}
	f, e, r := inheritanceCase(t)
	f.run = 0
	for i := range r {
		r[i].scope.run = 0
	}
	if f.matches(e, r) {
		t.Fatal("accepted absent run")
	}
}

func TestInheritanceRechecksGrant(t *testing.T) {
	f, e, r := inheritanceCase(t)
	e.roster.groups[1].group.generation++
	e.history.records[3].generation++
	e.roster.supplementary[0] = e.roster.groups[1].group
	if f.matches(e, r) {
		t.Fatal("accepted roster drift")
	}
	e = multiGroup()
	e.binding.secretBinding.active = false
	if f.matches(e, r) {
		t.Fatal("accepted retired credential")
	}
	e = multiGroup()
	e.binding.acl.creatorRestricted = false
	if f.matches(e, r) {
		t.Fatal("accepted unsafe ACL profile")
	}
}

func TestExplicitACLDecisions(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	if !f.matches(e, rows) {
		t.Fatal("valid ACL decisions refused")
	}
	// Every bit of both masks matters, including forbidden and unknown operations.
	for i := range rows {
		c := &rows[i].checks
		for principal, pair := range []*decisions{&c.grantee, &c.guest, &c.outsider} {
			for side, mask := range []*rights{&pair.allowed, &pair.denied} {
				for bit := rights(1); bit != 0; bit <<= 1 {
					*mask ^= bit
					if f.matches(e, rows) {
						t.Fatalf("accepted altered decision on row %d principal %d mask %d bit %x", i, principal, side, bit)
					}
					*mask ^= bit
				}
			}
		}
	}
	// A complete, internally consistent answer can still contradict the ACL.
	rows[1].checks.grantee = decisions{allowed: fileRights | executeFile, denied: editACL | transferOwnership | delegateAccess}
	if f.matches(e, rows) {
		t.Fatal("accepted file execution")
	}
}

func TestReviewedRevisionForACL(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	pair := e.source.snapshot()
	pair.revision++
	e.source = pairFunc(func() publicPair { return pair })
	var ok bool
	f.grant, ok = reviewGrant(e)
	if !ok || f.matches(e, rows) {
		t.Fatal("accepted previous ACL observations under a new review")
	}
	for i := range rows {
		rows[i].scope.sourceRevision = pair.revision
	}
	if !f.matches(e, rows) {
		t.Fatal("rejected refreshed observations")
	}
}

func TestReplacedACLRoot(t *testing.T) {
	f, e, before, _ := removalCase(t)
	if !f.matches(e, before.objects) {
		t.Fatal("invalid baseline")
	}
	before.objects[0].generation++
	// Keep all direct parent links coherent with the substituted root.
	for i := range before.objects {
		if before.objects[i].parent == f.root {
			before.objects[i].parentGeneration++
		}
	}
	if f.matches(e, before.objects) {
		t.Error("accepted replaced root in inheritance check")
	}
	if e.lifecycle.beginRemoval(7, f, e, before, testTarget(e.lifecycle)) {
		t.Error("accepted replaced root for removal")
	}
	c := newStricterCase(t)
	c.rows[0].generation++
	if c.matches() {
		t.Error("accepted replaced root in stricter-file check")
	}
}

func TestParentGeneration(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	slices.Reverse(rows)
	for i := range rows {
		original := rows[i].parentGeneration
		rows[i].parentGeneration++
		if f.matches(e, rows) {
			t.Fatalf("accepted wrong parent generation at row %d", i)
		}
		rows[i].parentGeneration = original
	}
	if !f.matches(e, rows) {
		t.Fatal("rejected restored links")
	}
}

func TestDirectoryRenameDecisions(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	for i, row := range rows {
		if row.kind == fileSample {
			rows[i].checks.grantee.denied |= renameChild
		} else {
			for _, other := range []decisions{row.checks.guest, row.checks.outsider} {
				if other.denied&renameChild == 0 {
					t.Fatalf("missing rename denial on directory %d", row.id)
				}
			}
			// Keep the masks consistent while contradicting the reviewed profile.
			rows[i].user &^= renameChild
			rows[i].checks.grantee.allowed &^= renameChild
			rows[i].checks.grantee.denied |= renameChild
		}
		if f.matches(e, rows) {
			t.Fatalf("accepted misplaced or denied child rename on object %d", row.id)
		}
		rows[i] = row
	}
}

func TestACLSamplesDuringReview(t *testing.T) {
	for name, change := range map[string]func([]accessSample){
		"substituted file": func(rows []accessSample) { rows[1].id++ },
		"new generation":   func(rows []accessSample) { rows[1].generation++ },
		"changed content":  func(rows []accessSample) { rows[1].content[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, rows := inheritanceCase(t)
			view := e.effective
			ran := false
			e.effective = lookupHook{view, func() { ran = true; change(rows) }}
			if f.matches(e, rows) || !ran {
				t.Error("missed ACL sample substitution during lookup")
			}
			e.effective = view
			if !f.matches(e, rows) {
				t.Fatal("replacement must be valid in isolation")
			}
		})
	}
}

func TestACLRepairedDuringReview(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	original := rows[3]
	rows[3] = rows[1]
	e.effective = lookupHook{e.effective, func() { rows[3] = original }}
	if f.matches(e, rows) {
		t.Fatal("accepted repaired duplicate")
	}
}
