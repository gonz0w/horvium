// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func preparationFixture() (permissionIntent, grantEvidence) {
	e := multiGroup()
	e.target.stage = preparing
	e.target.current = e.target.initial
	a := &e.binding.acl
	a.root, a.childDirs, a.childFiles = 0, 0, 0
	return permissionIntent{e.binding.user, e.roster.primary, e.target.selected}, e
}

func TestPermissionPreparation(t *testing.T) {
	intent, e := preparationFixture()
	original := e.binding.acl
	if _, ok := reviewGrant(e); ok {
		t.Fatal("unprepared root became a grant")
	}
	plan, ok := planPermissions(intent, e)
	if !ok || !plan.changes() || plan.before != original || e.binding.acl != original ||
		plan.desired != syntheticGrant().acl || !plan.current(e) || plan.confirmed(e) {
		t.Fatal("missing or unsafe permission preview")
	}
	e.binding.acl = syntheticGrant().acl
	if plan.current(e) || plan.confirmed(e) {
		t.Fatal("accepted changed rights without a new generation")
	}
	e.binding.acl.generation++
	if !plan.confirmed(e) {
		t.Fatal("matching new grant refused")
	}
	ready, ok := planPermissions(intent, e)
	if !ok || ready.changes() || !ready.current(e) || !ready.confirmed(e) {
		t.Fatal("exact existing policy should require no change")
	}
	e.binding.acl.generation++
	if ready.current(e) || ready.confirmed(e) {
		t.Fatal("no-op lost its generation binding")
	}
}

func TestPermissionRefusals(t *testing.T) {
	for name, change := range map[string]func(*permissionIntent, *grantEvidence){
		"account":     func(i *permissionIntent, _ *grantEvidence) { i.user.generation++ },
		"group":       func(i *permissionIntent, _ *grantEvidence) { i.group.gid++ },
		"dataset":     func(i *permissionIntent, _ *grantEvidence) { i.target.filesystemGUID++ },
		"established": func(_ *permissionIntent, e *grantEvidence) { e.target.stage = established },
		"populated":   func(_ *permissionIntent, e *grantEvidence) { e.target.current.contents = populatedTree },
		"partial":     func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.root = listDir },
		"inherited":   func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.childDirs = dirRights },
		"execution":   func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.childFiles = executeFile },
		"guest":       func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.other = readFile },
		"owner":       func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.ownerUID = 1001 },
		"wrong GID":   func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.groupGID++ },
		"unqualified": func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.qualifiedNFSv4 = false },
		"exhausted":   func(_ *permissionIntent, e *grantEvidence) { e.binding.acl.generation = ^uint64(0) },
		"privileged":  func(_ *permissionIntent, e *grantEvidence) { e.binding.unprivileged = false },
		"withdrawn":   func(_ *permissionIntent, e *grantEvidence) { e.lifecycle = nil },
	} {
		t.Run(name, func(t *testing.T) {
			intent, e := preparationFixture()
			change(&intent, &e)
			if p, ok := planPermissions(intent, e); ok || p != (permissionPlan{}) {
				t.Fatal("unsafe preview")
			}
		})
	}
}

func TestPermissionDrift(t *testing.T) {
	intent, e := preparationFixture()
	p, ok := planPermissions(intent, e)
	if !ok {
		t.Fatal("missing preview")
	}
	for name, change := range map[string]func(*grantEvidence){
		"inventory":      func(e *grantEvidence) { e.inventory.revision++ },
		"groups":         func(e *grantEvidence) { e.addGroup(groupRef{"other", 3003, 11}) },
		"history":        func(e *grantEvidence) { e.history.revision++ },
		"profile":        func(e *grantEvidence) { e.expectedProfile.revision++; e.binding.acl.profile.revision++ },
		"partial rights": func(e *grantEvidence) { e.binding.acl.childFiles = readFile },
		"lookup": func(e *grantEvidence) {
			e.effective = lookupHook{e.effective, func() { e.roster.groups[0].qualified = false }}
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, before := preparationFixture()
			change(&before)
			_, after := preparationFixture()
			after.binding.acl = syntheticGrant().acl
			after.binding.acl.generation++
			change(&after)
			if p.current(before) || p.confirmed(after) {
				t.Fatal("accepted drift")
			}
		})
	}
}
