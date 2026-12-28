// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "testing"

type retainedContainment struct {
	*containmentFixture
	history *admittedHistory
}

func (f *retainedContainment) historyAuthority(id uint64, h [32]byte) (historyPermit, uint64) {
	return f.history.historyAuthority(id, h)
}

func inspectionCatalog(t *testing.T) (*operationOwner, *localOperator, *retainedContainment, *historyFixture, startupCatalog) {
	t.Helper()
	h, _, src := historyCatalog(t, rotateAccess)
	h.autoPin = true
	f := &retainedContainment{&containmentFixture{recoveryFixture: h.recoveryFixture, run: 90}, h}
	src[0].backend = f
	c, _, _, other := startupCase(f.recoveryFixture)
	g, _, _ := historyCatalog(t, prepareAccess)
	b := g.historyFixture
	b.session = f.session
	b.policy.actor = f.session.actor
	b.dir = &historyDirectoryFixture{memoryDirectory: other, rows: []string{other.data}}
	b.pinHistory()
	src = append(src, installationSource{43, catalogPeer{b}, peerHistoryDirectory{b.dir}})
	owner := &operationOwner{requireHistory: true}
	start := owner.start(c, src)
	if start.blocked {
		t.Fatal("start")
	}
	c.pinned = func(rev uint64, p []installationPin) bool {
		return rev == 7 && len(p) == 2 && p[0].head == h.dir.pin && p[1].head == b.dir.pin
	}
	return owner, start.installations[42].operator, f, b, c
}

func TestRecoveryInspectionLifecycle(t *testing.T) {
	owner, o, f, _, c := inspectionCatalog(t)
	reads := f.checks.reads
	if got := owner.inspectContainmentAll(c); got.blocked || got.possibleExposure || len(got.reports) != 0 || f.checks.reads != reads || f.controls != 0 {
		t.Fatal("inspected ordinary grant")
	}
	f.checks.incomplete = true
	r, ok := o.reconcile()
	if !ok || r.phase != "suspended" || r.historyCount != 5 || f.history.dir.acks != 1 || f.controls != 0 {
		t.Fatal("suspension", r)
	}
	c.pins[0].head = f.history.dir.pin
	f.duringCheck = func(*containmentSamples) {
		if !owner.reconcileAll(c).blocked || !owner.inspectContainmentAll(c).blocked || o.release() {
			t.Fatal("reentry")
		}
	}
	got := owner.inspectContainmentAll(c)
	hold := got.reports[42]
	if got.blocked || !got.possibleExposure || len(got.reports) != 1 || hold.historyCount != 5 || hold.containmentRun != 91 || !hold.blocked || !hold.possibleExposure || f.reads != 1 {
		t.Fatal("hold", got)
	}
	f.duringCheck = nil
	r, ok = o.inspectContainment()
	if !ok || r.historyCount != 5 || r.containmentRun != 92 || f.history.dir.acks != 1 || f.checks.reads != reads+1 {
		t.Fatal("direct", r)
	}
	f.duringCheck = func(v *containmentSamples) { v.attempts[0].blocked = false }
	got = owner.inspectContainmentAll(c)
	if got.blocked || !got.possibleExposure || got.reports[42].containmentRun != 0 || !got.reports[42].blocked {
		t.Fatal("inconclusive", got)
	}
}

