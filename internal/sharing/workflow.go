// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "sync"

type permissionAuthority struct {
	actor, revision, expires uint64
}

type permissionReview struct {
	operation uint64
	auth      permissionAuthority
	plan      permissionPlan
}

// Portable contract only. The trusted owner must hold all reservations,
// supply fresh observations, and reject duplicate or unresolved operations
// in its independent journal. A false acknowledgement is ambiguous.
// change must conditionally update only the group rights while authority,
// the held root and the reviewed preconditions still match.
type permissionProvider interface {
	authority(permissionIntent) (permissionAuthority, uint64)
	observe(permissionIntent) grantEvidence
	change(permissionReview) bool
}

type permissionOwner interface {
	permissionProvider
	reserve(permissionReview) bool
	record(permissionReview) bool
	finish(permissionReview, uint64) bool
}

type permissionOutcome uint8

const (
	permissionRefused permissionOutcome = iota
	permissionPrepared
	permissionUnchanged
	permissionUncertain
)

// One instance per serialized owner. Restore any outstanding trusted
// record and operation high-water mark before accepting new requests.
// This in-memory coordinator provides no persistence or host access.
type permissionWorkflow struct {
	claim               *operationClaim
	mu                  sync.Mutex
	owner               permissionOwner
	journal             *permissionJournal // Retain inspection access when mutation is disabled.
	last, clock         uint64
	pending, unresolved permissionReview
}

// The owner supplies a monotonic clock and a bounded approval window for
// this actor and intent. A missing or expired decision never authorizes work.
func (w *permissionWorkflow) authority(i permissionIntent) (permissionAuthority, bool) {
	a, now := w.owner.authority(i)
	if now == 0 || now < w.clock {
		return permissionAuthority{}, false
	}
	w.clock = now
	return a, a.actor != 0 && a.revision != 0 && now < a.expires
}

func (w *permissionWorkflow) authorized(r permissionReview) bool {
	a, ok := w.authority(r.plan.intent)
	return ok && a == r.auth
}

// A newer request replaces the single outstanding preview. Operation numbers
// come from the owner, which must preserve the high-water mark across restarts.
func (w *permissionWorkflow) preview(operation uint64, i permissionIntent) (permissionReview, bool) {
	return w.previewWith(operation, func() (permissionIntent, bool) { return i, true })
}

// Resolve a named selection only after acquiring the same owner as apply.
func (w *permissionWorkflow) previewWith(operation uint64, resolve func() (permissionIntent, bool)) (permissionReview, bool) {
	if !w.mu.TryLock() {
		return permissionReview{}, false
	}
	defer w.mu.Unlock()
	if w.owner == nil || w.unresolved.operation != 0 || operation <= w.last {
		return permissionReview{}, false
	}
	i, ok := resolve()
	if !ok {
		return permissionReview{}, false
	}
	a, ok := w.authority(i)
	if !ok {
		return permissionReview{}, false
	}
	plan, ok := planPermissions(i, w.owner.observe(i))
	r := permissionReview{operation, a, plan}
	if !ok || !w.authorized(r) {
		return permissionReview{}, false
	}
	if w.claim != nil && !w.claim.stageResources(resourcesFor(plan.scope)) {
		return permissionReview{}, false
	}
	// A lost reservation acknowledgement invalidates even the old preview.
	w.pending = permissionReview{}
	if !w.owner.reserve(r) {
		w.owner = nil // Require reopening from a trusted current head.
		return permissionReview{}, false
	}
	if w.claim != nil {
		w.claim.commitResources()
	}
	w.last = operation
	if !w.authorized(r) {
		return permissionReview{}, false
	}
	w.pending = r
	return r, true
}

func (w *permissionWorkflow) fresh(r permissionReview) bool {
	return w.authorized(r) && r.plan.current(w.owner.observe(r.plan.intent)) && w.authorized(r)
}

func (w *permissionWorkflow) apply(r permissionReview) permissionOutcome {
	if !w.mu.TryLock() {
		return permissionRefused
	}
	defer w.mu.Unlock()
	if w.owner == nil || r.operation == 0 || w.unresolved.operation != 0 || r != w.pending {
		return permissionRefused
	}
	w.pending = permissionReview{}
	if !w.fresh(r) {
		return permissionRefused
	}

	// Even a lost intent acknowledgement can leave an outstanding record.
	// Retain it through every failure or interruption until completion.
	w.unresolved = r
	if !w.owner.record(r) || !w.fresh(r) {
		return permissionUncertain
	}
	outcome := permissionUnchanged
	if r.plan.changes() {
		if !w.owner.change(r) {
			return permissionUncertain
		}
		outcome = permissionPrepared
	}
	actual := w.owner.observe(r.plan.intent)
	if !r.plan.confirmed(actual) || !w.authorized(r) || !w.owner.finish(r, actual.binding.acl.generation) {
		return permissionUncertain
	}
	w.unresolved = permissionReview{}
	return outcome
}

type permissionFinding uint8

const (
	permissionUnknown permissionFinding = iota
	permissionPrior
	permissionDesired
)

// Inspect an outstanding operation without authorizing retry or attributing
// the observed state to this operation. For a no-op both profiles are desired.
func (w *permissionWorkflow) inspect(operation uint64) permissionFinding {
	if !w.mu.TryLock() {
		return permissionUnknown
	}
	defer w.mu.Unlock()
	if w.owner == nil || operation == 0 || operation != w.unresolved.operation {
		return permissionUnknown
	}
	p := w.unresolved.plan
	e := w.owner.observe(p.intent)
	switch {
	case e.binding.acl == p.before && p.changes() && p.current(e):
		return permissionPrior
	case p.confirmed(e):
		return permissionDesired
	default:
		return permissionUnknown
	}
}
