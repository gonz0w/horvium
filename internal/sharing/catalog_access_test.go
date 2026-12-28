// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

func TestCatalogAccessLifecycle(t *testing.T) {
	owner, op, f, b, c, src := mixedHistory(t)
	p, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	requestOutage(f.recoveryFixture)
	supply := f.checks.during
	f.checks.during = func(v *recoverySamples) {
		supply(v)
		if !owner.auditAccess(c, src).blocked || op.cancel(p) || op.release() || owner.acquire(c.pins[1].scope) != nil {
			t.Fatal("reentry")
		}
	}
	got := owner.auditAccess(c, src)
	r := got.reports[42]
	if got.blocked || got.possibleExposure || len(got.reports) != 2 || r.finding != permissionDesired || r.accessRun == 0 || r.accessRun != r.continuityRun || !r.pendingReview || r.historyCount != 4 || got.reports[43] != (recoveryReport{phase: "initial", historyCount: 1}) || !op.cancel(p) || !op.release() {
		t.Fatal("mixed", got)
	}
	f.checks.during = supply
	src = append(src, installationSource{42, f, f.dir})
	next := owner.auditAccess(c, src)
	if next.blocked || next.possibleExposure || next.reports[42].accessRun != r.accessRun+1 || next.reports[42].pendingReview || len(owner.held) != 0 || owner.released[42].lastAccessRun != r.accessRun+1 || f.dir.events != "" || b.dir.events != "" {
		t.Fatal("released", next)
	}
	f.checks.run--
	replay := owner.auditAccess(c, src)
	if replay.blocked || !replay.possibleExposure || replay.reports[42].failure.Check != failedControls || replay.reports[42].accessRun != 0 {
		t.Fatal("replay", replay)
	}
}

func TestCatalogAccessFailurePreservesGrant(t *testing.T) {
	for _, mode := range []string{"binding", "login", "denial", "collection"} {
		t.Run(mode, func(t *testing.T) {
			owner, op, f, c := readinessCase(t, rotateAccess)
			p, ok := op.review(rotateAccess, 10, f.request.selection)
			if !ok {
				t.Fatal("preview")
			}
			want := failedGrant
			switch mode {
			case "binding":
				f.extra = true
			case "login":
				want = failedLogin
				f.checks.during = func(v *recoverySamples) { v.results.logins[2].result = guestLogin }
			case "denial":
				want = failedDenials
				f.checks.during = func(v *recoverySamples) { v.results.denials[0].client = 0 }
			case "collection":
				want = failedCollection
				f.checks.incomplete = true
			}
			got := owner.auditAccess(c, nil)
			r := got.reports[42]
			if got.blocked || !got.possibleExposure || !r.possibleExposure || !r.blocked || r.finding != permissionUnknown || r.failure.Check != want || r.phase != "complete" || r.accessRun != 0 || !r.pendingReview || !op.cancel(p) || f.dir.events != "" || op.local.owner == nil {
				t.Fatal("failed audit", got)
			}
			f.extra = false
			f.checks.incomplete = false
			f.checks.during = nil
			if retry := owner.auditAccess(c, nil); retry.blocked || retry.possibleExposure || retry.reports[42].accessRun == 0 {
				t.Fatal("retry", retry)
			}
		})
	}
}

func TestCatalogAccessTransitions(t *testing.T) {
	for _, a := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		owner, op, f, c := readinessCase(t, a)
		p, ok := op.review(a, 10, f.request.selection)
		if !ok {
			t.Fatal("preview")
		}
		if a == prepareAccess {
			c.pins[0].head = f.dir.pin
			if got := owner.auditAccess(c, nil); got.blocked || got.reports[42].phase != "reserved" || !got.reports[42].pendingReview || f.checks.reads != 0 {
				t.Fatal("reservation", got)
			}
		}
		want := map[localAction]operatorOutcome{prepareAccess: accessPrepared, rotateAccess: accessRotated, removeAccess: accessRemoved}
		if op.confirm(p) != want[a] || !op.release() {
			t.Fatal("confirmation")
		}
		c.pins[0].head = f.dir.pin
		src := []installationSource{{42, f, f.dir}}
		events := f.dir.events
		f.removed.run = f.checks.run
		got := owner.auditAccess(c, src)
		r := got.reports[42]
		if got.blocked || got.possibleExposure || r.historyCount != len(f.dir.rows) || f.dir.events != events || len(owner.held) != 0 {
			t.Fatal("transition", a, got)
		}
		switch a {
		case prepareAccess:
			if r.finding != permissionDesired || r.stage != preparing || r.accessRun != 0 {
				t.Fatal("empty grant", r)
			}
		case rotateAccess:
			if r.phase != "rotated" || r.accessRun == 0 || r.operation != 10 {
				t.Fatal("rotation", r)
			}
		case removeAccess:
			if !r.blocked || r.removalRun == 0 || r.accessRun != 0 {
				t.Fatal("removal", r)
			}
			f.removed.sample = func(v *removedSamples) { v.access.attempts[23].session = 0 }
			if bad := owner.auditAccess(c, src); bad.blocked || !bad.possibleExposure || bad.reports[42].removalRun != 0 || !bad.reports[42].blocked {
				t.Fatal("missed exposure", bad)
			}
		}
	}
}

