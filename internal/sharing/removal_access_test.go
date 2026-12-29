// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"strings"
	"testing"
)

func (b *removalBackend) pinRemovalAccess() {
	c := removalAccessControl{login: loginContext{12, 5, loginIdentity{1, 21}, loginIdentity{2, 22}}, management: [3]managementControl{fixtureManagementControl(301, 601), fixtureManagementControl(302, 611), fixtureManagementControl(303, 621)}, nonmember: fixtureNonmember(),
		profiles: fixtureSessions().sessionProfiles, contexts: [3]removalContexts{fixtureRemovalContexts(100), fixtureRemovalContexts(110), fixtureRemovalContexts(120)},
		retired: loginIdentity{1, 21}, outsider: loginIdentity{3, 23},
		clients: [2]uint64{51, 52}, sessions: [3][2]uint64{{61, 62}, {63, 64}, {65, 66}},
		service: 101, incarnation: 501, file: b.before.index()[b.request.target.file],
	}
	b.request.access = c
	e := &b.evidence
	for i, scope := range [...]sampleScope{e.activity[3].scope, e.activity[4].scope, e.scope} {
		a := &e.access[i]
		a.directory.records = fixturePublicAccounts()
		a.directory.retiredUser = fixtureDirectoryEvidence(scope.epoch, true, scope.credentialGeneration)
		a.directory.nonmemberUser = fixtureDirectoryEvidence(scope.epoch, false, 4)
		a.nonmemberRoles = fixtureVisitorRoles(scope.epoch)
		a.logins = fixtureRemovalLogins(c, scope, c.sessions[i], c.contexts[i])
		a.stage = []credentialPhase{denialVerified, restartVerified, grantRemoved}[i]
		a.directory.run, a.directory.stage = scope.run, a.stage
		a.management = fixtureManagement(scope, a.stage, c.management[i])
		a.binding = b.request.target.binding
		a.binding.active = false
		state := denialState{b.request.baseline.controls.namespace, c.file.content, c.file.acl}
		n := 0
		for j, client := range c.clients {
			a.continuity[j] = serviceCheck{scope, client, c.service, c.incarnation, b.request.baseline.controls.unrelated, true}
			for _, identity := range []loginIdentity{c.retired, {}, c.outsider} {
				row := denialAttempt{denialOutcome: denialOutcome{scope: scope, client: client, presented: identity, login: authenticationRefused, reason: loginRejected, countsObserved: true, before: state, after: state}}
				if identity == c.outsider {
					row.login, row.principal, row.session, row.reason = authenticatedLogin, c.outsider.actor, c.sessions[i][j], accessRejected
				}
				for _, op := range []denialOperation{denyConnect, denyList, denyRead, denyWrite} {
					row.operation = op
					row.object, row.generation = scope.location.root, scope.location.rootGeneration
					if op == denyRead || op == denyWrite {
						row.object, row.generation, row.name = c.file.id, c.file.generation, c.file.name
					}
					row.fixtureRemovalProof(c, c.contexts[i])
					a.attempts[n] = row
					n++
				}
			}
		}
		a.fixtureAdminDenials(c, c.contexts[i])
	}
}

