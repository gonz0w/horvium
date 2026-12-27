// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type permissionFixture struct {
	grantEvidence
	auth                                    permissionAuthority
	now                                     uint64
	intent, result                          permissionReview
	steps                                   string
	generation                              uint64
	onRecord, onWrite                       func()
	recordLost, writeLost, finishLost, skip bool
}

func workflowFixture() (*permissionWorkflow, *permissionFixture, permissionIntent) {
	i, e := preparationFixture()
	f := &permissionFixture{grantEvidence: e, auth: permissionAuthority{actor: 3, revision: 8, expires: 20}, now: 10}
	return &permissionWorkflow{owner: f}, f, i
}

func (f *permissionFixture) authority(permissionIntent) (permissionAuthority, uint64) {
	return f.auth, f.now
}
func (f *permissionFixture) observe(permissionIntent) grantEvidence {
	f.steps += "O"
	return f.grantEvidence
}
func (f *permissionFixture) reserve(permissionReview) bool { return true }
func (f *permissionFixture) record(r permissionReview) bool {
	f.steps += "I"
	f.intent = r
	if f.onRecord != nil {
		f.onRecord()
	}
	return !f.recordLost
}
func (f *permissionFixture) change(r permissionReview) bool {
	f.steps += "W"
	if f.onWrite != nil {
		f.onWrite()
	}
	if r != f.intent || f.binding.acl != r.plan.before {
		return false
	}
	if !f.skip {
		f.binding.acl = r.plan.desired
		f.binding.acl.generation++
	}
	return !f.writeLost
}
func (f *permissionFixture) finish(r permissionReview, generation uint64) bool {
	f.steps += "F"
	f.result, f.generation = r, generation
	return !f.finishLost
}

func TestPreparePermissions(t *testing.T) {
	w, f, i := workflowFixture()
	r, ok := w.preview(1, i)
	if !ok || !r.plan.changes() || f.steps != "O" {
		t.Fatal("no read-only preview")
	}
	if w.apply(r) != permissionPrepared || f.steps != "OOIOWOF" || f.result != r || f.generation != r.plan.before.generation+1 {
		t.Fatalf("missing ordered grant and confirmation: %s", f.steps)
	}
	if w.apply(r) != permissionRefused || f.steps != "OOIOWOF" {
		t.Fatal("replayed a completed review")
	}
	f.steps = ""
	next, ok := w.preview(2, i)
	if !ok || next.plan.changes() || w.apply(next) != permissionUnchanged || f.steps != "OOIOOF" || f.generation != next.plan.before.generation {
		t.Fatalf("no-op performed a change or skipped confirmation: %s", f.steps)
	}
}

func TestPermissionReviewBinding(t *testing.T) {
	w, f, i := workflowFixture()
	if _, ok := w.preview(0, i); ok {
		t.Fatal("zero operation")
	}
	first, ok := w.preview(1, i)
	if !ok {
		t.Fatal("first preview")
	}
	next, ok := w.preview(2, i)
	if !ok || w.apply(first) != permissionRefused {
		t.Fatal("superseded review")
	}
	if _, ok := w.preview(1, i); ok {
		t.Fatal("reused operation")
	}
	for _, edit := range []func(*permissionReview){
		func(r *permissionReview) { r.operation++ },
		func(r *permissionReview) { r.auth.actor++ },
		func(r *permissionReview) { r.auth.expires++ },
		func(r *permissionReview) { r.plan.intent.target.revision++ },
		func(r *permissionReview) { r.plan.desired.childFiles |= executeFile },
	} {
		other := next
		edit(&other)
		if w.apply(other) != permissionRefused || f.steps != "OO" {
			t.Fatal("substituted preview")
		}
	}
	if w.apply(next) != permissionPrepared {
		t.Fatal("valid review lost")
	}
}

func TestPermissionStale(t *testing.T) {
	for name, change := range map[string]func(*permissionFixture){
		"actor":          func(f *permissionFixture) { f.auth.actor++ },
		"authorization":  func(f *permissionFixture) { f.auth.revision++ },
		"extended":       func(f *permissionFixture) { f.auth.expires++ },
		"expired":        func(f *permissionFixture) { f.now = f.auth.expires },
		"clock rollback": func(f *permissionFixture) { f.now-- },
		"inventory":      func(f *permissionFixture) { f.inventory.revision++ },
		"membership":     func(f *permissionFixture) { f.addGroup(groupRef{"other", 3003, 11}) },
		"withdrawal":     func(f *permissionFixture) { f.lifecycle = nil },
		"root":           func(f *permissionFixture) { f.binding.acl.generation++ },
	} {
		t.Run(name, func(t *testing.T) {
			w, f, i := workflowFixture()
			r, ok := w.preview(1, i)
			if !ok {
				t.Fatal("missing review")
			}
			change(f)
			if w.apply(r) != permissionRefused || f.intent.operation != 0 {
				t.Fatal("stale review recorded")
			}
			f.auth, f.now = r.auth, 10
			if w.apply(r) != permissionRefused || w.pending.operation != 0 {
				t.Fatal("reused refused review")
			}
		})
	}
}

