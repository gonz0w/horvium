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
	scope := sampleScope{epoch: serviceEpoch{service: 11, incarnation: 20}, run: 77, root: 10, poolGUID: 31, filesystemGUID: 32, aclGeneration: 6,
		subject: e.binding.user, group: groupRef{"files", 2001, 5}, credentialGeneration: 2, userGroupsGeneration: 3}
	dir := accessSample{scope: scope, kind: directorySample, complete: true,
		id: 10, user: dirRights, group: dirRights}
	file := accessSample{scope: scope, kind: fileSample, complete: true, ownerUID: 1001,
		id: 11, parent: 10, user: fileRights, group: fileRights, inherited: fileRights}
	rows := []accessSample{dir, file}
	for _, id := range []uint64{20, 30} {
		dir.parent, dir.id = dir.id, id
		dir.ownerUID, dir.inherited = 1001, dirRights
		file.parent, file.id = id, id+1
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
		"incomplete":                  func(s *accessSample) { s.complete = false },
		"wrong owner":                 func(s *accessSample) { s.ownerUID++ },
		"guest":                       func(s *accessSample) { s.guest = listDir },
		"outsider":                    func(s *accessSample) { s.other = readFile },
		"missing effective access":    func(s *accessSample) { s.user = 0 },
		"missing group access":        func(s *accessSample) { s.group = 0 },
		"unexpected inherited access": func(s *accessSample) { s.inherited |= 1 << 15 },
		"creator delegation":          func(s *accessSample) { s.user |= 1 << 14 },
		"unmapped group right":        func(s *accessSample) { s.group |= 1 << 13 },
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
		"service":         func(s *sampleScope) { s.epoch.service++ },
		"incarnation":     func(s *sampleScope) { s.epoch.incarnation++ },
		"operation":       func(s *sampleScope) { s.epoch.operation++ },
		"run":             func(s *sampleScope) { s.run++ },
		"root":            func(s *sampleScope) { s.root++ },
		"pool":            func(s *sampleScope) { s.poolGUID++ },
		"filesystem":      func(s *sampleScope) { s.filesystemGUID++ },
		"ACL":             func(s *sampleScope) { s.aclGeneration++ },
		"creator":         func(s *sampleScope) { s.subject.generation++ },
		"SID":             func(s *sampleScope) { s.subject.sid.rid++ },
		"dedicated group": func(s *sampleScope) { s.group.generation++ },
		"credential":      func(s *sampleScope) { s.credentialGeneration++ },
		"membership":      func(s *sampleScope) { s.userGroupsGeneration++ },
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
