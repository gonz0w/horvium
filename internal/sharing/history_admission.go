// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// The trusted directory and history authority must fence the snapshot
// and establish freshness across reopen. Keep no historical rows here.
func (o *localOperator) admitHistory(session operatorSession) bool {
	p := o.historyDecision(session)
	if _, ok := o.checkedHistory(session, p); !ok {
		o.requireReopen()
		return false
	}
	o.historyPin = p
	return true
}

// Reconciliation may append only a single protective suspension.
// checkedHistory verifies the previous prefix and exact current head.
func (o *localOperator) finishHistory(session operatorSession, before [32]byte) bool {
	prior := o.historyPin
	count := prior.count
	j := o.local.journal
	if j.head != before {
		if j.current.Phase != "suspended" {
			return false
		}
		count++
	}
	p := o.historyDecision(session)
	if p.policy != prior.policy || p.count != count {
		return false
	}
	if _, ok := o.checkedHistory(session, p); !ok {
		return false
	}
	o.historyPin = p
	return true
}

func (o *localOperator) admissionCurrent(p recoveryPermit, pin installationPin) bool {
	if !o.atPin(pin) {
		return false
	}
	if o.historyPin.count != 0 && o.historyDecision(p.session) != o.historyPin {
		o.requireReopen()
		return false
	}
	return o.recoveryPermit() == p
}

// Validate every installation before collecting evidence or publishing a hold.
func (o *operationOwner) admitCatalog(pins []installationPin, ops []*localOperator, inspection *operatorSession) []recoveryPermit {
	permits := make([]recoveryPermit, len(ops))
	for i, op := range ops {
		p := op.recoveryPermit()
		if p == (recoveryPermit{}) || inspection != nil && p.session != *inspection || !op.atPin(pins[i]) {
			return nil
		}
		if o.requireHistory && !op.admitHistory(p.session) {
			return nil
		}
		permits[i] = p
	}
	for i, op := range ops {
		if !op.admissionCurrent(permits[i], pins[i]) {
			return nil
		}
	}
	return permits
}

// Caller excludes all operators and has checked the initial catalog.
// No reconciliation may publish before every installation passes admission.
// A later failure withholds the whole result without undoing a hold.
func (o *operationOwner) compareCatalog(c startupCatalog, pins []installationPin, ops []*localOperator, inspection *operatorSession) liveResult {
	failed := liveResult{blocked: true, possibleExposure: true}
	permits := o.admitCatalog(pins, ops, inspection)
	if permits == nil {
		return failed
	}
	var checks recoveryChecks
	before := slices.Clone(pins)
	result := liveResult{reports: make(map[uint64]recoveryReport, len(ops))}
	for i, op := range ops {
		if !op.admissionCurrent(permits[i], pins[i]) {
			return failed
		}
		collect := op.reconcileLocked
		if inspection != nil {
			if !op.containmentEligible() {
				continue
			}
			collect = op.inspectContainmentLocked
		}
		report, ok := collect(permits[i], &checks)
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
	if o.requireHistory {
		for i, op := range ops {
			if !op.finishHistory(permits[i].session, before[i].head) {
				op.requireReopen()
				return failed
			}
			id := pins[i].scope.installation
			report, included := result.reports[id]
			if !included {
				continue
			}
			report.historyCount = op.historyPin.count
			result.reports[id] = report
		}
	}
	for i, op := range ops {
		if !op.admissionCurrent(permits[i], pins[i]) {
			return failed
		}
	}
	if !checks.valid() {
		return failed
	}
	return result
}

// A successful comparison can borrow slices from an evidence provider.
// Revalidate those samples after the final history, policy and catalog
// callbacks, without requesting a second run.
type recoveryChecks []func() bool

func (checks *recoveryChecks) retain(check func() bool) {
	if checks != nil {
		*checks = append(*checks, check)
	}
}

func (checks recoveryChecks) valid() bool {
	for _, check := range checks {
		if !check() {
			return false
		}
	}
	return true
}

// Direct recovery uses the same history and authority checks as catalog
// admission. Keep any protective publication and consumed run on failure.
func (o *localOperator) recoverOne(collect func(recoveryPermit, *recoveryChecks) (recoveryReport, bool)) (recoveryReport, bool) {
	p := o.recoveryPermit()
	if o.historyPin.count == 0 || p == (recoveryPermit{}) {
		return collect(p, nil)
	}
	j := o.local.journal
	pin := installationPin{o.guard.claim.scope, j.head}
	if !o.atPin(pin) || !o.admitHistory(p.session) || !o.admissionCurrent(p, pin) {
		return recoveryReport{}, false
	}
	var checks recoveryChecks
	report, ok := collect(p, &checks)
	if report.reopenRequired {
		return report, ok
	}
	if !o.finishHistory(p.session, pin.head) {
		o.requireReopen()
		return recoveryReport{}, false
	}
	pin.head = j.head
	if !ok || !o.admissionCurrent(p, pin) || !checks.valid() {
		return recoveryReport{}, false
	}
	report.historyCount = o.historyPin.count
	return report, true
}
