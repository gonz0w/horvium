// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"maps"
	"slices"
	"testing"
)

func TestCatalogReopenMixed(t *testing.T) {
	owner, active, f, b, c, src := mixedHistory(t)
	p, ok := active.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	extendPeer(t, f, b, &c, func(*savedReview) {})
	reads, probes := f.reads, f.checks.reads
	passes := 0
	b.dir.duringRead = func(i int) {
		if i != 0 {
			return
		}
		passes++
		if _, ok := owner.reopenReleased(c, src); ok || owner.acquire(c.pins[1].scope) != nil || active.cancel(p) || len(owner.held) != 1 || len(owner.released) != 1 {
			t.Fatal("reentry")
		}
	}
	opened, ok := owner.reopenReleased(c, src)
	peer := opened[43]
	if !ok || passes != 2 || len(opened) != 1 || peer == nil || len(owner.released) != 0 || len(owner.held) != 2 || f.reads != reads || f.checks.reads != probes || b.dir.events != "" || f.dir.events != "" || !active.cancel(p) {
		t.Fatal("mixed", ok, passes)
	}
	b.dir.duringRead = nil
	if peer.pending != nil || peer.historyPin != b.permit || peer.local.claim != peer.guard.claim || peer.guard.claim.current.target.mount == 0 || peer.guard.claim.current.groups[0].gid == 0 || owner.held[peer.guard.claim] != peer {
		t.Fatal("unbound peer")
	}
	if _, ok := owner.reopenReleased(c, nil); ok {
		t.Fatal("empty reopen")
	}
	if _, ok := owner.catalogHistory(c, nil); !ok || !peer.release() {
		t.Fatal("not usable")
	}
}

func TestCatalogReopenAllReleased(t *testing.T) {
	owner, active, f, _, c, src := mixedHistory(t)
	p, ok := active.review(rotateAccess, 10, f.request.selection)
	if !ok || !active.cancel(p) || !active.release() {
		t.Fatal("release")
	}
	prior := owner.released[42]
	src = append(src, installationSource{42, f, f.dir})
	slices.Reverse(c.pins)
	c.pinned = func(_ uint64, p []installationPin) bool { return slices.Equal(c.pins, p) }
	opened, ok := owner.reopenReleased(c, src)
	next := opened[42]
	if !ok || len(opened) != 2 || next == nil || next == active || prior.lastAccessRun == 0 || next.lastAccessRun != prior.lastAccessRun || next.last != 10 || next.pending != nil || next.confirm(p) != accessRefused {
		t.Fatal("lost continuity", prior)
	}
	if _, ok := next.review(rotateAccess, 10, f.request.selection); ok {
		t.Fatal("replayed operation")
	}
	f.approved.operation = 11
	fresh, ok := next.review(rotateAccess, 11, f.request.selection)
	if !ok || !next.cancel(fresh) || !next.release() || !opened[43].release() {
		t.Fatal("fresh review")
	}
}

func TestCatalogReopenAtomicity(t *testing.T) {
	for _, mode := range []string{"target", "group", "early policy", "late policy", "late history", "late bytes", "session", "pin", "source", "busy", "ambiguous", "all released"} {
		t.Run(mode, func(t *testing.T) {
			owner, op, f, b, c, src := mixedHistory(t)
			extendPeer(t, f, b, &c, func(v *savedReview) {
				switch mode {
				case "target", "all released":
					v.Path = "/fixture/files/sub"
				case "group":
					v.Groups[1].Generation++
				}
			})
			switch mode {
			case "all released":
				if !op.release() {
					t.Fatal("release")
				}
				src = append(src, installationSource{42, f, f.dir})
			case "early policy":
				b.policy.actor++
			case "source":
				src[0].installation = 42
			case "ambiguous":
				if !op.guard.claim.stageResources(op.guard.claim.current) {
					t.Fatal("stage")
				}
			case "busy":
				op.mu.Lock()
				defer op.mu.Unlock()
			}
			pin, calls := c.pinned, 0
			c.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if calls == 2 {
					switch mode {
					case "late policy":
						b.policy.revision++
					case "late history":
						f.permit.digest[0]++
					case "late bytes":
						b.dir.rows[1] = "changed"
					case "session":
						b.session.session++
					case "pin":
						return false
					}
				}
				return pin(rev, p)
			}
			held, released, prior := maps.Clone(owner.held), maps.Clone(owner.released), op.historyPin
			if rows, ok := owner.reopenReleased(c, src); ok || rows != nil || owner.checking || !maps.Equal(owner.held, held) || !maps.Equal(owner.released, released) || op.historyPin != prior || f.dir.opened != f.dir.closed || b.dir.opened != b.dir.closed {
				t.Fatal("partial reopen")
			}
		})
	}
}

func TestCatalogReopenContinuity(t *testing.T) {
	_, initial, original := historyCatalog(t, prepareAccess)
	owner := &operationOwner{requireHistory: true}
	start := owner.start(initial, original)
	if start.blocked || !start.installations[42].operator.release() {
		t.Fatal("release")
	}
	f, c, src := historyCatalog(t, rotateAccess)
	rows, ok := owner.reopenReleased(c, src)
	if !ok || rows[42].historyPin.count != 4 || !rows[42].release() {
		t.Fatal("extension")
	}
	prior := owner.released[42]
	if stale, ok := owner.reopenReleased(initial, original); ok || stale != nil || owner.released[42] != prior {
		t.Fatal("rollback")
	}
	rows, ok = owner.reopenReleased(c, src)
	if !ok || rows[42].historyPin != f.permit {
		t.Fatal("lost checkpoint")
	}
}

func TestCatalogReopenSuspended(t *testing.T) {
	_, initial, original := historyCatalog(t, prepareAccess)
	owner := &operationOwner{requireHistory: true}
	start := owner.start(initial, original)
	if start.blocked || !start.installations[42].operator.release() {
		t.Fatal("release")
	}
	_, other, f, c := readinessCase(t, rotateAccess)
	f.extra = true
	if report, ok := other.reconcile(); !ok || report.phase != "suspended" {
		t.Fatal("hold")
	}
	c.pins[0].head = f.dir.pin
	events, reads := f.dir.events, f.reads
	opened, ok := owner.reopenReleased(c, []installationSource{{42, f, f.dir}})
	op := opened[42]
	if !ok || op == nil || op.local.owner != nil || op.release() || op.local.journal.current.Phase != "suspended" || f.dir.events != events || f.reads != reads {
		t.Fatal("lost hold")
	}
	if _, ok := op.review(rotateAccess, 11, f.request.selection); ok {
		t.Fatal("mutation enabled")
	}
}
