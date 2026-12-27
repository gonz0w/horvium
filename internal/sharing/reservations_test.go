// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"testing"
)

func fixtureScope(f *recoveryFixture) operationScope {
	return operationScope{42, f.lifecycle.service, f.registration}
}

func TestSharedReservationsConflicts(t *testing.T) {
	_, f, _ := recoveryCase(t, prepareAccess)
	a := fixtureScope(f)
	b := a
	b.installation++
	b.service++
	b.intent.target.filesystemGUID++
	b.intent.user.name = "writer"
	b.intent.user.uid++
	b.intent.user.sid.rid++
	b.intent.group.name = "other"
	b.intent.group.gid++
	owner := commissionedOwner(t)
	first := owner.acquire(a)
	if first == nil {
		t.Fatal("initial reservation")
	}
	for name, change := range map[string]func(*operationScope){
		"journal": func(x *operationScope) { x.installation = a.installation },
		"service": func(x *operationScope) { x.service = a.service },
		"filesystem": func(x *operationScope) {
			x.intent.target.filesystemGUID = a.intent.target.filesystemGUID
			x.intent.target.poolGUID++
			x.intent.target.revision++
		},
		"user":    func(x *operationScope) { x.intent.user.name = "READER" },
		"uid":     func(x *operationScope) { x.intent.user.uid = a.intent.user.uid; x.intent.user.generation++ },
		"sid":     func(x *operationScope) { x.intent.user.sid = a.intent.user.sid },
		"group":   func(x *operationScope) { x.intent.group.name = "FILES" },
		"gid":     func(x *operationScope) { x.intent.group.gid = a.intent.group.gid; x.intent.group.generation++ },
		"invalid": func(x *operationScope) { x.service = 0 },
	} {
		x := b
		change(&x)
		if owner.acquire(x) != nil {
			t.Fatal(name)
		}
	}
	second := owner.acquire(b)
	if second == nil {
		t.Fatal("partial reservations blocked independent work")
	}
	first.drop()
	replacement := owner.acquire(a)
	first.drop()
	if replacement == nil || owner.acquire(a) != nil || owner.acquire(b) != nil {
		t.Fatal("stale release")
	}
}

func TestSharedReservationsLifecycle(t *testing.T) {
	for action, want := range map[localAction]operatorOutcome{prepareAccess: accessPrepared, rotateAccess: accessRotated, removeAccess: accessRemoved} {
		_, f, s := recoveryCase(t, action)
		d := directoryFor(f.store)
		owner := commissionedOwner(t)
		scope := fixtureScope(f)
		open := func() (*localOperator, bool) { return owner.open(scope, f, d, d.pin) }
		o, ok := open()
		if !ok {
			t.Fatal("open", action)
		}
		r, ok := o.review(action, 10, s)
		if !ok || o.release() {
			t.Fatal("pending", action)
		}
		opened := d.opened
		if _, ok := open(); ok || d.opened != opened {
			t.Fatal("competing open reached journal")
		}
		d.during = func() {
			if o.release() {
				t.Fatal("released during publication")
			}
			if _, ok := open(); ok {
				t.Fatal("competing writer")
			}
		}
		if o.confirm(r) != want {
			t.Fatal("confirmation", action)
		}
		d.during = nil
		if !o.release() || o.release() {
			t.Fatal("release", action)
		}
		next, ok := open()
		if !ok {
			t.Fatal("reopen")
		}
		opened = d.opened
		if _, ok := o.review(prepareAccess, 11, s); ok {
			t.Fatal("old review")
		}
		if _, ok := o.reconcile(); ok || o.confirm(r) != accessRefused || o.cancel(r) || d.opened != opened {
			t.Fatal("stale owner")
		}
		if !next.release() {
			t.Fatal("new owner")
		}
	}
}

func TestSharedReservationsRace(t *testing.T) {
	_, f, s := recoveryCase(t, prepareAccess)
	d := directoryFor(f.store)
	owner := commissionedOwner(t)
	scope := fixtureScope(f)
	start := make(chan struct{})
	results := make(chan *localOperator)
	for range 16 {
		go func() { <-start; o, _ := owner.open(scope, f, d, d.pin); results <- o }()
	}
	close(start)
	var winner *localOperator
	for range 16 {
		if o := <-results; o != nil {
			if winner != nil {
				t.Fatal("multiple owners")
			}
			winner = o
		}
	}
	if winner == nil || d.opened != 1 {
		t.Fatal("expected one journal open")
	}
	r, ok := winner.review(prepareAccess, 10, s)
	if !ok || !winner.cancel(r) || !winner.release() || winner.confirm(r) != accessRefused {
		t.Fatal("cancel")
	}
}

