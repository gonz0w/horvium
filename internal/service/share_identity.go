// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"
	"fmt"
	"reflect"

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
	return r, nil
}
