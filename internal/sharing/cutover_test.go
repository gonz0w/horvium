// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func (b *rotationFixture) cutover(r rotationRequest) (cutoverProof, bool) {
	b.cutoverCalls++
	if r != b.approved || b.lifecycle.phase != activeCredential || b.lifecycle.binding != r.next {
		return cutoverProof{}, false
	}
	v := cutoverProof{access: b.sample.scopedResults(b.lifecycle, r.run)}
	for i := range v.access.tree {
		s := &v.access.tree[i]
		if s.id == 11 {
			s.content = [32]byte{11}
		}
	}
	v.access.inventory = preservationTree{true, v.access.tree[0].scope, slices.Clone(b.rotationInventory.rows)}
	v.activity = b.evidence.activity[4]
	v.activity.sessions = slices.Clone(v.activity.sessions)
	v.activity.handles = slices.Clone(v.activity.handles)
	v.activity.scope = v.access.tree[0].scope
	v.activity.observeEndpoints(r.target.scope.credentialGeneration)
	for i, client := range r.control.denial.clients {
		v.retiredProof[i] = fixtureRefusal(r.control.sessions.sessionProfiles, v.activity.scope, i, loginIdentity{r.control.login.file.actor, r.retiredLabel}, r.retiredContexts[i])
		old := r.target.binding
		old.active = false
		v.refusals[i] = clientLogin{client.id, loginObservation{
			scope:     loginScope{v.activity.scope, r.control.login.managementInstance, r.control.login.managementGeneration, old},
			presented: loginIdentity{r.control.login.file.actor, r.retiredLabel}, service: smbLogin, result: authenticationRefused}}
	}
	retired := v.refusals[0].login
	v.retiredDenials = fixtureCredentialDenials(v.access.denials, r.control.sessions.sessionProfiles, retired.presented, [2]uint64{r.retiredContexts[0], r.retiredContexts[1]})
	retired.service = managementLogin
	v.retiredManagement = managementEvidence{client: retired, server: retired, context: r.retiredContexts[2], stage: restartVerified, cacheClean: true, fresh: true}
	if b.duringCutover != nil {
		b.duringCutover(&v)
	}
	return v, !b.missingCutover
}

func TestCutoverAfterActivation(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) {
		rec, _, ok := decodeJournal(b.store.data, 42, b.store.head())
		if !ok || rec.Phase != "rotating" || b.replacementCalls != b.cutoverCalls || p.rotateLocal(b.approved) != rotationRefused {
			t.Fatal("cutover ordering")
		}
		slices.Reverse(v.activity.handles)
		slices.Reverse(v.activity.sessions)
	}
	if p.rotateLocal(b.approved) != rotationComplete || b.cutoverCalls != 1 || b.store.writes != 5 {
		t.Fatal("cutover")
	}
	p = b.open(t)
	g, ok := p.establishedGrant(10, b.approved.selection)
	if !ok {
		t.Fatal("successor")
	}
	b.advance(g)
	if p.rotateLocal(b.approved) != rotationComplete || b.cutoverCalls != 2 {
		t.Fatal("next cutover")
	}
}

func TestCutoverRefusalBeforeIntent(t *testing.T) {
	for name, change := range map[string]func(*rotationRequest){
		"no label":         func(r *rotationRequest) { r.retiredLabel = 0 },
		"successor":        func(r *rotationRequest) { r.retiredLabel = r.control.login.file.credentialLabel },
		"admin":            func(r *rotationRequest) { r.retiredLabel = r.control.login.admin.credentialLabel },
		"wrong secret":     func(r *rotationRequest) { r.retiredLabel = r.control.denial.wrongLabel },
		"outsider":         func(r *rotationRequest) { r.retiredLabel = r.control.denial.outsider.credentialLabel },
		"old session":      func(r *rotationRequest) { r.control.session = r.target.session },
		"pending session":  func(r *rotationRequest) { r.control.exchange.peer = r.target.reconnectSession },
		"missing controls": func(r *rotationRequest) { r.control = accessControl{} },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := rotationCase(t)
			change(&b.approved)
			if p.rotateLocal(b.approved) != rotationRefused || b.retiredCalls != 0 || b.store.writes != 3 {
				t.Fatal("accepted invalid preview")
			}
		})
	}
	o, b, s := operatorCase(t, rotateAccess)
	preview, ok := o.review(rotateAccess, 10, s)
	b.approved.retiredLabel++
	if !ok || o.confirm(preview) != accessRefused || b.retiredCalls != 0 {
		t.Fatal("changed controls")
	}
}

