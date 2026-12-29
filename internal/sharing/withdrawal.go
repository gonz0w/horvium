// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The trusted owner supplies the exact approved baseline and handle by
// value. Neither permission preparation nor file login authorizes removal.
type removalRequest struct {
	access                      removalAccessControl
	treeDigest                  [32]byte
	selection                   localSelection
	preparation, operation, run uint64
	target                      withdrawalTarget
	baseline                    removalReview
}

type removalResults struct {
	finalTarget targetProof
	access      [3]removalAccessSample
	removalIdentities
	tree       preservationTree
	evaluation aclEvaluation
	withdrawalTrace
	finalActivity withdrawalActivity
	after         removalReview
	denial        withdrawalObservation
	scope         sampleScope
}

// Synthetic inputs only. The owner must serialize the lifecycle and journal,
// reject truncated or surplus observations and establish freshness.
type removalSource interface {
	preservation(removalRequest) preservationTree
	removalAuthority(removalRequest) (permissionAuthority, uint64)
	withdrawal(removalRequest) (removalResults, bool)
}

type removalOutcome uint8

const (
	removalRefused removalOutcome = iota
	removalUncertain
	removalComplete
)

func (p *localPermissions) removalDecision(b removalSource, r removalRequest) permissionAuthority {
	return p.validDecision(b.removalAuthority(r))
}

func (p *localPermissions) validDecision(a permissionAuthority, now uint64) permissionAuthority {
	if now == 0 || now < p.clock {
		return permissionAuthority{}
	}
	p.clock = now
	if a.actor == 0 || a.revision == 0 || now >= a.expires {
		return permissionAuthority{}
	}
	return a
}

func (r removalReview) snapshot() removalSnapshot {
	return removalSnapshot{r.acl, r.objects[:], r.controls}
}

// Validate on a private copy so a rejected request cannot disturb an
// active credential. Rebuild the baseline again after publishing intent.
func (p *localPermissions) removalBaseline(j *permissionJournal, g grantReview, r removalRequest, bindings *withdrawalPins) (*credentialLifecycle, credentialLifecycle, bool) {
	source, available := p.backend.(removalSource)
	if !available {
		return nil, credentialLifecycle{}, false
	}
	// Collect before rebuilding membership. Check the borrowed inventory
	// on both sides of the grant callbacks against the same approved digest.
	inventory := source.preservation(r)
	if !inventory.matches(r.target.scope, r.treeDigest, r.baseline, nil) || !r.access.valid(r.target, inventory) {
		return nil, credentialLifecycle{}, false
	}
	e := p.observeSelection(j, r.selection)
	live := e.lifecycle
	if live == nil {
		return nil, credentialLifecycle{}, false
	}
	original := *live
	staged := original
	e.lifecycle = &staged
	tree := inheritanceFixture{g, r.run, g.binding.acl.location.root}
	ok := staged.beginRemoval(r.operation, tree, e, r.baseline.snapshot(), r.target)
	return live, staged, ok && *live == original && bindings.checkGrant(g, e) && r.access.nonmember.verified(r.target.scope, e) && inventory.matches(r.target.scope, r.treeDigest, r.baseline, nil)
}

func (p *localPermissions) removeLocal(r removalRequest) removalOutcome {
	return p.removeReviewed(r, identityPins{})
}

