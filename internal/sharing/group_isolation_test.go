// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func groupPeer(f *recoveryFixture, g groupRef) operationScope {
	c, _, _, _ := startupCase(f)
	s := c.pins[1].scope
	s.intent.group = g
	return s
}

func TestDedicatedGroupOrder(t *testing.T) {
	for _, g := range []groupRef{{"other", 3001, 99}, {"PHOTOS", 6000, 1}} {
		_, f, s := recoveryCase(t, prepareAccess)
		owner := commissionedOwner(t)
		d := directoryFor(f.store)
		a := fixtureScope(f)
		b := groupPeer(f, g)
		op, ok := owner.open(a, f, d, d.pin)
		if !ok {
			t.Fatal("open")
		}
		peer := owner.acquire(b)
		if peer == nil {
			t.Fatal("unreviewed scope")
		}
		if _, ok := op.review(prepareAccess, 10, s); ok || d.events != "" || op.last != 0 {
			t.Fatal("claimed another dedicated group", g)
		}
		peer.drop()
		p, ok := op.review(prepareAccess, 10, s)
		if !ok || !op.cancel(p) || owner.acquire(b) != nil {
			t.Fatal("cancel lost groups")
		}
		p, ok = op.review(prepareAccess, 11, s)
		if !ok || op.confirm(p) != accessPrepared || owner.acquire(b) != nil || !op.release() {
			t.Fatal("completion lost groups")
		}
		peer = owner.acquire(b)
		if peer == nil {
			t.Fatal("release")
		}
		if _, ok := owner.open(a, f, d, d.pin); ok {
			t.Fatal("readmitted conflicting grant")
		}
		peer.drop()
		if _, ok := owner.open(a, f, d, d.pin); !ok || owner.acquire(b) != nil {
			t.Fatal("failed open leaked claim or ignored stored groups")
		}
	}
}

func TestDedicatedGroupStartup(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		_, f, _ := recoveryCase(t, rotateAccess)
		c, src, d, _ := startupCase(f)
		c.pins[1].scope.intent.group = groupRef{"ARCHIVE", 4001, 99}
		c.pinned = func(uint64, []installationPin) bool { return true }
		if reverse {
			slices.Reverse(c.pins)
		}
		reads := f.reads
		f.extra = true
		owner := new(operationOwner)
		if result := owner.start(c, src); !result.blocked || result.installations != nil || owner.ready || d.events != "" || f.reads != reads {
			t.Fatal("admitted conflicting startup", reverse, result.blocked, d.events, reads, f.reads)
		}
	}
}

func TestResourceReplacement(t *testing.T) {
	for _, lost := range []bool{false, true} {
		_, f, s := recoveryCase(t, prepareAccess)
		d := directoryFor(f.store)
		owner := commissionedOwner(t)
		a := fixtureScope(f)
		op, ok := owner.open(a, f, d, d.pin)
		if !ok {
			t.Fatal("open")
		}
		p, ok := op.review(prepareAccess, 10, s)
		if !ok || !op.cancel(p) || !op.release() {
			t.Fatal("reserve")
		}
		r, _, ok := decodeJournal(d.data, 42, d.pin)
		if !ok {
			t.Fatal("decode")
		}
		r.Review.Groups[1].Name = "previous"
		r.Review.Mount, r.Review.Path = 99, "/previous"
		d.data = encodeJournal(r)
		d.pin = d.head()
		op, ok = owner.open(a, f, d, d.pin)
		if !ok {
			t.Fatal("reopen")
		}
		old := groupPeer(f, groupRef{"PREVIOUS", 5001, 1})
		next := groupPeer(f, groupRef{"Archive", 5002, 2})
		ordinary := owner.acquire(groupPeer(f, groupRef{"writers", 2002, 5}))
		if ordinary == nil {
			t.Fatal("ordinary peer")
		}
		aliases := func(name string) bool {
			return ordinary.stageResources(reviewedResources{groups: reviewedGroups{ordinary.scope.intent.group, {name, 6000, 7}}})
		}
		canStage := func(mount uint64, path string) bool {
			l := fixtureLocation()
			l.mount, l.canonicalPath = mount, path
			return ordinary.stageResources(reviewedResources{groups: reviewedGroups{ordinary.scope.intent.group}, target: l})
		}
		checkTargets := func(holdOld bool) {
			t.Helper()
			if canStage(41, "/other") || canStage(77, "/fixture/files/sub") || canStage(99, "/other") == holdOld || canStage(77, "/previous") == holdOld {
				t.Fatal("incorrect target reservation")
			}
		}
		during := false
		d.during = func() {
			during = true
			checkTargets(true)
			if owner.acquire(old) != nil || owner.acquire(next) != nil || aliases("previous") || aliases("archive") {
				t.Fatal("gap during reservation")
			}
		}
		if lost {
			d.fail = "lost ack"
		}
		p, ok = op.review(prepareAccess, 11, s)
		if !during || ok == lost || owner.acquire(next) != nil || aliases("archive") || aliases("previous") == lost {
			t.Fatal("new group lost")
		}
		checkTargets(lost)
		ordinary.drop()
		if lost {
			if owner.acquire(old) != nil || op.release() {
				t.Fatal("ambiguous publication dropped old groups")
			}
		} else if owner.acquire(old) == nil || !op.cancel(p) {
			t.Fatal("superseded groups retained")
		}
	}
}

