// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func removalCase(t *testing.T) (inheritanceFixture, grantEvidence, removalSnapshot, removalEvidence) {
	t.Helper()
	f, e, rows := inheritanceCase(t)
	for i := range rows {
		if rows[i].kind == fileSample {
			rows[i].content[0] = byte(rows[i].id)
		}
	}
	before := removalSnapshot{e.binding.acl, rows, removalControls{namespace: [32]byte{1}, unrelated: [32]byte{2}, childACLs: [32]byte{3}}}
	after := before
	after.objects = slices.Clone(rows)
	after.acl.generation++
	after.acl.root, after.acl.childDirs, after.acl.childFiles = 0, 0, 0
	for i := range after.objects {
		row := &after.objects[i]
		row.scope.epoch = serviceEpoch{11, 21, 7}
		row.scope.aclGeneration = after.acl.generation
		if row.id == f.root {
			row.checks.group = row.checks.guest
			row.checks.grantee = row.checks.guest
			row.group, row.user = 0, 0
		}
	}
	denial := withdrawalSteps(e)[4]
	denial.stage = grantRemoved
	return f, e, before, removalEvidence{after, denial, after.objects[0].scope}
}

func removalThrough(t *testing.T, n int) (grantEvidence, removalEvidence) {
	t.Helper()
	f, e, before, result := removalCase(t)
	if !e.lifecycle.beginRemoval(7, f, e, before, testTarget(e.lifecycle)) {
		t.Fatal("rejected valid baseline")
	}
	for _, o := range withdrawalSteps(e)[:n] {
		if !e.lifecycle.observe(o) {
			t.Fatalf("withdrawal stopped at %v", o.stage)
		}
	}
	return e, result
}

func TestRemovalSuccess(t *testing.T) {
	f, e, before, result := removalCase(t)
	c := e.lifecycle
	if !c.beginRemoval(7, f, e, before, testTarget(e.lifecycle)) {
		t.Fatal("valid review refused")
	}
	before.objects[1].content[0]++
	if f.grant.matches(e) {
		t.Fatal("old grant still available")
	}
	for _, o := range withdrawalSteps(e) {
		if !c.observe(o) {
			t.Fatal("withdrawal refused")
		}
	}
	slices.Reverse(result.after.objects)
	if !c.finishRemoval(result) || c.phase != grantRemoved {
		t.Fatal("valid removal refused or baseline retained mutable input")
	}
	if c.finishRemoval(result) || matchesGrant(e, e) {
		t.Fatal("removal replay or regrant")
	}
}

func TestRemovalSeparation(t *testing.T) {
	for n := 0; n < 5; n++ {
		e, result := removalThrough(t, n)
		if e.lifecycle.finishRemoval(result) || e.lifecycle.phase != reconcile {
			t.Fatalf("unsafe continuation after %d steps", n)
		}
	}
	for _, finish := range []bool{false, true} {
		e, result := removalThrough(t, 5)
		if finish && !e.lifecycle.finishRemoval(result) {
			t.Fatal("removal refused")
		}
		next := e.binding.secretBinding
		next.generation++
		if e.lifecycle.replace(next) {
			t.Fatal("rotation bypassed permanent removal")
		}
	}
	_, e, _, result := removalCase(t)
	if !e.lifecycle.begin(7, testTarget(e.lifecycle)) {
		t.Fatal("rotation refused")
	}
	for _, o := range withdrawalSteps(e) {
		if !e.lifecycle.observe(o) {
			t.Fatal("withdrawal refused")
		}
	}
	if e.lifecycle.finishRemoval(result) {
		t.Fatal("rotation accepted as ACL removal")
	}
}

func TestRemovalBaseline(t *testing.T) {
	for name, change := range map[string]func(*grantEvidence, *removalSnapshot){
		"reused file ID":      func(_ *grantEvidence, b *removalSnapshot) { b.objects[1].generation++ },
		"missing file digest": func(_ *grantEvidence, b *removalSnapshot) { b.objects[1].content = [32]byte{} },
		"missing controls":    func(_ *grantEvidence, b *removalSnapshot) { b.controls.unrelated = [32]byte{} },
		"missing namespace":   func(_ *grantEvidence, b *removalSnapshot) { b.controls.namespace = [32]byte{} },
		"wrong ACL":           func(_ *grantEvidence, b *removalSnapshot) { b.acl.generation++ },
		"missing child":       func(_ *grantEvidence, b *removalSnapshot) { b.objects = b.objects[:5] },
		"unsafe grant":        func(_ *grantEvidence, b *removalSnapshot) { b.objects[2].other = traverse },
		"history drift":       func(e *grantEvidence, _ *removalSnapshot) { e.history.revision++ },
		"extra member": func(e *grantEvidence, _ *removalSnapshot) {
			e.roster.groups[0].supplementary = []account{e.binding.user}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, e, b, _ := removalCase(t)
			change(&e, &b)
			if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) || matchesGrant(e, e) {
				t.Fatal("unsafe baseline")
			}
		})
	}
	f, e, b, _ := removalCase(t)
	if multiGroup().lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) {
		t.Fatal("different owner accepted")
	}
}

