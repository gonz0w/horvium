// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"maps"
	"slices"
	"testing"
)

func TestRestoreSelectedLifecycle(t *testing.T) {
	owner, active, f, b, c, src := mixedHistory(t)
	p, ok := active.review(rotateAccess, 10, f.request.selection)
	if !ok || !active.cancel(p) || !active.release() {
		t.Fatal("release")
	}
	src = append(src, installationSource{42, f, f.dir})
	prior := owner.released[42]
	selected := []uint64{42}
	reads, probes := f.reads, f.checks.reads
	passes := 0
	b.dir.duringRead = func(i int) {
		if i != 0 {
			return
		}
		passes++
		selected[0] = 43
		if _, _, ok := owner.restoreSelected(c, src, selected); ok || len(owner.held) != 0 || len(owner.released) != 2 {
			t.Fatal("reentry")
		}
	}
	opened, rows, ok := owner.restoreSelected(c, src, selected)
	op := opened[42]
	if !ok || passes != 2 || len(opened) != 1 || op == nil || len(rows) != 2 || rows[42].state != bindingVerified || rows[43].failed != checkSelection || len(owner.held) != 1 || len(owner.released) != 1 || owner.released[43].count != 1 {
		t.Fatal("subset", rows)
	}
	if op == active || op.last != 10 || op.lastAccessRun != prior.lastAccessRun || op.pending != nil || op.confirm(p) != accessRefused || f.reads != reads+2 || f.checks.reads != probes || f.dir.events != "" || b.dir.events != "" {
		t.Fatal("continuity or effects")
	}
	b.dir.duringRead = nil
	rows[42] = readinessReport{}
	delete(opened, 42)
	if _, ok := op.review(rotateAccess, 10, f.request.selection); ok {
		t.Fatal("replay")
	}
	f.approved.operation = 11
	fresh, ok := op.review(rotateAccess, 11, f.request.selection)
	if !ok {
		t.Fatal("fresh review")
	}
	if _, _, ok := owner.restoreSelected(c, src[:1], []uint64{43}); ok || !op.cancel(fresh) {
		t.Fatal("pending review")
	}
	if _, ok := owner.reopenReleased(c, src[:1]); !ok {
		t.Fatal("independent recovery")
	}
}

func TestRestoreSelectedAtomicity(t *testing.T) {
	for _, mode := range []string{"empty", "zero", "unknown", "duplicate", "active", "unverified peer", "source", "overlap", "binding", "session", "recovery", "history", "late bytes", "late membership", "extension"} {
		t.Run(mode, func(t *testing.T) {
			owner, op, f, b, c, src := mixedHistory(t)
			extendPeer(t, f, b, &c, func(v *savedReview) {
				if mode == "overlap" {
					v.Path = "/fixture/files/child"
				}
			})
			if mode != "active" {
				if !op.release() {
					t.Fatal("release")
				}
				src = append(src, installationSource{42, f, f.dir})
			}
			ids := []uint64{42}
			switch mode {
			case "empty":
				ids = nil
			case "zero":
				ids[0] = 0
			case "unknown":
				ids[0] = 44
			case "duplicate":
				ids = append(ids, 42)
			case "unverified peer":
				ids = append(ids, 43)
			case "source":
				src = src[1:]
			}
			pin, calls := c.pinned, 0
			c.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if calls == 2 {
					switch mode {
					case "binding":
						f.inventory.revision++
					case "session":
						b.session.session++
					case "recovery":
						b.policy.revision++
					case "history":
						f.permit.digest[0]++
					case "late bytes":
						b.dir.rows[1] = "changed"
					}
				}
				return pin(rev, p)
			}
			reads := f.reads
			if mode == "late membership" {
				b.dir.duringRead = func(i int) {
					if i == 0 && f.reads == reads+2 {
						f.members.users[0].enabled = false
					}
				}
			}
			held, released := maps.Clone(owner.held), maps.Clone(owner.released)
			opened, rows, ok := owner.restoreSelected(c, src, ids)
			if owner.checking || f.dir.opened != f.dir.closed || b.dir.opened != b.dir.closed {
				t.Fatal("leak")
			}
			if mode == "extension" {
				if !ok || len(opened) != 1 || opened[42] == nil || owner.released[43].count != 2 || rows[43].state != bindingUnverified {
					t.Fatal("retention", rows)
				}
				return
			}
			if ok || opened != nil || rows != nil || !maps.Equal(held, owner.held) || !maps.Equal(released, owner.released) {
				t.Fatal("partial restore", rows)
			}
			if mode == "overlap" && f.reads != reads {
				t.Fatal("collected despite overlap")
			}
			if mode == "unverified peer" {
				if _, _, ok := owner.restoreSelected(c, src, ids[:1]); !ok {
					t.Fatal("subset retry")
				}
			}
		})
	}
}

