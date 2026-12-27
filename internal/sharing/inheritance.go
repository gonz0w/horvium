// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// The fixture owner supplies the expected run and root independently of
// the samples. Neither identifier establishes freshness on its own.
type inheritanceFixture struct {
	grant     grantReview
	run, root uint64
}

type sampleScope struct {
	use                                                  targetUse
	history                                              retirementReview
	profile                                              aclProfile
	sourceRevision, privilegeRevision, inventoryRevision uint64
	inventoryDigest, groupDigest                         [32]byte
	epoch                                                serviceEpoch
	location                                             aclLocation
	run, poolGUID, filesystemGUID, aclGeneration         uint64
	subject                                              account
	group                                                groupRef
	credentialGeneration, userGroupsGeneration           uint64
}

type sampleKind uint8

const (
	directorySample sampleKind = iota + 1
	fileSample
)

// Explicit per-operation outcomes supplied separately from effective rights.
// Absent outcomes cannot establish denial.
type decisions struct {
	allowed, denied rights
}

type aclDecisions struct {
	grantee, guest, outsider decisions
}

// Normalized effective rights, never raw ACEs or mode bits. inherited is
// the dedicated group's contribution inherited from an in-fixture parent.
// user includes any additional creator/owner powers. other covers all
// non-recovery principals outside the approved binding.
type accessSample struct {
	checks                                   aclDecisions
	content                                  [32]byte // Required for files in the removal fixture.
	scope                                    sampleScope
	id, parent, generation, parentGeneration uint64
	kind                                     sampleKind
	ownerUID                                 uint32
	user, group, inherited, guest, other     rights
	complete                                 bool
}

// Login and filesystem observations share one reviewed identity and target.
func (g grantReview) sampleScope(run uint64) sampleScope {
	b := g.binding
	return sampleScope{
		use:               g.use,
		history:           g.history,
		profile:           b.acl.profile,
		sourceRevision:    g.sourceRevision,
		inventoryRevision: g.inventoryRevision,
		inventoryDigest:   g.inventoryDigest,
		groupDigest:       g.groupDigest,
		privilegeRevision: g.privilegeRevision,
		epoch:             g.epoch,
		run:               run, location: b.acl.location, poolGUID: b.acl.poolGUID, filesystemGUID: b.acl.filesystemGUID,
		aclGeneration: b.acl.generation, subject: b.user,
		group:                groupRef{b.group.group, b.group.gid, b.group.groupGeneration},
		credentialGeneration: b.secretBinding.generation, userGroupsGeneration: b.group.userGroupsGeneration,
	}
}

func (f inheritanceFixture) matches(current grantEvidence, samples []accessSample) bool {
	const levels = 3 // Root and two generations of child directories.
	// The sample tree contains files, which cannot exist during preparation.
	if current.target.stage != established || current.target.current.contents != populatedTree ||
		len(samples) != 2*levels || f.run == 0 || f.root == 0 {
		return false
	}
	// Providers may share the caller's backing array. Copy the bounded
	// values before the first callback, including object and content evidence.
	baseline := [2 * levels]accessSample(samples)
	if !f.grant.matches(current) {
		return false
	}
	b := f.grant.binding
	expected := f.grant.sampleScope(f.run)

	// Each directory has exactly one file and at most one directory.
	// Separate indexes reject both reused objects and duplicate positions.
	type position struct {
		parent uint64
		kind   sampleKind
	}
	generations := make(map[uint64]uint64, len(samples))
	children := make(map[position]uint64, len(samples))
	for i := range samples {
		s := &samples[i]
		pos := position{s.parent, s.kind}
		// Both sets have six rows. Each distinct current ID must match a
		// whole original row, so a duplicate cannot hide a missing sample.
		if s.id == 0 || s.generation == 0 || generations[s.id] != 0 || children[pos] != 0 ||
			s.scope != expected || !s.matchesProfile(b) || !slices.Contains(baseline[:], *s) {
			return false
		}
		generations[s.id] = s.generation
		children[pos] = s.id
	}
	// Resolve parent links only after indexing the unordered samples.
	for i := range samples {
		s := &samples[i]
		if s.parent == 0 {
			if s.parentGeneration != 0 || s.id != expected.location.root || s.generation != expected.location.rootGeneration {
				return false
			}
		} else if s.parentGeneration == 0 || generations[s.parent] != s.parentGeneration {
			return false
		}
	}
	// Walking from the anchored root also rules out disconnected cycles.
	// Six distinct expected positions account for every input record.
	dir := children[position{0, directorySample}]
	if dir != f.root {
		return false
	}
	for range levels {
		if dir == 0 || children[position{dir, fileSample}] == 0 {
			return false
		}
		dir = children[position{dir, directorySample}]
	}
	return dir == 0
}

// Every applicable operation must have exactly one outcome. Compare with
// the object's effective rights, independently of service reachability.
func (s *accessSample) decisionsMatch() bool {
	operations := editACL | transferOwnership | delegateAccess
	if s.kind == fileSample {
		operations |= fileRights | executeFile
	} else {
		operations |= dirRights
		if s.parent == 0 {
			operations |= removeRoot
		}
	}
	denyAll := decisions{denied: operations}
	return s.checks == (aclDecisions{
		grantee: decisions{allowed: s.user, denied: operations &^ s.user},
		guest:   denyAll, outsider: denyAll,
	})
}

func (s *accessSample) matchesProfile(b observation) bool {
	if !s.complete || s.guest != 0 || s.other != 0 || !s.decisionsMatch() {
		return false
	}
	if s.parent == 0 {
		return s.kind == directorySample && s.ownerUID == 0 && s.inherited == 0 &&
			s.user == b.acl.root && s.group == b.acl.root
	}
	var want rights
	switch s.kind {
	case directorySample:
		want = b.acl.childDirs
	case fileSample:
		want = b.acl.childFiles
	default:
		return false
	}
	return s.ownerUID == b.user.uid && s.inherited == want && s.group == want && s.user == want
}
