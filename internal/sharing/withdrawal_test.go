// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

type removalBackend struct {
	finalWithdrawalCheck func()
	before               preservationTree
	adjustTree           func(*preservationTree)
	*localFixture
	request   removalRequest
	decision  permissionAuthority
	evidence  removalResults
	calls     int
	available bool
	during    func()
}

func (b *removalBackend) removalAuthority(r removalRequest) (permissionAuthority, uint64) {
	if b.finalWithdrawalCheck != nil && b.lifecycle.phase == grantRemoved {
		b.finalWithdrawalCheck()
		b.finalWithdrawalCheck = nil
	}
	if r != b.request {
		return permissionAuthority{}, b.now
	}
	return b.decision, b.now
}

func (b *removalBackend) withdrawal(r removalRequest) (removalResults, bool) {
	b.calls++
	record, _, ok := decodeJournal(b.store.data, 42, b.store.head())
	if !ok || record.Phase != "removing" || r != b.request || b.lifecycle.phase != withdrawing {
		return removalResults{}, false
	}
	if b.during != nil {
		b.during()
	}
	return b.evidence, b.available
}

func removalWorkflowCase(t *testing.T) (*localPermissions, *removalBackend) {
	t.Helper()
	_, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	tree, e, before, end := removalCase(t)
	request := removalRequest{selection: s, preparation: 9, operation: 10, run: tree.run, target: testTarget(e.lifecycle),
		baseline: removalReview{before.acl, [6]accessSample(before.objects), before.controls}}
	steps := [5]withdrawalObservation(withdrawalSteps(e))
	for i := range steps {
		steps[i].operation = 10
	}
	end.denial.operation = 10
	end.denialScope.epoch.operation = 10
	for i := range end.after.objects {
		end.after.objects[i].scope.epoch.operation = 10
	}
	b := &removalBackend{localFixture: f, request: request, decision: permissionAuthority{5, 12, 40}, available: true,
		evidence: removalResults{
			evaluation:      fixtureEvaluation(f.registration, f.revision, end.after.acl, end.denialScope.epoch),
			withdrawalTrace: withdrawalTrace{steps: steps}, after: removalReview{end.after.acl, [6]accessSample(end.after.objects), end.after.controls},
			denial: end.denial, scope: end.denialScope,
		}}
	b.evidence.populateActivity()
	b.pinTree(t)
	return b.reopen(t), b
}

func (b *removalBackend) reopen(t *testing.T) *localPermissions {
	t.Helper()
	p, ok := openLocalPermissions(b, b.store, 42, b.store.head())
	if !ok {
		t.Fatal("restart")
	}
	return p
}

func (b *removalBackend) checkBlocked(t *testing.T) {
	t.Helper()
	p := b.reopen(t)
	writes, calls := b.store.writes, b.calls
	if _, ok := p.establishedGrant(9, b.request.selection); ok {
		t.Fatal("restored grant")
	}
	if p.removeLocal(b.request) != removalRefused {
		t.Fatal("replayed withdrawal")
	}
	// Even a stale provider offering apparently eligible first-use facts cannot reopen a retired grant.
	f, _ := localCase()
	b.localFixture.permissionFixture = f.permissionFixture
	if _, ok := p.selectLocal(11, b.request.selection); ok || writes != b.store.writes || calls != b.calls {
		t.Fatal("regrant after restart")
	}
}

func TestLocalRemovalAndRestart(t *testing.T) {
	p, b := removalWorkflowCase(t)
	old := b.store.head()
	b.during = func() {
		if p.removeLocal(b.request) != removalRefused {
			t.Fatal("reentered workflow")
		}
		if _, ok := p.establishedGrant(9, b.request.selection); ok {
			t.Fatal("observed grant during removal")
		}
	}
	if p.removeLocal(b.request) != removalComplete || b.calls != 1 || b.lifecycle.phase != grantRemoved || b.lifecycle.binding.active || b.store.writes != 5 {
		t.Fatal("missing verified removal")
	}
	if status, generation := readRemoval(b.store, 42, b.store.head(), 9, 10); status != removalComplete || generation != 7 {
		t.Fatal("lost completion")
	}
	if status, _ := readCompletion(b.store, 42, b.store.head(), 9); status != permissionUncertain {
		t.Fatal("reported old permission completion")
	}
	for _, key := range [][2]uint64{{8, 10}, {9, 11}} {
		if status, _ := readRemoval(b.store, 42, b.store.head(), key[0], key[1]); status != removalUncertain {
			t.Fatal("wrong operation")
		}
	}
	if status, _ := readRemoval(b.store, 42, old, 9, 10); status != removalUncertain {
		t.Fatal("stale head")
	}
	b.checkBlocked(t)
}

