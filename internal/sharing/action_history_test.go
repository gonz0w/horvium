// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type actionHistoryFixture struct {
	*admittedHistory
	stopAt int
}

func (f *actionHistoryFixture) historyAuthority(id uint64, h [32]byte) (historyPermit, uint64) {
	p, now := f.admittedHistory.historyAuthority(id, h)
	if f.stopAt > 0 && f.dir.acks >= f.stopAt {
		p.digest[0]++
	}
	return p, now
}

func historyAction(t *testing.T, a localAction) (*localOperator, *actionHistoryFixture) {
	t.Helper()
	h, c, src := historyCatalog(t, a)
	f := &actionHistoryFixture{admittedHistory: h}
	f.autoPin = true
	src[0].backend = f
	owner := operationOwner{requireHistory: true}
	o := owner.start(c, src).installations[42].operator
	if o == nil {
		t.Fatal("start")
	}
	return o, f
}

func TestHistoryActionBoundaries(t *testing.T) {
	for _, a := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		for _, cut := range []string{"review", "confirmation", "policy", "intent", "completion", "success"} {
			t.Run(cut, func(t *testing.T) {
				o, f := historyAction(t, a)
				if cut == "review" {
					f.dir.rows[0] = "changed"
				}
				r, ok := o.review(a, 10, f.request.selection)
				if cut == "review" {
					if ok || f.dir.acks != 0 || !o.reopenRequired {
						t.Fatal("reviewed corrupt history", a)
					}
					return
				}
				if !ok {
					t.Fatal("review", a)
				}
				before := f.dir.acks
				want := accessRefused
				extra := 0
				switch cut {
				case "confirmation":
					f.dir.rows[0] = "changed"
				case "policy":
					f.policy.revision++
				case "intent":
					f.stopAt = before + 1
					extra = 1
					want = accessUncertain
				case "completion":
					f.stopAt = before + 2
					extra = 2
					want = accessUncertain
				case "success":
					extra = 2
					want = map[localAction]operatorOutcome{prepareAccess: accessPrepared, rotateAccess: accessRotated, removeAccess: accessRemoved}[a]
				}
				got := o.confirm(r)
				if got != want || f.dir.acks != before+extra || f.dir.opened != f.dir.closed || o.confirm(r) != accessRefused {
					t.Fatal("confirmation", a, got, want, f.dir.acks, before)
				}
				if extra < 2 && (f.retiredCalls != 0 || f.calls != 0 || a == prepareAccess && f.steps != "") {
					t.Fatal("effect before verified intent", a)
				}
				if cut == "success" {
					if o.historyPin.count != len(f.dir.rows) || o.historyPin.digest != f.permit.digest || o.reopenRequired {
						t.Fatal("missing checkpoint", a)
					}
				} else if !o.reopenRequired || o.release() {
					t.Fatal("lost hold", a)
				}
			})
		}
	}
}

func TestHistoryActionReservation(t *testing.T) {
	o, f := historyAction(t, prepareAccess)
	f.stopAt = 1
	if _, ok := o.review(prepareAccess, 10, f.request.selection); ok || !o.reopenRequired || o.pending != nil || f.dir.acks != 1 || f.steps != "" {
		t.Fatal("unverified reservation")
	}
}

func TestHistoryActionCapacity(t *testing.T) {
	for _, room := range []int{2, 3} {
		f, c, src := historyCatalog(t, prepareAccess)
		g, _, _ := historyCatalog(t, rotateAccess)
		r, _, ok := decodeJournal(g.dir.data, 42, g.dir.pin)
		if !ok {
			t.Fatal("setup")
		}
		r.Phase, r.Result = "reserved", 0
		for len(f.dir.rows) < maxHistoryRecords-room {
			r.Operation = uint64(len(f.dir.rows))
			f.dir.rows = append(f.dir.rows, encodeJournal(r))
		}
		f.dir.data = f.dir.rows[len(f.dir.rows)-1]
		f.dir.pin = f.dir.head()
		c.pins[0].head = f.dir.pin
		f.autoPin = true
		owner := operationOwner{requireHistory: true}
		o := owner.start(c, src).installations[42].operator
		if o == nil {
			t.Fatal("startup")
		}
		p, ok := o.review(prepareAccess, 300, f.request.selection)
		if room == 2 {
			if ok || f.dir.acks != 0 || !o.release() {
				t.Fatal("over capacity")
			}
		} else if !ok || o.confirm(p) != accessPrepared || len(f.dir.rows) != maxHistoryRecords {
			t.Fatal("exact capacity")
		}
	}
}

func TestHistoryActionInterveningRecord(t *testing.T) {
	o, f := historyAction(t, prepareAccess)
	g, _, _ := historyCatalog(t, rotateAccess)
	// Insert a valid earlier reservation during staging. Even a freshly
	// supplied digest over a legal sequence cannot authorize two new rows.
	f.dir.during = func() { f.dir.rows = append(f.dir.rows, g.dir.rows[1]) }
	if _, ok := o.review(prepareAccess, 10, f.request.selection); ok || !o.reopenRequired || f.dir.acks != 1 || len(f.dir.rows) != 3 {
		t.Fatal("accepted extra reservation")
	}
	if o.local.journal.afterPublish != nil || o.guard.active != nil {
		t.Fatal("leaked action guard")
	}
}

func TestHistoryActionSessionChange(t *testing.T) {
	for _, a := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, f := historyAction(t, a)
		r, ok := o.review(a, 10, f.request.selection)
		if !ok {
			t.Fatal("review", a)
		}
		before := f.dir.acks
		f.dir.duringRead = func(i int) {
			if i == 0 && f.dir.acks > before {
				if o.release() || o.cancel(r) || o.confirm(r) != accessRefused {
					t.Fatal("reentry")
				}
				f.session.session++
			}
		}
		if o.confirm(r) != accessUncertain || !o.reopenRequired || f.dir.acks != before+1 || f.retiredCalls != 0 || f.calls != 0 || a == prepareAccess && f.steps != "" {
			t.Fatal("lost session at intent", a)
		}
		if o.local.journal.afterPublish != nil || o.guard.active != nil {
			t.Fatal("leaked confirmation guard")
		}
	}
}
