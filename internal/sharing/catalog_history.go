// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Projections share one fenced inspection. History and capacity alone
// remain independent of the recovery authority needed for restore checks.
type catalogInspection struct {
	audit     bool
	reports   map[uint64]recoveryReport
	history   map[uint64][]historyEntry
	capacity  map[uint64]historyCapacity
	conflicts map[uint64]restoreConflicts
	readiness map[uint64]readinessReport
	preflight map[uint64]preflightRow
}

// The catalog and directories must remain externally fenced throughout.
// Only released installations need sources. Active operators supply their
// own providers and cannot be replaced by a caller.
func (o *operationOwner) catalogHistory(c startupCatalog, sources []installationSource) (map[uint64][]historyEntry, bool) {
	view := catalogInspection{history: make(map[uint64][]historyEntry)}
	if !o.inspectCatalog(c, sources, view) {
		return nil, false
	}
	return view.history, true
}

func (o *operationOwner) inspectCatalog(c startupCatalog, sources []installationSource, view catalogInspection) bool {
	return o.verifyCatalog(c, sources, catalogPass{catalogInspection: view})
}

type catalogPass struct {
	catalogInspection
	release  map[*localOperator]bool
	selected map[uint64]bool           // Restrict reopening to releases with checked bindings.
	reopened map[uint64]*localOperator // Only set by explicit batch reopening.
}

func (o *operationOwner) verifyCatalog(c startupCatalog, sources []installationSource, view catalogPass) bool {
	if o == nil || !o.requireHistory || !c.complete || c.revision == 0 || c.pinned == nil || len(c.pins) == 0 || len(c.pins) > maxOperators || len(sources) > len(c.pins) {
		return false
	}
	pins := slices.Clone(c.pins)
	byID := make(map[uint64]installationSource, len(sources))
	for _, s := range sources {
		if s.installation == 0 || s.backend == nil || s.directory == nil || byID[s.installation].installation != 0 {
			return false
		}
		byID[s.installation] = s
	}
	for id := range view.selected {
		if _, ok := byID[id]; !ok {
			return false
		}
	}
	active := make([]installationPin, 0, len(pins))
	seen := make(map[uint64]bool, len(pins))
	for _, p := range pins {
		id := p.scope.installation
		if seen[id] || p.head == [32]byte{} {
			return false
		}
		seen[id] = true
		if _, ok := byID[id]; !ok {
			active = append(active, p)
		}
	}
	if len(active)+len(byID) != len(pins) {
		return false
	}
	locked := o.lockActive(active)
	if locked == nil {
		return false
	}
	defer o.unlockActive(locked)
	if view.release != nil {
		o.mu.Lock()
		ok := o.canReleaseLocked(locked, view.release)
		o.mu.Unlock()
		if !ok {
			return false
		}
	}

	// checking excludes acquisitions, and lockActive refused any provisional
	// claim. No release can change the checkpoint table until unlockActive.
	if len(o.released) != len(byID) {
		return false
	}
	for _, p := range pins {
		if _, ok := byID[p.scope.installation]; ok && o.released[p.scope.installation].scope != p.scope {
			return false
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
			return false
		}
	}
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return false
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
			return false
		}
		// Temporary readers must reject evidence consumed before release.
		op.lastAccessRun = claim.prior.lastAccessRun
		ops = append(ops, op)
	}
	return o.verifyHistories(c, pins, ops, session, view)
}

// Stage every extension until both reads and all final checks succeed.
// Only an explicit reopen may publish operators. Neither path writes a journal.
func (o *operationOwner) verifyHistories(c startupCatalog, pins []installationPin, ops []*localOperator, session operatorSession, view catalogPass) bool {

	permits := make([]historyPermit, len(ops))
	var recovery []recoveryPermit
	if view.reports != nil || view.conflicts != nil || view.readiness != nil || view.reopened != nil || view.release != nil {
		recovery = make([]recoveryPermit, len(ops))
		for i, op := range ops {
			recovery[i] = op.recoveryPermit()
			if recovery[i].session != session {
				return false
			}
		}
	}
	for i, op := range ops {
		if !op.atPin(pins[i]) {
			return false
		}
		permits[i] = op.historyDecision(session)
		verified, ok := op.checkedHistory(session, permits[i])
		if !ok {
			return false
		}
		id := pins[i].scope.installation
		if prior, released := o.released[id]; released && !prior.accepts(verified.rows) {
			return false
		}
		if view.history != nil {
			view.history[id] = verified.rows
		}
		if view.capacity != nil {
			view.capacity[id] = verified.capacity
		}
	}
	if view.audit || view.reopened != nil && view.readiness == nil {
		// readBindings performs the same private admission when requested.
		snapshot := restoreSnapshot{pins, ops, permits, recovery}
		if snapshot.claims() == nil {
			return false
		}
	}
	if view.conflicts != nil {
		assessRestoreClaims(pins, ops, view.conflicts)
	}
	var checks recoveryChecks
	if view.reports != nil {
		snapshot := restoreSnapshot{pins, ops, permits, recovery}
		if view.audit {
			o.mu.Lock()
			ok := o.activeClaimsMatchLocked(ops)
			o.mu.Unlock()
			if !ok {
				return false
			}
		}
		if !snapshot.inspectReports(&checks, view.catalogInspection) {
			return false
		}
	}
	if view.readiness != nil && !view.hasStoredConflict() {
		snapshot := restoreSnapshot{pins, ops, permits, recovery}
		if !snapshot.readBindings(c, &checks, view.readiness) {
			return false
		}
	} else if !c.pinned(c.revision, slices.Clone(pins)) {
		return false
	}
	for i, op := range ops {
		if _, ok := op.checkedHistory(session, permits[i]); !ok {
			return false
		}
	}
	for i, op := range ops {
		if recovery != nil && op.recoveryPermit() != recovery[i] {
			return false
		}
		if !op.atPin(pins[i]) || op.historyDecision(session) != permits[i] {
			return false
		}
	}
	if recovery != nil {
		// Head and history callbacks can outlive recovery authority. Recheck
		// every permit after those callbacks and before retaining any prefix.
		for i, op := range ops {
			if op.recoveryPermit() != recovery[i] {
				return false
			}
		}
	}
	if !checks.valid() || !view.bindingsAdmitted() {
		return false
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if view.release != nil && !o.canReleaseLocked(ops, view.release) {
		return false
	}
	if (view.audit || view.reopened != nil) && !o.activeClaimsMatchLocked(ops) {
		return false
	}
	for i, op := range ops {
		id := pins[i].scope.installation
		p := permits[i]
		prior, released := o.released[id]
		if view.preflight != nil {
			view.preflight[id] = view.preflightFor(id, op.local.journal, released)
		}
		if released && view.reopened != nil && (view.selected == nil || view.selected[id]) {
			claim := op.guard.claim
			op.historyPin = p
			delete(o.released, id)
			claim.installLocked(op, resourcesFor(op.local.journal.review.plan.scope))
			view.reopened[id] = op
		} else if released {
			prior.count, prior.digest = p.count, p.digest
			prior.last = max(prior.last, op.last)
			o.released[id] = prior
		} else {
			op.historyPin = p
			if view.release[op] {
				op.retireLocked()
			}
		}
	}
	return true
}
