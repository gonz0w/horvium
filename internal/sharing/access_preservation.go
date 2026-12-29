// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Both the ordinary and replacement runs must match the independent
// inventory, including files outside the six permission samples.
func (r *accessResults) preserved(c *accessControl, scope sampleScope, acl rootACL, old *activityBaseline) bool {
	if r.inventory.scope != scope {
		return false
	}
	objects := r.inventory.index()
	return objects.matches(scope, c.treeDigest, acl, r.tree[:], old) && c.matchesFiles(objects, scope)
}

// Tree rows remain borrowed for the duration of recovery. The run already
// checked each checkpoint against its policy. Recheck the same scoped
// inventories without retaining the rest of the client evidence.
func (v *recoverySamples) treeCheck(digest [32]byte, scope sampleScope, outage bool) func() bool {
	trees := []preservationTree{v.results.inventory}
	if outage {
		for i := range v.continuity {
			trees = append(trees, v.continuity[i].policy.inventory)
		}
	}
	return func() bool {
		for _, tree := range trees {
			if tree.scope != scope || digest == [32]byte{} || tree.index().digest() != digest {
				return false
			}
		}
		return true
	}
}
