// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

type installationPin struct {
	scope operationScope
	head  [32]byte
}

// Revision identifies the commissioned set. The trusted catalog must fence
// that set throughout startup and independently confirm every current head,
// including any suspension published during reconciliation.
type startupCatalog struct {
	revision uint64
	complete bool
	pins     []installationPin
	pinned   func(uint64, []installationPin) bool
}

type installationSource struct {
	installation uint64
	backend      operatorBackend
	directory    journalDirectory
}

type restoredInstallation struct {
	operator *localOperator
	report   recoveryReport
}

type startupResult struct {
	blocked, possibleExposure bool
	installations             map[uint64]restoredInstallation
}

// Claim the sole initialization attempt, even on failure. Ordinary opens
// remain closed while the journal and policy providers run without our lock.
func (o *operationOwner) beginStartup() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.started {
		return false
	}
	o.started = true
	return true
}

func (o *operationOwner) reserveCatalog(pins []installationPin) []*operationClaim {
	o.mu.Lock()
	defer o.mu.Unlock()
	claims := make([]*operationClaim, len(pins))
	for i, p := range pins {
		if !p.scope.valid() || p.head == [32]byte{} {
			return nil
		}
		claims[i] = o.reserveLocked(p.scope)
		if claims[i] == nil {
			return nil
		}
	}
	return claims
}

// No partial operator set escapes. A failed startup requires independent
// recovery with fresh pins. Never undo a protective suspension on failure.
func (o *operationOwner) start(c startupCatalog, sources []installationSource) startupResult {
	failed := startupResult{blocked: true, possibleExposure: true}
	if o == nil || !o.beginStartup() || !c.complete || c.revision == 0 || c.pinned == nil ||
		len(c.pins) > maxOperators || len(sources) != len(c.pins) {
		return failed
	}

	// Snapshot all routing information before the first callback.
	pins := slices.Clone(c.pins)
	byID := make(map[uint64]installationSource, len(sources))
	for _, s := range sources {
		if s.installation == 0 || s.backend == nil || s.directory == nil || byID[s.installation].installation != 0 {
			return failed
		}
		if _, ok := s.backend.(recoverySource); !ok {
			return failed
		}
		byID[s.installation] = s
	}
	for _, p := range pins {
		if _, ok := byID[p.scope.installation]; !ok {
			return failed
		}
	}
	claims := o.reserveCatalog(pins)
	if claims == nil || !c.pinned(c.revision, slices.Clone(pins)) {
		return failed
	}

	// Open every journal before allowing reconciliation to publish anything.
	ops := make([]*localOperator, len(pins))
	for i, p := range pins {
		s := byID[p.scope.installation]
		op, ok := claims[i].open(s.backend, s.directory, p.head)
		if !ok {
			return failed
		}
		ops[i] = op
	}
	result := startupResult{installations: make(map[uint64]restoredInstallation, len(pins))}
	for i, op := range ops {
		report, ok := op.reconcile()
		if !ok || report.reopenRequired {
			return failed
		}
		pins[i].head = op.local.journal.head
		result.installations[pins[i].scope.installation] = restoredInstallation{op, report}
		result.possibleExposure = result.possibleExposure || report.possibleExposure
	}
	if !c.pinned(c.revision, slices.Clone(pins)) {
		return failed
	}
	for _, op := range ops {
		if !op.local.journal.currentHead() {
			return failed
		}
	}
	o.mu.Lock()
	o.ready = true
	o.mu.Unlock()
	return result
}
