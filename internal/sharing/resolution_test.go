// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

// Separate indexes let tests reproduce conflicting forward and reverse
// lookups without reading the host or trusting the grant as the answer.
type testDirectory struct {
	users    map[string]resolvedUser
	uids     map[uint32]resolvedUser
	groups   map[string]groupRef
	gids     map[uint32]groupRef
	members  map[uint32][]uint32
	smbNames map[string]resolvedSamba
	sids     map[string]resolvedSamba
}

func (d *testDirectory) userByName(k string) (resolvedUser, bool) { v, ok := d.users[k]; return v, ok }
func (d *testDirectory) userByUID(k uint32) (resolvedUser, bool)  { v, ok := d.uids[k]; return v, ok }
func (d *testDirectory) effectiveGroups(k uint32) ([]uint32, bool) {
	v, ok := d.members[k]
	return v, ok
}
func (d *testDirectory) groupByName(k string) (groupRef, bool) {
	v, ok := d.groups[k]
	return v, ok
}
func (d *testDirectory) groupByGID(k uint32) (groupRef, bool) { v, ok := d.gids[k]; return v, ok }
func (d *testDirectory) sambaByName(k string) (resolvedSamba, bool) {
	v, ok := d.smbNames[k]
	return v, ok
}
func (d *testDirectory) sambaBySID(k string) (resolvedSamba, bool) { v, ok := d.sids[k]; return v, ok }

const testSID = "S-1-5-21-1-2-3-1101"

func directoryFixture() *testDirectory {
	u := resolvedUser{
		name: "reader", uid: 1001, primary: 2001, shell: "/usr/sbin/nologin",
		generation: 7, enabled: true, fileOnly: true,
	}
	g := groupRef{"files", 2001, 5}
	s := resolvedSamba{
		name: "reader", uid: 1001, sid: testSID, epoch: serviceEpoch{11, 20, 0},
		accountGeneration: 7, credentialGeneration: 2, enabled: true, credentialActive: true, smbOnly: true,
	}
	return &testDirectory{
		users: map[string]resolvedUser{"reader": u}, uids: map[uint32]resolvedUser{1001: u},
		groups: map[string]groupRef{"files": g}, gids: map[uint32]groupRef{2001: g},
		members:  map[uint32][]uint32{1001: {2001}},
		smbNames: map[string]resolvedSamba{"reader": s}, sids: map[string]resolvedSamba{testSID: s},
	}
}

func (e *grantEvidence) refreshService() {
	d := e.effective.(*testDirectory)
	s := d.sids[testSID]
	s.epoch = serviceEpoch{e.lifecycle.service, e.lifecycle.incarnation, e.lifecycle.operation}
	d.sids[testSID], d.smbNames[s.name] = s, s
}

func TestResolutionAgreement(t *testing.T) {
	e := multiGroup()
	d := e.effective.(*testDirectory)
	slices.Reverse(d.members[1001])
	reviewed, ok := reviewGrant(e)
	if !ok || d.members[1001][0] != 3002 {
		t.Fatal("refused or modified reordered set")
	}
	d.members[1001][0] = 4001
	if reviewed.matches(e) || !reviewed.matches(multiGroup()) {
		t.Fatal("review missed drift or retained mutable results")
	}
	e.effective = nil
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted missing directory")
	}
}

func TestResolutionRefusal(t *testing.T) {
	for name, change := range map[string]func(*testDirectory){
		"absent login":  func(d *testDirectory) { delete(d.users, "reader") },
		"absent UID":    func(d *testDirectory) { delete(d.uids, 1001) },
		"changed UID":   func(d *testDirectory) { u := d.users["reader"]; u.uid++; d.users["reader"] = u },
		"alias":         func(d *testDirectory) { u := d.uids[1001]; u.name = "Reader"; d.uids[1001] = u },
		"wrong primary": func(d *testDirectory) { u := d.uids[1001]; u.primary = 3001; d.uids[1001] = u },
		"login shell": func(d *testDirectory) {
			u := d.users["reader"]
			u.shell = "/bin/sh"
			d.users["reader"], d.uids[1001] = u, u
		},
		"no group list":         func(d *testDirectory) { delete(d.members, 1001) },
		"missing primary":       func(d *testDirectory) { d.members[1001] = []uint32{3001, 3002} },
		"extra":                 func(d *testDirectory) { d.members[1001] = append(d.members[1001], 0) },
		"duplicate":             func(d *testDirectory) { d.members[1001][1] = 3002 },
		"oversize":              func(d *testDirectory) { d.members[1001] = make([]uint32, maxGroups+1) },
		"stale primary by name": func(d *testDirectory) { d.groups["files"] = groupRef{"files", 2001, 4} },
		"missing supplementary generation by GID": func(d *testDirectory) { d.gids[3001] = groupRef{"archive", 3001, 0} },
		"unknown group":       func(d *testDirectory) { delete(d.groups, "archive") },
		"unknown GID":         func(d *testDirectory) { delete(d.gids, 2001) },
		"supplementary alias": func(d *testDirectory) { d.gids[3002] = groupRef{"other", 3002, 10} },
		"remapped group":      func(d *testDirectory) { d.groups["files"] = groupRef{"files", 0, 5} },
		"no Samba account":    func(d *testDirectory) { delete(d.smbNames, "reader") },
		"no SID":              func(d *testDirectory) { delete(d.sids, testSID) },
		"SID alias":           func(d *testDirectory) { s := d.sids[testSID]; s.name = "other"; d.sids[testSID] = s },
		"wrong UID mapping":   func(d *testDirectory) { s := d.smbNames["reader"]; s.uid++; d.smbNames["reader"] = s },
		"old instance": func(d *testDirectory) {
			s := d.sids[testSID]
			s.epoch.incarnation--
			d.sids[testSID], d.smbNames["reader"] = s, s
		},
		"other service":   func(d *testDirectory) { s := d.sids[testSID]; s.epoch.service++; d.sids[testSID] = s },
		"stale operation": func(d *testDirectory) { s := d.sids[testSID]; s.epoch.operation++; d.sids[testSID] = s },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, rows := inheritanceCase(t)
			change(e.effective.(*testDirectory))
			if _, ok := reviewGrant(e); ok || f.matches(e, rows) {
				t.Fatal("accepted inconsistent effective mapping")
			}
		})
	}
}

