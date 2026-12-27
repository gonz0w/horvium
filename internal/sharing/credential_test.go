// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func targetScope(b credential, epoch serviceEpoch) sampleScope {
	return sampleScope{use: targetUse{12, established},
		history: retirementReview{revision: 1}, profile: fixtureProfile(), groupDigest: fixtureGroupDigest(),
		epoch: epoch, subject: b.subject, credentialGeneration: b.generation,
		sourceRevision: 1, privilegeRevision: 8, inventoryRevision: 9, inventoryDigest: grantFixture().inventory.digest(), userGroupsGeneration: 3,
		run: 77, location: fixtureLocation(), poolGUID: 31, filesystemGUID: 32, aclGeneration: 6,
		group: groupRef{"files", 2001, 5},
	}
}

func testTarget(c *credentialLifecycle) withdrawalTarget {
	if c == nil {
		return withdrawalTarget{}
	}
	return withdrawalTarget{
		binding: c.binding, scope: targetScope(c.binding, c.epoch()), fileGeneration: 102, session: 40, handle: 41, reconnectSession: 50,
		file: 11, writable: true, reconnectPending: true, content: [32]byte{11},
	}
}

func withdrawalSteps(e grantEvidence) []withdrawalObservation {
	b := e.binding.secretBinding
	target := withdrawalTarget{
		binding: b, scope: targetScope(b, serviceEpoch{11, 20, 0}), fileGeneration: 102, session: 40, handle: 41, reconnectSession: 50,
		file: 11, writable: true, reconnectPending: true, content: [32]byte{11},
	}
	o := withdrawalObservation{target: target, subject: b.subject, generation: b.generation, service: 11, incarnation: 20, operation: 7, stage: isolated, blocked: true}
	steps := []withdrawalObservation{o}
	o.stage, o.sessionsClosed, o.handlesClosed = drained, true, true
	steps = append(steps, o)
	o.stage, o.credentialDisabled = retired, true
	steps = append(steps, o)
	o.denial = withdrawalDenial{uncachedReadDenied: true, writeDenied: true, countsObserved: true, content: target.content}
	o.stage, o.reconnectDenied, o.loginDenied = denialVerified, true, true
	steps = append(steps, o)
	o.stage, o.incarnation = restartVerified, 21
	return append(steps, o)
}

func TestCredentialBinding(t *testing.T) {
	for name, change := range map[string]func(*grantEvidence){
		"missing":          func(e *grantEvidence) { e.lifecycle = nil },
		"absent service":   func(e *grantEvidence) { e.lifecycle.service = 0 },
		"unknown instance": func(e *grantEvidence) { e.lifecycle.incarnation = 0 },
		"unknown state":    func(e *grantEvidence) { e.lifecycle.phase = 0 },
		"withdrawal":       func(e *grantEvidence) { e.lifecycle.phase = withdrawing },
		"retired":          func(e *grantEvidence) { e.lifecycle.phase = restartVerified },
		"stale":            func(e *grantEvidence) { e.lifecycle.binding.generation++ },
		"other account":    func(e *grantEvidence) { e.lifecycle.binding.subject.generation++ },
		"unscoped":         func(e *grantEvidence) { e.lifecycle.binding.smbOnly = false },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			change(&e)
			if _, ok := reviewGrant(e); ok {
				t.Fatal("accepted unverified credential state")
			}
		})
	}
	for _, field := range []string{"service", "incarnation", "operation"} {
		a, b := multiGroup(), multiGroup()
		switch field {
		case "service":
			b.lifecycle.service++
		case "incarnation":
			b.lifecycle.incarnation++
		case "operation":
			b.lifecycle.operation++
		}
		b.refreshService()
		if !matchesGrant(b, b) || matchesGrant(a, b) {
			t.Fatalf("missed %s drift", field)
		}
	}
}

