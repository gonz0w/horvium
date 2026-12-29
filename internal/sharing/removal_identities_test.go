// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func (b *removalBackend) supplyIdentities() {
	e := &b.evidence
	e.members = b.members
	e.members.revision = b.revision
	e.members.users = slices.Clone(b.members.users)
	e.members.groups = slices.Clone(b.members.groups)
	e.members.supplementary = slices.Clone(b.members.supplementary)
	e.roles = fixtureRoles(b.localFixture)
	e.roles.epoch = e.scope.epoch
	e.ids = fixtureIdentifiers()
	e.nonmemberIDs = fixtureVisitorIDs()
	for i, a := range e.activity {
		members, ok := e.members.snapshot()
		if !ok {
			panic("invalid membership fixture")
		}
		roles := fixtureRoles(b.localFixture)
		roles.epoch = a.scope.epoch
		e.identities[i] = withdrawalIdentity{scope: a.scope, stage: a.stage, members: members, roles: roles, visitorRoles: fixtureVisitorRoles(a.scope.epoch), ids: fixtureIdentifiers(), visitorIDs: fixtureVisitorIDs()}
	}
}

func TestRemovalIdentityPreservation(t *testing.T) {
	for name, change := range map[string]func(*removalIdentities){
		"missing":            func(x *removalIdentities) { x.members.complete = false },
		"foreign":            func(x *removalIdentities) { x.members.local = false },
		"revision":           func(x *removalIdentities) { x.members.revision++ },
		"other enabled":      func(x *removalIdentities) { x.members.users[1].enabled = false },
		"shell":              func(x *removalIdentities) { x.members.users[1].shell = "/bin/sh" },
		"changed account":    func(x *removalIdentities) { x.members.users[1].generation++ },
		"hidden primary":     func(x *removalIdentities) { x.members.users[1].primary = 2001 },
		"lost edge":          func(x *removalIdentities) { x.members.supplementary = x.members.supplementary[:2] },
		"duplicate":          func(x *removalIdentities) { x.members.supplementary[2] = x.members.supplementary[1] },
		"new group":          func(x *removalIdentities) { x.members.groups = append(x.members.groups, groupRef{"extra", 4001, 1}) },
		"reused SID":         func(x *removalIdentities) { x.ids.assignments[1].state = retiredID },
		"restorable":         func(x *removalIdentities) { x.ids.restorable.complete = false },
		"new reference":      func(x *removalIdentities) { x.ids.files.rows = []identifierReference{{idKey{uid: 1001}, 7, 1}} },
		"role epoch":         func(x *removalIdentities) { x.roles.epoch.incarnation-- },
		"privilege revision": func(x *removalIdentities) { x.roles.revision++ },
		"inherited":          func(x *removalIdentities) { nestedRoles(&x.roles, 2, sambaAdmin) },
		"direct": func(x *removalIdentities) {
			x.roles.principals[0].granted = managementAccess
			x.roles.principals[0].denied &^= managementAccess
		},
		"enabled":        func(x *removalIdentities) { x.finalDisposition.inventory.mappings[0].enabled = true },
		"lost unrelated": func(x *removalIdentities) { x.finalDisposition.inventory.active = nil },
		"replacement":    func(x *removalIdentities) { x.finalDisposition.inventory.active[0].binding.generation++ },
		"mixed scope":    func(x *removalIdentities) { x.finalDisposition.scope.run-- },
	} {
		t.Run(name, func(t *testing.T) {
			p, b := removalWorkflowCase(t)
			includeOther(b)
			change(&b.evidence.removalIdentities)
			if p.removeLocal(b.request) != removalUncertain || b.store.writes != 4 || b.lifecycle.phase != reconcile {
				t.Fatal("reported completion")
			}
			o, f, s := recoveryCase(t, removeAccess)
			includeOther(f.removalBackend)
			preview, ok := o.review(removeAccess, 10, s)
			if !ok || o.confirm(preview) != accessRemoved {
				t.Fatal("setup")
			}
			f.removed.sample = func(v *removedSamples) { change(&v.identities) }
			writes := f.store.writes
			got, ok := f.restart(t).reconcile()
			if !ok || !got.possibleExposure || !got.blocked || got.removalRun != 0 || got.phase != "removed" || f.store.writes != writes || f.calls != 1 {
				t.Fatal("missed exposure", got)
			}
		})
	}
}

