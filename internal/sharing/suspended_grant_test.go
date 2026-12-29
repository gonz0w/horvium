// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestSuspendedContainmentRequiresEstablishedACL(t *testing.T) {
	for _, rotated := range []bool{false, true} {
		o, f := containmentCase(t, rotated)
		if r, ok := o.inspectContainment(); !ok || r.containmentRun == 0 {
			t.Fatal("missing baseline", rotated, r)
		}
		f.binding.acl.childFiles = 0
		r, ok := o.inspectContainment()
		if !ok || r.containmentRun != 0 || !r.blocked || !r.possibleExposure {
			t.Fatal("accepted lost inherited file rights", rotated, r)
		}
	}
}

func TestSuspendedOriginalIdentity(t *testing.T) {
	for name, change := range map[string]func(*suspendedControls){
		"membership":      func(c *suspendedControls) { c.members.complete = false },
		"credential":      func(c *suspendedControls) { c.mappings.active[0].binding.generation-- },
		"nonmember":       func(c *suspendedControls) { c.nonmember.credential++ },
		"missing visitor": func(c *suspendedControls) { c.mappings.active = c.mappings.active[:1] },
	} {
		o, f := containmentCase(t, true)
		f.adjustGrant = change
		if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || !r.blocked || !r.possibleExposure || f.reads != 0 {
			t.Fatal(name, r)
		}
		f.adjustGrant = nil
		f.run--
		if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || f.reads != 0 {
			t.Fatal("reused failed run", name, r)
		}
	}
}

func TestSuspendedGrantComparison(t *testing.T) {
	for _, rotated := range []bool{false, true} {
		o, f := containmentCase(t, rotated)
		writes := f.store.writes
		for name, change := range map[string]func(*suspendedSamples){
			"run":              func(v *suspendedSamples) { v.identity.scope.run-- },
			"unrelated user":   func(v *suspendedSamples) { v.identity.members.users[1].generation++ },
			"prior credential": func(v *suspendedSamples) { v.identity.mappings.active[0].binding.generation-- },
			"directory":        func(v *suspendedSamples) { v.identity.records.complete = false },
			"lookup":           func(v *suspendedSamples) { v.identity.file.sambaSID.enabled = false },
			"visitor":          func(v *suspendedSamples) { v.identity.visitor.byUID.uid++ },
			"grantee role":     func(v *suspendedSamples) { nestedRoles(&v.identity.roles, 0, hostAdmin) },
			"visitor role":     func(v *suspendedSamples) { nestedRoles(&v.identity.visitorRoles, 1, helperAccess) },
			"retired":          func(v *suspendedSamples) { v.identity.visitorIDs.assignments[0].state = retiredID },
			"restorable":       func(v *suspendedSamples) { v.identity.ids.restorable.complete = false },
			"root":             func(v *suspendedSamples) { v.acl.root = 0 },
			"epoch":            func(v *suspendedSamples) { v.evaluation.epoch.incarnation-- },
			"decision":         func(v *suspendedSamples) { v.evaluation.rows[0].result = aclDenied },
			"inheritance":      func(v *suspendedSamples) { v.evaluation.rows[len(v.evaluation.rows)-1].result = aclAllowed },
		} {
			f.sampleGrant = change
			r, ok := o.inspectContainment()
			if !ok || r.containmentRun != 0 || !r.blocked || !r.possibleExposure || r.failure.Run != 77 || f.store.writes != writes {
				t.Fatal(name, rotated, r)
			}
		}
	}
}

func TestSuspendedIdentityCallbacks(t *testing.T) {
	for _, repair := range []bool{false, true} {
		_, b := containmentCase(t, true)
		f := &treeCallbackFixture{containmentFixture: b}
		o, ok := openOperator(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		f.adjustGrant = func(c *suspendedControls) { c.nonmember.history.sources[0].files = true }
		f.sampleGrant = func(v *suspendedSamples) {
			rows := []identifierReference{{idKey{uid: 1002}, 8, 31}}
			v.identity.visitorIDs.files.rows = rows
			if repair {
				v.identity.ids.assignments[0].state = retiredID
			}
			f.after = func() {
				if repair {
					v.identity.ids.assignments[0].state = assignedID
				} else {
					rows[0].object++
				}
			}
		}
		if r, ok := o.inspectContainment(); !ok || f.after != nil || r.containmentRun != 0 || !r.possibleExposure || !r.blocked {
			t.Fatal("borrowed history", repair, r)
		}
	}
	owner, f, _, c, src := releasedSuspension(t, false)
	var sample *suspendedSamples
	f.sampleGrant = func(v *suspendedSamples) { sample = v }
	pin := c.pinned
	c.pinned = func(rev uint64, p []installationPin) bool {
		if sample != nil {
			sample.identity.visitorRoles.principals[0].denied = 0
			sample = nil
		}
		return pin(rev, p)
	}
	got := owner.catalogContainment(c, src)
	if !got.blocked || !got.possibleExposure || got.reports != nil || owner.released[42].lastAccessRun != 91 {
		t.Fatal("partial catalog", got)
	}
}
