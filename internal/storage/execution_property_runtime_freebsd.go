// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"bytes"
	"context"
	"math"
	"time"
)

// Capture only namespace changes acknowledged inside the real directory sync.
// A later mutation cannot be absorbed as the expected next original snapshot.
func (n *executionStartupNative) captureRuntimePublication(domain int, tx ownershipPublication) ownershipPublication {
	syncDirectory := tx.syncDirectory
	tx.syncDirectory = func() error {
		if e := syncDirectory(); e != nil {
			return e
		}
		states := []*StateDirectory{n.pair.native.journal.lease, n.pair.native.ledger}
		current, e := readExecutionStartupObjectsLocked(states[domain])
		if e != nil {
			return e
		}
		old := n.objects[domain]
		if executionStatIdentity(current.directory) != executionStatIdentity(old.directory) || current.directory.Dev != old.directory.Dev || current.directory.Mode != old.directory.Mode || current.directory.Uid != old.directory.Uid || current.directory.Gid != old.directory.Gid || current.directory.Nlink != old.directory.Nlink || current.directory.Flags != old.directory.Flags || !sameOwnershipMetadata(current.lock, old.lock) || current.backing != old.backing {
			return ErrDrift
		}
		n.objects[domain] = current
		return nil
	}
	return tx
}

func (n *executionStartupNative) snapshotRuntimeAcknowledgement() {
	j := n.pair.native.journal
	n.snapshot = executionJournalSnapshot{present: true, record: j.ack, data: bytes.Clone(j.ackBytes), metadata: j.ackMetadata}
}

func (n *executionStartupNative) publishPropertyRuntime(ctx context.Context, claim *PropertyStateClaim, next PropertyJob) (PropertyJob, bool, error) {
	zero := func(e error) (PropertyJob, bool, error) { return PropertyJob{}, false, e }
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	data, e := EncodePropertyJob(next)
	if e != nil {
		return zero(e)
	}
	owned, e := DecodePropertyJob(data)
	if e != nil {
		return zero(e)
	}
	p := n.pair
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.blocked || p.native == nil {
		return zero(ErrDenied)
	}
	j, l := p.native.journal, p.native.ledger
	j.lease.mu.Lock()
	defer j.lease.mu.Unlock()
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, _, _, e = n.inspectScopeLocked(ctx, &runtimeInspection{}); e != nil {
		return zero(e)
	}
	expected := uint64(len(owned.job.History) - 1)
	if claim == nil && expected != 0 || claim != nil && (claim.state != l || claim.identity == nil) {
		return zero(ErrDenied)
	}
	var ack PropertyJob
	var duplicate bool
	if claim == nil {
		// A matching retry returns retained current metadata only. It must be
		// resolved before expected=0 planning, which necessarily rejects an
		// existing destination. Never publish or populate another receipt here.
		view, _, e := l.inspectJobReservationsLocked(defaultStateCatalogLimits, nil, "")
		if e != nil {
			return zero(e)
		}
		ack, duplicate, e = view.CheckPropertySubmission(owned)
		if e != nil {
			return zero(e)
		}
		if _, _, _, e = n.inspectScopeLocked(ctx, &runtimeInspection{}); e != nil {
			return zero(e)
		}
		if duplicate {
			return ack, true, nil
		}
	}
	// A duplicate above receives metadata only. No second admission, even
	// for another pool, can replace the original job or consume its claim.
	if _, reviewed := n.policyDigests[owned.job.Intent.PoolGUID]; !reviewed {
		return zero(ErrDenied)
	}
	if claim == nil && n.runtimeJob != "" || claim != nil && n.runtimeJob != owned.job.ID {
		return zero(ErrDenied)
	}
	r := executionPublicationRecord{name: "job-" + owned.job.ID + ".json", prefix: ".job-", data: data, expected: expected, job: &owned, observe: n.inspectRuntimeObjectsLocked}
	r.publish = func(wrap func(ownershipPublication) ownershipPublication) error {
		var e error
		if claim == nil {
			ack, duplicate, e = l.publishPropertySubmissionLocked(owned, data, defaultStateCatalogLimits, wrap)
		} else {
			ack, e = claim.publishClaimPropertyJobLocked(owned, data, defaultStateCatalogLimits, wrap, len(owned.job.History) == 2)
		}
		return e
	}
	e = p.publishJournaledRecordLocked(ctx, r, n.read, func(stage string, tx ownershipPublication) ownershipPublication {
		domain := 0
		if stage == "ledger" {
			domain = 1
		}
		return n.wrapRuntimePublication(stage, domain, tx)
	})
	if e != nil {
		return zero(e)
	}
	n.runtimeJob = owned.job.ID
	n.snapshotRuntimeAcknowledgement()
	if _, _, _, e = n.inspectScopeLocked(ctx, &runtimeInspection{}); e != nil {
		return zero(e)
	}
	return ack, duplicate, nil
}

