// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestPreparationInventoryReview(t *testing.T) {
	for _, unchanged := range []bool{false, true} {
		for _, kind := range []string{"user", "group", "edge", "mapping", "binding", "order"} {
			o, f, s := operatorCase(t, prepareAccess)
			if unchanged {
				f.binding.acl = syntheticGrant().acl
			}
			addOther(f.localFixture)
			f.members.groups = append(f.members.groups, groupRef{"spare", 4001, 9})
			r, ok := o.review(prepareAccess, 10, s)
			if !ok {
				t.Fatal("preview", kind)
			}
			want := accessRefused
			switch kind {
			case "user":
				f.members.users[1].fileOnly = true
			case "group":
				f.members.groups[3].generation++
			case "edge":
				f.members.supplementary[2].gid = 4001
			case "mapping":
				f.adjustMappings = nil
			case "binding", "order":
				prior := f.adjustMappings
				f.adjustMappings = func(h *smbInventory) {
					prior(h)
					if kind == "binding" {
						h.active[1].binding.generation++
						return
					}
					h.active[1].label = 88
					slices.Reverse(h.mappings)
					slices.Reverse(h.active)
				}
				if kind == "order" {
					slices.Reverse(f.members.users)
					slices.Reverse(f.members.groups)
					slices.Reverse(f.members.supplementary)
					want = accessPrepared
					if unchanged {
						want = accessUnchanged
					}
				}
			}
			if got := o.confirm(r); got != want || o.confirm(r) != accessRefused || want == accessRefused && (f.store.writes != 1 || f.steps != "") {
				t.Errorf("%s unchanged=%v result=%v writes=%d", kind, unchanged, got, f.store.writes)
			}
		}
	}
}

func TestPreparationInventoryAfterIntent(t *testing.T) {
	for _, at := range []int{3, 4} {
		f, s := localCase()
		p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		r, ok := p.selectLocal(9, s)
		if !ok {
			t.Fatal("preview")
		}
		f.during = func(i int) {
			if i == at {
				f.members.users = slices.Clone(f.members.users)
				f.members.users[1].generation++
			}
		}
		if p.apply(r) != permissionUncertain || f.store.writes != 2 || p.apply(r) != permissionRefused || at == 3 && f.steps != "" || at == 4 && f.steps != "W" {
			t.Error("drift after intent", at, f.steps)
		}
	}
}

func TestInventoryReadinessAgreement(t *testing.T) {
	for _, mode := range []string{"active", "released", "selected"} {
		for _, kind := range []string{"membership", "mapping", "directory", "order"} {
			f, c, src := historyCatalog(t, prepareAccess)
			owner := &operationOwner{requireHistory: true}
			op := owner.start(c, src).installations[42].operator
			if op == nil || mode != "active" && !op.release() {
				t.Fatal("setup")
			}
			addOther(f.localFixture)
			reads := f.reads
			f.localFixture.during = func(i int) {
				if i != reads+2 {
					return
				}
				switch kind {
				case "membership":
					f.members.users = slices.Clone(f.members.users)
					f.members.users[1].fileOnly = true
				case "mapping":
					f.adjustMappings = nil
				case "directory":
					addDirectoryAccount(f.records())
				case "order":
					slices.Reverse(f.members.users)
					slices.Reverse(f.members.groups)
					slices.Reverse(f.members.supplementary)
				}
			}
			var rows map[uint64]readinessReport
			var ok bool
			switch mode {
			case "active":
				rows, ok = owner.permissionReadiness(c)
			case "released":
				rows, ok = owner.restoreReadiness(c, src)
			case "selected":
				var opened map[uint64]*localOperator
				opened, rows, ok = owner.restoreSelected(c, src, []uint64{42})
				if kind != "order" && (opened != nil || len(owner.held) != 0 || len(owner.released) != 1) {
					t.Error("partial admission", kind)
				}
			}
			if ok != (kind == "order") || !ok && rows != nil || ok && rows[42].state != needsPreparation || f.reads != reads+2 || f.dir.acks != 0 {
				t.Error(mode, kind, rows, ok)
			}
		}
	}
}

func TestPreparationInventoryPublication(t *testing.T) {
	for _, at := range []int{1, 2, 3} {
		f, s := localCase()
		p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		p.journal.afterPublish = func() bool {
			if f.store.writes == at {
				f.members.users[1].generation++
			}
			return true
		}
		r, ok := p.selectLocal(9, s)
		if at == 1 {
			if ok || p.pending.operation != 0 || p.last != 9 {
				t.Fatal("returned invalid preview")
			}
		} else if !ok || p.apply(r) != permissionUncertain || p.apply(r) != permissionRefused || p.unresolved.operation != 9 {
			t.Fatal("reported success or replayed", at)
		}
		if f.store.writes != at || at < 3 && f.steps != "" || at == 3 && f.steps != "W" {
			t.Fatal("continued past drift", at)
		}
		restarted, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok || restarted.pendingIdentities.groups != nil || restarted.apply(r) != permissionRefused {
			t.Fatal("restored volatile approval", at)
		}
	}
}

func TestReadinessPendingInventory(t *testing.T) {
	owner, o, f, c := readinessCase(t, prepareAccess)
	r, ok := o.review(prepareAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	c.pins[0].head = f.dir.pin
	f.members.users[1].generation++
	rows, ok := owner.permissionReadiness(c)
	if !ok || rows[42].failed != checkReservation || rows[42].state != bindingUnverified || f.dir.acks != 1 {
		t.Error("missed stale reservation", rows)
	}
	if !o.cancel(r) || o.local.pending.operation != 0 || o.local.pendingIdentities.groups != nil {
		t.Fatal("retained cancelled inventory")
	}
	rows, ok = owner.permissionReadiness(c)
	if !ok || rows[42].state != needsPreparation || o.confirm(r) != accessRefused {
		t.Fatal("cancelled approval still applied", rows)
	}
}
