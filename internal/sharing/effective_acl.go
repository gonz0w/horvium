// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Supplied with the client observations for this access run.
type accessPermissions struct {
	scope      sampleScope
	evaluation aclEvaluation
}

func (e *aclEvaluation) matchesScope(scope sampleScope, acl rootACL) bool {
	intent := permissionIntent{scope.subject, scope.group, enrollment{scope.poolGUID, scope.filesystemGUID, scope.use.revision}}
	return e.matches(intent, scope.userGroupsGeneration, acl, scope.epoch)
}

type aclObject uint8

const (
	aclRoot aclObject = iota + 1
	aclDirectory
	aclFile
)

type aclPrincipal uint8

const (
	aclUser aclPrincipal = iota + 1 // Includes any effective creator or owner rights.
	aclGroup
	aclGuest
	aclOther // Covers every other non-recovery identity.
)

type aclVerdict uint8

const (
	aclDenied aclVerdict = iota + 1
	aclAllowed
)

type aclDecision struct {
	object aclObject
	who    aclPrincipal
	op     rights
	result aclVerdict
}

// The source must refuse surplus or incomplete input before constructing
// this value. Directory and file rows describe prospective inheritance,
// not the rights of existing descendants after a root change.
type aclEvaluation struct {
	assignment             permissionIntent
	membership, generation uint64
	profile                aclProfile
	location               aclLocation
	epoch                  serviceEpoch
	complete               bool
	rows                   [4 * (10 + 9 + 8)]aclDecision
}

func (object aclObject) operations() rights {
	const control = editACL | transferOwnership | delegateAccess
	switch object {
	case aclRoot:
		return dirRights | control | removeRoot
	case aclDirectory:
		return dirRights | control
	case aclFile:
		return fileRights | control | executeFile
	}
	return 0
}

// Rebuild each principal's effective rights independently of the summary.
// Every decision is explicit, including denials on an ungranted root.
func (e *aclEvaluation) matches(i permissionIntent, revision uint64, a rootACL, epoch serviceEpoch) bool {
	if !e.complete || e.assignment != i || revision == 0 || e.membership != revision || e.epoch != epoch ||
		e.profile != a.profile || e.location != a.location || e.generation != a.generation || a.generation == 0 ||
		a.poolGUID != i.target.poolGUID || a.filesystemGUID != i.target.filesystemGUID || a.groupGID != i.group.gid || a.other != 0 {
		return false
	}

	// The only supported states are a complete grant and complete denial.
	if got := a.groupRights(); got != (groupRights{}) && got != (groupRights{dirRights, dirRights, fileRights}) {
		return false
	}

	var matrix [aclFile + 1][aclOther + 1]decisions
	for _, row := range e.rows {
		if row.who < aclUser || row.who > aclOther || row.op == 0 || row.op&(row.op-1) != 0 || row.object.operations()&row.op == 0 {
			return false
		}
		d := &matrix[row.object][row.who]
		if (d.allowed|d.denied)&row.op != 0 {
			return false
		}
		switch row.result {
		case aclAllowed:
			d.allowed |= row.op
		case aclDenied:
			d.denied |= row.op
		default:
			return false
		}
	}
	expected := [...]rights{aclRoot: a.root, aclDirectory: a.childDirs, aclFile: a.childFiles}
	for object := aclRoot; object <= aclFile; object++ {
		for who := aclUser; who <= aclOther; who++ {
			var want rights
			if who == aclUser || who == aclGroup {
				want = expected[object]
			}
			if matrix[object][who] != (decisions{allowed: want, denied: object.operations() &^ want}) {
				return false
			}
		}
	}
	return true
}
