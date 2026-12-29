// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureActivity(o withdrawalObservation) withdrawalActivity {
	t := o.target
	a := withdrawalActivity{scope: t.scope, stage: o.stage, complete: true}
	a.scope.epoch = serviceEpoch{o.service, o.incarnation, o.operation}
	for _, s := range []sessionRecord{{t.session, false}, {t.reconnectSession, true}, {60, false}} {
		a.sessions = append(a.sessions, sessionStatus{record: s, closed: o.sessionsClosed, reconnectDenied: o.reconnectDenied})
	}
	for _, h := range []handleRecord{
		{t.handle, t.session, t.file, t.fileGeneration, true, t.content},
		{90, 60, t.file, t.fileGeneration, false, t.content},
		{91, 60, 80, 8, true, [32]byte{9}},
	} {
		row := handleStatus{record: h, closed: o.handlesClosed}
		if o.stage >= denialVerified {
			row.denial = t.expectedDenial()
			row.denial.content = h.content
		}
		a.handles = append(a.handles, row)
	}
	a.observeEndpoints(t.scope.credentialGeneration)
	return a
}

func (a *withdrawalActivity) observeEndpoints(original uint64) {
	if a.stage < denialVerified {
		return
	}
	w := activityWitness{a.scope, a.stage, original, true}
	for i := range a.sessions {
		s := &a.sessions[i]
		s.client = reconnectObservation{activityWitness: w, record: s.record, result: activityRefused}
		s.server = s.client
	}
	for i := range a.handles {
		h := &a.handles[i]
		h.client = handleObservation{activityWitness: w, record: h.record, read: activityRefused, write: activityRefused, uncached: true, countsObserved: true, after: h.record.content}
		h.server = h.client
	}
}

func (r *removalResults) populateActivity() {
	for i, o := range r.steps {
		r.activity[i] = fixtureActivity(o)
		r.targets[i] = fixtureTargetProof(r.activity[i].scope, o.stage)
		r.dispositions[i] = fixtureDisposition(o, r.activity[i].scope)
	}
	r.finalTarget = fixtureTargetProof(r.scope, grantRemoved)
	r.finalActivity = fixtureActivity(r.denial)
	r.finalActivity.scope = r.scope
	r.finalActivity.observeEndpoints(r.denial.target.scope.credentialGeneration)
	r.finalDisposition = fixtureDisposition(r.denial, r.scope)
}

func TestWithdrawalActivityCoverage(t *testing.T) {
	for name, alter := range map[string]func(*withdrawalTrace){
		"partial":          func(x *withdrawalTrace) { x.activity[0].complete = false },
		"wrong run":        func(x *withdrawalTrace) { x.activity[2].scope.run++ },
		"wrong credential": func(x *withdrawalTrace) { x.activity[0].scope.credentialGeneration++ },
		"old operation":    func(x *withdrawalTrace) { x.activity[4].scope.epoch.operation-- },
		"old service":      func(x *withdrawalTrace) { x.activity[4].scope.epoch.incarnation-- },
		"wrong stage":      func(x *withdrawalTrace) { x.activity[2].stage = drained },
		"original absent": func(x *withdrawalTrace) {
			for i := range x.activity {
				x.activity[i].handles = x.activity[i].handles[1:]
			}
		},
		"reconnect absent": func(x *withdrawalTrace) {
			for i := range x.activity {
				x.activity[i].sessions[1].record.pending = false
			}
		},
		"duplicate session": func(x *withdrawalTrace) {
			x.activity[0].sessions = append(x.activity[0].sessions, x.activity[0].sessions[2])
		},
		"duplicate handle": func(x *withdrawalTrace) { x.activity[3].handles[1] = x.activity[3].handles[2] },
		"unknown owner": func(x *withdrawalTrace) {
			for i := range x.activity {
				x.activity[i].handles[2].record.session = 66
			}
		},
		"file conflict": func(x *withdrawalTrace) {
			for i := range x.activity {
				x.activity[i].handles[1].record.generation++
			}
		},
		"missing session": func(x *withdrawalTrace) { x.activity[1].sessions = x.activity[1].sessions[:2] },
		"new session": func(x *withdrawalTrace) {
			x.activity[4].sessions = append(x.activity[4].sessions, sessionStatus{record: sessionRecord{70, false}, closed: true, reconnectDenied: true})
		},
		"handle lost":   func(x *withdrawalTrace) { x.activity[2].handles = x.activity[2].handles[:2] },
		"rebound":       func(x *withdrawalTrace) { x.activity[3].handles[2].record.session = 40 },
		"early closure": func(x *withdrawalTrace) { x.activity[0].handles[1].closed = true },
		"session open":  func(x *withdrawalTrace) { x.activity[1].sessions[2].closed = false },
		"handle open":   func(x *withdrawalTrace) { x.activity[2].handles[1].closed = false },
		"reconnect":     func(x *withdrawalTrace) { x.activity[4].sessions[2].reconnectDenied = false },
		"cached":        func(x *withdrawalTrace) { x.activity[3].handles[1].denial.uncachedReadDenied = false },
		"bytes":         func(x *withdrawalTrace) { x.activity[4].handles[2].denial.returnedBytes++ },
		"content":       func(x *withdrawalTrace) { x.activity[3].handles[2].denial.content[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := rotationCase(t)
			alter(&b.evidence.withdrawalTrace)
			if p.rotateLocal(b.approved) != rotationUncertain || b.replacementCalls != 0 || b.lifecycle.phase != reconcile || b.store.writes != 4 {
				t.Fatal("unsafe rotation")
			}
		})
	}
}

