// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type admittedHistory struct {
	*historyFixture
	autoPin bool
}

func (f *admittedHistory) historyAuthority(id uint64, head [32]byte) (historyPermit, uint64) {
	if f.autoPin {
		f.pinHistory()
	}
	return f.historyFixture.historyAuthority(id, head)
}

func historyCatalog(t *testing.T, action localAction) (*admittedHistory, startupCatalog, []installationSource) {
	t.Helper()
	old, h, _ := historyCase(t, action)
	if !old.release() {
		t.Fatal("old owner")
	}
	f := &admittedHistory{historyFixture: h}
	c := startupCatalog{complete: true, revision: 7, pins: []installationPin{{fixtureScope(f.recoveryFixture), f.dir.pin}}}
	c.pinned = func(rev uint64, p []installationPin) bool {
		return rev == 7 && len(p) == 1 && p[0] == (installationPin{c.pins[0].scope, f.dir.pin})
	}
	return f, c, []installationSource{{42, f, f.dir}}
}

func TestHistoryAdmissionLifecycle(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		f, c, src := historyCatalog(t, action)
		f.autoPin = true
		owner := operationOwner{requireHistory: true}
		start := owner.start(c, src)
		if start.blocked || start.possibleExposure || start.installations[42].report.historyCount != len(f.dir.rows) {
			t.Fatal("history startup", action)
		}
		o := start.installations[42].operator
		p, ok := o.review(action, 10, f.request.selection)
		if !ok {
			t.Fatal("review", action)
		}
		f.pinHistory()
		c.pins[0].head = f.dir.pin
		if live := owner.reconcileAll(c); live.blocked || !live.reports[42].pendingReview {
			t.Fatal("lost review", action)
		}
		want := map[localAction]operatorOutcome{prepareAccess: accessPrepared, rotateAccess: accessRotated, removeAccess: accessRemoved}
		if o.confirm(p) != want[action] {
			t.Fatal("completion", action)
		}
		f.pinHistory()
		c.pins[0].head = f.dir.pin
		if action == removeAccess {
			f.removed.run = f.checks.run
		}
		live := owner.reconcileAll(c)
		if live.blocked || live.possibleExposure || live.reports[42].historyCount != len(f.dir.rows) || f.dir.opened != f.dir.closed {
			t.Fatal("extension", action, live)
		}
		if !o.release() {
			t.Fatal("release")
		}
		f.autoPin = false
		f.permit.digest[0]++
		if _, ok := owner.open(c.pins[0].scope, f, f.dir, f.dir.pin); ok {
			t.Fatal("unchecked reopen")
		}
		f.pinHistory()
		if _, ok := owner.open(c.pins[0].scope, f, f.dir, f.dir.pin); !ok {
			t.Fatal("leaked claim")
		}
	}
}

func TestHistoryAdmissionRefusal(t *testing.T) {
	for _, mode := range []string{"authority", "reader", "missing", "corrupt", "policy", "actor", "session", "late", "catalog", "lease"} {
		t.Run(mode, func(t *testing.T) {
			f, c, src := historyCatalog(t, rotateAccess)
			switch mode {
			case "authority":
				src[0].backend = f.recoveryFixture
			case "reader":
				src[0].directory = f.dir.memoryDirectory
			case "missing":
				f.dir.rows = slices.Delete(f.dir.rows, 2, 3)
				f.pinHistory()
			case "corrupt":
				f.permit.digest[0]++
			case "policy":
				f.dir.duringRead = func(int) { f.permit.policy.revision++ }
			case "actor":
				f.permit.policy.actor++
			case "session":
				f.dir.duringRead = func(int) { f.session.session++ }
			case "late":
				f.checks.during = func(*recoverySamples) { f.dir.rows[1] = "changed" }
			case "catalog":
				pin := c.pinned
				calls := 0
				c.pinned = func(rev uint64, p []installationPin) bool {
					calls++
					if calls == 2 {
						f.dir.rows[1] = "changed"
					}
					return pin(rev, p)
				}
			case "lease":
				f.dir.duringRead = func(int) { f.dir.revoked = true }
			}
			owner := operationOwner{requireHistory: true}
			got := owner.start(c, src)
			if !got.blocked || !got.possibleExposure || got.installations != nil || owner.ready || f.dir.events != "" || f.dir.opened != f.dir.closed {
				t.Fatal("admitted invalid history", got)
			}
			if mode != "late" && mode != "catalog" && f.checks.reads != 0 {
				t.Fatal("reconciled before checking history")
			}
		})
	}
}

