// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

// Advance the released peer from commissioning to a valid reservation
// without reopening it under the active owner.
func extendPeer(t *testing.T, f *admittedHistory, b *historyFixture, c *startupCatalog, edit func(*savedReview)) {
	t.Helper()
	_, src := peerJournal(t, f.recoveryFixture, edit)
	d := src[1].directory.(otherDirectory).memoryDirectory
	r, _, ok := decodeJournal(d.data, 43, d.pin)
	if !ok {
		t.Fatal("peer record")
	}
	r.Phase, r.Result = "reserved", 0
	b.dir.data = encodeJournal(r)
	b.dir.rows = append(b.dir.rows, b.dir.data)
	b.dir.pin = b.dir.head()
	b.pinHistory()
	c.pins[1].head = b.dir.pin
	c.pinned = func(rev uint64, p []installationPin) bool {
		return rev == 7 && len(p) == 2 && p[0].head == f.dir.pin && p[1].head == b.dir.pin
	}
}

func TestRestoreAssessment(t *testing.T) {
	for _, allReleased := range []bool{false, true} {
		owner, o, f, b, c, src := mixedHistory(t)
		extendPeer(t, f, b, &c, func(v *savedReview) {
			v.Path = "/fixture/files/photos"
			v.Groups[1].Generation++
		})
		if allReleased {
			if !o.release() {
				t.Fatal("release")
			}
			src = append(src, installationSource{42, f, f.dir})
			slices.Reverse(c.pins)
			c.pinned = func(_ uint64, p []installationPin) bool { return slices.Equal(c.pins, p) }
		}
		reads, probes := f.reads, f.checks.reads
		rows, ok := owner.restoreAssessment(c, src)
		want := restoreConflicts{sharedGroup: true, target: true}
		if !ok || len(rows) != 2 || rows[42] != want || rows[43] != want || owner.released[43].count != 2 || f.reads != reads || f.checks.reads != probes || f.dir.events != "" || b.dir.events != "" {
			t.Fatal("assessment", rows, ok)
		}
		if history, ok := owner.catalogHistory(c, src); !ok || len(history[43]) != 1 {
			t.Fatal("audit unavailable")
		}
		if !allReleased {
			if _, ok := owner.open(c.pins[1].scope, src[0].backend, src[0].directory, b.dir.pin); ok {
				t.Fatal("admitted conflict")
			}
			if !o.release() {
				t.Fatal("release after assessment")
			}
		}
		if _, ok := owner.open(fixtureScope(f.recoveryFixture), f, f.dir, f.dir.pin); !ok {
			t.Fatal("reactivated release")
		}
	}
}

func TestRestoreAssessmentPreservesReview(t *testing.T) {
	owner, o, f, b, c, src := mixedHistory(t)
	p, ok := o.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("review")
	}
	b.dir.duringRead = func(int) {
		if _, ok := owner.restoreAssessment(c, src); ok || o.release() || owner.acquire(c.pins[1].scope) != nil {
			t.Fatal("reentry")
		}
	}
	rows, ok := owner.restoreAssessment(c, src)
	if !ok || len(rows) != 2 || rows[42] != (restoreConflicts{}) || rows[43] != (restoreConflicts{}) || !o.cancel(p) {
		t.Fatal("clean assessment", rows)
	}
	rows[42] = restoreConflicts{scope: true}
	b.dir.duringRead = nil
	if again, ok := owner.restoreAssessment(c, src); !ok || again[42].scope {
		t.Fatal("borrowed result")
	}
}

func TestRestoreAssessmentRefusal(t *testing.T) {
	for _, mode := range []string{"policy", "late recovery", "late history", "session", "head", "missing", "extra", "busy", "catalog", "bytes"} {
		t.Run(mode, func(t *testing.T) {
			owner, o, f, b, c, src := mixedHistory(t)
			prior, active := owner.released[43], o.historyPin
			extendPeer(t, f, b, &c, func(*savedReview) {})
			pin := c.pinned
			calls := 0
			c.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if calls == 2 {
					switch mode {
					case "late recovery":
						b.policy.revision++
					case "late history":
						f.permit.policy.revision++
					case "session":
						b.session.session++
					case "catalog":
						return false
					case "bytes":
						b.dir.rows[1] = "changed"
					}
				}
				return pin(rev, p)
			}
			switch mode {
			case "policy":
				b.policy.actor++
			case "head":
				c.pins[0].head[0]++
			case "missing":
				src = nil
			case "extra":
				src = append(src, installationSource{42, f, f.dir})
			case "busy":
				o.mu.Lock()
				defer o.mu.Unlock()
			}
			if rows, ok := owner.restoreAssessment(c, src); ok || rows != nil || owner.checking || owner.released[43] != prior || o.historyPin != active || b.dir.opened != b.dir.closed || f.dir.opened != f.dir.closed {
				t.Fatal("partial assessment")
			}
		})
	}
}

