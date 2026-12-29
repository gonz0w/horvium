// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Compare supplied observations without applying reconciliation policy.
// Per-grant failures warn the caller. Failed catalog admission or changed
// authority withholds all reports, including any earlier successful rows.
func (o *operationOwner) auditAccess(c startupCatalog, sources []installationSource) liveResult {
	return o.inspectEvidence(c, sources, true)
}

func (s restoreSnapshot) auditOne(i int, checks *recoveryChecks) (recoveryReport, bool) {
	op, p := s.ops[i], s.recovery[i]
	j := op.local.journal
	r := j.history()
	r.pendingReview = op.pending != nil && op.pending.session == p.session
	switch r.phase {
	case "initial", "reserved", "intent":
		return r, true
	case "removed":
		return op.checkRemoved(r, p, checks)
	case "complete", "rotated":
		if op.local.owner == nil || op.local.unresolved.operation != 0 {
			return recoveryReport{}, false
		}
	default:
		return recoveryReport{}, false
	}
	var contents treeContents
	var pins recoveryGrant
	r.finding, r.stage, contents = j.compareGrant(&pins, checks)
	if r.finding == permissionUnknown {
		r.failure.Check = failedGrant
	} else if contents == populatedTree {
		valid := true
		r.failure = op.checkAccess(&r, pins, checks, func() bool {
			valid = valid && s.current(i)
			return valid
		})
		if !valid {
			return recoveryReport{}, false
		}
	}
	if r.failure.Check != "" {
		r.finding, r.stage = permissionUnknown, 0
		r.blocked, r.possibleExposure = true, true
	}
	return r, true
}
