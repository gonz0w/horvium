// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

type historyDirectoryFixture struct {
	*memoryDirectory
	rows       []string
	duringRead func(int)
}

func (d *historyDirectoryFixture) acknowledge(old, next [32]byte) bool {
	ok := d.memoryDirectory.acknowledge(old, next)
	if d.pin == next {
		d.rows = append(d.rows, d.data)
	}
	return ok
}

func (d *historyDirectoryFixture) openRetained(i int) (io.ReadCloser, error) {
	if d.duringRead != nil {
		d.duringRead(i)
	}
	if i >= len(d.rows) {
		return nil, io.EOF
	}
	d.opened++
	return &memoryInput{strings.NewReader(d.rows[i]), d.memoryDirectory}, nil
}

type historyFixture struct {
	*recoveryFixture
	dir    *historyDirectoryFixture
	permit historyPermit
}

func (f *historyFixture) historyAuthority(id uint64, head [32]byte) (historyPermit, uint64) {
	if id != 42 || head != f.dir.pin {
		return historyPermit{}, 0
	}
	return f.permit, f.now
}

func (f *historyFixture) pinHistory() {
	var data []byte
	for _, row := range f.dir.rows {
		h := sha256.Sum256([]byte(row))
		data = append(data, h[:]...)
	}
	f.permit = historyPermit{f.policy, len(f.dir.rows), sha256.Sum256(data)}
}

func (f *historyFixture) reopenHistory(t *testing.T) *localOperator {
	t.Helper()
	o, ok := commissionedOwner(t).open(fixtureScope(f.recoveryFixture), f, f.dir, f.dir.pin)
	if !ok {
		t.Fatal("open")
	}
	return o
}

func historyCase(t *testing.T, a localAction) (*localOperator, *historyFixture, localSelection) {
	t.Helper()
	_, b, s := recoveryCase(t, a)
	d := &historyDirectoryFixture{memoryDirectory: directoryFor(b.store), rows: []string{initialJournal(42)}}
	if a != prepareAccess {
		r, _, ok := decodeJournal(d.data, 42, d.pin)
		if !ok {
			t.Fatal("setup")
		}
		r.Result = 0
		for _, phase := range []string{"reserved", "intent"} {
			r.Phase = phase
			d.rows = append(d.rows, encodeJournal(r))
		}
		d.rows = append(d.rows, d.data)
	}
	f := &historyFixture{recoveryFixture: b, dir: d}
	f.pinHistory()
	return f.reopenHistory(t), f, s
}

func TestPermissionHistoryLifecycle(t *testing.T) {
	for a, want := range map[localAction]operatorOutcome{prepareAccess: accessPrepared, rotateAccess: accessRotated, removeAccess: accessRemoved} {
		o, f, s := historyCase(t, a)
		preview, ok := o.review(a, 10, s)
		if !ok {
			t.Fatal("preview")
		}
		f.pinHistory()
		if _, ok := o.permissionHistory(); !ok || o.confirm(preview) != want {
			t.Fatal("read consumed review", a)
		}
		f.pinHistory()
		if !o.release() {
			t.Fatal("release")
		}
		if rows, ok := o.permissionHistory(); ok || rows != nil {
			t.Fatal("stale owner")
		}
		o = f.reopenHistory(t)
		events := f.dir.events
		rows, ok := o.permissionHistory()
		if !ok || len(rows) != len(f.dir.rows)-1 || f.dir.events != events || f.dir.opened != f.dir.closed {
			t.Fatal("history", a)
		}
		if rows[0].phase != "reserved" || rows[0].completed || rows[1].phase != "intent" || !rows[1].possibleExposure || rows[2].phase != "complete" || !rows[2].completed {
			t.Fatal("preparation")
		}
		last := rows[len(rows)-1]
		if last.actor != f.session.actor || last.operation != 10 || last.action != a || !last.completed || last.possibleExposure || last.intent != f.registration {
			t.Fatal("attribution", last)
		}
		if strings.Contains(fmt.Sprintf("%+v", rows), f.binding.acl.location.canonicalPath) {
			t.Fatal("raw path")
		}
		switch a {
		case prepareAccess:
			if last.before.acl >= last.after.acl || last.after.credential != 2 {
				t.Fatal("prepare generations")
			}
		case rotateAccess:
			if last.before.credential != 2 || last.after.credential != 3 || last.before.incarnation >= last.after.incarnation {
				t.Fatal("rotation generations")
			}
		case removeAccess:
			if last.after.credential != 0 || last.after.acl != 7 || last.before.acl != 6 {
				t.Fatal("removal generations")
			}
		}
		rows[0].actor = 0
		if fresh, ok := o.permissionHistory(); !ok || fresh[0].actor == 0 {
			t.Fatal("mutable history")
		}
	}
}

func TestPermissionHistoryHolds(t *testing.T) {
	for _, a := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, f, s := historyCase(t, a)
		f.writeLost = true
		f.available = false
		r, ok := o.review(a, 10, s)
		if !ok || o.confirm(r) != accessUncertain {
			t.Fatal("setup")
		}
		f.pinHistory()
		rows, ok := o.permissionHistory()
		if !ok {
			t.Fatal("interruption")
		}
		last := rows[len(rows)-1]
		if last.action != a || last.completed || !last.possibleExposure || last.after != (historyGenerations{}) || o.release() {
			t.Fatal("false completion")
		}
	}
	o, f, _ := historyCase(t, rotateAccess)
	f.extra = true
	if r, ok := o.reconcile(); !ok || r.phase != "suspended" {
		t.Fatal("suspend")
	}
	f.pinHistory()
	rows, ok := o.permissionHistory()
	if !ok || rows[3].phase != "suspended" || rows[3].actor != f.policy.actor || rows[3].revision != f.policy.revision || !rows[3].possibleExposure || rows[3].completed || o.release() {
		t.Fatal("lost suspension")
	}
}