func TestRemovalPostconditions(t *testing.T) {
	for name, change := range map[string]func(*removalEvidence){
		"raw child ACL drift":            func(r *removalEvidence) { r.after.controls.childACLs[0]++ },
		"wrong group":                    func(r *removalEvidence) { r.after.acl.groupGID++ },
		"stale credential":               func(r *removalEvidence) { r.denial.generation++ },
		"root substituted":               func(r *removalEvidence) { r.after.objects[0].id++ },
		"retired credential reactivated": func(r *removalEvidence) { r.denial.credentialDisabled = false },
		"missing":                        func(r *removalEvidence) { r.after.objects = r.after.objects[:5] },
		"duplicate":                      func(r *removalEvidence) { r.after.objects[1] = r.after.objects[3] },
		"root owner":                     func(r *removalEvidence) { r.after.acl.ownerUID++ },
		"old ACL":                        func(r *removalEvidence) { r.after.acl.generation-- },
		"dataset":                        func(r *removalEvidence) { r.after.acl.filesystemGUID++ },
		"missing root rename denial":     func(r *removalEvidence) { r.after.objects[0].checks.grantee.denied &^= renameChild },
		"changed child rename":           func(r *removalEvidence) { r.after.objects[2].checks.grantee.allowed &^= renameChild },
		"root access":                    func(r *removalEvidence) { r.after.acl.root = traverse },
		"directory inheritance":          func(r *removalEvidence) { r.after.acl.childDirs = listDir },
		"file inheritance":               func(r *removalEvidence) { r.after.acl.childFiles = readFile },
		"other access":                   func(r *removalEvidence) { r.after.acl.other = writeFile },
		"root user":                      func(r *removalEvidence) { r.after.objects[0].user = listDir },
		"root group":                     func(r *removalEvidence) { r.after.objects[0].group = traverse },
		"unknown":                        func(r *removalEvidence) { r.after.objects[4].complete = false },
		"recursive edit":                 func(r *removalEvidence) { r.after.objects[2].inherited = 0 },
		"replaced child":                 func(r *removalEvidence) { r.after.objects[1].generation++ },
		"remounted":                      func(r *removalEvidence) { r.after.acl.location.mountGeneration++ },
		"changed path":                   func(r *removalEvidence) { r.denialScope.location.pathGeneration++ },
		"replaced root":                  func(r *removalEvidence) { r.after.objects[0].generation++ },
		"child owner":                    func(r *removalEvidence) { r.after.objects[3].ownerUID++ },
		"reparented":                     func(r *removalEvidence) { r.after.objects[5].parent = 10 },
		"data":                           func(r *removalEvidence) { r.after.objects[5].content[2]++ },
		"rename":                         func(r *removalEvidence) { r.after.controls.namespace[1]++ },
		"unrelated":                      func(r *removalEvidence) { r.after.controls.unrelated[2]++ },
		"different run":                  func(r *removalEvidence) { r.after.objects[1].scope.run++ },
		"missing root denial":            func(r *removalEvidence) { r.after.objects[0].checks.grantee.denied &^= traverse },
		"child decision drift":           func(r *removalEvidence) { r.after.objects[1].checks.guest.allowed |= readFile },
		"stale roles":                    func(r *removalEvidence) { r.denialScope.privilegeRevision++ },
		"stale public records":           func(r *removalEvidence) { r.denialScope.sourceRevision++ },
		"changed enrollment":             func(r *removalEvidence) { r.denialScope.use.revision++ },
		"wrong stage":                    func(r *removalEvidence) { r.after.objects[2].scope.use.stage = preparing },
		"stale history":                  func(r *removalEvidence) { r.denialScope.history.revision++ },
		"changed references":             func(r *removalEvidence) { r.after.objects[2].scope.history.sources[0].files = true },
		"changed group set":              func(r *removalEvidence) { r.denialScope.groupDigest[0]++ },
		"changed inventory":              func(r *removalEvidence) { r.denialScope.inventoryDigest[0]++ },
		"changed ACL mode":               func(r *removalEvidence) { r.after.acl.profile.mode = "other" },
		"stale ACL profile":              func(r *removalEvidence) { r.denialScope.profile.revision++ },
		"stale inventory":                func(r *removalEvidence) { r.denialScope.inventoryRevision++ },
		"different root":                 func(r *removalEvidence) { r.denialScope.location.root++ },
		"pre-change denial":              func(r *removalEvidence) { r.denialScope.aclGeneration-- },
		"restart replay":                 func(r *removalEvidence) { r.denial.stage = restartVerified },
		"mixed operation":                func(r *removalEvidence) { r.denial.operation++ },
		"old instance":                   func(r *removalEvidence) { r.denial.incarnation-- },
		"open session":                   func(r *removalEvidence) { r.denial.sessionsClosed = false },
		"handle":                         func(r *removalEvidence) { r.denial.denial.uncachedReadDenied = false },
		"reconnect":                      func(r *removalEvidence) { r.denial.reconnectDenied = false },
		"login":                          func(r *removalEvidence) { r.denial.loginDenied = false },
	} {
		t.Run(name, func(t *testing.T) {
			e, result := removalThrough(t, 5)
			change(&result)
			c := e.lifecycle
			if c.finishRemoval(result) || c.phase != reconcile || matchesGrant(e, e) {
				t.Fatal("accepted unsafe removal")
			}
			_, _, _, valid := removalCase(t)
			if c.finishRemoval(valid) {
				t.Fatal("accepted automatic retry")
			}
		})
	}
}

