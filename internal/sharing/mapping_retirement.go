// SPDX-License-Identifier: BSD-3-Clause
package sharing

type mappingDisposition struct {
	scope     sampleScope
	stage     credentialPhase
	inventory smbInventory
}

// Only retain the validated value copies from the first live grant of
// this operation. Never carry these observations into the journal.
type retirementBindings struct {
	mappings []smbMapping
	active   []activeBinding
}

func (b *retirementBindings) checkGrant(e grantEvidence) bool {
	if e.mappings == nil {
		return false
	}
	if b.mappings == nil {
		b.mappings = e.mappings.mappings
		b.active = e.mappings.active
		return true
	}
	return b.matches(e.mappings.live, e.binding.secretBinding)
}

func (b retirementBindings) checkStep(d mappingDisposition, stage credentialPhase, scope sampleScope, old credential) bool {
	h := d.inventory
	if d.stage != stage || d.scope != scope || h.membership != scope.userGroupsGeneration || h.epoch != scope.epoch {
		return false
	}
	old.active = stage < retired
	return b.matches(h, old)
}

// Reconstruct the permitted inventory by changing only the selected
// binding. Disabled mappings continue to reserve the original identity.
// Labels can change between observations but must be unique within one.
func (b retirementBindings) matches(h smbInventory, want credential) bool {
	if !h.complete || !h.local || len(b.mappings) == 0 || len(h.mappings) != len(b.mappings) || len(h.active) > len(b.active) {
		return false
	}
	mappings := make(map[smbMapping]bool, len(b.mappings))
	for _, m := range b.mappings {
		if m.user == want.subject {
			m.enabled = want.active
		}
		mappings[m] = true
	}
	for _, m := range h.mappings {
		if len(m.user.name) > maxNameBytes || !mappings[m] {
			return false
		}
		delete(mappings, m)
	}
	active := make(map[credential]bool, len(b.active))
	selected := false
	for _, row := range b.active {
		if row.binding.subject == want.subject {
			selected = true
			if want.active {
				active[want] = true
			}
		} else {
			active[row.binding] = true
		}
	}
	if !selected || len(h.active) != len(active) {
		return false
	}
	labels := make(map[uint64]bool, len(h.active))
	for _, row := range h.active {
		if row.label == 0 || labels[row.label] || len(row.binding.subject.name) > maxNameBytes || !active[row.binding] {
			return false
		}
		delete(active, row.binding)
		labels[row.label] = true
	}
	return len(active) == 0 && len(mappings) == 0
}
