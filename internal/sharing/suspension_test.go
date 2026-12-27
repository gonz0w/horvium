// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

func TestSuspensionDiagnosticsStages(t *testing.T) {
	for _, tc := range []struct {
		check failedCheck
		run   uint64
		alter func(*recoveryFixture)
	}{
		{failedGrant, 0, func(f *recoveryFixture) { f.extra = true }},
		{failedControls, 0, func(f *recoveryFixture) { f.checks.adjust = func(c *recoveryControls) { c.key.operation++ } }},
		{failedPreconditions, 77, func(f *recoveryFixture) { f.checks.adjust = func(*recoveryControls) { f.extra = true } }},
		{failedCollection, 77, func(f *recoveryFixture) { f.checks.incomplete = true }},
		{failedInheritance, 77, func(f *recoveryFixture) { f.checks.sample.rows[2].generation++ }},
		{failedLogin, 77, func(f *recoveryFixture) { f.checks.sample.logins[0].result = guestLogin }},
		{failedRestricted, 77, func(f *recoveryFixture) { f.checks.sample.attempts[1].transferred++ }},
		{failedDenials, 77, func(f *recoveryFixture) {
			f.checks.during = func(v *recoverySamples) { v.results.denials[0].returned++; v.results.isolation[1].committed++ }
		}},
		{failedExchange, 77, func(f *recoveryFixture) {
			f.checks.during = func(v *recoverySamples) { v.results.exchange.traces[0][4].requested = "private-filename" }
		}},
		{failedIsolation, 77, func(f *recoveryFixture) {
			f.checks.during = func(v *recoverySamples) { v.results.isolation[2].committed++ }
		}},
	} {
		t.Run(string(tc.check), func(t *testing.T) {
			o, f, s := recoveryCase(t, removeAccess)
			pending, ok := o.review(removeAccess, 10, s)
			if !ok {
				t.Fatal("preview")
			}
			tc.alter(f)
			r, ok := o.reconcile()
			want := suspensionDetail{tc.check, tc.run}
			if !ok || r.phase != "suspended" || r.failure != want || r.accessRun != 0 || !r.possibleExposure || o.confirm(pending) != accessRefused || f.calls != 0 {
				t.Fatal("wrong hold", r)
			}
			if f.checks.controls > 1 || f.checks.reads > 1 || strings.Contains(f.store.data, "private-filename") {
				t.Fatal("repeated or disclosed observations")
			}
			record, _, ok := decodeJournal(f.store.data, 42, f.store.head())
			if !ok || record.Version != 5 || record.Suspension.Detail == nil || *record.Suspension.Detail != want {
				t.Fatal("missing saved diagnosis")
			}
			reads, writes := f.checks.reads, f.store.writes
			f.extra = false
			next, ok := f.restart(t).reconcile()
			if !ok || next.failure != want || next.finding != permissionDesired || !next.blocked || next.accessRun != 0 || f.checks.reads != reads || f.store.writes != writes {
				t.Fatal("rewritten diagnosis", next)
			}
		})
	}
}

func TestSuspensionDiagnosticsLegacyAndInvalid(t *testing.T) {
	o, f, _ := recoveryCase(t, rotateAccess)
	f.extra = true
	if r, ok := o.reconcile(); !ok || !r.blocked {
		t.Fatal("setup")
	}
	for _, tc := range []struct {
		version uint64
		detail  *suspensionDetail
	}{
		{5, nil}, {5, &suspensionDetail{}}, {5, &suspensionDetail{"raw message", 77}},
		{5, &suspensionDetail{failedGrant, 77}}, {5, &suspensionDetail{failedControls, 77}},
		{5, &suspensionDetail{failedExchange, 0}}, {4, &suspensionDetail{failedGrant, 0}},
	} {
		r, _, _ := decodeJournal(f.store.data, 42, f.store.head())
		r.Version, r.Suspension.Detail = tc.version, tc.detail
		bad := &testJournal{data: encodeJournal(r)}
		if _, ok := openOperator(f, bad, 42, bad.head()); ok {
			t.Fatal("accepted invalid detail", tc)
		}
	}
	r, _, _ := decodeJournal(f.store.data, 42, f.store.head())
	r.Version, r.Suspension.Detail = 4, nil
	legacy := encodeJournal(r)
	if strings.Contains(legacy, "Detail") {
		t.Fatal("version 4 bytes changed")
	}
	f.store.data = legacy
	f.extra = false
	got, ok := f.restart(t).reconcile()
	if !ok || got.phase != "suspended" || !got.blocked || got.failure != (suspensionDetail{}) || got.finding != permissionDesired || f.store.data != legacy || f.checks.reads != 0 {
		t.Fatal("legacy hold changed")
	}
}

func TestSuspensionDiagnosticsHistory(t *testing.T) {
	o, f, s := historyCase(t, rotateAccess)
	approval, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(approval) != accessRotated {
		t.Fatal("rotation")
	}
	f.checks.during = func(v *recoverySamples) { v.results.isolation[1].returned++ }
	report, ok := o.reconcile()
	if !ok || report.failure != (suspensionDetail{failedIsolation, 77}) || report.operation != 10 {
		t.Fatal("rotated diagnosis", report)
	}
	f.pinHistory()
	rows, ok := f.reopenHistory(t).permissionHistory()
	if !ok || len(rows) != 6 || rows[5].failure != report.failure || rows[5].completed || !rows[5].possibleExposure {
		t.Fatal("missing authorized history")
	}
	for _, row := range rows[:5] {
		if row.failure != (suspensionDetail{}) {
			t.Fatal("reason attached to earlier change")
		}
	}
	f.session.administrator = false
	if rows, ok := o.permissionHistory(); ok || rows != nil {
		t.Fatal("unauthorized history")
	}
}

func TestSuspensionDiagnosticsPublication(t *testing.T) {
	o, f, _ := recoveryCase(t, rotateAccess)
	f.checks.incomplete = true
	f.store.fail, f.store.lost = f.store.writes+1, true
	r, ok := o.reconcile()
	if !ok || !r.reopenRequired || r.failure != (suspensionDetail{}) {
		t.Fatal("reported unacknowledged hold")
	}
	cat, sources, _, _ := startupCase(f)
	result := new(operationOwner).start(cat, sources)
	recovered := result.installations[42].report
	if result.blocked || !result.possibleExposure || recovered.failure != (suspensionDetail{failedCollection, 77}) || recovered.accessRun != 0 || f.checks.reads != 1 {
		t.Fatal("missing startup diagnosis", recovered)
	}
}

func TestSuspensionDiagnosticsFinalHead(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	check := p.accessFailure(9, s, 77, c.f.accessControl, func() (accessResults, bool) {
		f.store.data = initialJournal(42)
		return c.results()
	})
	if check != failedHead {
		t.Fatal(check)
	}
}

func TestSuspensionDiagnosticsReplayedRun(t *testing.T) {
	o, f, _ := recoveryCase(t, removeAccess)
	if r, ok := o.reconcile(); !ok || r.accessRun != 77 || r.failure != (suspensionDetail{}) {
		t.Fatal("healthy access", r)
	}
	f.checks.adjust = func(c *recoveryControls) { c.run = 77 }
	if r, ok := o.reconcile(); !ok || r.accessRun != 0 || r.failure != (suspensionDetail{Check: failedControls}) || f.checks.reads != 1 {
		t.Fatal("replayed run", r)
	}
}