func TestHistoryAdmissionAllBeforePublication(t *testing.T) {
	f, c, src := historyCatalog(t, rotateAccess)
	f.extra = true
	two, sources, _, _ := startupCase(f.recoveryFixture)
	c.pins = two.pins
	c.pinned = func(uint64, []installationPin) bool { return true }
	src = append(src, sources[0])
	owner := operationOwner{requireHistory: true}
	got := owner.start(c, src)
	if !got.blocked || got.installations != nil || f.dir.events != "" || f.dir.acks != 0 {
		t.Fatal("published before second history")
	}
}

func TestHistoryAdmissionSuspension(t *testing.T) {
	for _, startup := range []bool{false, true} {
		for _, advance := range []bool{false, true} {
			f, c, src := historyCatalog(t, rotateAccess)
			f.extra = startup
			f.autoPin = advance
			owner := operationOwner{requireHistory: true}
			start := owner.start(c, src)
			blocked, exposure := start.blocked, start.possibleExposure
			report := start.installations[42].report
			if !startup {
				if blocked {
					t.Fatal("startup")
				}
				f.extra = true
				live := owner.reconcileAll(c)
				blocked, exposure, report = live.blocked, live.possibleExposure, live.reports[42]
			}
			if blocked == advance || !exposure || f.dir.acks != 1 || len(f.dir.rows) != 5 || f.dir.opened != f.dir.closed {
				t.Fatal("lost suspension", startup, advance)
			}
			if advance && (report.historyCount != 5 || report.phase != "suspended" || !report.blocked) {
				t.Fatal("missed appended hold", report)
			}
			if !advance && report != (recoveryReport{}) {
				t.Fatal("partial disclosure")
			}
		}
	}
}

func TestHistoryAdmissionPrefix(t *testing.T) {
	f, c, src := historyCatalog(t, rotateAccess)
	// An earlier abandoned reservation is valid but cannot be substituted
	// after admission, even with a newly supplied digest for the same head.
	r, _, ok := decodeJournal(f.dir.data, 42, f.dir.pin)
	if !ok {
		t.Fatal("setup")
	}
	r.Phase, r.Result, r.Operation = "reserved", 0, 7
	f.dir.rows = slices.Insert(f.dir.rows, 1, encodeJournal(r))
	f.pinHistory()
	owner := operationOwner{requireHistory: true}
	start := owner.start(c, src)
	if start.blocked {
		t.Fatal("initial sequence")
	}
	o := start.installations[42].operator
	pending, ok := o.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	r.Operation = 8
	f.dir.rows[1] = encodeJournal(r)
	f.pinHistory()
	live := owner.reconcileAll(c)
	if !live.blocked || !live.possibleExposure || live.reports != nil || f.checks.reads != 1 || o.confirm(pending) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("accepted rewritten history")
	}
}

type changingHeadDirectory struct {
	*historyDirectoryFixture
	change func()
}

func (d *changingHeadDirectory) fenced(id uint64, h [32]byte) bool {
	if d.change != nil {
		d.change()
		d.change = nil
	}
	return d.historyDirectoryFixture.fenced(id, h)
}

func TestHistoryAdmissionFinalRead(t *testing.T) {
	for _, laterOpen := range []bool{false, true} {
		f, c, _ := historyCatalog(t, rotateAccess)
		d := &changingHeadDirectory{historyDirectoryFixture: f.dir}
		d.duringRead = func(i int) {
			if i == len(d.rows) {
				d.change = func() { f.session.session++ }
			}
		}
		owner := operationOwner{requireHistory: laterOpen}
		if owner.start(emptyCatalog(), nil).blocked {
			t.Fatal("commission")
		}
		op, ok := owner.open(c.pins[0].scope, f, d, d.pin)
		if laterOpen {
			if ok || op != nil {
				t.Fatal("admitted after session changed")
			}
		} else {
			if !ok {
				t.Fatal("setup")
			}
			if rows, ok := op.permissionHistory(); ok || rows != nil {
				t.Error("disclosed after session changed")
			}
		}
	}
}
func TestCatalogAdmissionFinalRead(t *testing.T) {
	f, c, src := historyCatalog(t, rotateAccess)
	d := &changingHeadDirectory{historyDirectoryFixture: f.dir}
	src[0].directory = d
	pin := c.pinned
	calls := 0
	c.pinned = func(rev uint64, pins []installationPin) bool {
		calls++
		if calls == 2 {
			d.change = func() { f.session.session++ }
		}
		return pin(rev, pins)
	}
	owner := new(operationOwner)
	if got := owner.start(c, src); !got.blocked || got.installations != nil || owner.ready {
		t.Fatal("released reports after session changed")
	}
}
