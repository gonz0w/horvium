// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func emptyCatalog() startupCatalog {
	return startupCatalog{revision: 1, complete: true, pinned: func(rev uint64, p []installationPin) bool { return rev == 1 && len(p) == 0 }}
}

func commissionedOwner(t *testing.T) *operationOwner {
	t.Helper()
	owner := new(operationOwner)
	if result := owner.start(emptyCatalog(), nil); result.blocked {
		t.Fatal("commission")
	}
	return owner
}

type secondBackend struct{ *recoveryFixture }

func (b secondBackend) recoveryAuthority(id, op uint64) (permissionAuthority, uint64) {
	if id != 43 {
		return permissionAuthority{}, 0
	}
	return b.policy, b.now
}

func startupCase(f *recoveryFixture) (startupCatalog, []installationSource, *memoryDirectory, *memoryDirectory) {
	a := fixtureScope(f)
	b := a
	b.installation++
	b.service++
	b.intent.target.filesystemGUID++
	b.intent.user.uid++
	b.intent.user.sid.rid++
	b.intent.group.gid++
	b.intent.user.name = "writer"
	b.intent.group.name = "writers"
	d := directoryFor(f.store)
	other := directoryFor(&testJournal{data: initialJournal(43)})
	cat := startupCatalog{revision: 7, complete: true, pins: []installationPin{{a, d.pin}, {b, other.pin}}}
	cat.pinned = func(rev uint64, p []installationPin) bool {
		return rev == 7 && slices.Equal(p, []installationPin{{a, d.pin}, {b, other.pin}})
	}
	return cat, []installationSource{{43, secondBackend{f}, otherDirectory{other}}, {42, f, d}}, d, other
}

func TestPermissionStartupAdmission(t *testing.T) {
	_, f, s := recoveryCase(t, rotateAccess)
	cat, src, d, _ := startupCase(f)
	var owner operationOwner
	if owner.acquire(fixtureScope(f)) != nil {
		t.Fatal("uncommissioned owner")
	}
	result := owner.start(cat, src)
	a, b := result.installations[42], result.installations[43]
	if result.blocked || result.possibleExposure || len(result.installations) != 2 || a.report.phase != "complete" || a.report.finding != permissionDesired || b.report.phase != "initial" || d.events != "" {
		t.Fatal("restart admission")
	}
	if !owner.start(emptyCatalog(), nil).blocked || owner.acquire(fixtureScope(f)) != nil {
		t.Fatal("restarted twice")
	}
	if !b.operator.release() || owner.acquire(fixtureScope(f)) != nil {
		t.Fatal("cross release")
	}
	r, ok := a.operator.review(rotateAccess, 10, s)
	if !ok || a.operator.confirm(r) != accessRotated || !a.operator.release() {
		t.Fatal("fresh rotation")
	}
}

func TestPermissionStartupRefusal(t *testing.T) {
	for name, alter := range map[string]func(*startupCatalog, *[]installationSource){
		"incomplete":        func(c *startupCatalog, _ *[]installationSource) { c.complete = false },
		"stale":             func(c *startupCatalog, _ *[]installationSource) { c.revision++ },
		"missing authority": func(c *startupCatalog, _ *[]installationSource) { c.pinned = nil },
		"too many": func(c *startupCatalog, s *[]installationSource) {
			c.pins = make([]installationPin, 257)
			*s = make([]installationSource, 257)
		},
		"missing":      func(_ *startupCatalog, s *[]installationSource) { *s = (*s)[1:] },
		"duplicate":    func(_ *startupCatalog, s *[]installationSource) { (*s)[0] = (*s)[1] },
		"unknown":      func(_ *startupCatalog, s *[]installationSource) { (*s)[0].installation++ },
		"no backend":   func(_ *startupCatalog, s *[]installationSource) { (*s)[1].backend = nil },
		"no directory": func(_ *startupCatalog, s *[]installationSource) { (*s)[1].directory = nil },
		"conflict": func(c *startupCatalog, _ *[]installationSource) {
			c.pins[1].scope.service = c.pins[0].scope.service
			c.pinned = func(uint64, []installationPin) bool { return true }
		},
		"wrong head": func(c *startupCatalog, _ *[]installationSource) { c.pins[0].head[0]++ },
	} {
		t.Run(name, func(t *testing.T) {
			_, f, _ := recoveryCase(t, rotateAccess)
			c, s, d, e := startupCase(f)
			alter(&c, &s)
			var owner operationOwner
			r := owner.start(c, s)
			if !r.blocked || !r.possibleExposure || len(r.installations) != 0 || d.opened+e.opened != 0 || owner.acquire(fixtureScope(f)) != nil || !owner.start(emptyCatalog(), nil).blocked {
				t.Fatal("unsafe admission")
			}
		})
	}
}

