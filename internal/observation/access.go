// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"slices"
	"strings"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/sharing"
)

type AccessSelection struct{ Generation, User, Group, Dataset string }

// AccessPreview describes intended policy only. It cannot authorize an ACL change.
type AccessPreview struct {
	Mount                              MountSummary
	Generation                         string
	User                               sharing.LocalUser
	Group                              sharing.LocalGroup
	Dataset                            inventory.Dataset
	Pool                               inventory.Pool
	Allowed, Denied, Blockers, Pending []string
}

// AccessPreview reads one current generation under one publication lock.
// An empty dataset validates the candidate for the Console's dataset picker.
// Inventory validation already guarantees distinct pool and dataset names and GUIDs.
func (m *Manager) AccessPreview(ctx context.Context, s AccessSelection) (AccessPreview, error) {
	if s.Generation == "" || len(s.Generation) > 64 || s.User == "" || s.Group == "" || len(s.Dataset) > m.config.Limits.MaxFieldBytes {
		return AccessPreview{}, ErrQuery
	}
	if err := ctx.Err(); err != nil {
		return AccessPreview{}, err
	}
	select {
	case m.readers <- struct{}{}:
		defer func() { <-m.readers }()
	default:
		return AccessPreview{}, ErrBusy
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	g, err := m.resolve(s.Generation)
	if err != nil || g != m.current {
		return AccessPreview{}, ErrExpired
	}
	for _, section := range []int{identitySection, 2, 3} {
		f := m.freshness(g, section)
		if f.Status != inventory.OK {
			return AccessPreview{}, ErrUnavailable
		}
		if f.Stale {
			return AccessPreview{}, ErrExpired
		}
	}
	d := g.identities.directory
	ui := slices.IndexFunc(d.Users, func(u sharing.LocalUser) bool { return u.Name == s.User })
	gi := slices.IndexFunc(d.Groups, func(v sharing.LocalGroup) bool { return v.Name == s.Group })
	if ui < 0 || gi < 0 {
		return AccessPreview{}, ErrQuery
	}
	u, group := d.Users[ui], d.Groups[gi]
	if len(u.Blockers) != 0 || len(group.Blockers) != 0 || !slices.Contains(u.Candidates, s.Group) ||
		len(group.PrimaryMembers)+len(group.SupplementaryMembers) != 1 ||
		!(slices.Contains(group.PrimaryMembers, s.User) || slices.Contains(group.SupplementaryMembers, s.User)) {
		return AccessPreview{}, ErrQuery
	}
	p := AccessPreview{Generation: g.id, User: detachUser(u), Group: detachGroup(group)}
	if s.Dataset == "" {
		return p, nil
	}
	for i, ds := range g.snapshot.Datasets.Data {
		if i%256 == 0 && ctx.Err() != nil {
			return AccessPreview{}, ctx.Err()
		}
		if ds.Name == s.Dataset {
			p.Dataset = ds
			break
		}
	}
	if p.Dataset.Name == "" {
		return AccessPreview{}, ErrQuery
	}
	pool, _, child := strings.Cut(p.Dataset.Name, "/")
	for _, v := range g.snapshot.Pools.Data {
		if v.Name == pool {
			p.Pool = v
			break
		}
	}
	if p.Pool.Name == "" {
		return AccessPreview{}, ErrUnavailable
	}
	if !child {
		p.Blockers = append(p.Blockers, "A pool root cannot be shared. Choose a dedicated child filesystem.")
	}
	if p.Pool.Health != "ONLINE" {
		p.Blockers = append(p.Blockers, "The pool is not online and healthy. Resolve pool health before reviewing access.")
	}
	p.Mount, p.Blockers = g.mounts.inspect(s.Dataset, p.Blockers)
	p.Pending = append(slices.Clone(u.Pending),
		"Confirm the pool is enrolled and the filesystem is dedicated, empty on first use, writable and outside system or management storage.",
		"Confirm the mounted filesystem identity and underlying directory. Rule out symbolic links, alternate access paths and overlapping exports.",
		"Verify root ownership, the effective NFSv4 ACL and inheritance, then confirm allowed and denied access with real clients.")
	if len(p.Blockers) == 0 {
		p.Allowed = []string{
			"List and traverse the root and child directories. Create, rename and remove children.",
			"Read, write and truncate files and update basic attributes. New files and directories inherit group access.",
		}
		p.Denied = []string{
			"Guest and other file identities have no access.",
			"The selected user cannot replace the root, take ownership, change ACLs or delegate access.",
			"No file execution, escape through links or access to snapshot views or unreviewed streams.",
		}
	}
	return p, nil
}
