// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"errors"
	"io"
	"strings"
	"testing"
)

// Installed bytes and the owner's independently acknowledged head can
// diverge at any publication cut. No host file or lock is used.
type memoryDirectory struct {
	*testJournal
	pin                                        [32]byte
	revoked                                    bool
	fail, events                               string
	opened, closed, discarded, installed, acks int
	during                                     func()
}

func directoryFor(s *testJournal) *memoryDirectory {
	return &memoryDirectory{testJournal: s, pin: s.head()}
}

func (d *memoryDirectory) fenced(installation uint64, head [32]byte) bool {
	return !d.revoked && installation == 42 && d.pin == head
}

type memoryInput struct {
	*strings.Reader
	d *memoryDirectory
}

func (m *memoryInput) Close() error {
	m.d.closed++
	if m.d.fail == "read close" {
		return io.ErrClosedPipe
	}
	return nil
}

func (d *memoryDirectory) openCurrent() (io.ReadCloser, bool) {
	if d.fail == "open" {
		return nil, false
	}
	d.opened++
	data := d.data
	if d.fail == "readback" && d.installed > 0 {
		data += "!"
	}
	return &memoryInput{strings.NewReader(data), d}, true
}

type memoryStage struct {
	d    *memoryDirectory
	data string
}

func (d *memoryDirectory) createStage() (journalStage, bool) {
	d.events += "C"
	if d.fail == "create" {
		return nil, false
	}
	return &memoryStage{d: d}, true
}
func (s *memoryStage) Write(p []byte) (int, error) {
	s.d.events += "W"
	s.data = string(p)
	if s.d.fail == "short" {
		return len(p) - 1, nil
	}
	if s.d.fail == "write" {
		return 0, io.ErrShortWrite
	}
	return len(p), nil
}
func (s *memoryStage) Sync() error {
	s.d.events += "S"
	if s.d.during != nil {
		s.d.during()
	}
	if s.d.fail == "sync" {
		return errors.New("sync")
	}
	return nil
}
func (s *memoryStage) Close() error {
	s.d.events += "X"
	if s.d.fail == "close" {
		return io.ErrClosedPipe
	}
	return nil
}
func (s *memoryStage) discard() {
	s.d.events += "D"
	s.d.discarded++
}
func (s *memoryStage) install(old, next [32]byte) bool {
	d := s.d
	d.events += "I"
	if d.fail == "install" || !d.fenced(42, old) || d.head() != old || sha256.Sum256([]byte(s.data)) != next {
		return false
	}
	d.data = s.data
	d.installed++
	return d.fail != "lost install"
}
func (d *memoryDirectory) syncDirectory() bool {
	d.events += "F"
	return d.fail != "directory"
}
func (d *memoryDirectory) acknowledge(old, next [32]byte) bool {
	d.events += "A"
	if !d.fenced(42, old) || d.head() != next || d.fail == "ack" {
		return false
	}
	d.pin = next
	d.acks++
	return d.fail != "lost ack"
}

func TestPublishedOperatorLifecycle(t *testing.T) {
	for _, tc := range []struct {
		action localAction
		out    operatorOutcome
		count  int
	}{
		{prepareAccess, accessPrepared, 3}, {rotateAccess, accessRotated, 2}, {removeAccess, accessRemoved, 2},
	} {
		_, f, s := recoveryCase(t, tc.action)
		d := directoryFor(f.store)
		o, ok := commissionedOwner(t).open(fixtureScope(f), f, d, d.pin)
		if !ok {
			t.Fatal("open")
		}
		r, ok := o.review(tc.action, 10, s)
		if !ok || o.confirm(r) != tc.out || d.events != strings.Repeat("CWSXIFA", tc.count) || d.acks != tc.count || d.opened != d.closed {
			t.Fatal("publication order", tc.action, d.events)
		}
		restart, ok := commissionedOwner(t).open(fixtureScope(f), f, d, d.pin)
		if !ok || restart.confirm(r) != accessRefused {
			t.Fatal("replay")
		}
		if tc.action == removeAccess {
			continue
		}
		f.extra = true
		report, ok := restart.reconcile()
		if !ok || report.phase != "suspended" || d.acks != tc.count+1 {
			t.Fatal("suspension")
		}
		f.extra = false
		again, ok := commissionedOwner(t).open(fixtureScope(f), f, d, d.pin)
		if !ok {
			t.Fatal("lost hold")
		}
		if _, ok := again.review(prepareAccess, 12, s); ok {
			t.Fatal("overwrote hold")
		}
	}
}

func publicationPair(t *testing.T) (*memoryDirectory, string) {
	t.Helper()
	o, f, s := recoveryCase(t, prepareAccess)
	initial := f.store.data
	if _, ok := o.review(prepareAccess, 10, s); !ok {
		t.Fatal("fixture")
	}
	return directoryFor(&testJournal{data: initial}), f.store.data
}

func TestPublicationCuts(t *testing.T) {
	for _, tc := range []struct {
		fail, events   string
		installed, ack int
	}{
		{"open", "", 0, 0}, {"read close", "", 0, 0}, {"create", "C", 0, 0}, {"short", "CWXD", 0, 0}, {"write", "CWXD", 0, 0},
		{"sync", "CWSXD", 0, 0}, {"close", "CWSXD", 0, 0}, {"install", "CWSXI", 0, 0}, {"lost install", "CWSXI", 1, 0},
		{"directory", "CWSXIF", 1, 0}, {"readback", "CWSXIF", 1, 0}, {"ack", "CWSXIFA", 1, 0}, {"lost ack", "CWSXIFA", 1, 1},
	} {
		t.Run(tc.fail, func(t *testing.T) {
			d, next := publicationPair(t)
			old := d.pin
			store := newPublicationStore(d, 42, old)
			d.fail = tc.fail
			if store.replace(old, next) || d.events != tc.events || d.installed != tc.installed || d.acks != tc.ack || d.opened != d.closed {
				t.Fatal("incorrect cut", d.events)
			}
			d.fail = ""
			if _, ok := store.read(); ok || store.replace(old, next) || d.events != tc.events {
				t.Fatal("failed owner reused")
			}
			fresh := newPublicationStore(d, 42, d.pin)
			data, ok := fresh.read()
			if ok != (tc.installed == tc.ack) || ok && data != d.data {
				t.Fatal("inferred acknowledgement from bytes")
			}
		})
	}
}