func TestCredentialWithdrawal(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	c := e.lifecycle
	next := e.binding.secretBinding
	next.generation++
	if !c.begin(7, testTarget(c)) {
		t.Fatal("withdrawal refused")
	}
	if f.matches(e, rows) {
		t.Fatal("old inheritance review survived withdrawal")
	}
	for _, o := range withdrawalSteps(e) {
		if _, ok := reviewGrant(e); ok {
			t.Fatal("grant during withdrawal")
		}
		if !c.observe(o) {
			t.Fatalf("failed at %d", o.stage)
		}
		if _, ok := reviewGrant(e); ok {
			t.Fatal("retirement granted access")
		}
	}
	if !c.replace(next) {
		t.Fatal("valid replacement rejected")
	}
	if _, ok := reviewGrant(e); ok {
		t.Fatal("old credential accepted")
	}
	e.binding.secretBinding = next
	e.refreshService()
	// The service has restarted, but the directory still has the old
	// credential. A new grant must wait for both mappings to catch up.
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted replacement with only the service epoch refreshed")
	}
	d := e.effective.(*testDirectory)
	updated := d.smbNames["reader"]
	updated.credentialGeneration = next.generation
	d.smbNames["reader"] = updated
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted replacement before SID lookup caught up")
	}
	d.sids[testSID] = updated
	if !matchesGrant(e, e) || f.grant.matches(e) || f.matches(e, rows) {
		t.Fatal("fresh review required")
	}
	if !c.begin(8, testTarget(c)) {
		t.Fatal("next withdrawal refused")
	}
	if c.observe(withdrawalSteps(e)[0]) || c.phase != reconcile {
		t.Fatal("previous operation replayed")
	}
}

func TestCredentialEvidence(t *testing.T) {
	for name, change := range map[string]func(*withdrawalObservation){
		"wrong SID":                func(o *withdrawalObservation) { o.subject.sid.rid++ },
		"wrong account generation": func(o *withdrawalObservation) { o.subject.generation++ },
		"wrong credential":         func(o *withdrawalObservation) { o.generation++ },
		"wrong service":            func(o *withdrawalObservation) { o.service++ },
		"wrong operation":          func(o *withdrawalObservation) { o.operation++ },
		"unknown instance":         func(o *withdrawalObservation) { o.incarnation = 0 },
		"missing isolation":        func(o *withdrawalObservation) { o.blocked = false },
		"unknown step":             func(o *withdrawalObservation) { o.stage = 99 },
	} {
		t.Run(name, func(t *testing.T) {
			for i := range withdrawalSteps(multiGroup()) {
				rejectStep(t, i, change)
			}
		})
	}
	for i := 1; i < 5; i++ {
		rejectStep(t, i, func(o *withdrawalObservation) { o.sessionsClosed = false })
		rejectStep(t, i, func(o *withdrawalObservation) { o.handlesClosed = false })
	}
	for i := 2; i < 5; i++ {
		rejectStep(t, i, func(o *withdrawalObservation) { o.credentialDisabled = false })
	}
	for i := 3; i < 5; i++ {
		rejectStep(t, i, func(o *withdrawalObservation) { o.loginDenied = false })
		rejectStep(t, i, func(o *withdrawalObservation) { o.denial.uncachedReadDenied = false })
		rejectStep(t, i, func(o *withdrawalObservation) { o.reconnectDenied = false })
	}
	rejectStep(t, 0, func(o *withdrawalObservation) { o.stage = drained; o.sessionsClosed = true; o.handlesClosed = true })
	rejectStep(t, 1, func(o *withdrawalObservation) { o.stage = isolated })
	rejectStep(t, 2, func(o *withdrawalObservation) { o.incarnation++ })
	rejectStep(t, 4, func(o *withdrawalObservation) { o.incarnation = 20 })
	rejectStep(t, 4, func(o *withdrawalObservation) { o.incarnation = 19 })
}

func rejectStep(t *testing.T, index int, change func(*withdrawalObservation)) {
	t.Helper()
	e := multiGroup()
	c := e.lifecycle
	if !c.begin(7, testTarget(c)) {
		t.Fatal("begin refused")
	}
	steps := withdrawalSteps(e)
	for _, o := range steps[:index] {
		if !c.observe(o) {
			t.Fatal("valid prefix refused")
		}
	}
	bad := steps[index]
	change(&bad)
	next := c.binding
	next.generation++
	if c.observe(bad) || c.phase != reconcile || c.observe(steps[index]) || c.replace(next) || matchesGrant(e, e) {
		t.Fatalf("unsafe continuation after invalid step %d", index)
	}
}

