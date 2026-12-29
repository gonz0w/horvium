// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestNonmemberApproval(t *testing.T) {
	for name, change := range map[string]func(*nonmemberControl){
		"group generation": func(n *nonmemberControl) { n.generations[1]++ },
		"absent":           func(n *nonmemberControl) { *n = nonmemberControl{} },
		"member":           func(n *nonmemberControl) { n.user = syntheticGrant().user },
		"alias":            func(n *nonmemberControl) { n.user.name = "Reader" },
		"uid":              func(n *nonmemberControl) { n.user.uid = 1001 },
		"sid":              func(n *nonmemberControl) { n.user.sid.rid = 1101 },
		"generation":       func(n *nonmemberControl) { n.user.generation++ },
		"credential":       func(n *nonmemberControl) { n.credential++ },
		"membership":       func(n *nonmemberControl) { n.membership++ },
		"primary":          func(n *nonmemberControl) { n.primary = 3002 },
		"dedicated":        func(n *nonmemberControl) { n.groups[0] = 2001 },
		"missing":          func(n *nonmemberControl) { n.groups[1] = 0; n.count-- },
		"tail":             func(n *nonmemberControl) { n.groups[maxGroups-1] = 1 },
		"order":            func(n *nonmemberControl) { n.groups[0], n.groups[1] = n.groups[1], n.groups[0] },
		"count":            func(n *nonmemberControl) { n.count = maxGroups + 1 },
	} {
		for _, action := range []localAction{rotateAccess, removeAccess} {
			o, f, s := operatorCase(t, action)
			change(&f.approved.control.denial.nonmember)
			change(&f.request.access.nonmember)
			if _, ok := o.review(action, 10, s); ok || f.store.writes != 3 {
				t.Fatal(name, action)
			}
		}
	}
}

func TestNonmemberDenials(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	check := func() failedCheck { return r.failure(f.f.tree.grant, 77, f.f.accessControl, f.e) }
	for i := range r.denials {
		a := &r.denials[i]
		a.effective.guest = true
		if check() != failedDenials {
			t.Fatal("denial", i)
		}
		a.effective.guest = false
	}
	f.e.members.supplementary = f.e.members.supplementary[:2]
	if check() != failedDenials {
		t.Fatal("unreported membership change")
	}
}

func TestNonmemberLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.duringCutover = func(v *cutoverProof) { v.access.sessions[1].effective.credential++ }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile {
		t.Fatal("cutover")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(v *recoverySamples) { v.results.sessions[3].effective.administrator = true }
	got := owner.auditAccess(c, nil)
	if !got.possibleExposure || got.reports[42].failure.Check != failedLogin || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || r.failure.Check != failedLogin || op.confirm(preview) != accessRefused || f.retiredCalls != 0 {
		t.Fatal("suspension", r)
	}
	_, m := removalWorkflowCase(t)
	v := &m.evidence
	old := v.activity[0].baseline(m.request.target, &m.request.baseline)
	if !v.accessVerified(&m.request, old) {
		t.Fatal("baseline")
	}
	for i := range v.access {
		for j := range v.access[i].logins {
			a := &v.access[i].logins[j].outsider.effective
			a.context++
			if v.accessVerified(&m.request, old) {
				t.Fatal("login", i, j)
			}
			a.context--
		}
		for j := range v.access[i].attempts {
			a := &v.access[i].attempts[j].effective
			a.run++
			if v.accessVerified(&m.request, old) {
				t.Fatal("attempt", i, j)
			}
			a.run--
		}
	}
	o, g := completedRemoval(t)
	g.removed.control = func(c *removedControls) { c.request.access.nonmember.user.generation++ }
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || g.removed.reads != 0 {
		t.Fatal("unverified controls", r)
	}
	g.removed.control = nil
	g.removed.sample = func(v *removedSamples) { v.access.logins[1].outsider.effective.run-- }
	if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || g.removed.reads != 1 {
		t.Fatal("stale login", r)
	}
}

func fixtureNonmember() nonmemberControl {
	return nonmemberControl{history: retirementReview{revision: 1}, groupDigest: assignmentDigest(3001, []groupRef{{"archive", 3001, 9}, {"photos", 3002, 10}}), nonmemberAssignment: nonmemberAssignment{generations: [maxGroups]uint64{9, 10}, user: account{"visitor", 1002, 8, localSID{[3]uint32{1, 2, 3}, 1202}}, primary: 3001, groups: [maxGroups]uint32{3001, 3002}, count: 2, membership: 3, credential: 4}}
}

func fixtureVisitor(s sampleScope, client, session, context uint64) sessionIdentity {
	return sessionIdentity{user: fixtureNonmember().user, primary: 3001, groups: [maxGroups]uint32{3001, 3002}, count: 2, membership: 3, credential: 4, epoch: s.epoch, run: s.run, client: client, session: session, context: context, complete: true, fresh: true}
}

func addVisitor(m *membershipInventory) {
	m.users = append(m.users, resolvedUser{name: "visitor", uid: 1002, generation: 8, primary: 3001, enabled: true, fileOnly: true, shell: "/usr/sbin/nologin"})
	m.supplementary = append(m.supplementary, membershipEdge{1002, 3002})
}

func addVisitorMapping(h *smbInventory) {
	u := fixtureNonmember().user
	h.mappings = append(h.mappings, smbMapping{u, true})
	h.active = append(h.active, activeBinding{credential{u, 4, true, true}, 23})
}

func TestNonmemberInventory(t *testing.T) {
	for _, change := range []func(*smbInventory){
		func(h *smbInventory) { h.active = h.active[:1]; h.mappings = h.mappings[:1] },
		func(h *smbInventory) { h.active[1].binding.generation++ },
		func(h *smbInventory) { h.active = h.active[:1]; h.mappings[1].enabled = false },
	} {
		p, f, s := completedLocal(t, true)
		f.target.current.contents = populatedTree
		f.adjustMappings = change
		c := newStricterCase(t)
		if got := p.accessFailure(9, s, 77, c.f.accessControl, c.results); got != failedDenials {
			t.Fatal("contradictory account", got)
		}
	}
	f := newStricterCase(t)
	n := fixtureNonmember()
	m := f.e.members
	for i := 2; i < maxGroups; i++ {
		gid := uint32(4000 + i)
		n.groups[i] = gid
		n.generations[i] = uint64(i + 10)
		m.groups = append(m.groups, groupRef{gid: gid, generation: n.generations[i]})
		n.count++
		m.supplementary = append(m.supplementary, membershipEdge{n.user.uid, gid})
	}
	scope := f.f.tree.grant.sampleScope(77)
	if !n.matches(scope, m, f.e.mappings.active) {
		t.Fatal("full group set")
	}
	m.supplementary = append(m.supplementary, membershipEdge{n.user.uid, 5000})
	if n.matches(scope, m, f.e.mappings.active) {
		t.Fatal("surplus group")
	}
}
