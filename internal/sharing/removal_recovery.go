// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The owner independently retains the reviewed request and original
// isolation inventory. The journal alone cannot reconstruct either.
// Fresh runs and sessions across reopen require trusted acquisition.
type removedControls struct {
	management managementControl
	contexts   removalContexts
	key        recoveryKey
	run        uint64
	request    removalRequest
	original   withdrawalActivity
	sessions   [2]uint64
	members    membershipInventory
	mappings   smbInventory
}

type removedSamples struct {
	target     targetProof
	key        recoveryKey
	run        uint64
	tree       preservationTree
	activity   withdrawalActivity
	evaluation aclEvaluation
	access     removalAccessSample
	after      removalSnapshot
	identities removalIdentities
}

type removalRecoverySource interface {
	removedControls(recoveryKey) (removedControls, bool)
	removedSamples(recoveryKey, uint64) (removedSamples, bool)
}

func (c *removedControls) baseline(j *permissionJournal, pins *identityPins) *activityBaseline {
	m, g := j.current.Removal, j.establishedBinding()
	r := &c.request
	t := r.target
	prior := credentialLifecycle{binding: g.binding.secretBinding, service: g.epoch.service, incarnation: g.epoch.incarnation, operation: g.epoch.operation, phase: activeCredential}
	if !r.access.validLogins(t.scope.epoch.service, c) || r.selection != c.key.selection || r.preparation != j.current.grantOperation() || r.operation != m.Operation || r.run != m.Run ||
		t.scope != g.sampleScope(m.Run) || !prior.begin(m.Operation, t) || r.baseline.acl != g.binding.acl || r.treeDigest == [32]byte{} {
		return nil
	}
	controls := r.baseline.controls
	if controls.namespace == [32]byte{} || controls.childACLs == [32]byte{} || controls.unrelated == [32]byte{} {
		return nil
	}
	fixture := inheritanceFixture{grant: g, run: m.Run, root: t.scope.location.root}
	if !fixture.matchesTree(r.baseline.objects[:]) {
		return nil
	}
	scope := t.scope
	scope.epoch.operation = m.Operation
	old := c.original.baseline(t, &r.baseline)
	if !old.matches(c.original, isolated, scope) || c.sessions[0] == c.sessions[1] {
		return nil
	}
	for _, pair := range r.access.sessions {
		if old.sessions[pair[0]].id != 0 || old.sessions[pair[1]].id != 0 {
			return nil
		}
	}
	for _, id := range c.sessions {
		if id == 0 || old.sessions[id].id != 0 {
			return nil
		}
		for _, pair := range r.access.sessions {
			if id == pair[0] || id == pair[1] {
				return nil
			}
		}
	}
	if !pins.pin(g, c.members, c.mappings) || !r.access.nonmember.matches(t.scope, &pins.members, pins.active) {
		return nil
	}
	return old
}

func (v *removedSamples) matches(j *permissionJournal, c *removedControls, old *activityBaseline, pins *identityPins) bool {
	m := j.current.Removal
	r := &c.request
	scope := r.target.scope
	scope.run, scope.aclGeneration = c.run, m.Generation
	scope.epoch.operation, scope.epoch.incarnation = m.Operation, m.Incarnation
	if v.key != c.key || v.run != c.run || !r.baseline.matchesWithdrawal(scope, v.after) {
		return false
	}
	after := removalReview{v.after.acl, [6]accessSample(v.after.objects), v.after.controls}
	disabled := r.target.binding
	disabled.active = false
	return v.target.matches(scope, grantRemoved, restrictedCheckpoint{}) &&
		pins.preserved(v.identities, scope, j.establishedBinding(), r.access.nonmember) &&
		old.matches(v.activity, grantRemoved, scope) && v.tree.matches(scope, r.treeDigest, after, old) &&
		r.access.valid(r.target, v.tree) && v.evaluation.matches(j.review.plan.intent, scope.userGroupsGeneration, after.acl, scope.epoch) &&
		v.access.matches(grantRemoved, disabled, scope, r, c.sessions, c.contexts, c.management, old)
}

// A failed comparison warns without reopening the grant or publishing a
// suspension. Validate borrowed sample rows after the last owner callback.
func (o *localOperator) checkRemoved(report recoveryReport, permit recoveryPermit, checks *recoveryChecks) (recoveryReport, bool) {
	j := o.local.journal
	report.possibleExposure = true
	key := recoveryKey{j.current.Installation, report.operation, j.head, report.selection}
	var c removedControls
	var v removedSamples
	var old *activityBaseline
	var collected bool
	var valid func() bool
	var pins identityPins
	if src, ok := o.guard.operatorBackend.(removalRecoverySource); ok {
		c, ok = src.removedControls(key)
		if ok && c.key == key && c.run > j.current.Removal.Run && c.run > o.lastAccessRun {
			o.lastAccessRun = c.run
			old = c.baseline(j, &pins)
			if old != nil {
				if o.recoveryPermit() != permit {
					return recoveryReport{}, false
				}
				if !j.currentHead() {
					return o.requireReopen(), true
				}
				v, collected = src.removedSamples(key, c.run)
				if collected {
					unchanged := v.identities.captureIdentifiers()
					valid = func() bool { return v.matches(j, &c, old, &pins) && unchanged() }
					// An authority callback must not repair invalid supplied rows.
					collected = valid()
				}
			}
		}
	}
	if o.recoveryPermit() != permit {
		return recoveryReport{}, false
	}
	if !j.currentHead() {
		return o.requireReopen(), true
	}
	if collected && valid() {
		checks.retain(valid)
		report.removalRun, report.possibleExposure = c.run, false
	}
	return report, true
}
