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
	if r == nil || c.phase != restartVerified || c.binding.active ||
		e.after.acl.generation <= r.acl.generation || e.after.controls != r.controls ||
		len(e.after.objects) != len(r.objects) {
		return c.hold()
	}
	want := r.acl
	want.generation = e.after.acl.generation
	want.root, want.childDirs, want.childFiles = 0, 0, 0
	if e.after.acl != want {
		return c.hold()
	}

	// All six baseline samples have the same checked scope. Only the
	// operation, service incarnation and ACL revision may advance.
	scope := r.objects[0].scope
	scope.epoch.incarnation = c.incarnation
	scope.epoch.operation = c.operation
	scope.aclGeneration = want.generation
	denial := withdrawalObservation{
		subject: scope.subject, generation: scope.credentialGeneration, service: scope.epoch.service,
		incarnation: c.incarnation, operation: c.operation, stage: grantRemoved,
		blocked: true, sessionsClosed: true, handlesClosed: true, credentialDisabled: true,
		target: c.target, denial: c.target.expectedDenial(),
		reconnectDenied: true, loginDenied: true,
	}
	if e.denialScope != scope || e.denial != denial {
		return c.hold()
	}

	// The parent grant changes, not the existing descendants. Match by
	// object identity and consume each record exactly once, in any order.
	pending := make(map[uint64]accessSample, len(r.objects))
	for _, row := range r.objects {
		row.scope = scope
		if row.id == scope.location.root {
			row.user, row.group = 0, 0
			// The reviewed guest mask already denies every root operation.
			row.checks.grantee = row.checks.guest
		}
		pending[row.id] = row
	}
	for _, row := range e.after.objects {
		expected, ok := pending[row.id]
		if !ok || row != expected {
			return c.hold()
		}
		delete(pending, row.id)
	}
	c.phase = grantRemoved
	return true
}
