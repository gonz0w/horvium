// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Compare prospective inheritance independently of the rights observed
// on existing objects. Both established and new sessions exercise the
// forbidden operations at every checkpoint.
type continuityPermissions struct {
	inventory   preservationTree
	target      targetProof
	scope       sampleScope
	checkpoint  restrictedCheckpoint
	evaluation  aclEvaluation
	tree        [6]accessSample
	restricted  restrictedFile
	held, fresh [64]isolationAttempt
}

func (p *continuityPermissions) matches(r *accessResults, c *accessControl, d *continuityControl, i int, scope sampleScope, step restrictedCheckpoint, acl rootACL) bool {
	if p == nil || p.scope != scope || p.checkpoint != step {
		return false
	}
	// Check scope before hashing supplied paths and names as inventory keys.
	for j := range p.tree {
		if r.tree[j].scope != scope || p.tree[j].scope != scope {
			return false
		}
	}
	intent := permissionIntent{scope.subject, scope.group, enrollment{scope.poolGUID, scope.filesystemGUID, scope.use.revision}}
	// The ordinary access comparison separately validates the entire tree
	// and both samples of the restricted sibling before reporting success.
	return p.inventory.scope == scope && p.inventory.index().digest() == c.treeDigest && c.treeDigest != [32]byte{} && p.target.matches(scope, activeCredential, step) &&
		p.evaluation.matches(intent, scope.userGroupsGeneration, acl, scope.epoch) &&
		sameInventoryRows(r.tree[:], p.tree[:]) && p.restricted == r.before &&
		r.isolationMatches(c, scope, step, d.heldSessions, d.heldContexts, &p.held) &&
		r.isolationMatches(c, scope, step, d.sessions[i], d.contexts[i], &p.fresh)
}
