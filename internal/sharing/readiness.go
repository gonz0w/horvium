// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Name the first comparison that failed. These labels carry no provider
// text and do not assert the cause of an incomplete observation.
type readinessCheck string

const (
	checkACLTarget      readinessCheck = "acl-target-conflict"
	checkSharedGroup    readinessCheck = "shared-group-conflict"
	checkDedicatedGroup readinessCheck = "dedicated-group-conflict"
	checkOperator       readinessCheck = "operator"
	checkSelection      readinessCheck = "selection"
	checkAssignment     readinessCheck = "local-assignment"
	checkMembership     readinessCheck = "membership"
	checkMappings       readinessCheck = "smb-mappings"
	checkIdentifiers    readinessCheck = "identifier-history"
	checkPublicRecords  readinessCheck = "public-records"
	checkRoster         readinessCheck = "group-roster"
	checkEffectiveACL   readinessCheck = "effective-acl"
	checkPreparation    readinessCheck = "preparation-policy"
	checkGrantInputs    readinessCheck = "grant-inputs"
	checkPrivileges     readinessCheck = "privileges"
	checkLookup         readinessCheck = "lookup-snapshot"
	checkChangedInputs  readinessCheck = "changed-inputs"
	checkReservation    readinessCheck = "recorded-reservation"
	checkRecordedGrant  readinessCheck = "recorded-grant"
)

type readinessState uint8

const (
	bindingUnverified readinessState = iota
	needsPreparation
	profileMatches
	bindingVerified
	bindingHeld
	bindingRemoved
	bindingNotAssessed // Stored conflicts prevented the entire binding pass.
)

// Diagnostic values only. No operation, approval, raw ACL path or secret.
// A matching binding is not evidence of successful client access.
type readinessReport struct {
	failed                                                  readinessCheck
	state                                                   readinessState
	phase                                                   string
	stage                                                   targetStage
	intent                                                  permissionIntent
	membershipRevision, credentialGeneration, aclGeneration uint64
	before, desired                                         groupRights
}

// Compare the full reviewed evidence between passes, including revisions
// and identities that are deliberately absent from the returned projection.
type readinessSample struct {
	observed groupRights
	report   readinessReport
	grant    grantReview
}

func (o *localOperator) assessBinding(checks *recoveryChecks, claim *operationClaim, identities *identityPins) readinessSample {
	j := o.local.journal
	phase := j.current.Phase
	missing := readinessSample{report: readinessReport{phase: phase}}
	switch phase {
	case "removed":
		missing.report.state = bindingRemoved
		return missing
	case "initial", "reserved", "complete", "rotated":
	default:
		missing.report.state = bindingHeld
		return missing
	}
	if o.local.owner == nil || o.local.unresolved.operation != 0 {
		missing.report.failed = checkOperator
		return missing
	}
	i := o.guard.claim.scope.intent
	selection := localSelection{i.user.name, i.group.name, i.target}
	if got, ok := o.guard.resolve(selection); !ok || got != i {
		missing.report.failed = checkSelection
		return missing
	}
	e, failed := (localProvider{o.guard}).observeChecked(i)
	if failed != "" {
		missing.report.failed = failed
		return missing
	}
	before := e.binding.acl.groupRights()
	state := bindingVerified
	var g grantReview
	if phase == "initial" || phase == "reserved" {
		plan, reason := assessPlan(i, e)
		if reason != "" {
			missing.report.failed = reason
			return missing
		}
		state = profileMatches
		if plan.changes() {
			state = needsPreparation
		}
		g = grantReview(plan.scope)
		e.binding.acl = plan.desired
		// The journal carries the plan only. While the review is live,
		// readiness must also agree with the owner's private preview.
		pending := &o.local.pendingIdentities
		if phase == "reserved" && (plan != j.review.plan ||
			pending.groups != nil && (!pending.roles.sameGraph(e.baseline.roles.expected) ||
				e.initialRecords == nil || !pending.directory.matches(g.sourceRevision, e.initialRecords.records) ||
				!pending.sameMembers(*e.members) || !pending.matches(e.mappings.live, g.binding.secretBinding))) {
			failed = checkReservation
		}
	} else {
		g, failed = assessGrant(e)
		if failed != "" {
			missing.report.failed = failed
			return missing
		}
		if e.target.stage == preparing {
			if phase != "complete" || e.binding.acl.generation != j.current.Result || !j.review.plan.intent.matches(e) || !j.review.plan.matchesObserved(g) {
				failed = checkRecordedGrant
			}
		} else if g != j.establishedBinding() {
			failed = checkRecordedGrant
		}
	}
	// Compare complete inventories per installation, including entries
	// that are deliberately absent from the grant and returned report.
	if !identities.pinGrant(g, e) {
		missing.report.failed = checkChangedInputs
		return missing
	}
	if failed == "" {
		failed = claim.resourceConflict(resourcesFor(permissionScope(g)))
	}
	// Compare valid but unexpected grants privately across both passes.
	// Only the failed check leaves the assessment in this case.
	checks.retain(func() bool { v, ok := e.inputs(); return ok && v == g.grantInputs })
	if failed != "" {
		missing.report.failed = failed
		missing.grant = g
		missing.observed = before
		return missing
	}
	b := g.binding
	return readinessSample{grant: g, report: readinessReport{state: state, phase: phase, stage: e.target.stage, intent: i,
		membershipRevision: b.group.userGroupsGeneration, credentialGeneration: b.secretBinding.generation, aclGeneration: b.acl.generation,
		before: before, desired: b.acl.groupRights()}}
}

