// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestContinuityIdentity(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	for _, step := range trace {
		nestedRoles(&step.identity.roles, 0, 0)
	}
	check := func() bool { return trace.matches(d, c, f.f.tree.grant, 77, &r) }
	for i := range trace {
		h := trace[i].identity
		slices.Reverse(h.members.users)
		slices.Reverse(h.members.groups)
		slices.Reverse(h.members.supplementary)
		slices.Reverse(h.mappings.mappings)
		slices.Reverse(h.mappings.active)
		h.mappings.active[0].label += uint64(i + 1)
		slices.Reverse(h.roles.roles)
		slices.Reverse(h.roles.links)
		if !check() {
			t.Fatal("independent order and labels", i)
		}
		for name, change := range map[string]func(*continuityIdentity){
			"run":        func(x *continuityIdentity) { x.scope.run++ },
			"helper":     func(x *continuityIdentity) { x.checkpoint.helper.generation++ },
			"management": func(x *continuityIdentity) { x.checkpoint.management.state = 0 },
			"time":       func(x *continuityIdentity) { x.checkpoint.elapsedMS++ },
			"primary":    func(x *continuityIdentity) { x.members.users[1].primary = 2001 },
			"membership": func(x *continuityIdentity) {
				x.members.supplementary = append(x.members.supplementary, membershipEdge{1002, 2001})
			},
			"unrelated": func(x *continuityIdentity) { x.members.users[1].generation++ },
			"extra mapping": func(x *continuityIdentity) {
				u := account{"other", 1010, 4, x.scope.subject.sid}
				u.sid.rid += 100
				x.mappings.mappings = append(x.mappings.mappings, smbMapping{u, false})
			},
			"binding":           func(x *continuityIdentity) { x.mappings.active[1].binding.generation++ },
			"duplicate label":   func(x *continuityIdentity) { x.mappings.active[1].label = x.mappings.active[0].label },
			"directory":         func(x *continuityIdentity) { x.records.complete = false },
			"dedicated":         func(x *continuityIdentity) { x.records.passwd += "extra:*:1900:2001::/:/usr/sbin/nologin\n" },
			"reverse":           func(x *continuityIdentity) { x.file.byUID.generation++ },
			"group":             func(x *continuityIdentity) { x.visitor.groupIDs[1].generation++ },
			"disabled":          func(x *continuityIdentity) { x.file.sambaName.enabled = false; x.file.sambaSID = x.file.sambaName },
			"epoch":             func(x *continuityIdentity) { x.visitor.sambaSID.epoch.incarnation++ },
			"role assignment":   func(x *continuityIdentity) { x.roles.links = x.roles.links[1:] },
			"privilege":         func(x *continuityIdentity) { nestedRoles(&x.roles, 2, managementAccess) },
			"visitor privilege": func(x *continuityIdentity) { nestedRoles(&x.visitorRoles, 1, helperAccess) },
			"history":           func(x *continuityIdentity) { x.ids.files.complete = false },
			"visitor history":   func(x *continuityIdentity) { x.visitorIDs.assignments[0].state = retiredID },
		} {
			bad := fixtureContinuityIdentity(h.scope, h.checkpoint)
			nestedRoles(&bad.roles, 0, 0)
			change(bad)
			trace[i].identity = bad
			if check() {
				t.Fatal(name, i)
			}
		}
		trace[i].identity = nil
		if check() {
			t.Fatal("missing", i)
		}
		trace[i].identity = h
	}
	if !check() {
		t.Fatal("restored")
	}
}

func TestContinuityIdentityRecovery(t *testing.T) {
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	requestOutage(f.recoveryFixture)
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) { supply(v); v.continuity[1].identity.members.users[1].primary = 2001 }
	got := owner.auditAccess(c, nil)
	if got.blocked || !got.possibleExposure || got.reports[42].failure.Check != failedCollection || f.dir.acks != 0 {
		t.Fatal("transient membership", got)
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
	if r, ok := o.reconcile(); !ok || r.continuityRun == 0 || r.phase != "rotated" {
		t.Fatal("valid successor", r)
	}
	supply = g.checks.during
	g.checks.during = func(v *recoverySamples) {
		supply(v)
		x := v.continuity[3].identity
		x.file.sambaName.credentialGeneration--
		x.file.sambaSID = x.file.sambaName
	}
	catalog, src, _, _ := startupCase(g)
	start := new(operationOwner).start(catalog, src)
	if start.blocked || !start.possibleExposure || start.installations[42].report.failure.Check != failedCollection {
		t.Fatal("old credential")
	}
}

func fixtureContinuityIdentity(s sampleScope, step restrictedCheckpoint) *continuityIdentity {
	m := membershipFixture()
	m.revision = 3
	addVisitor(&m)
	binding := credential{s.subject, s.credentialGeneration, true, true}
	h := smbInventory{complete: true, local: true, membership: 3, epoch: s.epoch, mappings: []smbMapping{{s.subject, true}}, active: []activeBinding{{binding, 1}}}
	addVisitorMapping(&h)
	file := fixtureDirectoryEvidence(s.epoch, true, s.credentialGeneration)
	file.sambaName.enabled, file.sambaName.credentialActive = true, true
	file.sambaSID = file.sambaName
	p := multiGroup().roles.privileges()
	return &continuityIdentity{scope: s, checkpoint: step, members: m, mappings: h, records: fixturePublicAccounts(), file: file, visitor: fixtureDirectoryEvidence(s.epoch, false, 4),
		roles: roleInventory{revision: p.revision, complete: true, membership: 3, epoch: s.epoch, principals: p.rows}, visitorRoles: fixtureVisitorRoles(s.epoch),
		ids: fixtureIdentifiers(), visitorIDs: fixtureVisitorIDs()}
}

func TestContinuityIdentityBeforeAuthorityCallback(t *testing.T) {
	o, f, s := recoveryCase(t, rotateAccess)
	requestOutage(f)
	supply := f.checks.during
	var borrowed *continuityIdentity
	f.checks.during = func(v *recoverySamples) {
		supply(v)
		borrowed = v.continuity[1].identity
		borrowed.members.complete = false
	}
	repaired := false
	authorized := func() bool {
		if borrowed != nil {
			borrowed.members.complete = true
			repaired = true
		}
		return true
	}
	r := recoveryReport{operation: 9, selection: s}
	if got := o.checkAccess(&r, initialAccessGrant(t, o), nil, authorized); !repaired || got.Check != failedCollection || r.continuityRun != 0 || r.accessRun != 0 {
		t.Fatal("callback masked incomplete inventory", got, repaired)
	}
}