func TestPermissionUncertainty(t *testing.T) {
	for _, tc := range []struct {
		name, steps string
		want        permissionFinding
		setup       func(*permissionFixture)
	}{
		{"lost intent", "OOI", permissionPrior, func(f *permissionFixture) { f.recordLost = true }},
		{"expired after intent", "OOI", permissionPrior, func(f *permissionFixture) { f.onRecord = func() { f.now = 20 } }},
		{"drift after intent", "OOIO", permissionUnknown, func(f *permissionFixture) { f.onRecord = func() { f.inventory.revision++ } }},
		{"conditional refusal", "OOIOW", permissionUnknown, func(f *permissionFixture) { f.onWrite = func() { f.binding.acl.root = listDir } }},
		{"lost change", "OOIOW", permissionDesired, func(f *permissionFixture) { f.writeLost = true }},
		{"false success", "OOIOWO", permissionPrior, func(f *permissionFixture) { f.skip = true }},
		{"revoked during change", "OOIOWO", permissionDesired, func(f *permissionFixture) { f.onWrite = func() { f.auth.revision++ } }},
		{"lost completion", "OOIOWOF", permissionDesired, func(f *permissionFixture) { f.finishLost = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, f, i := workflowFixture()
			tc.setup(f)
			r, ok := w.preview(1, i)
			if !ok || w.apply(r) != permissionUncertain || f.steps != tc.steps {
				t.Fatalf("unexpected boundary %s", f.steps)
			}
			if w.inspect(2) != permissionUnknown || w.inspect(1) != tc.want {
				t.Fatal("wrong recovery observation")
			}
			if _, ok := w.preview(2, i); ok || w.apply(r) != permissionRefused || f.steps != tc.steps+"O" {
				t.Fatal("replayed or cleared uncertainty")
			}
		})
	}
}

func TestPermissionInterrupted(t *testing.T) {
	w, f, i := workflowFixture()
	r, ok := w.preview(7, i)
	if !ok {
		t.Fatal("no review")
	}
	f.onWrite = func() {
		if _, ok := w.preview(8, i); ok || w.apply(r) != permissionRefused || w.inspect(7) != permissionUnknown {
			t.Fatal("concurrent request admitted")
		}
		panic("simulated interruption")
	}
	func() {
		defer func() {
			if recover() != "simulated interruption" {
				t.Fatal("missing interruption")
			}
		}()
		w.apply(r)
	}()
	if w.inspect(7) != permissionPrior || w.apply(r) != permissionRefused {
		t.Fatal("interruption did not block")
	}
	restored := &permissionWorkflow{owner: f, last: 7, unresolved: f.intent}
	if _, ok := restored.preview(8, i); ok || restored.inspect(7) != permissionPrior || restored.apply(r) != permissionRefused || f.steps != "OOIOWOO" {
		t.Fatal("restored intent allowed new work")
	}
}

func TestPermissionAuthorityRequired(t *testing.T) {
	for _, deny := range []func(*permissionFixture){
		func(f *permissionFixture) { f.auth.actor = 0 },
		func(f *permissionFixture) { f.auth.revision = 0 },
		func(f *permissionFixture) { f.now = 0 },
		func(f *permissionFixture) { f.now = f.auth.expires },
	} {
		w, f, i := workflowFixture()
		deny(f)
		if _, ok := w.preview(1, i); ok || f.steps != "" {
			t.Fatal("read observations without approval")
		}
	}
}

func TestPermissionConcurrentApply(t *testing.T) {
	w, f, i := workflowFixture()
	r, ok := w.preview(1, i)
	if !ok {
		t.Fatal("missing review")
	}
	started, release := make(chan struct{}), make(chan struct{})
	done := make(chan permissionOutcome, 1)
	f.onRecord = func() { close(started); <-release }
	go func() { done <- w.apply(r) }()
	select {
	case <-started:
	case <-done:
		t.Fatal("application ended before recording")
	}
	repeated := w.apply(r)
	_, replaced := w.preview(2, i)
	close(release)
	if <-done != permissionPrepared || repeated != permissionRefused || replaced || f.steps != "OOIOWOF" {
		t.Fatal("concurrent operation crossed the reservation")
	}
}
