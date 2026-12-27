// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// The catalog and directories must remain externally fenced throughout.
// Only released installations need sources. Active operators supply their
// own providers and cannot be replaced by a caller.
func (o *operationOwner) catalogHistory(c startupCatalog, sources []installationSource) (map[uint64][]historyEntry, bool) {
	if o == nil || !o.requireHistory || !c.complete || c.revision == 0 || c.pinned == nil || len(c.pins) == 0 || len(c.pins) > maxOperators || len(sources) > len(c.pins) {
		return nil, false
	}
	pins := slices.Clone(c.pins)
	byID := make(map[uint64]installationSource, len(sources))
	for _, s := range sources {
		if s.installation == 0 || s.backend == nil || s.directory == nil || byID[s.installation].installation != 0 {
			return nil, false
		}
		byID[s.installation] = s
	}
	active := make([]installationPin, 0, len(pins))
	seen := make(map[uint64]bool, len(pins))
	for _, p := range pins {
		id := p.scope.installation
		if seen[id] || p.head == [32]byte{} {
			return nil, false
		}
		seen[id] = true
		if _, ok := byID[id]; !ok {
			active = append(active, p)
		}
	}
	if len(active)+len(byID) != len(pins) {
		return nil, false
	}
	locked := o.lockActive(active)
	if locked == nil {
		return nil, false
	}
	defer o.unlockActive(locked)

	// checking excludes acquisitions, and lockActive refused any provisional
	// claim. No release can change the checkpoint table until unlockActive.
	if len(o.released) != len(byID) {
		return nil, false
	}
	for _, p := range pins {
		if _, ok := byID[p.scope.installation]; ok && o.released[p.scope.installation].scope != p.scope {
			return nil, false
		}
	}
	var session operatorSession
	next := 0
	for i, p := range pins {
		var current operatorSession
		if s, ok := byID[p.scope.installation]; ok {
			current = s.backend.liveSession()
		} else {
			current = locked[next].guard.liveSession()
			next++
		}
		if i == 0 {
			session = current
		}
		if current != session || !current.administrator || current.actor == 0 || current.session == 0 {
			return nil, false
		}
	}
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return nil, false
	}
	ops := make([]*localOperator, 0, len(pins))
	for _, p := range pins {
		id := p.scope.installation
		s, released := byID[id]
		if !released {
			ops = append(ops, locked[0])
			locked = locked[1:]
			continue
		}
		claim := operationClaim{owner: o, scope: p.scope, prior: o.released[id]}
		op, ok := claim.bind(s.backend, s.directory, p.head)
		if !ok {
			return nil, false
		}
		ops = append(ops, op)
	}
	return o.inspectHistories(c, pins, ops, session)
}

// Stage every extension until both reads and all final checks succeed.
// An inspection never reconciles, publishes a journal or reactivates a claim.
func (o *operationOwner) inspectHistories(c startupCatalog, pins []installationPin, ops []*localOperator, session operatorSession) (map[uint64][]historyEntry, bool) {

	permits := make([]historyPermit, len(ops))
	result := make(map[uint64][]historyEntry, len(ops))
	for i, op := range ops {
		if !op.atPin(pins[i]) {
			return nil, false
		}
		permits[i] = op.historyDecision(session)
		rows, ok := op.checkedHistory(session, permits[i])
		if !ok {
			return nil, false
		}
		id := pins[i].scope.installation
		if prior, released := o.released[id]; released && !prior.accepts(rows) {
			return nil, false
		}
		result[id] = rows
	}
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return nil, false
	}
	for i, op := range ops {
		if _, ok := op.checkedHistory(session, permits[i]); !ok {
			return nil, false
		}
	}
	for i, op := range ops {
		if !op.atPin(pins[i]) || op.historyDecision(session) != permits[i] {
			return nil, false
		}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	for i, op := range ops {
		id := pins[i].scope.installation
		p := permits[i]
		if prior, released := o.released[id]; released {
			prior.count, prior.digest = p.count, p.digest
			prior.last = max(prior.last, op.last)
			o.released[id] = prior
		} else {
			op.historyPin = p
		}
	}
	return result, true
}