func TestSharedReservationsBinding(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		_, f, s := recoveryCase(t, action)
		d := directoryFor(f.store)
		owner := commissionedOwner(t)
		scope := fixtureScope(f)
		for _, change := range []func(*operationScope){
			func(x *operationScope) { x.service++ },
			func(x *operationScope) { x.intent.user.generation++ },
			func(x *operationScope) { x.intent.target.revision++ },
		} {
			x := scope
			change(&x)
			o, ok := owner.open(x, f, d, d.pin)
			if action != prepareAccess && ok {
				t.Fatal("opened mismatched record")
			}
			if ok {
				if _, ok := o.review(action, 10, s); ok || d.events != "" || !o.release() {
					t.Fatal("unreserved preview")
				}
			}
		}
		if _, ok := owner.open(scope, f, d, d.pin); !ok {
			t.Fatal("failed admission leaked claims")
		}
	}
}

func TestSharedReservationsHold(t *testing.T) {
	for _, mode := range []string{"lost ack", "suspended", "stale", "intent"} {
		_, f, s := recoveryCase(t, rotateAccess)
		d := directoryFor(f.store)
		owner := commissionedOwner(t)
		scope := fixtureScope(f)
		o, ok := owner.open(scope, f, d, d.pin)
		if !ok {
			t.Fatal("open")
		}
		switch mode {
		case "stale":
			d.revoked = true
		case "suspended":
			f.extra = true
			if r, ok := o.reconcile(); !ok || r.phase != "suspended" {
				t.Fatal("suspend")
			}
		default:
			r, ok := o.review(rotateAccess, 10, s)
			if !ok {
				t.Fatal("preview")
			}
			if mode == "intent" {
				f.available = false
			} else {
				d.fail = mode
			}
			if o.confirm(r) != accessUncertain {
				t.Fatal("expected uncertainty")
			}
		}
		if o.release() || owner.acquire(scope) != nil {
			t.Fatal("lost hold", mode)
		}
	}
}

// Give the second disposable installation its own independent pin.
type otherDirectory struct{ *memoryDirectory }

func (d otherDirectory) fenced(id uint64, head [32]byte) bool {
	return id == 43 && d.memoryDirectory.fenced(42, head)
}

func TestSharedReservationsIndependentOpen(t *testing.T) {
	_, f, s := recoveryCase(t, prepareAccess)
	a := fixtureScope(f)
	d := directoryFor(f.store)
	owner := commissionedOwner(t)
	first, ok := owner.open(a, f, d, d.pin)
	if !ok {
		t.Fatal("open")
	}
	r, ok := first.review(prepareAccess, 10, s)
	if !ok || !first.cancel(r) || owner.acquire(a) != nil {
		t.Fatal("cancel lost ownership")
	}
	b := a
	b.installation++
	b.service++
	b.intent.target.filesystemGUID++
	b.intent.user.name = a.intent.group.name
	b.intent.group.name = a.intent.user.name
	b.intent.user.uid++
	b.intent.group.gid++
	b.intent.user.sid.rid++
	other := otherDirectory{directoryFor(&testJournal{data: initialJournal(43)})}
	second, ok := owner.open(b, f, other, other.pin)
	if !ok || !second.release() || owner.acquire(a) != nil || !first.release() {
		t.Fatal("disjoint owners interfered")
	}
}

func TestSharedReservationsCapacity(t *testing.T) {
	_, f, _ := recoveryCase(t, prepareAccess)
	s := fixtureScope(f)
	owner := commissionedOwner(t)
	var first *operationClaim
	for n := range 257 {
		s.intent.user.name = fmt.Sprintf("u%d", n)
		s.intent.group.name = fmt.Sprintf("g%d", n)
		c := owner.acquire(s)
		if n == 256 {
			if c != nil {
				t.Fatal("exceeded limit")
			}
			first.drop()
			if owner.acquire(s) == nil {
				t.Fatal("capacity not restored")
			}
			return
		}
		if c == nil {
			t.Fatal("early refusal", n)
		}
		if n == 0 {
			first = c
		}
		s.installation++
		s.service++
		s.intent.target.filesystemGUID++
		s.intent.user.uid++
		s.intent.user.sid.rid++
		s.intent.group.gid++
	}
}
