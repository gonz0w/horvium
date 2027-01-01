// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"fmt"
	"slices"
)

// ShareACE is one ordered NFSv4 access control entry, not an effective decision.
type ShareACE struct {
	Index             int
	Principal         string
	ID                *uint32         `json:",omitempty"`
	LocalIdentity     *LocalMatch     `json:",omitempty"`
	Candidate         *ShareCandidate `json:",omitempty"`
	Type              string
	Rights, Flags     []string
	allowsBeyondReads bool
}

// FreeBSD 15 sys/sys/acl.h, struct acl_entry. This value stays local.
type rootACE struct {
	Tag, ID, Perm uint32
	Type, Flags   uint16
}

// Directory rights and inheritance flags from FreeBSD 15 sys/sys/acl.h.
// Preserve the distinction between data rights and metadata reads.
type aclBit struct {
	bit  uint32
	name string
}

const (
	maxRootEntries   = 254
	executeRight     = 0x0001
	deleteRight      = 0x0800
	writeACL         = 0x2000
	writeOwner       = 0x4000
	fileInherit      = 0x01
	directoryInherit = 0x02
	inheritOnly      = 0x08
)

var rootRights = []aclBit{
	{executeRight, "execute"}, {0x0008, "list_directory"}, {0x0010, "add_file"}, {0x0020, "add_subdirectory"},
	{0x0040, "read_named_attributes"}, {0x0080, "write_named_attributes"}, {0x0100, "delete_child"},
	{0x0200, "read_attributes"}, {0x0400, "write_attributes"}, {deleteRight, "delete"}, {0x1000, "read_acl"},
	{writeACL, "write_acl"}, {writeOwner, "write_owner"}, {0x8000, "synchronize"},
}
var rootFlags = []aclBit{
	{fileInherit, "file_inherit"}, {directoryInherit, "directory_inherit"}, {0x04, "no_propagate_inherit"},
	{inheritOnly, "inherit_only"}, {0x10, "successful_access"}, {0x20, "failed_access"}, {0x80, "inherited"},
}

func aclLabels(bits uint32, known []aclBit) ([]string, bool) {
	labels := []string{}
	for _, v := range known {
		if bits&v.bit != 0 {
			labels = append(labels, v.name)
			bits &^= v.bit
		}
	}
	return labels, bits == 0
}

func describeACL(entries []rootACE) ([]ShareACE, []string, error) {
	if len(entries) == 0 || len(entries) > maxRootEntries {
		return nil, nil, errRootACL
	}
	rows := make([]ShareACE, len(entries))
	var blockers []string
	for i, raw := range entries {
		row := &rows[i]
		row.Index = i + 1
		switch raw.Tag {
		case 1:
			row.Principal = "owner@"
		case 2:
			row.Principal = "user"
			row.ID = &raw.ID
		case 4:
			row.Principal = "group@"
		case 8:
			row.Principal = "group"
			row.ID = &raw.ID
		case 64:
			row.Principal = "everyone@"
		default:
			return nil, nil, errRootACL
		}
		if (row.ID == nil) != (raw.ID == ^uint32(0)) {
			return nil, nil, errRootACL
		}
		switch raw.Type {
		case 0x100:
			row.Type = "allow"
		case 0x200:
			row.Type = "deny"
		case 0x400:
			row.Type = "audit"
		case 0x800:
			row.Type = "alarm"
		default:
			return nil, nil, errRootACL
		}
		var ok bool
		row.Rights, ok = aclLabels(raw.Perm, rootRights)
		if !ok {
			return nil, nil, errRootACL
		}
		row.Flags, ok = aclLabels(uint32(raw.Flags), rootFlags)
		if !ok {
			return nil, nil, errRootACL
		}

		// Flag entries for review, without treating ACL order or inheritance
		// as proof of what any particular client can do.
		if row.Type != "allow" {
			continue
		}
		const ancillaryReads = 0x0040 | 0x0200 | 0x1000 | 0x8000
		row.allowsBeyondReads = raw.Perm&^ancillaryReads != 0
		// Deleting a child and traversing a directory are expected. Check
		// separately for deletion of the root and execution on child files.
		if raw.Perm&deleteRight != 0 && row.Principal != "owner@" && raw.Flags&inheritOnly == 0 {
			blockers = append(blockers, fmt.Sprintf("ACL entry %d lists delete on the share root for a non-owner principal. Review root protection separately from delete_child.", row.Index))
		}
		if raw.Perm&executeRight != 0 && raw.Flags&fileInherit != 0 {
			blockers = append(blockers, fmt.Sprintf("ACL entry %d lists execute with file_inherit. Verify that child files cannot be executed through the share.", row.Index))
		}
		// Children can have a different owning group. This finding depends
		// only on the ACL, even when local names cannot be resolved.
		if row.Principal == "group@" && row.allowsBeyondReads && raw.Flags&(fileInherit|directoryInherit|inheritOnly) != 0 {
			blockers = append(blockers, fmt.Sprintf("ACL entry %d uses group@ inheritance. Verify the owning groups of children separately.", row.Index))
		}
		if row.Principal == "everyone@" && row.allowsBeyondReads {
			blockers = append(blockers, fmt.Sprintf("ACL entry %d lists broad rights for everyone@. Review its scope and inheritance.", row.Index))
		}
		if raw.Perm&(writeACL|writeOwner) != 0 && (row.Principal != "owner@" || raw.Flags&(fileInherit|directoryInherit) != 0) {
			blockers = append(blockers, fmt.Sprintf("ACL entry %d lists ACL or ownership changes for a non-owner or inheriting principal. Review its scope.", row.Index))
		}
	}
	return rows, blockers, nil
}

func inspectContents(nfs4 bool, read func() ([]rootACE, error), empty func() (bool, error)) (bool, []rootACE, error) {
	if !nfs4 {
		clear, err := empty()
		return clear, nil, err
	}
	before, err := read()
	if err != nil || len(before) == 0 || len(before) > maxRootEntries {
		return false, nil, errRootACL
	}
	before = slices.Clone(before)
	clear, err := empty()
	if err != nil {
		return false, nil, errRootRead
	}
	after, err := read()
	if err != nil || !slices.Equal(before, after) {
		return false, nil, errRootACL
	}
	return clear, before, nil
}
