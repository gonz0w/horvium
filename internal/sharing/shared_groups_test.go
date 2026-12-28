// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestSharedGroupPreparation(t *testing.T) {
	for _, g := range []groupRef{{"archive", 3001, 10}, {"ARCHIVE", 3001, 9}, {"photos", 5000, 10}, {"other", 3002, 10}} {
		_, f, s := recoveryCase(t, prepareAccess)
		d := directoryFor(f.store)
		owner := commissionedOwner(t)
		op, ok := owner.open(fixtureScope(f), f, d, d.pin)
		peer := owner.acquire(groupPeer(f, groupRef{"writers", 2002, 5}))
		if !ok || peer == nil || !peer.stageResources(reviewedResources{groups: reviewedGroups{peer.scope.intent.group, g}}) {
			t.Fatal("setup")
		}
		if _, ok := op.review(prepareAccess, 10, s); ok || d.events != "" {
			t.Fatal("published conflicting proposal", g)
		}
		peer.commitResources()
		if _, ok := op.review(prepareAccess, 10, s); ok || d.events != "" {
			t.Fatal("ignored committed group", g)
		}
		peer.drop()
		if _, ok := op.review(prepareAccess, 10, s); !ok {
			t.Fatal("held after release")
		}
	}
}

func peerJournal(t *testing.T, f *recoveryFixture, edit func(*savedReview)) (startupCatalog, []installationSource) {
	t.Helper()
	c, src, d, other := startupCase(f)
	r, _, ok := decodeJournal(d.data, 42, d.pin)
	if !ok {
		t.Fatal("decode")
	}
	b := c.pins[1].scope
	r.Installation = b.installation
	v := r.Review
	v.Service, v.Filesystem = b.service, b.intent.target.filesystemGUID
	v.User, v.UID, v.RID = b.intent.user.name, b.intent.user.uid, b.intent.user.sid.rid
	v.Primary, v.Dedicated = b.intent.group.gid, b.intent.group.gid
	v.Groups[0] = savedGroup{"writers", v.Dedicated, b.intent.group.generation}
	v.Mount++
	v.Path += "-peer"
	edit(v)
	other.data = encodeJournal(r)
	other.pin = other.head()
	c.pins[1].head = other.pin
	c.pinned = func(uint64, []installationPin) bool { return true }
	slices.Reverse(src) // Match source and pin order.
	return c, src
}

func TestSharedGroupRestore(t *testing.T) {
	checkRestoreConflict(t, func(v *savedReview) { v.Groups[1].Generation++ })
}

func checkRestoreConflict(t *testing.T, edit func(*savedReview)) {
	t.Helper()
	for _, reverse := range []bool{false, true} {
		_, f, _ := recoveryCase(t, rotateAccess)
		c, src := peerJournal(t, f, edit)
		if reverse {
			slices.Reverse(c.pins)
			slices.Reverse(src)
		}
		owner := commissionedOwner(t)
		a, ok := owner.open(c.pins[0].scope, src[0].backend, src[0].directory, c.pins[0].head)
		if !ok {
			t.Fatal("first open", reverse)
		}
		if _, ok := owner.open(c.pins[1].scope, src[1].backend, src[1].directory, c.pins[1].head); ok {
			t.Fatal("inconsistent restore", reverse)
		}
		if !a.release() {
			t.Fatal("release")
		}
		if _, ok := owner.open(c.pins[1].scope, src[1].backend, src[1].directory, c.pins[1].head); !ok {
			t.Fatal("failed open leaked claim")
		}
		reads := f.reads
		if result := new(operationOwner).start(c, src); !result.blocked || result.installations != nil || f.reads != reads {
			t.Fatal("startup reconciliation before conflict")
		}
	}
}

func TestProspectiveSharedGroups(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		rows := make([]readinessSample, 5)
		for i, g := range []groupRef{{"archive", 3001, 9}, {"ARCHIVE", 5001, 9}, {"archive", 3001, 9}, {"other", 3002, 1}, {"other", 3002, 2}} {
			rows[i].grant.groups[0] = g
			rows[i].report = readinessReport{phase: "initial", state: needsPreparation, aclGeneration: 17}
		}
		rows[4].report = readinessReport{phase: "reserved", failed: checkReservation}
		unaffected, failed := rows[3], rows[4]
		if reverse {
			slices.Reverse(rows)
		}
		checkProspectiveGroups(rows)
		if reverse {
			slices.Reverse(rows)
		}
		for _, row := range rows[:3] {
			if row.report != (readinessReport{phase: "initial", failed: "shared-group-conflict"}) {
				t.Fatal("ambiguous prospective report", row.report)
			}
		}
		if rows[3] != unaffected || rows[4] != failed {
			t.Fatal("unrelated or earlier failure changed")
		}
	}
}

func TestSharedGroupRace(t *testing.T) {
	for range 12 {
		_, f, _ := recoveryCase(t, prepareAccess)
		owner := commissionedOwner(t)
		a := owner.acquire(fixtureScope(f))
		b := owner.acquire(groupPeer(f, groupRef{"writers", 2002, 5}))
		start := make(chan struct{})
		results := make(chan bool, 2)
		for i, c := range []*operationClaim{a, b} {
			go func() {
				<-start
				results <- c.stageResources(reviewedResources{groups: reviewedGroups{c.scope.intent.group, {"archive", 3001, uint64(i + 1)}}})
			}()
		}
		close(start)
		if <-results == <-results {
			t.Fatal("expected one winner")
		}
	}
}

func TestSharedGroupReadiness(t *testing.T) {
	checkResourceReadiness(t, reviewedResources{groups: reviewedGroups{{"archive", 3001, 10}}}, "shared-group-conflict")
}

func checkResourceReadiness(t *testing.T, resources reviewedResources, want readinessCheck) {
	t.Helper()
	owner, _, f, c := readinessCase(t, prepareAccess)
	_, _, _, other := startupCase(f.recoveryFixture)
	g, _, _ := historyCatalog(t, prepareAccess)
	b := g.historyFixture
	b.dir = &historyDirectoryFixture{memoryDirectory: other, rows: []string{other.data}}
	b.pinHistory()
	scope := groupPeer(f.recoveryFixture, groupRef{"writers", 2002, 5})
	peer, ok := owner.open(scope, catalogPeer{b}, peerHistoryDirectory{b.dir}, other.pin)
	if !ok || !peer.guard.claim.stageResources(resources) {
		t.Fatal("open peer")
	}
	c.pins = append(c.pins, installationPin{scope, other.pin})
	c.pinned = func(uint64, []installationPin) bool { return true }
	rows, ok := owner.permissionReadiness(c)
	if !ok || rows[42] != (readinessReport{phase: "initial", failed: want}) || f.dir.events != "" {
		t.Fatal("held resource conflict", rows)
	}
}

func TestSharedGroupJournalNames(t *testing.T) {
	a := newGroupAssignments()
	a.add([]groupRef{{"disk", 3001, 1}})
	for _, name := range []string{"DISK", "diſk", "disK"} {
		if !a.conflicts([]groupRef{{name, 3002, 1}}) {
			t.Fatal("missed alias", name)
		}
	}
}
