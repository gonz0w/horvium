// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func separationCase(t *testing.T) (separationFixture, grantEvidence, []loginObservation) {
	t.Helper()
	e := multiGroup()
	grant, ok := reviewGrant(e)
	if !ok {
		t.Fatal("invalid fixture grant")
	}
	context, rows := loginCase(e)
	return separationFixture{grant: grant, run: 77, loginContext: context}, e, rows
}

func loginCase(e grantEvidence) (loginContext, []loginObservation) {
	context := loginContext{managementInstance: 12, managementGeneration: 5, file: loginIdentity{1, 21}, admin: loginIdentity{2, 22}}
	s := loginScope{sampleScope: targetScope(e.binding.secretBinding, serviceEpoch{11, 20, 0}),
		managementInstance: 12, managementGeneration: 5, fileCredential: e.binding.secretBinding}
	return context, []loginObservation{
		{s, loginIdentity{1, 21}, smbLogin, authenticatedLogin, 1, 31},
		{s, loginIdentity{2, 22}, managementLogin, authenticatedLogin, 2, 32},
		{s, loginIdentity{2, 22}, smbLogin, authenticationRefused, 0, 0},
		{s, loginIdentity{1, 21}, managementLogin, authenticationRefused, 0, 0},
	}
}

func TestLoginSeparation(t *testing.T) {
	f, e, rows := separationCase(t)
	slices.Reverse(rows)
	if !f.matches(e, rows) {
		t.Fatal("refused unordered controls and refusals")
	}
	if f.matches(e, rows[:3]) || f.matches(e, append(rows, rows[0])) {
		t.Fatal("accepted wrong observation count")
	}
	for i := range rows {
		bad := slices.Clone(rows)
		bad[i] = rows[(i+1)%len(rows)]
		if f.matches(e, bad) {
			t.Errorf("duplicate replaced observation %d", i)
		}
	}
	for name, change := range map[string]func(*loginObservation){
		"guest":                     func(o *loginObservation) { o.result = guestLogin },
		"transport":                 func(o *loginObservation) { o.result = transportFailure },
		"unknown":                   func(o *loginObservation) { o.result = 0 },
		"wrong service":             func(o *loginObservation) { o.service = 0 },
		"other actor":               func(o *loginObservation) { o.presented.actor++ },
		"other credential":          func(o *loginObservation) { o.presented.credentialLabel++ },
		"other run":                 func(o *loginObservation) { o.scope.run++ },
		"other management instance": func(o *loginObservation) { o.scope.managementInstance++ },
		"stale administrator":       func(o *loginObservation) { o.scope.managementGeneration-- },
		"other user":                func(o *loginObservation) { o.scope.fileCredential.subject.uid++ },
		"old credential":            func(o *loginObservation) { o.scope.fileCredential.generation-- },
		"other operation":           func(o *loginObservation) { o.scope.epoch.operation++ },
		"other instance":            func(o *loginObservation) { o.scope.epoch.incarnation++ },
		"changed privileges":        func(o *loginObservation) { o.scope.privilegeRevision++ },
	} {
		t.Run(name, func(t *testing.T) {
			for i := range rows {
				bad := slices.Clone(rows)
				change(&bad[i])
				if f.matches(e, bad) {
					t.Fatalf("accepted changed observation %d", i)
				}
			}
		})
	}
}

func TestLoginOutcomes(t *testing.T) {
	for name, change := range map[string]func([]loginObservation){
		"admin logged in to SMB":            func(r []loginObservation) { r[2].result = authenticatedLogin; r[2].principal = 2; r[2].session = 33 },
		"file user logged in to management": func(r []loginObservation) { r[3].result = authenticatedLogin; r[3].principal = 1; r[3].session = 34 },
		"failed control":                    func(r []loginObservation) { r[1].result = authenticationRefused; r[1].principal = 0; r[1].session = 0 },
		"wrong principal":                   func(r []loginObservation) { r[0].principal = 2 },
		"missing session":                   func(r []loginObservation) { r[1].session = 0 },
		"shared session":                    func(r []loginObservation) { r[1].session = r[0].session },
		"session on denial":                 func(r []loginObservation) { r[2].session = 33 },
		"principal on denial":               func(r []loginObservation) { r[3].principal = 1 },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, rows := separationCase(t)
			change(rows)
			if f.matches(e, rows) {
				t.Fatal("accepted invalid login evidence")
			}
		})
	}
}

func TestLoginFixtureBinding(t *testing.T) {
	for name, change := range map[string]func(*separationFixture){
		"absent run":        func(f *separationFixture) { f.run = 0 },
		"absent instance":   func(f *separationFixture) { f.managementInstance = 0 },
		"absent generation": func(f *separationFixture) { f.managementGeneration = 0 },
		"absent actor":      func(f *separationFixture) { f.admin.actor = 0 },
		"absent credential": func(f *separationFixture) { f.file.credentialLabel = 0 },
		"same actor":        func(f *separationFixture) { f.admin.actor = f.file.actor },
		"same credential":   func(f *separationFixture) { f.admin.credentialLabel = f.file.credentialLabel },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, rows := separationCase(t)
			change(&f)
			// Even agreeing observations cannot validate ambiguous fixture labels.
			for i := range rows {
				r := &rows[i]
				r.scope.run, r.scope.managementInstance, r.scope.managementGeneration = f.run, f.managementInstance, f.managementGeneration
				if r.presented.actor == 1 {
					r.presented = f.file
				} else {
					r.presented = f.admin
				}
				if r.result == authenticatedLogin {
					r.principal = r.presented.actor
				}
			}
			if f.matches(e, rows) {
				t.Fatal("accepted invalid fixture")
			}
		})
	}
}

func TestLoginGrantRecheck(t *testing.T) {
	f, e, rows := separationCase(t)
	e.roles.(*privilegeSnapshot).revision++
	if f.matches(e, rows) {
		t.Fatal("accepted previous privilege review")
	}
	f, e, rows = separationCase(t)
	e.effective = lookupHook{e.effective, func() { rows[0].session++ }}
	if f.matches(e, rows) {
		t.Fatal("accepted session substitution during lookup")
	}
	f, e, rows = separationCase(t)
	e.effective = lookupHook{e.effective, func() { slices.Reverse(rows) }}
	if !f.matches(e, rows) {
		t.Fatal("refused equivalent reordering during lookup")
	}
	if !e.lifecycle.begin(7, testTarget(e.lifecycle)) || f.matches(e, rows) {
		t.Fatal("login evidence survived withdrawal")
	}
}

func TestLoginEvidenceAfterNewReview(t *testing.T) {
	for name, change := range map[string]func(*grantEvidence){
		"membership": func(e *grantEvidence) { e.addGroup(groupRef{"other", 3003, 11}) },
		"ACL":        func(e *grantEvidence) { e.binding.acl.generation++ },
		"inventory":  func(e *grantEvidence) { e.inventory.revision++ },
		"history":    func(e *grantEvidence) { e.history.revision++ },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, rows := separationCase(t)
			change(&e)
			var ok bool
			f.grant, ok = reviewGrant(e)
			if !ok {
				t.Fatal("invalid replacement grant")
			}
			if f.matches(e, rows) {
				t.Fatal("accepted login evidence from the previous grant")
			}
			for i := range rows {
				rows[i].scope.sampleScope = f.grant.sampleScope(f.run)
			}
			if !f.matches(e, rows) {
				t.Fatal("refused refreshed login evidence")
			}
		})
	}
}