func TestPermissionStartupInterruption(t *testing.T) {
	for _, a := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		o, f, s := recoveryCase(t, a)
		f.available = false
		f.writeLost = true
		r, ok := o.review(a, 10, s)
		if !ok || o.confirm(r) != accessUncertain {
			t.Fatal("interrupt")
		}
		before := f.calls + f.retiredCalls
		c, src, d, _ := startupCase(f)
		var owner operationOwner
		result := owner.start(c, src)
		x := result.installations[42]
		if result.blocked || !result.possibleExposure || !x.report.blocked || !x.report.possibleExposure || x.operator.release() || !result.installations[43].operator.release() {
			t.Fatal("lost hold", a)
		}
		if _, ok := x.operator.review(a, 11, s); ok || x.operator.confirm(r) != accessRefused || d.events != "" || f.calls+f.retiredCalls != before || owner.acquire(fixtureScope(f)) != nil {
			t.Fatal("replayed", a)
		}
	}
}

func TestPermissionStartupSuspension(t *testing.T) {
	for _, mode := range []string{"ok", "late rejection", "bad second journal", "lost ack", "head drift"} {
		_, f, _ := recoveryCase(t, rotateAccess)
		f.extra = true
		c, src, d, e := startupCase(f)
		before := d.pin
		switch mode {
		case "late rejection":
			pin := c.pinned
			c.pinned = func(rev uint64, p []installationPin) bool { return d.pin == before && pin(rev, p) }
		case "bad second journal":
			e.data = "bad"
		case "lost ack":
			d.fail = mode
		case "head drift":
			d.during = func() { e.revoked = true }
		}
		var owner operationOwner
		result := owner.start(c, src)
		if mode == "ok" {
			x := result.installations[42]
			if result.blocked || !result.possibleExposure || x.report.phase != "suspended" || x.operator.release() || d.acks != 1 {
				t.Fatal("suspension")
			}
			continue
		}
		if !result.blocked || !result.possibleExposure || len(result.installations) != 0 || owner.acquire(fixtureScope(f)) != nil {
			t.Fatal("partial admission", mode)
		}
		if mode == "bad second journal" && d.events != "" {
			t.Fatal("published before validating all journals")
		}
		if mode == "late rejection" && (d.pin == before || d.acks != 1) {
			t.Fatal("lost protective publication")
		}
	}
}

func TestPermissionStartupConcurrent(t *testing.T) {
	_, f, _ := recoveryCase(t, prepareAccess)
	c, s, _, _ := startupCase(f)
	var owner operationOwner
	entered, proceed := make(chan struct{}), make(chan struct{})
	pin := c.pinned
	first := true
	c.pinned = func(rev uint64, p []installationPin) bool {
		if first {
			first = false
			close(entered)
			<-proceed
		}
		return pin(rev, p)
	}
	done := make(chan startupResult)
	go func() { done <- owner.start(c, s) }()
	select {
	case <-entered:
	case <-done:
		t.Fatal("startup skipped catalog check")
	}
	blocked := owner.start(emptyCatalog(), nil).blocked && owner.acquire(fixtureScope(f)) == nil
	close(proceed)
	if (<-done).blocked || !blocked {
		t.Fatal("admission race")
	}
}

func TestPermissionStartupHistory(t *testing.T) {
	for action, phase := range map[localAction]string{prepareAccess: "reserved", rotateAccess: "rotated", removeAccess: "removed"} {
		o, f, s := recoveryCase(t, action)
		old, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("preview")
		}
		if action == rotateAccess && o.confirm(old) != accessRotated || action == removeAccess && o.confirm(old) != accessRemoved {
			t.Fatal("completion")
		}
		c, src, d, _ := startupCase(f)
		calls := f.calls + f.retiredCalls
		result := new(operationOwner).start(c, src)
		x := result.installations[42]
		if result.blocked || result.possibleExposure || x.report.phase != phase || x.report.pendingReview || x.operator.confirm(old) != accessRefused || d.events != "" || f.calls+f.retiredCalls != calls {
			t.Fatal("restored an approval or replayed an effect", phase)
		}
		if action == prepareAccess {
			if _, ok := x.operator.review(action, 10, s); ok {
				t.Fatal("reused operation")
			}
			fresh, ok := x.operator.review(action, 11, s)
			if !ok || x.operator.confirm(fresh) != accessPrepared {
				t.Fatal("missing fresh preparation")
			}
		}
		if !x.operator.release() {
			t.Fatal("known journal boundary", phase)
		}
	}
}

func TestPermissionStartupFinalFence(t *testing.T) {
	_, f, _ := recoveryCase(t, rotateAccess)
	c, src, d, _ := startupCase(f)
	pinned := c.pinned
	checks := 0
	c.pinned = func(rev uint64, p []installationPin) bool {
		checks++
		if checks == 2 {
			d.revoked = true
		}
		return pinned(rev, p)
	}
	r := new(operationOwner).start(c, src)
	if checks != 2 || !r.blocked || len(r.installations) != 0 {
		t.Fatal("lost fence at admission")
	}
}