func TestPermissionHistoryRefusal(t *testing.T) {
	for name, alter := range map[string]func(*historyFixture){
		"missing initial": func(f *historyFixture) { f.dir.rows = f.dir.rows[1:]; f.pinHistory() },
		"skipped intent":  func(f *historyFixture) { f.dir.rows = slices.Delete(f.dir.rows, 2, 3); f.pinHistory() },
		"substitution":    func(f *historyFixture) { f.dir.rows[1] = f.dir.rows[2]; f.pinHistory() },
		"trailing":        func(f *historyFixture) { f.dir.rows = append(f.dir.rows, f.dir.data) },
		"early EOF":       func(f *historyFixture) { f.dir.rows = f.dir.rows[:3] },
		"stale pin":       func(f *historyFixture) { f.permit.digest[0]++ },
		"oversized":       func(f *historyFixture) { f.dir.rows[1] = strings.Repeat("x", maxJournalBytes+1) },
		"too many":        func(f *historyFixture) { f.permit.count = 257 },
		"expired":         func(f *historyFixture) { f.now = f.permit.policy.expires },
		"actor":           func(f *historyFixture) { f.permit.policy.actor++ },
		"policy drift":    func(f *historyFixture) { f.dir.duringRead = func(int) { f.permit.policy.revision++ } },
		"session drift":   func(f *historyFixture) { f.dir.duringRead = func(int) { f.session.session++ } },
		"lost lease":      func(f *historyFixture) { f.dir.duringRead = func(int) { f.dir.revoked = true } },
		"close":           func(f *historyFixture) { f.dir.duringRead = func(int) { f.dir.fail = "read close" } },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, _ := historyCase(t, rotateAccess)
			alter(f)
			if rows, ok := o.permissionHistory(); ok || rows != nil || f.dir.opened != f.dir.closed || f.dir.events != "" {
				t.Fatal("partial or invalid history")
			}
		})
	}
}

func TestPermissionHistoryExclusive(t *testing.T) {
	o, f, s := historyCase(t, prepareAccess)
	f.dir.duringRead = func(int) {
		if _, ok := o.permissionHistory(); ok || o.release() {
			t.Fatal("reentry")
		}
		if _, ok := o.review(prepareAccess, 10, s); ok {
			t.Fatal("mutation")
		}
	}
	if rows, ok := o.permissionHistory(); !ok || len(rows) != 0 {
		t.Fatal("commissioned history")
	}
}

func TestPermissionHistoryLimits(t *testing.T) {
	for _, large := range []bool{false, true} {
		_, f, _ := historyCase(t, rotateAccess)
		d := f.dir
		r, _, ok := decodeJournal(d.data, 42, d.pin)
		if !ok {
			t.Fatal("setup")
		}
		r.Phase, r.Result = "reserved", 0
		if large {
			// JSON escaping makes the aggregate exceed the history budget while
			// every individual reservation is canonical and within its own limit.
			for n := range 24 {
				r.Review.Groups = append(r.Review.Groups, savedGroup{fmt.Sprintf("%d%s", n, strings.Repeat("<", 250)), uint32(5000 + n), 1})
			}
		}
		d.rows = d.rows[:1]
		for i := 1; i < 256; i++ {
			r.Operation = uint64(i)
			d.rows = append(d.rows, encodeJournal(r))
		}
		d.data = d.rows[255]
		d.pin = d.head()
		f.pinHistory()
		o := f.reopenHistory(t)
		rows, ok := o.permissionHistory()
		if large {
			if ok || rows != nil || d.opened >= 256 {
				t.Fatal("aggregate budget")
			}
		} else if !ok || len(rows) != 255 || rows[254].operation != 255 {
			t.Fatal("exact count limit")
		}
		if d.closed != d.opened {
			t.Fatal("reader leak")
		}
	}
}

func TestPermissionHistoryEarlierScope(t *testing.T) {
	for _, foreign := range []bool{false, true} {
		o, f, _ := historyCase(t, rotateAccess)
		d := f.dir
		r, _, ok := decodeJournal(d.data, 42, d.pin)
		if !ok {
			t.Fatal("setup")
		}
		r.Operation, r.Phase, r.Result = 8, "reserved", 0
		if foreign {
			r.Review.AccountGeneration++
		}
		d.rows = slices.Insert(d.rows, 1, encodeJournal(r))
		f.pinHistory()
		rows, ok := o.permissionHistory()
		if ok == foreign || foreign && rows != nil {
			t.Fatal("earlier scope", foreign)
		}
	}
}

func TestPermissionHistoryRotatedSuspension(t *testing.T) {
	o, f, s := historyCase(t, rotateAccess)
	r, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(r) != accessRotated {
		t.Fatal("rotation")
	}
	f.extra = true
	if report, ok := o.reconcile(); !ok || report.phase != "suspended" {
		t.Fatal("suspension")
	}
	f.pinHistory()
	rows, ok := o.permissionHistory()
	if !ok || len(rows) != 6 || rows[5].operation != 10 || rows[5].before != rows[4].after || rows[5].revision != f.policy.revision || rows[5].completed {
		t.Fatal("incorrect suspension history")
	}
}
