// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type accessFixture struct {
	incomplete      bool
	run             uint64
	sample          stricterCase
	controls, reads int
	adjust          func(*recoveryControls)
	during          func(*recoverySamples)
}

func (f *recoveryFixture) accessControls(k recoveryKey) (recoveryControls, bool) {
	f.checks.controls++
	f.checks.run++
	c := recoveryControls{key: k, run: f.checks.run, control: f.checks.sample.f.accessControl}
	if f.checks.adjust != nil {
		f.checks.adjust(&c)
	}
	return c, true
}

func (f *recoveryFixture) accessSamples(k recoveryKey, run uint64) (recoverySamples, bool) {
	f.checks.reads++
	data := f.checks.sample.scopedResults(f.lifecycle, run)
	v := recoverySamples{key: k, run: run, results: data}
	if f.checks.during != nil {
		f.checks.during(&v)
	}
	return v, !f.checks.incomplete
}

func TestRecoveryAccessLifecycle(t *testing.T) {
	o, f, s := recoveryCase(t, rotateAccess)
	preview, ok := o.review(rotateAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	head := f.store.head()
	f.checks.adjust = func(c *recoveryControls) {
		if c.key != (recoveryKey{42, 9, head, s}) {
			t.Fatal("wrong binding")
		}
	}
	r, ok := o.reconcile()
	if !ok || r.accessRun != 77 || !r.pendingReview || r.finding != permissionDesired || f.store.head() != head {
		t.Fatal("missing populated verification", r)
	}
	if o.confirm(preview) != accessRotated {
		t.Fatal("rotation")
	}
	f.checks.adjust = nil
	r, ok = o.reconcile()
	if !ok || r.accessRun != 78 || r.operation != 10 || r.phase != "rotated" || r.credentialGeneration != 3 {
		t.Fatal("missing successor check", r)
	}
	f.checks.adjust = func(c *recoveryControls) { c.run = 78 }
	r, ok = o.reconcile()
	if !ok || r.phase != "suspended" || r.accessRun != 0 || f.checks.reads != 2 {
		t.Fatal("reused access run")
	}
}

func TestRecoveryAccessSuspends(t *testing.T) {
	for name, alter := range map[string]func(*recoverySamples){
		"wrong installation": func(v *recoverySamples) { v.key.installation++ },
		"wrong operation":    func(v *recoverySamples) { v.key.operation++ },
		"wrong head":         func(v *recoverySamples) { v.key.head[0]++ },
		"wrong selection":    func(v *recoverySamples) { v.key.selection.group = "other" },
		"substituted run":    func(v *recoverySamples) { v.run++ },
		"stale login":        func(v *recoverySamples) { v.results.logins[0].scope.credentialGeneration++ },
		"guest login":        func(v *recoverySamples) { v.results.logins[2].result = guestLogin },
		"inherited rights":   func(v *recoverySamples) { v.results.tree[3].inherited |= executeFile },
		"outsider":           func(v *recoverySamples) { v.results.tree[0].checks.outsider.allowed = listDir },
		"control read":       func(v *recoverySamples) { v.results.attempts[0].transferred-- },
		"restricted write":   func(v *recoverySamples) { v.results.attempts[2].transferred++ },
		"restricted content": func(v *recoverySamples) { v.results.after.sample.content[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := recoveryCase(t, removeAccess)
			preview, ok := o.review(removeAccess, 10, s)
			if !ok {
				t.Fatal("preview")
			}
			f.checks.during = alter
			r, ok := o.reconcile()
			if !ok || !r.blocked || !r.possibleExposure || r.phase != "suspended" || r.pendingReview || r.accessRun != 0 || o.confirm(preview) != accessRefused || f.calls != 0 {
				t.Fatal("unsafe reconciliation", r)
			}
			f.checks.during = nil
			r, ok = f.restart(t).reconcile()
			if !ok || !r.blocked || r.phase != "suspended" || f.checks.reads != 1 {
				t.Fatal("automatic clearance")
			}
		})
	}
}

func TestRecoveryAccessStartup(t *testing.T) {
	for _, lost := range []bool{false, true} {
		_, f, _ := recoveryCase(t, rotateAccess)
		f.checks.during = func(v *recoverySamples) { v.results = accessResults{} }
		c, src, d, _ := startupCase(f)
		if lost {
			d.fail = "lost ack"
		}
		r := new(operationOwner).start(c, src)
		if !r.possibleExposure || r.blocked != lost || d.acks != 1 {
			t.Fatal("lost warning or acknowledgement")
		}
		if lost {
			if len(r.installations) != 0 {
				t.Fatal("partial admission")
			}
		} else if x := r.installations[42]; x.report.phase != "suspended" || x.operator.release() {
			t.Fatal("lost hold")
		}
	}
}

func TestRecoveryAccessBoundaries(t *testing.T) {
	o, f, s := recoveryCase(t, prepareAccess)
	r, ok := o.review(prepareAccess, 10, s)
	if !ok || o.confirm(r) != accessPrepared {
		t.Fatal("prepare")
	}
	f.target.stage = established
	if got, ok := o.reconcile(); !ok || got.accessRun != 0 || got.finding != permissionDesired || f.checks.controls != 0 {
		t.Fatal("empty tree")
	}
	for _, mode := range []string{"session", "authority", "membership", "head", "run", "binding"} {
		o, f, _ := recoveryCase(t, rotateAccess)
		head := f.store.head()
		f.checks.adjust = func(c *recoveryControls) {
			switch mode {
			case "session":
				f.session.session++
			case "authority":
				f.policy.revision++
			case "membership":
				f.extra = true
			case "head":
				f.store.data = initialJournal(42)
			case "run":
				c.run = 0
			case "binding":
				c.key.operation++
			}
		}
		got, ok := o.reconcile()
		if f.checks.reads != 0 {
			t.Fatal("collected after drift", mode)
		}
		switch mode {
		case "session", "authority":
			if ok || got != (recoveryReport{}) || f.store.head() != head {
				t.Fatal("policy changed", mode)
			}
		case "head":
			if !ok || !got.reopenRequired {
				t.Fatal("stale head")
			}
		default:
			if !ok || got.phase != "suspended" {
				t.Fatal("unverified access", mode)
			}
		}
	}
}

type rootOnlyRecovery struct {
	operatorBackend
	recoverySource
}

func TestRecoveryAccessMissingSource(t *testing.T) {
	_, f, _ := recoveryCase(t, rotateAccess)
	b := rootOnlyRecovery{f, f}
	o, ok := openOperator(b, f.store, 42, f.store.head())
	if !ok {
		t.Fatal("open")
	}
	got, ok := o.reconcile()
	if !ok || got.phase != "suspended" || !got.possibleExposure || got.accessRun != 0 {
		t.Fatal("root alone accepted")
	}
}

func TestRecoveryAccessDuringCollection(t *testing.T) {
	for _, mode := range []string{"membership", "session", "authority", "head", "incomplete", "empty", "reentry"} {
		t.Run(mode, func(t *testing.T) {
			o, f, s := recoveryCase(t, rotateAccess)
			r, ok := o.review(rotateAccess, 10, s)
			if !ok {
				t.Fatal("preview")
			}
			head := f.store.head()
			f.checks.during = func(_ *recoverySamples) {
				switch mode {
				case "membership":
					f.extra = true
				case "session":
					f.session.session++
				case "authority":
					f.policy.revision++
				case "head":
					f.store.data = initialJournal(42)
				case "incomplete":
					f.checks.incomplete = true
				case "empty":
					f.target.current.contents = emptyTree
				case "reentry":
					if _, ok := o.reconcile(); ok || o.confirm(r) != accessRefused || o.cancel(r) {
						t.Fatal("reentered")
					}
				}
			}
			got, ok := o.reconcile()
			switch mode {
			case "reentry":
				if !ok || got.accessRun != 77 || !got.pendingReview || !o.cancel(r) {
					t.Fatal("lost pending review")
				}
				return
			case "session", "authority":
				if ok || got != (recoveryReport{}) || f.store.head() != head || !o.reopenRequired {
					t.Fatal("authority lost")
				}
			case "head":
				if !ok || !got.reopenRequired {
					t.Fatal("head changed")
				}
			default:
				if !ok || got.phase != "suspended" || got.accessRun != 0 {
					t.Fatal("unverified grant")
				}
			}
			if o.confirm(r) != accessRefused || f.retiredCalls != 0 {
				t.Fatal("stale confirmation")
			}
		})
	}
}

func (c stricterCase) scopedResults(live *credentialLifecycle, run uint64) accessResults {
	data, _ := c.results()
	scope := data.tree[0].scope
	scope.run = run
	scope.epoch = live.epoch()
	scope.credentialGeneration = live.binding.generation
	data.permissions = fixtureAccessPermissions(scope)
	data.inventory.scope = scope
	data.target = fixtureTargetProof(scope, activeCredential)
	data.denials = fixtureDenials(c.f.accessControl, scope)
	data.adminDenials = fixtureAdminDenials(c.f.accessControl, data.denials)
	for i := range data.tree {
		data.tree[i].scope = scope
	}
	data.before.sample.scope, data.after.sample.scope = scope, scope
	for i := range data.attempts {
		data.attempts[i].scope = scope
	}
	for i := range data.logins {
		data.logins[i].scope.sampleScope = scope
		data.logins[i].scope.fileCredential = live.binding
	}
	data.management = fixtureManagement(scope, activeCredential, c.f.sessions.management)
	data.exchange = fixtureExchange(c.f.accessControl, &data)
	data.fixtureRestricted(c.f.accessControl)
	data.refusals = fixtureAccessRefusals(c.f.accessControl, scope)
	data.sessions = fixtureSessionEvidence(c.f.accessControl, &data)
	data.nested = fixtureNested(c.f.accessControl, &data)
	data.contention = fixtureContention(c.f.accessControl, &data)
	data.isolation = fixtureIsolation(c.f.accessControl, &data)
	return data
}
