// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

func fixturePublicAccounts() publicRecords {
	return publicRecords{complete: true, passwd: "reader:*:1001:2001::/nonexistent:/usr/sbin/nologin\nvisitor:*:1002:3001::/nonexistent:/usr/sbin/nologin\n", group: "files:*:2001:\narchive:*:3001:reader\nphotos:*:3002:reader,visitor\n"}
}

func fixtureDirectoryEvidence(epoch serviceEpoch, retired bool, generation uint64) directoryEvidence {
	u := resolvedUser{name: "visitor", uid: 1002, primary: 3001, shell: "/usr/sbin/nologin", generation: 8, enabled: true, fileOnly: true}
	sid := "S-1-5-21-1-2-3-1202"
	groups := []groupRef{{"archive", 3001, 9}, {"photos", 3002, 10}}
	if retired {
		u = directoryFixture().users["reader"]
		sid = testSID
		groups = append([]groupRef{{"files", 2001, 5}}, groups...)
	}
	s := resolvedSamba{name: u.name, uid: u.uid, sid: sid, epoch: epoch, accountGeneration: u.generation, credentialGeneration: generation, enabled: !retired, credentialActive: !retired, smbOnly: true}
	d := directoryEvidence{sourceRevision: 1, membership: 3, byName: u, byUID: u, sambaName: s, sambaSID: s, count: len(groups)}
	for i, g := range groups {
		d.groupNames[i], d.groupIDs[i], d.effective[i] = g, g, g.gid
	}
	return d
}

func TestDirectoryEvidence(t *testing.T) {
	for name, change := range map[string]func(*directoryEvidence){
		"missing":       func(d *directoryEvidence) { *d = directoryEvidence{} },
		"revision":      func(d *directoryEvidence) { d.sourceRevision++ },
		"membership":    func(d *directoryEvidence) { d.membership++ },
		"name":          func(d *directoryEvidence) { d.byName.name = "Visitor" },
		"uid":           func(d *directoryEvidence) { d.byUID.uid++ },
		"shell":         func(d *directoryEvidence) { d.byName.shell = "/bin/sh"; d.byUID = d.byName },
		"primary":       func(d *directoryEvidence) { d.byName.primary++; d.byUID = d.byName },
		"status":        func(d *directoryEvidence) { d.byUID.enabled = false },
		"file only":     func(d *directoryEvidence) { d.byUID.fileOnly = false },
		"group name":    func(d *directoryEvidence) { d.groupNames[0].name = "other" },
		"generation":    func(d *directoryEvidence) { d.groupIDs[1].generation++ },
		"duplicate":     func(d *directoryEvidence) { d.effective[1] = d.effective[0] },
		"tail":          func(d *directoryEvidence) { d.groupIDs[maxGroups-1] = d.groupIDs[0] },
		"missing group": func(d *directoryEvidence) { d.count-- },
		"oversize":      func(d *directoryEvidence) { d.count = maxGroups + 1 },
		"negative":      func(d *directoryEvidence) { d.count = -1 },
		"SID":           func(d *directoryEvidence) { d.sambaName.sid = testSID },
		"reverse":       func(d *directoryEvidence) { d.sambaSID.name = "reader" },
		"disabled":      func(d *directoryEvidence) { d.sambaName.enabled = false; d.sambaSID = d.sambaName },
		"binding":       func(d *directoryEvidence) { d.sambaSID.credentialGeneration++ },
		"epoch":         func(d *directoryEvidence) { d.sambaName.epoch.incarnation++; d.sambaSID = d.sambaName },
	} {
		for _, action := range []localAction{rotateAccess, removeAccess} {
			o, f, s := operatorCase(t, action)
			f.adjustDirectory = change
			if _, ok := o.review(action, 10, s); ok || f.store.writes != 3 {
				t.Fatal(name, action)
			}
		}
	}
}

func TestNonmemberPublicRecords(t *testing.T) {
	for name, change := range map[string]func(*publicRecords){
		"missing": func(p *publicRecords) { p.passwd = strings.Split(p.passwd, "visitor")[0] },
		"alias":   func(p *publicRecords) { p.passwd += "Visitor:*:1999:3001::/:/usr/sbin/nologin\n" },
		"uid":     func(p *publicRecords) { p.passwd += "alias:*:1002:3001::/:/usr/sbin/nologin\n" },
		"shell": func(p *publicRecords) {
			p.passwd = strings.Replace(p.passwd, "1002:3001::/nonexistent:/usr/sbin/nologin", "1002:3001::/:/bin/sh", 1)
		},
		"omitted":   func(p *publicRecords) { p.group = strings.Replace(p.group, ",visitor", "", 1) },
		"surplus":   func(p *publicRecords) { p.group += "more:*:4001:visitor\n" },
		"duplicate": func(p *publicRecords) { p.group = strings.Replace(p.group, ",visitor", ",visitor,visitor", 1) },
	} {
		p, f, s := completedLocal(t, true)
		f.target.current.contents = populatedTree
		change(f.records())
		c := newStricterCase(t)
		if got := p.accessFailure(9, s, 77, c.f.accessControl, func() (accessResults, bool) { t.Fatal(name, "collected"); return c.results() }); got != failedDenials {
			t.Fatal(name, got)
		}
	}
}

func TestDirectoryLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	b.afterReplacement = func() { b.adjustDirectory = func(d *directoryEvidence) { d.sambaSID.epoch.incarnation-- } }
	if p.rotateLocal(b.approved) != rotationUncertain || b.cutoverCalls != 0 || b.lifecycle.phase != reconcile {
		t.Fatal("successor")
	}
	owner, op, f, c := readinessCase(t, rotateAccess)
	preview, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	f.checks.during = func(*recoverySamples) { f.adjustDirectory = func(d *directoryEvidence) { d.byUID.generation++ } }
	got := owner.auditAccess(c, nil)
	if !got.possibleExposure || got.reports[42].failure.Check != failedDenials || f.dir.acks != 0 {
		t.Fatal("audit", got)
	}
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" || op.confirm(preview) != accessRefused {
		t.Fatal("suspension", r)
	}
	for _, change := range []func(*removalAccessSample){
		func(a *removalAccessSample) { a.directory.run-- },
		func(a *removalAccessSample) { a.directory.stage++ },
		func(a *removalAccessSample) {
			a.directory.retiredUser.sambaName.enabled = true
			a.directory.retiredUser.sambaName.credentialActive = true
			a.directory.retiredUser.sambaSID = a.directory.retiredUser.sambaName
		},
		func(a *removalAccessSample) { a.directory.retiredUser.sambaSID = resolvedSamba{} },
		func(a *removalAccessSample) { a.directory.retiredUser.byName.enabled = false },
		func(a *removalAccessSample) { a.directory.retiredUser.effective[1]++ },
		func(a *removalAccessSample) { a.directory.nonmemberUser.sambaName.credentialActive = false },
		func(a *removalAccessSample) { a.directory.nonmemberUser.sambaSID.epoch.operation++ },
		func(a *removalAccessSample) { a.directory.records.group += "extra:*:5000:visitor\n" },
		func(a *removalAccessSample) { a.directory.records.group += "extra:*:5000:reader\n" },
	} {
		for i := range 3 {
			p, m := removalWorkflowCase(t)
			change(&m.evidence.access[i])
			if p.removeLocal(m.request) != removalUncertain || m.lifecycle.phase != reconcile {
				t.Fatal("stage", i)
			}
		}
		o, g := completedRemoval(t)
		g.removed.sample = func(v *removedSamples) { change(&v.access) }
		if r, ok := o.reconcile(); !ok || !r.possibleExposure || r.removalRun != 0 || g.calls != 1 {
			t.Fatal("terminal", r)
		}
	}
}

func TestDirectorySupplementaryGrant(t *testing.T) {
	s := testTarget(multiGroup().lifecycle).scope
	d := fixtureDirectoryEvidence(s.epoch, true, s.credentialGeneration)
	d.byName.primary = 3001
	d.byUID = d.byName
	s.groupDigest = assignmentDigest(3001, d.groupNames[:d.count])
	records := fixturePublicAccounts()
	records.passwd = strings.Replace(records.passwd, "1001:2001", "1001:3001", 1)
	records.group = "files:*:2001:reader\narchive:*:3001:\nphotos:*:3002:visitor,reader\n"
	check := func() bool { return d.matches(s, records, s.subject, s.credentialGeneration, s.groupDigest, true) }
	if !check() {
		t.Fatal("supplementary grant")
	}
	records.group = strings.Replace(records.group, "2001:reader", "2001:reader,visitor", 1)
	if check() {
		t.Fatal("extra member")
	}
}

func TestDirectoryMembershipStatus(t *testing.T) {
	for _, change := range []func(*resolvedUser){
		func(u *resolvedUser) { u.fileOnly = false },
		func(u *resolvedUser) { u.shell = "/bin/sh" },
	} {
		o, f, s := operatorCase(t, removeAccess)
		change(&f.members.users[2])
		if _, ok := o.review(removeAccess, 10, s); ok || f.store.writes != 3 {
			t.Fatal("membership contradicts directory")
		}
	}
}
