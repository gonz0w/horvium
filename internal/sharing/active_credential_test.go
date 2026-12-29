// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type credentialReadStore struct {
	permissionStore
	onRead func()
}

func (s credentialReadStore) read() (string, bool) {
	data, ok := s.permissionStore.read()
	s.onRead()
	return data, ok
}

func TestCredentialAtPreparationPublication(t *testing.T) {
	for _, at := range []int{1, 2, 3} {
		f, s := localCase()
		p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		p.journal.afterPublish = func() bool {
			if f.store.writes == at {
				clean := *f.lifecycle
				f.lifecycle.incarnation++
				f.lifecycle = &clean
			}
			return true
		}
		r, ok := p.selectLocal(9, s)
		if at == 1 {
			if ok || p.pending.operation != 0 {
				t.Error("stale reservation")
			}
		} else if !ok || p.apply(r) != permissionUncertain || f.store.writes != at || p.apply(r) != permissionRefused {
			t.Error("stale preparation or replay", at)
		}
	}
}

func TestActiveCredentialAcrossAccess(t *testing.T) {
	for _, at := range []string{"grant", "before collection", "collection", "head", "admission"} {
		t.Run(at, func(t *testing.T) {
			p, f, s := completedLocal(t, true)
			f.target.current.contents = populatedTree
			c := newStricterCase(t)
			reads := 0
			p.journal.store = credentialReadStore{f.store, func() {
				reads++
				if (at == "grant" || at == "before collection") && reads == 2 || at == "head" && reads == 3 {
					f.lifecycle.binding.active = false
				}
			}}
			if at == "grant" {
				if _, ok := p.establishedGrant(9, s); ok {
					t.Fatal("accepted retired credential")
				}
				return
			}
			var checks recoveryChecks
			check := p.compareAccess(9, s, 77, c.f.accessControl, identityPins{}, &checks, func(*identityPins) (accessResults, bool) {
				if at == "before collection" {
					t.Fatal("collected with a retired credential")
				}
				// The second observation uses independent storage.
				clean := *f.lifecycle
				if at == "collection" {
					f.lifecycle.operation++
				}
				f.lifecycle = &clean
				return c.results()
			})
			if at == "before collection" {
				if check != failedPreconditions {
					t.Fatal("missed retirement", check)
				}
				return
			}
			if at == "admission" {
				if check != "" || !checks.valid() {
					t.Fatal("initial admission", check)
				}
				f.lifecycle.phase = reconcile
				if checks.valid() {
					t.Fatal("accepted changed phase")
				}
			} else if check != failedCollection {
				t.Fatal("stale access", check)
			}
		})
	}
}

func (b *baselineProvider) rotationAuthority(r rotationRequest) (permissionAuthority, uint64) {
	if b.onDecision != nil {
		b.onDecision()
	}
	return b.operatorFixture.rotationAuthority(r)
}

func TestActiveCredentialAtWithdrawal(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		for _, at := range []string{"preview", "before intent", "intent"} {
			o, f, s := operatorCase(t, action)
			b := &baselineProvider{operatorFixture: f}
			o.guard.operatorBackend = b
			b.onDecision = func() {
				if len(b.trees) == 1 && at != "intent" {
					f.lifecycle.binding.generation++
				}
			}
			if at == "preview" {
				if _, ok := o.review(action, 10, s); ok || o.pending != nil {
					t.Error("stale preview", action)
				}
				continue
			}
			p := o.local
			p.backend = b
			wantWrites := 3
			wantRotate, wantRemove := rotationRefused, removalRefused
			if at == "intent" {
				wantWrites = 4
				wantRotate, wantRemove = rotationUncertain, removalUncertain
				p.journal.afterPublish = func() bool { f.lifecycle.service++; return true }
			}
			if action == rotateAccess && p.rotateLocal(f.approved) != wantRotate || action == removeAccess && p.removeLocal(f.request) != wantRemove {
				t.Error("unexpected result", action, at)
			}
			if at == "intent" && (p.owner != nil || action == rotateAccess && p.rotateLocal(f.approved) != rotationRefused ||
				action == removeAccess && p.removeLocal(f.request) != removalRefused) {
				t.Error("replayed an uncertain withdrawal", action)
			}
			if f.store.writes != wantWrites || len(b.trees) != 1 || f.calls+f.retiredCalls != 0 {
				t.Error("continued after drift", action, at, f.store.writes, len(b.trees))
			}
		}
	}
}
