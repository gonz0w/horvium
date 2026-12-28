// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"strings"
	"testing"
)

// Repeated reservations use legal wide names whose JSON escapes count
// toward the aggregate limit. The number of records stays well below 256.
func largeHistory(t *testing.T, slots int) (*localOperator, *admittedHistory, startupCatalog, int) {
	t.Helper()
	f, c, _ := historyCatalog(t, prepareAccess)
	g, _, _ := historyCatalog(t, rotateAccess)
	r, _, ok := decodeJournal(g.dir.data, 42, g.dir.pin)
	if !ok {
		t.Fatal("record")
	}
	r.Phase, r.Result = "reserved", 0
	for n := len(r.Review.Groups); n < maxGroups; n++ {
		r.Review.Groups = append(r.Review.Groups, savedGroup{fmt.Sprintf("%d%s", n, strings.Repeat("<", 250)), uint32(5000 + n), 1})
	}
	d := f.dir
	remaining := maxHistoryBytes - len(d.rows[0])
	for remaining >= (slots+1)*maxJournalBytes {
		r.Operation = uint64(len(d.rows))
		data := encodeJournal(r)
		if data == "" || len(d.rows) >= maxHistoryRecords-3 {
			t.Fatal("fixture size")
		}
		remaining -= len(data)
		d.rows = append(d.rows, data)
	}
	d.data = d.rows[len(d.rows)-1]
	d.pin = d.head()
	c.pins[0].head = d.pin
	f.autoPin = true
	owner := &operationOwner{requireHistory: true}
	if owner.start(emptyCatalog(), nil).blocked {
		t.Fatal("commission")
	}
	op, ok := owner.open(c.pins[0].scope, f, d, d.pin)
	if !ok {
		t.Fatal("open")
	}
	return op, f, c, remaining
}

func TestHistoryByteAdmission(t *testing.T) {
	o, f, c, remaining := largeHistory(t, 2)
	rows, ok := o.guard.claim.owner.catalogCapacity(c, nil)
	want := historyCapacity{maxHistoryRecords - len(f.dir.rows), remaining, 2}
	if !ok || rows[42] != want {
		t.Fatal("escaped history", rows, want)
	}
	reads := f.reads
	if _, ok := o.review(prepareAccess, 300, f.request.selection); ok || f.dir.events != "" || f.reads != reads {
		t.Fatal("review started without room for three records")
	}
	if o.reopenRequired || o.pending != nil || o.guard.active != nil || o.local.journal.afterPublish != nil || !o.release() {
		t.Fatal("capacity refusal broke valid history")
	}
}

func TestHistoryCapacityBoundaries(t *testing.T) {
	for _, slots := range []int{2, 3} {
		for _, tc := range []struct{ records, bytes, want int }{
			{slots, slots * maxJournalBytes, slots},
			{slots + 1, slots*maxJournalBytes - 1, slots - 1},
			{slots - 1, slots*maxJournalBytes + 1, slots - 1},
			{0, maxJournalBytes, 0},
			{slots, 0, 0},
		} {
			got := remainingHistory(maxHistoryRecords-tc.records, maxHistoryBytes-tc.bytes)
			if got != (historyCapacity{tc.records, tc.bytes, tc.want}) {
				t.Fatal("boundary", tc, got)
			}
		}
	}
}

func TestHistoryTwoRecordAdmission(t *testing.T) {
	o, f, _, _ := largeHistory(t, 1)
	for _, a := range []localAction{rotateAccess, removeAccess} {
		reads := f.reads
		if _, ok := o.review(a, 300, f.request.selection); ok || o.reopenRequired || f.dir.events != "" || f.reads != reads || f.calls != 0 || f.retiredCalls != 0 {
			t.Fatal("insufficient room", a)
		}
	}
	// Confirmation uses the same two-record check even for preparation.
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.beginAction(&pendingAction{session: f.session}, 2) || o.reopenRequired || o.guard.active != nil || o.local.journal.afterPublish != nil {
		t.Fatal("accepted one remaining slot")
	}
}

func TestCatalogCapacity(t *testing.T) {
	owner, op, f, b, c, src := mixedHistory(t)
	p, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	reads, probes := f.reads, f.checks.reads
	b.policy.actor++ // History inspection does not require recovery authority.
	b.dir.duringRead = func(int) {
		if _, ok := owner.catalogCapacity(c, src); ok || op.release() || owner.acquire(c.pins[1].scope) != nil {
			t.Fatal("reentry")
		}
	}
	rows, ok := owner.catalogCapacity(c, src)
	if !ok || len(rows) != 2 || f.reads != reads || f.checks.reads != probes || f.dir.events != "" || b.dir.events != "" || !op.cancel(p) {
		t.Fatal("inspection", rows)
	}
	for id, dir := range map[uint64]*historyDirectoryFixture{42: f.dir, 43: b.dir} {
		left := maxHistoryBytes
		for _, data := range dir.rows {
			left -= len(data)
		}
		if rows[id] != (historyCapacity{maxHistoryRecords - len(dir.rows), left, left / maxJournalBytes}) || dir.opened != dir.closed {
			t.Fatal("usage", id, rows[id])
		}
	}
	rows[43] = historyCapacity{}
	b.dir.duringRead = nil
	again, ok := owner.catalogCapacity(c, src)
	if !ok || again[43].bytes == 0 || !op.release() {
		t.Fatal("borrowed result")
	}
	src = append(src, installationSource{42, f, f.dir})
	if all, ok := owner.catalogCapacity(c, src); !ok || all[42] != again[42] || all[43] != again[43] || len(owner.held) != 0 {
		t.Fatal("released", all)
	}
}

func TestCatalogCapacityContinuity(t *testing.T) {
	_, c, src := historyCatalog(t, prepareAccess)
	owner := &operationOwner{requireHistory: true}
	start := owner.start(c, src)
	if start.blocked || !start.installations[42].operator.release() {
		t.Fatal("release")
	}
	prior := owner.released[42]
	g, next, sources := historyCatalog(t, rotateAccess)
	bad := next
	calls := 0
	bad.pinned = func(uint64, []installationPin) bool {
		calls++
		if calls == 2 {
			g.permit.policy.revision++
		}
		return true
	}
	if rows, ok := owner.catalogCapacity(bad, sources); ok || rows != nil || owner.released[42] != prior || owner.checking {
		t.Fatal("partial update")
	}
	if rows, ok := owner.catalogCapacity(next, sources); !ok || rows[42].records != maxHistoryRecords-4 {
		t.Fatal("extension")
	}
	if rows, ok := owner.catalogCapacity(c, src); ok || rows != nil {
		t.Fatal("rollback")
	}
}
