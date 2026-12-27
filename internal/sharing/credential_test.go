// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func withdrawalSteps(e grantEvidence) []withdrawalObservation {
	b := e.binding.secretBinding
	o := withdrawalObservation{subject: b.subject, generation: b.generation, service: 11, incarnation: 20, operation: 7, stage: isolated, blocked: true}
	steps := []withdrawalObservation{o}
	o.stage, o.sessionsClosed, o.handlesClosed = drained, true, true
	steps = append(steps, o)
	o.stage, o.credentialDisabled = retired, true
	steps = append(steps, o)
	o.stage, o.oldHandleDenied, o.reconnectDenied, o.loginDenied = denialVerified, true, true, true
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
	if !c.begin(7) {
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
	if !c.begin(8) {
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
		rejectStep(t, i, func(o *withdrawalObservation) { o.oldHandleDenied = false })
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
	if !c.begin(7) {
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
		if !c.begin(7) {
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
			if !c.begin(7) {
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
		if e.lifecycle.begin(operation) || matchesGrant(e, e) {
			t.Fatal("accepted stale operation")
		}
	}
	e := multiGroup()
	if !e.lifecycle.begin(7) || e.lifecycle.begin(8) || e.lifecycle.phase != reconcile {
		t.Fatal("overlapping withdrawal")
	}
	rejectStep(t, 0, func(o *withdrawalObservation) { o.credentialDisabled = true })
	rejectStep(t, 2, func(o *withdrawalObservation) { o.loginDenied = true })
}

func TestCredentialRestartBinding(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	c := e.lifecycle
	if !c.begin(7) {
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
	if !c.begin(8) {
		t.Fatal("second withdrawal refused")
	}
	stale := withdrawalSteps(e)[0]
	stale.operation = 8
	if c.observe(stale) || c.phase != reconcile {
		t.Fatal("accepted prior service instance")
	}
}
