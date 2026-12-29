// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Independently approved nonsecret expectations for the denial control.
// Presentation labels are local to each observation, unlike the binding.
type nonmemberControl struct {
	history     retirementReview
	groupDigest [32]byte
	nonmemberAssignment
}

type nonmemberAssignment struct {
	generations            [maxGroups]uint64
	user                   account
	primary                uint32
	groups                 [maxGroups]uint32
	count                  int
	membership, credential uint64
}

// Called immediately after grant validation or identity pinning. The
// complete local inventories already enforce unique users, SIDs, edges,
// active bindings and sole membership of the dedicated group.
func (n nonmemberControl) matches(scope sampleScope, m *membershipInventory, active []activeBinding) bool {
	if m == nil || len(active) == 0 || !localID(n.user.uid) || n.user.uid == scope.subject.uid || n.membership != scope.userGroupsGeneration || n.membership != m.revision {
		return false
	}
	want := credential{subject: n.user, generation: n.credential, active: true, smbOnly: true}
	if !slices.ContainsFunc(active, func(a activeBinding) bool { return a.binding == want }) {
		return false
	}
	var actual nonmemberAssignment
	actual.user, actual.membership, actual.credential = n.user, m.revision, want.generation
	for _, u := range m.users {
		if u.uid == n.user.uid {
			if !u.enabled || !u.fileOnly || u.shell != "/usr/sbin/nologin" {
				return false
			}
			actual.primary = u.primary
			actual.groups[0] = u.primary
			actual.count = 1
			break
		}
	}
	if !localID(actual.primary) || actual.primary == scope.group.gid {
		return false
	}
	for _, edge := range m.supplementary {
		if edge.uid == n.user.uid {
			if actual.count == maxGroups || !localID(edge.gid) || edge.gid == scope.group.gid {
				return false
			}
			actual.groups[actual.count] = edge.gid
			actual.count++
		}
	}
	slices.Sort(actual.groups[:actual.count])
	for _, g := range m.groups {
		if i, found := slices.BinarySearch(actual.groups[:actual.count], g.gid); found {
			actual.generations[i] = g.generation
		}
	}
	return actual == n.nonmemberAssignment
}

// Check the same effective authority classes as the grantee, using a
// separate projection for the nonmember and its exact assigned groups.
func (h roleInventory) resolve(membership uint64, epoch serviceEpoch) privilegeSnapshot {
	source := localRoles{func() roleInventory { return h }, membership, epoch}
	return source.privileges()
}

func (n nonmemberControl) unprivileged(scope sampleScope, roles roleInventory) bool {
	return n.excluded(scope, roles.resolve(scope.userGroupsGeneration, scope.epoch))
}

func (n nonmemberControl) excluded(scope sampleScope, p privilegeSnapshot) bool {
	if n.count < 1 || n.count > maxGroups {
		return false
	}
	var groups [maxGroups]groupRef
	for i := range n.count {
		if n.generations[i] == 0 {
			return false
		}
		groups[i] = groupRef{gid: n.groups[i], generation: n.generations[i]}
	}
	return p.revision == scope.privilegeRevision && p.excludesAdmin(n.user, groups[:n.count])
}

func (n nonmemberControl) verified(scope sampleScope, e grantEvidence) bool {
	return e.mappings != nil && n.matches(scope, e.members, e.mappings.active) &&
		e.initialRecords != nil && e.initialRecords.revision == scope.sourceRevision && e.nonmemberDirectory.nonmember(scope, e.initialRecords.records, n) &&
		n.excluded(scope, e.initialNonmember) && n.unprivileged(scope, e.nonmemberRoles) &&
		e.ids != nil && e.nonmemberIDs != nil && n.historyMatches(scope, *e.members, e.ids.live, e.nonmemberIDs.live) && e.nonmemberIDs.unchanged()
}

func (n nonmemberControl) identity(scope sampleScope) sessionIdentity {
	return sessionIdentity{user: n.user, primary: n.primary, groups: n.groups, count: n.count, membership: n.membership, credential: n.credential, epoch: scope.epoch, run: scope.run, complete: true, fresh: true}
}
