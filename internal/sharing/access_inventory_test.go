// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestLocalInventoryBeforePublicRead(t *testing.T) {
	for _, kind := range []string{"membership", "mount", "export", "repair"} {
		t.Run(kind, func(t *testing.T) {
			f, s := localCase()
			f.inventory.mounts = append(f.inventory.mounts, mountRecord{51, 1, 31, 33, "/other"})
			f.inventory.otherExports = []exportRecord{{31, 33, "/other/files"}}
			if kind == "repair" {
				f.inventory.mounts[0].generation++
			}
			source := f.source
			calls := 0
			f.source = pairFunc(func() publicPair {
				calls++
				if calls == 1 {
					switch kind {
					case "membership":
						f.members.users[1].generation++
					case "mount":
						f.inventory.mounts[1].generation++
					case "export":
						f.inventory.otherExports[0].path = "/other/changed"
					case "repair":
						f.inventory.mounts[0].generation--
					}
				}
				return source.snapshot()
			})
			p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
			if !ok {
				t.Fatal("open")
			}
			if _, ok := p.selectLocal(9, s); ok || f.store.writes != 0 {
				t.Fatal("accepted changed inventory")
			}
		})
	}
}

func TestAccessInventoryContinuity(t *testing.T) {
	for _, kind := range []string{"borrowed", "fresh", "mapping", "binding", "reorder"} {
		t.Run(kind, func(t *testing.T) {
			p, f, s := completedLocal(t, true)
			f.target.current.contents = populatedTree
			c := newStricterCase(t)
			addOther(f)
			collect := func() (accessResults, bool) {
				switch kind {
				case "borrowed":
					f.members.users[1].shell = "/bin/sh"
				case "fresh":
					f.members.users = slices.Clone(f.members.users)
					f.members.users[1].fileOnly = true
				case "mapping":
					f.adjustMappings = nil
				case "binding", "reorder":
					prior := f.adjustMappings
					f.adjustMappings = func(h *smbInventory) {
						prior(h)
						if kind == "binding" {
							h.active[2].binding.generation++
							return
						}
						slices.Reverse(h.mappings)
						slices.Reverse(h.active)
						h.active[0].label = 99
					}
					slices.Reverse(f.members.users)
					slices.Reverse(f.members.groups)
					slices.Reverse(f.members.supplementary)
				}
				return c.results()
			}
			if p.verifyAccess(9, s, 77, c.f.accessControl, collect) != (kind == "reorder") {
				t.Fatal("inventory decision")
			}
		})
	}
}

func TestOutageInventoryAdmission(t *testing.T) {
	for _, mode := range []string{"all checkpoints", "membership", "label"} {
		late := mode != "all checkpoints"
		owner, _, f, c := readinessCase(t, rotateAccess)
		requestOutage(f.recoveryFixture)
		supply := f.checks.during
		var borrowed *continuityIdentity
		f.checks.during = func(v *recoverySamples) {
			supply(v)
			if late {
				borrowed = v.continuity[3].identity
				return
			}
			for i := range v.continuity {
				v.continuity[i].identity.members.users[1].generation++
			}
		}
		pin := c.pinned
		c.pinned = func(rev uint64, p []installationPin) bool {
			if borrowed != nil {
				if mode == "label" {
					borrowed.mappings.active[0].label++
				} else {
					borrowed.members.users[1].generation++
				}
				borrowed = nil
			}
			return pin(rev, p)
		}
		reads := f.checks.reads
		got := owner.auditAccess(c, nil)
		if !got.possibleExposure || got.blocked != late || late && got.reports != nil || !late && got.reports[42].failure.Check != failedCollection || f.checks.reads != reads+1 || borrowed != nil {
			t.Errorf("mode=%s result=%v", mode, got)
		}
	}
}

func TestAccessInventoryCatalogRecheck(t *testing.T) {
	for _, side := range []string{"before", "after"} {
		owner, _, f, c := readinessCase(t, rotateAccess)
		var borrowed *activeBinding
		sampled := false
		f.checks.during = func(*recoverySamples) { sampled = true }
		f.adjustMappings = func(h *smbInventory) {
			if sampled == (side == "after") {
				borrowed = &h.active[0]
			}
		}
		pin := c.pinned
		changed := false
		c.pinned = func(rev uint64, p []installationPin) bool {
			if sampled && borrowed != nil {
				borrowed.binding.generation++
				changed = true
				borrowed = nil
			}
			return pin(rev, p)
		}
		reads := f.checks.reads
		got := owner.auditAccess(c, nil)
		if !changed || !got.blocked || !got.possibleExposure || got.reports != nil || f.checks.reads != reads+1 {
			t.Fatal(side, got)
		}
	}
}

func TestAccessInventoryHold(t *testing.T) {
	o, f, _ := recoveryCase(t, rotateAccess)
	f.checks.during = func(*recoverySamples) { f.members.users[1].generation++ }
	r, ok := o.reconcile()
	if !ok || r.phase != "suspended" || !r.possibleExposure || r.accessRun != 0 || r.failure.Check != failedCollection {
		t.Fatal("missing suspension", r)
	}
	reads := f.checks.reads
	if r, ok = o.reconcile(); !ok || r.phase != "suspended" || f.checks.reads != reads {
		t.Fatal("replayed access", r)
	}
}
