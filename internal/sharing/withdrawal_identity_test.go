// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestWithdrawalBorrowedAccount(t *testing.T) {
	for _, when := range []string{"retirement", "replacement", "cutover", "removal", "after intent"} {
		t.Run(when, func(t *testing.T) {
			p, b := rotationCase(t)
			change := func() { b.members.users[1].generation++ }
			switch when {
			case "retirement":
				b.beforeReplacement = change
			case "replacement":
				b.afterReplacement = change
			case "cutover":
				b.duringCutover = func(*cutoverProof) { change() }
			case "after intent":
				b.localFixture.during = func(int) {
					if b.store.writes == 4 {
						change()
					}
				}
			case "removal":
				b.finalWithdrawalCheck = change
				if p.removeLocal(b.request) != removalUncertain || b.store.writes != 4 || b.lifecycle.phase != reconcile {
					t.Fatal("published removal despite changed membership")
				}
				return
			}
			if p.rotateLocal(b.approved) != rotationUncertain || b.store.writes != 4 {
				t.Fatal("published rotation despite changed membership")
			}
			if when == "after intent" && b.retiredCalls != 0 || when == "retirement" && b.replacementCalls != 0 {
				t.Fatal("advanced past drift")
			}
		})
	}
}

func TestWithdrawalIdentityStages(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for stage := range 5 {
			for name, change := range map[string]func(*withdrawalIdentity){
				"stage":         func(x *withdrawalIdentity) { x.stage++ },
				"scope":         func(x *withdrawalIdentity) { x.scope.run++ },
				"other":         func(x *withdrawalIdentity) { x.members.users[1].generation++ },
				"group":         func(x *withdrawalIdentity) { x.members.groups[2].generation++ },
				"edge":          func(x *withdrawalIdentity) { x.members.supplementary[2].gid = 2001 },
				"history":       func(x *withdrawalIdentity) { x.ids.assignments[0].state = retiredID },
				"visitor":       func(x *withdrawalIdentity) { x.visitorIDs.restorable.complete = false },
				"epoch":         func(x *withdrawalIdentity) { x.roles.epoch.incarnation++ },
				"admin":         func(x *withdrawalIdentity) { nestedRoles(&x.roles, 0, hostAdmin) },
				"visitor admin": func(x *withdrawalIdentity) { nestedRoles(&x.visitorRoles, 1, managementAccess) },
			} {
				o, f, s := operatorCase(t, action)
				r, ok := o.review(action, 10, s)
				if !ok {
					t.Fatal("review")
				}
				change(&f.evidence.identities[stage])
				if o.confirm(r) != accessUncertain || f.lifecycle.phase != reconcile || f.replacementCalls != 0 || f.store.writes != 4 || o.confirm(r) != accessRefused || f.calls+f.retiredCalls != 1 {
					t.Fatal(action, stage, name)
				}
			}
		}
	}
}

func TestWithdrawalIdentityCallbacks(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for _, kind := range []string{"order", "account", "visitor", "role"} {
			o, f, s := operatorCase(t, action)
			r, ok := o.review(action, 10, s)
			if !ok {
				t.Fatal("review")
			}
			changed := false
			change := func() {
				changed = true
				x := &f.evidence.identities[2]
				switch kind {
				case "account":
					x.members.users[1].generation++
				case "visitor":
					x.visitorIDs.assignments[0].generation++
				case "role":
					x.roles.principals[0].denied = 0
				case "order":
					slices.Reverse(x.members.users)
					slices.Reverse(x.members.groups)
					slices.Reverse(x.members.supplementary)
					slices.Reverse(x.ids.assignments)
					slices.Reverse(x.visitorIDs.assignments)
				}
			}
			f.duringCutover = func(*cutoverProof) { change() }
			f.finalWithdrawalCheck = change
			want := accessUncertain
			if kind == "order" {
				want = accessRotated
				if action == removeAccess {
					want = accessRemoved
				}
			}
			if got := o.confirm(r); got != want || !changed || want == accessUncertain && (f.lifecycle.phase != reconcile || f.store.writes != 4) {
				t.Fatal(action, kind, got)
			}
		}
	}
}

func TestWithdrawalReviewInventory(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f, s := operatorCase(t, action)
		r, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("review")
		}
		f.members.users[1].generation++
		f.supplyIdentities()
		if o.confirm(r) != accessRefused || f.store.writes != 3 || f.calls+f.retiredCalls != 0 || o.confirm(r) != accessRefused {
			t.Fatal("replaced reviewed membership", action)
		}
	}
}
