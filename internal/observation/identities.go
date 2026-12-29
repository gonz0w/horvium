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
type identityObservation struct {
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
	return identityObservation{directory: d, state: f}
}

func (m *Manager) Users(ctx context.Context, q Query) (Page[sharing.LocalUser], error) {
	q, err := m.query(q)
	if err != nil || (q.Sort != "name" && q.Sort != "uid") {
		return Page[sharing.LocalUser]{}, ErrQuery
	}
	compare := func(a, b sharing.LocalUser) int {
		if q.Sort == "uid" && a.UID != b.UID {
			return cmp.Compare(a.UID, b.UID)
		}
		return cmp.Compare(a.Name, b.Name)
	}
	out, err := page(ctx, m, q, identitySection, func(g *generation) []sharing.LocalUser { return g.identities.directory.Users }, func(u sharing.LocalUser) string { return u.Name }, compare, detachUser)
	if out.Freshness.Stale {
		for i := range out.Rows {
			u := &out.Rows[i]
			u.Candidates = nil
			u.Pending = append(u.Pending, "Local identity checks are stale")
		}
	}
	return out, err
}

func (m *Manager) Groups(ctx context.Context, q Query) (Page[sharing.LocalGroup], error) {
	q, err := m.query(q)
	if err != nil || (q.Sort != "name" && q.Sort != "gid") {
		return Page[sharing.LocalGroup]{}, ErrQuery
	}
	compare := func(a, b sharing.LocalGroup) int {
		if q.Sort == "gid" && a.GID != b.GID {
			return cmp.Compare(a.GID, b.GID)
		}
		return cmp.Compare(a.Name, b.Name)
	}
	return page(ctx, m, q, identitySection, func(g *generation) []sharing.LocalGroup { return g.identities.directory.Groups }, func(g sharing.LocalGroup) string { return g.Name }, compare, detachGroup)
}
