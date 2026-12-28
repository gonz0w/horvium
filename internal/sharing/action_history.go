// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The operator lock spans the entire action. Never install this check for
// ordinary head-only operators or for independent recovery publications.
func (o *localOperator) beginAction(p *pendingAction, slots int) bool {
	if o.historyPin.count != 0 {
		if !o.checkActionHistory(p, false, slots) {
			return false
		}
		o.local.journal.afterPublish = func() bool { return o.checkActionHistory(p, true, 0) }
	}
	o.guard.active = p
	return true
}

func (o *localOperator) endAction() {
	o.local.journal.afterPublish = nil
	o.guard.active = nil
}

// Acknowledgement has already advanced the journal. Check the old ordered
// prefix and the exact new head, with no room for an intervening record.
// Failure cannot undo publication. Stop before another effect or success.
func (o *localOperator) checkActionHistory(p *pendingAction, appended bool, slots int) bool {
	count := o.historyPin.count
	if appended {
		count++
	}
	permit := o.historyDecision(p.session)
	if permit.count == count && (p.historyPolicy == (permissionAuthority{}) || permit.policy == p.historyPolicy) {
		if verified, ok := o.checkedHistory(p.session, permit); ok {
			p.historyPolicy = permit.policy
			o.historyPin = permit
			// A full, verified history remains readable and releasable.
			// Reserve worst-case room before beginning the whole sequence.
			return verified.capacity.fullRecords >= slots
		}
	}
	o.requireReopen()
	return false
}
