// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "crypto/sha256"

// The inventory rows remain borrowed through the final owner checks.
// The supplier must reject extra or missing observations and establish
// run freshness independently.
type accessResults struct {
	permissions   accessPermissions
	inventory     preservationTree
	target        targetProof
	adminDenials  [8]denialAttempt
	management    managementProof
	restricted    [2]restrictedTrace
	refusals      [2][3]refusalEvidence
	sessions      [4]sessionEvidence
	nested        [2]nestedTrace
	contention    [8]lockTrial
	isolation     [64]isolationAttempt
	exchange      exchangeRun
	denials       [24]denialAttempt
	tree          [6]accessSample
	before, after restrictedFile
	attempts      [4]fileAttempt
	logins        [4]loginObservation
}

// The owner must still fence the store and supply a trusted head at open.
// A cached completion alone cannot establish continuity after another writer.
func (j *permissionJournal) currentHead() bool {
	data, ok := j.store.read()
	return ok && len(data) <= maxJournalBytes && sha256.Sum256([]byte(data)) == j.head
}

// Called under the workflow lock. Apply only journaled changes to
// the established grant. This never revives approval.
func (p *localPermissions) completedGrant(operation uint64, s localSelection) (*permissionJournal, grantReview, bool) {
	j, ok := p.owner.(*permissionJournal)
	if !ok || (j.current.Phase != "complete" && j.current.Phase != "rotated") || j.current.grantOperation() != operation || !j.currentHead() {
		return nil, grantReview{}, false
	}
	i := j.review.plan.intent
	if s != (localSelection{i.user.name, i.group.name, i.target}) || !publicName(s.user) || !publicName(s.group) {
		return nil, grantReview{}, false
	}
	return j, j.establishedBinding(), true
}

// A journal projection is only an expectation for fresh comparison.
func (j *permissionJournal) establishedBinding() grantReview {
	g := grantReview(j.review.plan.scope)
	g.binding.acl.generation = j.current.Result
	g.use.stage = established
	if x := j.current.Rotation; x != nil {
		g.binding.secretBinding.generation = x.Generation
		g.epoch.operation = x.Operation
		g.epoch.incarnation = x.Incarnation
	}
	return g
}

func (p *localPermissions) observeSelection(j *permissionJournal, s localSelection) grantEvidence {
	i, ok := p.backend.resolve(s)
	if !ok || i != j.review.plan.intent {
		return grantEvidence{}
	}
	return j.observe(i)
}

// Check the root even when there are no files to sample. This result
// describes the observed identity and permissions, never a client login.
func (p *localPermissions) establishedGrant(operation uint64, s localSelection) (grantReview, bool) {
	if !p.mu.TryLock() {
		return grantReview{}, false
	}
	defer p.mu.Unlock()
	j, g, ok := p.completedGrant(operation, s)
	if !ok {
		return grantReview{}, false
	}
	e := p.observeSelection(j, s)
	active := g.activeCheck(e.lifecycle)
	if !g.matches(e) || !j.currentHead() || !active() {
		return grantReview{}, false
	}
	return g, true
}

// The run and controls are independent expectations. Derive the tree root
// and identity from the journal, never from the incoming access samples.
func (p *localPermissions) verifyAccess(operation uint64, s localSelection, run uint64, control accessControl, collect func() (accessResults, bool)) bool {
	return p.accessFailure(operation, s, run, control, collect) == ""
}

func (p *localPermissions) accessFailure(operation uint64, s localSelection, run uint64, control accessControl, collect func() (accessResults, bool)) failedCheck {
	if collect == nil {
		return failedPreconditions
	}
	return p.compareAccess(operation, s, run, control, identityPins{}, nil, func(*identityPins) (accessResults, bool) { return collect() })
}

func (p *localPermissions) compareAccess(operation uint64, s localSelection, run uint64, control accessControl, pins identityPins, checks *recoveryChecks, collect func(*identityPins) (accessResults, bool)) failedCheck {
	if run == 0 || !p.mu.TryLock() {
		return failedPreconditions
	}
	defer p.mu.Unlock()
	j, g, ok := p.completedGrant(operation, s)
	if !ok {
		return failedPreconditions
	}
	before := p.observeSelection(j, s)
	beforeActive := g.activeCheck(before.lifecycle)
	if before.target.current.contents != populatedTree || !g.matches(before) || !j.currentHead() || !beforeActive() {
		return failedPreconditions
	}
	var denials recoveryChecks
	if !control.denial.nonmember.verified(g.sampleScope(run), before) || !pins.localDenial(before, &denials) {
		return failedDenials
	}
	if control.treeDigest == [32]byte{} {
		return failedPreconditions
	}
	beforeCheck := before.inventoryCheck(&pins, g)
	if inputs, valid := before.inputs(); !valid || inputs != g.grantInputs || !pins.pinGrant(g, before) {
		return failedPreconditions
	}
	results, ok := collect(&pins)
	if !ok || !beforeActive() {
		return failedCollection
	}
	scope := g.sampleScope(run)
	if !results.preserved(&control, scope, g.binding.acl, nil) {
		return failedInheritance
	}
	after := p.observeSelection(j, s)
	if check := results.failure(g, run, control, after); check != "" {
		return check
	}
	if after.initialRecords == nil || !pins.directory.matches(g.sourceRevision, after.initialRecords.records) {
		return failedCollection
	}
	if !pins.localDenial(after, &denials) {
		return failedDenials
	}
	afterCheck := after.inventoryCheck(&pins, g)
	afterActive := g.activeCheck(after.lifecycle)
	stable := func() bool {
		return beforeActive() && afterActive() && denials.valid() && beforeCheck() && afterCheck()
	}
	// A journal read must not repair inconsistent observations.
	if !stable() {
		return failedCollection
	}
	if !j.currentHead() {
		return failedHead
	}
	if !stable() {
		return failedCollection
	}
	if !results.preserved(&control, scope, g.binding.acl, nil) {
		return failedInheritance
	}
	checks.retain(stable)
	return ""
}

// Share the entire comparison with rotation while its intent is still
// pending. Each caller must separately verify the current journal head.
func (results *accessResults) failure(g grantReview, run uint64, control accessControl, current grantEvidence) failedCheck {
	f := stricterFixture{inheritanceFixture{g, run, g.binding.acl.location.root}, control}
	if check := f.failure(current, results.tree[:], results.before, results.after, results.attempts[:], results.logins[:]); check != "" {
		return check
	}
	scope := g.sampleScope(run)
	effective := g.fileIdentity(run)
	switch {
	case results.permissions.scope != scope || !results.permissions.evaluation.matchesScope(scope, g.binding.acl) ||
		!results.preserved(&control, scope, g.binding.acl, nil):
		return failedInheritance
	case !control.denial.nonmember.verified(scope, current) || !results.denied(control, scope):
		return failedDenials
	case !results.exchanged(control) || !results.contentionMatches(control) || !results.nestedMatches(control):
		return failedExchange
	case !results.corroborated(&control, scope, effective) || !results.refusedLogins(&control, scope) || !results.managementVerified(&control, scope, g.binding.secretBinding):
		return failedLogin
	case !results.restrictedFiles(&control, scope):
		return failedRestricted
	case !results.contentionSessions(&control, scope, effective):
		return failedExchange
	case !results.target.matches(scope, activeCredential, restrictedCheckpoint{}) || !results.isolated(control, scope):
		return failedIsolation
	}
	return ""
}
