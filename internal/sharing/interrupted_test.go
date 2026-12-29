// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type interruptedFixture struct {
	*recoveryFixture
	prior      grantReview
	state      interruptedState
	run        uint64
	reads      int
	adjust     func(*interruptedControls)
	duringRead func(*interruptedSamples)
}

func (f *interruptedFixture) original() (membershipInventory, smbInventory) {
	m := f.members
	m.revision = f.revision
	m.users = slices.Clone(m.users)
	m.groups = slices.Clone(m.groups)
	m.supplementary = slices.Clone(m.supplementary)
	old := f.prior.binding.secretBinding
	h := smbInventory{complete: true, local: true, membership: f.revision, epoch: f.prior.epoch, mappings: []smbMapping{{old.subject, true}}, active: []activeBinding{{old, 1}}}
	f.adjustMappings(&h)
	addVisitorMapping(&h)
	return m, h
}
func (f *interruptedFixture) interruptedControls(k recoveryKey) (interruptedControls, bool) {
	f.run++
	m, h := f.original()
	c := interruptedControls{f.originalPermissions(f.prior.sampleScope(f.run)), f.request.treeDigest, fixtureNonmember(), k, f.run, m, h}
	if f.adjust != nil {
		f.adjust(&c)
	}
	return c, true
}
func (f *interruptedFixture) interruptedSamples(k recoveryKey, run uint64) (interruptedSamples, bool) {
	f.reads++
	m, h := f.original()
	g := f.prior
	switch f.state {
	case observedDisabled, observedWithdrawal:
		g.epoch.operation = k.operation
		h.mappings[0].enabled = false
		h.active = h.active[1:]
		if f.state == observedWithdrawal {
			g.epoch.incarnation++
			g.binding.acl.generation++
			g.binding.acl.root, g.binding.acl.childDirs, g.binding.acl.childFiles = 0, 0, 0
		}
	case observedSuccessor:
		g.epoch.operation = k.operation
		g.epoch.incarnation++
		g.binding.secretBinding.generation++
		h.active[0].binding = g.binding.secretBinding
	}
	h.epoch = g.epoch
	slices.Reverse(h.mappings)
	slices.Reverse(h.active)
	d := multiGroup()
	*d.records() = fixturePublicAccounts()
	view := d.effective.(*testDirectory)
	row := view.sids[testSID]
	row.enabled = f.state != observedDisabled && f.state != observedWithdrawal
	row.credentialActive = row.enabled
	row.credentialGeneration = g.binding.secretBinding.generation
	row.epoch = g.epoch
	view.sids[testSID], view.smbNames["reader"] = row, row
	roles := fixtureRoles(f.localFixture)
	roles.epoch = g.epoch
	v := interruptedSamples{nonmemberIDs: fixtureVisitorIDs(), nonmemberRoles: fixtureVisitorRoles(g.epoch),
		nonmemberDirectory: fixtureDirectoryEvidence(g.epoch, false, 4), target: fixtureTargetProof(g.sampleScope(run), reconcile), key: k, scope: g.sampleScope(run), members: m, mappings: h, ids: fixtureIdentifiers(), roles: roles,
		removalSnapshot: f.livePermissions(g.sampleScope(run), g.binding.acl, f.state == observedWithdrawal),
		tree:            preservationTree{true, g.sampleScope(run), slices.Clone(f.before.rows)}, evaluation: fixtureEvaluation(f.registration, f.revision, g.binding.acl, g.epoch), effective: view, source: d.source}
	if f.duringRead != nil {
		f.duringRead(&v)
	}
	return v, true
}

