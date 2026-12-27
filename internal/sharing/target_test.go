// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func fixtureTarget(a rootACL) targetEvidence {
	selected := enrollment{a.poolGUID, a.filesystemGUID, 12}
	initial := datasetObservation{enrolled: selected, location: a.location, kind: zfsDataChild, contents: emptyTree,
		complete: true, dedicated: true, writable: true, underlayInaccessible: true}
	current := initial
	current.contents = populatedTree
	return targetEvidence{selected, established, initial, current}
}

func TestTargetEligibility(t *testing.T) {
	for name, change := range map[string]func(*datasetObservation){
		"partial":          func(o *datasetObservation) { o.complete = false },
		"pool root":        func(o *datasetObservation) { o.kind = poolRoot },
		"system":           func(o *datasetObservation) { o.kind = systemStorage },
		"management":       func(o *datasetObservation) { o.kind = managementStorage },
		"snapshot":         func(o *datasetObservation) { o.kind = snapshotStorage },
		"unknown kind":     func(o *datasetObservation) { o.kind = 0 },
		"shared":           func(o *datasetObservation) { o.dedicated = false },
		"read only":        func(o *datasetObservation) { o.writable = false },
		"exposed underlay": func(o *datasetObservation) { o.underlayInaccessible = false },
		"unknown contents": func(o *datasetObservation) { o.contents = 0 },
		"other pool":       func(o *datasetObservation) { o.enrolled.poolGUID++ },
		"other filesystem": func(o *datasetObservation) { o.enrolled.filesystemGUID++ },
		"other enrollment": func(o *datasetObservation) { o.enrolled.revision++ },
		"remounted":        func(o *datasetObservation) { o.location.mountGeneration++ },
		"replaced root":    func(o *datasetObservation) { o.location.rootGeneration++ },
		"different path":   func(o *datasetObservation) { o.location.canonicalPath = "/other" },
	} {
		t.Run(name, func(t *testing.T) {
			for _, first := range []bool{true, false} {
				e := multiGroup()
				if first {
					change(&e.target.initial)
				} else {
					change(&e.target.current)
				}
				if _, ok := reviewGrant(e); ok {
					t.Errorf("accepted unsafe observation (initial=%v)", first)
				}
			}
		})
	}
}

func TestTargetFirstUse(t *testing.T) {
	e := multiGroup()
	e.target.stage = preparing
	if _, ok := reviewGrant(e); ok {
		t.Error("accepted populated target during preparation")
	}
	e.target.current.contents = emptyTree
	first, ok := reviewGrant(e)
	if !ok {
		t.Fatal("refused empty target")
	}
	e.target.stage = established
	if first.matches(e) {
		t.Error("reused preparation review after first use")
	}
	reviewed, ok := reviewGrant(e)
	e.target.current.contents = populatedTree
	if !ok || !reviewed.matches(e) {
		t.Fatal("required empty tree after first use")
	}
	e.target.initial.contents = populatedTree
	if _, ok := reviewGrant(e); ok {
		t.Error("accepted populated first-use evidence")
	}
}

func TestEnrollmentBinding(t *testing.T) {
	for name, change := range map[string]func(*targetEvidence){
		"unknown stage":      func(v *targetEvidence) { v.stage = 0 },
		"missing enrollment": func(v *targetEvidence) { v.selected = enrollment{} },
		"stale revision":     func(v *targetEvidence) { v.selected.revision++ },
		"zero revision": func(v *targetEvidence) {
			v.selected.revision = 0
			v.initial.enrolled = v.selected
			v.current.enrolled = v.selected
		},
		"foreign enrollment": func(v *targetEvidence) {
			v.selected.filesystemGUID++
			v.initial.enrolled = v.selected
			v.current.enrolled = v.selected
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			change(&e.target)
			if _, ok := reviewGrant(e); ok {
				t.Fatal("accepted unbound enrollment")
			}
		})
	}
}

func TestTargetUseScope(t *testing.T) {
	f, e, b, _ := removalCase(t)
	e.target.current.contents = emptyTree
	if f.matches(e, b.objects) {
		t.Fatal("accepted file evidence on an empty tree")
	}
	e.target.current.contents = populatedTree
	v := &e.target
	v.selected.revision++
	v.initial.enrolled, v.current.enrolled = v.selected, v.selected
	if f.grant.matches(e) {
		t.Fatal("grant survived reenrollment")
	}
	var ok bool
	f.grant, ok = reviewGrant(e)
	if !ok || f.matches(e, b.objects) {
		t.Fatal("expected fresh grant with stale samples")
	}
	for i := range b.objects {
		b.objects[i].scope.use.revision = v.selected.revision
	}
	if !f.matches(e, b.objects) {
		t.Fatal("rejected current samples")
	}
	if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) {
		t.Fatal("accepted withdrawal from earlier enrollment")
	}
}