func TestCutoverEvidence(t *testing.T) {
	for name, alter := range map[string]func(*cutoverProof){
		"missing refusal":    func(v *cutoverProof) { v.refusals[0] = clientLogin{} },
		"duplicate":          func(v *cutoverProof) { v.refusals[0] = v.refusals[1] },
		"prior epoch":        func(v *cutoverProof) { v.refusals[1].login.scope.epoch.operation-- },
		"other label":        func(v *cutoverProof) { v.refusals[0].login.presented.credentialLabel++ },
		"wrong binding":      func(v *cutoverProof) { v.refusals[0].login.scope.fileCredential.generation++ },
		"network failure":    func(v *cutoverProof) { v.refusals[1].login.result = transportFailure },
		"guest fallback":     func(v *cutoverProof) { v.refusals[0].login.result = guestLogin },
		"old session issued": func(v *cutoverProof) { v.refusals[0].login.session = 71 },
		"incomplete":         func(v *cutoverProof) { v.activity.complete = false },
		"before activation":  func(v *cutoverProof) { v.activity.scope.credentialGeneration-- },
		"lost handle":        func(v *cutoverProof) { v.activity.handles = v.activity.handles[:2] },
		"session open":       func(v *cutoverProof) { v.activity.sessions[2].closed = false },
		"reconnected":        func(v *cutoverProof) { v.activity.sessions[1].reconnectDenied = false },
		"read":               func(v *cutoverProof) { v.activity.handles[1].denial.returnedBytes++ },
		"write":              func(v *cutoverProof) { v.activity.handles[2].denial.committedBytes++ },
		"file changed":       func(v *cutoverProof) { v.access.tree[1].content[0]++ },
		"login":              func(v *cutoverProof) { v.access.logins[0].scope.fileCredential.generation-- },
		"inheritance":        func(v *cutoverProof) { v.access.tree[3].inherited = 0 },
		"restricted":         func(v *cutoverProof) { v.access.attempts[1].transferred++ },
		"denials":            func(v *cutoverProof) { v.access.denials[3].committed++ },
		"exchange":           func(v *cutoverProof) { v.access.exchange.traces[0][2].closed = false },
		"nested":             func(v *cutoverProof) { v.access.nested[1].cleanup[1].empty = false },
		"locks":              func(v *cutoverProof) { v.access.contention[3].steps[1].committed++ },
		"isolation":          func(v *cutoverProof) { v.access.isolation[2].returned++ },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := rotationCase(t)
			b.duringCutover = alter
			if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 || b.cutoverCalls != 1 {
				t.Fatal("published unverified rotation")
			}
			if b.open(t).rotateLocal(b.approved) != rotationRefused || b.retiredCalls != 1 || b.replacementCalls != 1 {
				t.Fatal("replayed cutover")
			}
		})
	}
}

func TestCutoverInterruption(t *testing.T) {
	for _, mode := range []string{"unavailable", "authority", "membership", "head", "session", "lifecycle", "mapping", "borrowed evidence", "handle alias", "session alias"} {
		t.Run(mode, func(t *testing.T) {
			o, b, s := operatorCase(t, rotateAccess)
			if mode == "session alias" || mode == "handle alias" {
				for i := range b.evidence.activity {
					a := &b.evidence.activity[i]
					if mode == "session alias" {
						a.sessions[2].record.id = b.approved.control.contention.trials[3].reconnect
						a.handles[1].record.session = a.sessions[2].record.id
						a.handles[2].record.session = a.sessions[2].record.id
					} else {
						a.handles[2].record.file = b.approved.control.nested[0].file.id
					}
				}
			}
			preview, ok := o.review(rotateAccess, 10, s)
			if !ok {
				t.Fatal("review")
			}
			b.duringCutover = func(v *cutoverProof) {
				switch mode {
				case "unavailable":
					b.missingCutover = true
				case "authority":
					b.decision.revision++
				case "membership":
					b.extra = true
				case "head":
					b.store.data = initialJournal(42)
				case "session":
					b.session.session++
				case "lifecycle":
					b.lifecycle.incarnation++
				case "mapping":
					b.effective.(*testDirectory).sids[testSID] = directoryFixture().sids[testSID]
				case "borrowed evidence":
					b.localFixture.during = func(int) { v.activity.handles[0].closed = false }
				}
			}
			if o.confirm(preview) != accessUncertain || b.lifecycle.phase != reconcile || o.confirm(preview) != accessRefused || b.store.writes != 4 {
				t.Fatal("unsafe completion")
			}
		})
	}
}

func TestCutoverHistoryAndStartup(t *testing.T) {
	o, f, s := historyCase(t, rotateAccess)
	preview, ok := o.review(rotateAccess, 10, s)
	f.missingCutover = true
	if !ok || o.confirm(preview) != accessUncertain {
		t.Fatal("missing proof")
	}
	f.pinHistory()
	rows, ok := f.reopenHistory(t).permissionHistory()
	if !ok || len(rows) != 4 || rows[3].phase != "rotating" || rows[3].completed || !rows[3].possibleExposure {
		t.Fatal("false history")
	}
	c, src, _, _ := startupCase(f.recoveryFixture)
	got := new(operationOwner).start(c, src)
	r := got.installations[42].report
	if got.blocked || !got.possibleExposure || r.phase != "rotating" || !r.blocked || r.accessRun != 0 || f.cutoverCalls != 1 || f.checks.reads != 0 {
		t.Fatal("unsafe restart", got)
	}
}