// Read the complete active catalog without reserving a preview, collecting
// access samples or publishing a suspension. The owner fences the snapshot.
func (o *operationOwner) permissionReadiness(c startupCatalog) (map[uint64]readinessReport, bool) {
	if o == nil || !o.requireHistory || !c.complete || c.revision == 0 || c.pinned == nil || len(c.pins) == 0 || len(c.pins) > maxOperators {
		return nil, false
	}
	pins := slices.Clone(c.pins)
	ops := o.lockActive(pins)
	if ops == nil {
		return nil, false
	}
	defer o.unlockActive(ops)
	session, ok := o.pinActive(c, pins, ops, true)
	if !ok {
		return nil, false
	}
	permits := o.admitCatalog(pins, ops, session)
	if permits == nil {
		return nil, false
	}
	var checks recoveryChecks
	first := make([]readinessSample, len(ops))
	identities := make([]identityPins, len(ops))
	for n, op := range ops {
		if !op.admissionCurrent(permits[n], pins[n]) {
			return nil, false
		}
		first[n] = op.assessBinding(&checks, op.guard.claim, &identities[n])
	}
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return nil, false
	}
	for n, op := range ops {
		if !op.admissionCurrent(permits[n], pins[n]) || op.assessBinding(&checks, op.guard.claim, &identities[n]) != first[n] {
			return nil, false
		}
	}
	for n, op := range ops {
		if !op.finishHistory(permits[n].session, pins[n].head) {
			op.requireReopen()
			return nil, false
		}
	}
	checkProspectiveGroups(first)
	checkProspectiveTargets(first)
	result := make(map[uint64]readinessReport, len(ops))
	for n, op := range ops {
		if !op.admissionCurrent(permits[n], pins[n]) {
			return nil, false
		}
		result[pins[n].scope.installation] = first[n].report
	}
	if !checks.valid() {
		return nil, false
	}
	return result, true
}

// Initial plans may have no journal claim yet. Compare all otherwise usable
// observations after the two passes agree, before projecting any report.
func checkProspectiveGroups(rows []readinessSample) {
	a := newGroupAssignments()
	for i := range rows {
		if rows[i].report.failed == "" {
			a.add(rows[i].grant.groups[:])
		}
	}
	for i := range rows {
		r := &rows[i].report
		if r.failed == "" && a.conflicts(rows[i].grant.groups[:]) {
			*r = readinessReport{phase: r.phase, failed: checkSharedGroup}
		}
	}
}