func TestResolutionSID(t *testing.T) {
	for _, bad := range []string{"", "S-1-5-21-1-2-3-01101", "S-1-5-21-1-2-3-1102", "S-1-5-21-0-2-3-1101", "s-1-5-21-1-2-3-1101", testSID + "\x00"} {
		e := grantFixture()
		d := e.effective.(*testDirectory)
		s := d.sids[testSID]
		s.sid = bad
		d.smbNames["reader"], d.sids[bad] = s, s
		if _, ok := reviewGrant(e); ok {
			t.Fatal("accepted divergent SID")
		}
	}
}

func TestResolutionRemoval(t *testing.T) {
	f, e, b, _ := removalCase(t)
	delete(e.effective.(*testDirectory).sids, testSID)
	if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) {
		t.Fatal("accepted removal baseline with missing SID")
	}
}

// A failed lookup may return otherwise plausible partial data.
type incompleteGroups struct{ identityView }

func (v incompleteGroups) effectiveGroups(uid uint32) ([]uint32, bool) {
	ids, _ := v.identityView.effectiveGroups(uid)
	return ids, false
}
func TestResolutionIncomplete(t *testing.T) {
	e := multiGroup()
	e.effective = incompleteGroups{e.effective}
	if _, ok := reviewGrant(e); ok {
		t.Fatal("failed lookup accepted despite incomplete status")
	}
}

// Summary eligibility and the credential owner still report a valid grant.
// Even two agreeing lookups must independently match the reviewed binding.
func TestResolutionEligibility(t *testing.T) {
	for name, change := range map[string]func(*resolvedUser, *resolvedSamba){
		"disabled local user":    func(u *resolvedUser, _ *resolvedSamba) { u.enabled = false },
		"not file only":          func(u *resolvedUser, _ *resolvedSamba) { u.fileOnly = false },
		"local reassignment":     func(u *resolvedUser, _ *resolvedSamba) { u.generation++ },
		"disabled Samba user":    func(_ *resolvedUser, s *resolvedSamba) { s.enabled = false },
		"Samba reassignment":     func(_ *resolvedUser, s *resolvedSamba) { s.accountGeneration++ },
		"inactive credential":    func(_ *resolvedUser, s *resolvedSamba) { s.credentialActive = false },
		"unscoped credential":    func(_ *resolvedUser, s *resolvedSamba) { s.smbOnly = false },
		"unknown credential":     func(_ *resolvedUser, s *resolvedSamba) { s.credentialGeneration = 0 },
		"unreviewed replacement": func(_ *resolvedUser, s *resolvedSamba) { s.credentialGeneration++ },
		"matching reassignment":  func(u *resolvedUser, s *resolvedSamba) { u.generation++; s.accountGeneration++ },
	} {
		for _, direction := range []string{"forward", "reverse", "both"} {
			t.Run(name+"/"+direction, func(t *testing.T) {
				f, e, before, _ := removalCase(t)
				d := e.effective.(*testDirectory)
				u, s := d.users["reader"], d.smbNames["reader"]
				change(&u, &s)
				if direction != "reverse" {
					d.users["reader"], d.smbNames["reader"] = u, s
				}
				if direction != "forward" {
					d.uids[1001], d.sids[testSID] = u, s
				}
				if _, ok := reviewGrant(e); ok || f.matches(e, before.objects) {
					t.Fatal("accepted ineligible effective account or credential")
				}
				if e.lifecycle.beginRemoval(7, f, e, before, testTarget(e.lifecycle)) || e.lifecycle.phase != reconcile {
					t.Fatal("accepted stale baseline for removal")
				}
			})
		}
	}
}