func interruptedCase(t *testing.T, action localAction) (*localOperator, *interruptedFixture) {
	t.Helper()
	o, b, s := recoveryCase(t, action)
	includeOther(b.removalBackend)
	f := &interruptedFixture{recoveryFixture: b, prior: o.local.journal.establishedBinding(), run: 77}
	p, ok := o.review(action, 10, s)
	f.available = false
	if !ok || o.confirm(p) != accessUncertain {
		t.Fatal("intent")
	}
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || !r.blocked || r.interrupted != (interruptedObservation{}) {
		t.Fatal("missing provider", r)
	}
	op, ok := openOperator(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	return op, f
}

func TestInterruptedReconciliation(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f := interruptedCase(t, action)
		writes, head, calls := f.store.writes, f.store.head(), f.calls+f.retiredCalls
		for _, state := range []interruptedState{observedPrior, observedDisabled, observedSuccessor, observedWithdrawal} {
			f.state = state
			r, ok := o.reconcile()
			if !ok || !r.blocked || !r.possibleExposure || r.accessRun != 0 || r.finding != permissionUnknown || r.operation != 10 || r.action != action {
				t.Fatal("lost intent", r)
			}
			if action == rotateAccess && state == observedWithdrawal || action == removeAccess && state == observedSuccessor {
				if r.interrupted != (interruptedObservation{}) {
					t.Fatal("cross-action state", r)
				}
				continue
			}
			want := interruptedObservation{state: state, run: f.run, incarnation: 20, aclGeneration: 6, credentialGeneration: 2}
			if state == observedSuccessor {
				want.incarnation++
				want.credentialGeneration++
			}
			if state == observedWithdrawal {
				want.incarnation++
				want.aclGeneration++
			}
			if r.interrupted != want {
				t.Fatal("wrong comparison", action, state, r.interrupted, want)
			}
			if _, ok := o.review(action, 11, f.request.selection); ok {
				t.Fatal("restored approval")
			}
		}
		if f.store.writes != writes || head != f.store.head() || f.calls+f.retiredCalls != calls || f.checks.reads != 0 {
			t.Fatal("replayed")
		}
	}
}

