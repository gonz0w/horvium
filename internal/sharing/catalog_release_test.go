// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"maps"
	"testing"
)

func TestCatalogReleaseLifecycle(t *testing.T) {
	owner, a, f, b, c, src := mixedHistory(t)
	opened, ok := owner.reopenReleased(c, src)
	if !ok {
		t.Fatal("setup")
	}
	peer := opened[43]
	p, ok := a.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	selectPeer := []*localOperator{peer}
	reads, probes := f.reads, f.checks.reads
	passes := 0
	b.dir.duringRead = func(i int) {
		if i != 0 {
			return
		}
		passes++
		selectPeer[0] = a
		if a.cancel(p) || peer.release() || owner.releaseSelected(c, nil, selectPeer) || owner.acquire(c.pins[1].scope) != nil || len(owner.held) != 2 || len(owner.released) != 0 {
			t.Fatal("reentry")
		}
	}
	if !owner.releaseSelected(c, nil, selectPeer) || passes != 2 || !peer.closed || a.closed || !a.cancel(p) || len(owner.released) != 1 || len(owner.held) != 1 {
		t.Fatal("subset", passes)
	}
	b.dir.duringRead = nil
	if owner.releaseSelected(c, src, []*localOperator{peer}) || !owner.releaseSelected(c, src, []*localOperator{a}) || len(owner.held) != 0 || len(owner.released) != 2 || f.reads != reads || f.checks.reads != probes || f.dir.events != "" || b.dir.events != "" {
		t.Fatal("mixed release")
	}
	prior := owner.released[42]
	src = append(src, installationSource{42, f, f.dir})
	again, ok := owner.reopenReleased(c, src)
	next := again[42]
	if !ok || next == nil || next == a || next.last != 10 || prior.lastAccessRun == 0 || next.lastAccessRun != prior.lastAccessRun || next.confirm(p) != accessRefused {
		t.Fatal("continuity")
	}
	if _, ok := next.review(rotateAccess, 10, f.request.selection); ok {
		t.Fatal("replay")
	}
	if owner.releaseSelected(c, nil, []*localOperator{a, again[43]}) || !owner.releaseSelected(c, nil, []*localOperator{again[43], next}) || len(owner.held) != 0 || !next.closed || !again[43].closed {
		t.Fatal("full release")
	}
}

func TestCatalogReleaseRefusal(t *testing.T) {
	for _, mode := range []string{"empty", "nil", "duplicate", "foreign", "busy", "pending", "ambiguous", "unresolved", "session", "recovery", "history", "bytes", "pin", "omitted", "head"} {
		t.Run(mode, func(t *testing.T) {
			owner, a, f, b, c, src := mixedHistory(t)
			opened, ok := owner.reopenReleased(c, src)
			if !ok {
				t.Fatal("setup")
			}
			peer := opened[43]
			selected := []*localOperator{peer, a}
			var review operatorReview
			switch mode {
			case "empty":
				selected = nil
			case "nil":
				selected[1] = nil
			case "duplicate":
				selected[1] = peer
			case "foreign":
				_, selected[1], _, _, _, _ = mixedHistory(t)
			case "busy":
				a.mu.Lock()
				defer a.mu.Unlock()
			case "pending":
				review, ok = a.review(rotateAccess, 10, f.request.selection)
				if !ok {
					t.Fatal("preview")
				}
			case "ambiguous":
				if !a.guard.claim.stageResources(a.guard.claim.current) {
					t.Fatal("stage")
				}
			case "unresolved":
				a.local.unresolved.operation = 10
			case "omitted":
				c.pins = c.pins[:1]
			case "head":
				c.pins[0].head[0]++
			}
			pin, calls := c.pinned, 0
			c.pinned = func(rev uint64, pins []installationPin) bool {
				calls++
				if calls == 2 {
					switch mode {
					case "session":
						b.session.session++
					case "recovery":
						f.policy.revision++
					case "history":
						b.permit.digest[0]++
					case "bytes":
						b.dir.rows[0] = "changed"
					case "pin":
						return false
					}
				}
				return pin(rev, pins)
			}
			held, prior := maps.Clone(owner.held), a.historyPin
			if owner.releaseSelected(c, nil, selected) || owner.checking || !maps.Equal(held, owner.held) || len(owner.released) != 0 || a.closed || peer.closed || a.historyPin != prior || f.dir.opened != f.dir.closed || b.dir.opened != b.dir.closed {
				t.Fatal("partial release")
			}
			if mode == "pending" && !a.cancel(review) {
				t.Fatal("lost review")
			}
		})
	}
}

func TestCatalogReleaseCheckpoint(t *testing.T) {
	owner, a, f, b, c, src := mixedHistory(t)
	extendPeer(t, f, b, &c, func(*savedReview) {})
	prior := owner.released[43]
	pin, calls := c.pinned, 0
	c.pinned = func(rev uint64, p []installationPin) bool {
		calls++
		return calls != 2 && pin(rev, p)
	}
	selected := []*localOperator{a}
	if owner.releaseSelected(c, nil, selected) || owner.releaseSelected(c, src, selected) || calls != 2 || owner.released[43] != prior || a.closed {
		t.Fatal("advanced before admission")
	}
	if !owner.releaseSelected(c, src, selected) || owner.released[43].count != 2 || !a.closed {
		t.Fatal("retry")
	}
}

func TestCatalogReleaseTerminalStates(t *testing.T) {
	for _, removed := range []bool{false, true} {
		owner, op, f, c := readinessCase(t, removeAccess)
		if removed {
			p, ok := op.review(removeAccess, 10, f.request.selection)
			if !ok || op.confirm(p) != accessRemoved {
				t.Fatal("remove")
			}
		} else {
			f.extra = true
			if r, ok := op.reconcile(); !ok || r.phase != "suspended" {
				t.Fatal("hold", r)
			}
		}
		c.pins[0].head = f.dir.pin
		if owner.releaseSelected(c, nil, []*localOperator{op}) != removed || op.closed != removed {
			t.Fatal("terminal", removed)
		}
	}
}
