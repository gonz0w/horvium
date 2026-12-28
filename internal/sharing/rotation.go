// SPDX-License-Identifier: BSD-3-Clause
package sharing

type rotationRequest struct {
	retiredContexts       [2]uint64
	control               accessControl
	retiredLabel          uint64
	selection             localSelection
	grant, operation, run uint64
	target                withdrawalTarget
	next                  credential
}

// Synthetic observations only. The owner must serialize the journal and
// lifecycle, bind approval to this request and reject partial or surplus
// steps. Replacement reports refreshed lookup metadata, never a secret.
type rotationSource interface {
	rotationAuthority(rotationRequest) (permissionAuthority, uint64)
	retirement(rotationRequest) (withdrawalTrace, bool)
	replacement(rotationRequest) bool
	cutover(rotationRequest) (cutoverProof, bool)
}

type rotationOutcome uint8

const (
	rotationRefused rotationOutcome = iota
	rotationUncertain
	rotationComplete
)

func (r rotationRequest) matches(g grantReview) bool {
	old := g.binding.secretBinding
	return r.validControls() && r.operation > r.grant && r.operation > g.epoch.operation && r.run != 0 &&
		r.target.scope == g.sampleScope(r.run) && r.target.binding == old &&
		r.next.subject == old.subject && r.next.generation > old.generation && r.next.active && r.next.smbOnly
}

func (p *localPermissions) rotationBaseline(j *permissionJournal, g grantReview, r rotationRequest, bindings *retirementBindings) *credentialLifecycle {
	e := p.observeSelection(j, r.selection)
	if e.target.current.contents != populatedTree || !g.matches(e) {
		return nil
	}
	// Validate the handle without withdrawing before conditional publication.
	staged := *e.lifecycle
	if !staged.begin(r.operation, r.target) || !bindings.checkGrant(e) || !r.control.denial.nonmember.verified(r.target.scope, e) {
		return nil
	}
	return e.lifecycle
}

func (p *localPermissions) rotateLocal(r rotationRequest) rotationOutcome {
	if !p.mu.TryLock() {
		return rotationRefused
	}
	defer p.mu.Unlock()
	b, ok := p.backend.(rotationSource)
	if !ok {
		return rotationRefused
	}
	j, g, ok := p.completedGrant(r.grant, r.selection)
	if !ok || !r.matches(g) {
		return rotationRefused
	}
	decision := func() permissionAuthority { return p.validDecision(b.rotationAuthority(r)) }
	a := decision()
	if a == (permissionAuthority{}) {
		return rotationRefused
	}
	var bindings retirementBindings
	live := p.rotationBaseline(j, g, r, &bindings)
	if live == nil {
		return rotationRefused
	}
	original := *live
	if decision() != a || *live != original {
		return rotationRefused
	}

	x := savedRotation{Prior: r.grant, PriorGeneration: g.binding.secretBinding.generation, PriorIncarnation: g.epoch.incarnation,
		Operation: r.operation, Run: r.run, Actor: a.actor, Revision: a.revision, Expires: a.expires, Generation: r.next.generation}
	next := j.current
	next.Version, next.Phase, next.Rotation = 3, "rotating", &x
	// Invalidate the owner before publication, including a lost reply.
	p.owner = nil
	if !j.replaceRecord(next, j.review) {
		return rotationUncertain
	}
	if p.rotationBaseline(j, g, r, &bindings) != live || !j.currentHead() || decision() != a || *live != original || !live.begin(r.operation, r.target) {
		return rotationUncertain
	}
	// No ambiguity after withdrawal may leave a usable in-memory binding.
	defer func() {
		if p.owner == nil {
			live.hold()
		}
	}()
	started := *live
	trace, ok := b.retirement(r)
	if !ok || *live != started {
		return rotationUncertain
	}
	baseline := live.withdraw(trace, bindings)
	if baseline == nil {
		return rotationUncertain
	}
	retiredState := *live
	if live.phase != restartVerified || !j.currentHead() || decision() != a || *live != retiredState ||
		!b.replacement(r) || *live != retiredState || !live.replace(r.next) {
		return rotationUncertain
	}

	// Rebuild the complete established grant, changing only the credential
	// generation and service epoch. Both lookup indexes must now agree.
	successor := *live
	g.binding.secretBinding = r.next
	g.epoch = live.epoch()
	e := p.observeSelection(j, r.selection)
	if e.lifecycle != live || e.target.current.contents != populatedTree || !g.matches(e) || !bindings.checkGrant(e) ||
		decision() != a || *live != successor || !r.control.denial.nonmember.verified(g.sampleScope(r.run), e) {
		return rotationUncertain
	}
	// Compare both sides of the change while the same intent and action
	// authority still apply. Never publish success on mapping evidence alone.
	if !j.currentHead() {
		return rotationUncertain
	}
	proof, ok := b.cutover(r)
	scope := g.sampleScope(r.run)
	if !ok || *live != successor || decision() != a || !j.currentHead() || !proof.deniesOld(&r, scope, baseline) {
		return rotationUncertain
	}
	e = p.observeSelection(j, r.selection)
	if e.lifecycle != live || proof.access.failure(g, r.run, r.control, e) != "" || !bindings.checkGrant(e) ||
		!j.currentHead() || decision() != a || *live != successor || !baseline.matches(proof.activity, restartVerified, scope) {
		return rotationUncertain
	}
	x.Incarnation = live.incarnation
	next.Phase = "rotated"
	if !j.replaceRecord(next, j.review) {
		return rotationUncertain
	}
	p.owner, p.last = j, r.operation
	return rotationComplete
}

// Report historical completion only. Access still requires a fresh grant.
func readRotation(store permissionStore, installation uint64, head [32]byte, prior, operation uint64) (rotationOutcome, uint64) {
	if store == nil {
		return rotationUncertain, 0
	}
	data, ok := store.read()
	if !ok {
		return rotationUncertain, 0
	}
	record, _, valid := decodeJournal(data, installation, head)
	if !valid || record.Phase != "rotated" || record.Rotation.Prior != prior || record.Rotation.Operation != operation {
		return rotationUncertain, 0
	}
	return rotationComplete, record.Rotation.Generation
}
