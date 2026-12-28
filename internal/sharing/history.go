// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"io"
)

// Synthetic inspection limits only. Never truncate history to fit.
const (
	maxHistoryRecords = 256
	maxHistoryBytes   = 8 << 20
)

// The independent owner pins the count and SHA-256 of the ordered,
// fixed-width record hashes, including commissioning and the current head.
type historyPermit struct {
	policy permissionAuthority
	count  int
	digest [32]byte
}

type historyAuthoritySource interface {
	historyAuthority(installation uint64, head [32]byte) (historyPermit, uint64)
}

// A fenced, immutable snapshot. Exact end is (nil, io.EOF).
type retainedDirectory interface {
	openRetained(index int) (io.ReadCloser, error)
}

type historyGenerations struct{ acl, credential, incarnation uint64 }

// A historical publication, never a statement about current access.
// Only completion has an after state. Suspension identifies the recovery
// actor and the affected grant, without attributing another grant action.
type historyEntry struct {
	failure                     suspensionDetail
	phase                       string
	action                      localAction
	operation, actor, revision  uint64
	intent                      permissionIntent
	before, after               historyGenerations
	completed, possibleExposure bool
}

func (r journalRecord) historyEntry(review permissionReview) historyEntry {
	v := r.Review
	e := historyEntry{phase: r.Phase, action: prepareAccess, operation: r.Operation, actor: v.Actor, revision: v.Revision, intent: review.plan.intent,
		before: historyGenerations{v.Before, v.CredentialGeneration, v.Incarnation}}
	if x := r.Rotation; x != nil {
		e.action, e.operation, e.actor, e.revision = rotateAccess, x.Operation, x.Actor, x.Revision
		e.before = historyGenerations{r.Result, x.PriorGeneration, x.PriorIncarnation}
	}
	if m := r.Removal; m != nil {
		e.action, e.operation, e.actor, e.revision = removeAccess, m.Operation, m.Actor, m.Revision
	}
	if r.Removal != nil || r.Suspension != nil {
		e.before.acl = r.Result
		if x := r.Rotation; x != nil {
			e.before.credential, e.before.incarnation = x.Generation, x.Incarnation
		}
	}
	switch r.Phase {
	case "intent", "rotating", "removing":
		e.possibleExposure = true
	case "suspended":
		if r.Suspension.Detail != nil {
			e.failure = *r.Suspension.Detail
		}
		e.action, e.actor, e.revision = 0, r.Suspension.Actor, r.Suspension.Revision
		e.possibleExposure = true
	case "complete":
		e.completed = true
		e.after = historyGenerations{r.Result, v.CredentialGeneration, v.Incarnation}
	case "rotated":
		e.completed = true
		e.after = historyGenerations{r.Result, r.Rotation.Generation, r.Rotation.Incarnation}
	case "removed":
		e.completed = true
		e.after = historyGenerations{r.Removal.Generation, 0, r.Removal.Incarnation}
	}
	return e
}

func (o *localOperator) permissionHistory() ([]historyEntry, bool) {
	if !o.mu.TryLock() {
		return nil, false
	}
	defer o.mu.Unlock()
	if o.closed || o.reopenRequired || o.guard.claim == nil {
		return nil, false
	}
	session := o.guard.liveSession()
	p := o.historyDecision(session)
	verified, ok := o.checkedHistory(session, p)
	return verified.rows, ok
}

func (o *localOperator) historyDecision(session operatorSession) historyPermit {
	source, ok := o.guard.operatorBackend.(historyAuthoritySource)
	if !ok || !session.administrator || session.actor == 0 || session.session == 0 || o.guard.liveSession() != session {
		return historyPermit{}
	}
	j := o.local.journal
	p, now := source.historyAuthority(j.current.Installation, j.head)
	if p.policy.actor != session.actor || o.local.validDecision(p.policy, now) != p.policy || o.guard.liveSession() != session {
		return historyPermit{}
	}
	return p
}

// Capacity is derived from the exact bytes that passed authorization,
// transition checks, prefix verification and end-of-history validation.
type verifiedHistory struct {
	rows     []historyEntry
	capacity historyCapacity
}

func (o *localOperator) checkedHistory(session operatorSession, p historyPermit) (verifiedHistory, bool) {
	j := o.local.journal
	store, ok := j.store.(*publicationStore)
	if !ok || p.count < 1 || p.count > maxHistoryRecords || p.count < o.historyPin.count {
		return verifiedHistory{}, false
	}
	dir, ok := store.dir.(retainedDirectory)
	if !ok || !j.currentHead() {
		return verifiedHistory{}, false
	}
	authorized := func() bool { return o.historyDecision(session) == p }
	verified, ok := readHistory(dir, o.guard.claim.scope, j.head, p, o.historyPin, authorized)
	if !ok || !j.currentHead() || !authorized() {
		return verifiedHistory{}, false
	}
	return verified, true
}

func readHistory(dir retainedDirectory, scope operationScope, head [32]byte, p, prefix historyPermit, authorized func() bool) (verifiedHistory, bool) {
	entries := make([]historyEntry, 0, p.count-1)
	digest := sha256.New()
	var prior journalRecord
	var old permissionReview
	total := 0
	for i := 0; i <= p.count; i++ {
		if !authorized() {
			return verifiedHistory{}, false
		}
		f, err := dir.openRetained(i)
		if err != nil || f == nil || i == p.count {
			if f != nil {
				_ = f.Close()
				return verifiedHistory{}, false
			}
			if i != p.count || err != io.EOF {
				return verifiedHistory{}, false
			}
			break
		}
		// Read at most one byte past the remaining aggregate budget.
		data, ok := readJournalBytes(io.LimitReader(f, int64(maxHistoryBytes-total)+1))
		total += len(data)
		if f.Close() != nil || !ok || total > maxHistoryBytes {
			return verifiedHistory{}, false
		}
		h := sha256.Sum256([]byte(data))
		digest.Write(h[:])
		if i+1 == prefix.count && [32]byte(digest.Sum(nil)) != prefix.digest {
			return verifiedHistory{}, false
		}
		r, review, ok := decodeJournal(data, scope.installation, h)
		if !ok || i == p.count-1 && h != head {
			return verifiedHistory{}, false
		}
		if i == 0 {
			if r.Phase != "initial" {
				return verifiedHistory{}, false
			}
		} else {
			if review.plan.intent != scope.intent || review.plan.scope.epoch.service != scope.service || !validTransition(prior, old, r, review) {
				return verifiedHistory{}, false
			}
			entries = append(entries, r.historyEntry(review))
		}
		prior, old = r, review
	}
	if [32]byte(digest.Sum(nil)) != p.digest {
		return verifiedHistory{}, false
	}
	return verifiedHistory{entries, remainingHistory(p.count, total)}, true
}
