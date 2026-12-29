// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The reviewed digest covers the entire populated tree. Cross-check the
// separately supplied files and reserve temporary IDs before withdrawal.
func (r *rotationRequest) preservesTree(tree preservationTree, acl rootACL, old *activityBaseline) bool {
	if tree.scope != r.target.scope || r.treeDigest == [32]byte{} {
		return false
	}
	objects := tree.index()
	if objects.digest() != r.treeDigest {
		return false
	}
	root := objects[tree.scope.location.root]
	held := objects[r.target.file]
	if root.uid != acl.ownerUID || root.gid != acl.groupGID || held.kind != fileSample ||
		held.generation != r.target.fileGeneration || held.content != r.target.content {
		return false
	}
	c := &r.control
	file, sibling := objects[c.control], objects[c.target]
	if file.kind != fileSample || file.name != c.denial.name || file.generation != c.controlGeneration ||
		file.acl != c.controlACL || file.content != c.controlContent || file.uid != tree.scope.subject.uid ||
		sibling.kind != fileSample || sibling.id == file.id || sibling.parent != file.parent ||
		sibling.uid != file.uid || sibling.generation != c.targetGeneration ||
		sibling.acl != c.targetACL || sibling.content != c.targetContent || sibling.acl == file.acl {
		return false
	}
	ids := c.temporaryIDs()
	if len(ids) != len(c.exchange.files)+3*len(c.nested)+len(c.contention.trials) {
		return false
	}
	for id := range ids {
		if id == 0 || objects[id].id != 0 {
			return false
		}
	}
	return old == nil || objects.matchesHandles(old)
}

func (v *cutoverProof) preservedTree(r *rotationRequest, g grantReview, old *activityBaseline) bool {
	return v.tree.matches(g.sampleScope(r.run), r.treeDigest, removalReview{acl: g.binding.acl, objects: v.access.tree}, old)
}