func TestRestoreSelectedStates(t *testing.T) {
	for _, mode := range []string{"prepare", "matching", "removed", "held"} {
		t.Run(mode, func(t *testing.T) {
			owner, initial, f, c := readinessCase(t, prepareAccess)
			if !initial.release() {
				t.Fatal("initial release")
			}
			want := needsPreparation
			switch mode {
			case "matching":
				f.binding.acl = syntheticGrant().acl
				want = profileMatches
			case "removed", "held":
				var op *localOperator
				_, op, f, c = readinessCase(t, removeAccess)
				if mode == "removed" {
					p, ok := op.review(removeAccess, 10, f.request.selection)
					if !ok || op.confirm(p) != accessRemoved {
						t.Fatal("remove")
					}
					want = bindingRemoved
				} else {
					f.extra = true
					if r, ok := op.reconcile(); !ok || r.phase != "suspended" {
						t.Fatal("hold")
					}
					want = bindingHeld
				}
				c.pins[0].head = f.dir.pin
			}
			src := []installationSource{{42, f, f.dir}}
			prior, events := owner.released[42], f.dir.events
			opened, rows, ok := owner.restoreSelected(c, src, []uint64{42})
			if events != f.dir.events {
				t.Fatal("publication")
			}
			if want == bindingRemoved || want == bindingHeld {
				if ok || opened != nil || rows != nil || owner.released[42] != prior {
					t.Fatal("terminal admission")
				}
				if r, ok := owner.restoreReadiness(c, src); !ok || r[42].state != want {
					t.Fatal("diagnostics", r)
				}
			} else if !ok || opened[42] == nil || rows[42].state != want || !opened[42].release() {
				t.Fatal("preparation", rows)
			}
		})
	}
}

func TestRestoreSelectedActiveClaims(t *testing.T) {
	for _, mode := range []string{"stable", "busy", "ambiguous"} {
		t.Run(mode, func(t *testing.T) {
			owner, op, f, b, c, src := mixedHistory(t)
			extendPeer(t, f, b, &c, func(*savedReview) {})
			opened, ok := owner.reopenReleased(c, src)
			peer := opened[43]
			if !ok || !op.release() {
				t.Fatal("setup")
			}
			claim := peer.guard.claim
			switch mode {
			case "busy":
				peer.mu.Lock()
				defer peer.mu.Unlock()
			case "ambiguous":
				if !claim.stageResources(claim.current) {
					t.Fatal("proposal")
				}
			}
			prior := owner.released[42]
			result, rows, ok := owner.restoreSelected(c, []installationSource{{42, f, f.dir}}, []uint64{42})
			if owner.held[claim] != peer || peer.closed {
				t.Fatal("lost active peer")
			}
			if mode == "stable" {
				if !ok || result[42] == nil || len(result) != 1 || len(rows) != 2 || len(owner.released) != 0 || len(owner.held) != 2 {
					t.Fatal("mixed", rows)
				}
			} else if ok || rows != nil || result != nil || owner.released[42] != prior {
				t.Fatal("unexpected admission")
			}
		})
	}
}

func TestRestoreSelectedProspectiveConflict(t *testing.T) {
	owner, selected, f, _ := readinessCase(t, prepareAccess)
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
	if !selected.release() {
		t.Fatal("release")
	}
	src = append(src, installationSource{42, f, f.dir})
	prior := maps.Clone(owner.released)
	if opened, rows, ok := owner.restoreSelected(c, src, []uint64{42}); ok || opened != nil || rows != nil || !maps.Equal(prior, owner.released) {
		t.Fatal("prospective conflict")
	}
	if rows, ok := owner.restoreReadiness(c, src); !ok || rows[42].failed != checkDedicatedGroup {
		t.Fatal("diagnostic", rows)
	}
}
