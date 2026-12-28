// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"sync"
)

// The trusted owner commissions one exact assignment and service per
// installation. Changes to generations must not evade resource conflicts.
type operationScope struct {
	installation, service uint64
	intent                permissionIntent
}

func (s operationScope) valid() bool {
	i := s.intent
	return s.installation != 0 && s.service != 0 && i.target.poolGUID != 0 && i.target.filesystemGUID != 0 && i.target.revision != 0 &&
		publicName(i.user.name) && localID(i.user.uid) && i.user.generation != 0 && i.user.sid.domain != [3]uint32{} && i.user.sid.rid != 0 &&
		publicName(i.group.name) && localID(i.group.gid) && i.group.generation != 0
}

func (s operationScope) conflicts(t operationScope) bool {
	a, b := s.intent, t.intent
	return s.installation == t.installation || s.service == t.service ||
		a.target.filesystemGUID == b.target.filesystemGUID ||
		a.user.uid == b.user.uid || a.user.sid == b.user.sid || strings.EqualFold(a.user.name, b.user.name) ||
		a.group.gid == b.group.gid || strings.EqualFold(a.group.name, b.group.name)
}

const maxOperators = 256

// All cooperating operators must share this owner. Startup rebuilds the
// table from supplied records. It cannot fence external writers.

type operationOwner struct {
	requireHistory           bool // Fixed at commissioning, including later opens.
	started, ready, checking bool
	mu                       sync.Mutex
	held                     map[*operationClaim]*localOperator
	released                 map[uint64]releaseCheckpoint
}

// Keep only continuity facts, never a session, policy, or borrowed provider.
// Under the table lock each slot belongs to a claim or to released, never both.
type releaseCheckpoint struct {
	scope               operationScope
	count               int
	digest              [32]byte
	last, lastAccessRun uint64
}

// History entries omit commissioning. A later completion of an existing
// reservation is distinct from starting a new action with a consumed number.
func (p releaseCheckpoint) accepts(rows []historyEntry) bool {
	if p.count == 0 {
		return true
	}
	for _, r := range rows[p.count-1:] {
		switch r.phase {
		case "reserved", "rotating", "removing":
			if r.operation <= p.last {
				return false
			}
		}
	}
	return true
}

type operationClaim struct {
	// Protected by owner.mu. Keep both sets after an ambiguous publication.
	current, proposed reviewedResources
	prior             releaseCheckpoint
	owner             *operationOwner
	scope             operationScope
}

