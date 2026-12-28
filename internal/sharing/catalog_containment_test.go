// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

// Supply a later externally suspended history to an owner that released
// its last completed grant. The second installation has no eligible hold.
func releasedSuspension(t *testing.T, peerActive bool) (*operationOwner, *retainedContainment, *historyFixture, startupCatalog, []installationSource) {
	t.Helper()
	owner, op, _, b, c, src := mixedHistory(t)
	if peerActive {
		if _, ok := owner.reopenReleased(c, src); !ok {
			t.Fatal("peer")
		}
		src = nil
	}
	if !op.release() {
		t.Fatal("release")
	}
	_, other, f, _, _ := inspectionCatalog(t)
	f.checks.incomplete = true
	if r, ok := other.reconcile(); !ok || r.phase != "suspended" {
		t.Fatal("suspend", r)
	}
	c.pins[0].head = f.history.dir.pin
	c.pinned = func(rev uint64, p []installationPin) bool {
		return rev == 7 && len(p) == 2 && p[0].head == f.history.dir.pin && p[1].head == b.dir.pin
	}
	return owner, f, b, c, append(src, installationSource{42, f, f.history.dir})
}

func TestCatalogContainmentLifecycle(t *testing.T) {
	for _, active := range []bool{false, true} {
		owner, f, b, c, src := releasedSuspension(t, active)
		held, released, reads := len(owner.held), len(owner.released), f.checks.reads
		f.duringCheck = func(*containmentSamples) {
			if !owner.catalogContainment(c, src).blocked || owner.acquire(c.pins[0].scope) != nil {
				t.Fatal("reentry")
			}
			if _, ok := owner.reopenReleased(c, src); ok {
				t.Fatal("opened during inspection")
			}
		}
		got := owner.catalogContainment(c, src)
		r := got.reports[42]
		if got.blocked || !got.possibleExposure || len(got.reports) != 1 || !r.blocked || !r.possibleExposure || r.phase != "suspended" || r.containmentRun != 91 || r.historyCount != 5 || f.reads != 1 {
			t.Fatal("hold", got)
		}
		if len(owner.held) != held || len(owner.released) != released || owner.released[42].count != 5 || owner.released[42].lastAccessRun != 91 || f.history.dir.acks != 1 || b.dir.events != "" || reads != f.checks.reads {
			t.Fatal("state")
		}
		f.duringCheck = nil
		f.run = 90
		again := owner.catalogContainment(c, src)
		if again.blocked || !again.possibleExposure || again.reports[42].containmentRun != 0 || f.reads != 1 {
			t.Fatal("replay", again)
		}
		f.duringCheck = func(v *containmentSamples) { v.attempts[0].blocked = false }
		failed := owner.catalogContainment(c, src)
		if failed.blocked || !failed.possibleExposure || !failed.reports[42].blocked || failed.reports[42].containmentRun != 0 || owner.released[42].lastAccessRun != 92 {
			t.Fatal("inconclusive", failed)
		}
	}
}

