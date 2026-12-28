// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"testing"
)

func fixtureExchange(c accessControl, r *accessResults) exchangeRun {
	var x exchangeRun
	var base accessSample
	for _, row := range r.tree {
		if row.id == c.control {
			base = row
		}
	}
	for _, login := range r.logins {
		if login.service == smbLogin && login.result == authenticatedLogin {
			x.logins[0] = clientLogin{c.denial.clients[0].id, login}
			login.session = c.exchange.peer
			x.logins[1] = clientLogin{c.denial.clients[1].id, login}
		}
	}
	for i, file := range c.exchange.files {
		first := []string{"east", "west"}[i]
		full := first + "-peer"
		names := []string{"café east.txt", "café west.txt"}
		base.id, base.generation = file.id, file.generation
		for j, op := range []exchangeOperation{createClosed, reopenRead, appendClosed, renameClosed, originRead, truncateClosed, peerRead, deleteClosed} {
			client := i
			if j == 1 || j == 2 || j == 3 || j == 6 {
				client = 1 - i
			}
			content := []string{first, first, full, full, full, "", "", ""}[j]
			name := names[i]
			if j >= 3 {
				name = "new " + name
			}
			size := uint64(len(content))
			digest := sha256.Sum256([]byte(content))
			base.content = digest
			ns := []uint64{2123456789, 2123456789, 4234567891, 4234567891, 4234567891, 6345678912, 6345678912, 0}[j]
			state := exchangeState{name: name, size: size, digest: digest, modifiedNS: ns}
			if j == 7 {
				state = exchangeState{absent: true}
			}
			observed := state
			if q := c.exchange.precision[client]; q > 0 {
				observed.modifiedNS = ns / q * q
			}
			requested := names[i]
			if j > 3 {
				requested = name
			}
			x.traces[i][j] = exchangeStep{requested: requested, destinationFree: j == 0 || j == 3, client: x.logins[client].client, session: x.logins[client].login.session, operation: op, sample: base,
				transferred: []uint64{4, 4, 5, 0, 9, 0, 0, 0}[j], closed: true, success: true, oldNameAbsent: j == 3 || j == 7, observed: observed, server: state}
			x.traces[i][j].observePeer(c, x.logins, 1-client)
		}
	}
	return x
}

func TestAuthorizedExchangeOperations(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	v, _ := c.results()
	check := func(r accessResults) bool {
		return p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { return r, true })
	}
	if !check(v) {
		t.Fatal("valid exchanges")
	}
	for i := range v.exchange.traces {
		for j := range v.exchange.traces[i] {
			bad := v
			bad.exchange.traces[i][j] = exchangeStep{}
			if check(bad) {
				t.Fatal("missing step", i, j)
			}
		}
	}
	for name, change := range map[string]func(*exchangeRun){
		"wrong origin":     func(x *exchangeRun) { x.traces[1] = x.traces[0] },
		"login client":     func(x *exchangeRun) { x.logins[1].client++ },
		"stale credential": func(x *exchangeRun) { x.logins[1].login.scope.fileCredential.generation-- },
		"guest":            func(x *exchangeRun) { x.logins[1].login.result = guestLogin },
		"session":          func(x *exchangeRun) { x.traces[1][1].session++ },
		"client":           func(x *exchangeRun) { x.traces[0][2].client++ },
		"generation":       func(x *exchangeRun) { x.traces[1][3].sample.generation++ },
		"parent":           func(x *exchangeRun) { x.traces[0][1].sample.parentGeneration++ },
		"owner":            func(x *exchangeRun) { x.traces[1][0].sample.ownerUID++ },
		"rights":           func(x *exchangeRun) { x.traces[1][0].sample.inherited |= editACL },
		"grant":            func(x *exchangeRun) { x.traces[1][7].sample.scope.run++ },
		"open":             func(x *exchangeRun) { x.traces[1][0].closed = false },
		"partial append":   func(x *exchangeRun) { x.traces[1][2].transferred-- },
		"wrong bytes": func(x *exchangeRun) {
			a := &x.traces[0][4]
			a.observed.digest[0]++
			a.server = a.observed
			a.sample.content = a.observed.digest
		},
		"old name remains": func(x *exchangeRun) { x.traces[1][3].oldNameAbsent = false },
		"renamed":          func(x *exchangeRun) { x.traces[1][4].observed.name = "other" },
		"truncate":         func(x *exchangeRun) { x.traces[0][5].server.size++ },
		"stale reopen":     func(x *exchangeRun) { x.traces[1][6].observed = x.traces[1][4].observed },
		"delete":           func(x *exchangeRun) { x.traces[0][7].server.absent = false },
		"sequence":         func(x *exchangeRun) { a := &x.traces[0]; a[1], a[2] = a[2], a[1] },
	} {
		t.Run(name, func(t *testing.T) {
			bad := v
			change(&bad.exchange)
			if check(bad) {
				t.Fatal("unsafe exchange")
			}
		})
	}
}

func TestAuthorizedExchangeControls(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	for name, change := range map[string]func(*accessControl){
		"file session":   func(c *accessControl) { c.exchange.peer = c.session },
		"admin session":  func(c *accessControl) { c.exchange.peer = 32 },
		"outsider":       func(c *accessControl) { c.exchange.peer = c.denial.clients[0].session },
		"shared file":    func(c *accessControl) { c.exchange.files[0].id = c.exchange.files[1].id },
		"restricted":     func(c *accessControl) { c.exchange.files[0].id = c.target },
		"existing child": func(c *accessControl) { c.exchange.files[1].id = 11 },
		"no generation":  func(c *accessControl) { c.exchange.files[0].generation = 0 },
		"name collision": func(c *accessControl) { c.denial.name = "new café west.txt" },
	} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			change(&c.f.accessControl)
			c.attempts[0].name = c.f.denial.name
			if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
				t.Fatal("invalid controls")
			}
		})
	}
}

func TestAuthorizedExchangeRecovery(t *testing.T) {
	o, f, s := recoveryCase(t, rotateAccess)
	r, ok := o.review(rotateAccess, 10, s)
	if !ok || o.confirm(r) != accessRotated {
		t.Fatal("rotation")
	}
	f.checks.during = func(v *recoverySamples) { v.results.exchange.traces[1][4].sample.scope.credentialGeneration-- }
	report, ok := o.reconcile()
	if !ok || !report.possibleExposure || report.phase != "suspended" || report.accessRun != 0 {
		t.Fatal("mixed generations accepted")
	}
	if again, ok := f.restart(t).reconcile(); !ok || !again.blocked || f.checks.reads != 1 {
		t.Fatal("automatic clearance")
	}
	_, f, _ = recoveryCase(t, removeAccess)
	f.checks.during = func(v *recoverySamples) { v.results.exchange.traces[0][7].success = false }
	c, src, _, _ := startupCase(f)
	result := new(operationOwner).start(c, src)
	if result.blocked || !result.possibleExposure || result.installations[42].report.phase != "suspended" {
		t.Fatal("startup ignored failed deletion")
	}
}

func TestAuthorizedExchangeNames(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	for _, j := range []int{0, 3, 7} {
		v, _ := c.results()
		step := &v.exchange.traces[1][j]
		if j == 7 {
			step.requested = "café west.txt"
		} else {
			step.destinationFree = false
		}
		if p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { return v, true }) {
			t.Fatal("unsafe destination or stale deletion", j)
		}
	}
}
