// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

// Each observation has its own storage. A fresh observation can still
// match the approved tree after an earlier borrowed row changes.
type baselineProvider struct {
	*operatorFixture
	trees      []preservationTree
	onDecision func()
}

func (b *baselineProvider) borrow(h preservationTree) preservationTree {
	h.rows = slices.Clone(h.rows)
	b.trees = append(b.trees, h)
	return h
}

func (b *baselineProvider) rotationTree(r rotationRequest) preservationTree {
	return b.borrow(b.operatorFixture.rotationTree(r))
}

func (b *baselineProvider) preservation(r removalRequest) preservationTree {
	return b.borrow(b.operatorFixture.preservation(r))
}

func (b *baselineProvider) removalAuthority(r removalRequest) (permissionAuthority, uint64) {
	if b.onDecision != nil {
		b.onDecision()
	}
	return b.operatorFixture.removalAuthority(r)
}

func TestRemovalBaselineDecision(t *testing.T) {
	for _, point := range []string{"preview", "before intent", "after intent"} {
		t.Run(point, func(t *testing.T) {
			o, f, s := operatorCase(t, removeAccess)
			b := &baselineProvider{operatorFixture: f}
			o.guard.operatorBackend = b
			b.onDecision = func() {
				if len(b.trees) == 1 && point != "after intent" || len(b.trees) == 2 && point == "after intent" {
					b.trees[len(b.trees)-1].rows[8].gid++
				}
			}
			switch point {
			case "preview":
				if _, ok := o.review(removeAccess, 10, s); ok || o.pending != nil {
					t.Fatal("issued stale review")
				}
			case "before intent":
				o.local.backend = b
				if o.local.removeLocal(f.request) != removalRefused || f.store.writes != 3 {
					t.Fatal("published stale intent")
				}
			case "after intent":
				o.local.backend = b
				if o.local.removeLocal(f.request) != removalUncertain || f.store.writes != 4 {
					t.Fatal("continued with stale baseline")
				}
			}
			if f.calls != 0 || f.lifecycle.phase != activeCredential {
				t.Fatal("started withdrawal")
			}
		})
	}
}

func TestBorrowedWithdrawalTrees(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		label := "rotation"
		if action == removeAccess {
			label = "removal"
		}
		for _, point := range []string{"intent", "terminal first", "terminal second", "reordered"} {
			t.Run(label+"/"+point, func(t *testing.T) {
				o, f, _ := operatorCase(t, action)
				p := o.local
				b := &baselineProvider{operatorFixture: f}
				p.backend = b
				p.journal.afterPublish = func() bool {
					if point == "reordered" {
						for _, h := range b.trees {
							slices.Reverse(h.rows)
						}
					} else if point == "intent" && f.store.writes == 4 || point == "terminal first" && f.store.writes == 5 {
						b.trees[0].rows[8].content[0]++
					} else if point == "terminal second" && f.store.writes == 5 {
						b.trees[1].rows[8].acl[0]++
					}
					return true
				}
				if point == "reordered" {
					if action == rotateAccess && p.rotateLocal(f.approved) != rotationComplete || action == removeAccess && p.removeLocal(f.request) != removalComplete {
						t.Fatal("reordered evidence refused")
					}
					return
				}
				if action == rotateAccess {
					if p.rotateLocal(f.approved) != rotationUncertain || p.rotateLocal(f.approved) != rotationRefused {
						t.Fatal("rotation succeeded or replayed")
					}
				} else if p.removeLocal(f.request) != removalUncertain || p.removeLocal(f.request) != removalRefused {
					t.Fatal("removal succeeded or replayed")
				}
				if p.owner != nil {
					t.Fatal("retained owner")
				}
				if point == "intent" {
					if len(b.trees) != 1 || f.store.writes != 4 || f.calls+f.retiredCalls != 0 || f.lifecycle.phase != activeCredential {
						t.Fatal("started withdrawal")
					}
				} else if f.store.writes != 5 || f.calls+f.retiredCalls != 1 || f.lifecycle.phase != reconcile {
					t.Fatal("lost history or missing hold")
				} else if action == rotateAccess {
					if status, _ := readRotation(f.store, 42, f.store.head(), 9, 10); status != rotationComplete {
						t.Fatal("lost rotation history")
					}
				} else if status, _ := readRemoval(f.store, 42, f.store.head(), 9, 10); status != removalComplete {
					t.Fatal("lost removal history")
				}
			})
		}
	}
}

func TestWithdrawalPreviewTreeLifetime(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f, s := operatorCase(t, action)
		b := &baselineProvider{operatorFixture: f}
		o.guard.operatorBackend = b
		r, ok := o.review(action, 10, s)
		if !ok || len(b.trees) != 1 {
			t.Fatal("missing preview")
		}
		// The preview has returned its borrowed rows. Confirmation must
		// use the approved digest with new observations.
		b.trees[0].rows[8].name = "reused"
		got := o.confirm(r)
		if action == rotateAccess && got != accessRotated || action == removeAccess && got != accessRemoved {
			t.Fatal("retained preview storage", action, got)
		}
	}
}
