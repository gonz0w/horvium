// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The zero window is the ordinary contention exercise. During continuity
// each trial starts at the checkpoint immediately preceding the stop.
type lockWindow [3]restrictedCheckpoint

func (d *continuityControl) sessionsAndObjectsValid(c accessControl, r *accessResults, scope sampleScope) bool {
	if !d.valid(c, scope, r.logins) || !d.objectsDistinct(&c, &r.tree, r.inventory) {
		return false
	}
	requests := map[uint64]bool{0: true}
	for _, set := range []*contentionControl{&c.contention, &d.locks[0], &d.locks[1]} {
		for _, b := range set.trials {
			if requests[b.request] {
				return false
			}
			requests[b.request] = true
			if b.retry != 0 {
				if requests[b.retry] {
					return false
				}
				requests[b.retry] = true
			}
		}
	}
	return true
}

// Compare offsets by subtraction after the trace has established strict
// checkpoint order. The first group must finish before the next stop.
func (t *continuityTrace) locksMatch(d *continuityControl, c accessControl, r *accessResults, scope sampleScope, id sessionIdentity) bool {
	if t[0].locks != nil || t[1].locks != nil || t[3].locks != nil {
		return false
	}
	for i, control := range d.locks {
		first := 2 * i
		rows := t[first+2].locks
		if rows == nil {
			return false
		}
		var w lockWindow
		for j := range w {
			s := &t[first+j]
			w[j] = restrictedCheckpoint{s.elapsedMS, s.management, s.helper}
		}
		stop, restart := w[1].elapsedMS-w[0].elapsedMS, w[2].elapsedMS-w[0].elapsedMS
		for j := range rows {
			steps := &rows[j].steps
			if steps[0].elapsedMS >= stop || steps[1].elapsedMS < stop || steps[1].elapsedMS >= restart || steps[2].elapsedMS < restart ||
				steps[7].elapsedMS > ^uint64(0)-w[0].elapsedMS || (i == 0 && steps[7].elapsedMS >= t[3].elapsedMS) {
				return false
			}
		}
		c.contention = control
		id.checkpoint = first + 1
		if !r.trialsMatch(c, rows, w) || !trialSessions(&c, scope, id, rows, first+3) {
			return false
		}
	}
	return true
}
