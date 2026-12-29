// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The supplier must observe the retired sessions again after activation.
// Activity describes the old inventory in the successor's current scope.
// The login refusals name the disabled binding, never a credential value.
type cutoverProof struct {
	tree              preservationTree
	retiredDenials    [8]denialAttempt
	retiredManagement managementEvidence
	retiredProof      [2]refusalEvidence
	activity          withdrawalActivity
	refusals          [2]clientLogin
	access            accessResults
}

func (r *rotationRequest) validControls() bool {
	c := &r.control
	label := r.retiredLabel
	return label != 0 && label != c.login.file.credentialLabel && label != c.login.admin.credentialLabel &&
		label != c.denial.outsider.credentialLabel && label != c.denial.wrongLabel &&
		c.sessionsDistinct(nil, nil, &r.retiredContexts) && c.login.separate(r.target.scope.epoch.service, c.denial.outsider) &&
		c.exchange.precision.valid() && c.session != 0 && c.exchange.peer != 0 && c.session != c.exchange.peer &&
		!c.usesSession(r.target.session) && !c.usesSession(r.target.reconnectSession)
}

// Session tokens are unique across the old and new SMB observations in a
// cutover. Management login identifiers belong to a separate service.
func (c *accessControl) usesSession(id uint64) bool {
	if id == c.session || id == c.exchange.peer {
		return true
	}
	for _, client := range c.denial.clients {
		if client.session == id {
			return true
		}
	}
	for _, trial := range c.contention.trials {
		if trial.holder == id || trial.peer == id || trial.reconnect == id {
			return true
		}
	}
	return false
}

func (c *accessControl) temporaryIDs() map[uint64]bool {
	newIDs := make(map[uint64]bool)
	for _, f := range c.exchange.files {
		newIDs[f.id] = true
	}
	for _, n := range c.nested {
		newIDs[n.outer.id], newIDs[n.inner.id], newIDs[n.file.id] = true, true, true
	}
	for _, t := range c.contention.trials {
		newIDs[t.file.id] = true
	}
	return newIDs
}

// A newly created fixture cannot reuse an old handle's object. For any
// shared existing object require the same generation and unchanged bytes.
func (v *cutoverProof) preserves(b *activityBaseline, c *accessControl) bool {
	for id := range b.sessions {
		if c.usesSession(id) {
			return false
		}
	}
	newIDs := c.temporaryIDs()
	existing := make(map[uint64]accessSample)
	for _, s := range v.access.tree {
		existing[s.id] = s
	}
	existing[v.access.before.sample.id] = v.access.before.sample
	for _, h := range b.handles {
		if newIDs[h.file] {
			return false
		}
		if s, ok := existing[h.file]; ok && (s.kind != fileSample || s.generation != h.generation || s.content != h.content) {
			return false
		}
	}
	return true
}

func (v *cutoverProof) deniesOld(r *rotationRequest, scope sampleScope, b *activityBaseline) bool {
	if !b.matches(v.activity, restartVerified, scope) {
		return false
	}
	old := r.target.binding
	old.active = false
	login := r.control.login
	want := loginObservation{
		scope:     loginScope{scope, login.managementInstance, login.managementGeneration, old},
		presented: loginIdentity{login.file.actor, r.retiredLabel},
		service:   smbLogin, result: authenticationRefused,
	}
	if v.retiredManagement != login.managementResult(scope, old, want.presented, restartVerified, r.retiredContexts[2], 0) {
		return false
	}
	for i, client := range r.control.denial.clients {
		if v.refusals[i] != (clientLogin{client.id, want}) || v.retiredProof[i] != r.control.sessions.expectedRefusal(scope, i, want.presented, r.retiredContexts[i]) {
			return false
		}
	}
	expected := r.control.denialControls()
	contexts := [2]uint64{r.retiredContexts[0], r.retiredContexts[1]}
	return expected.refusedOperations(scope, want.presented, contexts, &v.retiredDenials) && v.preserves(b, &r.control)
}
