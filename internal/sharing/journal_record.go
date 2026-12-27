// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"encoding/json"
)

// Version 1 represents only the fixed, qualified first-use policy. Store
// variable facts, never borrowed providers, credentials or approval tokens.
type savedGroup struct {
	Name       string
	GID        uint32
	Generation uint64
}

type savedReview struct {
	Actor, Revision, Expires                                     uint64
	User                                                         string
	UID                                                          uint32
	AccountGeneration                                            uint64
	Domain                                                       [3]uint32
	RID, Primary, Dedicated                                      uint32
	Groups                                                       []savedGroup
	Membership, CredentialGeneration                             uint64
	Pool, Filesystem, Enrollment                                 uint64
	Path                                                         string
	Mount, MountGeneration, Root, RootGeneration, PathGeneration uint64
	Profile, Before                                              uint64
	Mode, Inheritance                                            string
	Change                                                       bool
	Inventory, Source, Privilege, History                        uint64
	InventoryDigest                                              [32]byte
	References                                                   [2 + maxGroups]uint8
	Service, Incarnation, ServiceOperation                       uint64
}

func saveReview(r permissionReview) savedReview {
	p := r.plan
	s, u, a := p.scope, p.intent.user, p.before
	l := a.location
	v := savedReview{
		Actor: r.auth.actor, Revision: r.auth.revision, Expires: r.auth.expires,
		User: u.name, UID: u.uid, AccountGeneration: u.generation, Domain: u.sid.domain, RID: u.sid.rid,
		Primary: s.binding.group.primaryGID, Dedicated: p.intent.group.gid,
		Membership: s.binding.group.userGroupsGeneration, CredentialGeneration: s.binding.secretBinding.generation,
		Pool: a.poolGUID, Filesystem: a.filesystemGUID, Enrollment: p.intent.target.revision,
		Path: l.canonicalPath, Mount: l.mount, MountGeneration: l.mountGeneration, Root: l.root, RootGeneration: l.rootGeneration, PathGeneration: l.pathGeneration,
		Profile: a.profile.revision, Before: a.generation, Mode: a.profile.mode, Inheritance: a.profile.inheritance, Change: p.changes(),
		Inventory: s.inventoryRevision, InventoryDigest: s.inventoryDigest, Source: s.sourceRevision, Privilege: s.privilegeRevision, History: s.history.revision,
		Service: s.epoch.service, Incarnation: s.epoch.incarnation, ServiceOperation: s.epoch.operation,
	}
	for _, g := range s.groups {
		if g.gid == 0 {
			break
		}
		v.Groups = append(v.Groups, savedGroup{g.name, g.gid, g.generation})
	}
	for i, ref := range s.history.sources {
		if ref.files {
			v.References[i] |= 1
		}
		if ref.acls {
			v.References[i] |= 2
		}
		if ref.restorable {
			v.References[i] |= 4
		}
	}
	return v
}

