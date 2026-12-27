// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"slices"
	"testing"
)

func TestTargetOverlap(t *testing.T) {
	for name, change := range map[string]func(*targetInventory){
		"incomplete":             func(v *targetInventory) { v.complete = false },
		"no revision":            func(v *targetInventory) { v.revision = 0 },
		"missing mount":          func(v *targetInventory) { v.mounts = nil },
		"wrong path":             func(v *targetInventory) { v.mounts[0].path = "/elsewhere" },
		"wrong mount":            func(v *targetInventory) { v.mounts[0].mount++ },
		"remounted":              func(v *targetInventory) { v.mounts[0].generation++ },
		"substituted pool":       func(v *targetInventory) { v.mounts[0].poolGUID++ },
		"substituted filesystem": func(v *targetInventory) { v.mounts[0].filesystemGUID++ },
		"duplicate":              func(v *targetInventory) { v.mounts = append(v.mounts, v.mounts[0]) },
		"stacked mount":          func(v *targetInventory) { v.mounts = append(v.mounts, mountRecord{50, 1, 31, 33, "/fixture/files"}) },
		"repeated mount id":      func(v *targetInventory) { v.mounts = append(v.mounts, mountRecord{41, 1, 31, 33, "/elsewhere"}) },
		"alternate mount":        func(v *targetInventory) { v.mounts = append(v.mounts, mountRecord{50, 1, 31, 32, "/elsewhere"}) },
		"nested mount": func(v *targetInventory) {
			v.mounts = append(v.mounts, mountRecord{50, 1, 31, 33, "/fixture/files/a/b"})
		},
		"unclean mount": func(v *targetInventory) {
			v.mounts = append(v.mounts, mountRecord{50, 1, 31, 33, "/other/../fixture/files"})
		},
		"export alias":   func(v *targetInventory) { v.otherExports = []exportRecord{{31, 32, "/elsewhere"}} },
		"unknown export": func(v *targetInventory) { v.otherExports = []exportRecord{{31, 0, "/elsewhere"}} },
		"unclean export": func(v *targetInventory) { v.otherExports = []exportRecord{{31, 33, "/fixture//files"}} },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, b, _ := removalCase(t)
			change(&e.inventory)
			if _, ok := reviewGrant(e); ok || f.matches(e, b.objects) {
				t.Fatal("accepted unsafe target")
			}
			if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) || e.lifecycle.phase != reconcile {
				t.Fatal("accepted unsafe removal baseline")
			}
		})
	}
}

func TestExportBoundary(t *testing.T) {
	for _, p := range []string{"/", "/fixture", "/fixture/files", "/fixture/files/sub", "/fixture/files/a/b"} {
		e := multiGroup()
		e.inventory.otherExports = []exportRecord{{31, 33, p}}
		if _, ok := reviewGrant(e); ok {
			t.Errorf("accepted overlapping export %q", p)
		}
	}
	e := multiGroup()
	v := &e.inventory
	v.mounts = append(v.mounts, mountRecord{1, 1, 31, 30, "/"}, mountRecord{2, 1, 31, 33, "/fixture/files2"})
	v.otherExports = []exportRecord{{31, 33, "/fixture/files2"}, {31, 30, "/fixture/file"}}
	review, ok := reviewGrant(e)
	slices.Reverse(v.mounts)
	slices.Reverse(v.otherExports)
	if !ok || !review.matches(e) {
		t.Fatal("rejected unordered unrelated siblings or ancestor mount")
	}
	v.revision++
	if _, ok := reviewGrant(e); !ok || review.matches(e) {
		t.Fatal("missed inventory revision change")
	}
}

func TestTargetInventoryBounds(t *testing.T) {
	e := multiGroup()
	v := &e.inventory
	v.mounts = append(v.mounts, mountRecord{100, 1, 31, 100, "/"})
	for i := range maxInventoryRows {
		id := uint64(i + 100)
		p := fmt.Sprintf("/other/%d", i)
		if i > 1 {
			v.mounts = append(v.mounts, mountRecord{id, 1, 31, id, p})
		}
		if i == 1 {
			id = 100
		}
		v.otherExports = append(v.otherExports, exportRecord{31, id, p})
	}
	if _, ok := reviewGrant(e); !ok {
		t.Fatal("refused bounded inventory")
	}
	v.mounts = append(v.mounts, mountRecord{999, 1, 31, 999, "/extra"})
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted oversized mounts")
	}
	v.mounts = v.mounts[:maxInventoryRows]
	v.otherExports = append(v.otherExports, exportRecord{31, 100, "/extra"})
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted oversized exports")
	}
}

// Only tests deliberately constructing a newly reviewed location update
// the independent inventory alongside the ACL.
func (e *grantEvidence) refreshMount() {
	a := e.binding.acl
	l := a.location
	e.inventory.mounts[0] = mountRecord{l.mount, l.mountGeneration, a.poolGUID, a.filesystemGUID, l.canonicalPath}
}

func TestInventoryRecheck(t *testing.T) {
	f, e, b, _ := removalCase(t)
	e.inventory.revision++
	if f.matches(e, b.objects) {
		t.Fatal("stale review survived inventory replacement")
	}
	var ok bool
	f.grant, ok = reviewGrant(e)
	if !ok || f.matches(e, b.objects) {
		t.Fatal("accepted old ACL samples under new inventory")
	}
	for i := range b.objects {
		b.objects[i].scope.inventoryRevision = e.inventory.revision
	}
	if !f.matches(e, b.objects) {
		t.Fatal("refreshed samples rejected")
	}
	if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) {
		t.Fatal("accepted old withdrawal scope")
	}
}

func TestInventoryDuringLookup(t *testing.T) {
	e := multiGroup()
	e.effective = lookupHook{e.effective, func() { e.inventory.mounts[0].generation++ }}
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted remount during lookup")
	}
}
