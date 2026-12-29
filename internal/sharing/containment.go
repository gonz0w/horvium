// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// The owner supplies independent nonsecret expectations and a complete
// inventory at isolation. The journal identifies the affected grant,
// not the current rights or the cause of suspension.
type containmentControls struct {
	treeDigest           [32]byte
	profiles             sessionProfiles
	contexts             [4]containmentContexts // Grantee, outsider, anonymous, optional successor.
	key                  recoveryKey
	run                  uint64
	target               withdrawalTarget
	original             withdrawalActivity
	clients              [2]uint64
	grantee, outsider    loginIdentity
	name                 string
	state                denialState
	service, incarnation uint64
	unrelated            [32]byte
}

// A refusal at the isolation boundary requires independent corroboration.
// An unreachable client or a failed login alone cannot establish it.
type containmentAttempt struct {
	containmentRequest
	proof                                 containmentEvidence
	blocked, corroborated, countsObserved bool
	entries, returned, committed          uint64
	before, after                         denialState
}

type containmentSamples struct {
	target   targetProof
	tree     preservationTree
	key      recoveryKey
	run      uint64
	activity withdrawalActivity
	services [2]serviceCheck
	attempts [48]containmentAttempt
}

// Suspended grants retain the established credential and ACL. Interrupted
// changes supply their own comparison against candidate states instead.
type suspendedControls struct {
	permissions removalReview
	containmentControls
	members   membershipInventory
	mappings  smbInventory
	nonmember nonmemberControl
}

type suspendedSamples struct {
	containmentSamples
	identity continuityIdentity
	removalSnapshot
	evaluation aclEvaluation
}

type containmentSource interface {
	containmentControls(recoveryKey) (suspendedControls, bool)
	containmentSamples(recoveryKey, uint64) (suspendedSamples, bool)
}

func (c *containmentControls) baseline(g grantReview, rotating bool) *activityBaseline {
	t := c.target
	if c.treeDigest == [32]byte{} || t.scope != g.sampleScope(c.run) || t.binding != g.binding.secretBinding ||
		!t.writable || !t.reconnectPending || t.file == 0 || t.fileGeneration == 0 || t.content == [32]byte{} ||
		!denialFileName(c.name) || c.state.content != t.content || c.state.namespace == [32]byte{} || c.state.acl == [32]byte{} {
		return nil
	}
	if !c.validEndpoints(rotating) ||
		c.grantee.actor == 0 || c.outsider.actor == 0 || c.grantee.actor == c.outsider.actor ||
		c.grantee.credentialLabel == 0 || c.outsider.credentialLabel == 0 || c.grantee.credentialLabel == c.outsider.credentialLabel ||
		c.service == 0 || c.service == g.epoch.service || c.incarnation == 0 || c.unrelated == [32]byte{} {
		return nil
	}
	old := c.original.baseline(t, nil)
	if !old.matches(c.original, isolated, t.scope) {
		return nil
	}
	return old
}

func (v *containmentSamples) preserved(c *containmentControls, old *activityBaseline, acl rootACL, samples []accessSample) bool {
	tree := v.tree
	if tree.scope != c.target.scope {
		return false
	}
	objects := tree.index()
	if !objects.matches(tree.scope, c.treeDigest, acl, samples, old) {
		return false
	}
	file := objects[c.target.file]
	if file.name != c.name || file.acl != c.state.acl || !objects.uniquePath(file) {
		return false
	}
	return true
}

func (v *containmentSamples) matches(c *containmentControls, old *activityBaseline, acl rootACL, samples []accessSample) bool {
	t := c.target
	if v.key != c.key || v.run != c.run || !v.target.matches(t.scope, denialVerified, restrictedCheckpoint{}) ||
		!old.matches(v.activity, denialVerified, t.scope) || !v.preserved(c, old, acl, samples) {
		return false
	}
	for i, id := range c.clients {
		if v.services[i] != (serviceCheck{t.scope, id, c.service, c.incarnation, c.unrelated, true}) {
			return false
		}
	}
	return c.refusals(v.attempts[:], []loginIdentity{c.grantee, c.outsider, {}}, c.contexts[:3])
}

