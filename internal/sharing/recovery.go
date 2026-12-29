// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Explicit, separate owner policy for inspection and protective suspension.
// The original mutation approval cannot authorize recovery.
type recoverySource interface {
	recoveryAuthority(installation, operation uint64) (permissionAuthority, uint64)
}

// Phase and generations describe the journal. Findings, stages and run numbers
// describe the fresh comparison. No finding proves actual client access,
// isolation, or which operation produced the observed state.
type recoveryReport struct {
	historyCount                                             int // Verified retained records including commissioning, zero for head-only checks.
	interrupted                                              interruptedObservation
	containmentRun                                           uint64 // Explicit inspection only. Never clears a suspension.
	continuityRun                                            uint64 // Only for an independently requested outage comparison.
	failure                                                  suspensionDetail
	removalRun                                               uint64 // Separate from the terminal journal disposition.
	accessRun                                                uint64 // Zero unless the comparison verified populated access.
	phase                                                    string
	action                                                   localAction
	operation, actor, suspendedBy                            uint64
	selection                                                localSelection
	aclGeneration, credentialGeneration                      uint64
	finding                                                  permissionFinding
	stage                                                    targetStage
	blocked, possibleExposure, reopenRequired, pendingReview bool
}

func (j *permissionJournal) history() recoveryReport {
	r := j.current
	report := recoveryReport{phase: r.Phase}
	if r.Phase == "initial" {
		return report
	}
	i := j.review.plan.intent
	report.selection = localSelection{i.user.name, i.group.name, i.target}
	report.operation, report.actor, report.action = r.Operation, r.Review.Actor, prepareAccess
	report.aclGeneration, report.credentialGeneration = r.Result, r.Review.CredentialGeneration
	if x := r.Rotation; x != nil {
		report.operation, report.actor, report.action = x.Operation, x.Actor, rotateAccess
		report.credentialGeneration = x.Generation
	}
	if m := r.Removal; m != nil {
		report.operation, report.actor, report.action = m.Operation, m.Actor, removeAccess
		if r.Phase == "removed" {
			report.aclGeneration, report.credentialGeneration = m.Generation, 0
		}
	}
	if h := r.Suspension; h != nil {
		report.suspendedBy = h.Actor
		if h.Detail != nil {
			report.failure = *h.Detail
		}
	}
	switch r.Phase {
	case "intent", "rotating", "removing", "suspended":
		report.blocked, report.possibleExposure = true, true
	case "removed":
		report.blocked = true
	}
	return report
}

// The supplying owner must establish run freshness across process loss.
// These checks consume bounded observations and never initiate a login.
type recoveryKey struct {
	installation, operation uint64
	head                    [32]byte
	selection               localSelection
}

type recoveryControls struct {
	continuity continuityControl
	key        recoveryKey
	run        uint64
	control    accessControl
}

type recoverySamples struct {
	continuity continuityTrace
	key        recoveryKey
	run        uint64
	results    accessResults
}

type recoveryAccessSource interface {
	accessControls(recoveryKey) (recoveryControls, bool)
	accessSamples(recoveryKey, uint64) (recoverySamples, bool)
}

func (o *localOperator) checkAccess(r *recoveryReport, pins recoveryGrant, checks *recoveryChecks, authorized func() bool) suspensionDetail {
	j := o.local.journal
	source, ok := o.guard.operatorBackend.(recoveryAccessSource)
	if !ok || !authorized() || !j.currentHead() {
		return suspensionDetail{Check: failedControls}
	}
	key := recoveryKey{j.current.Installation, r.operation, j.head, r.selection}
	c, ok := source.accessControls(key)
	if !authorized() || !ok || c.key != key || c.run <= o.lastAccessRun {
		return suspensionDetail{Check: failedControls}
	}
	// Consume even a failed run. A later observation must be independent.
	o.lastAccessRun = c.run
	if !pins.roles.agreesOnAuthority(pins.denial) || !pins.historyMatches(c.control.denial.nonmember, j.establishedBinding().sampleScope(c.run)) {
		return suspensionDetail{failedDenials, c.run}
	}
	var stable func() bool
	collect := func(pins *identityPins) (accessResults, bool) {
		if !authorized() || !j.currentHead() {
			return accessResults{}, false
		}
		v, ok := source.accessSamples(key, c.run)
		// Validate before authority can repair a bad inventory. Keep only
		// the bounded tree and identity inventories through the last admission callback.
		matched := ok && v.key == key && v.run == c.run &&
			v.continuity.matches(c.continuity, c.control, j.establishedBinding(), c.run, &v.results)
		if matched {
			g := j.establishedBinding()
			trees := v.treeCheck(c.control.treeDigest, g.sampleScope(c.run), c.continuity.requested)
			stable = trees
			if c.continuity.requested {
				identities := v.identityCheck(pins, g)
				stable = func() bool { return trees() && identities() }
			}
			matched = stable()
		}
		return v.results, authorized() && matched
	}
	if check := o.local.compareAccess(r.operation, r.selection, c.run, c.control, pins.identityPins, checks, collect); check != "" {
		return suspensionDetail{check, c.run}
	}
	if !stable() {
		return suspensionDetail{failedCollection, c.run}
	}
	checks.retain(stable)
	r.accessRun = c.run
	if c.continuity.requested {
		r.continuityRun = c.run
	}
	return suspensionDetail{}
}

