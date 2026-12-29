// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// One positive administrator control, then explicit management refusals
// for the reviewed file user and authenticated nonmember. All tokens are
// nonsecret and supplied independently of the endpoint observations.
type managementControl struct {
	session  uint64
	contexts [3]uint64
}

type managementEvidence struct {
	client, server    loginObservation
	stage             credentialPhase
	context           uint64
	cacheClean, fresh bool
}

type managementProof [3]managementEvidence

func (c loginContext) separate(service uint64, outsider loginIdentity) bool {
	return c.valid() && c.managementInstance != service &&
		outsider.actor != 0 && outsider.actor != c.file.actor && outsider.actor != c.admin.actor &&
		outsider.credentialLabel != 0 && outsider.credentialLabel != c.file.credentialLabel &&
		outsider.credentialLabel != c.admin.credentialLabel
}

func (c loginContext) managementResult(scope sampleScope, binding credential, id loginIdentity, stage credentialPhase, context, session uint64) managementEvidence {
	row := loginObservation{scope: loginScope{scope, c.managementInstance, c.managementGeneration, binding}, presented: id, service: managementLogin, result: authenticationRefused}
	if id == c.admin {
		row.result, row.principal, row.session = authenticatedLogin, id.actor, session
	}
	return managementEvidence{client: row, server: row, stage: stage, context: context, cacheClean: true, fresh: true}
}

func (p *managementProof) matches(scope sampleScope, stage credentialPhase, c loginContext, control managementControl, file credential, outsider loginIdentity, n nonmemberControl) bool {
	if !c.separate(scope.epoch.service, outsider) {
		return false
	}
	other := credential{subject: n.user, generation: n.credential, active: true, smbOnly: true}
	for i, id := range [...]loginIdentity{c.admin, c.file, outsider} {
		binding := file
		if i == 2 {
			binding = other
		}
		if p[i] != c.managementResult(scope, binding, id, stage, control.contexts[i], control.session) {
			return false
		}
	}
	return true
}

// The existing four unordered observations independently identify the
// successful management session and the failed file-user presentation.
func (r *accessResults) managementVerified(c *accessControl, scope sampleScope, file credential) bool {
	return r.management.matches(scope, activeCredential, c.login, c.sessions.management, file, c.denial.outsider, c.denial.nonmember) &&
		slices.Contains(r.logins[:], r.management[0].server) && slices.Contains(r.logins[:], r.management[1].server)
}
