// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

type readinessState uint8

const (
	bindingUnverified readinessState = iota
	needsPreparation
	profileMatches
	bindingVerified
	bindingHeld
	bindingRemoved
)

// Diagnostic values only. No operation, approval, raw ACL path or secret.
// A matching binding is not evidence of successful client access.
type readinessReport struct {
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
	report readinessReport
	grant  grantReview
}

func (o *localOperator) assessBinding(checks *recoveryChecks) readinessSample {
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
		return missing
	}
	i := o.guard.claim.scope.intent
	selection := localSelection{i.user.name, i.group.name, i.target}
	if got, ok := o.guard.resolve(selection); !ok || got != i {
		return missing
	}
	e := j.observe(i)
	before := e.binding.acl.groupRights()
	state := bindingVerified
	var g grantReview
	if phase == "initial" || phase == "reserved" {
		plan, ok := planPermissions(i, e)
		if !ok || phase == "reserved" && plan != j.review.plan {
			return missing
		}
		state = profileMatches
		if plan.changes() {
			state = needsPreparation
		}
		g = grantReview(plan.scope)
		// Recheck borrowed inputs with the same private projection as the planner.
		e.binding.acl = plan.desired
	} else if e.target.stage == preparing {
		if phase != "complete" || e.binding.acl.generation != j.current.Result || !j.review.plan.confirmed(e) {
			return missing
		}
		g = grantReview(j.review.plan.scope)
		g.binding.acl.generation = j.current.Result
	} else {
		g = j.establishedBinding()
		if !g.matches(e) {
			return missing
		}
	}
	checks.retain(func() bool { v, ok := e.inputs(); return ok && v == g.grantInputs })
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
	for n, op := range ops {
		if !op.admissionCurrent(permits[n], pins[n]) {
			return nil, false
		}
		first[n] = op.assessBinding(&checks)
	}
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return nil, false
	}
	for n, op := range ops {
		if !op.admissionCurrent(permits[n], pins[n]) || op.assessBinding(&checks) != first[n] {
			return nil, false
		}
	}
	for n, op := range ops {
		if !op.finishHistory(permits[n].session, pins[n].head) {
			op.requireReopen()
			return nil, false
		}
	}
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
