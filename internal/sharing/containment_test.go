// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type containmentFixture struct {
	*recoveryFixture
	adjustGrant     func(*suspendedControls)
	sampleGrant     func(*suspendedSamples)
	run             uint64
	controls, reads int
	adjust          func(*containmentControls)
	duringCheck     func(*containmentSamples)
}

func (f *containmentFixture) baselineFor(k recoveryKey, run uint64) containmentControls {
	target := testTarget(f.lifecycle)
	target.scope.run = run
	file := f.before.index()[target.file]
	return containmentControls{treeDigest: f.request.treeDigest,
		key: k, run: run, target: target, profiles: fixtureSessions().sessionProfiles, contexts: fixtureContainmentContexts(false),
		original: fixtureActivity(withdrawalObservation{target: target, stage: isolated, service: target.scope.epoch.service, incarnation: target.scope.epoch.incarnation, operation: target.scope.epoch.operation}),
		clients:  [2]uint64{51, 52}, grantee: loginIdentity{1, 21}, outsider: loginIdentity{3, 23},
		name: file.name, state: denialState{[32]byte{1}, target.content, file.acl},
		service: 101, incarnation: 501, unrelated: [32]byte{3},
	}
}

func (f *containmentFixture) containmentControls(k recoveryKey) (suspendedControls, bool) {
	f.controls++
	f.run++
	c := f.baselineFor(k, f.run)
	if f.adjust != nil {
		f.adjust(&c)
	}
	x := fixtureContinuityIdentity(c.target.scope, restrictedCheckpoint{})
	controls := suspendedControls{f.originalPermissions(c.target.scope), c, x.members, x.mappings, fixtureNonmember()}
	if f.adjustGrant != nil {
		f.adjustGrant(&controls)
	}
	return controls, true
}

func (f *containmentFixture) containmentSamples(k recoveryKey, run uint64) (suspendedSamples, bool) {
	f.reads++
	c := f.baselineFor(k, run)
	v := fixtureContainment(c, c.target.scope)
	v.tree = preservationTree{true, c.target.scope, slices.Clone(f.before.rows)}
	if f.duringCheck != nil {
		f.duringCheck(&v)
	}
	scope := c.target.scope
	sample := suspendedSamples{v, *fixtureContinuityIdentity(scope, restrictedCheckpoint{}), f.livePermissions(scope, f.binding.acl, false), fixtureEvaluation(f.registration, f.revision, f.binding.acl, scope.epoch)}
	if f.sampleGrant != nil {
		f.sampleGrant(&sample)
	}
	return sample, true
}

func fixtureContainment(c containmentControls, s sampleScope) containmentSamples {
	v := containmentSamples{target: fixtureTargetProof(s, denialVerified), key: c.key, run: c.run, activity: fixtureActivity(withdrawalObservation{target: c.target, stage: denialVerified, service: s.epoch.service, incarnation: s.epoch.incarnation, operation: s.epoch.operation, sessionsClosed: true, handlesClosed: true, reconnectDenied: true})}
	n := 0
	for j, id := range c.clients {
		v.services[j] = serviceCheck{s, id, c.service, c.incarnation, c.unrelated, true}
		for fi, family := range []uint8{4, 6} {
			for pi, identity := range []loginIdentity{c.grantee, c.outsider, {}} {
				for oi, op := range []denialOperation{denyConnect, denyList, denyRead, denyWrite} {
					a := containmentAttempt{containmentRequest: containmentRequest{scope: s, client: id, family: family, presented: identity, operation: op, object: s.location.root, generation: s.location.rootGeneration}, blocked: true, corroborated: true, countsObserved: true, before: c.state, after: c.state}
					if op == denyRead || op == denyWrite {
						a.object, a.generation, a.name = c.target.file, c.target.fileGeneration, c.name
					}
					a.proof = fixtureBoundary(c.profiles, j, a.containmentRequest, c.state, c.contexts[pi][j][fi][oi])
					v.attempts[n] = a
					n++
				}
			}
		}
	}
	slices.Reverse(v.attempts[:])
	slices.Reverse(v.activity.handles)
	v.activity.scope = s
	v.activity.observeEndpoints(c.target.scope.credentialGeneration)
	return v
}

