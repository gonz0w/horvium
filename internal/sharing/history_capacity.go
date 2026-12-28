// SPDX-License-Identifier: BSD-3-Clause
package sharing

const (
	changeRecords      = 2                 // Intent and completion.
	preparationRecords = changeRecords + 1 // Also publish a reservation.
)

// Remaining space in the synthetic history reader, including commissioning
// in the usage. This is neither a disk reservation nor permission to act.
type historyCapacity struct {
	records, bytes, fullRecords int
}

func remainingHistory(count, total int) historyCapacity {
	records, available := maxHistoryRecords-count, maxHistoryBytes-total
	return historyCapacity{records, available, min(records, available/maxJournalBytes)}
}

// Use the same authority and atomic checkpoint update as catalogHistory.
// Do not retain the decoded entries for the entire catalog in this view.
func (o *operationOwner) catalogCapacity(c startupCatalog, sources []installationSource) (map[uint64]historyCapacity, bool) {
	view := catalogInspection{capacity: make(map[uint64]historyCapacity)}
	if !o.inspectCatalog(c, sources, view) {
		return nil, false
	}
	return view.capacity, true
}
