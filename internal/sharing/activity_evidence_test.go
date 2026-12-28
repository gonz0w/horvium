// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestWithdrawalEndpointEvidence(t *testing.T) {
	for _, step := range []int{3, 4} {
		for name, change := range map[string]func(*withdrawalActivity){
			"missing reconnect":   func(a *withdrawalActivity) { a.sessions[0].client = reconnectObservation{} },
			"pending substituted": func(a *withdrawalActivity) { a.sessions[1].server = a.sessions[2].server },
			"session issued":      func(a *withdrawalActivity) { a.sessions[2].server.session++ },
			"principal issued":    func(a *withdrawalActivity) { a.sessions[1].client.principal++ },
			"reconnect unreachable": func(a *withdrawalActivity) {
				s := &a.sessions[0]
				s.server.result = activityUnreachable
				s.client = s.server
			},
			"missing handle":           func(a *withdrawalActivity) { a.handles[0].server = handleObservation{} },
			"same file different open": func(a *withdrawalActivity) { h := &a.handles[1]; h.client = a.handles[0].client; h.server = h.client },
			"stale":                    func(a *withdrawalActivity) { a.handles[2].client.fresh = false },
			"read unreachable":         func(a *withdrawalActivity) { a.handles[1].server.read = activityUnreachable },
			"write allowed":            func(a *withdrawalActivity) { a.handles[2].client.write = activityAllowed },
			"cached":                   func(a *withdrawalActivity) { a.handles[1].client.uncached = false },
			"unmeasured":               func(a *withdrawalActivity) { a.handles[1].server.countsObserved = false },
			"read bytes":               func(a *withdrawalActivity) { a.handles[0].server.returned++ },
			"write bytes":              func(a *withdrawalActivity) { a.handles[2].client.committed++ },
			"changed content":          func(a *withdrawalActivity) { a.handles[0].server.after[0]++ },
			"other stage":              func(a *withdrawalActivity) { s := &a.sessions[2]; s.client.stage--; s.server = s.client },
			"other service": func(a *withdrawalActivity) {
				h := &a.handles[2]
				h.server.scope.epoch.incarnation++
				h.client = h.server
			},
		} {
			t.Run(name, func(t *testing.T) {
				p, b := rotationCase(t)
				change(&b.evidence.activity[step])
				if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 0 || b.lifecycle.phase != reconcile {
					t.Fatal("accepted withdrawal", step)
				}
			})
		}
	}
	for i := 0; i < 3; i++ {
		p, b := rotationCase(t)
		a := &b.evidence.activity[i]
		a.sessions[1].server = b.evidence.activity[3].sessions[1].server
		if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 0 {
			t.Fatal("early reconnect", i)
		}
		p, b = rotationCase(t)
		b.evidence.activity[i].handles[0].client = b.evidence.activity[3].handles[0].client
		if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 0 {
			t.Fatal("early handle", i)
		}
	}
}

func TestWithdrawalEndpointsAfterChange(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) {
		s := &v.activity.sessions[2]
		s.server.originalGeneration = v.activity.scope.credentialGeneration
		s.client = s.server
	}
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("successor substituted for old session")
	}
	p, b = rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.activity.handles[0].client = b.evidence.activity[4].handles[0].client }
	if p.rotateLocal(b.approved) != rotationUncertain {
		t.Fatal("replayed pre-activation observation")
	}
	m, f := removalWorkflowCase(t)
	f.evidence.finalActivity.handles[2].server = f.evidence.activity[4].handles[2].server
	if m.removeLocal(f.request) != removalUncertain || f.lifecycle.phase != reconcile {
		t.Fatal("replayed pre-removal observation")
	}
}
