// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type isolationFixture struct {
	*interruptedFixture
	action     localAction
	checks     int
	alterPins  func(*isolationPins)
	alterProof func(*isolationProof)
}

func (f *isolationFixture) expectations(k recoveryKey, run uint64) isolationPins {
	target := f.request.target
	target.scope = f.prior.sampleScope(run)
	file := f.before.index()[target.file]
	c := containmentControls{key: k, run: run, target: target, profiles: fixtureSessions().sessionProfiles, contexts: fixtureContainmentContexts(f.action == rotateAccess),
		original: fixtureActivity(withdrawalObservation{target: target, stage: isolated, service: target.scope.epoch.service, incarnation: target.scope.epoch.incarnation, operation: target.scope.epoch.operation}),
		clients:  [2]uint64{51, 52}, grantee: loginIdentity{1, 21}, outsider: loginIdentity{3, 23},
		name: file.name, state: denialState{[32]byte{1}, target.content, file.acl}, service: 101, incarnation: 501, unrelated: [32]byte{3}}
	c.treeDigest = f.request.treeDigest
	p := isolationPins{controls: c}
	if f.action == rotateAccess {
		p.successorLabel = 25
	}
	return p
}

func (f *isolationFixture) inspectionControls(k recoveryKey) (interruptedControls, isolationPins, bool) {
	c, ok := f.interruptedControls(k)
	p := f.expectations(k, c.run)
	if f.alterPins != nil {
		f.alterPins(&p)
	}
	return c, p, ok
}

func (f *isolationFixture) inspectionSamples(k recoveryKey, run uint64) (interruptedSamples, isolationProof, bool) {
	f.checks++
	v, ok := f.interruptedSamples(k, run)
	p := f.expectations(k, run)
	x := isolationProof{samples: fixtureContainment(p.controls, v.scope)}
	x.samples.tree = preservationTree{true, v.scope, slices.Clone(f.before.rows)}
	slices.Reverse(x.samples.tree.rows)
	if f.action == rotateAccess {
		n := 0
		for _, a := range x.samples.attempts {
			if a.presented == p.controls.grantee {
				a.presented.credentialLabel = p.successorLabel
				client, family := 0, 0
				if a.client == p.controls.clients[1] {
					client = 1
				}
				if a.family == 6 {
					family = 1
				}
				a.proof = fixtureBoundary(p.controls.profiles, client, a.containmentRequest, p.controls.state, p.controls.contexts[3][client][family][a.operation-denyConnect])
				x.successor[n] = a
				n++
			}
		}
	}
	if f.alterProof != nil {
		f.alterProof(&x)
	}
	return v, x, ok
}

