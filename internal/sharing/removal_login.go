// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Per client, the outsider, retired user and anonymous presentation
// each start with an independent clean credential context.
type removalContexts [2][3]uint64

type removalLogin struct {
	outsider sessionEvidence
	refusals [2]refusalEvidence // Retired, then anonymous.
}

// A rejected authentication has no negotiated session. Require explicit
// refusal at both endpoints, with no principal or session issued.
type refusalObservation struct {
	scope              sampleScope
	server, network    [32]byte
	client, context    uint64
	identity           loginIdentity
	result             loginResult
	principal, session uint64
}

type refusalEvidence struct {
	profile           clientProfile // Reviewed client environment, not a negotiated session.
	client, server    refusalObservation
	cacheClean, fresh bool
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
	if a.outsider != c.profiles.expectedSession(scope, client, c.outsider, session, contexts[0]) {
		return false
	}
	for i, id := range [...]loginIdentity{c.retired, {}} {
		event := refusalObservation{
			scope: scope, server: c.profiles.server, network: c.profiles.network,
			client: c.clients[client], context: contexts[i+1], identity: id, result: authenticationRefused,
		}
		if a.refusals[i] != (refusalEvidence{profile: c.profiles.clients[client], client: event, server: event, cacheClean: true, fresh: true}) {
			return false
		}
	}
	return true
}
