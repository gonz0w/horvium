// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// All labels are non-secret fixture identifiers within one run. The owner
// supplies the expected identities independently of the login observations.
type loginIdentity struct {
	actor, credentialLabel uint64
}

type loginContext struct {
	managementInstance, managementGeneration uint64
	file, admin                              loginIdentity
}

type separationFixture struct {
	loginContext
	grant grantReview
	run   uint64
}

type loginScope struct {
	sampleScope
	managementInstance, managementGeneration uint64
	fileCredential                           credential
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

func (c loginContext) valid() bool {
	return c.managementInstance != 0 && c.managementGeneration != 0 &&
		c.file.actor != 0 && c.admin.actor != 0 && c.file.actor != c.admin.actor &&
		c.file.credentialLabel != 0 && c.admin.credentialLabel != 0 && c.file.credentialLabel != c.admin.credentialLabel
}

// This comparison checks supplied results only. Grant eligibility is a
// prerequisite and does not itself establish credential separation.
func (f separationFixture) matches(current grantEvidence, rows []loginObservation) bool {
	if len(rows) != 4 || f.run == 0 || !f.loginContext.valid() {
		return false
	}
	baseline := [4]loginObservation(rows)
	return f.grant.matches(current) && f.fileSession(baseline, rows) != 0
}

// The caller rechecks the grant once, either directly or through the ACL
// tree. Zero cannot identify a successful session.
func (f separationFixture) fileSession(baseline [4]loginObservation, rows []loginObservation) uint64 {
	if len(rows) != len(baseline) {
		return 0
	}
	scope := loginScope{
		sampleScope:        f.grant.sampleScope(f.run),
		managementInstance: f.managementInstance, managementGeneration: f.managementGeneration,
		fileCredential: f.grant.binding.secretBinding,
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
	var priorSession, fileSession uint64
	for _, row := range rows {
		key := attempt{row.presented, row.service}
		want, ok := pending[key]
		// Each unique pair must also have been present before grant callbacks.
		if !ok || row.scope != scope || row.result != want || !slices.Contains(baseline[:], row) {
			return 0
		}
		delete(pending, key)
		if want == authenticatedLogin {
			if row.principal != row.presented.actor || row.session == 0 || row.session == priorSession {
				return 0
			}
			priorSession = row.session
			if row.service == smbLogin {
				fileSession = row.session
			}
		} else if row.principal != 0 || row.session != 0 {
			return 0
		}
	}
	if len(pending) != 0 {
		return 0
	}
	return fileSession
}
