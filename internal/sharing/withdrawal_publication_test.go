// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestWithdrawalFinalPublication(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		label := "rotation"
		if action == removeAccess {
			label = "removal"
		}
		changes := []string{"unchanged", "stage tree", "stage mapping", "stage activity", "stage session", "stage membership",
			"final tree", "final session", "final handle", "lifecycle"}
		if action == removeAccess {
			changes = append(changes, "final membership", "removal baseline")
		}
		for _, change := range changes {
			t.Run(label+"/"+change, func(t *testing.T) {
				p, f := rotationCase(t)
				var proof *cutoverProof
				f.duringCutover = func(v *cutoverProof) { proof = v }
				p.journal.afterPublish = func() bool {
					if f.store.writes != 5 {
						return true
					}
					e := &f.evidence
					tree, activity := e.tree, e.finalActivity
					files := &e.filesystems
					if action == rotateAccess {
						tree, activity = proof.access.inventory, proof.activity
						files = &f.rotationFiles
					}
					switch change {
					case "stage tree":
						files[0].tree.rows[8].content[0]++
					case "stage mapping":
						e.dispositions[1].inventory.mappings[0].enabled = false
					case "stage activity":
						e.activity[2].handles[0].closed = false
					case "stage session":
						e.activity[3].sessions[0].reconnectDenied = false
					case "stage membership":
						e.identities[4].members.users[0].generation++
					case "final tree":
						tree.rows[8].acl[0]++
					case "final session":
						activity.sessions[0].closed = false
					case "final handle":
						activity.handles[0].closed = false
					case "final membership":
						e.members.users[0].generation++
					case "removal baseline":
						f.lifecycle.removal.objects[0].generation++
					case "lifecycle":
						f.lifecycle.incarnation++
					}
					return true
				}
				if change == "unchanged" {
					if action == rotateAccess && p.rotateLocal(f.approved) != rotationComplete ||
						action == removeAccess && p.removeLocal(f.request) != removalComplete {
						t.Fatal("refused unchanged evidence")
					}
					return
				}
				if action == rotateAccess {
					if p.rotateLocal(f.approved) != rotationUncertain || p.rotateLocal(f.approved) != rotationRefused {
						t.Fatal("reported rotation success or replayed")
					}
					if status, generation := readRotation(f.store, 42, f.store.head(), 9, 10); status != rotationComplete || generation != 3 {
						t.Fatal("lost rotation history")
					}
				} else {
					if p.removeLocal(f.request) != removalUncertain || p.removeLocal(f.request) != removalRefused {
						t.Fatal("reported removal success or replayed")
					}
					if status, generation := readRemoval(f.store, 42, f.store.head(), 9, 10); status != removalComplete || generation != 7 {
						t.Fatal("lost removal history")
					}
				}
				if f.lifecycle.phase != reconcile || p.owner != nil || f.store.writes != 5 || f.retiredCalls+f.calls != 1 {
					t.Fatal("missing hold or repeated effects")
				}
			})
		}
	}
}
