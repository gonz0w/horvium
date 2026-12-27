// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func newIDRecord(key idKey, generation uint64) idRecord {
	empty := references{state: noReferences}
	return idRecord{key, generation, firstAssignment, referenceSet{empty, empty, empty}}
}

func TestRetirementAssignments(t *testing.T) {
	for name, change := range map[string]func(*idRecord){
		"unknown":                    func(r *idRecord) { r.assignment = 0 },
		"retired without references": func(r *idRecord) { r.assignment = retiredAssignment },
		"reused":                     func(r *idRecord) { r.assignment = reusedAssignment },
		"unrecognized":               func(r *idRecord) { r.assignment = 99 },
		"no generation":              func(r *idRecord) { r.generation = 0 },
		"stale generation":           func(r *idRecord) { r.generation++ },
		"missing key":                func(r *idRecord) { r.key = idKey{} },
		"different key":              func(r *idRecord) { r.key.uid++ },
	} {
		t.Run(name, func(t *testing.T) {
			for i := range multiGroup().history.records {
				e := multiGroup()
				change(&e.history.records[i])
				if matchesGrant(e, e) {
					t.Fatalf("accepted invalid assignment at %d", i)
				}
			}
		})
	}
}

func TestRetirementReferences(t *testing.T) {
	for name, source := range map[string]func(*referenceSet) *references{
		"files":             func(s *referenceSet) *references { return &s.files },
		"ACLs":              func(s *referenceSet) *references { return &s.acls },
		"restorable copies": func(s *referenceSet) *references { return &s.restorable },
	} {
		t.Run(name, func(t *testing.T) {
			for i := range multiGroup().history.records {
				e := multiGroup()
				row := &e.history.records[i]
				ref := source(&row.refs)
				*ref = references{singleGeneration, row.generation}
				if !matchesGrant(e, e) || matchesGrant(multiGroup(), e) {
					t.Fatalf("missed reference drift at %d", i)
				}
				for _, bad := range []references{{}, {singleGeneration, 0}, {singleGeneration, row.generation - 1},
					{singleGeneration, row.generation + 1}, {mixedGenerations, row.generation}, {noReferences, row.generation}, {99, 0}} {
					*ref = bad
					if matchesGrant(e, e) {
						t.Fatalf("accepted %+v at %d", bad, i)
					}
				}
			}
		})
	}
}

func TestRetirementCoverage(t *testing.T) {
	for name, change := range map[string]func(*idHistory){
		"partial":               func(h *idHistory) { h.complete = false },
		"absent":                func(h *idHistory) { *h = idHistory{} },
		"missing revision":      func(h *idHistory) { h.revision = 0 },
		"missing supplementary": func(h *idHistory) { h.records = h.records[:4] },
		"duplicate":             func(h *idHistory) { h.records[4] = h.records[3] },
		"unexpected":            func(h *idHistory) { h.records = append(h.records, newIDRecord(idKey{gid: 4001}, 7)) },
		"wrong SID":             func(h *idHistory) { h.records[1].key.sid.domain[1]++ },
		"wrong GID":             func(h *idHistory) { h.records[2].key.gid++ },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			change(&e.history)
			if matchesGrant(e, e) || matchesGrant(multiGroup(), e) {
				t.Fatal("accepted incomplete or ambiguous history")
			}
		})
	}
}

func TestRetirementSnapshot(t *testing.T) {
	a, b := multiGroup(), multiGroup()
	// Equal numeric UID and GID are independent assignments.
	a.addGroup(groupRef{"another", a.binding.user.uid, 11})
	b.addGroup(groupRef{"another", b.binding.user.uid, 11})
	slices.Reverse(b.history.records)
	reviewed, ok := reviewGrant(a)
	if !ok || !reviewed.matches(b) {
		t.Fatal("order or distinct namespaces rejected")
	}
	a.history.records[0].refs.files = references{singleGeneration, a.binding.user.generation}
	if reviewed.matches(a) || !reviewed.matches(b) {
		t.Fatal("review changed with source slice")
	}
	b.history.revision++
	if !matchesGrant(b, b) || reviewed.matches(b) {
		t.Fatal("history revision not bound")
	}
}

