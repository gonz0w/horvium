// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The operator lock spans the entire action. Never install this check for
// ordinary head-only operators or for independent recovery publications.
func (o *localOperator) beginAction(p *pendingAction, slots int) bool {
	if o.historyPin.count != 0 {
		if !o.checkActionHistory(p, false) || o.historyPin.count > maxHistoryRecords-slots {
			return false
		}
		o.local.journal.afterPublish = func() bool { return o.checkActionHistory(p, true) }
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
func (o *localOperator) checkActionHistory(p *pendingAction, appended bool) bool {
	count := o.historyPin.count
	if appended {
		count++
	}
	permit := o.historyDecision(p.session)
	if permit.count == count && (p.historyPolicy == (permissionAuthority{}) || permit.policy == p.historyPolicy) {
		if _, ok := o.checkedHistory(p.session, permit); ok {
			p.historyPolicy = permit.policy
			o.historyPin = permit
			return true
		}
	}
	o.requireReopen()
	return false
}
