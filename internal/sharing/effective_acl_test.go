// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func fixtureEvaluation(i permissionIntent, revision uint64, a rootACL, epoch serviceEpoch) aclEvaluation {
	e := aclEvaluation{assignment: i, membership: revision, location: a.location, profile: a.profile, generation: a.generation, epoch: epoch, complete: true}
	n := 0
	for _, object := range []aclObject{aclRoot, aclDirectory, aclFile} {
		ops := []rights{listDir, traverse, createFile, createDir, removeChild, renameChild}
		allowed := a.childDirs
		switch object {
		case aclRoot:
			ops = append(ops, removeRoot)
			allowed = a.root
		case aclFile:
			ops = []rights{readFile, writeFile, truncateFile, basicAttributes, executeFile}
			allowed = a.childFiles
		}
		ops = append(ops, editACL, transferOwnership, delegateAccess)
		for _, who := range []aclPrincipal{aclUser, aclGroup, aclGuest, aclOther} {
			for _, op := range ops {
				result := aclDenied
				if (who == aclUser || who == aclGroup) && allowed&op != 0 {
					result = aclAllowed
				}
				e.rows[n] = aclDecision{object, who, op, result}
				n++
			}
		}
	}
	return e
}

func TestEffectiveACLDecisions(t *testing.T) {
	f, _ := localCase()
	for _, a := range []rootACL{f.binding.acl, syntheticGrant().acl} {
		e := fixtureEvaluation(f.registration, f.revision, a, f.lifecycle.epoch())
		check := func() bool { return e.matches(f.registration, f.revision, a, f.lifecycle.epoch()) }
		slices.Reverse(e.rows[:])
		if !check() {
			t.Fatal("reordered decisions")
		}
		for i, d := range e.rows {
			for _, bad := range []aclDecision{{}, e.rows[(i+1)%len(e.rows)], {d.object, d.who, d.op, 0}, {d.object, d.who, d.op, 99}, {d.object, d.who, d.op | 1<<15, d.result}, {d.object, d.who, d.op, aclAllowed + aclDenied - d.result}} {
				e.rows[i] = bad
				if check() {
					t.Fatal("accepted missing, repeated or conflicting decision", i, bad)
				}
			}
			e.rows[i] = d
		}
	}
}

func TestEffectiveACLSelection(t *testing.T) {
	for name, change := range map[string]func(*aclEvaluation){
		"incomplete":        func(e *aclEvaluation) { e.complete = false },
		"replacement":       func(e *aclEvaluation) { e.assignment.user.generation++ },
		"group":             func(e *aclEvaluation) { e.assignment.group.gid++ },
		"enrollment":        func(e *aclEvaluation) { e.assignment.target.revision++ },
		"membership":        func(e *aclEvaluation) { e.membership++ },
		"held root":         func(e *aclEvaluation) { e.location.rootGeneration++ },
		"mount":             func(e *aclEvaluation) { e.location.mount++ },
		"profile":           func(e *aclEvaluation) { e.profile.revision++ },
		"generation":        func(e *aclEvaluation) { e.generation++ },
		"incarnation":       func(e *aclEvaluation) { e.epoch.incarnation++ },
		"combined":          func(e *aclEvaluation) { e.rows[0].op = listDir | traverse },
		"wrong object":      func(e *aclEvaluation) { e.rows[0].object = aclFile },
		"unknown principal": func(e *aclEvaluation) { e.rows[0].who = 99 },
		"extra rights":      func(e *aclEvaluation) { e.rows[0].result = aclAllowed },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := operatorCase(t, prepareAccess)
			f.alterACL = change
			if _, ok := o.review(prepareAccess, 10, s); ok || f.steps != "" || f.store.writes != 0 {
				t.Fatal("unverified reservation")
			}
		})
	}
}

func TestEffectiveACLPreparation(t *testing.T) {
	for _, at := range []int{2, 3, 4} {
		o, f, s := recoveryCase(t, prepareAccess)
		r, ok := o.review(prepareAccess, 10, s)
		if !ok {
			t.Fatal("preview")
		}
		f.alterACL = func(e *aclEvaluation) {
			if f.reads == at {
				e.rows[0].result = 0
			}
		}
		outcome := o.confirm(r)
		if at == 2 {
			if outcome != accessRefused || f.steps != "" || f.store.writes != 1 {
				t.Fatal("pre-intent drift")
			}
			continue
		}
		if outcome != accessUncertain || f.store.writes != 2 || (f.steps == "W") != (at == 4) {
			t.Fatal("unsafe application", at)
		}
		f.alterACL = func(e *aclEvaluation) { e.generation++ }
		if report, ok := f.restart(t).reconcile(); !ok || !report.blocked || report.finding != permissionUnknown {
			t.Fatal("stale inspection")
		}
	}
}

func TestEffectiveACLLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	old := b.lifecycle.epoch()
	b.afterReplacement = func() { b.alterACL = func(e *aclEvaluation) { e.epoch = old } }
	if p.rotateLocal(b.approved) != rotationUncertain || b.store.writes != 4 {
		t.Fatal("accepted previous incarnation")
	}
	o, f, _ := recoveryCase(t, rotateAccess)
	f.alterACL = func(e *aclEvaluation) {
		for i, d := range e.rows {
			if d.object == aclFile && d.who == aclUser && d.op == editACL {
				e.rows[i].result = aclAllowed
			}
		}
	}
	if r, ok := o.reconcile(); !ok || r.phase != "suspended" || !r.possibleExposure || f.checks.reads != 0 {
		t.Fatal("creator privileges ignored")
	}
}

func TestEffectiveACLWithdrawal(t *testing.T) {
	for _, object := range []aclObject{aclRoot, aclDirectory, aclFile} {
		for _, who := range []aclPrincipal{aclUser, aclGroup, aclGuest, aclOther} {
			p, b := removalWorkflowCase(t)
			e := &b.evidence.evaluation
			for i, d := range e.rows {
				if d.object == object && d.who == who {
					e.rows[i].result = aclAllowed
					break
				}
			}
			if p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
				t.Fatal("accepted residual access", object, who)
			}
			b.checkBlocked(t)
		}
	}
}

func TestEffectiveACLUnsafeAgreement(t *testing.T) {
	for _, change := range []func(*rootACL){
		func(a *rootACL) { a.root |= removeRoot },
		func(a *rootACL) { a.childDirs |= delegateAccess },
		func(a *rootACL) { a.childFiles |= executeFile },
		func(a *rootACL) { a.childFiles = 0 },
	} {
		f, _ := localCase()
		a := syntheticGrant().acl
		change(&a)
		e := fixtureEvaluation(f.registration, f.revision, a, f.lifecycle.epoch())
		if e.matches(f.registration, f.revision, a, f.lifecycle.epoch()) {
			t.Fatal("unsafe agreement")
		}
	}
}

func TestEffectiveACLRemovalScope(t *testing.T) {
	for _, change := range []func(*aclEvaluation){
		func(e *aclEvaluation) { e.epoch.incarnation-- },
		func(e *aclEvaluation) { e.epoch.operation-- },
		func(e *aclEvaluation) { e.generation-- },
		func(e *aclEvaluation) { e.membership++ },
		func(e *aclEvaluation) { e.assignment.user.sid.rid++ },
		func(e *aclEvaluation) { e.location.rootGeneration++ },
	} {
		p, b := removalWorkflowCase(t)
		change(&b.evidence.evaluation)
		if p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
			t.Fatal("stale removal evidence")
		}
	}
}
