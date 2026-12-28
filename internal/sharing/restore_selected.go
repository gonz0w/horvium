// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Restore only the requested releases after comparing current bindings.
// The reports describe the entire fenced catalog. Neither matching an ACL
// nor opening an operator approves a permission change.
func (o *operationOwner) restoreSelected(c startupCatalog, sources []installationSource, ids []uint64) (map[uint64]*localOperator, map[uint64]readinessReport, bool) {
	if len(ids) == 0 || len(ids) > len(sources) || len(ids) > maxOperators {
		return nil, nil, false
	}
	selected := make(map[uint64]bool, len(ids))
	for _, id := range ids {
		if id == 0 || selected[id] {
			return nil, nil, false
		}
		selected[id] = true
	}
	pass := catalogPass{
		catalogInspection: catalogInspection{readiness: make(map[uint64]readinessReport)},
		reopened:          make(map[uint64]*localOperator),
		selected:          selected,
	}
	if !o.verifyCatalog(c, sources, pass) {
		return nil, nil, false
	}
	return pass.reopened, pass.readiness, true
}

// Recovery reopening leaves selected nil and does not require live bindings.
// Selective restoration requires positive evidence for every requested row.
func (v catalogPass) bindingsAdmitted() bool {
	for id := range v.selected {
		switch v.readiness[id].state {
		case bindingVerified, needsPreparation, profileMatches:
		default:
			return false
		}
	}
	return true
}
