// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

func TestInterruptedNonmemberPublicRecords(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f := isolationCase(t, action)
		f.state = observedDisabled
		f.duringRead = func(v *interruptedSamples) {
			p := v.source.(*publicRecords)
			p.passwd = strings.Replace(p.passwd, "visitor:*:1002", "visitor:*:1003", 1)
		}
		for _, inspect := range []func() (recoveryReport, bool){o.reconcile, o.inspectContainment} {
			r, ok := inspect()
			if !ok || !r.blocked || !r.possibleExposure || r.interrupted.run != 0 || r.containmentRun != 0 {
				t.Fatal("accepted changed nonmember UID", action, r)
			}
		}
	}
}

func TestInterruptedNonmemberControls(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f := interruptedCase(t, action)
		f.state = observedPrior
		f.adjust = func(c *interruptedControls) { c.nonmember.credential++ }
		if r, ok := o.reconcile(); !ok || !r.blocked || !r.possibleExposure || f.reads != 0 || r.interrupted.run != 0 {
			t.Fatal("collected without approved binding", r)
		}
		f.adjust = nil
		f.run--
		if r, ok := o.reconcile(); !ok || f.reads != 0 || r.interrupted.run != 0 {
			t.Fatal("reused failed run", r)
		}
	}
}

func TestInterruptedNonmemberSamples(t *testing.T) {
	for name, change := range map[string]func(*interruptedSamples){
		"disabled":        func(v *interruptedSamples) { v.mappings.mappings[0].enabled = false },
		"retired":         func(v *interruptedSamples) { v.nonmemberIDs.assignments[1].state = retiredID },
		"missing history": func(v *interruptedSamples) { v.nonmemberIDs.files.complete = false },
		"nested admin":    func(v *interruptedSamples) { nestedRoles(&v.nonmemberRoles, 3, sambaAdmin) },
		"epoch":           func(v *interruptedSamples) { v.nonmemberRoles.epoch.incarnation-- },
		"reverse":         func(v *interruptedSamples) { v.nonmemberDirectory.sambaSID.credentialGeneration++ },
		"group":           func(v *interruptedSamples) { v.nonmemberDirectory.groupIDs[0].generation++ },
		"lookup": func(v *interruptedSamples) {
			v.effective = lookupHook{v.effective, func() { v.nonmemberRoles.principals[0].denied = 0 }}
		},
	} {
		for _, action := range []localAction{rotateAccess, removeAccess} {
			o, f := isolationCase(t, action)
			f.state = observedWithdrawal
			if action == rotateAccess {
				f.state = observedSuccessor
			}
			f.duringRead = change
			r, ok := o.inspectContainment()
			if !ok || !r.possibleExposure || !r.blocked || r.interrupted.run != 0 || r.containmentRun != 0 || f.reads != 1 {
				t.Fatal(name, action, r)
			}
		}
	}
}

func TestInterruptedReferenceTokens(t *testing.T) {
	for _, drift := range []bool{false, true} {
		o, f := interruptedCase(t, rotateAccess)
		f.state = observedSuccessor
		f.adjust = func(c *interruptedControls) { c.nonmember.history.sources[0].files = true }
		f.duringRead = func(v *interruptedSamples) {
			rows := []identifierReference{{idKey{uid: 1002}, 8, 31}, {idKey{uid: 1002}, 8, 32}}
			v.nonmemberIDs.files.rows = rows
			v.effective = lookupHook{v.effective, func() {
				rows[0], rows[1] = rows[1], rows[0]
				if drift {
					rows[0].object = 43
				}
			}}
		}
		if r, ok := o.reconcile(); !ok || (r.interrupted.run == 0) != drift || !r.possibleExposure || !r.blocked {
			t.Fatal(drift, r)
		}
	}
}

type interruptedAuthorityFixture struct {
	*interruptedFixture
	after func()
}

func (f *interruptedAuthorityFixture) recoveryAuthority(id, operation uint64) (permissionAuthority, uint64) {
	if f.after != nil {
		f.after()
		f.after = nil
	}
	return f.recoveryFixture.recoveryAuthority(id, operation)
}

func TestInterruptedAuthorityCannotRepairHistory(t *testing.T) {
	for _, lookup := range []bool{false, true} {
		_, b := interruptedCase(t, removeAccess)
		f := &interruptedAuthorityFixture{interruptedFixture: b}
		o, ok := openOperator(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		f.state = observedWithdrawal
		f.duringRead = func(v *interruptedSamples) {
			change := func() {
				row := &v.nonmemberIDs.assignments[0]
				row.state = retiredID
				f.after = func() { row.state = assignedID }
			}
			if lookup {
				v.effective = lookupHook{v.effective, change}
			} else {
				change()
			}
		}
		if r, ok := o.reconcile(); !ok || f.after != nil || !r.blocked || !r.possibleExposure || r.interrupted.run != 0 {
			t.Fatal(lookup, r)
		}
	}
}
