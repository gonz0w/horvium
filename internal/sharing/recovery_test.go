// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type recoveryFixture struct {
	*operatorFixture
	policy  permissionAuthority
	checks  accessFixture
	removed removedFixture
}

func (f *recoveryFixture) recoveryAuthority(installation, operation uint64) (permissionAuthority, uint64) {
	if installation != 42 {
		return permissionAuthority{}, f.now
	}
	return f.policy, f.now
}

func (f *recoveryFixture) restart(t *testing.T) *localOperator {
	t.Helper()
	o, ok := openOperator(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("restart")
	}
	return o
}

func recoveryCase(t *testing.T, a localAction) (*localOperator, *recoveryFixture, localSelection) {
	t.Helper()
	_, b, s := operatorCase(t, a)
	if a == prepareAccess {
		b.visitor = true
		*b.records() = fixturePublicAccounts()
		addVisitor(&b.members)
	}
	f := &recoveryFixture{b, permissionAuthority{b.session.actor, 33, 50}, accessFixture{run: 76, sample: newStricterCase(t)}, removedFixture{}}
	return f.restart(t), f, s
}

func TestRecoveryPreparation(t *testing.T) {
	o, f, s := recoveryCase(t, prepareAccess)
	if r, ok := o.reconcile(); !ok || r.phase != "initial" || r.operation != 0 || r.blocked {
		t.Fatal("initial")
	}
	preview, ok := o.review(prepareAccess, 10, s)
	if !ok {
		t.Fatal("review")
	}
	if r, ok := o.reconcile(); !ok || r.phase != "reserved" || !r.pendingReview || r.operation != 10 {
		t.Fatal("reservation")
	}
	restarted := f.restart(t)
	if r, ok := restarted.reconcile(); !ok || r.pendingReview || r.blocked || restarted.confirm(preview) != accessRefused {
		t.Fatal("approval revived")
	}
	next, ok := restarted.review(prepareAccess, 11, s)
	if !ok || restarted.confirm(next) != accessPrepared {
		t.Fatal("prepare")
	}
	writes := f.store.writes
	for _, stage := range []targetStage{preparing, established} {
		f.target.stage = stage
		r, ok := f.restart(t).reconcile()
		if !ok || r.phase != "complete" || r.selection != s || r.stage != stage || r.finding != permissionDesired || r.blocked || r.possibleExposure ||
			r.actor != f.auth.actor || r.aclGeneration != f.binding.acl.generation || f.store.writes != writes || f.steps != "W" {
			t.Fatal("lost completion", r)
		}
	}
}

func TestRecoveryInterruptedPreparation(t *testing.T) {
	for _, want := range []permissionFinding{permissionPrior, permissionDesired, permissionUnknown} {
		o, f, s := recoveryCase(t, prepareAccess)
		f.skip = want == permissionPrior
		f.writeLost = true
		r, ok := o.review(prepareAccess, 10, s)
		if !ok || o.confirm(r) != accessUncertain {
			t.Fatal("intent")
		}
		if want == permissionUnknown {
			f.extra = true
		}
		restarted := f.restart(t)
		report, ok := restarted.reconcile()
		if !ok || report.phase != "intent" || !report.blocked || !report.possibleExposure || report.finding != want {
			t.Fatal("intent misreported", report)
		}
		if _, ok := restarted.review(prepareAccess, 11, s); ok || f.store.writes != 2 || f.steps != "W" {
			t.Fatal("replayed intent")
		}
	}
}

func TestRecoveryLifecycle(t *testing.T) {
	for _, tc := range []struct {
		action  localAction
		fail    bool
		phase   string
		outcome operatorOutcome
	}{
		{rotateAccess, false, "rotated", accessRotated}, {rotateAccess, true, "rotating", accessUncertain},
		{removeAccess, false, "removed", accessRemoved}, {removeAccess, true, "removing", accessUncertain},
	} {
		o, f, s := recoveryCase(t, tc.action)
		f.available = !tc.fail
		r, ok := o.review(tc.action, 10, s)
		if !ok || o.confirm(r) != tc.outcome {
			t.Fatal("setup")
		}
		writes, calls := f.store.writes, f.calls+f.retiredCalls
		for _, owner := range []*localOperator{o, f.restart(t)} {
			got, ok := owner.reconcile()
			if !ok || got.phase != tc.phase || got.action != tc.action || got.operation != 10 || got.actor != f.decision.actor || got.selection != s ||
				got.possibleExposure != tc.fail || got.blocked != (tc.phase != "rotated") {
				t.Fatal("wrong disposition", got)
			}
			if tc.phase == "rotated" && (got.finding != permissionDesired || got.credentialGeneration != 3) {
				t.Fatal("unverified successor")
			}
			if tc.phase == "removed" && (got.finding != permissionUnknown || got.aclGeneration != 7) {
				t.Fatal("removal misrepresented")
			}
			if writes != f.store.writes || calls != f.calls+f.retiredCalls {
				t.Fatal("replayed")
			}
		}
	}
}

