// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"io"
	"sync"
)

// One supplied lifetime lease for the private journal directory. The
// adapter owns names, descriptor identity, capacity and custody. It must
// reject lease loss, unknown temporaries and unqualified backing storage.
// The independent pin is not derived from the currently readable file.
type journalDirectory interface {
	fenced(installation uint64, head [32]byte) bool
	openCurrent() (io.ReadCloser, bool)
	createStage() (journalStage, bool)
	syncDirectory() bool
	// Conditionally advance the trusted pin only for the exact installed
	// record under the original lease, retaining required recovery history.
	acknowledge(previous, next [32]byte) bool
}

// A private, exclusive same-directory temporary. Close releases the writer.
// install must check the lease, predecessor and staged identity and bytes
// at replacement. discard must recheck the lease and may clean up only
// this verified uninstalled file. Retain uncertain names for inspection.
type journalStage interface {
	io.WriteCloser
	Sync() error
	install(previous, next [32]byte) bool
	discard()
}

type publicationStore struct {
	mu           sync.Mutex
	dir          journalDirectory
	installation uint64
	head         [32]byte
	failed       bool
}

func newPublicationStore(d journalDirectory, installation uint64, head [32]byte) *publicationStore {
	return &publicationStore{dir: d, installation: installation, head: head}
}

// Open commissioned state only. Missing or unreadable bytes never create
// a new installation. A fresh owner needs an independently trusted head.
func openStoredOperator(b operatorBackend, d journalDirectory, installation uint64, head [32]byte) (*localOperator, bool) {
	return openOperator(b, newPublicationStore(d, installation, head), installation, head)
}

func (s *publicationStore) fenced() bool {
	return s.dir != nil && s.installation != 0 && s.dir.fenced(s.installation, s.head)
}

// Read one byte beyond the limit to distinguish an exact fit from a
// truncated record. Refuse non-progress and delayed close errors.
func (s *publicationStore) current() (string, bool) {
	f, ok := s.dir.openCurrent()
	if !ok || f == nil {
		return "", false
	}
	data, ok := readJournalBytes(f)
	if f.Close() != nil || !ok {
		return "", false
	}
	return data, true
}

func readJournalBytes(r io.Reader) (string, bool) {
	buf := make([]byte, maxJournalBytes+1)
	used := 0
	for used < len(buf) {
		n, err := r.Read(buf[used:])
		if n < 0 || n > len(buf)-used {
			return "", false
		}
		used += n
		if err == io.EOF && used > 0 && used <= maxJournalBytes {
			return string(buf[:used]), true
		}
		if n == 0 || err != nil {
			return "", false
		}
	}
	return "", false
}

func (s *publicationStore) read() (string, bool) {
	if !s.mu.TryLock() {
		return "", false
	}
	defer s.mu.Unlock()
	if s.failed {
		return "", false
	}
	s.failed = true
	if !s.fenced() {
		return "", false
	}
	data, ok := s.current()
	if !ok || !s.fenced() {
		return "", false
	}
	if _, _, ok := decodeJournal(data, s.installation, s.head); !ok {
		return "", false
	}
	s.failed = false
	return data, true
}

func (s *publicationStore) replace(previous [32]byte, next string) bool {
	if !s.mu.TryLock() {
		return false
	}
	defer s.mu.Unlock()
	if s.failed {
		return false
	}
	// Stay retired on every failure, including interruption in an adapter.
	s.failed = true
	if previous != s.head || len(next) > maxJournalBytes || !s.fenced() {
		return false
	}
	prior, ok := s.current()
	if !ok {
		return false
	}
	head := sha256.Sum256([]byte(next))
	if !validPublication(s.installation, previous, head, prior, next) || !s.fenced() {
		return false
	}

	stage, ok := s.dir.createStage()
	if !ok || stage == nil {
		return false
	}
	n, err := stage.Write([]byte(next))
	synced := err == nil && n == len(next) && stage.Sync() == nil
	closed := stage.Close() == nil
	if !s.fenced() {
		return false
	}
	if !closed || !synced {
		stage.discard()
		return false
	}
	current, ok := s.current()
	if !s.fenced() {
		return false
	}
	if !ok || current != prior {
		stage.discard()
		return false
	}
	// From the first installation attempt onward the file may be live.
	// Never unlink, roll back or retry based on a missing acknowledgement.
	if !stage.install(previous, head) || !s.dir.syncDirectory() {
		return false
	}
	installed, ok := s.current()
	if !ok || installed != next || !s.fenced() || !s.dir.acknowledge(previous, head) {
		return false
	}
	s.head = head
	if !s.fenced() {
		return false
	}
	s.failed = false
	return true
}

// Both records must be canonical, and the successor must extend this
// particular predecessor. Valid standalone records are not interchangeable.
func validPublication(installation uint64, previous, head [32]byte, prior, next string) bool {
	a, old, ok := decodeJournal(prior, installation, previous)
	if !ok {
		return false
	}
	b, fresh, ok := decodeJournal(next, installation, head)
	if !ok {
		return false
	}
	if b.Phase == "reserved" {
		return (a.Phase == "initial" || a.Phase == "reserved" || a.Phase == "complete") && b.Operation > a.Operation
	}
	if old != fresh {
		return false
	}
	switch a.Phase {
	case "reserved":
		return b.Phase == "intent"
	case "intent":
		return b.Phase == "complete"
	case "complete", "rotated":
		if a.Result != b.Result {
			return false
		}
		switch b.Phase {
		case "removing", "suspended":
			return sameRotation(a, b)
		case "rotating":
			generation, incarnation := a.Review.CredentialGeneration, a.Review.Incarnation
			if x := a.Rotation; x != nil {
				generation, incarnation = x.Generation, x.Incarnation
			}
			x := b.Rotation
			return x.Prior == a.grantOperation() && x.PriorGeneration == generation && x.PriorIncarnation == incarnation
		}
	case "rotating":
		if b.Phase != "rotated" || a.Result != b.Result {
			return false
		}
		want := *a.Rotation
		want.Incarnation = b.Rotation.Incarnation
		return want == *b.Rotation
	case "removing":
		if b.Phase != "removed" || a.Result != b.Result || !sameRotation(a, b) {
			return false
		}
		want := *a.Removal
		want.Generation, want.Incarnation = b.Removal.Generation, b.Removal.Incarnation
		return want == *b.Removal
	}
	return false
}

func sameRotation(a, b journalRecord) bool {
	if a.Rotation == nil || b.Rotation == nil {
		return a.Rotation == b.Rotation
	}
	return *a.Rotation == *b.Rotation
}
