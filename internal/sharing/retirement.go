// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Each lookup key selects exactly one namespace. Matching against keys
// constructed from a qualified grant rejects empty or compound keys.
type idKey struct {
	uid, gid uint32
	sid      localSID
}

type assignment uint8

const (
	firstAssignment assignment = iota + 1
	retiredAssignment
	reusedAssignment
)

type referenceState uint8

const (
	noReferences referenceState = iota + 1
	singleGeneration
	mixedGenerations
)

// A source must cover every reference to this identifier, including those
// outside the shared tree. Missing observations have no valid zero value.
type references struct {
	state      referenceState
	generation uint64
}

type referenceSet struct {
	files, acls, restorable references
}

type idRecord struct {
	key        idKey
	generation uint64
	assignment assignment
	refs       referenceSet
}

type idHistory struct {
	revision uint64
	complete bool
	records  []idRecord
}

// Keys and generations already live in the reviewed account and sorted
// groups. Keep the three validated reference states in that same order,
// without retaining any mutable evidence from the producer.
type retirementReview struct {
	revision uint64
	sources  [2 + maxGroups]struct{ files, acls, restorable bool }
}

func (r references) valid(generation uint64) bool {
	return r == (references{state: noReferences}) ||
		r == (references{state: singleGeneration, generation: generation})
}

func (h idHistory) review(user account, groups []groupRef) (retirementReview, bool) {
	if !h.complete || h.revision == 0 || len(groups) > maxGroups || len(h.records) != 2+len(groups) {
		return retirementReview{}, false
	}
	// Only qualified, unique group references enter from reviewGrant.
	// Map each required key to its stable position, consuming it once.
	pending := make(map[idKey]int, len(h.records))
	pending[idKey{uid: user.uid}] = 0
	pending[idKey{sid: user.sid}] = 1
	for i, g := range groups {
		pending[idKey{gid: g.gid}] = i + 2
	}
	result := retirementReview{revision: h.revision}
	for _, row := range h.records {
		slot, ok := pending[row.key]
		if !ok || row.assignment != firstAssignment {
			return retirementReview{}, false
		}
		delete(pending, row.key)
		generation := user.generation
		if slot >= 2 {
			generation = groups[slot-2].generation
		}
		r := row.refs
		if generation == 0 || row.generation != generation || !r.files.valid(generation) ||
			!r.acls.valid(generation) || !r.restorable.valid(generation) {
			return retirementReview{}, false
		}
		sources := &result.sources[slot]
		sources.files = r.files.state == singleGeneration
		sources.acls = r.acls.state == singleGeneration
		sources.restorable = r.restorable.state == singleGeneration
	}
	return result, true
}