func TestRecoverySuspension(t *testing.T) {
	for _, rotate := range []bool{false, true} {
		o, f, s := recoveryCase(t, rotateAccess)
		preview, ok := o.review(rotateAccess, 10, s)
		if !ok {
			t.Fatal("review")
		}
		if rotate && o.confirm(preview) != accessRotated {
			t.Fatal("rotation")
		}
		old := f.store.head()
		writes := f.store.writes
		f.extra = true
		got, ok := o.reconcile()
		if !ok || got.phase != "suspended" || got.suspendedBy != f.session.actor || !got.blocked || !got.possibleExposure || got.finding != permissionUnknown ||
			got.pendingReview || f.store.writes != writes+1 {
			t.Fatal("drift not held", got)
		}
		f.extra = false
		if o.confirm(preview) != accessRefused {
			t.Fatal("pending review survived")
		}
		if _, ok := openOperator(f, f.store, 42, old); ok {
			t.Fatal("stale head")
		}
		restarted := f.restart(t)
		got, ok = restarted.reconcile()
		if !ok || !got.blocked || got.phase != "suspended" || got.finding != permissionDesired || !got.possibleExposure || f.store.writes != writes+1 {
			t.Fatal("automatic clearance", got)
		}
		if _, ok := restarted.review(rotateAccess, 11, s); ok {
			t.Fatal("accepted change")
		}
		// A stale provider claiming an empty first-use target cannot erase the hold.
		f.localFixture, _ = localCase()
		f.session.actor = f.auth.actor
		if _, ok := restarted.review(prepareAccess, 12, s); ok {
			t.Fatal("overwrote suspension")
		}
	}
}

func TestRecoveryPublicationFailure(t *testing.T) {
	for _, lost := range []bool{false, true} {
		o, f, s := recoveryCase(t, rotateAccess)
		f.store.fail, f.store.lost = f.store.writes+1, lost
		f.binding.acl.other = readFile
		got, ok := o.reconcile()
		if !ok || !got.reopenRequired || !got.blocked || !got.possibleExposure {
			t.Fatal("unsafe acknowledgement", got)
		}
		writes := f.store.writes
		f.binding.acl.other = 0
		if _, ok := o.review(rotateAccess, 10, s); ok {
			t.Fatal("continued")
		}
		if got, ok = o.reconcile(); !ok || !got.reopenRequired || f.store.writes != writes {
			t.Fatal("blind retry")
		}
		if lost {
			got, ok = f.restart(t).reconcile()
			if !ok || got.phase != "suspended" || !got.blocked {
				t.Fatal("lost hold")
			}
		}
	}
}

func TestRecoverySessionAndHead(t *testing.T) {
	for _, change := range []func(*recoveryFixture){
		func(f *recoveryFixture) { f.session.administrator = false },
		func(f *recoveryFixture) { f.policy.actor++ },
		func(f *recoveryFixture) { f.now = f.policy.expires },
		func(f *recoveryFixture) { f.localFixture.during = func(int) { f.session.session++ } },
		func(f *recoveryFixture) { f.localFixture.during = func(int) { f.policy.revision++ } },
	} {
		o, f, _ := recoveryCase(t, rotateAccess)
		change(f)
		if got, ok := o.reconcile(); ok || got != (recoveryReport{}) || f.store.writes != 3 {
			t.Fatal("disclosed status")
		}
	}
	o, f, s := recoveryCase(t, rotateAccess)
	f.localFixture.during = func(int) {
		if _, ok := o.reconcile(); ok {
			t.Fatal("reentry")
		}
		f.store.data = initialJournal(42)
	}
	got, ok := o.reconcile()
	if !ok || !got.reopenRequired || !got.possibleExposure || got.operation != 0 || f.store.writes != 3 {
		t.Fatal("stale status", got)
	}
	if _, ok := o.review(rotateAccess, 10, s); ok {
		t.Fatal("stale owner")
	}
}

func TestSuspensionRecordValidation(t *testing.T) {
	o, f, _ := recoveryCase(t, rotateAccess)
	f.alias = true
	if got, ok := o.reconcile(); !ok || got.phase != "suspended" {
		t.Fatal("setup")
	}
	for _, change := range []func(*journalRecord){
		func(r *journalRecord) { r.Version = 1 }, func(r *journalRecord) { r.Phase = "complete" },
		func(r *journalRecord) { r.Suspension = nil }, func(r *journalRecord) { r.Suspension.Actor = 0 },
		func(r *journalRecord) { r.Result = 0 }, func(r *journalRecord) { r.Removal = &savedRemoval{} },
	} {
		r, _, _ := decodeJournal(f.store.data, 42, f.store.head())
		change(&r)
		bad := &testJournal{data: encodeJournal(r)}
		if _, ok := openOperator(f, bad, 42, bad.head()); ok {
			t.Fatal("invalid hold")
		}
	}
}

func TestRecoveryLostCompletionReply(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, f, s := recoveryCase(t, action)
		preview, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("review")
		}
		f.store.fail, f.store.lost = f.store.writes+2, true
		if o.confirm(preview) != accessUncertain {
			t.Fatal("expected lost reply")
		}
		writes := f.store.writes
		if got, ok := o.reconcile(); !ok || !got.reopenRequired || got.operation != 0 {
			t.Fatal("trusted stale owner", got)
		}
		// A fresh external source must corroborate the replacement after a
		// lost reply. The in-memory lifecycle is still in reconciliation.
		if action == rotateAccess {
			f.lifecycle = &credentialLifecycle{binding: f.approved.next, service: 11, incarnation: 21, operation: 10, phase: activeCredential}
		}
		got, ok := f.restart(t).reconcile()
		if !ok || got.operation != 10 || got.action != action || got.possibleExposure || got.reopenRequired || f.store.writes != writes ||
			got.blocked != (action == removeAccess) {
			t.Fatal("missing historical completion", got)
		}
	}
}

func TestRecoveryRejectsStalePreparedACL(t *testing.T) {
	o, f, s := recoveryCase(t, prepareAccess)
	r, ok := o.review(prepareAccess, 10, s)
	if !ok || o.confirm(r) != accessPrepared {
		t.Fatal("setup")
	}
	f.binding.acl.generation++
	got, ok := o.reconcile()
	if !ok || got.phase != "suspended" || !got.possibleExposure || got.aclGeneration == f.binding.acl.generation {
		t.Fatal("drifting ACL accepted", got)
	}
}