func TestLocalRemovalPreconditions(t *testing.T) {
	for name, change := range map[string]func(*removalBackend){
		"authority":          func(b *removalBackend) { b.decision.actor = 0 },
		"expired":            func(b *removalBackend) { b.decision.expires = b.now },
		"selection":          func(b *removalBackend) { b.request.selection.user = "other" },
		"membership":         func(b *removalBackend) { b.extra = true },
		"operation":          func(b *removalBackend) { b.request.operation = 9 },
		"wrong handle file":  func(b *removalBackend) { b.request.target.fileGeneration++ },
		"run":                func(b *removalBackend) { b.request.run++ },
		"baseline":           func(b *removalBackend) { b.request.baseline.objects[1].content[0]++ },
		"drifting authority": func(b *removalBackend) { b.localFixture.during = func(int) { b.decision.revision++ } },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := removalWorkflowCase(t)
			change(b)
			if p.removeLocal(b.request) != removalRefused || b.calls != 0 || b.store.writes != 3 || b.lifecycle.phase != activeCredential {
				t.Fatal("unsafe removal")
			}
		})
	}
}

func TestLocalRemovalReconciliation(t *testing.T) {
	for name, change := range map[string]func(*removalBackend){
		"order":            func(b *removalBackend) { steps := &b.evidence.steps; steps[0], steps[1] = steps[1], steps[0] },
		"changed baseline": func(b *removalBackend) { b.during = func() { b.lifecycle.removal.controls.childACLs[0]++ } },
		"no evidence":      func(b *removalBackend) { b.available = false },
		"after intent": func(b *removalBackend) {
			b.localFixture.during = func(int) {
				if b.store.writes == 4 {
					b.extra = true
				}
			}
		},
		"session":      func(b *removalBackend) { b.evidence.steps[1].sessionsClosed = false },
		"restart":      func(b *removalBackend) { b.evidence.steps[4].incarnation-- },
		"handle":       func(b *removalBackend) { b.evidence.steps[3].target.handle++ },
		"child":        func(b *removalBackend) { b.evidence.after.objects[1].content[0]++ },
		"root":         func(b *removalBackend) { b.evidence.after.acl.root = dirRights },
		"fresh denial": func(b *removalBackend) { b.evidence.denial.denial.committedBytes++ },
		"expired":      func(b *removalBackend) { b.during = func() { b.now = b.decision.expires } },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := removalWorkflowCase(t)
			change(b)
			if p.removeLocal(b.request) != removalUncertain || b.store.writes != 4 {
				t.Fatal("missing unresolved removal")
			}
			if name == "after intent" && b.calls != 0 {
				t.Fatal("continued after drift")
			}
			b.checkBlocked(t)
		})
	}
}

func TestRemovalJournalCuts(t *testing.T) {
	for _, tc := range []struct {
		fail  int
		lost  bool
		phase string
		calls int
	}{{4, false, "complete", 0}, {4, true, "removing", 0}, {5, false, "removing", 1}, {5, true, "removed", 1}} {
		p, b := removalWorkflowCase(t)
		b.store.fail, b.store.lost = tc.fail, tc.lost
		if p.removeLocal(b.request) != removalUncertain || b.calls != tc.calls || p.removeLocal(b.request) != removalRefused {
			t.Fatal("unsafe retry")
		}
		r, _, ok := decodeJournal(b.store.data, 42, b.store.head())
		if !ok || r.Phase != tc.phase {
			t.Fatal("incorrect persisted state")
		}
		status, _ := readRemoval(b.store, 42, b.store.head(), 9, 10)
		if (status == removalComplete) != (tc.phase == "removed") {
			t.Fatal("misreported completion")
		}
		if tc.phase != "complete" {
			b.checkBlocked(t)
		}
	}
}

func TestRemovalRecordValidation(t *testing.T) {
	p, b := removalWorkflowCase(t)
	if p.removeLocal(b.request) != removalComplete {
		t.Fatal("setup")
	}
	data := strings.ToLower(b.store.data)
	if strings.Contains(data, "handle") || strings.Contains(data, "session") {
		t.Fatal("saved handle material")
	}
	for _, change := range []func(*journalRecord){
		func(r *journalRecord) { r.Version = 1 }, func(r *journalRecord) { r.Removal = nil }, func(r *journalRecord) { r.Phase = "complete" },
		func(r *journalRecord) { r.Removal.Operation = 9 }, func(r *journalRecord) { r.Removal.Run = 0 }, func(r *journalRecord) { r.Removal.Actor = 0 },
		func(r *journalRecord) { r.Removal.Generation = r.Result }, func(r *journalRecord) { r.Removal.Incarnation = r.Review.Incarnation },
		func(r *journalRecord) { r.Phase = "removing" },
	} {
		r, _, _ := decodeJournal(b.store.data, 42, b.store.head())
		change(&r)
		bad := &testJournal{data: encodeJournal(r)}
		if _, ok := openLocalPermissions(b, bad, 42, bad.head()); ok {
			t.Fatal("accepted inconsistent removal")
		}
	}
}

func TestRemovalRequiresSpecificApproval(t *testing.T) {
	p, b := removalWorkflowCase(t)
	altered := b.request
	altered.target.handle++
	if p.removeLocal(altered) != removalRefused || b.calls != 0 || b.store.writes != 3 {
		t.Fatal("reused approval for a different handle")
	}
	// Version 1 encoding must omit the new field even on a completed record.
	if strings.Contains(b.store.data, "Removal") {
		t.Fatal("changed version 1 encoding")
	}
}
