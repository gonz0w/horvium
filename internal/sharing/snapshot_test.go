// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"io"
	"strings"
	"testing"
)

type pairFunc func() publicPair

func (p pairFunc) snapshot() publicPair { return p() }

func inputText(s string) publicInput { return publicInput{strings.NewReader(s), int64(len(s))} }

func (e grantEvidence) records() *publicRecords {
	return e.source.(*publicRecords)
}

func (p *publicRecords) snapshot() publicPair {
	return publicPair{inputText(p.passwd), inputText(p.group), 1, p.complete}
}

type lookupHook struct {
	identityView
	during func()
}

func (h lookupHook) sambaBySID(sid string) (resolvedSamba, bool) {
	result, ok := h.identityView.sambaBySID(sid)
	h.during()
	return result, ok
}

func TestSnapshotDuringLookup(t *testing.T) {
	for name, change := range map[string]func(*publicPair, *credentialLifecycle){
		"changed bytes": func(p *publicPair, _ *credentialLifecycle) {
			p.group = inputText("files:*:2001:\nphotos:*:3002:reader\narchive:*:3001:reader\n")
		},
		"new revision": func(p *publicPair, _ *credentialLifecycle) { p.revision++ },
		"partial pair": func(p *publicPair, _ *credentialLifecycle) { p.complete = false },
		"withdrawal":   func(_ *publicPair, c *credentialLifecycle) { c.begin(7, testTarget(c)) },
		"restart":      func(_ *publicPair, c *credentialLifecycle) { c.incarnation++ },
		"credential":   func(_ *publicPair, c *credentialLifecycle) { c.binding.generation++ },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			p := e.source.snapshot()
			calls := 0
			e.source = pairFunc(func() publicPair { calls++; return p })
			ran := false
			e.effective = lookupHook{e.effective, func() { ran = true; change(&p, e.lifecycle) }}
			if _, ok := reviewGrant(e); ok || !ran || calls > 2 {
				t.Fatal("missed change during identity lookup")
			}
		})
	}
}

type readFunc func([]byte, int64) (int, error)

func (f readFunc) ReadAt(b []byte, off int64) (int, error) { return f(b, off) }

func TestSnapshotInput(t *testing.T) {
	for name, change := range map[string]func(*publicInput){
		"missing reader":         func(in *publicInput) { in.reader = nil },
		"negative size":          func(in *publicInput) { in.size = -1 },
		"empty":                  func(in *publicInput) { in.size = 0 },
		"oversize":               func(in *publicInput) { in.size = maxPublicBytes + 1 },
		"overflow":               func(in *publicInput) { in.size = 1<<63 - 1 },
		"short at line boundary": func(in *publicInput) { in.size += 9 },
		"growth":                 func(in *publicInput) { in.size-- },
		"error with full data": func(in *publicInput) {
			src := in.reader
			in.reader = readFunc(func(b []byte, off int64) (int, error) { n, _ := src.ReadAt(b, off); return n, io.ErrUnexpectedEOF })
		},
		"no EOF": func(in *publicInput) {
			src := in.reader
			in.reader = readFunc(func(b []byte, off int64) (int, error) { n, _ := src.ReadAt(b, off); return n, nil })
		},
		"no progress": func(in *publicInput) { in.reader = readFunc(func([]byte, int64) (int, error) { return 0, nil }) },
	} {
		t.Run(name, func(t *testing.T) {
			for _, passwd := range []bool{true, false} {
				for _, pass := range []int{1, 2} {
					e := multiGroup()
					calls := 0
					source := e.source
					e.source = pairFunc(func() publicPair {
						calls++
						p := source.snapshot()
						if calls == pass {
							if passwd {
								change(&p.passwd)
							} else {
								change(&p.group)
							}
						}
						return p
					})
					if _, ok := reviewGrant(e); ok || calls != pass {
						t.Fatalf("did not stop at pass %d", pass)
					}
				}
			}
		})
	}
}

func TestSnapshotRevision(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	p := e.source.snapshot()
	e.source = pairFunc(func() publicPair { return p })
	if !f.matches(e, rows) {
		t.Fatal("stable recheck failed")
	}
	p.revision++
	if _, ok := reviewGrant(e); !ok || f.matches(e, rows) {
		t.Fatal("missed revision change with identical bytes")
	}
	p.revision = 0
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted unknown revision")
	}
	e.source = nil
	if _, ok := reviewGrant(e); ok {
		t.Fatal("accepted missing source")
	}
}

func TestSnapshotBoundedReads(t *testing.T) {
	e := multiGroup()
	p := e.source.snapshot()
	calls := 0
	for _, in := range []*publicInput{&p.passwd, &p.group} {
		src, size := in.reader, in.size
		in.reader = readFunc(func(buf []byte, off int64) (int, error) {
			if off != 0 || int64(len(buf)) != size+1 {
				t.Fatal("unbounded read")
			}
			calls++
			return src.ReadAt(buf, off)
		})
	}
	e.source = pairFunc(func() publicPair { return p })
	if _, ok := reviewGrant(e); !ok || calls != 4 {
		t.Fatalf("expected four bounded reads, got %d", calls)
	}
}

func TestSnapshotLastReadWithdrawal(t *testing.T) {
	e := multiGroup()
	source := e.source
	calls := 0
	e.source = pairFunc(func() publicPair {
		calls++
		p := source.snapshot()
		if calls == 2 {
			group := p.group.reader
			p.group.reader = readFunc(func(buf []byte, off int64) (int, error) {
				if !e.lifecycle.begin(7, testTarget(e.lifecycle)) {
					t.Fatal("withdrawal refused")
				}
				return group.ReadAt(buf, off)
			})
		}
		return p
	})
	if _, ok := reviewGrant(e); ok || calls != 2 || e.lifecycle.phase != withdrawing {
		t.Fatal("accepted withdrawal racing the last read")
	}
}
