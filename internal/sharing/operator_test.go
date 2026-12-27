// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type operatorFixture struct {
	*rotationFixture
	session operatorSession
	alias   bool
}

func (b *operatorFixture) resolve(s localSelection) (permissionIntent, bool) {
	i, ok := b.localFixture.resolve(s)
	if b.alias {
		i.user.generation++
	}
	return i, ok
}

func (b *operatorFixture) liveSession() operatorSession { return b.session }
func (b *operatorFixture) rotationDetails(localSelection, uint64) (rotationRequest, bool) {
	return b.approved, true
}
func (b *operatorFixture) removalDetails(localSelection, uint64) (removalRequest, bool) {
	return b.request, true
}

func (b *operatorFixture) openOperator(t *testing.T) *localOperator {
	t.Helper()
	o, ok := openOperator(b, b.store, 42, b.store.head())
	if !ok {
		t.Fatal("open operator")
	}
	return o
}

func operatorCase(t *testing.T, action localAction) (*localOperator, *operatorFixture, localSelection) {
	t.Helper()
	_, f := rotationCase(t)
	actor := f.decision.actor
	if action == prepareAccess {
		f.localFixture, _ = localCase()
		actor = f.auth.actor
	}
	b := &operatorFixture{rotationFixture: f, session: operatorSession{actor: actor, session: 12, administrator: true}}
	return b.openOperator(t), b, f.request.selection
}

func TestOperatorReview(t *testing.T) {
	for _, tc := range []struct {
		action        localAction
		want          operatorOutcome
		before, after rights
		generation    uint64
	}{
		{prepareAccess, accessPrepared, 0, dirRights, 2},
		{rotateAccess, accessRotated, dirRights, dirRights, 3},
		{removeAccess, accessRemoved, dirRights, 0, 0},
	} {
		o, b, s := operatorCase(t, tc.action)
		writes := b.store.writes
		r, ok := o.review(tc.action, 10, s)
		if !ok || r.action != tc.action || r.selection != s || r.operation != 10 || r.actor != b.session.actor ||
			r.user.uid != 1001 || r.group.gid != 2001 || r.before.root != tc.before || r.after.root != tc.after ||
			r.credentialBefore != 2 || r.credentialAfter != tc.generation || r.disruptsSessions != (tc.action != prepareAccess) {
			t.Fatal("incorrect preview", tc.action)
		}
		if tc.action == prepareAccess {
			writes++
		}
		if b.store.writes != writes || b.calls != 0 || b.retiredCalls != 0 || b.lifecycle.phase != activeCredential {
			t.Fatal("preview had effects")
		}
		if got := o.confirm(r); got != tc.want {
			t.Fatalf("action %d got %d", tc.action, got)
		}
		if o.confirm(r) != accessRefused || o.cancel(r) {
			t.Fatal("replayed")
		}
	}
}

func TestOperatorReviewOwnership(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, b, s := operatorCase(t, action)
		r, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("preview")
		}
		other := b.openOperator(t)
		if other.confirm(r) != accessRefused || other.cancel(r) {
			t.Fatal("restored pending review")
		}
		altered := r
		altered.after.childFiles ^= writeFile
		if o.confirm(altered) != accessRefused || o.confirm(r) != accessRefused {
			t.Fatal("edited confirmation was reusable")
		}
		o, b, s = operatorCase(t, action)
		r, ok = o.review(action, 10, s)
		if !ok || !o.cancel(r) || o.confirm(r) != accessRefused {
			t.Fatal("cancel")
		}
		if _, ok := o.review(action, 10, s); ok {
			t.Fatal("operation number reused")
		}
	}
	o, b, s := operatorCase(t, rotateAccess)
	r, ok := o.review(rotateAccess, 10, s)
	if !ok {
		t.Fatal("review")
	}
	b.approved.operation = 11
	b.approved.target.handle++
	newer, ok := o.review(rotateAccess, 11, s)
	if !ok || o.confirm(r) != accessRefused || !o.cancel(newer) {
		t.Fatal("supersession")
	}
}