func isolationCase(t *testing.T, a localAction) (*localOperator, *isolationFixture) {
	t.Helper()
	_, b := interruptedCase(t, a)
	f := &isolationFixture{interruptedFixture: b, action: a}
	o, ok := openOperator(f, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	return o, f
}

func TestInterruptedContainment(t *testing.T) {
	for _, a := range []localAction{rotateAccess, removeAccess} {
		o, f := isolationCase(t, a)
		head, writes, calls := f.store.head(), f.store.writes, f.calls+f.retiredCalls
		end := observedSuccessor
		if a == removeAccess {
			end = observedWithdrawal
		}
		for _, state := range []interruptedState{observedPrior, observedDisabled, end} {
			f.state = state
			r, ok := o.inspectContainment()
			if !ok || r.containmentRun == 0 || r.containmentRun != r.interrupted.run || r.interrupted.state != state || !r.blocked || !r.possibleExposure || r.accessRun != 0 || r.action != a {
				t.Fatal("missing proof", a, state, r)
			}
			if _, ok := o.review(a, 11, f.request.selection); ok {
				t.Fatal("restored approval")
			}
		}
		if r, ok := o.reconcile(); !ok || r.containmentRun != 0 || r.interrupted.state != end || f.checks != 3 {
			t.Fatal("ordinary review", r)
		}
		if head != f.store.head() || writes != f.store.writes || calls != f.calls+f.retiredCalls {
			t.Fatal("replay")
		}
	}
}

func TestInterruptedContainmentRestart(t *testing.T) {
	_, f := isolationCase(t, rotateAccess)
	f.state = observedSuccessor
	c, src, d, _ := startupCase(f.recoveryFixture)
	src[1].backend = f
	var owner operationOwner
	start := owner.start(c, src)
	x := start.installations[42]
	if start.blocked || !start.possibleExposure || x.report.interrupted.state != observedSuccessor || f.checks != 0 {
		t.Fatal("startup")
	}
	if r, ok := x.operator.inspectContainment(); !ok || r.containmentRun != 79 || f.checks != 1 {
		t.Fatal("inspection", r)
	}
	live := owner.reconcileAll(c)
	if live.blocked || !live.possibleExposure || live.reports[42].containmentRun != 0 || d.events != "" || f.checks != 1 {
		t.Fatal("implicit proof")
	}
	f.run--
	if r, ok := x.operator.inspectContainment(); !ok || r.containmentRun != 0 || f.checks != 1 {
		t.Fatal("replayed live run")
	}
}

func TestInterruptedContainmentPins(t *testing.T) {
	for name, change := range map[string]func(*isolationPins){
		"head":           func(p *isolationPins) { p.controls.key.head[0]++ },
		"run":            func(p *isolationPins) { p.controls.run-- },
		"prior":          func(p *isolationPins) { p.controls.target.binding.generation++ },
		"activity":       func(p *isolationPins) { p.controls.original.complete = false },
		"tree":           func(p *isolationPins) { p.controls.treeDigest = [32]byte{} },
		"old label":      func(p *isolationPins) { p.successorLabel = p.controls.grantee.credentialLabel },
		"outsider label": func(p *isolationPins) { p.successorLabel = p.controls.outsider.credentialLabel },
		"no replacement": func(p *isolationPins) { p.successorLabel = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			o, f := isolationCase(t, rotateAccess)
			f.alterPins = change
			if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || !r.possibleExposure || f.checks != 0 {
				t.Fatal("invalid controls", r)
			}
		})
	}
}

func TestInterruptedContainmentContradictions(t *testing.T) {
	for name, change := range map[string]func(*isolationProof){
		"old session":      func(p *isolationProof) { p.samples.activity.sessions[2].server.originalGeneration++ },
		"old handle":       func(p *isolationProof) { p.samples.activity.handles[1].client.scope.run-- },
		"missing":          func(p *isolationProof) { p.successor[0] = p.successor[1] },
		"wrong credential": func(p *isolationProof) { p.successor[1].presented.credentialLabel = 21 },
		"family":           func(p *isolationProof) { p.successor[2].family = 0 },
		"no refusal":       func(p *isolationProof) { p.successor[3].corroborated = false },
		"read":             func(p *isolationProof) { p.successor[4].returned++ },
		"stale":            func(p *isolationProof) { p.successor[5].scope.epoch.incarnation-- },
		"original":         func(p *isolationProof) { p.samples.attempts[47].committed++ },
		"service":          func(p *isolationProof) { p.samples.services[1].healthy = false },
		"session":          func(p *isolationProof) { p.samples.activity.sessions[1].reconnectDenied = false },
		"handle":           func(p *isolationProof) { p.samples.activity.handles[0].denial.returnedBytes++ },
		"tree scope":       func(p *isolationProof) { p.samples.tree.scope.credentialGeneration-- },
		"partial":          func(p *isolationProof) { p.samples.tree.complete = false },
		"owner":            func(p *isolationProof) { p.samples.tree.rows[0].uid++ },
		"ACL":              func(p *isolationProof) { p.samples.tree.rows[0].acl[0]++ },
		"content":          func(p *isolationProof) { p.samples.tree.rows[1].content[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			o, f := isolationCase(t, rotateAccess)
			f.state = observedSuccessor
			f.alterProof = change
			r, ok := o.inspectContainment()
			if !ok || !r.possibleExposure || !r.blocked || r.containmentRun != 0 || r.interrupted.state != observedSuccessor || f.checks != 1 {
				t.Fatal("bad containment", r)
			}
			f.run--
			f.alterProof = nil
			if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || f.checks != 1 {
				t.Fatal("replayed failed proof")
			}
		})
	}
}

