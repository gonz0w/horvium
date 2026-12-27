// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"slices"
	"testing"
)

func membershipFixture() membershipInventory {
	return membershipInventory{complete: true, local: true,
		users:         []resolvedUser{directoryFixture().users["reader"], {name: "other", uid: 1010, primary: 3001, generation: 4}},
		groups:        []groupRef{{"files", 2001, 5}, {"archive", 3001, 9}, {"photos", 3002, 10}},
		supplementary: []membershipEdge{{1001, 3001}, {1001, 3002}, {1010, 3002}}}
}

func TestMembershipInventorySelection(t *testing.T) {
	for name, alter := range map[string]func(*membershipInventory){
		"disabled":             func(m *membershipInventory) { m.users[0].enabled = false },
		"incomplete":           func(m *membershipInventory) { m.complete = false },
		"nonlocal":             func(m *membershipInventory) { m.local = false },
		"user alias":           func(m *membershipInventory) { m.users[1].name = "Reader" },
		"uid alias":            func(m *membershipInventory) { m.users[1].uid = 1001 },
		"group alias":          func(m *membershipInventory) { m.groups = append(m.groups, groupRef{"Files", 4001, 2}) },
		"gid alias":            func(m *membershipInventory) { m.groups = append(m.groups, groupRef{"extra", 2001, 2}) },
		"hidden primary":       func(m *membershipInventory) { m.users[1].primary = 2001 },
		"hidden supplementary": func(m *membershipInventory) { m.supplementary[2].gid = 2001 },
		"duplicate edge":       func(m *membershipInventory) { m.supplementary = append(m.supplementary, m.supplementary[0]) },
		"primary repeated":     func(m *membershipInventory) { m.supplementary = append(m.supplementary, membershipEdge{1001, 2001}) },
		"unknown primary":      func(m *membershipInventory) { m.users[1].primary = 4001 },
		"unknown user":         func(m *membershipInventory) { m.supplementary[2].uid = 4001 },
		"unknown group":        func(m *membershipInventory) { m.supplementary[2].gid = 4001 },
		"missing group":        func(m *membershipInventory) { m.supplementary = m.supplementary[1:] },
		"extra group": func(m *membershipInventory) {
			m.groups = append(m.groups, groupRef{"extra", 4001, 2})
			m.supplementary = append(m.supplementary, membershipEdge{1001, 4001})
		},
		"group replacement": func(m *membershipInventory) { m.groups[2].generation++ },
		"user replacement":  func(m *membershipInventory) { m.users[0].generation++ },
		"shell":             func(m *membershipInventory) { m.users[0].shell = "/bin/sh" },
		"primary swap":      func(m *membershipInventory) { m.users[0].primary = 3001; m.supplementary[0].gid = 2001 },
	} {
		t.Run(name, func(t *testing.T) {
			f, s := localCase()
			alter(&f.members)
			p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
			if !ok {
				t.Fatal("open")
			}
			if _, ok := p.selectLocal(1, s); ok || f.store.writes != 0 || f.steps != "" {
				t.Fatal("accepted inconsistent membership")
			}
		})
	}
}

func TestMembershipInventoryLimits(t *testing.T) {
	f, s := localCase()
	m := &f.members
	for len(m.users) < 256 {
		n := len(m.users)
		m.users = append(m.users, resolvedUser{name: fmt.Sprintf("u%d", n), uid: uint32(4000 + n), primary: 3001, generation: 1})
	}
	for len(m.groups) < 256 {
		n := len(m.groups)
		m.groups = append(m.groups, groupRef{fmt.Sprintf("g%d", n), uint32(5000 + n), 1})
	}
	for _, g := range m.groups[3:65] {
		m.supplementary = append(m.supplementary, membershipEdge{1010, g.gid})
	}
	slices.Reverse(m.users)
	slices.Reverse(m.groups)
	slices.Reverse(m.supplementary)
	check := func(want bool) {
		t.Helper()
		p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		if _, ok := p.selectLocal(1, s); ok != want {
			t.Fatalf("selection = %v", ok)
		}
	}
	check(true)
	m.users = append(m.users, resolvedUser{name: "last", uid: 9000, primary: 3001, generation: 1})
	check(false)
	m.users = m.users[:256]
	m.groups = append(m.groups, groupRef{"last", 9000, 1})
	check(false)
	m.groups = m.groups[:256]
	m.supplementary = append(m.supplementary, membershipEdge{1010, 5065})
	check(false)
}

func TestMembershipInventoryContinuity(t *testing.T) {
	f, s := localCase()
	p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	r, ok := p.selectLocal(9, s)
	if !ok {
		t.Fatal("preview")
	}
	f.during = func(n int) {
		if n == 3 {
			f.members.users[1].primary = 2001
		}
	}
	if p.apply(r) != permissionUncertain || f.steps != "" {
		t.Fatal("changed permissions after hidden member arrived")
	}
	restart, ok := openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok || restart.inspect(9) != permissionUnknown {
		t.Fatal("unsafe recovery")
	}
	f.members = membershipFixture()
	if restart.inspect(9) != permissionPrior {
		t.Fatal("failed to recognize unchanged permissions")
	}
	p, f, s = completedLocal(t, true)
	f.effective = lookupHook{f.effective, func() { f.members.supplementary[2].gid = 2001 }}
	if _, ok := p.establishedGrant(9, s); ok {
		t.Fatal("missed membership drift during lookup")
	}
}

func TestMembershipInventorySystemUser(t *testing.T) {
	f, s := localCase()
	f.members.users = append(f.members.users, resolvedUser{name: "root", generation: 1})
	f.members.groups = append(f.members.groups, groupRef{"wheel", 0, 1})
	p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	r, ok := p.selectLocal(9, s)
	if !ok {
		t.Fatal("unrelated system user prevented selection")
	}
	head, writes := f.store.head(), f.store.writes
	f.members.supplementary = append(f.members.supplementary, membershipEdge{0, 2001})
	if p.apply(r) != permissionRefused || f.store.head() != head || f.store.writes != writes || f.steps != "" {
		t.Fatal("missed system member before intent")
	}
}
