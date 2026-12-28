// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureDisposition(o withdrawalObservation, scope sampleScope) mappingDisposition {
	c := o.target.binding
	h := smbInventory{complete: true, local: true, membership: scope.userGroupsGeneration, epoch: scope.epoch,
		mappings: []smbMapping{{c.subject, !o.credentialDisabled}}}
	if !o.credentialDisabled {
		h.active = []activeBinding{{c, 1}}
	}
	addVisitorMapping(&h)
	return mappingDisposition{scope, o.stage, h}
}

func includeOther(b *removalBackend) {
	addOther(b.localFixture)
	b.supplyIdentities()
	for i := range b.evidence.dispositions {
		h := &b.evidence.dispositions[i].inventory
		b.adjustMappings(h)
		slices.Reverse(h.mappings)
		slices.Reverse(h.active)
		h.active[0].label += uint64(i + 10)
	}
	b.adjustMappings(&b.evidence.finalDisposition.inventory)
}

func TestMappingRetirementContinuity(t *testing.T) {
	p, b := rotationCase(t)
	includeOther(b.removalBackend)
	if p.rotateLocal(b.approved) != rotationComplete {
		t.Fatal("order or synthetic label change")
	}
	p, m := removalWorkflowCase(t)
	includeOther(m)
	if p.removeLocal(m.request) != removalComplete {
		t.Fatal("unrelated user")
	}
}

func TestMappingRetirementContradictions(t *testing.T) {
	for name, alter := range map[string]func(*rotationFixture){
		"partial":      func(b *rotationFixture) { b.evidence.dispositions[0].inventory.complete = false },
		"foreign":      func(b *rotationFixture) { b.evidence.dispositions[2].inventory.local = false },
		"stage":        func(b *rotationFixture) { b.evidence.dispositions[3].stage = retired },
		"membership":   func(b *rotationFixture) { b.evidence.dispositions[1].inventory.membership++ },
		"run":          func(b *rotationFixture) { b.evidence.dispositions[2].scope.run++ },
		"epoch":        func(b *rotationFixture) { b.evidence.dispositions[4].inventory.epoch.incarnation-- },
		"early":        func(b *rotationFixture) { b.evidence.dispositions[1].inventory = b.evidence.dispositions[2].inventory },
		"not retired":  func(b *rotationFixture) { b.evidence.dispositions[2].inventory = b.evidence.dispositions[1].inventory },
		"reactivation": func(b *rotationFixture) { b.evidence.dispositions[4].inventory.mappings[2].enabled = true },
		"stale credential": func(b *rotationFixture) {
			h := &b.evidence.dispositions[3].inventory
			h.active = append(h.active, activeBinding{b.request.target.binding, 99})
		},
		"early replacement": func(b *rotationFixture) {
			h := &b.evidence.dispositions[4].inventory
			h.active = append(h.active, activeBinding{b.approved.next, 99})
			h.mappings[2].enabled = true
		},
		"lost identity":    func(b *rotationFixture) { h := &b.evidence.dispositions[3].inventory; h.mappings = h.mappings[:1] },
		"remapped SID":     func(b *rotationFixture) { b.evidence.dispositions[2].inventory.mappings[1].user.sid.rid++ },
		"other credential": func(b *rotationFixture) { b.evidence.dispositions[4].inventory.active[0].binding.generation++ },
		"other disabled": func(b *rotationFixture) {
			h := &b.evidence.dispositions[2].inventory
			h.mappings[0].enabled = false
			h.active = nil
		},
		"duplicate mapping": func(b *rotationFixture) { h := &b.evidence.dispositions[3].inventory; h.mappings[1] = h.mappings[0] },
		"duplicate active": func(b *rotationFixture) {
			h := &b.evidence.dispositions[0].inventory
			h.active[1].binding = h.active[0].binding
		},
		"shared label": func(b *rotationFixture) {
			h := &b.evidence.dispositions[1].inventory
			h.active[0].label = h.active[1].label
		},
		"missing label": func(b *rotationFixture) { b.evidence.dispositions[4].inventory.active[0].label = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := rotationCase(t)
			includeOther(b.removalBackend)
			alter(b)
			if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 0 || b.lifecycle.phase != reconcile || b.store.writes != 4 {
				t.Fatal("accepted contradictory retirement")
			}
		})
	}
}

func TestMappingRetirementIntentAndSuccessor(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f, s := recoveryCase(t, action)
		includeOther(f.removalBackend)
		r, ok := o.review(action, 10, s)
		both := f.adjustMappings
		f.adjustMappings = func(h *smbInventory) {
			both(h)
			if f.store.writes == 4 {
				h.active[1].binding.generation++
			}
		}
		if !ok || o.confirm(r) != accessUncertain || f.calls+f.retiredCalls != 0 {
			t.Fatal("changed unrelated account after intent")
		}
	}
	p, b := rotationCase(t)
	includeOther(b.removalBackend)
	b.afterReplacement = func() { b.adjustMappings = nil }
	if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 1 || b.lifecycle.phase != reconcile || b.store.writes != 4 {
		t.Fatal("lost unrelated mapping on replacement")
	}
}

func TestMappingRetirementRecovery(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f, s := recoveryCase(t, action)
		includeOther(f.removalBackend)
		r, ok := o.review(action, 10, s)
		if action == removeAccess {
			f.evidence.finalDisposition.inventory.active[0].binding.generation++
		} else {
			f.evidence.dispositions[4].inventory.complete = false
		}
		if !ok || o.confirm(r) != accessUncertain || f.replacementCalls != 0 || f.lifecycle.phase != reconcile {
			t.Fatal("reported completion")
		}
		report, ok := f.restart(t).reconcile()
		if !ok || !report.blocked || !report.possibleExposure || report.action != action || f.calls+f.retiredCalls != 1 {
			t.Fatal("missing hold or replay")
		}
	}
}

func TestMappingRetirementFinalRemoval(t *testing.T) {
	for _, change := range []func(*mappingDisposition, credential){
		func(d *mappingDisposition, _ credential) { d.scope.aclGeneration-- },
		func(d *mappingDisposition, _ credential) { d.stage = restartVerified },
		func(d *mappingDisposition, c credential) {
			d.inventory.mappings[0].enabled = true
			d.inventory.active = []activeBinding{{c, 1}}
		},
		func(d *mappingDisposition, _ credential) { d.inventory.mappings = nil },
	} {
		p, b := removalWorkflowCase(t)
		change(&b.evidence.finalDisposition, b.request.target.binding)
		if p.removeLocal(b.request) != removalUncertain || b.store.writes != 4 || b.lifecycle.phase != reconcile {
			t.Fatal("bad terminal mapping accepted")
		}
	}
}

func TestMappingRetirementDisabledPeer(t *testing.T) {
	for _, drop := range []bool{false, true} {
		p, b := rotationCase(t)
		b.adjustMappings = func(h *smbInventory) {
			other := account{"other", 1010, 4, h.mappings[0].user.sid}
			other.sid.rid++
			h.mappings = append(h.mappings, smbMapping{other, false})
		}
		for i := range b.evidence.dispositions {
			if !drop || i != 3 {
				b.adjustMappings(&b.evidence.dispositions[i].inventory)
			}
		}
		want := rotationComplete
		if drop {
			want = rotationUncertain
		}
		if p.rotateLocal(b.approved) != want || drop && b.replacementCalls != 0 {
			t.Fatal("disabled peer continuity", drop)
		}
	}
}
