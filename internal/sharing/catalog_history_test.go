// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

type catalogPeer struct{ *historyFixture }

func (b catalogPeer) historyAuthority(id uint64, h [32]byte) (historyPermit, uint64) {
	if id != 43 {
		return historyPermit{}, 0
	}
	return b.historyFixture.historyAuthority(42, h)
}
func (b catalogPeer) recoveryAuthority(id, op uint64) (permissionAuthority, uint64) {
	return secondBackend{b.recoveryFixture}.recoveryAuthority(id, op)
}

type peerHistoryDirectory struct{ *historyDirectoryFixture }

func (d peerHistoryDirectory) fenced(id uint64, h [32]byte) bool {
	return id == 43 && d.memoryDirectory.fenced(42, h)
}

func mixedHistory(t *testing.T) (*operationOwner, *localOperator, *admittedHistory, *historyFixture, startupCatalog, []installationSource) {
	t.Helper()
	f, _, src := historyCatalog(t, rotateAccess)
	c, _, _, other := startupCase(f.recoveryFixture)
	g, _, _ := historyCatalog(t, prepareAccess)
	b := g.historyFixture
	b.session = f.session
	b.policy.actor = f.session.actor
	b.dir = &historyDirectoryFixture{memoryDirectory: other, rows: []string{other.data}}
	b.pinHistory()
	released := []installationSource{{43, catalogPeer{b}, peerHistoryDirectory{b.dir}}}
	owner := &operationOwner{requireHistory: true}
	start := owner.start(c, append(src, released...))
	if start.blocked || !start.installations[43].operator.release() {
		t.Fatal("mixed setup")
	}
	return owner, start.installations[42].operator, f, b, c, released
}

func TestCatalogHistoryLifecycle(t *testing.T) {
	owner, o, f, g, c, src := mixedHistory(t)
	preview, ok := o.review(rotateAccess, 10, f.request.selection)
	if !ok {
		t.Fatal("preview")
	}
	reads := f.checks.reads
	g.dir.duringRead = func(int) {
		if !owner.reconcileAll(c).blocked || o.release() || owner.acquire(c.pins[1].scope) != nil {
			t.Fatal("concurrent change")
		}
		if _, ok := owner.catalogHistory(c, src); ok {
			t.Fatal("nested inspection")
		}
	}
	rows, ok := owner.catalogHistory(c, src)
	if !ok || len(rows) != 2 || len(rows[42]) != 3 || rows[42][2].phase != "complete" || len(rows[43]) != 0 || f.checks.reads != reads || f.dir.events != "" || g.dir.events != "" {
		t.Fatal("incomplete or changed", ok, len(rows), len(rows[42]), len(rows[43]), reads, f.checks.reads, f.dir.events, g.dir.events)
	}
	rows[42][2].actor = 0
	g.dir.duringRead = nil
	again, ok := owner.catalogHistory(c, src)
	if !ok || again[42][2].actor == 0 || !o.cancel(preview) {
		t.Fatal("detachment or lost review")
	}
	if _, ok := owner.open(c.pins[1].scope, src[0].backend, src[0].directory, g.dir.pin); !ok {
		t.Fatal("reactivated released entry")
	}
	if _, ok := owner.catalogHistory(c, nil); !ok {
		t.Fatal("all active")
	}
}

func TestCatalogHistoryRefusal(t *testing.T) {
	for _, mode := range []string{"missing", "duplicate", "scope", "active source", "extra", "omitted", "head", "busy", "session", "early switch", "late policy", "late bytes", "late session", "late pin", "reader", "digest", "incomplete"} {
		t.Run(mode, func(t *testing.T) {
			owner, o, f, g, c, src := mixedHistory(t)
			prior := owner.released[43]
			pin := c.pinned
			calls := 0
			c.pinned = func(rev uint64, p []installationPin) bool {
				calls++
				if calls == 1 && mode == "early switch" {
					f.session.session++
					g.session.session++
				}
				if calls == 2 {
					switch mode {
					case "late policy":
						f.permit.policy.revision++
					case "late bytes":
						f.dir.rows[1] = "changed"
					case "late session":
						g.session.session++
					case "late pin":
						return false
					}
				}
				return pin(rev, p)
			}
			switch mode {
			case "missing":
				src = nil
			case "duplicate":
				src = append(src, src[0])
			case "scope":
				c.pins[1].scope.service++
			case "active source":
				src[0].installation = 42
			case "extra":
				src = append(src, installationSource{44, f, f.dir})
			case "omitted":
				c.pins = c.pins[:1]
				src = nil
				c.pinned = func(uint64, []installationPin) bool { return true }
			case "head":
				c.pins[1].head[0]++
			case "busy":
				o.mu.Lock()
				defer o.mu.Unlock()
			case "session":
				g.session.session++
			case "reader":
				src[0].directory = otherDirectory{g.dir.memoryDirectory}
			case "digest":
				g.permit.digest[0]++
			case "incomplete":
				c.complete = false
			}
			if rows, ok := owner.catalogHistory(c, src); ok || rows != nil || owner.checking || owner.released[43] != prior || f.dir.opened != f.dir.closed || g.dir.opened != g.dir.closed {
				t.Fatal("partial inspection")
			}
		})
	}
}

func TestCatalogHistoryReleasedExtension(t *testing.T) {
	f, c, src := historyCatalog(t, prepareAccess)
	owner := operationOwner{requireHistory: true}
	start := owner.start(c, src)
	if start.blocked || !start.installations[42].operator.release() {
		t.Fatal("release")
	}
	old := owner.released[42]
	g, newCatalog, newSources := historyCatalog(t, rotateAccess)
	stale := newCatalog
	calls := 0
	stale.pinned = func(uint64, []installationPin) bool { calls++; return calls == 1 }
	if rows, ok := owner.catalogHistory(stale, newSources); ok || rows != nil || owner.released[42] != old {
		t.Fatal("partial extension")
	}
	pins := slices.Clone(newCatalog.pins)
	sources := slices.Clone(newSources)
	pin := newCatalog.pinned
	newCatalog.pinned = func(rev uint64, p []installationPin) bool {
		pins[0] = installationPin{}
		sources[0] = installationSource{}
		return pin(rev, p)
	}
	newCatalog.pins = pins
	rows, ok := owner.catalogHistory(newCatalog, sources)
	if !ok || len(rows[42]) != 3 || g.checks.reads != 0 {
		t.Fatal("extension")
	}
	if _, ok := owner.catalogHistory(c, src); ok {
		t.Fatal("audit rollback")
	}
	if _, ok := owner.open(c.pins[0].scope, f, f.dir, f.dir.pin); ok {
		t.Fatal("reopen rollback")
	}
	if _, ok := owner.open(c.pins[0].scope, g, g.dir, g.dir.pin); !ok {
		t.Fatal("current reopen")
	}
}
