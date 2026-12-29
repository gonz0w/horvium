// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Credential withdrawal precedes any root ACL change. The old grant's
// filesystem rights remain intact even once SMB authentication is denied.
type withdrawalFilesystem struct {
	stage      credentialPhase
	tree       preservationTree
	acl        rootACL
	evaluation aclEvaluation
	objects    [6]accessSample
}

func (v *withdrawalFilesystem) matches(scope sampleScope, stage credentialPhase, g grantReview, intent permissionIntent, digest [32]byte, original [6]accessSample, old *activityBaseline) bool {
	if v.stage != stage || v.acl != g.binding.acl ||
		!v.evaluation.matches(intent, scope.userGroupsGeneration, v.acl, scope.epoch) {
		return false
	}
	g.epoch = scope.epoch
	fixture := inheritanceFixture{grant: g, run: scope.run, root: scope.location.root}
	for i := range original {
		original[i].scope = scope
	}
	return fixture.matchesTree(v.objects[:]) && sameInventoryRows(original[:], v.objects[:]) &&
		v.tree.matches(scope, digest, removalReview{acl: v.acl, objects: v.objects}, old)
}
