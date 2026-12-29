// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type rotationFixture struct {
	rotationFiles     [5]withdrawalFilesystem
	rotationInventory preservationTree
	adjustInventory   func(*preservationTree)
	sample            stricterCase
	duringCutover     func(*cutoverProof)
	cutoverCalls      int
	missingCutover    bool
	*removalBackend
	approved                            rotationRequest
	retiredCalls, replacementCalls      int
	beforeReplacement, afterReplacement func()
}

func (b *rotationFixture) rotationAuthority(r rotationRequest) (permissionAuthority, uint64) {
	if r != b.approved {
		return permissionAuthority{}, b.now
	}
	return b.decision, b.now
}

func (b *rotationFixture) retirement(r rotationRequest) (withdrawalTrace, bool) {
	b.retiredCalls++
	record, _, ok := decodeJournal(b.store.data, 42, b.store.head())
	if b.beforeReplacement != nil {
		b.beforeReplacement()
	}
	trace := b.evidence.withdrawalTrace
	trace.filesystems = b.rotationFiles
	return trace, ok && record.Phase == "rotating" && r == b.approved && b.lifecycle.phase == withdrawing && b.available
}

func (b *rotationFixture) replacement(r rotationRequest) bool {
	b.replacementCalls++
	if r != b.approved || b.lifecycle.phase != restartVerified || b.lifecycle.binding.active {
		return false
	}
	d := b.effective.(*testDirectory)
	row := d.smbNames["reader"]
	row.epoch = b.lifecycle.epoch()
	row.credentialGeneration = r.next.generation
	d.smbNames["reader"], d.sids[testSID] = row, row
	if b.afterReplacement != nil {
		b.afterReplacement()
	}
	return true
}

func (b *rotationFixture) open(t *testing.T) *localPermissions {
	t.Helper()
	p, ok := openLocalPermissions(b, b.store, 42, b.store.head())
	if !ok {
		t.Fatal("rotation restart")
	}
	return p
}

func rotationCase(t *testing.T) (*localPermissions, *rotationFixture) {
	t.Helper()
	_, f := removalWorkflowCase(t)
	next := f.lifecycle.binding
	next.generation++
	sample := newStricterCase(t)
	b := &rotationFixture{sample: sample, removalBackend: f, approved: rotationRequest{retiredContexts: [3]uint64{401, 402, 403}, control: sample.f.accessControl, retiredLabel: 25, selection: f.request.selection, grant: 9, operation: 10, run: 77, target: f.request.target, next: next}}
	b.pinRotationTree()
	b.rotationFiles = b.stageFiles(b.rotationInventory)
	return b.open(t), b
}

// Construct fresh old-handle evidence for another operation on the successor.
func (b *rotationFixture) advance(g grantReview) {
	r := &b.approved
	r.grant, r.operation = r.operation, r.operation+1
	r.run++
	r.target.binding = r.next
	r.target.scope = g.sampleScope(r.run)
	b.rotationInventory.scope = r.target.scope
	r.target.handle++
	r.next.generation++
	for i := range b.evidence.steps {
		step := &b.evidence.steps[i]
		step.operation = r.operation
		step.target = r.target
		step.generation = r.target.binding.generation
		step.incarnation++
	}
	b.evidence.populateActivity()
	b.supplyIdentities()
	b.rotationFiles = b.stageFiles(b.rotationInventory)
}

