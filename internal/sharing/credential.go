// SPDX-License-Identifier: BSD-3-Clause
package sharing

// A single owner serializes this private model. The initial binding and
// monotonic operation and incarnation numbers are trusted synthetic inputs.
// No secret, host action, persistence or recovery authority lives here.
type credentialLifecycle struct {
	target                          withdrawalTarget
	removal                         *removalReview
	binding                         credential
	service, incarnation, operation uint64
	phase                           credentialPhase
}

type credentialPhase uint8

const (
	activeCredential credentialPhase = iota + 1
	withdrawing
	isolated
	drained
	retired
	denialVerified
	restartVerified
	grantRemoved
	reconcile
)

// Original session and file identifiers remain fixed across the restart.
// The binding contains metadata only, never a credential value.
type withdrawalTarget struct {
	binding                                 credential
	scope                                   sampleScope
	fileGeneration                          uint64
	session, handle, reconnectSession, file uint64
	writable, reconnectPending              bool
	content                                 [32]byte
}

type withdrawalDenial struct {
	uncachedReadDenied, writeDenied, countsObserved bool
	returnedBytes, committedBytes                   uint64
	content                                         [32]byte
}

// Rotation has no removal tree. Check the owner's binding and require
// complete coordinates here. Removal also compares the entire sample scope.
func (t withdrawalTarget) hasScope(c *credentialLifecycle) bool {
	s := t.scope
	return s.use.stage == established && s.use.revision != 0 &&
		s.epoch == c.epoch() && s.subject == c.binding.subject &&
		s.credentialGeneration == c.binding.generation && s.userGroupsGeneration != 0 &&
		s.history.revision != 0 && s.groupDigest != [32]byte{} && s.inventoryRevision != 0 && s.inventoryDigest != [32]byte{} &&
		s.sourceRevision != 0 && s.privilegeRevision != 0 && s.aclGeneration != 0 &&
		s.group.generation != 0 && localID(s.group.gid) && len(s.group.name) <= maxNameBytes && resolvedName(s.group.name) &&
		s.run != 0 && s.poolGUID != 0 && s.filesystemGUID != 0 && s.location.valid() && s.profile.valid() &&
		s.location.root != t.file && t.fileGeneration != 0
}

func (t withdrawalTarget) expectedDenial() withdrawalDenial {
	return withdrawalDenial{
		uncachedReadDenied: true, writeDenied: true, countsObserved: true, content: t.content,
	}
}

// Every observation is for the old binding. A missing observation is not
// a denial. Service-side collection and actual containment belong to #151.
type withdrawalObservation struct {
	target                                                     withdrawalTarget
	denial                                                     withdrawalDenial
	subject                                                    account
	generation, service, incarnation, operation                uint64
	stage                                                      credentialPhase
	blocked, sessionsClosed, handlesClosed, credentialDisabled bool
	reconnectDenied, loginDenied                               bool
}

// The grant profile independently validates the subject and credential.
// Capture the service and operation in the review, never the live pointer.
type serviceEpoch struct {
	service, incarnation, operation uint64
}

func (c *credentialLifecycle) epoch() serviceEpoch {
	return serviceEpoch{c.service, c.incarnation, c.operation}
}

func (c *credentialLifecycle) eligible(binding credential) bool {
	return c != nil && c.phase == activeCredential && c.removal == nil && c.binding == binding &&
		binding.active && binding.smbOnly && binding.generation != 0 &&
		c.service != 0 && c.incarnation != 0
}

// Only retain this check while the grant must remain active. Withdrawal
// deliberately changes the live credential and uses its own stage checks.
func (g grantReview) activeCheck(live *credentialLifecycle) func() bool {
	binding, epoch := g.binding.secretBinding, g.epoch
	return func() bool { return live.eligible(binding) && live.epoch() == epoch }
}

// An ambiguous or repeated operation cannot restore an earlier grant.
// This model deliberately has no automatic exit from reconciliation.
func (c *credentialLifecycle) hold() bool {
	c.phase = reconcile
	return false
}

func (c *credentialLifecycle) begin(operation uint64, target withdrawalTarget) bool {
	if !c.eligible(c.binding) || operation <= c.operation ||
		target.binding != c.binding || !target.hasScope(c) ||
		!target.writable || !target.reconnectPending || target.handle == 0 ||
		target.session == 0 || target.reconnectSession == 0 || target.session == target.reconnectSession ||
		target.file == 0 || target.content == [32]byte{} {
		return c.hold()
	}
	c.target = target
	c.operation = operation
	c.phase = withdrawing
	return true
}

func (c *credentialLifecycle) observe(o withdrawalObservation) bool {
	if c.phase < withdrawing || c.phase >= restartVerified || o.stage != c.phase+1 ||
		o.target != c.target || o.subject != c.binding.subject || o.generation != c.binding.generation ||
		o.service != c.service || o.operation != c.operation || !o.blocked {
		return c.hold()
	}
	// Each step attests to the entire prefix. Early or partial claims
	// cannot substitute for a later observation.
	closed := o.stage >= drained
	denied := o.stage >= denialVerified
	var want withdrawalDenial
	if denied {
		want = c.target.expectedDenial()
	}
	if o.sessionsClosed != closed || o.handlesClosed != closed ||
		o.credentialDisabled != (o.stage >= retired) ||
		o.denial != want || o.reconnectDenied != denied || o.loginDenied != denied {
		return c.hold()
	}
	if o.stage == restartVerified {
		if o.incarnation <= c.incarnation {
			return c.hold()
		}
		c.incarnation = o.incarnation
	} else if o.incarnation != c.incarnation {
		return c.hold()
	}
	if o.stage == retired {
		c.binding.active = false
	}
	c.phase = o.stage
	return true
}

// A successful replacement permits a new review only. It cannot update
// the prior review or authorize publication.
func (c *credentialLifecycle) replace(next credential) bool {
	if c.removal != nil || c.phase != restartVerified || c.binding.active || next.subject != c.binding.subject ||
		!next.active || !next.smbOnly || next.generation <= c.binding.generation {
		return c.hold()
	}
	c.target = withdrawalTarget{}
	c.binding = next
	c.phase = activeCredential
	return true
}