func TestCatalogContainmentDrift(t *testing.T) {
	for _, mode := range []string{"source", "peer history", "peer recovery", "revoked during history", "session", "late pin", "late history", "late recovery", "late evidence", "during recovery"} {
		t.Run(mode, func(t *testing.T) {
			owner, f, b, c, src := releasedSuspension(t, false)
			prior, peer := owner.released[42], owner.released[43]
			var borrowed []sessionStatus
			f.duringCheck = func(v *containmentSamples) {
				borrowed = v.activity.sessions
				if mode == "during recovery" {
					f.policy.revision++
				}
			}
			early := true
			switch mode {
			case "source":
				src = src[1:]
			case "peer history":
				b.dir.rows[0] = "changed"
			case "peer recovery":
				b.policy.actor++
			case "revoked during history":
				b.dir.duringRead = func(i int) {
					if i == 0 {
						f.policy.revision++
					}
				}
			case "session":
				b.session.session++
			default:
				early = false
			}
			pin, calls := c.pinned, 0
			c.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if calls == 2 {
					switch mode {
					case "late pin":
						return false
					case "late history":
						b.dir.rows[0] = "changed"
					case "late recovery":
						b.policy.revision++
					case "late evidence":
						borrowed[0].closed = false
					}
				}
				return pin(rev, p)
			}
			got := owner.catalogContainment(c, src)
			if !got.blocked || !got.possibleExposure || got.reports != nil || owner.checking || len(owner.held) != 0 || owner.released[43] != peer || f.history.dir.opened != f.history.dir.closed || b.dir.opened != b.dir.closed {
				t.Fatal("partial", got)
			}
			if early {
				if f.controls != 0 {
					t.Fatal("early collection")
				}
			} else {
				prior.lastAccessRun = 91
				if f.reads != 1 {
					t.Fatal("missing inspection")
				}
			}
			if owner.released[42] != prior {
				t.Fatal("checkpoint", owner.released[42])
			}
			if mode == "late pin" {
				c.pinned = pin
				opened, ok := owner.reopenReleased(c, src)
				if !ok || opened[42].lastAccessRun != 91 {
					t.Fatal("lost run")
				}
				f.run = 90
				if r, ok := opened[42].inspectContainment(); !ok || r.containmentRun != 0 || f.reads != 1 {
					t.Fatal("replay on reopen")
				}
			}
		})
	}
}

func TestCatalogContainmentActive(t *testing.T) {
	owner, op, f, _, c := inspectionCatalog(t)
	p, ok := op.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	reads := f.checks.reads
	if got := owner.catalogContainment(c, nil); got.blocked || got.possibleExposure || len(got.reports) != 0 || !op.cancel(p) || f.checks.reads != reads || f.controls != 0 {
		t.Fatal("ordinary grant", got)
	}
	f.checks.incomplete = true
	if r, ok := op.reconcile(); !ok || r.phase != "suspended" {
		t.Fatal("hold")
	}
	c.pins[0].head = f.history.dir.pin
	pin := c.pinned
	c.pinned = func(rev uint64, p []installationPin) bool { return f.reads == 0 && pin(rev, p) }
	if got := owner.catalogContainment(c, nil); !got.blocked || got.reports != nil || op.lastAccessRun != 91 {
		t.Fatal("late failure", got)
	}
	c.pinned = pin
	if got := owner.catalogContainment(c, nil); got.blocked || got.reports[42].containmentRun != 92 || !got.possibleExposure {
		t.Fatal("retry", got)
	}
}

func TestCatalogContainmentInterrupted(t *testing.T) {
	for _, a := range []localAction{rotateAccess, removeAccess} {
		owner, op, _, _ := readinessCase(t, a)
		if !op.release() {
			t.Fatal("release")
		}
		_, f := isolationCase(t, a)
		f.state = observedPrior
		h, c, src := historyCatalog(t, a)
		h.dir.memoryDirectory = directoryFor(f.store)
		h.dir.rows = append(h.dir.rows, f.store.data)
		h.pinHistory()
		c.pins[0].head = h.dir.pin
		src[0].backend = &retainedIsolation{f, h}
		got := owner.catalogContainment(c, src)
		r := got.reports[42]
		if got.blocked || !got.possibleExposure || !r.blocked || r.action != a || r.historyCount != 5 || r.interrupted.state != observedPrior || r.containmentRun == 0 || r.containmentRun != r.interrupted.run || owner.released[42].lastAccessRun != r.containmentRun || f.checks != 1 || h.dir.events != "" {
			t.Fatal("interruption", a, got)
		}
		audit := owner.auditAccess(c, src)
		next := audit.reports[42]
		if audit.blocked || !audit.possibleExposure || !next.blocked || next.containmentRun <= r.containmentRun || next.interrupted.run != next.containmentRun || next.action != a || f.checks != 2 || h.dir.events != "" {
			t.Fatal("audit", a, audit)
		}
	}
}