func (n *executionStartupNative) transitionPropertyNative(ctx context.Context, job PropertyJob, supervisor string, complete bool) error {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	if !validJournalIdentity(supervisor) {
		return ErrDenied
	}
	encoded, e := EncodePropertyIntent(job.intent)
	if e != nil {
		return e
	}
	p := n.pair
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.blocked || p.native == nil {
		return ErrDenied
	}
	j, l := p.native.journal, p.native.ledger
	j.lease.mu.Lock()
	defer j.lease.mu.Unlock()
	l.mu.Lock()
	defer l.mu.Unlock()
	success := false
	defer func() {
		if !success {
			p.blocked = true
			j.retireLocked()
			l.publicationBlocked = true
		}
	}()
	if _, _, _, e = n.inspectScopeLocked(ctx, &runtimeInspection{}); e != nil {
		return e
	}
	if n.runtimeJob == "" || n.runtimeJob != job.job.ID {
		return ErrDenied
	}
	current, e := l.readPropertyJobLocked(job.job.ID)
	if e != nil {
		return e
	}
	actual, e := EncodePropertyJob(current)
	if e != nil {
		return e
	}
	expected, e := EncodePropertyJob(job)
	if e != nil || !bytes.Equal(actual, expected) {
		return ErrDrift
	}
	native := executionJournalNative{Pending: true, Job: job.job.ID, Submission: job.job.Intent.SubmissionID, PoolGUID: job.job.Intent.PoolGUID, FilesystemGUID: job.job.Intent.Change.FilesystemGUID, Intent: executionRecordDigest(encoded), Owner: j.ack.Owner.ID, Boot: j.ack.Owner.Boot, Supervisor: supervisor}
	next := j.ack
	next.Generation++
	if complete {
		if j.ack.Native != native || job.job.History[len(job.job.History)-1].State != JobSucceeded {
			return ErrDenied
		}
		next.Native = executionJournalNative{}
	} else {
		if j.ack.Native.Pending || len(job.job.History) != 1 {
			return ErrDenied
		}
		if j.ack.Generation > math.MaxUint64-8 {
			return ErrLimit
		}
		next.Native = native
	}
	stage := "native-pending"
	if complete {
		stage = "native-clear"
	}
	if e = j.publishSuccessorLocked(next, func(tx ownershipPublication) ownershipPublication { return n.wrapRuntimePublication(stage, 0, tx) }); e != nil {
		return e
	}
	n.snapshotRuntimeAcknowledgement()
	if _, _, _, e = n.inspectScopeLocked(ctx, &runtimeInspection{}); e != nil {
		return e
	}
	success = true
	return nil
}

// Private native fault seam; production has no wrapper or retry.
func (n *executionStartupNative) wrapRuntimePublication(stage string, domain int, tx ownershipPublication) ownershipPublication {
	tx = n.captureRuntimePublication(domain, tx)
	if n.runtimeWrap != nil {
		return n.runtimeWrap(stage, tx)
	}
	return tx
}

// Caller holds original pair/journal/ledger locks. Compare FULL retained mutable
// metadata at every interpublication boundary, before the next sync is allowed
// to capture its own legitimate change. This does not accept pending journal
// bytes as a new activation snapshot or recursively acquire any original lock.
func (n *executionStartupNative) inspectRuntimeObjectsLocked() error {
	for i, state := range []*StateDirectory{n.pair.native.journal.lease, n.pair.native.ledger} {
		current, e := readExecutionStartupObjectsLocked(state)
		if e != nil {
			return e
		}
		if !sameExecutionStartupObjects(current, n.objects[i]) {
			return ErrDrift
		}
	}
	return nil
}

func (n *executionStartupNative) checkRuntime(ctx context.Context, selected string) error {
	_, _, _, e := n.inspectScope(ctx, &runtimeInspection{selected: selected})
	return e
}

// Caller holds pair, journal and ledger. No observation survives across
// callbacks. Bracket the policy walk itself with the original paired reads,
// rather than completing two whole paired observations around that walk.
func (n *executionStartupNative) observeRuntimeLocked(ctx context.Context, before executionJournal, scope runtimeInspection) (ExecutionDomainsObservation, error) {
	p := n.pair
	if !n.reviewed || !n.activated || n.finished || !p.bound || n.system == nil || n.policy == nil || len(n.policyDigests) == 0 {
		return ExecutionDomainsObservation{}, ErrDenied
	}
	system := n.system
	selected := ""
	if scope.singlePolicy(n.policyDigests) {
		// Binding checks still require a fresh, internally double-sampled
		// system census for both domains. No systemObserved proof escapes.
		system = nil
		selected = scope.selected
	}
	return p.observeWindowLocked(ctx, before.Binding.Installation, n.read, system, func(current executionJournal, binding executionJournalBinding, census string, check func(PoolSystemUse) error) error {
		if e := checkRuntimeWindow(p.binding, before, current, binding, census); e != nil {
			return e
		}
		if selected != "" {
			use, e := n.system(ctx)
			if e != nil {
				return e
			}
			if e = check(use); e != nil {
				return e
			}
		}
		return n.inspectPoliciesLocked(ctx, binding, census, selected, check)
	})
}
