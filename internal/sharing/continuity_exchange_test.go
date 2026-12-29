// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestContinuityExchanges(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	check := func() bool { return trace.matches(d, c, f.f.tree.grant, 77, &r) }
	if !check() {
		t.Fatal("baseline")
	}
	for i := range trace {
		for j := range trace[i].exchanges {
			x := trace[i].exchanges[j]
			trace[i].exchanges[j] = nil
			if check() {
				t.Fatal("missing exchange", i, j)
			}
			trace[i].exchanges[j] = x
			for k := range x.files {
				for _, steps := range []*exchangeTrace{&x.files[k], &x.nested[k].files} {
					for n := range steps {
						a := &steps[n]
						a.checkpoint.elapsedMS++
						if check() {
							t.Fatal("wrong checkpoint", i, j, k, n)
						}
						a.checkpoint.elapsedMS--
					}
				}
				for _, steps := range [][]directoryStep{x.nested[k].setup[:], x.nested[k].cleanup[:]} {
					for n := range steps {
						a := &steps[n]
						a.peer.checkpoint.helper.generation++
						if check() {
							t.Fatal("stale directory", i, j, k, n)
						}
						a.peer.checkpoint.helper.generation--
					}
				}
			}
			for name, change := range map[string]func(*continuityExchange){
				"replay":             func(v *continuityExchange) { *v = *trace[(i+1)%5].exchanges[j] },
				"wrong session pair": func(v *continuityExchange) { *v = *trace[i].exchanges[1-j] },
				"actor":              func(v *continuityExchange) { v.files[0][1].session++ },
				"peer":               func(v *continuityExchange) { v.files[1][0].peer.context++ },
				"peer step":          func(v *continuityExchange) { v.files[0][4].peer.checkpoint.management.generation++ },
				"credential":         func(v *continuityExchange) { v.files[1][2].sample.scope.credentialGeneration-- },
				"append":             func(v *continuityExchange) { v.files[1][2].server.digest[0]++ },
				"rename":             func(v *continuityExchange) { v.files[0][3].oldNameAbsent = false },
				"inheritance":        func(v *continuityExchange) { v.nested[0].files[0].sample.inherited = 0 },
				"timestamp":          func(v *continuityExchange) { v.nested[1].setup[2].peer.state.modifiedNS++ },
				"truncate":           func(v *continuityExchange) { v.nested[1].files[5].observed.size++ },
				"delete":             func(v *continuityExchange) { v.nested[0].files[7].peer.state.absent = false },
				"cleanup":            func(v *continuityExchange) { v.nested[1].cleanup[1].empty = false },
			} {
				bad := *x
				change(&bad)
				trace[i].exchanges[j] = &bad
				if check() {
					t.Fatal(name, i, j)
				}
				trace[i].exchanges[j] = x
			}
		}
	}
	if !check() {
		t.Fatal("restored")
	}
}

func TestContinuityExchangeObjects(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	for _, file := range []exchangeFile{{}, {9999, 0}, {0, 99}, {r.tree[0].id, 55}, {c.target, 55}, c.exchange.files[1], c.nested[0].inner, c.contention.trials[3].file, d.objects[0][0].files[0], d.objects[4][1].nested[0].outer} {
		bad := d
		bad.objects[4][1].nested[1].file = file
		if bad.objectsDistinct(&c, &r.tree, r.inventory) {
			t.Fatal("aliased object", file)
		}
	}
}

func TestContinuityExchangeRecovery(t *testing.T) {
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	requestOutage(f.recoveryFixture)
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[1].exchanges[0].files[1][2].closed = false }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedCollection || f.dir.acks != 0 {
		t.Fatal("incomplete append", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.accessRun != 0 || r.continuityRun != 0 || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("hold", r)
	}
	o, g, s := recoveryCase(t, rotateAccess)
	p, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(p) != accessRotated {
		t.Fatal("rotate")
	}
	requestOutage(g)
	supply = g.checks.during
	g.checks.during = func(v *recoverySamples) {
		supply(v)
		v.continuity[3].exchanges[1].nested[0].cleanup[1].peer.state.absent = false
	}
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedCollection {
		t.Fatal("stale nested directory")
	}
}

func fixtureContinuityObjects(base uint64) continuityObjects {
	file := func(n uint64) exchangeFile { return exchangeFile{base + n, base + n + 1000} }
	return continuityObjects{[2]exchangeFile{file(0), file(1)}, [2]nestedControl{{file(2), file(3), file(4)}, {file(5), file(6), file(7)}}}
}

func fixtureContinuityExchange(c accessControl, r *accessResults, objects continuityObjects, sessions, contexts [2]uint64, step restrictedCheckpoint) *continuityExchange {
	c.exchange.files, c.nested = objects.files, objects.nested
	c.exchange.peer = sessions[1]
	for i := range contexts {
		c.sessions.contexts[i][0] = contexts[i]
	}
	v := accessResults{tree: r.tree, logins: r.logins}
	for i, a := range v.logins {
		if a.service == smbLogin && a.result == authenticatedLogin {
			v.logins[i].session = sessions[0]
		}
	}
	v.exchange = fixtureExchange(c, &v)
	x := &continuityExchange{files: v.exchange.traces, nested: fixtureNested(c, &v)}
	for i := range x.files {
		for _, trace := range []*exchangeTrace{&x.files[i], &x.nested[i].files} {
			for j := range trace {
				trace[j].checkpoint, trace[j].peer.checkpoint = step, step
			}
		}
		for _, rows := range [][]directoryStep{x.nested[i].setup[:], x.nested[i].cleanup[:]} {
			for j := range rows {
				rows[j].checkpoint, rows[j].peer.checkpoint = step, step
			}
		}
	}
	return x
}

func TestContinuityExchangePrecision(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	for _, precision := range []clientPrecision{{0, 1}, {1, 0}, {1, 1_000_000_001}} {
		c.exchange.precision = precision
		if trace.matches(d, c, f.f.tree.grant, 77, &r) {
			t.Fatal("invalid precision", precision)
		}
	}
}
