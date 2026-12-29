// SPDX-License-Identifier: BSD-3-Clause
package sharing

// These are comparisons, never a completion or a determination of which
// operation produced the state. Zero means no coherent observation.
type interruptedState uint8

const (
	observedPrior interruptedState = iota + 1
	observedDisabled
	observedSuccessor
	observedWithdrawal
)

type interruptedObservation struct {
	state                                                 interruptedState
	run, incarnation, aclGeneration, credentialGeneration uint64
}

type interruptedControls struct {
	key      recoveryKey
	run      uint64
	members  membershipInventory
	mappings smbInventory
}

type interruptedSamples struct {
	target     targetProof
	key        recoveryKey
	scope      sampleScope
	members    membershipInventory
	mappings   smbInventory
	ids        identifierInventory
	roles      roleInventory
	acl        rootACL
	evaluation aclEvaluation
	source     publicSource
	effective  identityView
}

type interruptedSource interface {
	interruptedControls(recoveryKey) (interruptedControls, bool)
	interruptedSamples(recoveryKey, uint64) (interruptedSamples, bool)
}

// A rotating record stores the proposed generation and no resulting
// incarnation. Recover the predecessor from its bounded summary. The first
// rotation inherits the prepared service operation, which may be zero.
func (j *permissionJournal) interruptedGrant() (grantReview, uint64) {
	g := j.establishedBinding()
	if m := j.current.Removal; m != nil {
		return g, m.Run
	}
	x := j.current.Rotation
	g.binding.secretBinding.generation = x.PriorGeneration
	g.epoch.incarnation = x.PriorIncarnation
	g.epoch.operation = x.Prior
	if x.Prior == j.current.Operation {
		g.epoch.operation = j.current.Review.ServiceOperation
	}
	return g, x.Run
}

// Derive only the candidate consistent with the observed epoch and
// generations. The inventory, both lookup indexes and all ACL decisions
// must still corroborate it.
func (v *interruptedSamples) candidate(j *permissionJournal, g grantReview, run uint64) (grantReview, interruptedState) {
	s := v.scope
	state := observedPrior
	if s.epoch != g.epoch {
		restarted := s.epoch.incarnation > g.epoch.incarnation
		if s.epoch.service != g.epoch.service || s.epoch.operation != v.key.operation || s.epoch.incarnation < g.epoch.incarnation {
			return grantReview{}, 0
		}
		g.epoch = s.epoch
		switch {
		case j.current.Phase == "rotating" && restarted && s.credentialGeneration == j.current.Rotation.Generation:
			g.binding.secretBinding.generation = s.credentialGeneration
			state = observedSuccessor
		case j.current.Phase == "removing" && restarted && s.aclGeneration > g.binding.acl.generation:
			g.binding.secretBinding.active = false
			a := &g.binding.acl
			a.generation = s.aclGeneration
			a.root, a.childDirs, a.childFiles = 0, 0, 0
			state = observedWithdrawal
		default:
			g.binding.secretBinding.active = false
			state = observedDisabled
		}
	}
	if s != g.sampleScope(run) || !v.target.matches(s, reconcile, restrictedCheckpoint{}) || v.acl != g.binding.acl || !v.evaluation.matches(j.review.plan.intent, s.userGroupsGeneration, v.acl, g.epoch) {
		return grantReview{}, 0
	}
	return g, state
}

func (v *interruptedSamples) consistent(p *identityPins, g grantReview) bool {
	h := v.mappings
	return p.sameMembers(v.members) && h.membership == v.scope.userGroupsGeneration && h.epoch == g.epoch &&
		p.matches(h, g.binding.secretBinding) && p.sameAuthority(v.ids, v.roles, v.scope, g)
}

// Optional evidence for an unresolved intent. All paths retain the
// warning and block. The owner must fence sources and runs across restart.
func (o *localOperator) checkInterrupted(r recoveryReport, permit recoveryPermit, checks *recoveryChecks) (recoveryReport, bool) {
	src, _ := o.guard.operatorBackend.(interruptedSource)
	return o.compareInterrupted(r, permit, src, checks)
}

func (o *localOperator) compareInterrupted(r recoveryReport, permit recoveryPermit, src interruptedSource, checks *recoveryChecks) (recoveryReport, bool) {
	if src == nil {
		return r, true
	}
	j := o.local.journal
	key := recoveryKey{j.current.Installation, r.operation, j.head, r.selection}
	prior, intentRun := j.interruptedGrant()
	var pins identityPins
	c, ok := src.interruptedControls(key)
	ready := ok && c.key == key && c.run > intentRun && c.run > o.lastAccessRun
	if ready {
		o.lastAccessRun = c.run
		ready = pins.pin(prior, c.members, c.mappings)
	}
	if o.recoveryPermit() != permit {
		return recoveryReport{}, false
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if !ready {
		return r, true
	}
	v, ok := src.interruptedSamples(key, c.run)
	if o.recoveryPermit() != permit {
		return recoveryReport{}, false
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if !ok || v.key != key {
		return r, true
	}
	current, state := v.candidate(j, prior, c.run)
	if state == 0 || !v.consistent(&pins, current) {
		return r, true
	}
	e := grantEvidence{binding: current.binding, source: v.source, effective: v.effective}
	revision, ok := e.mappingSnapshot(pins.groups, current.epoch, current.binding.secretBinding.active)
	if o.recoveryPermit() != permit {
		return recoveryReport{}, false
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if ok && revision == current.sourceRevision && v.consistent(&pins, current) {
		checks.retain(func() bool { return v.consistent(&pins, current) })
		r.interrupted = interruptedObservation{state, c.run, current.epoch.incarnation, current.binding.acl.generation, current.binding.secretBinding.generation}
	}
	return r, true
}
