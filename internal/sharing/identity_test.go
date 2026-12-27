// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

func fixtureProfile() aclProfile {
	return aclProfile{revision: 3, aclType: "nfsv4", mode: "fixture-mode", inheritance: "fixture-inherit"}
}

func fixtureLocation() aclLocation {
	return aclLocation{mount: 41, mountGeneration: 42, root: 10, rootGeneration: 101, canonicalPath: "/fixture/files", pathGeneration: 43}
}

// Compare just the profile in these unit tests. Production checks use reviewGrant.
func matchesReview(reviewed, current observation) bool {
	return reviewed == current && current.qualified()
}

func syntheticGrant() observation {
	a := account{name: "reader", uid: 1001, generation: 7, sid: localSID{domain: [3]uint32{1, 2, 3}, rid: 1101}}
	return observation{
		user: a, enabled: true, fileOnly: true, unprivileged: true, unique: true,
		group: membership{group: "files", gid: 2001, groupGeneration: 5, userGroupsGeneration: 3,
			primaryGID: 2001, primaryCount: 1, member: a, complete: true, dedicated: true, userGroupsQualified: true},
		secretBinding: credential{subject: a, generation: 2, active: true, smbOnly: true},
		acl: rootACL{profile: fixtureProfile(), location: fixtureLocation(), poolGUID: 31, filesystemGUID: 32, generation: 6, groupGID: 2001,
			root:       listDir | traverse | createFile | createDir | removeChild | renameChild,
			childDirs:  listDir | traverse | createFile | createDir | removeChild | renameChild,
			childFiles: readFile | writeFile | truncateFile | basicAttributes,
			complete:   true, qualifiedNFSv4: true, creatorRestricted: true},
	}
}

func TestIdentityMembership(t *testing.T) {
	s := syntheticGrant()
	if !matchesReview(s, s) {
		t.Fatal("refused sole primary member")
	}
	g := &s.group
	g.primaryGID = 3001
	g.primaryCount = 0
	g.supplementaryCount = 1
	g.supplementary = true
	if !matchesReview(s, s) {
		t.Fatal("refused sole supplementary member")
	}
	if matchesReview(syntheticGrant(), s) {
		t.Fatal("membership source changed")
	}
	g.primaryGID = g.gid
	if matchesReview(s, s) {
		t.Fatal("hidden primary member")
	}
}

