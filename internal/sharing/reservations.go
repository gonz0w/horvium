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

// All cooperating operators must share this owner. The bounded table is
// process-local. It cannot fence external writers or reconstruct holds.
type operationOwner struct {
	mu   sync.Mutex
	held map[*operationClaim]struct{}
}

type operationClaim struct {
	owner *operationOwner
	scope operationScope
}

// One critical section admits the whole set. Never call a provider or
// wait for an operator lock under the table lock.
func (o *operationOwner) acquire(s operationScope) *operationClaim {
	if o == nil || !s.valid() {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	const maxOperators = 256
	if len(o.held) >= maxOperators {
		return nil
	}
	for c := range o.held {
		if s.conflicts(c.scope) {
			return nil
		}
	}
	if o.held == nil {
		o.held = make(map[*operationClaim]struct{})
	}
	c := &operationClaim{o, s}
	o.held[c] = struct{}{}
	return c
}

func (c *operationClaim) drop() {
	c.owner.mu.Lock()
	defer c.owner.mu.Unlock()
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
	op, ok := openOperator(b, newPublicationStore(d, s.installation, head), s.installation, head)
	if !ok {
		c.drop()
		return nil, false
	}
	j := op.local.journal
	if j.current.Phase != "initial" && (j.review.plan.intent != s.intent || j.review.plan.scope.epoch.service != s.service) {
		c.drop()
		return nil, false
	}
	op.guard.claim = c
	return op, true
}

// Cancellation consumes a preview, not the owner's reservations. Retire
// only at a known journal boundary, while excluding every operator call.
func (o *localOperator) release() bool {
	if !o.mu.TryLock() {
		return false
	}
	defer o.mu.Unlock()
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
	if !j.currentHead() {
		o.requireReopen()
		return false
	}
	o.closed = true
	o.blockChanges()
	c.drop()
	return true
}
