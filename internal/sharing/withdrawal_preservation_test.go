// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestWithdrawalBorrowedActivityAtReplacement(t *testing.T) {
	p, b := rotationCase(t)
	b.afterReplacement = func() { b.evidence.activity[2].handles[0].closed = false }
	if p.rotateLocal(b.approved) != rotationUncertain || b.lifecycle.phase != reconcile || b.store.writes != 4 {
		t.Fatal("recorded rotation after retired handle evidence changed")
	}
}

func (b *removalBackend) stageFiles(h preservationTree) [5]withdrawalFilesystem {
	var files [5]withdrawalFilesystem
	index := h.index()
	for i, a := range b.evidence.activity {
		v := &files[i]
		v.stage = a.stage
		v.tree = preservationTree{true, a.scope, slices.Clone(h.rows)}
		v.acl = b.request.baseline.acl
		v.evaluation = fixtureEvaluation(b.registration, b.revision, v.acl, a.scope.epoch)
		v.objects = b.request.baseline.objects
		for j := range v.objects {
			row := &v.objects[j]
			row.scope = a.scope
			row.content = index[row.id].content
		}
	}
	return files
}

func TestWithdrawalStagePreservation(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for stage := range 5 {
			for name, change := range map[string]func(*withdrawalFilesystem){
				"stage":       func(v *withdrawalFilesystem) { v.stage++ },
				"missing":     func(v *withdrawalFilesystem) { v.tree.complete = false },
				"epoch":       func(v *withdrawalFilesystem) { v.tree.scope.epoch.incarnation++ },
				"unrelated":   func(v *withdrawalFilesystem) { v.tree.rows[8].name = "changed" },
				"old handle":  func(v *withdrawalFilesystem) { v.tree.rows[7].content[0]++ },
				"root grant":  func(v *withdrawalFilesystem) { v.acl.root = 0 },
				"inheritance": func(v *withdrawalFilesystem) { v.acl.childFiles = 0 },
				"decision":    func(v *withdrawalFilesystem) { v.evaluation.rows[0].result = aclDenied },
				"scope":       func(v *withdrawalFilesystem) { v.objects[0].scope.run++ },
				"duplicate":   func(v *withdrawalFilesystem) { v.objects[2] = v.objects[1] },
				"group ACL":   func(v *withdrawalFilesystem) { v.objects[1].checks.group = decisions{} },
				"rights":      func(v *withdrawalFilesystem) { v.objects[1].group = 0 },
			} {
				o, f, s := operatorCase(t, action)
				p, ok := o.review(action, 10, s)
				if !ok {
					t.Fatal("preview")
				}
				files := &f.rotationFiles
				if action == removeAccess {
					files = &f.evidence.filesystems
				}
				change(&files[stage])
				if o.confirm(p) != accessUncertain || f.lifecycle.phase != reconcile || f.replacementCalls != 0 || f.store.writes != 4 || o.confirm(p) != accessRefused || f.calls+f.retiredCalls != 1 {
					t.Fatal(action, stage, name)
				}
			}
		}
	}
}

func TestWithdrawalEvidenceBeforeCompletion(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for _, kind := range []string{"tree", "activity", "mapping", "order"} {
			o, f, s := operatorCase(t, action)
			p, ok := o.review(action, 10, s)
			if !ok {
				t.Fatal("review")
			}
			changed := false
			change := func() {
				changed = true
				files := &f.rotationFiles
				if action == removeAccess {
					files = &f.evidence.filesystems
				}
				switch kind {
				case "tree":
					files[1].tree.rows[8].acl[0]++
				case "activity":
					f.evidence.activity[3].sessions[1].reconnectDenied = false
				case "mapping":
					f.evidence.dispositions[2].inventory.mappings[0].enabled = true
				case "order":
					for i := range files {
						slices.Reverse(files[i].tree.rows)
						slices.Reverse(f.evidence.activity[i].sessions)
						slices.Reverse(f.evidence.dispositions[i].inventory.mappings)
					}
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
			if got := o.confirm(p); got != want || !changed || want == accessUncertain && (f.lifecycle.phase != reconcile || f.store.writes != 4) {
				t.Fatal(action, kind, got, changed)
			}
		}
	}
}
