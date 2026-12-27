// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"strings"
	"testing"
)

type testJournal struct {
	data         string
	writes, fail int
	lost         bool
}

func (s *testJournal) head() [32]byte       { return sha256.Sum256([]byte(s.data)) }
func (s *testJournal) read() (string, bool) { return s.data, true }
func (s *testJournal) replace(old [32]byte, next string) bool {
	if s.head() != old {
		return false
	}
	s.writes++
	if s.writes != s.fail || s.lost {
		s.data = next
	}
	return s.writes != s.fail
}

func TestPermissionJournalRestart(t *testing.T) {
	_, f, i := workflowFixture()
	f.history.records[0].refs.files = references{singleGeneration, f.binding.user.generation}
	s := &testJournal{data: initialJournal(42)}
	w, ok := openPermissions(journalProvider{f, s}, s, 42, s.head())
	if !ok {
		t.Fatal("cannot open commissioned journal")
	}
	r, ok := w.preview(4, i)
	if !ok || s.writes != 1 {
		t.Fatal("preview operation not reserved")
	}
	restarted, ok := openPermissions(journalProvider{f, s}, s, 42, s.head())
	if !ok || restarted.apply(r) != permissionRefused {
		t.Fatal("approval survived restart")
	}
	if _, ok := restarted.preview(4, i); ok {
		t.Fatal("reused operation")
	}
	next, ok := restarted.preview(5, i)
	if !ok || restarted.apply(next) != permissionPrepared || s.writes != 4 {
		t.Fatal("missing intent or completion")
	}
	again, ok := openPermissions(journalProvider{f, s}, s, 42, s.head())
	if !ok || again.last != 5 || again.apply(next) != permissionRefused {
		t.Fatal("lost completed operation")
	}
	noop, ok := again.preview(6, i)
	if !ok || again.apply(noop) != permissionUnchanged {
		t.Fatal("missing unchanged result")
	}
	if status, gen := readCompletion(s, 42, s.head(), 6); status != permissionUnchanged || gen != noop.plan.before.generation {
		t.Fatal("lost no-op result")
	}
	if status, _ := readCompletion(s, 42, s.head(), 5); status != permissionUncertain {
		t.Fatal("misattributed completion")
	}
}

// Refuse the simulated effect unless the exact intent is already readable.
type journalProvider struct {
	*permissionFixture
	store *testJournal
}

func (p journalProvider) change(r permissionReview) bool {
	record, intent, ok := decodeJournal(p.store.data, 42, p.store.head())
	if !ok || record.Phase != "intent" || intent != r {
		return false
	}
	p.intent = intent
	return p.permissionFixture.change(r)
}

func TestJournalPublicationCuts(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fail    int
		lost    bool
		phase   string
		finding permissionFinding
	}{
		{"reservation refused", 1, false, "initial", permissionUnknown},
		{"reservation lost", 1, true, "reserved", permissionUnknown},
		{"intent refused", 2, false, "reserved", permissionUnknown},
		{"intent lost", 2, true, "intent", permissionPrior},
		{"completion refused", 3, false, "intent", permissionDesired},
		{"completion lost", 3, true, "complete", permissionUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, f, i := workflowFixture()
			s := &testJournal{data: initialJournal(42), fail: tc.fail, lost: tc.lost}
			p := journalProvider{f, s}
			w, ok := openPermissions(p, s, 42, s.head())
			if !ok {
				t.Fatal("commission")
			}
			r, ok := w.preview(7, i)
			if tc.fail == 1 {
				if ok {
					t.Fatal("unacknowledged preview")
				}
			} else if !ok || w.apply(r) != permissionUncertain {
				t.Fatal("unexpected success")
			}
			if _, ok := w.preview(8, i); ok || s.writes != tc.fail {
				t.Fatal("ambiguous publication did not block")
			}
			wantWrites := 0
			if tc.fail == 3 {
				wantWrites = 1
			}
			if strings.Count(f.steps, "W") != wantWrites {
				t.Fatal("wrong number of effects")
			}
			restart, ok := openPermissions(p, s, 42, s.head())
			if !ok || restart.apply(r) != permissionRefused || restart.inspect(7) != tc.finding {
				t.Fatal("incorrect restart disposition")
			}
			if tc.phase == "intent" {
				if restart.unresolved != r {
					t.Fatal("lost original review")
				}
				f.history.revision++
				if restart.inspect(7) != permissionUnknown {
					t.Fatal("accepted history drift")
				}
				if _, ok := restart.preview(8, i); ok {
					t.Fatal("overwrote unresolved intent")
				}
			}
			record, _, ok := decodeJournal(s.data, 42, s.head())
			if !ok || record.Phase != tc.phase || record.Operation != restart.last || s.writes != tc.fail {
				t.Fatal("unexpected journal transition")
			}
			status, gen := readCompletion(s, 42, s.head(), 7)
			if tc.phase != "complete" && (status != permissionUncertain || gen != 0) {
				t.Fatal("unverified completion")
			}
			if tc.phase == "complete" && (record.Result != f.binding.acl.generation || status != permissionPrepared || gen != record.Result) {
				t.Fatal("lost terminal generation")
			}
		})
	}
}

