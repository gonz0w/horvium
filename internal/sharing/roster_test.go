// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func fixtureGroupDigest() [32]byte {
	return assignmentDigest(2001, []groupRef{{"files", 2001, 5}, {"archive", 3001, 9}, {"photos", 3002, 10}})
}

func grantFixture() grantEvidence {
	s := syntheticGrant()
	primary := groupRef{s.group.group, s.group.gid, s.group.groupGeneration}
	r := roster{complete: true, principal: s.user, primary: primary,
		primaryRecords: []primaryRecord{{s.user, primary}},
		groups:         []groupRecord{{group: primary, qualified: true}}}
	return grantEvidence{target: fixtureTarget(s.acl), expectedProfile: fixtureProfile(), inventory: targetInventory{
		revision: 9, complete: true, mounts: []mountRecord{{41, 42, 31, 32, "/fixture/files"}},
	}, roles: &privilegeSnapshot{revision: 8, complete: true, rows: []privilegeRow{
		deniedRow(idKey{uid: s.user.uid}, s.user.generation),
		deniedRow(idKey{sid: s.user.sid}, s.user.generation),
		deniedRow(idKey{gid: primary.gid}, primary.generation),
	}}, binding: s, roster: r, effective: directoryFixture(),
		source:    &publicRecords{passwd: "reader:*:1001:2001::/nonexistent:/usr/sbin/nologin\n", group: "files:*:2001:\n", complete: true},
		lifecycle: &credentialLifecycle{binding: s.secretBinding, service: 11, incarnation: 20, phase: activeCredential},
		history: idHistory{revision: 1, complete: true, records: []idRecord{
			newIDRecord(idKey{uid: s.user.uid}, s.user.generation),
			newIDRecord(idKey{sid: s.user.sid}, s.user.generation),
			newIDRecord(idKey{gid: primary.gid}, primary.generation),
		}}}
}

func (e *grantEvidence) addGroup(g groupRef) {
	roles := e.roles.(*privilegeSnapshot)
	roles.rows = append(roles.rows, deniedRow(idKey{gid: g.gid}, g.generation))
	d := e.effective.(*testDirectory)
	d.groups[g.name] = g
	d.gids[g.gid] = d.groups[g.name]
	d.members[1001] = append(d.members[1001], g.gid)
	e.records().group += fmt.Sprintf("%s:*:%d:%s\n", g.name, g.gid, e.binding.user.name)
	e.history.records = append(e.history.records, newIDRecord(idKey{gid: g.gid}, g.generation))
	e.roster.supplementary = append(e.roster.supplementary, g)
	e.roster.groups = append(e.roster.groups, groupRecord{g, true, []account{e.binding.user}})
}

func multiGroup() grantEvidence {
	e := grantFixture()
	e.addGroup(groupRef{"archive", 3001, 9})
	e.addGroup(groupRef{"photos", 3002, 10})
	return e
}

func TestRosterMembership(t *testing.T) {
	e := grantFixture()
	if !matchesGrant(e, e) {
		t.Fatal("sole primary member rejected")
	}
	a, b := multiGroup(), multiGroup()
	slices.Reverse(b.roster.groups)
	slices.Reverse(b.roster.supplementary)
	if !matchesGrant(a, b) {
		t.Fatal("order changed the result")
	}
	if b.roster.groups[0].group.gid != 3002 || b.roster.supplementary[0].gid != 3002 {
		t.Fatal("mutated evidence")
	}

	// The dedicated group is now supplementary, with an independent primary.
	r := &a.roster
	r.primary, r.supplementary[0] = r.supplementary[0], r.primary
	r.primaryRecords[0].primary = r.primary
	r.groups[0].supplementary, r.groups[1].supplementary = r.groups[1].supplementary, nil
	g := &a.binding.group
	g.primaryGID = r.primary.gid
	g.primaryCount, g.supplementaryCount, g.supplementary = 0, 1, true
	d := a.effective.(*testDirectory)
	user := d.uids[1001]
	user.primary = 3001
	d.users["reader"], d.uids[1001] = user, user
	a.records().passwd = "reader:*:1001:3001::/nonexistent:/usr/sbin/nologin\n"
	a.records().group = "files:*:2001:reader\narchive:*:3001:\nphotos:*:3002:reader\n"
	if !matchesGrant(a, a) {
		t.Fatal("sole supplementary member rejected")
	}
	reviewed, ok := reviewGrant(a)
	id := reviewed.fileIdentity(77)
	if !ok || id.primary != 3001 || id.count != 3 || id.groups != ([maxGroups]uint32{2001, 3001, 3002}) {
		t.Fatal("supplementary grant lost primary GID")
	}
	extra := a.binding.user
	extra.uid++
	r.groups[0].supplementary = append(r.groups[0].supplementary, extra)
	if matchesGrant(a, a) {
		t.Fatal("accepted extra dedicated group member")
	}
	r.groups[0].supplementary = r.groups[0].supplementary[:1]
	r.primaryRecords = append(r.primaryRecords, primaryRecord{extra, r.supplementary[0]})
	if matchesGrant(a, a) {
		t.Fatal("accepted hidden primary member")
	}
}