func TestRestoreAssessmentReleasedScope(t *testing.T) {
	f, c, src := historyCatalog(t, rotateAccess)
	owner := &operationOwner{requireHistory: true}
	start := owner.start(c, src)
	if start.blocked {
		t.Fatal("start")
	}
	if rows, ok := owner.restoreAssessment(c, nil); !ok || len(rows) != 1 || rows[42] != (restoreConflicts{}) {
		t.Fatal("active set", rows)
	}
	if !start.installations[42].operator.release() {
		t.Fatal("release")
	}

	// An initial installation can take the released service and dedicate
	// a previously shared group. Its journal contains no reviewed groups.
	c, _, _, other := startupCase(f.recoveryFixture)
	scope := &c.pins[1].scope
	scope.service = c.pins[0].scope.service
	scope.intent.group = groupRef{"ARCHIVE", 4000, 1}
	c.pinned = func(_ uint64, p []installationPin) bool { return slices.Equal(c.pins, p) }
	g, _, _ := historyCatalog(t, prepareAccess)
	b := g.historyFixture
	b.session = f.session
	b.policy.actor = f.session.actor
	b.dir = &historyDirectoryFixture{memoryDirectory: other, rows: []string{other.data}}
	b.pinHistory()
	if _, ok := owner.open(*scope, catalogPeer{b}, peerHistoryDirectory{b.dir}, other.pin); !ok {
		t.Fatal("open")
	}
	want := restoreConflicts{scope: true, dedicatedGroup: true}
	rows, ok := owner.restoreAssessment(c, src)
	if !ok || len(rows) != 2 || rows[42] != want || rows[43] != want {
		t.Fatal("released resources", rows)
	}
}

func TestRestoreAssessmentContinuity(t *testing.T) {
	f, c, src := historyCatalog(t, prepareAccess)
	owner := &operationOwner{requireHistory: true}
	start := owner.start(c, src)
	if start.blocked || !start.installations[42].operator.release() {
		t.Fatal("release")
	}
	g, next, sources := historyCatalog(t, rotateAccess)
	// History authority alone must not supply recovery permission.
	policy := g.policy
	g.policy.actor++
	if rows, ok := owner.restoreAssessment(next, sources); ok || rows != nil || owner.released[42].count != 1 {
		t.Fatal("missing authority")
	}
	g.policy = policy
	if rows, ok := owner.restoreAssessment(next, sources); !ok || len(rows) != 1 || owner.released[42].count != 4 {
		t.Fatal("extension")
	}
	if rows, ok := owner.restoreAssessment(c, src); ok || rows != nil {
		t.Fatal("assessment rollback")
	}
	if _, ok := owner.open(c.pins[0].scope, f, f.dir, f.dir.pin); ok {
		t.Fatal("reopen rollback")
	}
	g.policy.actor++
	if _, ok := owner.catalogHistory(next, sources); !ok {
		t.Fatal("audit required recovery authority")
	}
}

// Change recovery policy during the last history authorization, after
// both retained readers have reached exact EOF.
type finalHistoryPeer struct {
	catalogPeer
	eof, decisions int
}

func (b *finalHistoryPeer) historyAuthority(id uint64, head [32]byte) (historyPermit, uint64) {
	p, now := b.catalogPeer.historyAuthority(id, head)
	if b.eof == 2 {
		b.decisions++
		if b.decisions == 2 {
			b.policy.revision++
		}
	}
	return p, now
}

func TestRestoreAssessmentFinalAuthority(t *testing.T) {
	owner, op, f, b, c, src := mixedHistory(t)
	extendPeer(t, f, b, &c, func(*savedReview) {})
	peer := &finalHistoryPeer{catalogPeer: catalogPeer{b}}
	src[0].backend = peer
	b.dir.duringRead = func(i int) {
		if i == len(b.dir.rows) {
			peer.eof++
		}
	}
	active, prior := op.historyPin, owner.released[43]
	rows, ok := owner.restoreAssessment(c, src)
	if peer.decisions < 2 || ok || rows != nil || op.historyPin != active || owner.released[43] != prior || owner.checking {
		t.Fatal("late recovery change", peer.decisions, ok, rows)
	}
}