func TestJournalStaleOwner(t *testing.T) {
	_, f, i := workflowFixture()
	s := &testJournal{data: initialJournal(42)}
	p := journalProvider{f, s}
	first, ok := openPermissions(p, s, 42, s.head())
	if !ok {
		t.Fatal("first owner")
	}
	r, ok := first.preview(1, i)
	if !ok {
		t.Fatal("first reservation")
	}
	old := s.head()
	second, ok := openPermissions(p, s, 42, old)
	if !ok {
		t.Fatal("second owner")
	}
	if _, ok := second.preview(2, i); !ok {
		t.Fatal("second reservation")
	}
	if _, ok := openPermissions(p, s, 42, old); ok {
		t.Fatal("stale pin")
	}
	if first.apply(r) != permissionUncertain || strings.Contains(f.steps, "W") || s.writes != 2 {
		t.Fatal("stale intent replaced newer reservation")
	}
}

func TestJournalRefusesCorruption(t *testing.T) {
	w, f, i := workflowFixture()
	r, ok := w.preview(1, i)
	if !ok {
		t.Fatal("preview")
	}
	v := saveReview(r)
	record := journalRecord{Version: 1, Installation: 42, Operation: 1, Phase: "intent", Review: &v}
	valid := encodeJournal(record)
	reject := func(data string) {
		t.Helper()
		s := &testJournal{data: data}
		if _, ok := openPermissions(f, s, 42, s.head()); ok || s.writes != 0 {
			t.Fatal("opened or reset invalid journal")
		}
	}
	for _, data := range []string{"", initialJournal(43), valid[:len(valid)-1], valid + " ", strings.Repeat(" ", maxJournalBytes+1),
		strings.Replace(valid, "reader", "renamed", 1),
		strings.Replace(valid, `"Actor":3`, `"Actor":3,"Actor":3`, 1),
		strings.Replace(valid, `"Actor":3`, `"Unknown":0,"Actor":3`, 1)} {
		reject(data)
	}
	for name, change := range map[string]func(*journalRecord){
		"future":           func(j *journalRecord) { j.Version++ },
		"unknown phase":    func(j *journalRecord) { j.Phase = "other" },
		"missing review":   func(j *journalRecord) { j.Review = nil },
		"zero operation":   func(j *journalRecord) { j.Operation = 0 },
		"zero actor":       func(j *journalRecord) { j.Review.Actor = 0 },
		"duplicate group":  func(j *journalRecord) { j.Review.Groups[1] = j.Review.Groups[0] },
		"missing primary":  func(j *journalRecord) { j.Review.Primary++ },
		"history overflow": func(j *journalRecord) { j.Review.References[maxGroups] = 1 },
		"unsafe path":      func(j *journalRecord) { j.Review.Path = "/../other" },
		"invalid profile":  func(j *journalRecord) { j.Review.Mode = "" },
		"premature result": func(j *journalRecord) { j.Result = 7 },
		"stale completion": func(j *journalRecord) { j.Phase = "complete"; j.Result = j.Review.Before },
		"changed noop":     func(j *journalRecord) { j.Phase = "complete"; j.Review.Change = false; j.Result = j.Review.Before + 1 },
	} {
		t.Run(name, func(t *testing.T) {
			copy := record
			current := saveReview(r)
			copy.Review = &current
			change(&copy)
			reject(encodeJournal(copy))
		})
	}
}