func (p *localPermissions) removeReviewed(r removalRequest, reviewed identityPins) removalOutcome {
	if !p.mu.TryLock() {
		return removalRefused
	}
	defer p.mu.Unlock()
	b, ok := p.backend.(removalSource)
	if !ok || r.operation <= r.preparation {
		return removalRefused
	}
	j, g, ok := p.completedGrant(r.preparation, r.selection)
	if !ok {
		return removalRefused
	}
	a := p.removalDecision(b, r)
	if a == (permissionAuthority{}) {
		return removalRefused
	}
	bindings := withdrawalPins{identityPins: reviewed}
	live, _, valid := p.removalBaseline(j, g, r, &bindings)
	if !valid || p.removalDecision(b, r) != a || !bindings.grants.valid() {
		return removalRefused
	}

	// A lost intent acknowledgement may have retired this owner. Never
	// allow it to use the old completion again, even on interruption.
	p.owner = nil
	m := savedRemoval{Operation: r.operation, Run: r.run, Actor: a.actor, Revision: a.revision, Expires: a.expires}
	next := j.current
	if next.Rotation == nil {
		next.Version = 2
	}
	next.Phase, next.Removal = "removing", &m
	if !j.replaceRecord(next, j.review) {
		return removalUncertain
	}

	current, staged, valid := p.removalBaseline(j, g, r, &bindings)
	if !valid || current != live {
		return removalUncertain
	}
	original := *live
	if !j.currentHead() || p.removalDecision(b, r) != a || *live != original || !bindings.grants.valid() {
		return removalUncertain
	}
	*live = staged
	results, ok := b.withdrawal(r)
	if !ok || *live != staged || staged.removal == nil || *staged.removal != r.baseline {
		live.hold()
		return removalUncertain
	}
	baseline, preserved := live.withdraw(&results.withdrawalTrace, &bindings, r.access.nonmember, g, j.review.plan.intent, r.treeDigest)
	if !baseline.matches(results.finalActivity, grantRemoved, results.scope) || !results.accessVerified(&r, baseline) ||
		!bindings.preserved(results.removalIdentities, results.scope, g, r.access.nonmember) || !results.tree.matches(results.scope, r.treeDigest, results.after, baseline) {
		live.hold()
		return removalUncertain
	}
	if !results.finalTarget.matches(results.scope, grantRemoved, restrictedCheckpoint{}) ||
		!results.evaluation.matches(j.review.plan.intent, g.binding.group.userGroupsGeneration, results.after.acl, live.epoch()) {
		live.hold()
		return removalUncertain
	}
	if !bindings.roles.retainGraph(results.roles, &bindings.grants) {
		live.hold()
		return removalUncertain
	}
	for _, sample := range results.access {
		if !bindings.directory.matches(g.sourceRevision, sample.directory.records) ||
			!bindings.denial.retainGraph(sample.nonmemberRoles, &bindings.grants) {
			live.hold()
			return removalUncertain
		}
	}
	end := removalEvidence{results.after.snapshot(), results.denial, results.scope}
	if !live.finishRemoval(end) {
		return removalUncertain
	}
	bindings.grants.retain(results.captureIdentifiers())
	finished := *live
	if p.removalDecision(b, r) != a || !j.currentHead() || *live != finished || *live.removal != r.baseline || !preserved() ||
		!baseline.matches(results.finalActivity, grantRemoved, results.scope) || !results.accessVerified(&r, baseline) ||
		!bindings.preserved(results.removalIdentities, results.scope, g, r.access.nonmember) ||
		!results.tree.matches(results.scope, r.treeDigest, results.after, baseline) {
		live.hold()
		return removalUncertain
	}
	m.Generation, m.Incarnation = results.after.acl.generation, live.incarnation
	next.Phase = "removed"
	// Publication can invoke history callbacks. Keep the durable record
	// but withhold success if borrowed grant evidence changed.
	if !j.replaceRecord(next, j.review) {
		return removalUncertain
	}
	if !bindings.grants.valid() {
		live.hold()
		return removalUncertain
	}
	return removalComplete
}

// Historical disposition only. A pending or unknown removal must be
// reconciled independently, never resumed by replaying observations.
func readRemoval(store permissionStore, installation uint64, head [32]byte, preparation, operation uint64) (removalOutcome, uint64) {
	if store == nil {
		return removalUncertain, 0
	}
	data, ok := store.read()
	if !ok {
		return removalUncertain, 0
	}
	record, _, valid := decodeJournal(data, installation, head)
	if !valid || record.Phase != "removed" || record.grantOperation() != preparation || record.Removal.Operation != operation {
		return removalUncertain, 0
	}
	return removalComplete, record.Removal.Generation
}
