// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "strings"

// Independent synthetic expectations for two client contexts. The labels
// identify presentations within one run and never contain login secrets.
type denialClient struct{ id, session uint64 }
type denialControl struct {
	nonmember  nonmemberControl
	clients    [2]denialClient
	outsider   loginIdentity
	wrongLabel uint64
	name       string
	namespace  [32]byte
}

type denialOperation uint8

const (
	denyConnect denialOperation = iota + 1
	denyList
	denyRead
	denyWrite
)

type denialReason uint8

const (
	loginRejected denialReason = iota + 1
	accessRejected
)

type denialState struct{ namespace, content, acl [32]byte }
type denialAttempt struct {
	effective sessionIdentity
	denialOutcome
	proof permissionEvidence[denialOutcome]
}

type denialOutcome struct {
	checkpoint                   restrictedCheckpoint
	scope                        sampleScope
	client, controlSession       uint64
	presented                    loginIdentity
	login                        loginResult
	principal, session           uint64
	operation                    denialOperation
	object, generation           uint64
	name                         string
	reason                       denialReason
	countsObserved               bool
	entries, returned, committed uint64
	before, after                denialState
}

func denialFileName(name string) bool {
	return !(len(name) == 0 || len(name) > 255 || name == "." || name == ".." || strings.ContainsAny(name, ":/\\\x00"))
}

func (d denialControl) valid(c accessControl, logins [4]loginObservation) bool {
	if d.namespace == [32]byte{} || !denialFileName(d.name) ||
		d.outsider.actor == 0 || d.outsider.actor == c.login.file.actor || d.outsider.actor == c.login.admin.actor {
		return false
	}
	labels := make(map[uint64]bool)
	for _, v := range [...]uint64{c.login.file.credentialLabel, c.login.admin.credentialLabel, d.outsider.credentialLabel, d.wrongLabel} {
		if v == 0 || labels[v] {
			return false
		}
		labels[v] = true
	}
	if d.clients[0].id == d.clients[1].id || d.clients[0].session == d.clients[1].session {
		return false
	}
	for _, client := range d.clients {
		if client.id == 0 || client.session == 0 {
			return false
		}
		for _, login := range logins {
			if client.session == login.session {
				return false
			}
		}
	}
	return true
}

// Called after the grant, positive login and known-file read have matched.
// Each client must cover all three presentations and all four operations
// exactly once. A transport failure proves neither kind of refusal.
func (r *accessResults) denied(c accessControl, scope sampleScope) bool {
	d := c.denial
	if !d.valid(c, r.logins) {
		return false
	}
	expected := c.denialControls()
	admin := [2]uint64{c.sessions.refused[0][2], c.sessions.refused[1][2]}
	return expected.matches(scope, &r.denials) && expected.refusedOperations(scope, c.login.admin, admin, &r.adminDenials)
}

func (c *accessControl) denialControls() denialExpectations {
	d := c.denial
	expected := denialExpectations{nonmember: d.nonmember, clients: d.clients, outsider: d.outsider, refused: loginIdentity{c.login.file.actor, d.wrongLabel},
		controlSessions: [2]uint64{c.session, c.session}, file: exchangeFile{c.control, c.controlGeneration}, name: d.name,
		state: denialState{d.namespace, c.controlContent, c.controlACL}}
	expected.profiles = &c.sessions.sessionProfiles
	for i := range d.clients {
		expected.contexts[i] = [3]uint64{c.sessions.contexts[i][1], c.sessions.refused[i][1], c.sessions.refused[i][0]}
	}
	return expected
}

// The caller validates independent identities and session controls. During
// removal the retired presentation replaces the wrong-secret control.
type denialExpectations struct {
	nonmember         nonmemberControl
	profiles          *sessionProfiles
	contexts          [2][3]uint64 // Outsider, wrong or retired label, anonymous.
	clients           [2]denialClient
	outsider, refused loginIdentity
	controlSessions   [2]uint64
	checkpoint        restrictedCheckpoint
	step              int
	file              exchangeFile
	name              string
	state             denialState
}

func (d denialExpectations) matches(scope sampleScope, rows *[24]denialAttempt) bool {
	return d.matchesRows(scope, rows[:])
}

// A separate refusal has its own two clean login contexts. Restrict the
// shared matrix to one presentation so neither anonymous nor nonmember
// attempts can fill a missing administrator or retired credential row.
func (d denialExpectations) refusedOperations(scope sampleScope, id loginIdentity, contexts [2]uint64, rows *[8]denialAttempt) bool {
	if id.actor == 0 || id.credentialLabel == 0 || id == d.outsider {
		return false
	}
	for i := range rows {
		if rows[i].presented != id {
			return false
		}
	}
	d.refused = id
	for i, context := range contexts {
		d.contexts[i][1] = context
	}
	return d.matchesRows(scope, rows[:])
}

// Fixed array callers supply exactly four operations for each allowed
// client and identity pair. Rejecting duplicates ensures full coverage.
func (d denialExpectations) matchesRows(scope sampleScope, rows []denialAttempt) bool {
	type key struct {
		client   uint64
		identity loginIdentity
		op       denialOperation
	}
	seen := make(map[key]bool, len(rows))
	for i := range rows {
		a := &rows[i]
		index := 0
		if a.client != d.clients[0].id {
			index = 1
		}
		client := d.clients[index]
		k := key{a.client, a.presented, a.operation}
		if a.client != client.id || seen[k] || a.scope != scope || a.controlSession != d.controlSessions[index] || a.checkpoint != d.checkpoint ||
			!a.countsObserved || a.entries != 0 || a.returned != 0 || a.committed != 0 || a.before != d.state || a.after != d.state {
			return false
		}
		seen[k] = true
		var context uint64
		switch a.presented {
		case d.outsider:
			context = d.contexts[index][0]
			identity := d.nonmember.identity(scope).at(client.id, client.session, context)
			identity.checkpoint = d.step
			if a.effective != identity || a.login != authenticatedLogin || a.principal != d.outsider.actor || a.session != client.session || a.reason != accessRejected {
				return false
			}
		case loginIdentity{}, d.refused:
			context = d.contexts[index][1]
			if a.presented == (loginIdentity{}) {
				context = d.contexts[index][2]
			}
			if a.effective != (sessionIdentity{}) || a.login != authenticationRefused || a.principal != 0 || a.session != 0 || a.reason != loginRejected {
				return false
			}
		default:
			return false
		}
		switch a.operation {
		case denyConnect, denyList:
			if a.object != scope.location.root || a.generation != scope.location.rootGeneration || a.name != "" {
				return false
			}
		case denyRead, denyWrite:
			if a.object != d.file.id || a.generation != d.file.generation || a.name != d.name {
				return false
			}
		default:
			return false
		}
		if !a.proof.matches(d.profiles, index, a.presented, context, a.denialOutcome) {
			return false
		}
	}
	return true
}