func TestRemovalIdentityPins(t *testing.T) {
	for name, change := range map[string]func(*removedControls){
		"incomplete":       func(c *removedControls) { c.members.complete = false },
		"wrong groups":     func(c *removedControls) { c.members.supplementary = c.members.supplementary[1:] },
		"mixed epoch":      func(c *removedControls) { c.mappings.epoch.operation++ },
		"stale credential": func(c *removedControls) { c.mappings.active[0].binding.generation-- },
		"disabled":         func(c *removedControls) { c.mappings.mappings[0].enabled = false },
	} {
		t.Run(name, func(t *testing.T) {
			o, f := completedRemoval(t)
			f.removed.control = change
			r, ok := o.reconcile()
			if !ok || !r.possibleExposure || r.removalRun != 0 || f.removed.reads != 0 {
				t.Fatal("invalid baseline", r)
			}
		})
	}
}

func TestRemovalIdentityContinuity(t *testing.T) {
	o, f, s := recoveryCase(t, removeAccess)
	includeOther(f.removalBackend)
	e := &f.evidence
	slices.Reverse(e.members.users)
	slices.Reverse(e.members.groups)
	slices.Reverse(e.members.supplementary)
	slices.Reverse(e.finalDisposition.inventory.mappings)
	e.finalDisposition.inventory.active[0].label = 91
	f.adjustRoles = func(h *roleInventory) { nestedRoles(h, 0, 0) }
	for i := range e.identities {
		nestedRoles(&e.identities[i].roles, 0, 0)
	}
	nestedRoles(&e.roles, 0, 0)
	slices.Reverse(e.roles.links)
	preview, ok := o.review(removeAccess, 10, s)
	if !ok || o.confirm(preview) != accessRemoved {
		t.Fatal("reordering")
	}
	c, src, d, _ := startupCase(f)
	var owner operationOwner
	start := owner.start(c, src)
	if start.blocked || start.possibleExposure || start.installations[42].report.removalRun == 0 {
		t.Fatal("startup")
	}
	f.removed.sample = func(v *removedSamples) { v.identities.finalDisposition.inventory.mappings[2].enabled = true }
	live := owner.reconcileAll(c)
	if live.blocked || !live.possibleExposure || live.reports[42].removalRun != 0 || d.events != "" {
		t.Fatal("live reactivation")
	}
}

func TestRemovalIdentityCallbacks(t *testing.T) {
	_, b := removalWorkflowCase(t)
	source := finalRemovalSource{b, func() { b.evidence.members.users[1].generation++ }}
	p, ok := openLocalPermissions(source, b.store, 42, b.store.head())
	if !ok || p.removeLocal(b.request) != removalUncertain || b.store.writes != 4 {
		t.Fatal("final callback drift")
	}
	o, f := completedRemoval(t)
	f.removed.sample = func(v *removedSamples) {
		f.members.users[1].generation++
		v.identities.members.users[1].generation++
	}
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 {
		t.Fatal("changed pin", r)
	}
}

func TestRemovalIdentityDriftAfterIntent(t *testing.T) {
	p, b := removalWorkflowCase(t)
	b.localFixture.during = func(int) {
		if b.store.writes == 4 {
			b.members.users[1].fileOnly = true
			b.evidence.members.users[1].fileOnly = true
		}
	}
	if p.removeLocal(b.request) != removalUncertain || b.calls != 0 || b.store.writes != 4 {
		t.Fatal("withdrew after unrelated account drift")
	}
}
