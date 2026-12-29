// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

func addDirectoryAccount(p *publicRecords) {
	p.passwd += "backup:*:2010:3001::/:/usr/sbin/nologin\n"
}

func reorderDirectory(p *publicRecords) {
	p.passwd = "# accounts\nvisitor:*:1002:3001::/nonexistent:/usr/sbin/nologin\nreader:*:1001:2001::/nonexistent:/usr/sbin/nologin\n"
	p.group = "photos:*:3002:visitor,reader\narchive:*:3001:reader\nfiles:*:2001:\n"
}

func TestDirectoryContinuityPreview(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		for _, change := range []func(*publicRecords){
			addDirectoryAccount,
			func(p *publicRecords) { p.group += "extra:*:4007:\n" },
			func(p *publicRecords) { p.group = strings.Replace(p.group, "3001:reader", "3001:reader,backup", 1) },
		} {
			o, f, s := operatorCase(t, action)
			r, ok := o.review(action, 10, s)
			if !ok {
				t.Fatal("review")
			}
			writes := f.store.writes
			change(f.records())
			if o.confirm(r) != accessRefused || f.store.writes != writes || o.confirm(r) != accessRefused {
				t.Error("changed directory", action)
			}
		}
	}
}

func TestDirectoryContinuityReadiness(t *testing.T) {
	owner, o, f, c := readinessCase(t, prepareAccess)
	preview, ok := o.review(prepareAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	c.pins[0].head = f.dir.pin
	addDirectoryAccount(f.records())
	if rows, ok := owner.permissionReadiness(c); !ok || rows[42].failed != checkReservation {
		t.Error("stale reservation", rows)
	}
	if !o.cancel(preview) {
		t.Fatal("cancel")
	}
	if rows, ok := owner.permissionReadiness(c); !ok || rows[42].state != needsPreparation {
		t.Error("cancel retained the directory")
	}
}

func TestDirectoryContinuityAudit(t *testing.T) {
	for _, mode := range []string{"lookup", "public", "before", "after", "one", "all", "order"} {
		owner, _, f, c := readinessCase(t, rotateAccess)
		start, reads := f.reads, f.checks.reads
		f.adjustDirectory = func(d *directoryEvidence) {
			if mode == "lookup" && f.reads == start+1 {
				d.sambaSID.enabled = false
			}
		}
		f.localFixture.during = func(i int) {
			if mode == "public" {
				*f.records() = fixturePublicAccounts()
				if i == start+1 {
					f.records().passwd = strings.Split(f.records().passwd, "visitor")[0]
				}
			}
			if mode == "before" && i == start+2 || mode == "after" && i == start+3 {
				addDirectoryAccount(f.records())
			}
		}
		requestOutage(f.recoveryFixture)
		supply := f.checks.during
		f.checks.during = func(v *recoverySamples) {
			supply(v)
			for i, step := range v.continuity {
				if mode == "one" && i == 2 || mode == "all" {
					addDirectoryAccount(&step.identity.records)
				}
				if mode == "order" {
					reorderDirectory(&step.identity.records)
				}
			}
		}
		got := owner.auditAccess(c, nil)
		r := got.reports[42]
		initial := mode == "lookup" || mode == "public"
		if got.possibleExposure != (mode != "order") || (r.continuityRun != 0) != (mode == "order") ||
			initial && r.failure.Check != failedDenials || (f.checks.reads == reads) != (initial || mode == "before") || f.dir.events != "" {
			t.Error(mode, r.failure, f.checks.reads-reads)
		}
	}
}

func TestDirectoryContinuityWithdrawal(t *testing.T) {
	for i := range 4 {
		p, f := removalWorkflowCase(t)
		want := removalUncertain
		if i == 3 {
			want = removalComplete
			for j := range f.evidence.access {
				reorderDirectory(&f.evidence.access[j].directory.records)
			}
		} else {
			addDirectoryAccount(&f.evidence.access[i].directory.records)
		}
		if got := p.removeLocal(f.request); got != want || p.removeLocal(f.request) != removalRefused {
			t.Error(i, got)
		}
	}
	p, f := rotationCase(t)
	f.afterReplacement = func() { addDirectoryAccount(f.records()) }
	if p.rotateLocal(f.approved) != rotationUncertain || f.cutoverCalls != 0 || f.lifecycle.phase != reconcile {
		t.Error("successor")
	}
}

func TestDirectoryContinuityFields(t *testing.T) {
	records := fixturePublicAccounts()
	addDirectoryAccount(&records)
	var pin directoryPin
	if pin.matches(1, records) || !pin.observe(1, records) || pin.matches(2, records) {
		t.Fatal("revision")
	}
	for _, pair := range [][2]string{
		{"backup", "Backup"}, {"2010", "2011"}, {"2010:3001", "2010:3002"},
		{"2010:3001::/:/usr/sbin/nologin", "2010:3001::/:/bin/sh"},
		{"archive", "other"}, {"3001:reader", "3005:reader"}, {"reader,visitor", "reader,visitor,visitor"},
	} {
		changed := records
		changed.passwd = strings.ReplaceAll(records.passwd, pair[0], pair[1])
		changed.group = strings.ReplaceAll(records.group, pair[0], pair[1])
		if pin.matches(1, changed) || !pin.matches(1, records) {
			t.Error(pair)
		}
	}
}

func TestDirectoryContinuityAfterIntent(t *testing.T) {
	for _, at := range []int{3, 4} {
		f, s := localCase()
		p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		r, ok := p.selectLocal(9, s)
		f.during = func(i int) {
			if i == at {
				addDirectoryAccount(f.records())
			}
		}
		if !ok || p.apply(r) != permissionUncertain || f.store.writes != 2 || p.apply(r) != permissionRefused || (f.steps == "W") != (at == 4) {
			t.Error(at)
		}
	}
}
