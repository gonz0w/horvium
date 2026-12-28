// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestRestoreReadinessLifecycle(t *testing.T) {
	owner, op, f, b, c, src := mixedHistory(t)
	p, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	reads, probes := f.reads, f.checks.reads
	b.dir.duringRead = func(int) {
		if _, ok := owner.restoreReadiness(c, src); ok || owner.acquire(c.pins[1].scope) != nil || op.release() {
			t.Fatal("reentry")
		}
	}
	rows, ok := owner.restoreReadiness(c, src)
	if !ok || len(rows) != 2 || rows[42].state != bindingVerified || rows[43] != (readinessReport{phase: "initial", failed: checkSelection}) || f.reads != reads+2 || f.checks.reads != probes || f.dir.events != "" || b.dir.events != "" || !op.cancel(p) {
		t.Fatal("mixed assessment", rows)
	}
	b.dir.duringRead = nil
	if !op.release() {
		t.Fatal("release")
	}
	src = append(src, installationSource{42, f, f.dir})
	slices.Reverse(c.pins)
	c.pinned = func(_ uint64, p []installationPin) bool { return slices.Equal(p, c.pins) }
	previous := rows[42]
	rows[42] = readinessReport{}
	again, ok := owner.restoreReadiness(c, src)
	if !ok || again[42] != previous || len(owner.held) != 0 || len(owner.released) != 2 {
		t.Fatal("released", again)
	}
	if _, ok := owner.open(fixtureScope(f.recoveryFixture), f, f.dir, f.dir.pin); !ok {
		t.Fatal("reactivated")
	}
}

func TestRestoreReadinessStoredConflict(t *testing.T) {
	owner, _, f, b, c, src := mixedHistory(t)
	extendPeer(t, f, b, &c, func(v *savedReview) { v.Path = "/fixture/files/child" })
	prior, reads := owner.released[43], f.reads
	if rows, ok := owner.restoreReadiness(c, src); ok || rows != nil || f.reads != reads || owner.released[43] != prior {
		t.Fatal("admitted overlap")
	}
	if conflicts, ok := owner.restoreAssessment(c, src); !ok || !conflicts[42].target || !conflicts[43].target {
		t.Fatal("lost diagnostic")
	}
}

func TestRestoreReadinessExtension(t *testing.T) {
	for _, mode := range []string{"stable", "revision", "membership", "history", "recovery", "head", "source", "catalog", "session"} {
		t.Run(mode, func(t *testing.T) {
			_, c, src := historyCatalog(t, prepareAccess)
			owner := &operationOwner{requireHistory: true}
			start := owner.start(c, src)
			if start.blocked || !start.installations[42].operator.release() {
				t.Fatal("release")
			}
			prior := owner.released[42]
			g, next, sources := historyCatalog(t, rotateAccess)
			reads := g.reads
			pin := next.pinned
			calls := 0
			next.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if calls == 2 {
					switch mode {
					case "revision":
						g.inventory.revision++
					case "history":
						g.permit.policy.revision++
					case "recovery":
						g.policy.revision++
					case "catalog":
						return false
					case "session":
						g.session.session++
					}
				}
				return pin(rev, p)
			}
			switch mode {
			case "head":
				next.pins[0].head[0]++
			case "source":
				sources = nil
			case "membership":
				g.dir.duringRead = func(i int) {
					if i == 0 && g.reads == reads+2 {
						g.members.users[0].enabled = false
					}
				}
			}
			rows, ok := owner.restoreReadiness(next, sources)
			if owner.checking || g.dir.opened != g.dir.closed || g.dir.events != "" {
				t.Fatal("inspection leaked")
			}
			if mode == "stable" {
				if !ok || rows[42].state != bindingVerified || owner.released[42].count != 4 {
					t.Fatal("extension", rows)
				}
				if _, ok := owner.restoreReadiness(c, src); ok {
					t.Fatal("rollback")
				}
			} else if ok || rows != nil || owner.released[42] != prior {
				t.Fatal("partial assessment", rows)
			}
		})
	}
}

func TestRestoreReadinessReleasedClaim(t *testing.T) {
	owner, _, f, active := readinessCase(t, prepareAccess)
	c, _, _, other := startupCase(f.recoveryFixture)
	scope := &c.pins[1].scope
	scope.intent.group = groupRef{"ARCHIVE", 4000, 1}
	c.pinned = func(_ uint64, p []installationPin) bool { return slices.Equal(p, c.pins) }
	g, _, _ := historyCatalog(t, prepareAccess)
	b := g.historyFixture
	b.dir = &historyDirectoryFixture{memoryDirectory: other, rows: []string{other.data}}
	b.pinHistory()
	src := []installationSource{{43, catalogPeer{b}, peerHistoryDirectory{b.dir}}}
	peer, ok := owner.open(*scope, src[0].backend, src[0].directory, other.pin)
	if !ok || !peer.release() {
		t.Fatal("peer")
	}
	before, ok := owner.permissionReadiness(active)
	if !ok || before[42].state != needsPreparation {
		t.Fatal("active comparison")
	}
	rows, ok := owner.restoreReadiness(c, src)
	if !ok || rows[42] != (readinessReport{phase: "initial", failed: checkDedicatedGroup}) {
		t.Fatal("missed prospective conflict", rows)
	}
	after, ok := owner.permissionReadiness(active)
	if !ok || after[42] != before[42] {
		t.Fatal("changed live claims")
	}
}

func TestRestoreReadinessTerminalStates(t *testing.T) {
	for _, removed := range []bool{false, true} {
		owner, op, f, c := readinessCase(t, removeAccess)
		want := readinessReport{phase: "suspended", state: bindingHeld}
		if removed {
			p, ok := op.review(removeAccess, 10, f.request.selection)
			if !ok || op.confirm(p) != accessRemoved {
				t.Fatal("remove")
			}
			want = readinessReport{phase: "removed", state: bindingRemoved}
		} else {
			f.extra = true
			if r, ok := op.reconcile(); !ok || r.phase != "suspended" {
				t.Fatal("hold", r)
			}
		}
		c.pins[0].head = f.dir.pin
		reads, events, probes := f.reads, f.dir.events, f.checks.reads
		rows, ok := owner.restoreReadiness(c, nil)
		if !ok || rows[42] != want || f.reads != reads || f.dir.events != events || f.checks.reads != probes {
			t.Fatal("terminal", rows)
		}
	}
}