// Keep the provider's original rows live through final admission. The
// detached pins separately compare independently collected inventories.
func (e grantEvidence) retainInputs(checks *recoveryChecks) {
	if checks != nil {
		if inputs, ok := e.inputs(); ok {
			checks.retain(func() bool { current, ok := e.inputs(); return ok && current == inputs })
		}
	}
}

func (j *permissionJournal) compareGrant(pins *recoveryGrant, checks *recoveryChecks) (permissionFinding, targetStage, treeContents) {
	e := j.observe(j.review.plan.intent)
	e.retainInputs(checks)
	switch e.target.stage {
	case preparing:
		if j.current.Rotation == nil && e.binding.acl.generation == j.current.Result && j.review.plan.confirmed(e) {
			return permissionDesired, preparing, emptyTree
		}
	case established:
		g := j.establishedBinding()
		if g.matches(e) && (e.target.current.contents != populatedTree ||
			pins.observe(g, e, j.current.Phase == "suspended", checks)) {
			return permissionDesired, established, e.target.current.contents
		}
	}
	return permissionUnknown, 0, 0
}

// Invalidate the volatile review even if the store is unavailable. The
// owner must independently establish the current head before reopening.
func (o *localOperator) blockChanges() {
	o.pending = nil
	o.local.clearPreview()
	o.local.owner = nil
}

func (o *localOperator) requireReopen() recoveryReport {
	o.blockChanges()
	o.reopenRequired = true
	return recoveryReport{blocked: true, possibleExposure: true, reopenRequired: true}
}

// Serialize with review and confirmation. Inspect unresolved changes but
// never replay them. The only publication is a conditional suspension of
// an unverifiable completed grant. Nothing here clears a suspension.
func (o *localOperator) reconcile() (recoveryReport, bool) {
	if !o.mu.TryLock() {
		return recoveryReport{}, false
	}
	defer o.mu.Unlock()
	return o.recoverOne(o.reconcileLocked)
}

type recoveryPermit struct {
	session operatorSession
	policy  permissionAuthority
}

func (o *localOperator) recoveryPermit() recoveryPermit {
	b, ok := o.guard.operatorBackend.(recoverySource)
	if !ok || o.closed {
		return recoveryPermit{}
	}
	session := o.guard.liveSession()
	if !session.administrator || session.actor == 0 || session.session == 0 {
		return recoveryPermit{}
	}
	j := o.local.journal
	a := o.local.validDecision(b.recoveryAuthority(j.current.Installation, j.history().operation))
	if a.actor != session.actor || o.guard.liveSession() != session {
		return recoveryPermit{}
	}
	return recoveryPermit{session, a}
}

// Caller holds the operator lock and has just checked the supplied permit.
func (o *localOperator) reconcileLocked(permit recoveryPermit, checks *recoveryChecks) (recoveryReport, bool) {
	if permit == (recoveryPermit{}) {
		return recoveryReport{}, false
	}
	session, a := permit.session, permit.policy
	j := o.local.journal
	report := j.history()
	if o.reopenRequired || !j.currentHead() || (!report.blocked && (o.local.owner == nil || o.local.unresolved.operation != 0)) {
		return o.requireReopen(), true
	}
	report.pendingReview = o.pending != nil && o.pending.session == session
	var grantChecks, accessChecks recoveryChecks
	suspend := false
	var failure suspensionDetail
	switch report.phase {
	case "rotating", "removing":
		return o.checkInterrupted(report, permit, checks)
	case "removed":
		return o.checkRemoved(report, permit, checks)
	case "intent":
		report.finding = o.local.inspectWithChecks(report.operation, &grantChecks)
	case "complete", "rotated", "suspended":
		var contents treeContents
		var pins recoveryGrant
		report.finding, report.stage, contents = j.compareGrant(&pins, &grantChecks)
		if report.finding == permissionUnknown {
			failure.Check = failedGrant
		}
		if contents == populatedTree && report.phase != "suspended" {
			valid := true
			failure = o.checkAccess(&report, pins, &accessChecks, func() bool {
				valid = valid && o.recoveryPermit() == permit
				return valid
			})
			if !valid {
				o.requireReopen()
				return recoveryReport{}, false
			}
			if report.accessRun == 0 {
				report.finding, report.stage = permissionUnknown, 0
			}
		}
		suspend = report.finding == permissionUnknown && report.phase != "suspended"
		if suspend {
			o.blockChanges()
			report.pendingReview = false
		}
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if o.recoveryPermit() != permit {
		if suspend {
			o.requireReopen()
		}
		return recoveryReport{}, false
	}
	if !accessChecks.valid() {
		return recoveryReport{}, false
	}
	if suspend {
		next := j.current
		next.Version, next.Phase = 5, "suspended"
		next.Suspension = &savedSuspension{Actor: a.actor, Revision: a.revision, Expires: a.expires, Detail: &failure}
		if !j.replaceRecord(next, j.review) || !j.currentHead() {
			return o.requireReopen(), true
		}
		if o.recoveryPermit() != permit {
			return recoveryReport{}, false
		}
		// The suspension reports only durable history. A failed comparison
		// supplies no successful grant finding to admit.
		return j.history(), true
	}
	if !grantChecks.valid() {
		return recoveryReport{}, false
	}
	if checks != nil {
		*checks = append(*checks, grantChecks...)
		*checks = append(*checks, accessChecks...)
	}
	return report, true
}