func TestCredentialReplacement(t *testing.T) {
	for n := 0; n < 5; n++ {
		e := multiGroup()
		c := e.lifecycle
		next := c.binding
		next.generation++
		if !c.begin(7, testTarget(c)) {
			t.Fatal("begin refused")
		}
		for _, o := range withdrawalSteps(e)[:n] {
			if !c.observe(o) {
				t.Fatal("prefix refused")
			}
		}
		if c.replace(next) || matchesGrant(e, e) {
			t.Fatalf("replacement after only %d steps", n)
		}
	}
	for name, change := range map[string]func(*credential){
		"same":            func(b *credential) { b.generation-- },
		"older":           func(b *credential) { b.generation = 1 },
		"wrapped":         func(b *credential) { b.generation = 0 },
		"changed subject": func(b *credential) { b.subject.uid++ },
		"disabled":        func(b *credential) { b.active = false },
		"management":      func(b *credential) { b.smbOnly = false },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			c := e.lifecycle
			if !c.begin(7, testTarget(c)) {
				t.Fatal("begin refused")
			}
			for _, o := range withdrawalSteps(e) {
				if !c.observe(o) {
					t.Fatal("withdrawal refused")
				}
			}
			next := c.binding
			next.generation++
			change(&next)
			if c.replace(next) || matchesGrant(e, e) {
				t.Fatal("unsafe replacement")
			}
		})
	}
}

func TestCredentialOperationOrder(t *testing.T) {
	for _, operation := range []uint64{0, 6, 7} {
		e := multiGroup()
		e.lifecycle.operation = 7
		if e.lifecycle.begin(operation, testTarget(e.lifecycle)) || matchesGrant(e, e) {
			t.Fatal("accepted stale operation")
		}
	}
	e := multiGroup()
	if !e.lifecycle.begin(7, testTarget(e.lifecycle)) || e.lifecycle.begin(8, testTarget(e.lifecycle)) || e.lifecycle.phase != reconcile {
		t.Fatal("overlapping withdrawal")
	}
	rejectStep(t, 0, func(o *withdrawalObservation) { o.credentialDisabled = true })
	rejectStep(t, 2, func(o *withdrawalObservation) { o.loginDenied = true })
}

func TestCredentialRestartBinding(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	c := e.lifecycle
	if !c.begin(7, testTarget(c)) {
		t.Fatal("begin refused")
	}
	for _, o := range withdrawalSteps(e) {
		if !c.observe(o) {
			t.Fatal("withdrawal refused")
		}
	}
	e.binding.secretBinding.generation++
	if !c.replace(e.binding.secretBinding) {
		t.Fatal("replacement refused")
	}
	e.refreshService()
	d := e.effective.(*testDirectory)
	updated := d.sids[testSID]
	updated.credentialGeneration = e.binding.secretBinding.generation
	d.sids[testSID] = updated
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted replacement before name lookup caught up")
	}
	d.smbNames["reader"] = updated
	grant, ok := reviewGrant(e)
	if !ok {
		t.Fatal("new review refused")
	}
	f.grant = grant
	for i := range rows {
		rows[i].scope.credentialGeneration = e.binding.secretBinding.generation
		rows[i].scope.epoch.operation = 7
	}
	if f.matches(e, rows) {
		t.Fatal("accepted pre-restart inheritance evidence")
	}
	for i := range rows {
		rows[i].scope.epoch.incarnation = 21
	}
	if !f.matches(e, rows) {
		t.Fatal("fresh inheritance evidence refused")
	}
	if !c.begin(8, testTarget(c)) {
		t.Fatal("second withdrawal refused")
	}
	stale := withdrawalSteps(e)[0]
	stale.operation = 8
	if c.observe(stale) || c.phase != reconcile {
		t.Fatal("accepted prior service instance")
	}
}

