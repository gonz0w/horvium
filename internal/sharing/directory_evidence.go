// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Supplied lookup results normalized by ascending GID. Values avoid
// invoking a provider during final removal or catalog verification.
type directoryEvidence struct {
	sourceRevision, membership uint64
	byName, byUID              resolvedUser
	sambaName, sambaSID        resolvedSamba
	count                      int
	effective                  [maxGroups]uint32
	groupNames, groupIDs       [maxGroups]groupRef
}

// The assignment digest independently pins the primary GID and every
// group name, GID and generation. Only the grantee has a dedicated group.
func (d *directoryEvidence) matches(scope sampleScope, records publicRecords, user account, generation uint64, digest [32]byte, retired bool) bool {
	if d.count < 1 || d.count > maxGroups || d.sourceRevision != scope.sourceRevision || d.membership != scope.userGroupsGeneration {
		return false
	}
	primary := d.byName.primary
	want := userResolution(user, primary)
	smb := sambaResolution(user, generation, scope.epoch, !retired)
	if d.byName != want || d.byUID != want || d.sambaName != smb || d.sambaSID != smb {
		return false
	}
	var previous uint32
	for i, g := range d.groupNames {
		if i >= d.count {
			if g != (groupRef{}) || d.groupIDs[i] != (groupRef{}) || d.effective[i] != 0 {
				return false
			}
			continue
		}
		if !publicName(g.name) || g.gid <= previous || g != d.groupIDs[i] || g.gid != d.effective[i] {
			return false
		}
		previous = g.gid
	}
	groups := d.groupNames[:d.count]
	if assignmentDigest(primary, groups) != digest {
		return false
	}
	s := observation{user: user, group: membership{primaryGID: primary, gid: scope.group.gid}}
	// The dedicated group remains exclusive while the credential is active too.
	return records.projectAccount(s, groups, nil, user == scope.subject)
}

func (d *directoryEvidence) nonmember(scope sampleScope, records publicRecords, n nonmemberControl) bool {
	return d.byName.primary == n.primary && d.count == n.count && d.effective == n.groups &&
		d.matches(scope, records, n.user, n.credential, n.groupDigest, false)
}