func TestLocalRotation(t *testing.T) {
	p, b := rotationCase(t)
	old := b.store.head()
	root := b.binding.acl
	b.beforeReplacement = func() {
		if p.rotateLocal(b.approved) != rotationRefused {
			t.Fatal("reentered")
		}
	}
	if p.rotateLocal(b.approved) != rotationComplete || b.retiredCalls != 1 || b.replacementCalls != 1 || b.binding.acl != root || b.steps != "W" {
		t.Fatal("rotation failed or rewrote permissions")
	}
	b.beforeReplacement = nil
	if status, generation := readRotation(b.store, 42, b.store.head(), 9, 10); status != rotationComplete || generation != 3 {
		t.Fatal("completion")
	}
	if status, _ := readRotation(b.store, 42, old, 9, 10); status != rotationUncertain {
		t.Fatal("stale head")
	}
	if status, _ := readRotation(b.store, 42, b.store.head(), 8, 10); status != rotationUncertain {
		t.Fatal("wrong predecessor")
	}
	p = b.open(t)
	if _, ok := p.establishedGrant(9, b.approved.selection); ok || p.rotateLocal(b.approved) != rotationRefused {
		t.Fatal("prior grant accepted")
	}
	g, ok := p.establishedGrant(10, b.approved.selection)
	if !ok || g.binding.secretBinding != b.approved.next || g.epoch != (serviceEpoch{11, 21, 10}) || g.binding.acl != root {
		t.Fatal("missing successor")
	}
	c := newStricterCase(t)
	if p.verifyAccess(10, b.approved.selection, 77, c.f.accessControl, c.results) {
		t.Fatal("accepted prior login and ACL samples")
	}
	// The same file controls work under a freshly observed successor session.
	scope := g.sampleScope(78)
	for i := range c.rows {
		c.rows[i].scope = scope
	}
	c.before.sample.scope, c.after.sample.scope = scope, scope
	c.f.session += 10
	for i := range c.attempts {
		c.attempts[i].scope = scope
		c.attempts[i].session = c.f.session
	}
	for i := range c.logins {
		row := &c.logins[i]
		row.scope.sampleScope = scope
		row.scope.fileCredential = g.binding.secretBinding
		if row.service == smbLogin && row.result == authenticatedLogin {
			row.session = c.f.session
		}
	}
	if !p.verifyAccess(10, b.approved.selection, 78, c.f.accessControl, c.results) {
		t.Fatal("fresh successor access rejected")
	}
	b.advance(g)
	if p.rotateLocal(b.approved) != rotationComplete {
		t.Fatal("second rotation")
	}
	p = b.open(t)
	g, ok = p.establishedGrant(11, b.approved.selection)
	if !ok || g.binding.secretBinding.generation != 4 || g.epoch.incarnation != 22 {
		t.Fatal("second restart")
	}
	b.advance(g)
	r := &b.request
	r.preparation, r.operation, r.run, r.target = 11, 12, b.approved.run, b.approved.target
	for i := range r.baseline.objects {
		r.baseline.objects[i].scope = r.target.scope
		scope := r.target.scope
		scope.epoch = serviceEpoch{11, 23, 12}
		scope.aclGeneration++
		b.evidence.after.objects[i].scope = scope
		b.evidence.scope = scope
	}
	b.evidence.evaluation.epoch = b.evidence.scope.epoch
	b.evidence.denial = b.evidence.steps[4]
	b.evidence.denial.stage = grantRemoved
	b.evidence.populateActivity()
	b.pinTree(t)
	if p.removeLocal(*r) != removalComplete {
		t.Fatal("removal after rotation")
	}
	if status, _ := readRemoval(b.store, 42, b.store.head(), 11, 12); status != removalComplete {
		t.Fatal("missing removal")
	}
	f := &recoveryFixture{
		operatorFixture: &operatorFixture{rotationFixture: b, session: operatorSession{b.decision.actor, 12, true}},
		policy:          permissionAuthority{b.decision.actor, 33, 50},
	}
	if got, ok := f.restart(t).reconcile(); !ok || got.removalRun != r.run+1 || got.operation != 12 || got.possibleExposure {
		t.Fatal("missing fresh removal after rotation", got)
	}
	if _, ok := b.open(t).establishedGrant(11, r.selection); ok {
		t.Fatal("restored removed credential")
	}
}

func TestRotationPreconditions(t *testing.T) {
	for name, change := range map[string]func(*rotationFixture){
		"expired":     func(b *rotationFixture) { b.now = b.decision.expires },
		"wrong run":   func(b *rotationFixture) { b.approved.run++ },
		"wrong scope": func(b *rotationFixture) { b.approved.target.scope.groupDigest[0]++ },
		"not newer":   func(b *rotationFixture) { b.approved.next.generation-- },
		"account":     func(b *rotationFixture) { b.approved.next.subject.uid++ },
		"management":  func(b *rotationFixture) { b.approved.next.smbOnly = false },
		"empty":       func(b *rotationFixture) { b.target.current.contents = emptyTree },
		"drift":       func(b *rotationFixture) { b.revision++ },
		"repeated":    func(b *rotationFixture) { b.approved.operation = 9 },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := rotationCase(t)
			change(b)
			if p.rotateLocal(b.approved) != rotationRefused || b.retiredCalls != 0 || b.store.writes != 3 || b.lifecycle.phase != activeCredential {
				t.Fatal("unsafe intent")
			}
		})
	}
	p, b := rotationCase(t)
	altered := b.approved
	altered.target.handle++
	if p.rotateLocal(altered) != rotationRefused {
		t.Fatal("wrong approval")
	}
}