func TestDedicatedGroupReadiness(t *testing.T) {
	owner, o, f, c := readinessCase(t, prepareAccess)
	_, _, _, other := startupCase(f.recoveryFixture)
	g, _, _ := historyCatalog(t, prepareAccess)
	b := g.historyFixture
	b.dir = &historyDirectoryFixture{memoryDirectory: other, rows: []string{other.data}}
	b.pinHistory()
	peerScope := groupPeer(f.recoveryFixture, groupRef{"archive", 3001, 9})
	peer, ok := owner.open(peerScope, catalogPeer{b}, peerHistoryDirectory{b.dir}, other.pin)
	if !ok {
		t.Fatal("open peer")
	}
	c.pins = append(c.pins, installationPin{peerScope, other.pin})
	c.pinned = func(uint64, []installationPin) bool { return true }
	rows, ok := owner.permissionReadiness(c)
	if !ok || len(rows) != 2 || rows[42] != (readinessReport{phase: "initial", failed: "dedicated-group-conflict"}) || f.dir.events != "" {
		t.Fatal("readiness", rows)
	}
	if _, ok := o.review(prepareAccess, 10, f.request.selection); ok || !peer.release() {
		t.Fatal("conflict")
	}
	c.pins = c.pins[:1]
	rows, ok = owner.permissionReadiness(c)
	if !ok || rows[42].state != needsPreparation {
		t.Fatal("stale conflict")
	}
}

func TestDedicatedGroupRace(t *testing.T) {
	for range 12 {
		_, f, s := recoveryCase(t, prepareAccess)
		owner := commissionedOwner(t)
		d := directoryFor(f.store)
		op, ok := owner.open(fixtureScope(f), f, d, d.pin)
		if !ok {
			t.Fatal("open")
		}
		b := groupPeer(f, groupRef{"alternate", 3002, 55})
		start := make(chan struct{})
		peer := make(chan *operationClaim, 1)
		review := make(chan bool, 1)
		go func() { <-start; peer <- owner.acquire(b) }()
		go func() { <-start; _, ok := op.review(prepareAccess, 10, s); review <- ok }()
		close(start)
		admitted, prepared := <-peer != nil, <-review
		if admitted == prepared || prepared != (d.acks == 1) {
			t.Fatal("expected one winner", admitted, prepared, d.acks)
		}
	}
}

func TestOrdinaryGroupsRemainShared(t *testing.T) {
	_, f, _ := recoveryCase(t, prepareAccess)
	owner := commissionedOwner(t)
	a := owner.acquire(fixtureScope(f))
	b := owner.acquire(groupPeer(f, groupRef{"writers", 4001, 1}))
	shared := groupRef{"archive", 3001, 9}
	if a == nil || b == nil || !a.stageResources(reviewedResources{groups: reviewedGroups{a.scope.intent.group, shared}}) {
		t.Fatal("first group set")
	}
	a.commitResources()
	if !b.stageResources(reviewedResources{groups: reviewedGroups{shared, b.scope.intent.group}}) {
		t.Fatal("refused ordinary primary group")
	}
	b.commitResources()
	if b.stageResources(reviewedResources{groups: reviewedGroups{a.scope.intent.group, b.scope.intent.group}}) {
		t.Fatal("accepted peer dedicated group")
	}
}
