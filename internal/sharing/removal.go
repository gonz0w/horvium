// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Supplied fingerprints cover names, locations, child ACLs and independent
// unrelated identity and service controls. Zero denotes missing evidence.
type removalControls struct {
	namespace, childACLs, unrelated [32]byte
}

type removalSnapshot struct {
	acl      rootACL
	objects  []accessSample
	controls removalControls
}

type removalEvidence struct {
	after       removalSnapshot
	denial      withdrawalObservation
	denialScope sampleScope
}

// Only the synthetic fixture is modeled. Preserve a value copy rather than
// retaining a producer-owned slice across the withdrawal and restart.
type removalReview struct {
	acl      rootACL
	objects  [6]accessSample
	controls removalControls
}

func (c *credentialLifecycle) beginRemoval(operation uint64, f inheritanceFixture, current grantEvidence, before removalSnapshot, target withdrawalTarget) bool {
	if c == nil {
		return false
	}
	if current.lifecycle != c || !f.matches(current, before.objects) || before.acl != f.grant.binding.acl ||
		before.controls.namespace == [32]byte{} || before.controls.childACLs == [32]byte{} ||
		before.controls.unrelated == [32]byte{} {
		return c.hold()
	}
	matched := false
	for _, row := range before.objects {
		if row.id == target.file && row.kind == fileSample && row.content == target.content &&
			row.generation == target.fileGeneration && row.scope == target.scope {
			matched = true
		}
		if (row.kind == fileSample) != (row.content != [32]byte{}) {
			return c.hold()
		}
	}
	if !matched {
		return c.hold()
	}
	if !c.begin(operation, target) {
		return false
	}
	c.removal = &removalReview{acl: before.acl, controls: before.controls}
	copy(c.removal.objects[:], before.objects)
	return true
}

// The withdrawal evidence already established denial across restart. Demand
// a distinct denial bound to the successor ACL before accepting removal.
func (c *credentialLifecycle) finishRemoval(e removalEvidence) bool {
	if c == nil {
		return false
	}
	r := c.removal
	if r == nil || c.phase != restartVerified || c.binding.active {
		return c.hold()
	}

	// All six baseline samples have the same checked scope. Only the
	// operation, service incarnation and ACL revision may advance.
	scope := r.objects[0].scope
	scope.epoch.incarnation = c.incarnation
	scope.epoch.operation = c.operation
	scope.aclGeneration = e.after.acl.generation
	denial := withdrawalObservation{
		subject: scope.subject, generation: scope.credentialGeneration, service: scope.epoch.service,
		incarnation: c.incarnation, operation: c.operation, stage: grantRemoved,
		blocked: true, sessionsClosed: true, handlesClosed: true, credentialDisabled: true,
		target: c.target, denial: c.target.expectedDenial(),
		reconnectDenied: true, loginDenied: true,
	}
	if e.denialScope != scope || e.denial != denial || !r.matchesWithdrawal(scope, e.after) {
		return c.hold()
	}

	c.phase = grantRemoved
	return true
}

// Removal and later recovery require the same transition, each at its
// independently established scope and run.
func (r removalReview) matchesWithdrawal(scope sampleScope, after removalSnapshot) bool {
	return r.matchesPermissions(scope, after, true)
}

// Check the original independently supplied rights before accepting a
// fresh observation. A hold uses the prior grant at the inspection run.
func (r *removalReview) originalPermissions(g grantReview, run uint64) bool {
	c := r.controls
	fixture := inheritanceFixture{grant: g, run: run, root: g.binding.acl.location.root}
	return r.acl == g.binding.acl && c.namespace != [32]byte{} && c.childACLs != [32]byte{} &&
		c.unrelated != [32]byte{} && fixture.matchesTree(r.objects[:])
}

func (r *removalReview) matchesPermissions(scope sampleScope, after removalSnapshot, withdrawn bool) bool {
	want := r.acl
	if after.controls != r.controls || len(after.objects) != len(r.objects) {
		return false
	}
	if withdrawn {
		if scope.aclGeneration <= want.generation {
			return false
		}
		want.generation = scope.aclGeneration
		want.root, want.childDirs, want.childFiles = 0, 0, 0
	}
	if scope.aclGeneration != want.generation || after.acl != want {
		return false
	}
	// Only withdrawal changes the root grant. Match by
	// object identity and consume each record exactly once, in any order.
	pending := make(map[uint64]accessSample, len(r.objects))
	for _, row := range r.objects {
		row.scope = scope
		if withdrawn && row.id == scope.location.root {
			row.user, row.group = 0, 0
			// The reviewed guest mask already denies every root operation.
			row.checks.group = row.checks.guest
			row.checks.grantee = row.checks.guest
		}
		pending[row.id] = row
	}
	for _, row := range after.objects {
		expected, ok := pending[row.id]
		if !ok || row != expected {
			return false
		}
		delete(pending, row.id)
	}
	return true
}
