// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "crypto/sha256"

// The owner must supply bounded reads and fenced, durable replacement
// conditional on the current head. Neither this interface nor its digest
// establishes custody, history retention or rollback protection.
type permissionStore interface {
	read() (string, bool)
	replace(previous [32]byte, next string) bool
}

// Explicit commissioning only. A failed read must never initialize a store.
func initialJournal(installation uint64) string {
	if installation == 0 {
		return ""
	}
	return encodeJournal(journalRecord{Version: 1, Installation: installation, Phase: "initial"})
}

type permissionJournal struct {
	permissionProvider
	afterPublish func() bool // Scoped to a serialized operator action.
	store        permissionStore
	head         [32]byte
	current      journalRecord
	review       permissionReview
}

// expected must come from an independent trusted owner. Restart never
// recovers an approval, even if a reservation is the latest record.
func openPermissions(provider permissionProvider, store permissionStore, installation uint64, expected [32]byte) (*permissionWorkflow, bool) {
	if provider == nil || store == nil {
		return nil, false
	}
	data, ok := store.read()
	if !ok {
		return nil, false
	}
	current, r, ok := decodeJournal(data, installation, expected)
	if !ok {
		return nil, false
	}
	j := &permissionJournal{permissionProvider: provider, store: store, head: expected, current: current, review: r}
	w := &permissionWorkflow{owner: j, journal: j, last: current.grantOperation()}
	// A permanent withdrawal has no retry or regrant path. Reopening
	// exposes historical status only, even if the old backend is still active.
	if current.Removal != nil {
		w.owner = nil
		w.last = current.Removal.Operation
	} else if current.Phase == "rotating" || current.Phase == "suspended" {
		w.owner = nil
	} else if current.Phase == "intent" {
		w.unresolved = r
	}
	return w, true
}

// Round-trip before publication. Refuse any review that cannot be restored
// exactly, including changes to the fixed policy omitted from the wire format.
func (j *permissionJournal) publish(r permissionReview, phase string, result uint64) bool {
	v := saveReview(r)
	next := journalRecord{Version: 1, Installation: j.current.Installation, Operation: r.operation, Phase: phase, Review: &v, Result: result}
	return j.replaceRecord(next, r)
}

func (j *permissionJournal) replaceRecord(next journalRecord, r permissionReview) bool {
	data := encodeJournal(next)
	head := sha256.Sum256([]byte(data))
	record, review, ok := decodeJournal(data, next.Installation, head)
	if !ok || review != r || !j.store.replace(j.head, data) {
		return false
	}
	j.current, j.review, j.head = record, review, head
	return j.afterPublish == nil || j.afterPublish()
}

func (j *permissionJournal) reserve(r permissionReview) bool {
	switch j.current.Phase {
	case "initial", "reserved", "complete":
		return r.operation > j.current.Operation && j.publish(r, "reserved", 0)
	default:
		return false
	}
}

func (j *permissionJournal) record(r permissionReview) bool {
	return j.current.Phase == "reserved" && j.review == r && j.publish(r, "intent", 0)
}

func (j *permissionJournal) finish(r permissionReview, generation uint64) bool {
	return j.current.Phase == "intent" && j.review == r && j.publish(r, "complete", generation)
}

// Report only the pinned operation's recorded outcome after a lost reply.
// This is historical status, never proof that access is still in effect.
func readCompletion(store permissionStore, installation uint64, expected [32]byte, operation uint64) (permissionOutcome, uint64) {
	if store == nil {
		return permissionUncertain, 0
	}
	data, ok := store.read()
	if !ok {
		return permissionUncertain, 0
	}
	record, r, ok := decodeJournal(data, installation, expected)
	if !ok || record.Phase != "complete" || record.Operation != operation {
		return permissionUncertain, 0
	}
	if r.plan.changes() {
		return permissionPrepared, record.Result
	}
	return permissionUnchanged, record.Result
}