func TestCatalogAccessAdmission(t *testing.T) {
	for _, mode := range []string{"conflict", "history", "session", "policy", "late peer", "late evidence", "late catalog", "missing"} {
		t.Run(mode, func(t *testing.T) {
			owner, op, f, b, c, src := mixedHistory(t)
			extendPeer(t, f, b, &c, func(v *savedReview) {
				if mode == "conflict" {
					v.Path = "/fixture/files/child"
				}
			})
			if !op.release() {
				t.Fatal("release")
			}
			src = append(src, installationSource{42, f, f.dir})
			first, peer, reads := owner.released[42], owner.released[43], f.checks.reads
			switch mode {
			case "history":
				b.dir.rows[0] = "bad"
			case "session":
				b.session.session++
			case "missing":
				src = src[1:]
			case "policy":
				f.checks.during = func(*recoverySamples) { f.policy.revision++ }
			case "late peer":
				f.checks.during = func(*recoverySamples) { b.dir.rows[1] = "bad" }
			case "late evidence", "late catalog":
				pin, calls := c.pinned, 0
				c.pinned = func(rev uint64, p []installationPin) bool {
					calls++
					if calls == 2 {
						if mode == "late catalog" {
							return false
						}
						f.members.users[0].enabled = false
					}
					return pin(rev, p)
				}
			}
			got := owner.auditAccess(c, src)
			if got.reports != nil || !got.blocked || !got.possibleExposure || owner.checking || len(owner.held) != 0 || owner.released[43] != peer || f.dir.events != "" || b.dir.events != "" {
				t.Fatal("partial", got)
			}
			switch mode {
			case "policy", "late peer", "late evidence", "late catalog":
				reads++
				first.lastAccessRun = f.checks.run
			}
			if f.checks.reads != reads || owner.released[42] != first {
				t.Fatal("consumption", f.checks.reads, reads)
			}
		})
	}
}

func TestCatalogAccessHolds(t *testing.T) {
	owner, f, _, c, src := releasedSuspension(t, true)
	reads := f.checks.reads
	got := owner.auditAccess(c, src)
	if got.blocked || !got.possibleExposure || len(got.reports) != 2 || got.reports[42].containmentRun != 91 || !got.reports[42].blocked || f.checks.reads != reads || f.history.dir.acks != 1 {
		t.Fatal("suspended", got)
	}
}

func TestCatalogAccessPreparationIntent(t *testing.T) {
	owner, op, _, _ := readinessCase(t, prepareAccess)
	if !op.release() {
		t.Fatal("release")
	}
	f, c, src := historyCatalog(t, rotateAccess)
	f.dir.rows = f.dir.rows[:3]
	f.dir.data = f.dir.rows[2]
	f.dir.pin = f.dir.head()
	f.pinHistory()
	c.pins[0].head = f.dir.pin
	reads := f.reads
	got := owner.auditAccess(c, src)
	r := got.reports[42]
	if got.blocked || !got.possibleExposure || !r.blocked || r.phase != "intent" || r.historyCount != 3 || r.accessRun != 0 || f.reads != reads || f.checks.controls != 0 || f.dir.events != "" {
		t.Fatal("intent", got)
	}
}

func TestCatalogAccessAmbiguousClaim(t *testing.T) {
	owner, op, f, c := readinessCase(t, rotateAccess)
	claim := op.guard.claim
	if !claim.stageResources(claim.current) {
		t.Fatal("stage")
	}
	reads := f.checks.reads
	if got := owner.auditAccess(c, nil); !got.blocked || got.reports != nil || reads != f.checks.reads || claim.proposed != claim.current {
		t.Fatal("ambiguous", got)
	}
}