func TestIdentityInvalid(t *testing.T) {
	// Even matching snapshots cannot make an unsafe grant eligible.
	cases := map[string]func(*observation){
		"unset UID":                   func(s *observation) { s.user.uid = ^uint32(0) },
		"padded name":                 func(s *observation) { s.user.name = " reader" },
		"non-text name":               func(s *observation) { s.user.name = "x\xff" },
		"missing group revision":      func(s *observation) { s.group.groupGeneration = 0 },
		"missing membership revision": func(s *observation) { s.group.userGroupsGeneration = 0 },
		"missing ACL revision":        func(s *observation) { s.acl.generation = 0 },
		"unknown pool":                func(s *observation) { s.acl.poolGUID = 0 },
		"absent":                      func(s *observation) { *s = observation{} },
		"disabled":                    func(s *observation) { s.enabled = false },
		"shell":                       func(s *observation) { s.fileOnly = false },
		"administrator":               func(s *observation) { s.unprivileged = false },
		"alias":                       func(s *observation) { s.unique = false },
		"root":                        func(s *observation) { s.user.uid = 0 },
		"missing domain":              func(s *observation) { s.user.sid.domain = [3]uint32{} },
		"missing RID":                 func(s *observation) { s.user.sid.rid = 0 },
		"unbound":                     func(s *observation) { s.user.generation = 0 },
		"empty name":                  func(s *observation) { s.user.name = "" },
		"invalid group":               func(s *observation) { s.group.group = "files\x00other" },
		"privileged group":            func(s *observation) { s.group.gid = 0; s.group.primaryGID = 0; s.acl.groupGID = 0 },
		"shared":                      func(s *observation) { s.group.dedicated = false },
		"partial enumeration":         func(s *observation) { s.group.complete = false },
		"unqualified groups":          func(s *observation) { s.group.userGroupsQualified = false },
		"extra primary":               func(s *observation) { s.group.primaryCount++ },
		"extra supplementary":         func(s *observation) { s.group.supplementaryCount++ },
		"overflow":                    func(s *observation) { s.group.primaryCount = 2; s.group.supplementaryCount = ^uint32(0) },
		"missing membership":          func(s *observation) { s.group.primaryCount = 0 },
		"wrong member":                func(s *observation) { s.group.member.uid++ },
		"wrong group":                 func(s *observation) { s.group.primaryGID++ },
		"stale credential":            func(s *observation) { s.secretBinding.subject.generation++ },
		"different SID":               func(s *observation) { s.secretBinding.subject.sid.rid++ },
		"retired credential":          func(s *observation) { s.secretBinding.active = false },
		"management reuse":            func(s *observation) { s.secretBinding.smbOnly = false },
		"missing credential":          func(s *observation) { s.secretBinding.generation = 0 },
		"unknown filesystem":          func(s *observation) { s.acl.filesystemGUID = 0 },
		"partial ACL":                 func(s *observation) { s.acl.complete = false },
		"other ACL type":              func(s *observation) { s.acl.qualifiedNFSv4 = false },
		"wrong owner":                 func(s *observation) { s.acl.ownerUID = s.user.uid },
		"wrong ACL group":             func(s *observation) { s.acl.groupGID++ },
		"creator delegation":          func(s *observation) { s.acl.creatorRestricted = false },
		"unexpected right":            func(s *observation) { s.acl.root |= 1 << 15 },
		"missing child right":         func(s *observation) { s.acl.childDirs &^= removeChild },
		"executable":                  func(s *observation) { s.acl.childFiles |= traverse },
		"outsider":                    func(s *observation) { s.acl.other = readFile },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			s := syntheticGrant()
			change(&s)
			if s.user != syntheticGrant().user {
				s.group.member = s.user
				s.secretBinding.subject = s.user
			}
			if matchesReview(s, s) {
				t.Fatal("accepted unsafe mapping")
			}
		})
	}
}

func TestIdentityReviewDrift(t *testing.T) {
	for name, change := range map[string]func(*observation){
		"user replacement":    func(s *observation) { s.user.generation++ },
		"rename":              func(s *observation) { s.user.name = "another" },
		"UID":                 func(s *observation) { s.user.uid++ },
		"SID":                 func(s *observation) { s.user.sid.domain[2]++ },
		"group":               func(s *observation) { s.group.groupGeneration++ },
		"other memberships":   func(s *observation) { s.group.userGroupsGeneration++ },
		"credential rotation": func(s *observation) { s.secretBinding.generation++ },
		"pool":                func(s *observation) { s.acl.poolGUID++ },
		"filesystem":          func(s *observation) { s.acl.filesystemGUID++ },
		"ACL":                 func(s *observation) { s.acl.generation++ },
	} {
		t.Run(name, func(t *testing.T) {
			prior := syntheticGrant()
			current := prior
			change(&current)
			current.group.member = current.user
			current.secretBinding.subject = current.user
			if !matchesReview(current, current) || matchesReview(prior, current) {
				t.Fatal("failed to distinguish a fresh review from a stale one")
			}
		})
	}
}

