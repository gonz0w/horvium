// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"cmp"
	"context"
	"slices"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/sharing"
)

// Local identities share the generation cursor but are outside the four
// helper sections and never change storage completeness.
const identitySection = 4

type identitySource func(context.Context) (sharing.LocalDirectory, error)

// GroupRow links a group inventory result to its permission preview.
// Keep the reverse lookup out of raw directory records and access previews.
type GroupRow struct {
	sharing.LocalGroup
	CandidateUser string `json:",omitempty"`
}

type identityObservation struct {
	groups    []GroupRow
	directory sharing.LocalDirectory
	state     Freshness
}

// NewWithIdentities collects a bounded public directory on the same worker,
// without extending the privileged helper protocol.
func NewWithIdentities(c Config, s Source, observer func(Result), collect identitySource) (*Manager, error) {
	m, err := NewObserved(c, s, observer)
	if err != nil {
		return nil, err
	}
	m.identities = collect
	return m, nil
}

func detachUser(u sharing.LocalUser) sharing.LocalUser {
	u.Supplementary = slices.Clone(u.Supplementary)
	u.Candidates = slices.Clone(u.Candidates)
	u.Blockers = slices.Clone(u.Blockers)
	u.Pending = slices.Clone(u.Pending)
	return u
}
func detachGroup(g sharing.LocalGroup) sharing.LocalGroup {
	g.PrimaryMembers = slices.Clone(g.PrimaryMembers)
	g.SupplementaryMembers = slices.Clone(g.SupplementaryMembers)
	g.Blockers = slices.Clone(g.Blockers)
	return g
}

func soleMember(group sharing.LocalGroup) string {
	if len(group.PrimaryMembers)+len(group.SupplementaryMembers) != 1 {
		return ""
	}
	if len(group.PrimaryMembers) == 1 {
		return group.PrimaryMembers[0]
	}
	return group.SupplementaryMembers[0]
}

func (m *Manager) observeIdentities(ctx context.Context) identityObservation {
	f := Freshness{StartedAt: m.now().UTC(), Status: inventory.Unavailable}
	d, err := m.identities(ctx)
	f.FinishedAt = m.now().UTC()
	if err != nil {
		return identityObservation{state: f}
	}
	f.Status = inventory.OK
	f.LastSuccessfulAt = f.FinishedAt
	d.Users = slices.Clone(d.Users)
	for i, v := range d.Users {
		d.Users[i] = detachUser(v)
	}
	d.Groups = slices.Clone(d.Groups)
	for i, v := range d.Groups {
		d.Groups[i] = detachGroup(v)
	}
	// Build the reverse lookup once per generation. Only the directory parser's
	// candidate pairs can qualify, even when a group has a single member.
	candidates := make(map[string]string)
	for _, user := range d.Users {
		if len(user.Blockers) == 0 {
			for _, name := range user.Candidates {
				candidates[name] = user.Name
			}
		}
	}
	groups := make([]GroupRow, len(d.Groups))
	for i, group := range d.Groups {
		groups[i].LocalGroup = group
		user := candidates[group.Name]
		if user != "" && len(group.Blockers) == 0 && soleMember(group) == user {
			groups[i].CandidateUser = user
		}
	}
	return identityObservation{directory: d, groups: groups, state: f}
}

func (m *Manager) Users(ctx context.Context, q Query) (Page[sharing.LocalUser], error) {
	q, err := m.query(q)
	if err != nil || (q.Sort != "name" && q.Sort != "uid" && q.Sort != "candidates") {
		return Page[sharing.LocalUser]{}, ErrQuery
	}
	compare := func(a, b sharing.LocalUser) int {
		if q.Sort == "candidates" {
			return candidateOrder(len(a.Candidates) > 0, len(b.Candidates) > 0, a.Name, b.Name)
		}
		if q.Sort == "uid" && a.UID != b.UID {
			return cmp.Compare(a.UID, b.UID)
		}
		return cmp.Compare(a.Name, b.Name)
	}
	out, err := page(ctx, m, q, identitySection, func(g *generation) []sharing.LocalUser { return g.identities.directory.Users }, func(u sharing.LocalUser) string { return u.Name }, compare, detachUser, func(u sharing.LocalUser) bool {
		return (q.IdentityID == nil || u.UID == *q.IdentityID) &&
			(!q.CandidatesOnly || len(u.Blockers) == 0 && len(u.Candidates) > 0)
	})
	if out.Freshness.Stale {
		for i := range out.Rows {
			u := &out.Rows[i]
			u.Candidates = nil
			u.Pending = append(u.Pending, "Local identity checks are stale")
		}
	}
	return out, err
}

func candidateOrder(a, b bool, nameA, nameB string) int {
	if a == b {
		return cmp.Compare(nameA, nameB)
	}
	if a {
		return -1
	}
	return 1
}

func (m *Manager) Groups(ctx context.Context, q Query) (Page[GroupRow], error) {
	q, err := m.query(q)
	if err != nil || (q.Sort != "name" && q.Sort != "gid" && q.Sort != "candidates") {
		return Page[GroupRow]{}, ErrQuery
	}
	compare := func(a, b GroupRow) int {
		if q.Sort == "candidates" {
			return candidateOrder(a.CandidateUser != "", b.CandidateUser != "", a.Name, b.Name)
		}
		if q.Sort == "gid" && a.GID != b.GID {
			return cmp.Compare(a.GID, b.GID)
		}
		return cmp.Compare(a.Name, b.Name)
	}
	out, err := page(ctx, m, q, identitySection, func(g *generation) []GroupRow { return g.identities.groups }, func(g GroupRow) string { return g.Name }, compare, func(g GroupRow) GroupRow {
		g.LocalGroup = detachGroup(g.LocalGroup)
		return g
	}, func(g GroupRow) bool {
		return (q.IdentityID == nil || g.GID == *q.IdentityID) &&
			(!q.CandidatesOnly || g.CandidateUser != "")
	})
	if out.Freshness.Stale {
		for i := range out.Rows {
			out.Rows[i].CandidateUser = ""
		}
	}
	return out, err
}