// Reconstruct comparable metadata only. This result must never be used to
// populate a pending approval or as evidence of current access.
func (v savedReview) restore(op uint64) (permissionReview, bool) {
	if op == 0 || v.Actor == 0 || v.Revision == 0 || v.Expires <= 1 || len(v.User) > maxNameBytes ||
		len(v.Groups) == 0 || len(v.Groups) > maxGroups || v.Enrollment == 0 || v.Inventory == 0 ||
		v.Source == 0 || v.Privilege == 0 || v.History == 0 || v.Service == 0 || v.Incarnation == 0 ||
		v.InventoryDigest == [32]byte{} || v.Change && v.Before == ^uint64(0) {
		return permissionReview{}, false
	}
	var s permissionScope
	var dedicated groupRef
	names := make(map[string]bool)
	primary := false
	for i, g := range v.Groups {
		if len(g.Name) > maxNameBytes || !resolvedName(g.Name) || names[g.Name] || !localID(g.GID) ||
			g.Generation == 0 || i > 0 && g.GID <= v.Groups[i-1].GID {
			return permissionReview{}, false
		}
		names[g.Name] = true
		s.groups[i] = groupRef{g.Name, g.GID, g.Generation}
		if g.GID == v.Dedicated {
			dedicated = s.groups[i]
		}
		primary = primary || g.GID == v.Primary
	}
	if !primary || dedicated.gid == 0 {
		return permissionReview{}, false
	}
	s.groupDigest = assignmentDigest(v.Primary, s.groups[:len(v.Groups)])
	s.history.revision = v.History
	for i, b := range v.References {
		if b > 7 || i >= 2+len(v.Groups) && b != 0 {
			return permissionReview{}, false
		}
		ref := &s.history.sources[i]
		ref.files, ref.acls, ref.restorable = b&1 != 0, b&2 != 0, b&4 != 0
	}
	u := account{v.User, v.UID, v.AccountGeneration, localSID{v.Domain, v.RID}}
	g := membership{group: dedicated.name, gid: dedicated.gid, groupGeneration: dedicated.generation,
		userGroupsGeneration: v.Membership, primaryGID: v.Primary, member: u, complete: true, dedicated: true, userGroupsQualified: true}
	if v.Primary == v.Dedicated {
		g.primaryCount = 1
	} else {
		g.supplementary = true
		g.supplementaryCount = 1
	}
	a := rootACL{profile: aclProfile{v.Profile, "nfsv4", v.Mode, v.Inheritance},
		location: aclLocation{v.Mount, v.MountGeneration, v.Root, v.RootGeneration, v.Path, v.PathGeneration},
		poolGUID: v.Pool, filesystemGUID: v.Filesystem, generation: v.Before, groupGID: v.Dedicated,
		root: dirRights, childDirs: dirRights, childFiles: fileRights, complete: true, qualifiedNFSv4: true, creatorRestricted: true}
	s.binding = observation{user: u, enabled: true, fileOnly: true, unprivileged: true, unique: true, group: g,
		secretBinding: credential{u, v.CredentialGeneration, true, true}, acl: a}
	if !s.binding.qualified() {
		return permissionReview{}, false
	}
	s.use = targetUse{v.Enrollment, preparing}
	s.epoch = serviceEpoch{v.Service, v.Incarnation, v.ServiceOperation}
	s.inventoryRevision, s.inventoryDigest = v.Inventory, v.InventoryDigest
	s.sourceRevision, s.privilegeRevision = v.Source, v.Privilege
	intent := permissionIntent{u, dedicated, enrollment{v.Pool, v.Filesystem, v.Enrollment}}
	p := permissionPlan{intent, a, a, s}
	if v.Change {
		p.before.root, p.before.childDirs, p.before.childFiles = 0, 0, 0
	}
	return permissionReview{op, permissionAuthority{v.Actor, v.Revision, v.Expires}, p}, true
}

const maxJournalBytes = 192 << 10 // Synthetic bound including JSON escaping.

type savedRemoval struct {
	Operation, Run, Actor, Revision, Expires uint64
	Generation, Incarnation                  uint64
}

type savedRotation struct {
	Prior, PriorGeneration, PriorIncarnation uint64
	Operation, Run, Actor, Revision, Expires uint64
	Generation, Incarnation                  uint64
}

type savedSuspension struct {
	Actor, Revision, Expires uint64
	Detail                   *suspensionDetail `json:",omitempty"`
}

type journalRecord struct {
	Version, Installation, Operation uint64
	Phase                            string
	Review                           *savedReview
	Result                           uint64
	Removal                          *savedRemoval    `json:",omitempty"`
	Rotation                         *savedRotation   `json:",omitempty"`
	Suspension                       *savedSuspension `json:",omitempty"`
}

type journalEnvelope struct {
	Record   journalRecord
	Checksum [32]byte
}

