// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureNestedControl() [2]nestedControl {
	return [2]nestedControl{
		{exchangeFile{701, 801}, exchangeFile{702, 802}, exchangeFile{703, 803}},
		{exchangeFile{711, 811}, exchangeFile{712, 812}, exchangeFile{713, 813}},
	}
}

func fixtureNested(c accessControl, r *accessResults) [2]nestedTrace {
	var traces [2]nestedTrace
	var root, dir accessSample
	for _, s := range r.tree {
		if s.kind == directorySample {
			if s.parent == 0 {
				root = s
			} else {
				dir = s
			}
		}
	}
	for i, b := range c.nested {
		outer := dir
		outer.id, outer.generation, outer.parent, outer.parentGeneration = b.outer.id, b.outer.generation, root.id, root.generation
		inner := dir
		inner.id, inner.generation, inner.parent, inner.parentGeneration = b.inner.id, b.inner.generation, b.outer.id, b.outer.generation
		folder := []string{"équipe east", "équipe west"}[i]
		old, renamed := folder+"/first child", folder+"/second child"
		for j, op := range []directoryOperation{makeDirectory, makeDirectory, moveDirectory, findDirectory, dropDirectory, dropDirectory} {
			actor := i
			if j == 2 || j == 4 {
				actor = 1 - i
			}
			who := r.exchange.logins[actor]
			s := inner
			if j == 0 || j == 5 {
				s = outer
			}
			requested := []string{folder, old, old, renamed, renamed, folder}[j]
			step := directoryStep{operation: op, sample: s, client: who.client, session: who.login.session, requested: requested, empty: true, closed: true, success: true, destinationFree: j < 3, oldNameAbsent: j == 2 || j >= 4}
			if j == 2 {
				step.destination = renamed
			}
			ns := uint64(1345678912)
			if j == 0 {
				ns = 1123456789
			}
			name := []string{folder, old, renamed, renamed, "", ""}[j]
			step.server = directoryView{name, ns, false}
			if j >= 4 {
				step.server = directoryView{absent: true}
			}
			step.observed = step.server
			if q := c.exchange.precision[actor]; q > 0 {
				step.observed.modifiedNS = step.server.modifiedNS / q * q
			}
			step.peer = peerDirectory{peerObservation: fixturePeer(c, r.exchange.logins, 1-actor, step.sample, step.requested, step.oldNameAbsent), operation: op, state: step.server}
			if q := c.exchange.precision[1-actor]; q != 0 {
				step.peer.state.modifiedNS = step.server.modifiedNS / q * q
			}
			if j < 4 {
				traces[i].setup[j] = step
			} else {
				traces[i].cleanup[j-4] = step
			}
		}
		traces[i].files = r.exchange.traces[i]
		for j := range traces[i].files {
			a := &traces[i].files[j]
			a.directory = renamed
			a.sample.id, a.sample.generation = b.file.id, b.file.generation
			a.sample.parent, a.sample.parentGeneration = b.inner.id, b.inner.generation
			a.peer.sample = a.sample
			a.peer.directory = renamed
		}
	}
	return traces
}

func TestNestedDirectoryLifecycle(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	good, _ := c.results()
	verify := func(v accessResults) bool {
		return p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { return v, true })
	}
	slices.Reverse(good.tree[:])
	if !verify(good) {
		t.Fatal("complete nested exchange")
	}
	for i, trace := range good.nested {
		for j := range trace.setup {
			bad := good
			bad.nested[i].setup[j] = directoryStep{}
			if verify(bad) {
				t.Fatal("missing setup", i, j)
			}
		}
		for j := range trace.files {
			bad := good
			bad.nested[i].files[j] = exchangeStep{}
			if verify(bad) {
				t.Fatal("missing file operation", i, j)
			}
		}
		for j := range trace.cleanup {
			bad := good
			bad.nested[i].cleanup[j] = directoryStep{}
			if verify(bad) {
				t.Fatal("missing cleanup", i, j)
			}
		}
		for n, alter := range []func(*nestedTrace){
			func(x *nestedTrace) { x.setup[0].sample.parentGeneration++ },
			func(x *nestedTrace) { x.setup[0].sample.ownerUID++ },
			func(x *nestedTrace) { x.setup[0].sample.inherited = 0 },
			func(x *nestedTrace) { x.setup[0].destinationFree = false },
			func(x *nestedTrace) { x.setup[1].sample.parent = x.setup[0].sample.parent },
			func(x *nestedTrace) { x.setup[1].sample.checks.grantee.allowed |= editACL },
			func(x *nestedTrace) { x.setup[1].sample.scope.run++ },
			func(x *nestedTrace) { x.setup[1].sample.guest = listDir },
			func(x *nestedTrace) { x.setup[2].client = x.setup[0].client },
			func(x *nestedTrace) { x.setup[2].destinationFree = false },
			func(x *nestedTrace) { x.setup[2].destination = "../second child" },
			func(x *nestedTrace) { x.setup[2].oldNameAbsent = false },
			func(x *nestedTrace) { x.setup[2].server.modifiedNS++ },
			func(x *nestedTrace) { x.setup[3].observed.name = x.setup[1].requested },
			func(x *nestedTrace) { x.setup[3].observed.modifiedNS++ },
			func(x *nestedTrace) { x.setup[3].session++ },
			func(x *nestedTrace) { x.files[0].sample.parentGeneration++ },
			func(x *nestedTrace) { x.files[1].directory = x.setup[1].requested },
			func(x *nestedTrace) { x.files[2].sample.ownerUID++ },
			func(x *nestedTrace) { x.files[3].observed.name = "alias" },
			func(x *nestedTrace) { x.files[4].observed.digest[0]++ },
			func(x *nestedTrace) { x.files[5].server.modifiedNS = 0 },
			func(x *nestedTrace) { x.files[6].sample.scope.credentialGeneration++ },
			func(x *nestedTrace) { x.files[7].server.absent = false },
			func(x *nestedTrace) { x.cleanup[0].empty = false },
			func(x *nestedTrace) { x.cleanup[0].observed.absent = false },
			func(x *nestedTrace) { x.cleanup[1].server.absent = false },
			func(x *nestedTrace) { x.cleanup[1].closed = false },
			func(x *nestedTrace) { slices.Reverse(x.cleanup[:]) },
		} {
			bad := good
			alter(&bad.nested[i])
			if verify(bad) {
				t.Fatal("accepted nested drift", i, n)
			}
		}
	}
}