func TestRotationReconciliation(t *testing.T) {
	for name, change := range map[string]func(*rotationFixture){
		"after intent": func(b *rotationFixture) {
			b.localFixture.during = func(int) {
				if b.store.writes == 4 {
					b.extra = true
				}
			}
		},
		"missing":    func(b *rotationFixture) { b.available = false },
		"old handle": func(b *rotationFixture) { b.evidence.steps[3].denial.returnedBytes++ },
		"login":      func(b *rotationFixture) { b.evidence.steps[4].loginDenied = false },
		"expired":    func(b *rotationFixture) { b.beforeReplacement = func() { b.now = b.decision.expires } },
		"stale SID": func(b *rotationFixture) {
			b.afterReplacement = func() { b.effective.(*testDirectory).sids[testSID] = directoryFixture().sids[testSID] }
		},
		"stale name": func(b *rotationFixture) {
			b.afterReplacement = func() { b.effective.(*testDirectory).smbNames["reader"] = directoryFixture().smbNames["reader"] }
		},
		"root":       func(b *rotationFixture) { b.afterReplacement = func() { b.binding.acl.generation++ } },
		"membership": func(b *rotationFixture) { b.afterReplacement = func() { b.extra = true } },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := rotationCase(t)
			change(b)
			if p.rotateLocal(b.approved) != rotationUncertain || b.store.writes != 4 {
				t.Fatal("missing hold")
			}
			if b.afterReplacement == nil && b.replacementCalls != 0 {
				t.Fatal("premature replacement")
			}
			if name == "after intent" && b.retiredCalls != 0 {
				t.Fatal("continued after drift")
			}
			b.checkBlocked(t)
			if b.open(t).rotateLocal(b.approved) != rotationRefused {
				t.Fatal("replay")
			}
		})
	}
}

func TestRotationPublication(t *testing.T) {
	for _, tc := range []struct {
		fail  int
		lost  bool
		phase string
	}{{4, false, "complete"}, {4, true, "rotating"}, {5, false, "rotating"}, {5, true, "rotated"}} {
		p, b := rotationCase(t)
		b.store.fail, b.store.lost = tc.fail, tc.lost
		if p.rotateLocal(b.approved) != rotationUncertain || p.rotateLocal(b.approved) != rotationRefused {
			t.Fatal("unsafe retry")
		}
		r, _, ok := decodeJournal(b.store.data, 42, b.store.head())
		if !ok || r.Phase != tc.phase || tc.fail == 4 && b.retiredCalls != 0 {
			t.Fatal("unexpected journal")
		}
		status, _ := readRotation(b.store, 42, b.store.head(), 9, 10)
		if (status == rotationComplete) != (tc.phase == "rotated") {
			t.Fatal("wrong disposition")
		}
		if tc.phase == "rotating" {
			b.checkBlocked(t)
		}
	}
}

func TestRotationCorruption(t *testing.T) {
	p, b := rotationCase(t)
	if p.rotateLocal(b.approved) != rotationComplete {
		t.Fatal("setup")
	}
	for _, change := range []func(*journalRecord){
		func(r *journalRecord) { r.Version = 1 }, func(r *journalRecord) { r.Phase = "complete" }, func(r *journalRecord) { r.Rotation = nil },
		func(r *journalRecord) { r.Rotation.Actor = 0 }, func(r *journalRecord) { r.Rotation.Operation = 9 }, func(r *journalRecord) { r.Rotation.Generation = 2 },
		func(r *journalRecord) { r.Rotation.Incarnation = 20 }, func(r *journalRecord) { r.Phase = "rotating" }, func(r *journalRecord) { r.Rotation.PriorGeneration++ },
	} {
		r, _, _ := decodeJournal(b.store.data, 42, b.store.head())
		change(&r)
		bad := &testJournal{data: encodeJournal(r)}
		if _, ok := openLocalPermissions(b, bad, 42, bad.head()); ok {
			t.Fatal("accepted corrupted record")
		}
	}
}
