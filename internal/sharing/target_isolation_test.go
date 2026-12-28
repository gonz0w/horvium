// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestTargetRestoreConflict(t *testing.T) {
	for label, edit := range map[string]func(*savedReview){
		"same mount": func(v *savedReview) { v.Mount = fixtureLocation().mount; v.MountGeneration++ },
		"same path":  func(v *savedReview) { v.Path = "/fixture/files"; v.PathGeneration++ },
		"ancestor":   func(v *savedReview) { v.Path = "/fixture" },
		"descendant": func(v *savedReview) { v.Path = "/fixture/files/photos" },
	} {
		t.Run(label, func(t *testing.T) { checkRestoreConflict(t, edit) })
	}
}

func TestTargetPreparation(t *testing.T) {
	for _, conflict := range []bool{false, true} {
		_, f, s := recoveryCase(t, prepareAccess)
		d := directoryFor(f.store)
		_, existing, _ := recoveryCase(t, rotateAccess)
		c, src := peerJournal(t, existing, func(v *savedReview) {
			if conflict {
				v.Path = "/fixture/files/photos"
			}
		})
		owner := commissionedOwner(t)
		op, ok := owner.open(fixtureScope(f), f, d, d.pin)
		openPeer := func() (*localOperator, bool) {
			return owner.open(c.pins[1].scope, src[1].backend, src[1].directory, c.pins[1].head)
		}
		peer, admitted := openPeer()
		if !ok || !admitted {
			t.Fatal("open")
		}
		if conflict {
			if _, ok := op.review(prepareAccess, 10, s); ok || d.events != "" || !peer.release() {
				t.Fatal("accepted overlapping preparation")
			}
		}
		p, ok := op.review(prepareAccess, 10, s)
		if !ok || !op.cancel(p) {
			t.Fatal("disjoint preparation")
		}
		if conflict {
			if _, ok := openPeer(); ok || !op.release() {
				t.Fatal("cancel dropped target")
			}
			if _, ok := openPeer(); !ok {
				t.Fatal("release retained target")
			}
		}
	}
}

func TestTargetReadiness(t *testing.T) {
	checkResourceReadiness(t, reviewedResources{target: fixtureLocation()}, "acl-target-conflict")
	rows := make([]readinessSample, 6)
	for i, path := range []string{"/share/a", "/share", "/share/b", "/shared", "/unrelated", "/other"} {
		l := fixtureLocation()
		l.mount += uint64(i)
		l.canonicalPath = path
		rows[i].grant.binding.acl.location = l
		rows[i].report = readinessReport{phase: "initial", state: needsPreparation, aclGeneration: 17}
	}
	rows[4].grant.binding.acl.location.mount = rows[0].grant.binding.acl.location.mount
	rows[5].grant.binding.acl.location.mount = rows[3].grant.binding.acl.location.mount
	rows[5].report = readinessReport{phase: "reserved", failed: checkReservation}
	sibling, prior := rows[3], rows[5]
	checkProspectiveTargets(rows)
	for _, i := range []int{0, 1, 2, 4} {
		if rows[i].report != (readinessReport{phase: "initial", failed: "acl-target-conflict"}) {
			t.Fatal("missed or disclosed conflict", i, rows[i].report)
		}
	}
	if rows[3] != sibling || rows[5] != prior {
		t.Fatal("changed unrelated or failed row")
	}
}

func TestTargetRace(t *testing.T) {
	for range 12 {
		_, f, _ := recoveryCase(t, prepareAccess)
		owner := commissionedOwner(t)
		a := owner.acquire(fixtureScope(f))
		b := owner.acquire(groupPeer(f, groupRef{"writers", 2002, 5}))
		start := make(chan struct{})
		results := make(chan bool, 2)
		for i, c := range []*operationClaim{a, b} {
			go func() {
				l := fixtureLocation()
				l.mount += uint64(i)
				<-start
				results <- c.stageResources(reviewedResources{groups: reviewedGroups{c.scope.intent.group}, target: l})
			}()
		}
		close(start)
		if <-results == <-results {
			t.Fatal("expected one winner")
		}
	}
}
