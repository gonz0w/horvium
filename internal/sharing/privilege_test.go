// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func deniedRow(k idKey, generation uint64) privilegeRow {
	return privilegeRow{key: k, generation: generation, denied: hostAdmin | managementAccess | helperAccess | sambaAdmin}
}

func (p *privilegeSnapshot) privileges() privilegeSnapshot { return *p }

type roleFunc func() privilegeSnapshot

func (f roleFunc) privileges() privilegeSnapshot { return f() }

func TestPrivilegeSubstitution(t *testing.T) {
	e := multiGroup()
	p := e.roles.(*privilegeSnapshot)
	slices.Reverse(p.rows)
	if !matchesGrant(grantFixture(), grantFixture()) || !matchesGrant(multiGroup(), e) {
		t.Fatal("rejected complete unordered roles")
	}
	for i, original := range p.rows {
		for _, bit := range []privilege{hostAdmin, managementAccess, helperAccess, sambaAdmin} {
			p.rows[i].denied &^= bit
			if _, ok := reviewGrant(e); ok {
				t.Fatalf("accepted unknown role %d on row %d", bit, i)
			}
			p.rows[i].granted = bit
			if _, ok := reviewGrant(e); ok {
				t.Fatalf("accepted privileged role %d on row %d", bit, i)
			}
			p.rows[i].denied |= bit
			if _, ok := reviewGrant(e); ok {
				t.Fatalf("accepted conflicting role %d on row %d", bit, i)
			}
			p.rows[i] = original
		}
	}
}

func TestPrivilegeEvidence(t *testing.T) {
	for name, change := range map[string]func(*privilegeSnapshot){
		"missing revision":  func(p *privilegeSnapshot) { p.revision = 0 },
		"incomplete":        func(p *privilegeSnapshot) { p.complete = false },
		"missing group":     func(p *privilegeSnapshot) { p.rows = p.rows[:4] },
		"duplicate":         func(p *privilegeSnapshot) { p.rows[3] = p.rows[4] },
		"extra":             func(p *privilegeSnapshot) { p.rows = append(p.rows, p.rows[0]) },
		"mixed namespaces":  func(p *privilegeSnapshot) { p.rows[1].key.uid = 1001 },
		"substituted group": func(p *privilegeSnapshot) { p.rows[2].key.gid++ },
		"stale assignment":  func(p *privilegeSnapshot) { p.rows[3].generation++ },
		"unknown authority": func(p *privilegeSnapshot) { p.rows[0].denied |= 128 },
	} {
		t.Run(name, func(t *testing.T) {
			for _, pass := range []int{1, 2} {
				e := multiGroup()
				p := e.roles.privileges()
				calls := 0
				e.roles = roleFunc(func() privilegeSnapshot {
					calls++
					if calls == pass {
						change(&p)
					}
					return p
				})
				if _, ok := reviewGrant(e); ok || calls != pass {
					t.Fatalf("accepted or missed observation %d", pass)
				}
			}
		})
	}
}

func TestPrivilegeDrift(t *testing.T) {
	for name, change := range map[string]func(*privilegeSnapshot){
		"promotion": func(p *privilegeSnapshot) { p.rows[4].granted = hostAdmin; p.rows[4].denied &^= hostAdmin },
		"revision":  func(p *privilegeSnapshot) { p.revision++ },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			p := e.roles.(*privilegeSnapshot)
			ran := false
			e.effective = lookupHook{e.effective, func() { ran = true; change(p) }}
			if _, ok := reviewGrant(e); ok || !ran {
				t.Fatal("missed change during lookup")
			}
		})
	}
	e := multiGroup()
	e.roles = nil
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted missing policy source")
	}
}

func TestPrivilegeCallbackWithdrawal(t *testing.T) {
	e := multiGroup()
	p := e.roles.privileges()
	calls := 0
	e.roles = roleFunc(func() privilegeSnapshot {
		calls++
		if calls == 2 && !e.lifecycle.begin(7, testTarget(e.lifecycle)) {
			t.Fatal("withdrawal refused")
		}
		return p
	})
	if _, ok := reviewGrant(e); ok || calls != 2 || e.lifecycle.phase != withdrawing {
		t.Fatal("missed withdrawal during last callback")
	}
}

func TestPrivilegeRevision(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	p := e.roles.(*privilegeSnapshot)
	p.revision++
	if f.grant.matches(e) {
		t.Fatal("grant survived policy replacement")
	}
	var ok bool
	f.grant, ok = reviewGrant(e)
	if !ok || f.matches(e, rows) {
		t.Fatal("old samples accepted after new review")
	}
	for i := range rows {
		rows[i].scope.privilegeRevision = p.revision
	}
	if !f.matches(e, rows) {
		t.Fatal("refreshed evidence refused")
	}
}