func TestRemovalAccessControls(t *testing.T) {
	for name, change := range map[string]func(*removalAccessControl){
		"no identity":       func(c *removalAccessControl) { c.retired.actor = 0 },
		"same user":         func(c *removalAccessControl) { c.outsider.actor = c.retired.actor },
		"no label":          func(c *removalAccessControl) { c.retired.credentialLabel = 0 },
		"same label":        func(c *removalAccessControl) { c.outsider.credentialLabel = c.retired.credentialLabel },
		"same client":       func(c *removalAccessControl) { c.clients[1] = c.clients[0] },
		"no client":         func(c *removalAccessControl) { c.clients[1] = 0 },
		"session reuse":     func(c *removalAccessControl) { c.sessions[2][1] = c.sessions[0][0] },
		"old session":       func(c *removalAccessControl) { c.sessions[1][0] = 40 },
		"pending reconnect": func(c *removalAccessControl) { c.sessions[0][1] = 50 },
		"no session":        func(c *removalAccessControl) { c.sessions[2][1] = 0 },
		"same service":      func(c *removalAccessControl) { c.service = 11 },
		"no incarnation":    func(c *removalAccessControl) { c.incarnation = 0 },
		"name":              func(c *removalAccessControl) { c.file.name = "other" },
		"parent":            func(c *removalAccessControl) { c.file.parentGeneration++ },
		"acl":               func(c *removalAccessControl) { c.file.acl[0]++ },
		"unrelated file":    func(c *removalAccessControl) { c.file.id++ },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := operatorCase(t, removeAccess)
			change(&f.request.access)
			if _, ok := o.review(removeAccess, 10, s); ok || f.calls != 0 || f.store.writes != 3 {
				t.Fatal("unsafe preview")
			}
		})
	}
	o, f, s := operatorCase(t, removeAccess)
	r, ok := o.review(removeAccess, 10, s)
	f.request.access.sessions[2][1]++
	if !ok || o.confirm(r) != accessRefused || f.calls != 0 || f.store.writes != 3 {
		t.Fatal("changed controls")
	}
}

func TestRemovalAccessMatrix(t *testing.T) {
	p, b := removalWorkflowCase(t)
	for i := range b.evidence.access {
		a := &b.evidence.access[i]
		for j := range a.attempts {
			original := a.attempts[j]
			a.attempts[j] = a.attempts[(j+1)%24]
			if b.evidence.accessVerified(&b.request, b.evidence.activity[0].baseline(b.request.target, &b.request.baseline)) {
				t.Fatal("missing denial", i, j)
			}
			a.attempts[j] = original
		}
		slices.Reverse(a.attempts[:])
	}
	if p.removeLocal(b.request) != removalComplete || b.calls != 1 {
		t.Fatal("reordered denials")
	}
	if strings.Contains(b.store.data, "credentialLabel") || strings.Contains(b.store.data, "sessions") {
		t.Fatal("persisted controls")
	}
}

func TestRemovalAccessFailures(t *testing.T) {
	for i := range 3 {
		for name, change := range map[string]func(*removalAccessSample){
			"early":          func(a *removalAccessSample) { a.stage-- },
			"active":         func(a *removalAccessSample) { a.binding.active = true },
			"old generation": func(a *removalAccessSample) { a.binding.generation-- },
			"wrong run":      func(a *removalAccessSample) { a.attempts[0].scope.run++ },
			"wrong head":     func(a *removalAccessSample) { a.attempts[6].scope.aclGeneration++ },
			"fallback":       func(a *removalAccessSample) { a.attempts[0].login = guestLogin },
			"network":        func(a *removalAccessSample) { a.attempts[12].login = transportFailure },
			"session":        func(a *removalAccessSample) { a.attempts[3].session = 1 },
			"listing":        func(a *removalAccessSample) { a.attempts[5].entries++ },
			"read":           func(a *removalAccessSample) { a.attempts[14].returned++ },
			"write":          func(a *removalAccessSample) { a.attempts[15].committed++ },
			"unknown counts": func(a *removalAccessSample) { a.attempts[7].countsObserved = false },
			"wrong reason":   func(a *removalAccessSample) { a.attempts[9].reason = loginRejected },
			"wrong actor":    func(a *removalAccessSample) { a.attempts[10].principal++ },
			"wrong session":  func(a *removalAccessSample) { a.attempts[22].session++ },
			"wrong file":     func(a *removalAccessSample) { a.attempts[2].generation++ },
			"wrong name":     func(a *removalAccessSample) { a.attempts[6].name = "other" },
			"permissions":    func(a *removalAccessSample) { a.attempts[11].after.acl[1]++ },
			"contents":       func(a *removalAccessSample) { a.attempts[23].before.content[0]++ },
			"offline":        func(a *removalAccessSample) { a.continuity[1].healthy = false },
			"other service":  func(a *removalAccessSample) { a.continuity[0].service++ },
			"restarted":      func(a *removalAccessSample) { a.continuity[0].incarnation++ },
			"other data":     func(a *removalAccessSample) { a.continuity[1].digest[0]++ },
			"mixed epoch":    func(a *removalAccessSample) { a.continuity[1].scope.epoch.incarnation++ },
		} {
			t.Run(name, func(t *testing.T) {
				p, b := removalWorkflowCase(t)
				change(&b.evidence.access[i])
				if p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile || b.calls != 1 || b.store.writes != 4 {
					t.Fatal("unsafe removal", i)
				}
			})
		}
	}
}