func TestRosterInvalid(t *testing.T) {
	for name, change := range map[string]func(*roster){
		"incomplete":             func(r *roster) { r.complete = false },
		"wrong principal":        func(r *roster) { r.principal.generation++ },
		"absent primary":         func(r *roster) { r.primaryRecords = nil },
		"duplicate primary":      func(r *roster) { r.primaryRecords = append(r.primaryRecords, r.primaryRecords[0]) },
		"primary alias":          func(r *roster) { r.primaryRecords[0].user.name = "alias" },
		"different SID":          func(r *roster) { r.primaryRecords[0].user.sid.rid++ },
		"primary disagreement":   func(r *roster) { r.primaryRecords[0].primary.gid++ },
		"unqualified primary":    func(r *roster) { r.groups[0].qualified = false },
		"unqualified secondary":  func(r *roster) { r.groups[1].qualified = false },
		"also supplementary":     func(r *roster) { r.groups[0].supplementary = []account{r.principal} },
		"missing reverse":        func(r *roster) { r.groups[1].supplementary = nil },
		"stale user":             func(r *roster) { r.groups[1].supplementary[0].generation++ },
		"other member":           func(r *roster) { r.groups[1].supplementary[0].uid++ },
		"duplicate member":       func(r *roster) { r.groups[1].supplementary = append(r.groups[1].supplementary, r.principal) },
		"missing user direction": func(r *roster) { r.supplementary = r.supplementary[:1] },
		"missing roster":         func(r *roster) { r.groups = r.groups[:2] },
		"duplicate roster":       func(r *roster) { r.groups[2] = r.groups[1] },
		"duplicate user group":   func(r *roster) { r.supplementary[1] = r.supplementary[0] },
		"stale group":            func(r *roster) { r.groups[1].group.generation++ },
		"GID alias":              func(r *roster) { r.groups[1].group.gid = r.primary.gid; r.supplementary[0] = r.groups[1].group },
		"name alias":             func(r *roster) { r.groups[1].group.name = r.primary.name; r.supplementary[0] = r.groups[1].group },
		"unset generation":       func(r *roster) { r.groups[1].group.generation = 0; r.supplementary[0] = r.groups[1].group },
		"root group":             func(r *roster) { r.groups[1].group.gid = 0; r.supplementary[0] = r.groups[1].group },
		"padded group":           func(r *roster) { r.groups[1].group.name = " x"; r.supplementary[0] = r.groups[1].group },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			change(&e.roster)
			if matchesGrant(e, e) || matchesGrant(e, multiGroup()) || matchesGrant(multiGroup(), e) {
				t.Fatal("accepted inconsistent evidence")
			}
		})
	}
}

func TestRosterBinding(t *testing.T) {
	a, b := multiGroup(), multiGroup()
	b.roster.groups[1].group.generation++
	b.history.records[3].generation++
	b.roles.(*privilegeSnapshot).rows[3].generation++
	b.roster.supplementary[0] = b.roster.groups[1].group
	d := b.effective.(*testDirectory)
	d.groups["archive"], d.gids[3001] = b.roster.supplementary[0], b.roster.supplementary[0]
	if !matchesGrant(b, b) || matchesGrant(a, b) {
		t.Fatal("missed unrelated group replacement with unchanged summary")
	}
	if matchesGrant(a, grantFixture()) {
		t.Fatal("missing groups despite unchanged summary")
	}
	for name, change := range map[string]func(*observation){
		"wrong dedicated generation": func(s *observation) { s.group.groupGeneration++ },
		"wrong dedicated name":       func(s *observation) { s.group.group = "wrong" },
		"unlisted dedicated group": func(s *observation) {
			s.group.gid++
			s.acl.groupGID++
			s.group.primaryCount = 0
			s.group.supplementaryCount = 1
			s.group.supplementary = true
		},
		"wrong credential": func(s *observation) { s.secretBinding.subject.uid++ },
		"unsafe ACL":       func(s *observation) { s.acl.other = writeFile },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			change(&e.binding)
			if matchesGrant(e, e) {
				t.Fatal("bypassed binding check")
			}
		})
	}
}

