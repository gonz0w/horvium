// SPDX-License-Identifier: BSD-3-Clause
package sharing

// All assignments for the scoped identifiers must be supplied, including
// retired predecessors. Only one current assignment per key is admissible.
type bindingState uint8

const (
	assignedID bindingState = iota + 1
	retiredID
)

type identifierBinding struct {
	key        idKey
	name       string
	generation uint64
	state      bindingState
}

type identifierReference struct {
	key                idKey
	generation, object uint64
}

// Tokens identify distinct objects within a source. One file can reference
// multiple identifiers, including a UID and a numerically equal GID.
type referenceInventory struct {
	revision uint64
	complete bool
	rows     []identifierReference
}

type identifierInventory struct {
	revision                uint64
	complete                bool
	assignments             []identifierBinding
	files, acls, restorable referenceInventory
}

const maxReferences = 4096

// The collector must prove completeness outside the selected filesystem
// too. An empty source is meaningful only at the same explicit revision.
func (s referenceInventory) apply(revision uint64, records map[idKey]*idRecord, selectRef func(*referenceSet) *references) bool {
	if !s.complete || s.revision != revision || len(s.rows) > maxReferences {
		return false
	}
	type occurrence struct {
		key    idKey
		object uint64
	}
	seen := make(map[occurrence]bool, len(s.rows))
	for _, row := range s.rows {
		r := records[row.key]
		k := occurrence{row.key, row.object}
		if r == nil || row.generation != r.generation || row.object == 0 || seen[k] {
			return false
		}
		seen[k] = true
		*selectRef(&r.refs) = references{singleGeneration, row.generation}
	}
	return true
}

// Derive first assignment from complete coverage, never from a provider's
// classification. The group order comes from the validated membership set.
func (h identifierInventory) project(user account, groups []groupRef) (idHistory, bool) {
	if !h.complete || h.revision == 0 || len(groups) == 0 || len(groups) > maxGroups || len(h.assignments) != 2+len(groups) {
		return idHistory{}, false
	}
	expected := make(map[idKey]identifierBinding, len(h.assignments))
	add := func(key idKey, name string, generation uint64) {
		expected[key] = identifierBinding{key, name, generation, assignedID}
	}
	add(idKey{uid: user.uid}, user.name, user.generation)
	add(idKey{sid: user.sid}, user.name, user.generation)
	for _, g := range groups {
		add(idKey{gid: g.gid}, g.name, g.generation)
	}
	out := idHistory{revision: h.revision, complete: true, records: make([]idRecord, len(h.assignments))}
	records := make(map[idKey]*idRecord, len(h.assignments))
	empty := references{state: noReferences}
	for n, b := range h.assignments {
		want, ok := expected[b.key]
		if !ok || b != want || b.generation == 0 {
			return idHistory{}, false
		}
		delete(expected, b.key)
		out.records[n] = idRecord{b.key, b.generation, firstAssignment, referenceSet{empty, empty, empty}}
		records[b.key] = &out.records[n]
	}
	if !h.files.apply(h.revision, records, func(r *referenceSet) *references { return &r.files }) ||
		!h.acls.apply(h.revision, records, func(r *referenceSet) *references { return &r.acls }) ||
		!h.restorable.apply(h.revision, records, func(r *referenceSet) *references { return &r.restorable }) {
		return idHistory{}, false
	}
	return out, true
}

func (h identifierInventory) review(user account, groups []groupRef) (retirementReview, bool) {
	rows, ok := h.project(user, groups)
	if !ok {
		return retirementReview{}, false
	}
	return rows.review(user, groups)
}