func TestNestedDirectoryControls(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	for name, alter := range map[string]func(*accessControl){
		"name collision": func(c *accessControl) { c.denial.name = "ÉQUIPE WEST" },
		"missing":        func(c *accessControl) { c.nested[1].inner.id = 0 },
		"no generation":  func(c *accessControl) { c.nested[0].outer.generation = 0 },
		"root":           func(c *accessControl) { c.nested[0].inner.id = 10 },
		"restricted":     func(c *accessControl) { c.nested[0].file.id = c.target },
		"ordinary":       func(c *accessControl) { c.nested[1].file = c.exchange.files[0] },
		"lock":           func(c *accessControl) { c.nested[0].outer = c.contention.trials[7].file },
		"self":           func(c *accessControl) { c.nested[0].inner = c.nested[0].outer },
		"other client":   func(c *accessControl) { c.nested[1].file.id = c.nested[0].inner.id },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			alter(&c.f.accessControl)
			c.attempts[0].name = c.f.denial.name
			if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
				t.Fatal("object alias")
			}
		})
	}
}

func TestNestedDirectoryRecovery(t *testing.T) {
	_, f, s := recoveryCase(t, rotateAccess)
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	op := owner.start(c, src).installations[42].operator
	preview, ok := op.review(rotateAccess, 10, s)
	if !ok || op.confirm(preview) != accessRotated {
		t.Fatal("rotation")
	}
	c.pins[0].head = d.pin
	if got := owner.reconcileAll(c); got.blocked || got.reports[42].accessRun != 78 {
		t.Fatal("rotated exchange", got)
	}
	f.checks.during = func(v *recoverySamples) { v.results.nested[1].setup[2].sample.scope.credentialGeneration-- }
	got := owner.reconcileAll(c)
	r := got.reports[42]
	if got.blocked || !got.possibleExposure || r.accessRun != 0 || r.failure != (suspensionDetail{failedExchange, 79}) {
		t.Fatal("old credential", got)
	}
	o, f, s := recoveryCase(t, removeAccess)
	pending, ok := o.review(removeAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	f.checks.during = func(v *recoverySamples) { v.results.nested[0].cleanup[0].empty = false }
	if r, ok := o.reconcile(); !ok || !r.blocked || o.confirm(pending) != accessRefused || f.calls != 0 {
		t.Fatal("stale approval", r)
	}
	if r, ok := f.restart(t).reconcile(); !ok || r.failure.Check != failedExchange || f.checks.reads != 1 {
		t.Fatal("lost hold", r)
	}
	_, f, _ = recoveryCase(t, rotateAccess)
	f.checks.during = func(v *recoverySamples) { v.results.nested[0].files[4].sample.parent++ }
	c, src, _, _ = startupCase(f)
	if result := new(operationOwner).start(c, src); result.blocked || result.installations[42].report.failure.Check != failedExchange {
		t.Fatal("wrong parent", result)
	}
}

func TestNestedDirectoryVisibility(t *testing.T) {
	c := newStricterCase(t)
	v, _ := c.results()
	control := c.f.accessControl
	control.exchange.precision[0] = 0
	if v.nestedMatches(control) {
		t.Fatal("unmeasured precision")
	}
	v.exchange.traces[0][0].directory = v.nested[0].setup[3].requested
	if v.exchanged(c.f.accessControl) {
		t.Fatal("ordinary exchange redirected")
	}
	v, _ = c.results()
	a := &v.nested[0].setup[0]
	a.server.modifiedNS = 1_900_000_000
	a.observed.modifiedNS = a.server.modifiedNS
	if v.nestedMatches(c.f.accessControl) {
		t.Fatal("child predates parent")
	}
}