func TestInterruptedStartupAndLive(t *testing.T) {
	_, f := interruptedCase(t, removeAccess)
	f.state = observedDisabled
	c, src, d, _ := startupCase(f.recoveryFixture)
	src[1].backend = f
	var owner operationOwner
	start := owner.start(c, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.interrupted.state != observedDisabled {
		t.Fatal("startup")
	}
	f.state = observedWithdrawal
	live := owner.reconcileAll(c)
	r := live.reports[42]
	if live.blocked || !live.possibleExposure || r.interrupted.state != observedWithdrawal || r.phase != "removing" || r.aclGeneration != 6 || !r.blocked || d.events != "" {
		t.Fatal("live", r)
	}
	f.run--
	if r := owner.reconcileAll(c).reports[42]; r.interrupted.run != 0 || f.reads != 2 {
		t.Fatal("replay", r)
	}
}

func TestInterruptedDrift(t *testing.T) {
	for name, change := range map[string]func(*interruptedSamples){
		"head":       func(v *interruptedSamples) { v.key.head[0]++ },
		"run":        func(v *interruptedSamples) { v.scope.run-- },
		"operation":  func(v *interruptedSamples) { v.scope.epoch.operation++ },
		"membership": func(v *interruptedSamples) { v.members.users[1].generation++ },
		"group":      func(v *interruptedSamples) { v.members.supplementary = nil },
		"id":         func(v *interruptedSamples) { v.ids.restorable.complete = false },
		"role":       func(v *interruptedSamples) { nestedRoles(&v.roles, 1, hostAdmin) },
		"active":     func(v *interruptedSamples) { v.mappings.mappings[2].enabled = true },
		"other":      func(v *interruptedSamples) { v.mappings.active[1].binding.generation++ },
		"epoch":      func(v *interruptedSamples) { v.mappings.epoch.incarnation++ },
		"acl":        func(v *interruptedSamples) { v.acl.root = dirRights },
		"evaluation": func(v *interruptedSamples) { v.evaluation.rows[0].result = aclAllowed },
		"sid":        func(v *interruptedSamples) { delete(v.effective.(*testDirectory).sids, testSID) },
		"name": func(v *interruptedSamples) {
			d := v.effective.(*testDirectory)
			r := d.smbNames["reader"]
			r.credentialActive = true
			d.smbNames["reader"] = r
		},
		"public": func(v *interruptedSamples) { v.source = nil },
		"changed public": func(v *interruptedSamples) {
			v.effective = lookupHook{v.effective, func() { v.source.(*publicRecords).group += "new:*:9999:\n" }}
		},
		"changed mapping": func(v *interruptedSamples) {
			v.effective = lookupHook{v.effective, func() { v.mappings.mappings[2].enabled = true }}
		},
	} {
		t.Run(name, func(t *testing.T) {
			o, f := interruptedCase(t, removeAccess)
			f.state = observedWithdrawal
			f.duringRead = change
			r, ok := o.reconcile()
			if !ok || !r.possibleExposure || !r.blocked || r.interrupted != (interruptedObservation{}) || f.reads != 1 {
				t.Fatal("accepted drift", r)
			}
			f.run--
			f.duringRead = nil
			if r, ok := o.reconcile(); !ok || r.interrupted.run != 0 || f.reads != 1 {
				t.Fatal("failed run reused")
			}
		})
	}
}

func TestInterruptedSecondRotation(t *testing.T) {
	o, b, s := recoveryCase(t, rotateAccess)
	includeOther(b.removalBackend)
	p, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(p) != accessRotated {
		t.Fatal("first rotation")
	}
	prior := o.local.journal.establishedBinding()
	b.advance(prior)
	b.available = false
	p, ok = o.review(rotateAccess, 11, s)
	if !ok || o.confirm(p) != accessUncertain {
		t.Fatal("second intent")
	}
	f := &interruptedFixture{recoveryFixture: b, prior: prior, run: 78, state: observedPrior}
	op, ok := openOperator(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("restart")
	}
	if r, ok := op.reconcile(); !ok || r.interrupted != (interruptedObservation{observedPrior, 79, 21, 6, 3}) {
		t.Fatal("wrong predecessor", r)
	}
	f.state = observedSuccessor
	if r, ok := op.reconcile(); !ok || r.interrupted != (interruptedObservation{observedSuccessor, 80, 22, 6, 4}) || !r.blocked || !r.possibleExposure {
		t.Fatal("wrong successor", r)
	}
}

func TestInterruptedControlsAndFences(t *testing.T) {
	for _, mode := range []string{"intent run", "prior epoch", "key", "baseline", "authority", "head", "lookup authority", "lookup head", "busy"} {
		t.Run(mode, func(t *testing.T) {
			o, f := interruptedCase(t, rotateAccess)
			f.state = observedSuccessor
			f.adjust = func(c *interruptedControls) {
				switch mode {
				case "intent run":
					c.run--
				case "prior epoch":
					c.mappings.epoch.operation++
				case "key":
					c.key.installation++
				case "baseline":
					c.members.complete = false
				case "authority":
					f.policy.revision++
				case "head":
					f.store.data = initialJournal(42)
				}
			}
			f.duringRead = func(v *interruptedSamples) {
				v.effective = lookupHook{v.effective, func() {
					switch mode {
					case "lookup authority":
						f.session.session++
					case "lookup head":
						f.store.data = initialJournal(42)
					case "busy":
						if _, ok := o.reconcile(); ok {
							t.Fatal("reentered")
						}
					}
				}}
			}
			r, ok := o.reconcile()
			switch mode {
			case "authority", "lookup authority":
				if ok || r != (recoveryReport{}) {
					t.Fatal("policy drift", r)
				}
			case "head", "lookup head":
				if !ok || !r.reopenRequired || r.interrupted.run != 0 {
					t.Fatal("head drift", r)
				}
			case "busy":
				if !ok || r.interrupted.state != observedSuccessor {
					t.Fatal("lost comparison", r)
				}
			default:
				if !ok || !r.possibleExposure || r.interrupted.run != 0 {
					t.Fatal("invalid controls", r)
				}
			}
			if mode != "lookup head" && mode != "lookup authority" && mode != "busy" && f.reads != 0 {
				t.Fatal("collected despite invalid controls")
			}
		})
	}
}