func TestInterruptedContainmentFences(t *testing.T) {
	for _, mode := range []string{"head", "authority", "identity", "tree", "repaired", "handle", "busy", "unexpected successor"} {
		t.Run(mode, func(t *testing.T) {
			o, f := isolationCase(t, removeAccess)
			f.state = observedWithdrawal
			var proof *isolationProof
			f.alterProof = func(p *isolationProof) {
				proof = p
				if mode == "repaired" {
					p.samples.tree.rows[0].uid++
				}
				if mode == "unexpected successor" {
					p.successor[0] = p.samples.attempts[0]
				}
			}
			f.duringRead = func(v *interruptedSamples) {
				v.effective = lookupHook{v.effective, func() {
					switch mode {
					case "head":
						f.store.data = initialJournal(42)
					case "authority":
						f.policy.revision++
					case "identity":
						v.members.users[1].generation++
					case "tree":
						proof.samples.tree.rows[0].uid++
					case "repaired":
						proof.samples.tree.rows[0].uid--
					case "handle":
						proof.samples.activity.handles[0].closed = false
					case "busy":
						if _, ok := o.inspectContainment(); ok {
							t.Fatal("reentered")
						}
					}
				}}
			}
			writes := f.store.writes
			r, ok := o.inspectContainment()
			if f.store.writes != writes || f.checks != 1 {
				t.Fatal("effects")
			}
			switch mode {
			case "head":
				if !ok || !r.reopenRequired || r.containmentRun != 0 {
					t.Fatal("head drift", r)
				}
			case "authority":
				if ok || r != (recoveryReport{}) {
					t.Fatal("authority drift", r)
				}
			case "busy":
				if !ok || r.containmentRun != 78 {
					t.Fatal("lost inspection", r)
				}
			default:
				if !ok || !r.blocked || !r.possibleExposure || r.containmentRun != 0 {
					t.Fatal("false proof", r)
				}
			}
		})
	}
}

func TestInterruptedContainmentTreeBindings(t *testing.T) {
	for _, mode := range []string{"root", "other handle", "known name", "known ACL"} {
		t.Run(mode, func(t *testing.T) {
			o, f := isolationCase(t, removeAccess)
			f.state = observedWithdrawal
			// Keep the separate interrupted observation intact while the
			// containment provider changes both its tree and its control.
			original := slices.Clone(f.before.rows)
			f.duringRead = func(v *interruptedSamples) { v.tree.rows = original }
			// Even a matching inventory digest cannot override independent
			// ownership, handle or known-file controls.
			f.alterPins = func(p *isolationPins) {
				for i := range f.before.rows {
					row := &f.before.rows[i]
					switch {
					case mode == "root" && row.parent == 0:
						row.gid++
					case mode == "other handle" && row.id == 80:
						row.content[0]++
					case mode == "known name" && row.id == p.controls.target.file:
						row.name = "renamed"
					case mode == "known ACL" && row.id == p.controls.target.file:
						row.acl[0]++
					}
				}
				p.controls.treeDigest = f.before.index().digest()
				if p.controls.treeDigest == [32]byte{} {
					t.Fatal("invalid test inventory")
				}
			}
			f.alterProof = func(p *isolationProof) {
				for i := range p.samples.attempts {
					a := &p.samples.attempts[i]
					if a.name != "" {
						a.name = f.request.access.file.name
					}
					a.before.acl = f.request.access.file.acl
					a.after.acl = a.before.acl
				}
			}
			if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || r.interrupted.state != observedWithdrawal {
				t.Fatal("ignored independent controls", r)
			}
		})
	}
}
