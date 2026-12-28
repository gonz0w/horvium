// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Inspect supplied evidence without bringing released installations online.
// A complete result can still contain blocked holds with possible exposure.
func (o *operationOwner) catalogContainment(c startupCatalog, sources []installationSource) liveResult {
	reports := make(map[uint64]recoveryReport)
	if !o.inspectCatalog(c, sources, catalogInspection{containment: reports}) {
		return liveResult{blocked: true, possibleExposure: true}
	}
	result := liveResult{reports: reports}
	for _, r := range reports {
		result.possibleExposure = result.possibleExposure || r.possibleExposure
	}
	return result
}

// All histories have passed once. Recheck every permit and head before
// requesting any evidence, then check each hold at its point of use.
func (s restoreSnapshot) inspectHolds(checks *recoveryChecks, reports map[uint64]recoveryReport) bool {
	for i := range s.ops {
		if !s.current(i) {
			return false
		}
	}
	for i, op := range s.ops {
		if !op.containmentEligible() {
			continue
		}
		if !s.current(i) {
			return false
		}
		r, ok := op.inspectContainmentLocked(s.recovery[i], checks)
		op.retainInspectionRun()
		if !ok || r.reopenRequired {
			return false
		}
		r.historyCount = s.history[i].count
		reports[s.pins[i].scope.installation] = r
	}
	return true
}

// Active operators retain their own consumed runs. A released reader is
// temporary, so persist consumption even on refusal or a later failed pass.
// Only the final successful catalog commit may advance the history prefix.
func (op *localOperator) retainInspectionRun() {
	claim := op.guard.claim
	owner, id := claim.owner, claim.scope.installation
	owner.mu.Lock()
	defer owner.mu.Unlock()
	if prior, released := owner.released[id]; released && op.lastAccessRun > prior.lastAccessRun {
		prior.lastAccessRun = op.lastAccessRun
		owner.released[id] = prior
	}
}
