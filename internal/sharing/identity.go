// SPDX-License-Identifier: BSD-3-Clause

// Package sharing checks local SMB prerequisites without acquiring authority.
package sharing

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

// These are private, normalized observations, never caller input. A collector
// must resolve names uniquely and bind generation changes to the reviewed
// objects. Zero generations and incomplete evidence are never usable.
type account struct {
	name       string
	uid        uint32
	generation uint64
	sid        localSID
}

// Domain and relative ID of an already parsed local S-1-5-21 account.
type localSID struct {
	domain [3]uint32
	rid    uint32
}

type membership struct {
	group                                 string
	gid                                   uint32
	groupGeneration, userGroupsGeneration uint64
	primaryGID                            uint32
	primaryCount, supplementaryCount      uint32
	// The sole membership edge after enumerating both sources. Duplicate
	// entries are ambiguous, even when they resolve to the same UID.
	member                                   account
	supplementary                            bool
	complete, dedicated, userGroupsQualified bool
}

type credential struct {
	subject         account
	generation      uint64
	active, smbOnly bool
}

type rights uint16

const (
	listDir rights = 1 << iota
	traverse
	createFile
	createDir
	removeChild
	readFile
	writeFile
	truncateFile
	basicAttributes
	editACL
	transferOwnership
	delegateAccess
	removeRoot
	executeFile
	renameChild // Effective rename within this directory, independent of create and remove.
)
const dirRights = listDir | traverse | createFile | createDir | removeChild | renameChild
const fileRights = readFile | writeFile | truncateFile | basicAttributes

// The owner supplies the held directory and mount identities. Lexical
// checks cannot establish mount safety or rule out symbolic links.
type aclLocation struct {
	mount, mountGeneration uint64
	root, rootGeneration   uint64
	canonicalPath          string
	pathGeneration         uint64
}

func (l aclLocation) valid() bool {
	return l.mount != 0 && l.mountGeneration != 0 && l.root != 0 && l.rootGeneration != 0 &&
		l.pathGeneration != 0 && l.canonicalPath != "/" && canonicalAbsolute(l.canonicalPath)
}

func canonicalAbsolute(p string) bool {
	const maxPathBytes = 4096 // Synthetic bound only.
	return len(p) <= maxPathBytes && path.IsAbs(p) &&
		utf8.ValidString(p) && strings.IndexFunc(p, unicode.IsControl) == -1 && path.Clean(p) == p
}

// The fixture owner supplies the expected profile separately from the
// observed root. Mode and inheritance are opaque normalized labels.
type aclProfile struct {
	revision                   uint64
	aclType, mode, inheritance string
}

func (p aclProfile) valid() bool {
	return p.revision != 0 && p.aclType == "nfsv4" &&
		validProfileLabel(p.mode) && validProfileLabel(p.inheritance)
}

func validProfileLabel(label string) bool {
	if len(label) == 0 || len(label) > 64 {
		return false
	}
	for _, c := range label {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// Effective non-recovery rights, including projected inheritance. The native
// collector must refuse unsupported ACL semantics and unrepresented grants.
type rootACL struct {
	profile                                     aclProfile
	location                                    aclLocation
	poolGUID, filesystemGUID, generation        uint64
	ownerUID, groupGID                          uint32
	root, childDirs, childFiles, other          rights
	complete, qualifiedNFSv4, creatorRestricted bool
}

type observation struct {
	user                                    account
	enabled, fileOnly, unprivileged, unique bool
	group                                   membership
	secretBinding                           credential
	acl                                     rootACL
}

// qualified checks the profile only. Grant review additionally requires
// the independent roster and complete ID history.
func (current observation) qualified() bool {
	u := current.user
	if !current.enabled || !current.fileOnly || !current.unprivileged ||
		!current.unique || !resolvedName(u.name) ||
		!localID(u.uid) || u.generation == 0 || u.sid.domain == [3]uint32{} || u.sid.rid == 0 {
		return false
	}
	c := current.secretBinding
	return c.active && c.smbOnly && c.generation != 0 && c.subject == u &&
		current.group.onlyMember(u) && current.acl.permitsGroup(current.group.gid)
}

// Name resolution and platform syntax belong to the collector. Refuse
// empty, padded or non-text results without canonicalizing distinct names.
func resolvedName(name string) bool {
	return name != "" && utf8.ValidString(name) && strings.TrimSpace(name) == name &&
		strings.IndexFunc(name, unicode.IsControl) == -1
}

func localID(id uint32) bool {
	return id != 0 && id != ^uint32(0)
}

func (g membership) onlyMember(u account) bool {
	if !g.complete || !g.dedicated || !g.userGroupsQualified || !resolvedName(g.group) ||
		!localID(g.gid) || !localID(g.primaryGID) || g.groupGeneration == 0 ||
		g.userGroupsGeneration == 0 || g.member != u {
		return false
	}
	if g.supplementary {
		return g.primaryGID != g.gid && g.primaryCount == 0 && g.supplementaryCount == 1
	}
	return g.primaryGID == g.gid && g.primaryCount == 1 && g.supplementaryCount == 0
}

func (a rootACL) permitsGroup(gid uint32) bool {
	return a.location.valid() && a.complete && a.profile.valid() && a.qualifiedNFSv4 && a.creatorRestricted &&
		a.poolGUID != 0 && a.filesystemGUID != 0 && a.generation != 0 &&
		a.ownerUID == 0 && a.groupGID == gid && a.other == 0 &&
		a.root == dirRights && a.childDirs == dirRights && a.childFiles == fileRights
}
