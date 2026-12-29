// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestIdentifierEvidencePreparation(t *testing.T) {
	for _, at := range []int{1, 2, 3} {
		f, s := localCase()
		f.ids.files.rows = []identifierReference{{idKey{uid: 1001}, 7, 51}}
		p, ok := openLocalPermissions(f, f.store, 42, f.store.head())
		if !ok {
			t.Fatal("open")
		}
		p.journal.afterPublish = func() bool {
			if f.store.writes == at {
				f.ids.files.rows[0].object++
			}
			return true
		}
		r, ok := p.selectLocal(9, s)
		if at == 1 {
			if ok || p.pending.operation != 0 {
				t.Error("stale preview")
			}
		} else if !ok || p.apply(r) != permissionUncertain || p.apply(r) != permissionRefused {
			t.Error("completion", at)
		}
		if f.store.writes != at || (f.steps == "W") != (at == 3) {
			t.Error("advanced", at)
		}
	}
}

func TestIdentifierEvidenceAccess(t *testing.T) {
	for _, visitor := range []bool{false, true} {
		for _, mode := range []string{"before", "after", "outage", "reorder"} {
			owner, _, f, c := readinessCase(t, rotateAccess)
			start := f.reads
			var rows []identifierBinding
			f.localFixture.during = func(i int) {
				h := &f.ids
				if visitor {
					h = &f.visitorIDs
				}
				h.assignments = slices.Clone(h.assignments)
				if mode == "before" && i == start+2 || mode == "after" && i == start+3 {
					rows = h.assignments
				}
			}
			requestOutage(f.recoveryFixture)
			supply := f.checks.during
			f.checks.during = func(v *recoverySamples) {
				supply(v)
				if mode == "outage" || mode == "reorder" {
					x := v.continuity[3].identity
					rows = x.ids.assignments
					if visitor {
						rows = x.visitorIDs.assignments
					}
				}
			}
			pin := c.pinned
			c.pinned = func(rev uint64, p []installationPin) bool {
				if rows != nil {
					if mode == "reorder" {
						slices.Reverse(rows)
					} else {
						rows[0].generation++
					}
				}
				return pin(rev, p)
			}
			got := owner.auditAccess(c, nil)
			if rows == nil || got.blocked != (mode != "reorder") || got.possibleExposure != got.blocked || got.blocked && got.reports != nil || !got.blocked && got.reports[42].continuityRun == 0 || f.dir.events != "" {
				t.Error(mode, visitor, got)
			}
		}
	}
}

func TestIdentifierEvidenceInitialDenial(t *testing.T) {
	for _, mode := range []string{"retired", "borrowed", "fresh"} {
		owner, _, f, c := readinessCase(t, rotateAccess)
		start, reads := f.reads, f.checks.reads
		f.checks.adjust = func(c *recoveryControls) { c.control.denial.nonmember.history.sources[0].restorable = true }
		var first *identifierReference
		f.localFixture.during = func(i int) {
			f.visitorIDs = fixtureVisitorIDs()
			f.visitorIDs.restorable.rows = []identifierReference{{idKey{uid: 1002}, 8, uint64(i)}}
			if i == start+1 {
				first = &f.visitorIDs.restorable.rows[0]
				if mode == "retired" {
					f.visitorIDs.assignments[0].state = retiredID
				}
			}
		}
		f.checks.during = func(*recoverySamples) {
			if mode == "borrowed" {
				first.object++
			}
		}
		got := owner.auditAccess(c, nil)
		if mode == "fresh" {
			if got.blocked || got.possibleExposure || got.reports[42].accessRun == 0 {
				t.Error("observation-local tokens", got)
			}
		} else if !got.possibleExposure || mode == "retired" && (f.checks.reads != reads || got.reports[42].failure.Check != failedDenials) || mode == "borrowed" && (!got.blocked || got.reports != nil) {
			t.Error(mode, got)
		}
	}
}

func TestIdentifierEvidenceWithdrawal(t *testing.T) {
	for _, mode := range []string{"rotation", "removal", "final", "cutover", "local"} {
		for _, visitor := range []bool{false, true} {
			p, f := rotationCase(t)
			h := &f.evidence.identities[2].ids
			if visitor {
				h = &f.evidence.identities[2].visitorIDs
			}
			if mode == "final" {
				h = &f.evidence.ids
				if visitor {
					h = &f.evidence.nonmemberIDs
				}
			}
			if mode == "local" || mode == "cutover" {
				h = &f.ids
				if visitor {
					h = &f.visitorIDs
				}
			}
			rows := h.assignments
			change := func() { rows[0].state = retiredID }
			if mode == "cutover" {
				start := f.reads
				f.localFixture.during = func(i int) {
					if i > start+1 {
						h.assignments = slices.Clone(h.assignments)
					}
				}
				f.beforeReplacement = func() { change() }
			} else {
				p.journal.afterPublish = func() bool {
					if f.store.writes == 5 {
						change()
					}
					return true
				}
			}
			if mode == "removal" || mode == "final" {
				if p.removeLocal(f.request) != removalUncertain || p.removeLocal(f.request) != removalRefused {
					t.Error(mode, visitor)
				}
			} else if p.rotateLocal(f.approved) != rotationUncertain || p.rotateLocal(f.approved) != rotationRefused {
				t.Error(mode, visitor)
			}
			if f.lifecycle.phase != reconcile || p.owner != nil || (mode == "cutover" && f.replacementCalls != 0) || f.retiredCalls+f.calls != 1 {
				t.Error("hold", mode, visitor)
			}
		}
	}
}

func initialAccessGrant(t *testing.T, o *localOperator) recoveryGrant {
	t.Helper()
	var pins recoveryGrant
	if finding, _, contents := o.local.journal.compareGrant(&pins, nil); finding != permissionDesired || contents != populatedTree {
		t.Fatal("initial grant")
	}
	return pins
}