// One critical section admits the whole set. Never call a provider or
// wait for an operator lock under the table lock.
func (o *operationOwner) acquire(s operationScope) *operationClaim {
	if o == nil || !s.valid() {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if !o.ready || o.checking {
		return nil
	}
	return o.reserveLocked(s)
}

func (o *operationOwner) reserveLocked(s operationScope) *operationClaim {
	prior, known := o.released[s.installation]
	if known && prior.scope != s || !known && len(o.held)+len(o.released) >= maxOperators {
		return nil
	}
	for c := range o.held {
		if s.conflicts(c.scope) || c.current.groups.includes(s.intent.group) || c.proposed.groups.includes(s.intent.group) {
			return nil
		}
	}
	if o.held == nil {
		o.held = make(map[*operationClaim]*localOperator)
	}
	c := &operationClaim{owner: o, scope: s, prior: prior}
	delete(o.released, s.installation)
	o.held[c] = nil // Opening. A live pass cannot omit a provisional claim.
	return c
}

func (c *operationClaim) drop() {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	c.dropLocked()
}

func (c *operationClaim) dropLocked() {
	if _, held := c.owner.held[c]; !held {
		return
	}
	if c.prior.count != 0 {
		if c.owner.released == nil {
			c.owner.released = make(map[uint64]releaseCheckpoint)
		}
		c.owner.released[c.scope.installation] = c.prior
	}
	delete(c.owner.held, c)
}

// Reserve before reading commissioned state. An unsuccessful open has no
// effects and relinquishes only its provisional claim. Recovery admission
// after process loss still requires independent fencing and a trusted head.
func (o *operationOwner) open(s operationScope, b operatorBackend, d journalDirectory, head [32]byte) (*localOperator, bool) {
	c := o.acquire(s)
	if c == nil {
		return nil, false
	}
	op, ok := c.open(b, d, head, o.requireHistory)
	if !ok {
		c.drop()
	}
	return op, ok
}

// Bind a private reader without publishing an operator or restoring approval.
func (c *operationClaim) bind(b operatorBackend, d journalDirectory, head [32]byte) (*localOperator, bool) {
	s := c.scope
	op, ok := openOperator(b, newPublicationStore(d, s.installation, head), s.installation, head)
	if !ok {
		return nil, false
	}
	j := op.local.journal
	if j.current.Phase != "initial" && (j.review.plan.intent != s.intent || j.review.plan.scope.epoch.service != s.service) {
		return nil, false
	}
	op.guard.claim = c
	op.historyPin = historyPermit{count: c.prior.count, digest: c.prior.digest}
	return op, true
}

func (c *operationClaim) open(b operatorBackend, d journalDirectory, head [32]byte, verifyHistory bool) (*localOperator, bool) {
	op, ok := c.bind(b, d, head)
	if !ok {
		return nil, false
	}
	if verifyHistory {
		session := op.guard.liveSession()
		permit := op.historyDecision(session)
		verified, ok := op.checkedHistory(session, permit)
		if !ok || !c.prior.accepts(verified.rows) {
			return nil, false
		}
		op.historyPin = permit
	}
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
	resources := resourcesFor(op.local.journal.review.plan.scope)
	if c.conflictLocked(&resources) != "" {
		return nil, false
	}
	c.installLocked(op, resources)
	return op, true
}

// The caller verified the history prefix and admitted all resources.
// Keep consumed numbers even when the latest review was cancelled.
func (c *operationClaim) installLocked(op *localOperator, resources reviewedResources) {
	op.last = max(op.last, c.prior.last)
	op.lastAccessRun = c.prior.lastAccessRun
	c.current = resources
	op.local.claim = c
	c.owner.held[c] = op
}

// Cancellation consumes a preview, not the owner's reservations. Retire
// only at a known journal boundary, while excluding every operator call.
func (o *localOperator) release() bool {
	if !o.mu.TryLock() {
		return false
	}
	defer o.mu.Unlock()
	if !o.releaseEligible() {
		return false
	}
	owner := o.guard.claim.owner
	if owner.requireHistory {
		if !o.admitHistory(o.guard.liveSession()) {
			return false
		}
	} else if !o.local.journal.currentHead() {
		o.requireReopen()
		return false
	}
	owner.mu.Lock()
	defer owner.mu.Unlock()
	o.retireLocked()
	return true
}

func (o *localOperator) releaseEligible() bool {
	c := o.guard.claim
	if c == nil || o.closed || o.pending != nil || o.reopenRequired || o.local.unresolved.operation != 0 {
		return false
	}
	j := o.local.journal
	switch j.current.Phase {
	case "initial", "reserved", "complete", "rotated":
		if o.local.owner == nil {
			return false
		}
	case "removed":
	// Permanent removal is terminal even though mutations are disabled.
	default:
		return false
	}
	return true
}

// Caller holds both operator and owner locks and has verified the head
// and any required history. No callbacks or fallible work remain.
func (o *localOperator) retireLocked() {
	c := o.guard.claim
	if c.owner.requireHistory {
		c.prior = releaseCheckpoint{scope: c.scope, count: o.historyPin.count, digest: o.historyPin.digest, last: o.last, lastAccessRun: o.lastAccessRun}
	}
	o.closed = true
	o.blockChanges()
	c.dropLocked()
}
