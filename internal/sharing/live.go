// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// A complete pass may still report individual holds. Failure withholds
// every report, without rolling back suspensions or consumed access runs.
type liveResult struct {
	blocked, possibleExposure bool
	reports                   map[uint64]recoveryReport
}

// A release takes the operator lock first, so never wait for one here.
// Provisional opens have no operator yet and prevent a complete pass.
func (o *operationOwner) lockActive(pins []installationPin) []*localOperator {
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.ready || o.checking || len(pins) != len(o.held) {
		return nil
	}
	active := make(map[operationScope]*localOperator, len(pins))
	for claim, op := range o.held {
		active[claim.scope] = op
	}
	ops := make([]*localOperator, 0, len(pins))
	for _, p := range pins {
		op := active[p.scope]
		if op == nil || !op.mu.TryLock() {
			for _, locked := range ops {
				locked.mu.Unlock()
			}
			return nil
		}
		delete(active, p.scope)
		ops = append(ops, op)
	}
	o.checking = true
	return ops
}

func (o *operationOwner) unlockActive(ops []*localOperator) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, op := range ops {
		op.mu.Unlock()
	}
	o.checking = false
}

// The catalog provider must fence membership and external writers throughout.
// A stale caller pin alone does not invalidate a newer local journal.
func (o *localOperator) atPin(p installationPin) bool {
	j := o.local.journal
	if o.reopenRequired || o.guard.claim.scope != p.scope || j.head != p.head {
		return false
	}
	if !j.currentHead() {
		o.requireReopen()
		return false
	}
	return true
}

// All provider calls run outside the reservation lock. Check every grant's
// authority and head before any reconciliation can publish a suspension.
func (o *operationOwner) reconcileAll(c startupCatalog) liveResult {
	failed := liveResult{blocked: true, possibleExposure: true}
	if o == nil || !c.complete || c.revision == 0 || c.pinned == nil || len(c.pins) > maxOperators {
		return failed
	}
	pins := slices.Clone(c.pins)
	ops := o.lockActive(pins)
	if ops == nil {
		return failed
	}
	defer o.unlockActive(ops)
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return failed
	}
	permits := make([]recoveryPermit, len(ops))
	for i, op := range ops {
		permits[i] = op.recoveryPermit()
		if permits[i] == (recoveryPermit{}) || !op.atPin(pins[i]) {
			return failed
		}
	}
	result := liveResult{reports: make(map[uint64]recoveryReport, len(ops))}
	for i, op := range ops {
		if op.recoveryPermit() != permits[i] {
			return failed
		}
		report, ok := op.reconcileLocked(permits[i])
		if !ok || report.reopenRequired {
			return failed
		}
		pins[i].head = op.local.journal.head
		result.reports[pins[i].scope.installation] = report
		result.possibleExposure = result.possibleExposure || report.possibleExposure
	}
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return failed
	}
	for i, op := range ops {
		if !op.atPin(pins[i]) || op.recoveryPermit() != permits[i] {
			return failed
		}
	}
	return result
}
