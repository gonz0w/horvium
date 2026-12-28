// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestRestorePreflightSnapshot(t *testing.T) {
	owner, op, f, b, c, src := mixedHistory(t)
	p, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	pin, calls := c.pinned, 0
	c.pinned = func(rev uint64, pins []installationPin) bool {
		calls++
		if _, ok := owner.catalogCapacity(c, src); ok || op.release() || owner.acquire(c.pins[1].scope) != nil {
			t.Fatal("reentry")
		}
		return pin(rev, pins)
	}
	reads, probes := f.reads, f.checks.reads
	passes := 0
	b.dir.duringRead = func(i int) {
		if i == 0 {
			passes++
		}
	}
	rows, ok := owner.restorePreflight(c, src)
	if !ok || len(rows) != 2 || calls != 2 || passes != 2 || f.reads != reads+2 || f.checks.reads != probes || f.dir.events != "" || b.dir.events != "" || !op.cancel(p) {
		t.Fatal("snapshot", rows, calls, passes)
	}
	used := 0
	for _, data := range f.dir.rows {
		used += len(data)
	}
	a := preflightRow{phase: "complete", state: bindingVerified, capacity: remainingHistory(len(f.dir.rows), used)}
	peer := preflightRow{phase: "initial", released: true, failed: checkSelection, capacity: remainingHistory(1, len(b.dir.data))}
	if rows[42] != a || rows[43] != peer {
		t.Fatal("projection", rows)
	}
	rows[42] = preflightRow{}
	if !op.release() {
		t.Fatal("release")
	}
	src = append(src, installationSource{42, f, f.dir})
	c.pinned = pin
	a.released = true
	again, ok := owner.restorePreflight(c, src)
	if !ok || again[42] != a || again[43] != peer || len(owner.held) != 0 {
		t.Fatal("released", again)
	}
}

func TestRestorePreflightStoredConflict(t *testing.T) {
	owner, _, f, b, c, src := mixedHistory(t)
	extendPeer(t, f, b, &c, func(v *savedReview) { v.Path = "/fixture/files/child"; v.Groups[1].Generation++ })
	reads := f.reads
	rows, ok := owner.restorePreflight(c, src)
	if !ok || len(rows) != 2 || f.reads != reads || owner.released[43].count != 2 {
		t.Fatal("stored conflict", rows)
	}
	for id, r := range rows {
		if r.state != bindingNotAssessed || r.failed != "" || r.conflicts != (restoreConflicts{target: true, sharedGroup: true}) || r.released != (id == 43) || r.capacity.fullRecords == 0 {
			t.Fatal(id, r)
		}
	}
	if _, ok := owner.restoreReadiness(c, src); ok {
		t.Fatal("changed standalone readiness")
	}
}

func TestRestorePreflightTerminal(t *testing.T) {
	for _, removed := range []bool{false, true} {
		owner, op, f, c := readinessCase(t, removeAccess)
		if removed {
			p, ok := op.review(removeAccess, 10, f.request.selection)
			if !ok || op.confirm(p) != accessRemoved {
				t.Fatal("removal")
			}
		} else {
			f.extra = true
			if r, ok := op.reconcile(); !ok || r.phase != "suspended" {
				t.Fatal("hold")
			}
		}
		c.pins[0].head = f.dir.pin
		reads, events := f.reads, f.dir.events
		rows, ok := owner.restorePreflight(c, nil)
		r := rows[42]
		if !ok || f.reads != reads || f.dir.events != events || r.failed != "" {
			t.Fatal("effects", r)
		}
		if removed {
			if r.phase != "removed" || r.state != bindingRemoved || r.possibleExposure || r.suspension != (suspensionDetail{}) {
				t.Fatal(r)
			}
		} else if r.phase != "suspended" || r.state != bindingHeld || !r.possibleExposure || r.suspension.Check != failedGrant {
			t.Fatal(r)
		}
	}
}

func TestRestorePreflightCapacity(t *testing.T) {
	for _, room := range []int{1, 2, 3} {
		f, c, src := historyCatalog(t, prepareAccess)
		g, _, _ := historyCatalog(t, rotateAccess)
		r, _, ok := decodeJournal(g.dir.data, 42, g.dir.pin)
		if !ok {
			t.Fatal("record")
		}
		r.Phase, r.Result = "reserved", 0
		for len(f.dir.rows) < maxHistoryRecords-room {
			r.Operation = uint64(len(f.dir.rows))
			f.dir.rows = append(f.dir.rows, encodeJournal(r))
		}
		f.dir.data = f.dir.rows[len(f.dir.rows)-1]
		f.dir.pin = f.dir.head()
		c.pins[0].head = f.dir.pin
		f.pinHistory()
		owner := &operationOwner{requireHistory: true}
		if owner.start(c, src).blocked {
			t.Fatal("start")
		}
		rows, ok := owner.restorePreflight(c, nil)
		row := rows[42]
		if !ok || row.capacity.fullRecords != room || row.preparationShort != (room < 3) || row.changeShort != (room < 2) || f.dir.events != "" {
			t.Fatal("capacity", room, row)
		}
	}
}

func TestRestorePreflightDrift(t *testing.T) {
	for _, mode := range []string{"identity", "history", "recovery", "conflicting history", "conflicting recovery", "session", "missing source"} {
		t.Run(mode, func(t *testing.T) {
			owner, op, f, b, c, src := mixedHistory(t)
			extendPeer(t, f, b, &c, func(v *savedReview) {
				if mode == "conflicting history" || mode == "conflicting recovery" {
					v.Mount = fixtureLocation().mount
				}
			})
			if mode == "missing source" {
				src = nil
			}
			pin, calls := c.pinned, 0
			c.pinned = func(rev uint64, pins []installationPin) bool {
				calls++
				if calls == 2 {
					switch mode {
					case "identity":
						f.extra = true
					case "history", "conflicting history":
						b.dir.rows[1] = "changed"
					case "recovery", "conflicting recovery":
						b.policy.revision++
					case "session":
						f.session.session++
					}
				}
				return pin(rev, pins)
			}
			active, prior := op.historyPin, owner.released[43]
			if rows, ok := owner.restorePreflight(c, src); ok || rows != nil || owner.checking || op.historyPin != active || owner.released[43] != prior || b.dir.opened != b.dir.closed || f.dir.opened != f.dir.closed {
				t.Fatal("partial report or checkpoint", rows)
			}
		})
	}
}

func TestRestorePreflightRollback(t *testing.T) {
	_, c, src := historyCatalog(t, prepareAccess)
	owner := &operationOwner{requireHistory: true}
	start := owner.start(c, src)
	if start.blocked || !start.installations[42].operator.release() {
		t.Fatal("release")
	}
	_, next, sources := historyCatalog(t, rotateAccess)
	rows, ok := owner.restorePreflight(next, sources)
	if !ok || !rows[42].released || rows[42].state != bindingVerified || owner.released[42].count != 4 {
		t.Fatal("extension", rows)
	}
	if rows, ok := owner.restorePreflight(c, src); ok || rows != nil || owner.released[42].count != 4 {
		t.Fatal("rollback")
	}
}