func TestPublicationFence(t *testing.T) {
	for _, mode := range []string{"revoked", "predecessor", "owner", "reentrant"} {
		d, next := publicationPair(t)
		store := newPublicationStore(d, 42, d.pin)
		d.during = func() {
			switch mode {
			case "revoked":
				d.revoked = true
			case "predecessor":
				d.data = initialJournal(43)
			case "owner":
				d.pin[0]++
			case "reentrant":
				if _, ok := store.read(); ok || store.replace(d.pin, next) {
					t.Fatal("reentry")
				}
			}
		}
		if store.replace(d.pin, next) != (mode == "reentrant") {
			t.Fatal("incorrect fence", mode)
		}
		if (d.discarded == 1) != (mode == "predecessor") || mode != "reentrant" && d.installed != 0 {
			t.Fatal("stale publication")
		}
	}
}

func TestPublicationIntegrity(t *testing.T) {
	d, next := publicationPair(t)
	for _, data := range []string{"", next + " ", initialJournal(43), strings.Repeat("x", maxJournalBytes+1)} {
		invalid := directoryFor(&testJournal{data: data})
		store := newPublicationStore(invalid, 42, invalid.pin)
		if _, ok := store.read(); ok || invalid.opened != invalid.closed {
			t.Fatal("invalid predecessor")
		}
	}
	record, _, ok := decodeJournal(next, 42, sha256.Sum256([]byte(next)))
	if !ok {
		t.Fatal("fixture")
	}
	for _, phase := range []string{"intent", "complete", "reserved"} {
		r := record
		r.Phase = phase
		if phase == "complete" {
			r.Result = r.Review.Before + 1
		}
		base := d.data
		if phase == "reserved" {
			base = next
		}
		dir := directoryFor(&testJournal{data: base})
		if newPublicationStore(dir, 42, dir.pin).replace(dir.pin, encodeJournal(r)) || dir.events != "" {
			t.Fatal("invalid transition", phase)
		}
	}
	record.Phase = "intent"
	record.Review.Actor++
	d = directoryFor(&testJournal{data: next})
	if newPublicationStore(d, 42, d.pin).replace(d.pin, encodeJournal(record)) || d.events != "" {
		t.Fatal("substituted review")
	}
}

func TestUnacknowledgedIntentStopsEffects(t *testing.T) {
	for _, action := range []localAction{prepareAccess, rotateAccess, removeAccess} {
		_, f, s := recoveryCase(t, action)
		d := directoryFor(f.store)
		o, ok := commissionedOwner(t).open(fixtureScope(f), f, d, d.pin)
		if !ok {
			t.Fatal("open")
		}
		r, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("review")
		}
		d.fail = "directory"
		if o.confirm(r) != accessUncertain || f.retiredCalls != 0 || f.calls != 0 || action == prepareAccess && f.steps != "" {
			t.Fatal("effect after lost intent")
		}
		d.fail = ""
		if _, ok := commissionedOwner(t).open(fixtureScope(f), f, d, d.pin); ok {
			t.Fatal("stale pinned head")
		}
		if _, ok := commissionedOwner(t).open(fixtureScope(f), f, d, d.head()); ok {
			t.Fatal("bypassed independent pin")
		}
	}
}

type stalledInput struct{}

func (stalledInput) Read([]byte) (int, error) { return 0, nil }

func TestJournalReadBoundary(t *testing.T) {
	exact := strings.Repeat("a", maxJournalBytes)
	if data, ok := readJournalBytes(strings.NewReader(exact)); !ok || data != exact {
		t.Fatal("exact size")
	}
	if _, ok := readJournalBytes(stalledInput{}); ok {
		t.Fatal("stalled read")
	}
	if _, ok := readJournalBytes(strings.NewReader(exact + "b")); ok {
		t.Fatal("overflow")
	}
}

func TestPublicationRejectsSubstitutedLifecycle(t *testing.T) {
	for _, action := range []localAction{rotateAccess, removeAccess} {
		o, f, s := recoveryCase(t, action)
		r, ok := o.review(action, 10, s)
		if !ok {
			t.Fatal("preview")
		}
		f.store.fail = f.store.writes + 2
		if o.confirm(r) != accessUncertain {
			t.Fatal("missing unresolved intent")
		}
		d := directoryFor(f.store)
		record, _, ok := decodeJournal(d.data, 42, d.pin)
		if !ok {
			t.Fatal("intent")
		}
		if action == rotateAccess {
			record.Phase = "rotated"
			record.Rotation.Incarnation = 21
			record.Rotation.Generation++
		} else {
			record.Phase = "removed"
			record.Removal.Incarnation = 21
			record.Removal.Generation = 7
			record.Removal.Actor++
		}
		candidate := encodeJournal(record)
		if _, _, ok := decodeJournal(candidate, 42, sha256.Sum256([]byte(candidate))); !ok {
			t.Fatal("fixture must be valid in isolation")
		}
		if newPublicationStore(d, 42, d.pin).replace(d.pin, candidate) || d.events != "" {
			t.Fatal("unrelated completion")
		}
	}
}
