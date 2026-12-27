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
	e.target = fixtureTarget(a)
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

func backedInventory() targetInventory {
	v := multiGroup().inventory
	v.mounts = append(v.mounts, mountRecord{1, 1, 11, 12, "/"}, mountRecord{2, 3, 21, 22, "/other"}, mountRecord{3, 4, 41, 42, "/other/media"})
	v.otherExports = []exportRecord{{41, 42, "/other/media/archive"}, {21, 22, "/other/media2"}, {11, 12, "/other2"}}
	return v
}

func TestExportBacking(t *testing.T) {
	for name, change := range map[string]func(*targetInventory){
		"unmounted":         func(v *targetInventory) { v.mounts = v.mounts[:1] },
		"missing ancestor":  func(v *targetInventory) { v.mounts = v.mounts[:3] },
		"wrong pool":        func(v *targetInventory) { v.otherExports[0].poolGUID++ },
		"wrong filesystem":  func(v *targetInventory) { v.otherExports[0].filesystemGUID++ },
		"shadowed ancestor": func(v *targetInventory) { v.otherExports[0] = exportRecord{21, 22, "/other/media/archive"} },
		"partial component": func(v *targetInventory) { v.otherExports[1] = exportRecord{41, 42, "/other/media2"} },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			e.inventory = backedInventory()
			if _, ok := reviewGrant(e); !ok {
				t.Fatal("refused valid nested backing")
			}
			change(&e.inventory)
			if _, ok := reviewGrant(e); ok {
				t.Fatal("accepted inconsistent backing mount")
			}
		})
	}
}

func TestInventoryContent(t *testing.T) {
	for name, change := range map[string]func(*targetInventory){
		"mount generation": func(v *targetInventory) { v.mounts[1].generation++ },
		"other export":     func(v *targetInventory) { v.otherExports[0].path += "/child" },
		"removed export":   func(v *targetInventory) { v.otherExports = v.otherExports[1:] },
		"added export":     func(v *targetInventory) { v.otherExports = append(v.otherExports, exportRecord{11, 12, "/sibling"}) },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			e.inventory = backedInventory()
			reviewed, ok := reviewGrant(e)
			if !ok {
				t.Fatal("invalid baseline")
			}
			change(&e.inventory)
			if _, ok := reviewGrant(e); !ok {
				t.Fatal("new inventory invalid")
			}
			if reviewed.matches(e) {
				t.Fatal("accepted changed rows at the same revision")
			}
			e.inventory = backedInventory()
			if !reviewed.matches(e) {
				t.Fatal("retained mutable rows")
			}
		})
	}
}

func TestInventoryCallbackDrift(t *testing.T) {
	e := multiGroup()
	e.inventory = backedInventory()
	ran := false
	e.effective = lookupHook{e.effective, func() { ran = true; e.inventory.otherExports[0].path += "/changed" }}
	if _, ok := reviewGrant(e); ok || !ran {
		t.Fatal("missed export change during lookup")
	}
}

func TestInventoryContentScope(t *testing.T) {
	f, e, b, _ := removalCase(t)
	e.inventory = backedInventory()
	var ok bool
	f.grant, ok = reviewGrant(e)
	if !ok || f.matches(e, b.objects) {
		t.Fatal("expected a valid grant with stale samples")
	}
	for i := range b.objects {
		b.objects[i].scope.inventoryDigest = f.grant.inventoryDigest
	}
	if !f.matches(e, b.objects) {
		t.Fatal("rejected refreshed ACL samples")
	}
	if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) {
		t.Fatal("accepted withdrawal from another inventory")
	}
}
