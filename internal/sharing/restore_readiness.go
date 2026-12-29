// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Unlike active-only permissionReadiness, include every released installation.
// A stored collision prevents this view. restoreAssessment remains available
// to diagnose those collisions without collecting identity evidence.
func (o *operationOwner) restoreReadiness(c startupCatalog, sources []installationSource) (map[uint64]readinessReport, bool) {
	view := catalogInspection{readiness: make(map[uint64]readinessReport)}
	if !o.inspectCatalog(c, sources, view) {
		return nil, false
	}
	return view.readiness, true
}

type restoreSnapshot struct {
	pins     []installationPin
	ops      []*localOperator
	history  []historyPermit
	recovery []recoveryPermit
}

// Replay admission in a private table. A released reader must see other
// released claims too, without changing any live operator or checkpoint.
func (s restoreSnapshot) claims() []*operationClaim {
	claims := new(operationOwner).reserveCatalog(s.pins)
	if claims == nil {
		return nil
	}
	for i, op := range s.ops {
		if !claims[i].stageResources(resourcesFor(op.local.journal.review.plan.scope)) {
			return nil
		}
		claims[i].commitResources()
	}
	return claims
}

func (s restoreSnapshot) current(i int) bool {
	op, p := s.ops[i], s.recovery[i]
	return op.atPin(s.pins[i]) && op.historyDecision(p.session) == s.history[i] && op.recoveryPermit() == p
}

// Compare the complete private observations across the catalog callback.
// The caller verifies history again and rechecks borrowed evidence before
// making any result or checkpoint visible.
func (s restoreSnapshot) readBindings(c startupCatalog, checks *recoveryChecks, result map[uint64]readinessReport) bool {
	claims := s.claims()
	if claims == nil {
		return false
	}
	first := make([]readinessSample, len(s.ops))
	identities := make([]identityPins, len(s.ops))
	for pass := range 2 {
		if pass == 1 && !c.pinned(c.revision, slices.Clone(s.pins)) {
			return false
		}
		for i := range s.ops {
			if !s.current(i) {
				return false
			}
		}
		for i, op := range s.ops {
			if !s.current(i) {
				return false
			}
			sample := op.assessBinding(checks, claims[i], &identities[i])
			if pass == 0 {
				first[i] = sample
			} else if first[i] != sample {
				return false
			}
		}
	}
	checkProspectiveGroups(first)
	checkProspectiveTargets(first)
	for i, p := range s.pins {
		result[p.scope.installation] = first[i].report
	}
	return true
}
