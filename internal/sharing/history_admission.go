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

// Caller excludes all operators and has checked the initial catalog.
// No reconciliation may publish before every installation passes admission.
// A later failure withholds the whole result without undoing a hold.
func (o *operationOwner) compareCatalog(c startupCatalog, pins []installationPin, ops []*localOperator) liveResult {
	failed := liveResult{blocked: true, possibleExposure: true}
	permits := make([]recoveryPermit, len(ops))
	for i, op := range ops {
		p := op.recoveryPermit()
		if p == (recoveryPermit{}) || !op.atPin(pins[i]) {
			return failed
		}
		if o.requireHistory && !op.admitHistory(p.session) {
			return failed
		}
		permits[i] = p
	}
	for i, op := range ops {
		if !op.admissionCurrent(permits[i], pins[i]) {
			return failed
		}
	}
	before := slices.Clone(pins)
	result := liveResult{reports: make(map[uint64]recoveryReport, len(ops))}
	for i, op := range ops {
		if !op.admissionCurrent(permits[i], pins[i]) {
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
	if o.requireHistory {
		for i, op := range ops {
			if !op.finishHistory(permits[i].session, before[i].head) {
				op.requireReopen()
				return failed
			}
			id := pins[i].scope.installation
			report := result.reports[id]
			report.historyCount = op.historyPin.count
			result.reports[id] = report
		}
	}
	for i, op := range ops {
		if !op.admissionCurrent(permits[i], pins[i]) {
			return failed
		}
	}
	return result
}