func TestRecoveryInspectionDrift(t *testing.T) {
	for _, mode := range []string{"before recovery", "late recovery", "stale suspension", "before inspection", "late inspection", "peer history", "peer session", "late catalog", "late peer", "missing"} {
		t.Run(mode, func(t *testing.T) {
			owner, o, f, b, c := inspectionCatalog(t)
			h := f.history
			f.checks.incomplete = true
			switch mode {
			case "before recovery":
				h.dir.rows[0] = "changed"
			case "late recovery":
				f.checks.during = func(*recoverySamples) { h.dir.rows[0] = "changed" }
			case "stale suspension":
				h.autoPin = false
			}
			r, ok := o.reconcile()
			if mode == "before recovery" || mode == "late recovery" || mode == "stale suspension" {
				if ok || r != (recoveryReport{}) || !o.reopenRequired || o.release() {
					t.Fatal("released recovery", r)
				}
				if mode == "before recovery" && (f.checks.reads != 1 || h.dir.acks != 0) || mode != "before recovery" && h.dir.acks != 1 {
					t.Fatal("lost hold or collected early")
				}
				return
			}
			if !ok || r.phase != "suspended" {
				t.Fatal("setup")
			}
			c.pins[0].head = h.dir.pin
			switch mode {
			case "before inspection", "late inspection":
				if mode == "before inspection" {
					h.dir.rows[0] = "changed"
				} else {
					f.duringCheck = func(*containmentSamples) { h.policy.revision++ }
				}
				if r, ok := o.inspectContainment(); ok || r != (recoveryReport{}) || !o.reopenRequired || mode == "before inspection" && f.controls != 0 {
					t.Fatal("direct disclosure", r)
				}
				return
			case "peer history":
				b.dir.rows[0] = "changed"
			case "peer session":
				b.session.session++
			case "late catalog":
				calls := 0
				c.pinned = func(uint64, []installationPin) bool { calls++; return calls == 1 }
			case "late peer":
				f.duringCheck = func(*containmentSamples) { b.dir.rows[0] = "changed" }
			case "missing":
				c.pins = c.pins[:1]
			}
			got := owner.inspectContainmentAll(c)
			if !got.blocked || !got.possibleExposure || got.reports != nil || owner.checking || h.dir.acks != 1 {
				t.Fatal("partial", got)
			}
			if mode == "late catalog" || mode == "late peer" {
				if f.reads != 1 || o.lastAccessRun != 91 {
					t.Fatal("lost consumption")
				}
			} else if f.controls != 0 {
				t.Fatal("collected before preflight")
			}
		})
	}
}

type retainedIsolation struct {
	*isolationFixture
	history *admittedHistory
}

func (f *retainedIsolation) historyAuthority(id uint64, h [32]byte) (historyPermit, uint64) {
	return f.history.historyAuthority(id, h)
}

func TestRecoveryInspectionInterrupted(t *testing.T) {
	for _, a := range []localAction{rotateAccess, removeAccess} {
		_, f := isolationCase(t, a)
		f.state = observedPrior
		h, c, src := historyCatalog(t, a)
		h.dir.memoryDirectory = directoryFor(f.store)
		h.dir.rows = append(h.dir.rows, f.store.data)
		h.pinHistory()
		c.pins[0].head = h.dir.pin
		src[0].backend = &retainedIsolation{f, h}
		owner := operationOwner{requireHistory: true}
		start := owner.start(c, src)
		if start.blocked {
			t.Fatal("start", a)
		}
		o := start.installations[42].operator
		normal, ok := o.reconcile()
		if !ok || normal.historyCount != 5 || normal.containmentRun != 0 || f.checks != 0 {
			t.Fatal("routine", a, normal)
		}
		got := owner.inspectContainmentAll(c)
		r := got.reports[42]
		if got.blocked || !got.possibleExposure || r.historyCount != 5 || r.containmentRun == 0 || r.action != a || !r.blocked || r.interrupted.state != observedPrior || f.checks != 1 || h.dir.events != "" {
			t.Fatal("interrupted", a, got)
		}
	}
}

func TestRecoveryInspectionBorrowedEvidence(t *testing.T) {
	for _, catalog := range []bool{false, true} {
		owner, o, f, _, c := inspectionCatalog(t)
		f.checks.incomplete = true
		if r, ok := o.reconcile(); !ok || r.phase != "suspended" {
			t.Fatal("setup")
		}
		c.pins[0].head = f.history.dir.pin
		f.duringCheck = func(v *containmentSamples) {
			f.history.dir.duringRead = func(int) { v.activity.sessions[0].closed = false }
		}
		if catalog {
			if got := owner.inspectContainmentAll(c); !got.blocked || got.reports != nil {
				t.Fatal("stale catalog proof")
			}
		} else if r, ok := o.inspectContainment(); ok || r != (recoveryReport{}) {
			t.Fatal("stale direct proof")
		}
		if f.reads != 1 || o.lastAccessRun != 91 {
			t.Fatal("lost consumption")
		}
	}
}
