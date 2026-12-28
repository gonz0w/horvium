// SPDX-License-Identifier: BSD-3-Clause
package sharing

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

func (p *sessionProfiles) expectedRefusal(scope sampleScope, client int, id loginIdentity, context uint64) refusalEvidence {
	event := refusalObservation{
		scope: scope, server: p.server, network: p.network,
		client: p.clients[client].client, context: context, identity: id, result: authenticationRefused,
	}
	return refusalEvidence{profile: p.clients[client], client: event, server: event, cacheClean: true, fresh: true}
}

// These corroborate the independent denial attempts and management
// separation matrix. An authenticated nonmember has a positive login.
func (r *accessResults) refusedLogins(c *accessControl, scope sampleScope) bool {
	wrong := loginIdentity{c.login.file.actor, c.denial.wrongLabel}
	for i := range r.refusals {
		for j, id := range [...]loginIdentity{{}, wrong, c.login.admin} {
			if r.refusals[i][j] != c.sessions.expectedRefusal(scope, i, id, c.sessions.refused[i][j]) {
				return false
			}
		}
	}
	return true
}
