// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "strings"

// The fixture owner supplies the target and session independently of the
// observed results. The restricted file is outside the ordinary six rows.
type stricterFixture struct {
	tree inheritanceFixture
	accessControl
}

type accessControl struct {
	treeDigest [32]byte
	targetName string
	sessions   sessionControls
	nested     [2]nestedControl
	contention contentionControl
	isolation  isolationControl
	exchange   exchangeControl
	denial     denialControl
	login      loginContext

	controlGeneration, targetGeneration                  uint64
	session, control, target, controlSize                uint64
	controlACL, controlContent, targetACL, targetContent [32]byte
}

type fileResult uint8

const (
	readSucceeded fileResult = iota + 1
	filesystemDenied
)

type fileAttempt struct {
	name                        string
	scope                       sampleScope
	session, object, generation uint64
	authenticated, shareAllowed bool
	operation                   rights
	result                      fileResult
	transferred                 uint64
	digest, acl                 [32]byte
}

type restrictedFile struct {
	sample accessSample
	acl    [32]byte
}

func (f stricterFixture) matches(current grantEvidence, rows []accessSample, before, after restrictedFile, attempts []fileAttempt, logins []loginObservation) bool {
	return f.failure(current, rows, before, after, attempts, logins) == ""
}

func (f stricterFixture) failure(current grantEvidence, rows []accessSample, before, after restrictedFile, attempts []fileAttempt, logins []loginObservation) failedCheck {
	if !f.login.valid() || f.session == 0 || len(logins) != 4 {
		return failedLogin
	}
	if f.controlSize == 0 || f.target == 0 || f.targetGeneration == 0 ||
		f.controlACL == [32]byte{} || f.targetACL == [32]byte{} || f.targetACL == f.controlACL ||
		f.targetContent == [32]byte{} || f.controlContent == [32]byte{} || before != after ||
		len(attempts) != 4 {
		return failedRestricted
	}
	baseline := [4]fileAttempt(attempts)
	loginBaseline := [4]loginObservation(logins)
	if !f.tree.matches(current, rows) {
		return failedInheritance
	}

	separation := separationFixture{loginContext: f.login, grant: f.tree.grant, run: f.tree.run}
	if separation.fileSession(loginBaseline, logins) != f.session {
		return failedLogin
	}

	var control accessSample
	for _, row := range rows {
		if row.id == f.target {
			return failedRestricted
		}
		if row.id == f.control {
			control = row
		}
	}
	if control.kind != fileSample || control.generation != f.controlGeneration || control.content != f.controlContent {
		return failedRestricted
	}

	// Derive the restricted sibling from the verified control. Preserve
	// parent, owner, scope and completeness. The guest mask denies every
	// applicable operation, including execution and changes to the ACL.
	sibling := control
	sibling.id, sibling.generation, sibling.content = f.target, f.targetGeneration, f.targetContent
	sibling.user, sibling.group, sibling.inherited = 0, 0, 0
	sibling.checks.group = sibling.checks.guest
	sibling.checks.grantee = control.checks.guest
	if before.sample != sibling || before.acl != f.targetACL {
		return failedRestricted
	}
	// Both observations must match the same control and exact denial set.
	// The successful read stays first, but the three denials may reorder.
	if !f.matchesAttempts(control.scope, f.session, baseline[:]) || !f.matchesAttempts(control.scope, f.session, attempts) {
		return failedRestricted
	}
	return ""
}

// A successful read precedes three distinct denials. Failed authentication,
// share refusal, transport errors and missing results cannot count as denials.
func (f *accessControl) matchesAttempts(scope sampleScope, session uint64, attempts []fileAttempt) bool {
	if !denialFileName(f.targetName) || !denialFileName(f.denial.name) || strings.EqualFold(f.targetName, f.denial.name) {
		return false
	}
	control := fileAttempt{
		name:  f.denial.name,
		scope: scope, session: session, authenticated: true, shareAllowed: true,
		object: f.control, generation: f.controlGeneration, acl: f.controlACL, operation: readFile, result: readSucceeded,
		transferred: f.controlSize, digest: f.controlContent,
	}
	if len(attempts) != 4 || attempts[0] != control {
		return false
	}
	denied := fileAttempt{
		name:  f.targetName,
		scope: scope, session: session, authenticated: true, shareAllowed: true,
		object: f.target, generation: f.targetGeneration, acl: f.targetACL, result: filesystemDenied,
	}
	remaining := readFile | writeFile | truncateFile
	for _, a := range attempts[1:] {
		switch a.operation {
		case readFile, writeFile, truncateFile:
			denied.operation = a.operation
		default:
			return false
		}
		if a != denied || remaining&a.operation == 0 {
			return false
		}
		remaining &^= a.operation
	}
	return remaining == 0
}