func TestRemovalMissingOwner(t *testing.T) {
	f, e, b, r := removalCase(t)
	e.lifecycle = nil
	if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) || e.lifecycle.finishRemoval(r) {
		t.Fatal("accepted missing owner")
	}
}

func TestRemovalTarget(t *testing.T) {
	for _, id := range []uint64{10, 21, 99} {
		f, e, b, _ := removalCase(t)
		v := testTarget(e.lifecycle)
		v.file = id
		if e.lifecycle.beginRemoval(7, f, e, b, v) || e.lifecycle.phase != reconcile {
			t.Fatalf("accepted handle without matching file and digest: %d", id)
		}
	}
}

// The handle belongs to the original fixture. An independently valid tree
// can have the same file number and bytes in a different run or filesystem.
func TestRemovalForeignHandle(t *testing.T) {
	for _, field := range []string{"run", "filesystem", "pool", "ACL"} {
		t.Run(field, func(t *testing.T) {
			f, e, b, _ := removalCase(t)
			target := testTarget(e.lifecycle)
			switch field {
			case "run":
				f.run++
			case "filesystem":
				e.binding.acl.filesystemGUID++
			case "pool":
				e.binding.acl.poolGUID++
			case "ACL":
				e.binding.acl.generation++
			}
			e.refreshMount()
			b.acl = e.binding.acl
			f.grant.binding.acl = b.acl
			f.grant.inventoryDigest = e.inventory.digest()
			for i := range b.objects {
				scope := &b.objects[i].scope
				scope.inventoryDigest = f.grant.inventoryDigest
				scope.run = f.run
				scope.filesystemGUID = b.acl.filesystemGUID
				scope.poolGUID = b.acl.poolGUID
				scope.aclGeneration = b.acl.generation
			}
			if !f.matches(e, b.objects) {
				t.Fatal("invalid comparison fixture")
			}
			if e.lifecycle.beginRemoval(7, f, e, b, target) || e.lifecycle.phase != reconcile {
				t.Fatal("accepted handle from another scope")
			}
		})
	}
}

func TestRemovalBaselineDuringReview(t *testing.T) {
	f, e, b, _ := removalCase(t)
	p := e.roles.privileges()
	calls := 0
	e.roles = roleFunc(func() privilegeSnapshot {
		calls++
		if calls == 2 {
			b.objects[3].content[0]++
		}
		return p
	})
	if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) || calls != 2 || e.lifecycle.phase != reconcile || e.lifecycle.removal != nil {
		t.Fatal("failed to hold changed removal baseline after final callback")
	}
}
