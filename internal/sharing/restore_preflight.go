// SPDX-License-Identifier: BSD-3-Clause
package sharing

// A diagnostic projection only. Capacity shortfalls describe the history
// budget independently of whether a particular action is applicable.
type preflightRow struct {
	phase                         string
	released, possibleExposure    bool
	suspension                    suspensionDetail
	conflicts                     restoreConflicts
	capacity                      historyCapacity
	preparationShort, changeShort bool
	state                         readinessState
	failed                        readinessCheck
}

// Combine the projections while the same operators and checkpoints are
// fenced. No caller can observe the staged maps if either pass fails.
func (o *operationOwner) restorePreflight(c startupCatalog, sources []installationSource) (map[uint64]preflightRow, bool) {
	view := catalogInspection{
		capacity:  make(map[uint64]historyCapacity),
		conflicts: make(map[uint64]restoreConflicts),
		readiness: make(map[uint64]readinessReport),
		preflight: make(map[uint64]preflightRow),
	}
	if !o.inspectCatalog(c, sources, view) {
		return nil, false
	}
	return view.preflight, true
}

func (v catalogInspection) hasStoredConflict() bool {
	for _, conflicts := range v.conflicts {
		if conflicts != (restoreConflicts{}) {
			return true
		}
	}
	return false
}

func (v catalogInspection) preflightFor(id uint64, j *permissionJournal, released bool) preflightRow {
	record := j.history()
	capacity := v.capacity[id]
	row := preflightRow{
		phase: record.phase, released: released, possibleExposure: record.possibleExposure,
		suspension: record.failure, conflicts: v.conflicts[id], capacity: capacity,
		preparationShort: capacity.fullRecords < preparationRecords,
		changeShort:      capacity.fullRecords < changeRecords,
		state:            bindingNotAssessed,
	}
	if binding, ok := v.readiness[id]; ok {
		row.state, row.failed = binding.state, binding.failed
	}
	return row
}
