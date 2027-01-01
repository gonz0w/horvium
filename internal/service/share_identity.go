// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"github.com/gonz0w/horvium/internal/sharing"
)

// LocalMatch describes a numeric ID in public local records only.
type LocalMatch struct {
	State string
	Name  string `json:",omitempty"`
}

type localNames map[uint32]LocalMatch

func (names localNames) add(id uint32, name string) {
	if _, exists := names[id]; exists {
		names[id] = LocalMatch{State: "ambiguous"}
		return
	}
	names[id] = LocalMatch{State: "matched", Name: name}
}

func (names localNames) lookup(id uint32) LocalMatch {
	if names == nil {
		return LocalMatch{State: "unavailable"}
	}
	if match, ok := names[id]; ok {
		return match
	}
	return LocalMatch{State: "missing"}
}

// The collector returns detached, sorted observations. Compare both full
// observations before attaching any names, even for a single matching ID.
func withLocalNames(ctx context.Context, collect func(context.Context) (sharing.LocalDirectory, error), inspect func() (ShareRootReport, error)) (ShareRootReport, error) {
	before, firstErr := collect(ctx)
	r, err := inspect()
	if err != nil {
		return ShareRootReport{}, err
	}
	after, lastErr := collect(ctx)
	if err := ctx.Err(); err != nil {
		return ShareRootReport{}, err
	}
	var users, groups localNames
	if firstErr == nil && lastErr == nil && reflect.DeepEqual(before, after) {
		users, groups = make(localNames, len(before.Users)), make(localNames, len(before.Groups))
		for _, u := range before.Users {
			users.add(u.UID, u.Name)
		}
		for _, g := range before.Groups {
			groups.add(g.GID, g.Name)
		}
	} else {
		r.Blockers = append(r.Blockers, "Local identity records changed or are unavailable. Check the local directory and repeat inspection.")
	}
	r.LocalOwner = users.lookup(r.OwnerUID)
	r.LocalGroup = groups.lookup(r.OwnerGID)
	for i := range r.ACL {
		entry := &r.ACL[i]
		if entry.ID == nil {
			continue
		}
		names := users
		if entry.Principal == "group" {
			names = groups
		}
		match := names.lookup(*entry.ID)
		entry.LocalIdentity = &match
		if match.State == "missing" || match.State == "ambiguous" {
			r.Blockers = append(r.Blockers, fmt.Sprintf("ACL entry %d local %s ID %d is %s. Review the local records before first use.", entry.Index, entry.Principal, *entry.ID, match.State))
		}
	}
	if users != nil {
		r.reviewCandidates(before)
	}
	return r, nil
}

// ShareCandidate is a local file account to compare with the preview.
type ShareCandidate struct {
	Name       string
	UID        uint32
	Membership string `json:",omitempty"`
}

// Use the same sole-member relationships as the preview. A named account
// and several dedicated groups can all refer to the same user.
func (r *ShareRootReport) reviewCandidates(dir sharing.LocalDirectory) {
	users := make(map[string]*ShareCandidate)
	groups := make(map[string]*ShareCandidate)
	for _, u := range dir.Users {
		if len(u.Blockers) != 0 || len(u.Candidates) == 0 {
			continue
		}
		account := &ShareCandidate{Name: u.Name, UID: u.UID}
		users[u.Name] = account
		for _, name := range u.Candidates {
			// Membership belongs to this group, not to the account shared
			// with direct user entries and other candidate groups.
			member := *account
			member.Membership = "supplementary"
			if name == u.PrimaryGroup {
				member.Membership = "primary"
			}
			groups[name] = &member
		}
	}

	var first *ShareACE
	for i := range r.ACL {
		entry := &r.ACL[i]
		if !entry.allowsBeyondReads {
			continue
		}
		switch entry.Principal {
		case "user", "group":
			// Missing and ambiguous names already have indexed blockers.
			if entry.LocalIdentity.State != "matched" {
				continue
			}
			if entry.Principal == "user" {
				entry.Candidate = users[entry.LocalIdentity.Name]
			} else {
				entry.Candidate = groups[entry.LocalIdentity.Name]
			}
		case "group@":
			// Children can have a different owning group.
			only := slices.Contains(entry.Flags, "inherit_only")
			if only || slices.Contains(entry.Flags, "file_inherit") || slices.Contains(entry.Flags, "directory_inherit") {
				r.Blockers = append(r.Blockers, fmt.Sprintf("ACL entry %d uses group@ inheritance. Verify the owning groups of children separately.", entry.Index))
			}
			if only {
				continue
			}
			entry.Candidate = groups[r.LocalGroup.Name]
		default:
			continue
		}
		if entry.Candidate == nil {
			r.Blockers = append(r.Blockers, fmt.Sprintf("ACL entry %d has no single local file account candidate. Review the account and group membership.", entry.Index))
		} else if first == nil {
			first = entry
		} else if entry.Candidate.UID != first.Candidate.UID {
			r.Blockers = append(r.Blockers, fmt.Sprintf("ACL entry %d points to a different local account than entry %d. Compare both with the permission preview.", entry.Index, first.Index))
		}
	}
}