func encodeJournal(r journalRecord) string {
	content, err := json.Marshal(r)
	if err != nil {
		return ""
	}
	b, err := json.Marshal(journalEnvelope{r, sha256.Sum256(content)})
	if err != nil || len(b) > maxJournalBytes {
		return ""
	}
	return string(b)
}

func decodeJournal(data string, installation uint64, expected [32]byte) (journalRecord, permissionReview, bool) {
	var env journalEnvelope
	if installation == 0 || len(data) == 0 || len(data) > maxJournalBytes || sha256.Sum256([]byte(data)) != expected ||
		json.Unmarshal([]byte(data), &env) != nil || env.Record.Installation != installation ||
		encodeJournal(env.Record) != data {
		return journalRecord{}, permissionReview{}, false
	}
	r := env.Record
	if !r.validFormat() {
		return journalRecord{}, permissionReview{}, false
	}
	if r.Phase == "initial" {
		return r, permissionReview{}, r.Operation == 0 && r.Review == nil && r.Result == 0
	}
	if r.Review == nil {
		return journalRecord{}, permissionReview{}, false
	}
	review, ok := r.Review.restore(r.Operation)
	if !ok {
		return journalRecord{}, permissionReview{}, false
	}
	switch r.Phase {
	case "reserved", "intent":
		ok = r.Result == 0
	case "complete", "removing", "removed", "rotating", "rotated", "suspended":
		ok = r.Result == r.Review.Before && !r.Review.Change || r.Result > r.Review.Before && r.Review.Change
		incarnation := r.Review.Incarnation
		if x := r.Rotation; x != nil {
			ok = ok && x.valid(r)
			incarnation = x.Incarnation
		}
		if m := r.Removal; m != nil {
			ok = ok && m.Operation > r.grantOperation() && m.Operation > r.Review.ServiceOperation && m.Run != 0 && m.Actor != 0 && m.Revision != 0 && m.Expires != 0
			if r.Phase == "removing" {
				ok = ok && m.Generation == 0 && m.Incarnation == 0
			} else {
				ok = ok && m.Generation > r.Result && m.Incarnation > incarnation
			}
		}
	default:
		ok = false
	}
	return r, review, ok
}

// Version 3 also carries the last rotation through permanent removal.
func (r journalRecord) validFormat() bool {
	if h := r.Suspension; h != nil {
		return h.Detail.valid(r.Version) && r.Phase == "suspended" && r.Removal == nil && h.Actor != 0 && h.Revision != 0 && h.Expires > 1
	}
	switch r.Phase {
	case "initial", "reserved", "intent", "complete":
		return r.Version == 1 && r.Rotation == nil && r.Removal == nil
	case "rotating", "rotated":
		return r.Version == 3 && r.Rotation != nil && r.Removal == nil
	case "removing", "removed":
		return r.Removal != nil && ((r.Version == 2 && r.Rotation == nil) || (r.Version == 3 && r.Rotation != nil))
	default:
		return false
	}
}

// Keep a bounded predecessor summary rather than a growing chain.
// The pinned head and fenced owner remain responsible for continuity.
func (x savedRotation) valid(r journalRecord) bool {
	v := r.Review
	if x.Operation <= x.Prior || x.Operation <= v.ServiceOperation || x.Generation <= x.PriorGeneration ||
		x.Run == 0 || x.Actor == 0 || x.Revision == 0 || x.Expires <= 1 {
		return false
	}
	if x.Prior == r.Operation {
		if x.PriorGeneration != v.CredentialGeneration || x.PriorIncarnation != v.Incarnation {
			return false
		}
	} else if x.Prior <= r.Operation || x.Prior <= v.ServiceOperation || x.PriorGeneration <= v.CredentialGeneration || x.PriorIncarnation <= v.Incarnation {
		return false
	}
	if r.Phase == "rotating" {
		return x.Incarnation == 0
	}
	return x.Incarnation > x.PriorIncarnation
}

func (r journalRecord) grantOperation() uint64 {
	if r.Rotation != nil {
		return r.Rotation.Operation
	}
	return r.Operation
}