func TestWithdrawalProof(t *testing.T) {
	for name, change := range map[string]func(*withdrawalObservation){
		"unknown counts":          func(o *withdrawalObservation) { o.denial.countsObserved = false },
		"cached or absent read":   func(o *withdrawalObservation) { o.denial.uncachedReadDenied = false },
		"missing write":           func(o *withdrawalObservation) { o.denial.writeDenied = false },
		"read returned bytes":     func(o *withdrawalObservation) { o.denial.returnedBytes = 1 },
		"write committed":         func(o *withdrawalObservation) { o.denial.committedBytes = 1 },
		"missing digest":          func(o *withdrawalObservation) { o.denial.content = [32]byte{} },
		"changed digest":          func(o *withdrawalObservation) { o.denial.content[0]++ },
		"different session":       func(o *withdrawalObservation) { o.target.session++ },
		"different handle":        func(o *withdrawalObservation) { o.target.handle++ },
		"other reconnect":         func(o *withdrawalObservation) { o.target.reconnectSession++ },
		"other file":              func(o *withdrawalObservation) { o.target.file++ },
		"swapped baseline":        func(o *withdrawalObservation) { o.target.content[0]++; o.denial.content = o.target.content },
		"changed file generation": func(o *withdrawalObservation) { o.target.fileGeneration++ },
		"different enrollment":    func(o *withdrawalObservation) { o.target.scope.use.revision++ },
		"changed history":         func(o *withdrawalObservation) { o.target.scope.history.sources[1].acls = true },
		"other group set":         func(o *withdrawalObservation) { o.target.scope.groupDigest[0]++ },
		"other ACL profile":       func(o *withdrawalObservation) { o.target.scope.profile.inheritance = "other" },
		"other filesystem":        func(o *withdrawalObservation) { o.target.scope.filesystemGUID++ },
		"new origin":              func(o *withdrawalObservation) { o.target.scope.epoch.incarnation++ },
	} {
		t.Run(name, func(t *testing.T) {
			for _, i := range []int{3, 4} {
				rejectStep(t, i, change)
			}
			e, result := removalThrough(t, 5)
			change(&result.denial)
			if e.lifecycle.finishRemoval(result) || e.lifecycle.phase != reconcile {
				t.Fatal("accepted invalid removal proof")
			}
		})
	}
	for i := 0; i < 3; i++ {
		rejectStep(t, i, func(o *withdrawalObservation) { o.denial.writeDenied = true })
		rejectStep(t, i, func(o *withdrawalObservation) { o.target.handle++ })
	}
}

func TestWithdrawalTarget(t *testing.T) {
	for name, change := range map[string]func(*withdrawalTarget){
		"missing mount":               func(v *withdrawalTarget) { v.scope.location.mount = 0 },
		"no object generation":        func(v *withdrawalTarget) { v.fileGeneration = 0 },
		"file is root":                func(v *withdrawalTarget) { v.file = v.scope.location.root },
		"missing run":                 func(v *withdrawalTarget) { v.scope.run = 0 },
		"missing filesystem":          func(v *withdrawalTarget) { v.scope.filesystemGUID = 0 },
		"preparation":                 func(v *withdrawalTarget) { v.scope.use.stage = preparing },
		"missing enrollment":          func(v *withdrawalTarget) { v.scope.use.revision = 0 },
		"missing history":             func(v *withdrawalTarget) { v.scope.history.revision = 0 },
		"missing assignments":         func(v *withdrawalTarget) { v.scope.groupDigest = [32]byte{} },
		"missing group":               func(v *withdrawalTarget) { v.scope.group = groupRef{} },
		"missing ACL profile":         func(v *withdrawalTarget) { v.scope.profile = aclProfile{} },
		"missing inventory digest":    func(v *withdrawalTarget) { v.scope.inventoryDigest = [32]byte{} },
		"missing inventory":           func(v *withdrawalTarget) { v.scope.inventoryRevision = 0 },
		"stale role evidence":         func(v *withdrawalTarget) { v.scope.privilegeRevision = 0 },
		"different scoped user":       func(v *withdrawalTarget) { v.scope.subject.uid++ },
		"different scoped credential": func(v *withdrawalTarget) { v.scope.credentialGeneration++ },
		"missing session":             func(v *withdrawalTarget) { v.session = 0 },
		"same session":                func(v *withdrawalTarget) { v.reconnectSession = v.session },
		"missing reconnect":           func(v *withdrawalTarget) { v.reconnectSession = 0 },
		"missing handle":              func(v *withdrawalTarget) { v.handle = 0 },
		"not writable":                func(v *withdrawalTarget) { v.writable = false },
		"not pending":                 func(v *withdrawalTarget) { v.reconnectPending = false },
		"missing file":                func(v *withdrawalTarget) { v.file = 0 },
		"missing digest":              func(v *withdrawalTarget) { v.content = [32]byte{} },
		"different generation":        func(v *withdrawalTarget) { v.binding.generation++ },
		"different account":           func(v *withdrawalTarget) { v.binding.subject.uid++ },
		"stale service":               func(v *withdrawalTarget) { v.scope.epoch.incarnation++ },
		"wrong operation":             func(v *withdrawalTarget) { v.scope.epoch.operation++ },
	} {
		t.Run(name, func(t *testing.T) {
			c := multiGroup().lifecycle
			target := testTarget(c)
			change(&target)
			if c.begin(7, target) || c.phase != reconcile {
				t.Fatal("accepted invalid withdrawal target")
			}
		})
	}
}
