// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func readinessCase(t *testing.T, a localAction) (*operationOwner, *localOperator, *admittedHistory, startupCatalog) {
	t.Helper()
	f, c, src := historyCatalog(t, a)
	f.autoPin = true
	owner := &operationOwner{requireHistory: true}
	o := owner.start(c, src).installations[42].operator
	if o == nil {
		t.Fatal("startup")
	}
	return owner, o, f, c
}

func TestPermissionReadinessPreparation(t *testing.T) {
	owner, o, f, c := readinessCase(t, prepareAccess)
	rows, ok := owner.permissionReadiness(c)
	r := rows[42]
	if !ok || len(rows) != 1 || r.state != needsPreparation || r.phase != "initial" || r.intent != f.registration || r.before != (groupRights{}) || r.desired != syntheticGrant().acl.groupRights() || r.aclGeneration != f.binding.acl.generation || r.membershipRevision != f.revision || r.credentialGeneration != f.lifecycle.binding.generation || f.dir.events != "" || o.last != 0 || o.pending != nil || f.reads != 2 {
		t.Fatal("initial", r)
	}
	rows[42] = readinessReport{}
	p, ok := o.review(prepareAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	c.pins[0].head = f.dir.pin
	rows, ok = owner.permissionReadiness(c)
	if !ok || rows[42].phase != "reserved" || rows[42].state != needsPreparation || f.dir.acks != 1 || o.confirm(p) != accessPrepared {
		t.Fatal("lost review")
	}
	c.pins[0].head = f.dir.pin
	rows, ok = owner.permissionReadiness(c)
	if !ok || rows[42].state != bindingVerified || rows[42].stage != preparing || rows[42].before != r.desired || rows[42].aclGeneration <= r.aclGeneration || f.dir.acks != 3 {
		t.Fatal("completion", rows)
	}
}

func TestPermissionReadinessEstablished(t *testing.T) {
	for _, a := range []localAction{rotateAccess, removeAccess} {
		owner, o, f, c := readinessCase(t, a)
		reads := f.checks.reads
		rows, ok := owner.permissionReadiness(c)
		r := rows[42]
		if !ok || r.state != bindingVerified || r.stage != established || r.before != r.desired || f.checks.reads != reads || f.dir.acks != 0 {
			t.Fatal("established", r)
		}
		p, ok := o.review(a, 10, f.request.selection)
		want := map[localAction]operatorOutcome{rotateAccess: accessRotated, removeAccess: accessRemoved}
		if !ok || o.confirm(p) != want[a] {
			t.Fatal("confirm", a)
		}
		c.pins[0].head = f.dir.pin
		before := f.reads
		rows, ok = owner.permissionReadiness(c)
		if !ok || f.dir.acks != 2 || f.checks.reads != reads || f.removed.reads != 0 {
			t.Fatal("side effect")
		}
		if a == rotateAccess {
			if rows[42].state != bindingVerified || rows[42].credentialGeneration <= r.credentialGeneration {
				t.Fatal("rotation", rows)
			}
		} else if rows[42] != (readinessReport{phase: "removed", state: bindingRemoved}) || f.reads != before {
			t.Fatal("removal", rows)
		}
	}
}

func TestPermissionReadinessEvidence(t *testing.T) {
	for _, mode := range []string{"unchanged", "extra member", "admin", "acl", "credential", "alias", "stale reservation", "stale grant"} {
		t.Run(mode, func(t *testing.T) {
			action := prepareAccess
			if mode == "stale grant" {
				action = rotateAccess
			}
			owner, o, f, c := readinessCase(t, action)
			want := bindingUnverified
			reason := map[string]readinessCheck{
				"extra member": checkMembership, "admin": checkPrivileges, "acl": checkEffectiveACL,
				"credential": checkMappings, "alias": checkSelection, "stale reservation": checkReservation, "stale grant": checkRecordedGrant,
			}[mode]
			switch mode {
			case "unchanged":
				f.binding.acl = syntheticGrant().acl
				want = profileMatches
			case "extra member":
				f.extra = true
			case "admin":
				f.adjustRoles = func(h *roleInventory) { h.principals[0].granted = hostAdmin; h.principals[0].denied &^= hostAdmin }
			case "acl":
				f.binding.acl.root = listDir
			case "credential":
				f.lifecycle.binding.active = false
			case "alias":
				f.alias = true
			case "stale reservation":
				if _, ok := o.review(prepareAccess, 10, f.request.selection); !ok {
					t.Fatal("reserve")
				}
				c.pins[0].head = f.dir.pin
				f.binding.acl.generation++
			case "stale grant":
				f.binding.acl.generation++
			}
			events := f.dir.events
			rows, ok := owner.permissionReadiness(c)
			r := rows[42]
			if !ok || r.state != want || r.failed != reason || f.dir.events != events || want == bindingUnverified && r != (readinessReport{phase: o.local.journal.current.Phase, state: want, failed: reason}) {
				t.Fatal("assessment", r)
			}
		})
	}
}

func TestPermissionReadinessCatalog(t *testing.T) {
	for _, mode := range []string{"mixed", "hold", "peer", "session", "late history", "late identity", "late version", "late policy", "busy", "omitted"} {
		t.Run(mode, func(t *testing.T) {
			owner, o, f, b, c := inspectionCatalog(t)
			pin := c.pinned
			calls := 0
			c.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if !owner.reconcileAll(c).blocked || o.release() {
					t.Fatal("reentry")
				}
				if calls == 2 {
					switch mode {
					case "late history":
						b.dir.rows[0] = "changed"
					case "late identity":
						f.extra = true
					case "late version":
						f.binding.acl.generation++
					case "late policy":
						f.policy.revision++
					}
				}
				return pin(rev, p)
			}
			switch mode {
			case "peer":
				b.permit.digest[0]++
			case "session":
				b.session.session++
			case "busy":
				o.mu.Lock()
				defer o.mu.Unlock()
			case "omitted":
				c.pins = c.pins[:1]
			case "hold":
				f.extra = true
				if r, ok := o.reconcile(); !ok || r.phase != "suspended" {
					t.Fatal("setup")
				}
				c.pins[0].head = f.history.dir.pin
			}
			reads := f.localFixture.reads
			events := f.history.dir.events
			rows, ok := owner.permissionReadiness(c)
			if owner.checking || f.history.dir.events != events || f.controls != 0 || f.history.dir.opened != f.history.dir.closed {
				t.Fatal("side effects")
			}
			switch mode {
			case "mixed":
				if !ok || len(rows) != 2 || rows[42].state != bindingVerified || rows[43].state != bindingUnverified {
					t.Fatal("mixed", rows)
				}
			case "hold":
				if !ok || rows[42] != (readinessReport{phase: "suspended", state: bindingHeld}) || f.localFixture.reads != reads {
					t.Fatal("hold", rows)
				}
			default:
				if ok || rows != nil {
					t.Fatal("partial report")
				}
				if (mode == "peer" || mode == "session") && f.localFixture.reads != reads {
					t.Fatal("early collection")
				}
			}
		})
	}
}