func TestACLLocation(t *testing.T) {
	moved := grantFixture()
	moved.binding.acl.location.canonicalPath = "/fixture/moved"
	moved.refreshMount()
	if !matchesGrant(moved, moved) || matchesGrant(grantFixture(), moved) {
		t.Fatal("missed canonical path change")
	}
	for _, p := range []string{"", "/", "relative", "//files", "/a//b", "/a/./b", "/a/../b", "/files/", "/a\x00b", "/a\nb", "/bad\xff", "/" + strings.Repeat("x", 4096)} {
		e := grantFixture()
		e.binding.acl.location.canonicalPath = p
		e.refreshMount()
		if _, ok := reviewGrant(e); ok {
			t.Fatal("accepted invalid ACL path")
		}
	}
	for _, p := range []string{"/files/team photos/été", "/" + strings.Repeat("x", 4095)} {
		e := grantFixture()
		e.binding.acl.location.canonicalPath = p
		e.refreshMount()
		if _, ok := reviewGrant(e); !ok {
			t.Fatal("refused canonical path")
		}
	}
	for name, field := range map[string]func(*aclLocation) *uint64{
		"mount":            func(l *aclLocation) *uint64 { return &l.mount },
		"mount generation": func(l *aclLocation) *uint64 { return &l.mountGeneration },
		"held root":        func(l *aclLocation) *uint64 { return &l.root },
		"root generation":  func(l *aclLocation) *uint64 { return &l.rootGeneration },
		"path generation":  func(l *aclLocation) *uint64 { return &l.pathGeneration },
	} {
		t.Run(name, func(t *testing.T) {
			e := grantFixture()
			value := field(&e.binding.acl.location)
			*value++
			e.refreshMount()
			if !matchesGrant(e, e) || matchesGrant(grantFixture(), e) {
				t.Fatal("missed target drift")
			}
			*value = 0
			e.refreshMount()
			if _, ok := reviewGrant(e); ok {
				t.Fatal("accepted missing target identity")
			}
		})
	}
}

func TestCreateAndRemoveDoNotProveRename(t *testing.T) {
	const partial = listDir | traverse | createFile | createDir | removeChild
	for _, inherited := range []bool{false, true} {
		e := multiGroup()
		if inherited {
			e.binding.acl.childDirs = partial
		} else {
			e.binding.acl.root = partial
		}
		if _, ok := reviewGrant(e); ok {
			t.Errorf("accepted directory without rename permission (inherited=%v)", inherited)
		}
	}
}

func TestACLProfile(t *testing.T) {
	for name, change := range map[string]func(*aclProfile){
		"missing":     func(p *aclProfile) { *p = aclProfile{} },
		"revision":    func(p *aclProfile) { p.revision = 0 },
		"type":        func(p *aclProfile) { p.aclType = "posix" },
		"mode":        func(p *aclProfile) { p.mode = "" },
		"inheritance": func(p *aclProfile) { p.inheritance = "" },
		"overlong":    func(p *aclProfile) { p.mode = strings.Repeat("m", 65) },
		"padded":      func(p *aclProfile) { p.inheritance = " value" },
		"case":        func(p *aclProfile) { p.mode = "Mode" },
		"control":     func(p *aclProfile) { p.mode = "a\x00b" },
		"non-ASCII":   func(p *aclProfile) { p.inheritance = "é" },
	} {
		t.Run(name, func(t *testing.T) {
			e := grantFixture()
			change(&e.binding.acl.profile)
			e.expectedProfile = e.binding.acl.profile
			if _, ok := reviewGrant(e); ok {
				t.Fatal("accepted matching invalid profiles")
			}
		})
	}
}

func TestACLProfileDrift(t *testing.T) {
	for name, change := range map[string]func(*aclProfile){
		"mode":        func(p *aclProfile) { p.mode = strings.Repeat("m", 64) },
		"inheritance": func(p *aclProfile) { p.inheritance = "other_2" },
		"revision":    func(p *aclProfile) { p.revision++ },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, b, _ := removalCase(t)
			change(&e.binding.acl.profile)
			if _, ok := reviewGrant(e); ok {
				t.Fatal("accepted unexpected profile")
			}
			e.expectedProfile = e.binding.acl.profile
			if f.grant.matches(e) {
				t.Fatal("stale grant survived profile change")
			}
			var ok bool
			f.grant, ok = reviewGrant(e)
			if !ok || f.matches(e, b.objects) {
				t.Fatal("expected fresh grant with stale samples")
			}
			for i := range b.objects {
				b.objects[i].scope.profile = e.expectedProfile
			}
			b.acl = e.binding.acl
			if !f.matches(e, b.objects) {
				t.Fatal("rejected refreshed samples")
			}
			if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) {
				t.Fatal("accepted old withdrawal profile")
			}
		})
	}
}
