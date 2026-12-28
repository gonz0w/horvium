// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Independently approved nonsecret expectations for the denial control.
// Presentation labels are local to each observation, unlike the binding.
type nonmemberControl struct {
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
	var actual nonmemberControl
	actual.user, actual.membership, actual.credential = n.user, m.revision, want.generation
	for _, u := range m.users {
		if u.uid == n.user.uid {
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
	return actual == n
}

func (n nonmemberControl) identity(scope sampleScope) sessionIdentity {
	return sessionIdentity{user: n.user, primary: n.primary, groups: n.groups, count: n.count, membership: n.membership, credential: n.credential, epoch: scope.epoch, run: scope.run, complete: true, fresh: true}
}
