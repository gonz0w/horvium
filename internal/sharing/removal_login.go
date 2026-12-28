// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Per client, the outsider, retired user and anonymous presentation
// each start with an independent clean credential context.
type removalContexts [2][3]uint64

type removalLogin struct {
	outsider sessionEvidence
	refusals [2]refusalEvidence // Retired, then anonymous.
}

func (c *removalAccessControl) validLogins(recovery *removalContexts) bool {
	if !c.profiles.valid(c.clients) {
		return false
	}
	used := map[uint64]bool{0: true}
	reserve := func(stage removalContexts) bool {
		for _, client := range stage {
			for _, id := range client {
				if used[id] {
					return false
				}
				used[id] = true
			}
		}
		return true
	}
	for _, stage := range c.contexts {
		if !reserve(stage) {
			return false
		}
	}
	return recovery == nil || reserve(*recovery)
}

func (a *removalLogin) matches(c *removalAccessControl, scope sampleScope, client int, session uint64, contexts [3]uint64) bool {
	want := c.profiles.expectedSession(scope, client, c.outsider, session, contexts[0])
	want.bindIdentity(c.nonmember.identity(scope))
	if a.outsider != want {
		return false
	}
	for i, id := range [...]loginIdentity{c.retired, {}} {
		if a.refusals[i] != c.profiles.expectedRefusal(scope, client, id, contexts[i+1]) {
			return false
		}
	}
	return true
}