func TestRetirementInheritance(t *testing.T) {
	f, e, rows := inheritanceCase(t)
	e.history.records[1].assignment = retiredAssignment
	if f.matches(e, rows) {
		t.Fatal("accepted inherited access for retired SID")
	}
}

func TestRetirementSourceBinding(t *testing.T) {
	a, b := multiGroup(), multiGroup()
	a.history.records[0].refs.acls = references{singleGeneration, a.binding.user.generation}
	b.history.records[1].refs.acls = references{singleGeneration, b.binding.user.generation}
	if !matchesGrant(a, a) || !matchesGrant(b, b) || matchesGrant(a, b) {
		t.Fatal("UID and SID reference evidence must remain distinct")
	}
	slices.Reverse(a.history.records)
	b = multiGroup()
	b.history.records[0].refs.acls = references{singleGeneration, b.binding.user.generation}
	if !matchesGrant(a, b) {
		t.Fatal("reordering changed a nonempty reference binding")
	}
	b.history.records[0].refs = referenceSet{
		files: references{singleGeneration, b.binding.user.generation},
		acls:  references{state: noReferences}, restorable: references{state: noReferences},
	}
	if !matchesGrant(b, b) || matchesGrant(a, b) {
		t.Fatal("file evidence substituted for ACL evidence")
	}
}

func TestIdentityRowsDuringReview(t *testing.T) {
	for name, change := range map[string]func(*grantEvidence){
		"retired SID": func(e *grantEvidence) { e.history.records[1].assignment = retiredAssignment },
		"new group reference": func(e *grantEvidence) {
			row := &e.history.records[3]
			row.refs.restorable = references{singleGeneration, row.generation}
		},
		"primary user":      func(e *grantEvidence) { e.roster.primaryRecords[0].user.generation++ },
		"forward group":     func(e *grantEvidence) { e.roster.supplementary[0].generation++ },
		"unqualified group": func(e *grantEvidence) { e.roster.groups[1].qualified = false },
		"reverse member":    func(e *grantEvidence) { e.roster.groups[1].supplementary[0].uid++ },
	} {
		t.Run(name, func(t *testing.T) {
			for _, last := range []bool{false, true} {
				e := multiGroup()
				ran := false
				mutate := func() { ran = true; change(&e) }
				if last {
					p := e.roles.privileges()
					calls := 0
					e.roles = roleFunc(func() privilegeSnapshot {
						calls++
						if calls == 2 {
							mutate()
						}
						return p
					})
				} else {
					e.effective = lookupHook{e.effective, mutate}
				}
				if _, ok := reviewGrant(e); ok || !ran {
					t.Errorf("missed row change during provider callback (last=%v)", last)
				}
			}
		})
	}
}

func TestIdentityReorderDuringReview(t *testing.T) {
	e := multiGroup()
	e.effective = lookupHook{e.effective, func() {
		slices.Reverse(e.roster.supplementary)
		slices.Reverse(e.roster.groups)
		slices.Reverse(e.history.records)
	}}
	if !matchesGrant(multiGroup(), e) {
		t.Fatal("rejected equivalent reordered rows")
	}
}

func TestHistorySampleScope(t *testing.T) {
	for name, change := range map[string]func(*idHistory){
		"revision":   func(h *idHistory) { h.revision++ },
		"file":       func(h *idHistory) { h.records[0].refs.files = references{singleGeneration, 7} },
		"ACL":        func(h *idHistory) { h.records[1].refs.acls = references{singleGeneration, 7} },
		"restorable": func(h *idHistory) { h.records[3].refs.restorable = references{singleGeneration, 9} },
	} {
		t.Run(name, func(t *testing.T) {
			f, e, b, _ := removalCase(t)
			change(&e.history)
			var ok bool
			f.grant, ok = reviewGrant(e)
			if !ok {
				t.Fatal("refused fresh grant")
			}
			if f.matches(e, b.objects) {
				t.Fatal("accepted samples from previous ID history")
			}
			for i := range b.objects {
				b.objects[i].scope.history = f.grant.history
			}
			if !f.matches(e, b.objects) {
				t.Fatal("refused refreshed samples")
			}
			if e.lifecycle.beginRemoval(7, f, e, b, testTarget(e.lifecycle)) || e.lifecycle.phase != reconcile {
				t.Fatal("accepted withdrawal target from previous history")
			}
		})
	}
}