func (f *containmentFixture) openInspection(t *testing.T) *localOperator {
	t.Helper()
	o, ok := openOperator(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	return o
}

func containmentCase(t *testing.T, rotate bool) (*localOperator, *containmentFixture) {
	t.Helper()
	_, b, s := recoveryCase(t, rotateAccess)
	f := &containmentFixture{recoveryFixture: b, run: 77}
	o := f.openInspection(t)
	if rotate {
		p, ok := o.review(rotateAccess, 10, s)
		if !ok || o.confirm(p) != accessRotated {
			t.Fatal("rotation")
		}
	}
	f.checks.incomplete = true
	if r, ok := o.reconcile(); !ok || r.phase != "suspended" || r.failure.Run != 77 {
		t.Fatal("hold", r)
	}
	return o, f
}

func TestContainmentInspection(t *testing.T) {
	for _, rotate := range []bool{false, true} {
		o, f := containmentCase(t, rotate)
		writes, head := f.store.writes, f.store.head()
		for _, op := range []*localOperator{o, f.openInspection(t)} {
			r, ok := op.inspectContainment()
			if !ok || r.containmentRun != f.run || r.containmentRun == 0 || !r.blocked || !r.possibleExposure || r.phase != "suspended" || r.failure != (suspensionDetail{failedCollection, 77}) || r.accessRun != 0 || r.finding != permissionUnknown {
				t.Fatal("inspection", r)
			}
			if (r.operation == 10) != rotate {
				t.Fatal("wrong grant")
			}
			if _, ok := op.review(removeAccess, 11, f.request.selection); ok {
				t.Fatal("cleared suspension")
			}
			if ordinary, ok := op.reconcile(); !ok || ordinary.containmentRun != 0 || !ordinary.blocked || f.checks.reads != 1 {
				t.Fatal("implicit comparison")
			}
		}
		if writes != f.store.writes || head != f.store.head() || f.reads != 2 || f.calls != 0 {
			t.Fatal("effect or replay")
		}
	}
}

func TestContainmentLiveDrift(t *testing.T) {
	_, b, s := recoveryCase(t, removeAccess)
	f := &containmentFixture{recoveryFixture: b, run: 77}
	c, src, d, _ := startupCase(b)
	src[1].backend = f
	var owner operationOwner
	o := owner.start(c, src).installations[42].operator
	if _, ok := o.inspectContainment(); ok || f.controls != 0 {
		t.Fatal("active grant")
	}
	p, ok := o.review(removeAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	f.extra = true
	live := owner.reconcileAll(c)
	if live.blocked || !live.possibleExposure || live.reports[42].phase != "suspended" || f.controls != 0 || o.confirm(p) != accessRefused {
		t.Fatal("drift")
	}
	r, ok := o.inspectContainment()
	if !ok || r.containmentRun != 78 || !r.possibleExposure || r.failure.Check != failedGrant || d.acks != 1 {
		t.Fatal("inspection", r)
	}
	c.pins[0].head = d.pin
	if next := new(operationOwner).start(c, src); next.blocked || !next.possibleExposure || next.installations[42].report.containmentRun != 0 || f.controls != 1 {
		t.Fatal("automatic clearance or replay")
	}
}

func TestContainmentControls(t *testing.T) {
	for name, alter := range map[string]func(*containmentControls){
		"head":       func(c *containmentControls) { c.key.head[0]++ },
		"grant":      func(c *containmentControls) { c.key.operation++ },
		"failed run": func(c *containmentControls) { c.run = 77; c.target.scope.run = 77; c.original.scope.run = 77 },
		"credential": func(c *containmentControls) { c.target.binding.generation++ },
		"scope":      func(c *containmentControls) { c.target.scope.aclGeneration++ },
		"pending":    func(c *containmentControls) { c.target.reconnectPending = false },
		"baseline":   func(c *containmentControls) { c.original.complete = false },
		"session":    func(c *containmentControls) { c.original.sessions[0].closed = true },
		"client":     func(c *containmentControls) { c.clients[0] = c.clients[1] },
		"actor":      func(c *containmentControls) { c.outsider.actor = c.grantee.actor },
		"label":      func(c *containmentControls) { c.outsider.credentialLabel = c.grantee.credentialLabel },
		"file":       func(c *containmentControls) { c.name = "file:stream" },
		"content":    func(c *containmentControls) { c.state.content[0]++ },
		"service":    func(c *containmentControls) { c.service = c.target.scope.epoch.service },
	} {
		t.Run(name, func(t *testing.T) {
			_, f := containmentCase(t, false)
			f.adjust = alter
			r, ok := f.openInspection(t).inspectContainment()
			if !ok || !r.possibleExposure || r.containmentRun != 0 || f.reads != 0 {
				t.Fatal("bad controls", r)
			}
		})
	}
}

func TestContainmentEvidence(t *testing.T) {
	for name, alter := range map[string]func(*containmentSamples){
		"old session":  func(v *containmentSamples) { v.activity.sessions[2].client.fresh = false },
		"old handle":   func(v *containmentSamples) { v.activity.handles[0].server.write = activityUnreachable },
		"installation": func(v *containmentSamples) { v.key.installation++ },
		"run":          func(v *containmentSamples) { v.run++ },
		"selection":    func(v *containmentSamples) { v.key.selection.group = "other" },
		"missing":      func(v *containmentSamples) { v.attempts[47] = v.attempts[0] },
		"ipv6":         func(v *containmentSamples) { v.attempts[0].family = 4 },
		"stale":        func(v *containmentSamples) { v.attempts[1].scope.run-- },
		"client":       func(v *containmentSamples) { v.attempts[2].client++ },
		"identity":     func(v *containmentSamples) { v.attempts[3].presented.actor++ },
		"wrong file":   func(v *containmentSamples) { v.attempts[0].name = "other" },
		"transport":    func(v *containmentSamples) { v.attempts[5].corroborated = false },
		"allowed":      func(v *containmentSamples) { v.attempts[6].blocked = false },
		"counts":       func(v *containmentSamples) { v.attempts[7].countsObserved = false },
		"write":        func(v *containmentSamples) { v.attempts[8].committed++ },
		"read":         func(v *containmentSamples) { v.attempts[9].returned++ },
		"list":         func(v *containmentSamples) { v.attempts[10].entries++ },
		"acl":          func(v *containmentSamples) { v.attempts[11].after.acl[0]++ },
		"unrelated":    func(v *containmentSamples) { v.services[1].healthy = false },
		"open":         func(v *containmentSamples) { v.activity.sessions[0].closed = false },
		"reconnect":    func(v *containmentSamples) { v.activity.sessions[1].reconnectDenied = false },
		"handle":       func(v *containmentSamples) { v.activity.handles = v.activity.handles[1:] },
		"bytes":        func(v *containmentSamples) { v.activity.handles[0].denial.returnedBytes++ },
	} {
		t.Run(name, func(t *testing.T) {
			o, f := containmentCase(t, false)
			f.duringCheck = alter
			r, ok := o.inspectContainment()
			if !ok || r.containmentRun != 0 || !r.blocked || !r.possibleExposure || r.failure.Run != 77 || f.reads != 1 {
				t.Fatal("invalid inspection", r)
			}
			f.duringCheck = nil
			f.run--
			if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || f.reads != 1 {
				t.Fatal("replayed failed run")
			}
		})
	}
}

func TestContainmentFences(t *testing.T) {
	for _, mode := range []string{"unauthorized", "control session", "control head", "sample authority", "sample head", "busy", "missing provider"} {
		t.Run(mode, func(t *testing.T) {
			o, f := containmentCase(t, false)
			writes := f.store.writes
			switch mode {
			case "unauthorized":
				f.session.administrator = false
			case "control session":
				f.adjust = func(*containmentControls) { f.session.session++ }
			case "control head":
				f.adjust = func(*containmentControls) { f.store.data = initialJournal(42) }
			case "sample authority":
				f.duringCheck = func(*containmentSamples) { f.policy.revision++ }
			case "sample head":
				f.duringCheck = func(*containmentSamples) { f.store.data = initialJournal(42) }
			case "busy":
				f.duringCheck = func(*containmentSamples) {
					if _, ok := o.inspectContainment(); ok {
						t.Fatal("reentered inspection")
					}
					if _, ok := o.reconcile(); ok {
						t.Fatal("reentered reconciliation")
					}
				}
			case "missing provider":
				o = f.restart(t)
			}
			r, ok := o.inspectContainment()
			if f.store.writes != writes || f.calls != 0 {
				t.Fatal("inspection wrote state")
			}
			switch mode {
			case "control head", "sample head":
				if !ok || !r.reopenRequired || r.containmentRun != 0 || !r.possibleExposure {
					t.Fatal("trusted stale head", r)
				}
			case "busy":
				if !ok || r.containmentRun != 78 || f.reads != 1 {
					t.Fatal("lost inspection", r)
				}
			case "missing provider":
				if !ok || !r.blocked || !r.possibleExposure || r.containmentRun != 0 {
					t.Fatal("claimed evidence", r)
				}
			default:
				if ok || r != (recoveryReport{}) {
					t.Fatal("disclosed after authority loss", r)
				}
			}
			if (mode == "control head" || mode == "control session" || mode == "unauthorized") && f.reads != 0 {
				t.Fatal("collected after drift")
			}
		})
	}
}

func TestContainmentBaselineCopy(t *testing.T) {
	o, f := containmentCase(t, false)
	var borrowed []sessionStatus
	f.adjust = func(c *containmentControls) { borrowed = c.original.sessions }
	f.duringCheck = func(v *containmentSamples) {
		borrowed[2].record.pending = true
		v.activity.sessions[2].record.pending = true
	}
	if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || !r.possibleExposure {
		t.Fatal("baseline changed with results", r)
	}
}
