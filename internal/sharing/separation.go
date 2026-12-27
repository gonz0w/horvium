// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// All labels are non-secret fixture identifiers within one run. The owner
// supplies the expected identities independently of the login observations.
type loginIdentity struct {
	actor, credentialLabel uint64
}

type separationFixture struct {
	grant                                         grantReview
	run, managementInstance, managementGeneration uint64
	file, admin                                   loginIdentity
}

type loginScope struct {
	run, managementInstance, managementGeneration uint64
	fileCredential                                credential
	epoch                                         serviceEpoch
	privilegeRevision                             uint64
}

type loginService uint8

const (
	smbLogin loginService = iota + 1
	managementLogin
)

type loginResult uint8

const (
	authenticatedLogin loginResult = iota + 1
	authenticationRefused
	guestLogin
	transportFailure
)

type loginObservation struct {
	scope              loginScope
	presented          loginIdentity
	service            loginService
	result             loginResult
	principal, session uint64
}

// This comparison checks supplied results only. Grant eligibility is a
// prerequisite and does not itself establish credential separation.
func (f separationFixture) matches(current grantEvidence, rows []loginObservation) bool {
	if len(rows) != 4 || f.run == 0 || f.managementInstance == 0 || f.managementGeneration == 0 ||
		f.file.actor == 0 || f.admin.actor == 0 || f.file.actor == f.admin.actor ||
		f.file.credentialLabel == 0 || f.admin.credentialLabel == 0 || f.file.credentialLabel == f.admin.credentialLabel {
		return false
	}
	baseline := [4]loginObservation(rows)
	if !f.grant.matches(current) {
		return false
	}
	scope := loginScope{
		run: f.run, managementInstance: f.managementInstance, managementGeneration: f.managementGeneration,
		fileCredential: f.grant.binding.secretBinding, epoch: f.grant.epoch, privilegeRevision: f.grant.privilegeRevision,
	}
	type attempt struct {
		identity loginIdentity
		service  loginService
	}
	pending := map[attempt]loginResult{
		{f.file, smbLogin}:         authenticatedLogin,
		{f.admin, managementLogin}: authenticatedLogin,
		{f.file, managementLogin}:  authenticationRefused,
		{f.admin, smbLogin}:        authenticationRefused,
	}
	var priorSession uint64
	for _, row := range rows {
		key := attempt{row.presented, row.service}
		want, ok := pending[key]
		// Each unique pair must also have been present before grant callbacks.
		if !ok || row.scope != scope || row.result != want || !slices.Contains(baseline[:], row) {
			return false
		}
		delete(pending, key)
		if want == authenticatedLogin {
			if row.principal != row.presented.actor || row.session == 0 || row.session == priorSession {
				return false
			}
			priorSession = row.session
		} else if row.principal != 0 || row.session != 0 {
			return false
		}
	}
	return len(pending) == 0
}
