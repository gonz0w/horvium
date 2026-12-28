// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"slices"
	"testing"
)

func TestReadmissionRollback(t *testing.T) {
	f, c, src := historyCatalog(t, prepareAccess)
	f.autoPin = true
	owner := operationOwner{requireHistory: true}
	scope := c.pins[0].scope
	open := func() (*localOperator, bool) { return owner.open(scope, f, f.dir, f.dir.pin) }
	o := owner.start(c, src).installations[42].operator
	if o == nil {
		t.Fatal("startup")
	}
	p, ok := o.review(prepareAccess, 10, f.request.selection)
	if !ok || o.confirm(p) != accessPrepared {
		t.Fatal("prepare")
	}
	f.pinHistory()
	if !o.release() {
		t.Fatal("release")
	}
	rows := slices.Clone(f.dir.rows)
	set := func(records []string) {
		f.dir.rows = records
		f.dir.data = records[len(records)-1]
		f.dir.pin = f.dir.head()
		f.pinHistory()
	}
	set(rows[:1])
	for range 2 {
		if _, ok := open(); ok {
			t.Fatal("readmitted initial state")
		}
	}
	set(rows)
	next, ok := open()
	if !ok || !next.release() {
		t.Fatal("failed attempt erased checkpoint")
	}
}

func TestReadmissionConsumption(t *testing.T) {
	f, c, src := historyCatalog(t, rotateAccess)
	owner := operationOwner{requireHistory: true}
	start := owner.start(c, src).installations[42]
	o := start.operator
	if o == nil || start.report.accessRun == 0 {
		t.Fatal("startup")
	}
	p, ok := o.review(rotateAccess, 10, f.request.selection)
	if !ok || !o.cancel(p) || !o.release() {
		t.Fatal("cancel")
	}
	next, ok := owner.open(c.pins[0].scope, f, f.dir, f.dir.pin)
	if !ok {
		t.Fatal("reopen")
	}
	if _, ok := next.review(rotateAccess, 10, f.request.selection); ok {
		t.Error("reused cancelled operation")
	}
	f.autoPin = true
	f.checks.run = start.report.accessRun - 1
	reads := f.checks.reads
	report, ok := next.reconcile()
	if !ok || !report.blocked || report.phase != "suspended" || f.checks.reads != reads {
		t.Fatal("reused observation", report)
	}
}

func TestReadmissionScopeAndRelease(t *testing.T) {
	f, c, src := historyCatalog(t, prepareAccess)
	owner := operationOwner{requireHistory: true}
	o := owner.start(c, src).installations[42].operator
	if o == nil || !o.release() {
		t.Fatal("release")
	}
	s := c.pins[0].scope
	changed := s
	changed.service++
	reads := f.dir.opened
	if _, ok := owner.open(changed, f, f.dir, f.dir.pin); ok || reads != f.dir.opened {
		t.Fatal("changed commissioning")
	}
	next, ok := owner.open(s, f, f.dir, f.dir.pin)
	if !ok {
		t.Fatal("reopen")
	}
	f.permit.digest[0]++
	if next.release() || owner.acquire(s) != nil {
		t.Fatal("lost hold on invalid history")
	}
}

func TestReadmissionExtension(t *testing.T) {
	_, c, src := historyCatalog(t, prepareAccess)
	owner := operationOwner{requireHistory: true}
	o := owner.start(c, src).installations[42].operator
	if o == nil || !o.release() {
		t.Fatal("release")
	}
	g, _, _ := historyCatalog(t, rotateAccess)
	open := func() (*localOperator, bool) { return owner.open(c.pins[0].scope, g, g.dir, g.dir.pin) }
	r, _, ok := decodeJournal(g.dir.data, 42, g.dir.pin)
	if !ok {
		t.Fatal("decode")
	}
	r.Phase, r.Result, r.Operation = "reserved", 0, 7
	g.dir.rows = slices.Insert(g.dir.rows, 1, encodeJournal(r))
	g.pinHistory()
	next, ok := open()
	if !ok {
		t.Fatal("extension")
	}
	p, ok := next.review(rotateAccess, 10, g.request.selection)
	if !ok || !next.cancel(p) || !next.release() {
		t.Fatal("cancel")
	}
	r.Operation = 8
	old := g.dir.rows[1]
	g.dir.rows[1] = encodeJournal(r)
	g.pinHistory()
	if _, ok := open(); ok {
		t.Fatal("rewritten prefix")
	}
	g.dir.rows[1] = old
	for _, n := range []uint64{10, 11} {
		r.Operation = n
		g.dir.data = encodeJournal(r)
		g.dir.pin = g.dir.head()
		g.dir.rows = append(g.dir.rows[:5], g.dir.data)
		g.pinHistory()
		if _, ok := open(); ok != (n == 11) {
			t.Fatal("extension after cancelled review", n, ok)
		}
	}
}

func TestReadmissionCapacity(t *testing.T) {
	f, c, src := historyCatalog(t, prepareAccess)
	owner := operationOwner{requireHistory: true}
	o := owner.start(c, src).installations[42].operator
	if o == nil || !o.release() {
		t.Fatal("release")
	}
	s := c.pins[0].scope
	for n := 1; n <= maxOperators; n++ {
		s.installation++
		s.service++
		s.intent.target.filesystemGUID++
		s.intent.user.uid++
		s.intent.user.sid.rid++
		s.intent.group.gid++
		s.intent.user.name = fmt.Sprintf("u%d", n)
		s.intent.group.name = fmt.Sprintf("g%d", n)
		if (owner.acquire(s) != nil) != (n < maxOperators) {
			t.Fatal("capacity", n)
		}
	}
	f.dir.duringRead = func(int) {
		if owner.acquire(s) != nil || owner.acquire(c.pins[0].scope) != nil {
			t.Fatal("slot lost during readmission")
		}
	}
	next, ok := owner.open(c.pins[0].scope, f, f.dir, f.dir.pin)
	if !ok || !next.release() {
		t.Fatal("known slot")
	}
}
