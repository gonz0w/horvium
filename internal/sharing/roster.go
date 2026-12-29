// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"slices"
)

// Synthetic comparison limits only. A native producer must bound its own
// collection and refuse truncation before constructing these records.
const (
	maxGroups    = 64
	maxNameBytes = 256
)

type groupRef struct {
	name       string
	gid        uint32
	generation uint64
}

type primaryRecord struct {
	user    account
	primary groupRef
}

type groupRecord struct {
	group         groupRef
	qualified     bool
	supplementary []account
}

// A complete projection includes the grantee's own group list and an
// independent reverse search. Include every primary record for the grantee
// or the dedicated GID, and every group naming the grantee plus the primary
// and dedicated groups. Keep ALL supplementary entries of the dedicated
// group. For other groups retain only entries referring to the grantee.
// Preserve duplicates and aliases. Never project by the forward list alone.
type roster struct {
	complete       bool
	principal      account
	primary        groupRef
	supplementary  []groupRef
	primaryRecords []primaryRecord
	groups         []groupRecord
}

type grantEvidence struct {
	baseline           *localInventoryBaseline
	nonmemberDirectory directoryEvidence
	nonmemberIDs       *identifierCheck
	initialNonmember   privilegeSnapshot
	nonmemberRoles     roleInventory
	mappings           *mappingCheck
	requiredService    uint64
	target             targetEvidence
	expectedProfile    aclProfile
	inventory          targetInventory
	roles              privilegeSource
	source             publicSource
	initialRecords     *recordBaseline
	members            *membershipInventory
	effective          identityView
	binding            observation
	roster             roster
	history            idHistory
	ids                *identifierCheck
	lifecycle          *credentialLifecycle
}

type grantReview struct {
	grantInputs
	sourceRevision, privilegeRevision uint64
}

// Only comparable values survive. Rebuild this snapshot without invoking
// providers so the last callback cannot change borrowed rows unnoticed.
type grantInputs struct {
	use                          targetUse
	inventoryRevision            uint64
	inventoryDigest, groupDigest [32]byte
	binding                      observation
	groups                       [maxGroups]groupRef
	history                      retirementReview
	epoch                        serviceEpoch
}

func (e grantEvidence) inputs() (grantInputs, bool) {
	s, r := e.binding, e.roster
	if len(s.user.name) > maxNameBytes || len(s.group.group) > maxNameBytes ||
		!s.qualified() || !e.target.eligible(s.acl) || s.acl.profile != e.expectedProfile ||
		!e.lifecycle.eligible(s.secretBinding) || !r.complete || r.principal != s.user ||
		len(r.supplementary) >= maxGroups || len(r.groups) != 1+len(r.supplementary) ||
		len(r.primary.name) > maxNameBytes || len(r.primaryRecords) != 1 ||
		r.primaryRecords[0] != (primaryRecord{s.user, r.primary}) ||
		r.primary.gid != s.group.primaryGID {
		return grantInputs{}, false
	}

	// Require a one-to-one match by both name and GID. Consume each
	// forward entry exactly once, including the primary group.
	result := grantInputs{use: targetUse{e.target.selected.revision, e.target.stage}, binding: s, epoch: e.lifecycle.epoch()}
	if e.requiredService != 0 && result.epoch.service != e.requiredService {
		return grantInputs{}, false
	}
	groups := result.groups[:len(r.groups)]
	groups[0] = r.primary
	copy(groups[1:], r.supplementary)
	pending := make(map[uint32]groupRef, len(groups))
	names := make(map[string]bool, len(groups))
	for _, g := range groups {
		if len(g.name) > maxNameBytes || !resolvedName(g.name) || !localID(g.gid) ||
			g.generation == 0 || names[g.name] || pending[g.gid].generation != 0 {
			return grantInputs{}, false
		}
		names[g.name] = true
		pending[g.gid] = g
	}
	dedicated := groupRef{s.group.group, s.group.gid, s.group.groupGeneration}
	if pending[dedicated.gid] != dedicated {
		return grantInputs{}, false
	}
	for _, row := range r.groups {
		g, ok := pending[row.group.gid]
		if !ok || g != row.group || !row.qualified {
			return grantInputs{}, false
		}
		delete(pending, g.gid)
		if g == r.primary {
			if len(row.supplementary) != 0 {
				return grantInputs{}, false
			}
		} else if len(row.supplementary) != 1 || row.supplementary[0] != s.user {
			return grantInputs{}, false
		}
	}
	slices.SortFunc(groups, func(a, b groupRef) int { return cmp.Compare(a.gid, b.gid) })
	if e.members != nil && (!e.members.matches(s, groups) || !e.mappings.unchanged(*e.members, s.secretBinding, result.epoch)) {
		return grantInputs{}, false
	}
	history, ok := e.history.review(s.user, groups)
	if !ok {
		return grantInputs{}, false
	}
	// Local observations carry the original enumerations as well as the
	// projection taken before the first provider callback.
	if e.ids != nil {
		fresh, ok := e.ids.live.review(s.user, groups)
		if !ok || fresh != history || !e.ids.unchanged() {
			return grantInputs{}, false
		}
	}
	result.history = history
	result.groupDigest = assignmentDigest(r.primary.gid, groups)
	if !e.inventory.isolated(s.acl) {
		return grantInputs{}, false
	}
	result.inventoryDigest = e.inventory.digest()
	result.inventoryRevision = e.inventory.revision
	if b := e.baseline; b != nil && (!b.roles.valid() || e.members == nil || b.target != result.inventoryDigest || !b.members.sameRows(*e.members)) {
		return grantInputs{}, false
	}
	return result, true
}

func reviewGrant(e grantEvidence) (grantReview, bool) {
	g, failed := assessGrant(e)
	return g, failed == ""
}

func assessGrant(e grantEvidence) (grantReview, readinessCheck) {
	baseline, ok := e.inputs()
	if !ok || e.roles == nil {
		return grantReview{}, checkGrantInputs
	}
	groups := baseline.groups[:len(e.roster.groups)]
	before := e.roles.privileges()
	if !before.excludesAdmin(baseline.binding.user, groups) {
		return grantReview{}, checkPrivileges
	}
	revision, ok := e.checkSnapshot(groups, baseline.epoch)
	if !ok {
		return grantReview{}, checkLookup
	}
	after := e.roles.privileges()
	if after.revision != before.revision || !after.excludesAdmin(baseline.binding.user, groups) {
		return grantReview{}, checkPrivileges
	}
	current, ok := e.inputs()
	if !ok || current != baseline {
		return grantReview{}, checkChangedInputs
	}
	return grantReview{grantInputs: baseline, sourceRevision: revision, privilegeRevision: before.revision}, ""
}

func (reviewed grantReview) matches(current grantEvidence) bool {
	fresh, ok := reviewGrant(current)
	return ok && reviewed == fresh
}

// The grant supplies validated groups sorted by GID. Bind the primary role
// separately because sorting loses that distinction. Length prefixes keep
// variable-length names unambiguous without retaining them in every sample.
func assignmentDigest(primary uint32, groups []groupRef) [32]byte {
	h := sha256.New()
	var buf [16]byte
	binary.BigEndian.PutUint32(buf[:4], primary)
	h.Write(buf[:4])
	for _, g := range groups {
		binary.BigEndian.PutUint32(buf[:4], g.gid)
		binary.BigEndian.PutUint64(buf[4:12], g.generation)
		binary.BigEndian.PutUint32(buf[12:], uint32(len(g.name)))
		h.Write(buf[:])
		h.Write([]byte(g.name))
	}
	return [32]byte(h.Sum(nil))
}
