// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Supplied nonsecret identifiers. Each client authenticates the outsider
// in a new session at each checkpoint. The file is the reviewed handle's
// exact entry in the independently pinned preservation inventory.
type removalAccessControl struct {
	nonmember            nonmemberControl
	profiles             sessionProfiles
	contexts             [3]removalContexts
	retired, outsider    loginIdentity
	clients              [2]uint64
	sessions             [3][2]uint64
	service, incarnation uint64
	file                 preservedObject
}

type serviceCheck struct {
	scope                        sampleScope
	client, service, incarnation uint64
	digest                       [32]byte
	healthy                      bool
}

type removalDirectory struct {
	run           uint64
	stage         credentialPhase
	records       publicRecords
	retiredUser   directoryEvidence
	nonmemberUser directoryEvidence
}

type removalAccessSample struct {
	directory      removalDirectory
	nonmemberRoles roleInventory
	logins         [2]removalLogin
	stage          credentialPhase
	binding        credential
	continuity     [2]serviceCheck
	attempts       [24]denialAttempt
}

func (c *removalAccessControl) valid(t withdrawalTarget, tree preservationTree) bool {
	if !c.validLogins(nil) || c.retired.actor == 0 || c.outsider.actor == 0 || c.retired.actor == c.outsider.actor ||
		c.retired.credentialLabel == 0 || c.outsider.credentialLabel == 0 || c.retired.credentialLabel == c.outsider.credentialLabel ||
		c.clients[0] == 0 || c.clients[1] == 0 || c.clients[0] == c.clients[1] ||
		c.service == 0 || c.service == t.scope.epoch.service || c.incarnation == 0 ||
		!denialFileName(c.file.name) || c.file.kind != fileSample || c.file.id != t.file || c.file.generation != t.fileGeneration ||
		c.file.content != t.content || !slices.Contains(tree.rows, c.file) {
		return false
	}
	used := map[uint64]bool{0: true, t.session: true, t.reconnectSession: true}
	for _, pair := range c.sessions {
		for _, id := range pair {
			if used[id] {
				return false
			}
			used[id] = true
		}
	}
	return true
}

// Called after the withdrawal trace has verified the old service, restart
// and session inventory. The final ACL scope is checked by finishRemoval.
// No positive session for the retired credential is permitted.
func (v *removalResults) accessVerified(r *removalRequest, old *activityBaseline) bool {
	c := &r.access
	disabled := r.target.binding
	disabled.active = false
	scopes := [3]sampleScope{v.activity[3].scope, v.activity[4].scope, v.scope}
	for i, stage := range [...]credentialPhase{denialVerified, restartVerified, grantRemoved} {
		if !v.access[i].matches(stage, disabled, scopes[i], r, c.sessions[i], c.contexts[i], old) {
			return false
		}
	}
	return true
}

func (a *removalAccessSample) matches(stage credentialPhase, disabled credential, scope sampleScope, r *removalRequest, sessions [2]uint64, contexts removalContexts, old *activityBaseline) bool {
	c := &r.access
	state := denialState{r.baseline.controls.namespace, c.file.content, c.file.acl}
	if a.stage != stage || a.binding != disabled || !c.nonmember.unprivileged(scope, a.nonmemberRoles) ||
		a.directory.run != scope.run || a.directory.stage != stage ||
		!a.directory.retiredUser.matches(scope, a.directory.records, scope.subject, scope.credentialGeneration, scope.groupDigest, true) ||
		!a.directory.nonmemberUser.nonmember(scope, a.directory.records, c.nonmember) {
		return false
	}
	var clients [2]denialClient
	for j, id := range c.clients {
		session := sessions[j]
		if _, reused := old.sessions[session]; reused {
			return false
		}
		clients[j] = denialClient{id, session}
		want := serviceCheck{scope, id, c.service, c.incarnation, r.baseline.controls.unrelated, true}
		if a.continuity[j] != want || !a.logins[j].matches(c, scope, j, session, contexts[j]) {
			return false
		}
	}
	expected := denialExpectations{nonmember: c.nonmember, profiles: &c.profiles, contexts: contexts, clients: clients, outsider: c.outsider, refused: c.retired,
		file: exchangeFile{c.file.id, c.file.generation}, name: c.file.name, state: state}
	if !expected.matches(scope, &a.attempts) {
		return false
	}
	return true
}