func TestRosterLimits(t *testing.T) {
	e := grantFixture()
	for i := 1; i < maxGroups; i++ {
		e.addGroup(groupRef{fmt.Sprintf("group%d", i), uint32(4000 + i), 1})
	}
	d := e.effective.(*testDirectory)
	e.roster.groups[1].group.name = strings.Repeat("x", maxNameBytes)
	e.records().group = strings.Replace(e.records().group, "group1:", e.roster.groups[1].group.name+":", 1)
	name := e.roster.groups[1].group.name
	d.groups[name] = groupRef{name, 4001, 1}
	d.gids[4001] = d.groups[name]
	e.roster.supplementary[0] = e.roster.groups[1].group
	if !matchesGrant(e, e) {
		t.Fatal("limit rejected")
	}
	reviewed, ok := reviewGrant(e)
	id := reviewed.fileIdentity(77)
	if !ok || id.count != maxGroups || id.groups[0] != 2001 || id.groups[maxGroups-1] != 4000+maxGroups-1 {
		t.Fatal("truncated session groups")
	}
	e.roster.groups[1].group.name += "x"
	e.records().group = strings.Replace(e.records().group, "\nx", "\nxx", 1)
	e.roster.supplementary[0] = e.roster.groups[1].group
	if matchesGrant(e, e) {
		t.Fatal("oversized name accepted")
	}
	e.records().group = strings.Replace(e.records().group, e.roster.groups[1].group.name+":", "ok:", 1)
	e.roster.groups[1].group.name = "ok"
	d.groups["ok"] = groupRef{"ok", 4001, 1}
	d.gids[4001] = d.groups["ok"]
	e.roster.supplementary[0] = e.roster.groups[1].group
	e.addGroup(groupRef{"extra", 5000, 1})
	if matchesGrant(e, e) {
		t.Fatal("oversized roster accepted")
	}
}

func matchesGrant(a, b grantEvidence) bool {
	reviewed, ok := reviewGrant(a)
	return ok && reviewed.matches(b)
}

func TestRosterSnapshot(t *testing.T) {
	e := multiGroup()
	reviewed, ok := reviewGrant(e)
	if !ok {
		t.Fatal("valid review refused")
	}
	e.roster.supplementary[0].generation++
	e.history.records[3].generation++
	e.roster.groups[1].group = e.roster.supplementary[0]
	if reviewed.matches(e) || !reviewed.matches(multiGroup()) {
		t.Fatal("review retained mutable input")
	}
}

func TestRosterAccountNameLimit(t *testing.T) {
	for _, size := range []int{maxNameBytes, maxNameBytes + 1} {
		e := grantFixture()
		u := e.binding.user
		u.name = strings.Repeat("a", size)
		e.binding.user, e.binding.secretBinding.subject, e.binding.group.member = u, u, u
		e.roster.principal, e.roster.primaryRecords[0].user = u, u
		e.lifecycle.binding.subject = u
		d := e.effective.(*testDirectory)
		user := d.uids[1001]
		user.name = u.name
		d.users[u.name], d.uids[1001] = user, user
		smb := d.sids[testSID]
		smb.name = u.name
		d.smbNames[u.name], d.sids[testSID] = smb, smb
		e.records().passwd = strings.Replace(e.records().passwd, "reader", u.name, 1)
		if matchesGrant(e, e) != (size == maxNameBytes) {
			t.Fatalf("unexpected result for %d bytes", size)
		}
	}
}

// The roster, privileges and history can all advance while the effective
// directory still reports the previous assignment of the same name and GID.
func TestGroupAssignmentLookup(t *testing.T) {
	e := multiGroup()
	e.roster.groups[1].group.generation++
	e.history.records[3].generation++
	e.roles.(*privilegeSnapshot).rows[3].generation++
	e.roster.supplementary[0] = e.roster.groups[1].group
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted stale group lookup indexes")
	}
}

func TestGroupAssignmentScope(t *testing.T) {
	f, e, b, _ := removalCase(t)
	e.addGroup(groupRef{"other", 3003, 11})
	var ok bool
	f.grant, ok = reviewGrant(e)
	if !ok {
		t.Fatal("refused fresh grant")
	}
	if f.matches(e, b.objects) {
		t.Fatal("accepted ACL samples from a different group set")
	}
	for i := range b.objects {
		b.objects[i].scope.groupDigest = f.grant.groupDigest
	}
	slices.Reverse(e.roster.supplementary)
	if !f.matches(e, b.objects) {
		t.Fatal("rejected refreshed samples after group reorder")
	}
	if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) {
		t.Fatal("accepted stale group evidence for removal")
	}
}

func TestAssignmentDigest(t *testing.T) {
	groups := []groupRef{{"files", 2001, 5}, {"archive", 3001, 9}}
	want := assignmentDigest(2001, groups)
	if assignmentDigest(3001, groups) == want {
		t.Fatal("primary role lost")
	}
	for _, other := range []groupRef{{"other", 3001, 9}, {"archive", 3002, 9}, {"archive", 3001, 10}} {
		groups[1] = other
		if assignmentDigest(2001, groups) == want {
			t.Fatal("group substitution missed")
		}
	}
}