func TestRemovalAccessRecovery(t *testing.T) {
	for _, mode := range []string{"replay", "alias", "session", "expired", "head"} {
		t.Run(mode, func(t *testing.T) {
			o, f, s := historyCase(t, removeAccess)
			r, ok := o.review(removeAccess, 10, s)
			if !ok {
				t.Fatal("preview")
			}
			switch mode {
			case "replay":
				f.evidence.access[2] = f.evidence.access[1]
			case "alias":
				for _, a := range append(f.evidence.activity[:], f.evidence.finalActivity) {
					a.sessions[2].record.id = 66
					a.handles[1].record.session = 66
					a.handles[2].record.session = 66
				}
			case "session":
				f.removalBackend.during = func() { f.session.session++ }
			case "expired":
				f.removalBackend.during = func() { f.now = f.decision.expires }
			case "head":
				f.removalBackend.during = func() { f.dir.revoked = true }
			}
			if o.confirm(r) != accessUncertain || o.confirm(r) != accessRefused || f.calls != 1 || f.dir.acks != 1 || f.lifecycle.phase != reconcile {
				t.Fatal("unsafe completion")
			}
			f.dir.revoked = false
			f.pinHistory()
			rows, ok := f.reopenHistory(t).permissionHistory()
			if !ok || len(rows) != 4 || rows[3].phase != "removing" || rows[3].completed || !rows[3].possibleExposure {
				t.Fatal("false history")
			}
			c, src, _, _ := startupCase(f.recoveryFixture)
			got := new(operationOwner).start(c, src)
			report := got.installations[42].report
			if got.blocked || !got.possibleExposure || !report.blocked || report.phase != "removing" || f.calls != 1 {
				t.Fatal("unsafe restart", got)
			}
		})
	}
}

type finalRemovalSource struct {
	*removalBackend
	alterEvidence func()
}

func (s finalRemovalSource) removalAuthority(r removalRequest) (permissionAuthority, uint64) {
	if s.lifecycle.phase == grantRemoved {
		s.alterEvidence()
	}
	return s.removalBackend.removalAuthority(r)
}

func TestRemovalAccessFinalRecheck(t *testing.T) {
	for _, mode := range []string{"tree", "mapping", "handle", "session", "head"} {
		t.Run(mode, func(t *testing.T) {
			_, b := removalWorkflowCase(t)
			source := finalRemovalSource{b, func() {
				switch mode {
				case "tree":
					b.evidence.tree.rows[8].name = "replaced"
				case "mapping":
					b.evidence.finalDisposition.inventory.mappings[0].enabled = true
				case "handle":
					b.evidence.finalActivity.handles[0].denial.committedBytes++
				case "session":
					b.evidence.finalActivity.sessions[0].closed = false
				case "head":
					b.store.data = initialJournal(42)
				}
			}}
			p, ok := openLocalPermissions(source, b.store, 42, b.store.head())
			if !ok || p.removeLocal(b.request) != removalUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
				t.Fatal("lost final evidence")
			}
		})
	}
}

func TestRemovalAccessKnownName(t *testing.T) {
	for _, name := range []string{"file:stream", `other\file`} {
		p, b := removalWorkflowCase(t)
		for i, o := range b.before.rows {
			if o.id == b.request.target.file {
				b.before.rows[i].name = name
				b.evidence.tree.rows[i].name = name
			}
		}
		b.request.treeDigest = b.before.index().digest()
		b.pinRemovalAccess()
		if b.request.treeDigest == [32]byte{} || p.removeLocal(b.request) != removalRefused || b.calls != 0 {
			t.Fatal("ambiguous SMB name")
		}
	}
}
