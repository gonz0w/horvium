// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Per client, the outsider, retired user, anonymous and admin presentations
// each start with an independent clean credential context.
type removalContexts [2][4]uint64

type removalLogin struct {
	outsider sessionEvidence
	refusals [3]refusalEvidence // Retired, anonymous, then administrator.
}

func (c *removalAccessControl) validLogins(service uint64, recovery *removedControls) bool {
	if !c.profiles.valid(c.clients) || !c.login.separate(service, c.outsider) || c.login.file != c.retired {
		return false
	}
	contexts := map[uint64]bool{0: true}
	sessions := map[uint64]bool{0: true}
	reserve := func(stage removalContexts, pair [2]uint64, m managementControl) bool {
		for _, id := range [...]uint64{pair[0], pair[1], m.session} {
			if sessions[id] {
				return false
			}
			sessions[id] = true
		}
		for _, ids := range [][]uint64{stage[0][:], stage[1][:], m.contexts[:]} {
			for _, id := range ids {
				if contexts[id] {
					return false
				}
				contexts[id] = true
			}
		}
		return true
	}
	for i, stage := range c.contexts {
		if !reserve(stage, c.sessions[i], c.management[i]) {
			return false
		}
	}
	return recovery == nil || reserve(recovery.contexts, recovery.sessions, recovery.management)
}

func (a *removalLogin) matches(c *removalAccessControl, scope sampleScope, client int, session uint64, contexts [4]uint64) bool {
	want := c.profiles.expectedSession(scope, client, c.outsider, session, contexts[0])
	want.bindIdentity(c.nonmember.identity(scope))
	if a.outsider != want {
		return false
	}
	for i, id := range [...]loginIdentity{c.retired, {}, c.login.admin} {
		if a.refusals[i] != c.profiles.expectedRefusal(scope, client, id, contexts[i+1]) {
			return false
		}
	}
	return true
}