func TestPermissionReadinessSnapshot(t *testing.T) {
	for _, mode := range []string{"hidden revision", "late membership", "session switch", "stale head", "incomplete", "head only"} {
		t.Run(mode, func(t *testing.T) {
			f, c, src := historyCatalog(t, prepareAccess)
			owner := operationOwner{requireHistory: mode != "head only"}
			if owner.start(c, src).blocked {
				t.Fatal("start")
			}
			pin := c.pinned
			calls := 0
			c.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if calls == 1 && mode == "session switch" {
					f.session.session++
				}
				if calls == 2 && mode == "hidden revision" {
					f.inventory.revision++
				}
				return pin(rev, p)
			}
			switch mode {
			case "late membership":
				f.dir.duringRead = func(i int) {
					if i == 0 && f.reads == 2 {
						f.members.users[0].enabled = false
					}
				}
			case "stale head":
				c.pins[0].head[0]++
			case "incomplete":
				c.complete = false
			}
			if rows, ok := owner.permissionReadiness(c); ok || rows != nil || owner.checking || f.dir.events != "" {
				t.Fatal("invalid snapshot", rows)
			}
			if mode == "late membership" || mode == "hidden revision" {
				if f.reads != 2 {
					t.Fatal("missing second observation")
				}
			} else if f.reads != 0 {
				t.Fatal("collected before admission")
			}
		})
	}
}

func TestReadinessDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		name  string
		want  readinessCheck
		alter func(*admittedHistory)
	}{
		{"assignment", checkAssignment, func(f *admittedHistory) { f.effective = nil }},
		{"borrowed membership", checkChangedInputs, func(f *admittedHistory) {
			f.localFixture.during = func(int) { f.members.users[0].enabled = true }
			f.effective = lookupHook{f.effective, func() { f.members.users[0].enabled = false }}
		}},
		{"mapping", checkMappings, func(f *admittedHistory) { f.adjustMappings = func(m *smbInventory) { m.complete = false } }},
		{"history", checkIdentifiers, func(f *admittedHistory) { f.ids.complete = false }},
		{"records", checkPublicRecords, func(f *admittedHistory) { f.records().complete = false }},
		{"roster", checkRoster, func(f *admittedHistory) { f.deny = 3001 }},
		{"effective ACL", checkEffectiveACL, func(f *admittedHistory) { f.alterACL = func(a *aclEvaluation) { a.complete = false } }},
		{"target", checkGrantInputs, func(f *admittedHistory) { f.inventory.complete = false }},
		{"roles", checkPrivileges, func(f *admittedHistory) { f.adjustRoles = func(h *roleInventory) { h.complete = false } }},
		{"lookup", checkLookup, func(f *admittedHistory) { delete(f.effective.(*testDirectory).uids, 1001) }},
		{"first failure", checkMembership, func(f *admittedHistory) { f.extra = true; f.ids.complete = false; f.records().complete = false }},
	} {
		for _, a := range []localAction{prepareAccess, rotateAccess} {
			t.Run(tc.name, func(t *testing.T) {
				owner, o, f, c := readinessCase(t, a)
				tc.alter(f)
				reads := f.reads
				access := f.checks.reads
				rows, ok := owner.permissionReadiness(c)
				expected := readinessReport{phase: o.local.journal.current.Phase, state: bindingUnverified, failed: tc.want}
				if !ok || len(rows) != 1 || rows[42] != expected || f.reads != reads+2 || f.checks.reads != access || f.dir.events != "" || o.pending != nil {
					t.Fatal("diagnostic", a, rows[42], tc.want)
				}
				if a == prepareAccess {
					if _, ok := o.review(prepareAccess, 10, f.request.selection); ok || f.dir.acks != 0 {
						t.Fatal("different action decision")
					}
				}
			})
		}
	}
}

func TestReadinessDiagnosticDrift(t *testing.T) {
	owner, o, f, c := readinessCase(t, prepareAccess)
	preview, ok := o.review(prepareAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	c.pins[0].head = f.dir.pin
	f.extra = true
	pin := c.pinned
	calls := 0
	c.pinned = func(rev uint64, p []installationPin) bool {
		calls++
		if calls == 2 {
			f.extra = false
			f.ids.complete = false
		}
		return pin(rev, p)
	}
	if rows, ok := owner.permissionReadiness(c); ok || rows != nil || f.dir.acks != 1 || owner.checking {
		t.Fatal("different failed checks accepted")
	}
	f.ids.complete = true
	if o.confirm(preview) != accessPrepared {
		t.Fatal("consumed prior preview")
	}
}

func TestReadinessRecordedDrift(t *testing.T) {
	owner, _, f, c := readinessCase(t, rotateAccess)
	f.binding.acl.generation++
	pin := c.pinned
	calls := 0
	c.pinned = func(rev uint64, p []installationPin) bool {
		calls++
		if calls == 2 {
			f.binding.acl.generation++
		}
		return pin(rev, p)
	}
	if rows, ok := owner.permissionReadiness(c); ok || rows != nil {
		t.Fatal("distinct valid observations mismatching one grant")
	}
}

func TestReadinessPreparationPolicy(t *testing.T) {
	owner, _, f, c := readinessCase(t, prepareAccess)
	f.binding.acl.generation = ^uint64(0)
	rows, ok := owner.permissionReadiness(c)
	if !ok || rows[42] != (readinessReport{phase: "initial", failed: checkPreparation}) || f.dir.acks != 0 {
		t.Fatal("generation limit", rows)
	}
}
