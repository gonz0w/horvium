// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Explicit, separate owner policy for inspection and protective suspension.
// The original mutation approval cannot authorize recovery.
type recoverySource interface {
	recoveryAuthority(installation, operation uint64) (permissionAuthority, uint64)
}

// Phase and generations describe the journal. Only finding and stage
// describe the fresh comparison. No finding proves actual client access,
// isolation, or which operation produced the observed state.
type recoveryReport struct {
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
	}
	switch r.Phase {
	case "intent", "rotating", "removing", "suspended":
		report.blocked, report.possibleExposure = true, true
	case "removed":
		report.blocked = true
	}
	return report
}

func (j *permissionJournal) compareGrant() (permissionFinding, targetStage) {
	e := j.observe(j.review.plan.intent)
	switch e.target.stage {
	case preparing:
		if j.current.Rotation == nil && e.binding.acl.generation == j.current.Result && j.review.plan.confirmed(e) {
			return permissionDesired, preparing
		}
	case established:
		if j.establishedBinding().matches(e) {
			return permissionDesired, established
		}
	}
	return permissionUnknown, 0
}

// Invalidate the volatile review even if the store is unavailable. The
// owner must independently establish the current head before reopening.
func (o *localOperator) blockChanges() {
	o.pending = nil
	o.local.pending = permissionReview{}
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
	if o.closed {
		return recoveryReport{}, false
	}
	b, ok := o.guard.operatorBackend.(recoverySource)
	if !ok {
		return recoveryReport{}, false
	}
	session := o.guard.liveSession()
	if !session.administrator || session.actor == 0 || session.session == 0 {
		return recoveryReport{}, false
	}
	j := o.local.journal
	report := j.history()
	decision := func() permissionAuthority {
		a := o.local.validDecision(b.recoveryAuthority(j.current.Installation, report.operation))
		if a.actor != session.actor || o.guard.liveSession() != session {
			return permissionAuthority{}
		}
		return a
	}
	a := decision()
	if a == (permissionAuthority{}) {
		return recoveryReport{}, false
	}
	if o.reopenRequired || !j.currentHead() || (!report.blocked && (o.local.owner == nil || o.local.unresolved.operation != 0)) {
		return o.requireReopen(), true
	}
	report.pendingReview = o.pending != nil && o.pending.session == session
	suspend := false
	switch report.phase {
	case "intent":
		report.finding = o.local.inspect(report.operation)
	case "complete", "rotated", "suspended":
		report.finding, report.stage = j.compareGrant()
		suspend = report.finding == permissionUnknown && report.phase != "suspended"
		if suspend {
			o.blockChanges()
			report.pendingReview = false
		}
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if decision() != a {
		if suspend {
			o.requireReopen()
		}
		return recoveryReport{}, false
	}
	if suspend {
		next := j.current
		next.Version, next.Phase = 4, "suspended"
		next.Suspension = &savedSuspension{a.actor, a.revision, a.expires}
		if !j.replaceRecord(next, j.review) || !j.currentHead() {
			return o.requireReopen(), true
		}
		if decision() != a {
			return recoveryReport{}, false
		}
		report = j.history()
	}
	return report, true
}