func TestOperatorSessionBinding(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		for name, change := range map[string]func(*operatorFixture){
			"logout":         func(b *operatorFixture) { b.session.session = 0 },
			"new session":    func(b *operatorFixture) { b.session.session++ },
			"new actor":      func(b *operatorFixture) { b.session.actor++ },
			"revoked":        func(b *operatorFixture) { b.session.administrator = false },
			"policy":         func(b *operatorFixture) { b.decision.revision++; b.auth.revision++ },
			"expiry":         func(b *operatorFixture) { b.now = 45 },
			"clock rollback": func(b *operatorFixture) { b.now-- },
			"membership":     func(b *operatorFixture) { b.extra = true },
		} {
			t.Run(name, func(t *testing.T) {
				o, b, s := operatorCase(t, action)
				r, ok := o.review(action, 10, s)
				if !ok {
					t.Fatal("missing review")
				}
				writes := b.store.writes
				change(b)
				if o.confirm(r) != accessRefused || b.store.writes != writes || b.calls != 0 || b.retiredCalls != 0 {
					t.Fatal("unsafe action", action)
				}
			})
		}
	}
}

func TestOperatorRejectsUnqualifiedRequests(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, b, s := operatorCase(t, action)
		b.session.administrator = false
		writes := b.store.writes
		if _, ok := o.review(action, 10, s); ok || b.store.writes != writes {
			t.Fatal("unauthorized")
		}
		b.session.administrator = true
		b.session.actor++
		if _, ok := o.review(action, 10, s); ok || b.store.writes != writes {
			t.Fatal("actor substitution")
		}
		b.session.actor--
		s.user = "other"
		if _, ok := o.review(action, 10, s); ok || b.store.writes != writes {
			t.Fatal("wrong selection")
		}
	}
	o, b, s := operatorCase(t, rotateAccess)
	b.approved.grant--
	if _, ok := o.review(rotateAccess, 10, s); ok {
		t.Fatal("wrong grant")
	}
	b.request.baseline.objects[0].generation++
	if _, ok := o.review(removeAccess, 10, s); ok {
		t.Fatal("wrong baseline")
	}
	if _, ok := o.review(0, 10, s); ok {
		t.Fatal("unknown action")
	}
}

func TestOperatorLostAuthorityAfterIntent(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, b, s := operatorCase(t, action)
		r, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("review")
		}
		writes := b.store.writes
		b.localFixture.during = func(int) {
			if b.store.writes > writes {
				b.session.session++
			}
		}
		if o.confirm(r) != accessUncertain || b.store.writes != writes+1 || b.calls != 0 || b.retiredCalls != 0 || action == prepareAccess && b.steps != "" {
			t.Fatal("continued after session loss", action)
		}
		if _, ok := b.openOperator(t).review(action, 11, s); ok {
			t.Fatal("replayed intent")
		}
	}
}

func TestOperatorConcurrentConfirmation(t *testing.T) {
	o, b, s := operatorCase(t, prepareAccess)
	r, ok := o.review(prepareAccess, 10, s)
	if !ok {
		t.Fatal("preview")
	}
	entered, release := make(chan struct{}), make(chan struct{})
	b.onWrite = func() { close(entered); <-release }
	done := make(chan operatorOutcome, 1)
	go func() { done <- o.confirm(r) }()
	select {
	case <-entered:
	case <-done:
		t.Fatal("no change attempted")
	}
	second := o.confirm(r)
	_, preview := o.review(prepareAccess, 11, s)
	cancelled := o.cancel(r)
	close(release)
	if <-done != accessPrepared || second != accessRefused || preview || cancelled || b.steps != "W" {
		t.Fatal("concurrent action admitted")
	}
}

func TestOperatorFreshResolution(t *testing.T) {
	o, b, s := operatorCase(t, prepareAccess)
	b.binding.acl = syntheticGrant().acl
	r, ok := o.review(prepareAccess, 10, s)
	if !ok || r.before != r.after || o.confirm(r) != accessUnchanged || b.steps != "" {
		t.Fatal("unchanged preparation")
	}
	o, b, s = operatorCase(t, prepareAccess)
	r, ok = o.review(prepareAccess, 10, s)
	if !ok {
		t.Fatal("review")
	}
	b.alias = true
	if o.confirm(r) != accessRefused || b.store.writes != 1 {
		t.Fatal("accepted reassigned name")
	}
}

func TestOperatorIdenticalReviewsAfterRestart(t *testing.T) {
	o, b, s := operatorCase(t, rotateAccess)
	first, ok := o.review(rotateAccess, 10, s)
	if !ok {
		t.Fatal("first review")
	}
	restarted := b.openOperator(t)
	second, ok := restarted.review(rotateAccess, 10, s)
	if !ok || first == second || restarted.confirm(first) != accessRefused || restarted.confirm(second) != accessRotated {
		t.Fatal("review scope")
	}
	if o.confirm(first) != accessRefused || b.retiredCalls != 1 {
		t.Fatal("stale owner")
	}
}