// The caller supplies distinct identities. Each must have exactly one
// refusal per client, address family and operation.
func (c *containmentControls) refusals(rows []containmentAttempt, identities []loginIdentity, contexts []containmentContexts) bool {
	if len(contexts) != len(identities) || len(rows) != 2*2*4*len(identities) {
		return false
	}
	t := c.target
	type attemptKey struct {
		client   uint64
		family   uint8
		identity loginIdentity
		op       denialOperation
	}
	seen := make(map[attemptKey]bool, len(rows))
	for i := range rows {
		a := &rows[i]
		presentation := slices.Index(identities, a.presented)
		k := attemptKey{a.client, a.family, a.presented, a.operation}
		if seen[k] || a.scope != t.scope || (a.client != c.clients[0] && a.client != c.clients[1]) ||
			(a.family != 4 && a.family != 6) || presentation < 0 ||
			!a.blocked || !a.corroborated || !a.countsObserved || a.entries != 0 || a.returned != 0 || a.committed != 0 ||
			a.before != c.state || a.after != c.state {
			return false
		}
		seen[k] = true
		switch a.operation {
		case denyConnect, denyList:
			if a.object != t.scope.location.root || a.generation != t.scope.location.rootGeneration || a.name != "" {
				return false
			}
		case denyRead, denyWrite:
			if a.object != t.file || a.generation != t.fileGeneration || a.name != c.name {
				return false
			}
		default:
			return false
		}
		if !a.confirmed(c, &contexts[presentation]) {
			return false
		}
	}
	return true
}

// Separate from routine reconciliation. This consumes supplied evidence
// without probing, publishing or removing the exposure warning. The owner
// must independently prevent replay across process loss.
func (o *localOperator) inspectContainment() (recoveryReport, bool) {
	if !o.mu.TryLock() {
		return recoveryReport{}, false
	}
	defer o.mu.Unlock()
	if !o.containmentEligible() {
		return recoveryReport{}, false
	}
	return o.recoverOne(o.inspectContainmentLocked)
}

func (o *localOperator) containmentEligible() bool {
	phase := o.local.journal.current.Phase
	return phase == "suspended" || phase == "rotating" || phase == "removing"
}

func (o *localOperator) inspectContainmentLocked(permit recoveryPermit, checks *recoveryChecks) (recoveryReport, bool) {
	j := o.local.journal
	if permit == (recoveryPermit{}) {
		return recoveryReport{}, false
	}
	if o.reopenRequired || !j.currentHead() {
		return o.requireReopen(), true
	}
	report := j.history()
	if report.phase != "suspended" {
		return o.inspectInterrupted(report, permit, checks)
	}
	src, ok := o.guard.operatorBackend.(containmentSource)
	if !ok {
		return report, true
	}
	key := recoveryKey{j.current.Installation, report.operation, j.head, report.selection}
	c, ok := src.containmentControls(key)
	// Capture the borrowed inventory before any further owner callback.
	g := j.establishedBinding()
	var pins identityPins
	var old *activityBaseline
	if ok && c.key == key && c.run > report.failure.Run && c.run > o.lastAccessRun {
		o.lastAccessRun = c.run
		if c.permissions.originalPermissions(g, c.run) && pins.pin(g, c.members, c.mappings) && c.nonmember.matches(g.sampleScope(c.run), &pins.members, pins.active) {
			old = c.baseline(g, false)
		}
	}
	if o.recoveryPermit() != permit {
		return recoveryReport{}, false
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if old == nil || !pins.sameControls(c.members, c.mappings) {
		return report, true
	}
	v, ok := src.containmentSamples(key, c.run)
	// Compare borrowed rows before any provider can change them, then
	// again after authority, head and catalog callbacks.
	scope := g.sampleScope(c.run)
	unchanged := captureIdentifiers(v.identity.ids, v.identity.visitorIDs)
	mappings := v.identity.mappings.captureRecovery()
	valid := func() bool {
		return pins.sameControls(c.members, c.mappings) && mappings.sameRows() &&
			c.permissions.matchesPermissions(scope, v.removalSnapshot, false) &&
			v.evaluation.matches(j.review.plan.intent, scope.userGroupsGeneration, v.acl, scope.epoch) &&
			v.identity.matches(&pins, g, c.nonmember, scope, restrictedCheckpoint{}) && unchanged() &&
			v.matches(&c.containmentControls, old, v.acl, v.objects)
	}
	initial := ok && valid()
	if o.recoveryPermit() != permit {
		return recoveryReport{}, false
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if initial && valid() {
		checks.retain(valid)
		report.containmentRun = c.run
	}
	return report, true
}