func TestWithdrawalActivityRecovery(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f, s := recoveryCase(t, action)
		r, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("review")
		}
		f.evidence.activity[4].handles[1].denial.committedBytes++
		if o.confirm(r) != accessUncertain || f.replacementCalls != 0 {
			t.Fatal("unexpected completion")
		}
		report, ok := f.restart(t).reconcile()
		if !ok || !report.blocked || !report.possibleExposure || report.action != action || f.calls+f.retiredCalls != 1 {
			t.Fatal("lost outstanding withdrawal")
		}
	}
}

func TestWithdrawalActivityRemoval(t *testing.T) {
	for _, change := range []func(*withdrawalActivity){
		func(a *withdrawalActivity) { a.scope.aclGeneration-- },
		func(a *withdrawalActivity) { a.handles[2].denial.writeDenied = false },
		func(a *withdrawalActivity) { a.sessions[1].closed = false },
		func(a *withdrawalActivity) { a.handles = a.handles[:1] },
	} {
		p, b := removalWorkflowCase(t)
		change(&b.evidence.finalActivity)
		if p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
			t.Fatal("final denial incomplete")
		}
	}
	p, b := removalWorkflowCase(t)
	slices.Reverse(b.evidence.activity[2].handles)
	slices.Reverse(b.evidence.finalActivity.sessions)
	if p.removeLocal(b.request) != removalComplete {
		t.Fatal("reordered coverage")
	}
}

func TestWithdrawalActivityBounds(t *testing.T) {
	for _, extra := range []string{"", "session", "handle"} {
		p, b := rotationCase(t)
		for i := range b.evidence.activity {
			a := &b.evidence.activity[i]
			for len(a.sessions) < 256 || extra == "session" && len(a.sessions) == 256 {
				s := a.sessions[2]
				// Leave the successor access sessions in a disjoint range.
				s.record.id = uint64(1000 + len(a.sessions))
				a.sessions = append(a.sessions, s)
			}
			for len(a.handles) < 1024 || extra == "handle" && len(a.handles) == 1024 {
				h := a.handles[2]
				h.record.id = uint64(200 + len(a.handles))
				a.handles = append(a.handles, h)
			}
			a.observeEndpoints(b.approved.target.scope.credentialGeneration)
		}
		want := rotationComplete
		if extra != "" {
			want = rotationUncertain
		}
		if got := p.rotateLocal(b.approved); got != want {
			t.Fatal(extra, got)
		}
	}
}

func TestWithdrawalActivityRemovalObjects(t *testing.T) {
	for _, id := range []uint64{20, 21} {
		p, b := removalWorkflowCase(t)
		for _, a := range b.evidence.activity {
			a.handles[2].record.file = id
		}
		b.evidence.finalActivity.handles[2].record.file = id
		if p.removeLocal(b.request) != removalUncertain || b.store.writes != 4 {
			t.Fatal("handle contradicted removal sample", id)
		}
	}
}
