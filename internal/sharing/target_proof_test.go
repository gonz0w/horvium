// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strconv"
	"testing"
)

func TestPopulatedTargetProof(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	if check() != "" {
		t.Fatal("baseline")
	}
	good := r.target
	for name, change := range map[string]func(*targetProof){
		"missing":          func(p *targetProof) { *p = targetProof{} },
		"stale":            func(p *targetProof) { p.scope.run-- },
		"stage":            func(p *targetProof) { p.stage = retired },
		"outage":           func(p *targetProof) { p.checkpoint.elapsedMS++ },
		"enrollment":       func(p *targetProof) { p.dataset.enrolled.revision++ },
		"root":             func(p *targetProof) { p.dataset.location.rootGeneration++ },
		"empty":            func(p *targetProof) { p.dataset.contents = emptyTree },
		"underlay":         func(p *targetProof) { p.dataset.underlayInaccessible = false },
		"foreign":          func(p *targetProof) { p.dataset.kind = systemStorage },
		"partial":          func(p *targetProof) { p.complete = false },
		"revision":         func(p *targetProof) { p.revision++ },
		"remount":          func(p *targetProof) { p.mounts[0].generation++ },
		"unknown":          func(p *targetProof) { p.mountCount = 0 },
		"negative":         func(p *targetProof) { p.exportCount = -1 },
		"too many mounts":  func(p *targetProof) { p.mountCount = maxInventoryRows + 1 },
		"too many exports": func(p *targetProof) { p.exportCount = maxInventoryRows + 1 },
		"hidden mount":     func(p *targetProof) { p.mounts[255] = p.mounts[0] },
		"hidden export":    func(p *targetProof) { p.exports[255] = exportRecord{31, 32, "/fixture/files"} },
		"extra mount":      func(p *targetProof) { p.mountCount++; p.mounts[1] = mountRecord{51, 52, 31, 33, "/other"} },
		"export":           func(p *targetProof) { p.exportCount++; p.exports[0] = exportRecord{31, 32, "/fixture/files/sub"} },
	} {
		change(&r.target)
		if got := check(); got != failedIsolation {
			t.Fatal(name, got)
		}
		r.target = good
	}
}

func TestTargetProofInventory(t *testing.T) {
	s := newStricterCase(t).f.tree.grant.sampleScope(77)
	p := fixtureTargetProof(s, activeCredential)
	p.mountCount, p.exportCount = 3, 2
	p.mounts[1] = mountRecord{50, 1, 31, 33, "/fixture"}
	p.mounts[2] = mountRecord{51, 1, 31, 34, "/fixture/other"}
	p.exports[0] = exportRecord{31, 34, "/fixture/other/photos"}
	p.exports[1] = exportRecord{31, 33, "/fixture/archive"}
	check := func() bool { return p.matches(s, activeCredential, restrictedCheckpoint{}) }
	pin := func() {
		v := targetInventory{revision: p.revision, complete: true, mounts: p.mounts[:3], otherExports: p.exports[:2]}
		s.inventoryDigest = v.digest()
		p.scope = s
	}
	pin()
	p.mounts[0], p.mounts[1] = p.mounts[1], p.mounts[0]
	p.exports[0], p.exports[1] = p.exports[1], p.exports[0]
	if !check() {
		t.Fatal("unordered")
	}
	for _, x := range []exportRecord{{31, 33, "/fixture"}, {31, 33, "/fixture/other/photos"}, {31, 32, "/fixture/files"}} {
		p.exports[1] = x
		pin()
		if check() {
			t.Fatal("unsafe even with matching digest", x)
		}
	}
}

func TestTargetProofWithdrawal(t *testing.T) {
	for i := range 5 {
		p, b := rotationCase(t)
		b.evidence.targets[i].stage = activeCredential
		if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 0 || b.lifecycle.phase != reconcile {
			t.Fatal("rotation", i)
		}
		q, m := removalWorkflowCase(t)
		m.evidence.targets[i].mounts[0].generation++
		if q.removeLocal(m.request) != removalUncertain || m.lifecycle.phase != reconcile || m.calls != 1 {
			t.Fatal("removal", i)
		}
	}
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.access.target.scope.credentialGeneration-- }
	if p.rotateLocal(b.approved) != rotationUncertain || b.open(t).rotateLocal(b.approved) != rotationRefused || b.replacementCalls != 1 {
		t.Fatal("cutover")
	}
	q, m := removalWorkflowCase(t)
	m.evidence.finalTarget = m.evidence.targets[4]
	if q.removeLocal(m.request) != removalUncertain || m.lifecycle.phase != reconcile {
		t.Fatal("removed")
	}
	o, g := completedRemoval(t)
	g.removed.sample = func(v *removedSamples) { v.target.scope.run-- }
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || g.calls != 1 {
		t.Fatal("stale terminal proof", r)
	}
}

func TestTargetProofContinuity(t *testing.T) {
	for i := range 5 {
		o, f, s := recoveryCase(t, rotateAccess)
		preview, ok := o.review(rotateAccess, 10, s)
		if !ok {
			t.Fatal("preview")
		}
		requestOutage(f)
		supply := f.checks.during
		f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[i].policy.target.checkpoint.helper.generation++ }
		if r, ok := o.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedCollection || r.continuityRun != 0 || r.accessRun != 0 || o.confirm(preview) != accessRefused {
			t.Fatal(i, r)
		}
	}
	owner, _, f, c := readinessCase(t, rotateAccess)
	f.checks.during = func(v *recoverySamples) { v.results.target.dataset.location.mount++ }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedIsolation || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
}

func fixtureTargetProof(s sampleScope, stage credentialPhase) targetProof {
	p := targetProof{scope: s, stage: stage, dataset: fixtureTarget(syntheticGrant().acl).current, revision: 9, complete: true, mountCount: 1}
	p.mounts[0] = mountRecord{41, 42, 31, 32, "/fixture/files"}
	return p
}

func TestTargetProofFullInventory(t *testing.T) {
	scope := newStricterCase(t).f.tree.grant.sampleScope(77)
	p := fixtureTargetProof(scope, activeCredential)
	p.mountCount, p.exportCount = maxInventoryRows, maxInventoryRows
	for i := 1; i < len(p.mounts); i++ {
		id := uint64(i + 100)
		p.mounts[i] = mountRecord{id, 1, 31, id, "/other/" + strconv.Itoa(i)}
		p.exports[i] = exportRecord{31, id, p.mounts[i].path}
	}
	p.exports[0] = exportRecord{31, 101, "/other/1/sub"}
	v := targetInventory{revision: p.revision, complete: true, mounts: p.mounts[:], otherExports: p.exports[:]}
	scope.inventoryDigest = v.digest()
	p.scope = scope
	if !p.matches(scope, activeCredential, restrictedCheckpoint{}) {
		t.Fatal("capacity")
	}
	p.exports[maxInventoryRows-1].path += "/different"
	if p.matches(scope, activeCredential, restrictedCheckpoint{}) {
		t.Fatal("unreviewed export without revision change")
	}
}
