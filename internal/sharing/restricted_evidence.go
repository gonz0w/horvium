// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The held session and handle persist across the outage. Include the
// checkpoint in each observation so earlier reads cannot stand in for later ones.
type restrictedCheckpoint struct {
	elapsedMS          uint64
	management, helper componentObservation
}

type restrictedOutcome struct {
	fileAttempt
	restrictedCheckpoint
	handle                   uint64
	uncached, countsObserved bool
	before, after            [32]byte
}

type restrictedTrace [4]permissionEvidence[restrictedOutcome]

type restrictedContinuity struct {
	held, fresh restrictedTrace
}

// Validate the operations against the independent controls as well as
// checking endpoint agreement. Only the control read uses a held handle.
func (t *restrictedTrace) matches(c *accessControl, scope sampleScope, client int, session, context, handle uint64, step restrictedCheckpoint) bool {
	var attempts [4]fileAttempt
	for i := range t {
		attempts[i] = t[i].client.outcome.fileAttempt
	}
	if !c.matchesAttempts(scope, session, attempts[:]) {
		return false
	}
	for i := range t {
		content := c.targetContent
		var opened uint64
		if i == 0 {
			content = c.controlContent
			opened = handle
		}
		want := restrictedOutcome{
			fileAttempt: attempts[i], restrictedCheckpoint: step, handle: opened,
			uncached: true, countsObserved: true, before: content, after: content,
		}
		if !t[i].matches(&c.sessions.sessionProfiles, client, c.login.file, context, want) {
			return false
		}
	}
	return true
}

func (r *accessResults) restrictedFiles(c *accessControl, scope sampleScope) bool {
	for i := range r.restricted {
		if !r.restricted[i].matches(c, scope, i, r.exchange.logins[i].login.session, c.sessions.contexts[i][0], 0, restrictedCheckpoint{}) {
			return false
		}
	}
	return true
}
