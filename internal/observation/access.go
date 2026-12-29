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
	r, err := m.access(ctx, s, false)
	if err != nil {
		return AccessPreview{}, err
	}
	return *r.Preview, nil
}

// Admission and freshness checks cover both lookups. A retained generation
// supplies only comparison facts. Only the current one may propose rights.
func (m *Manager) access(ctx context.Context, s AccessSelection, recheck bool) (AccessRecheck, error) {
	if s.Generation == "" || len(s.Generation) > 64 || s.User == "" || s.Group == "" || len(s.Dataset) > m.config.Limits.MaxFieldBytes {
		return AccessRecheck{}, ErrQuery
	}
	if err := ctx.Err(); err != nil {
		return AccessRecheck{}, err
	}
	select {
	case m.readers <- struct{}{}:
		defer func() { <-m.readers }()
	default:
		return AccessRecheck{}, ErrBusy
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	baseline, err := m.resolve(s.Generation)
	g := m.current
	if err != nil || (!recheck && baseline != g) {
		return AccessRecheck{}, ErrExpired
	}
	for _, section := range []int{identitySection, 2, 3} {
		f := m.freshness(g, section)
		if f.Status != inventory.OK || (baseline != g && m.freshness(baseline, section).Status != inventory.OK) {
			return AccessRecheck{}, ErrUnavailable
		}
		if f.Stale {
			return AccessRecheck{}, ErrExpired
		}
	}

	if recheck && (len(baseline.mounts.Records) == 0 || len(g.mounts.Records) == 0) {
		return AccessRecheck{}, ErrUnavailable
	}
	before, err := baseline.accessFacts(ctx, s)
	if err != nil {
		return AccessRecheck{}, err
	}
	if err = before.validateSelection(s); err != nil {
		return AccessRecheck{}, err
	}
	result := AccessRecheck{Selection: s, CurrentGeneration: g.id}
	current := before
	if baseline != g {
		current, err = g.accessFacts(ctx, s)
		if err != nil {
			return AccessRecheck{}, err
		}
		result.Changes = compareAccess(baseline, g, before, current)
		if len(result.Changes) > 0 {
			return result, nil
		}
		if err = current.validateSelection(s); err != nil {
			return AccessRecheck{}, err
		}
	}
	if s.Dataset != "" {
		current.propose()
	}
	result.Preview = &current
	return result, nil
}

func (p AccessPreview) validateSelection(s AccessSelection) error {
	u, group := p.User, p.Group
	if u.Name == "" || group.Name == "" || len(u.Blockers) != 0 || len(group.Blockers) != 0 || !slices.Contains(u.Candidates, s.Group) ||
		len(group.PrimaryMembers)+len(group.SupplementaryMembers) != 1 ||
		!(slices.Contains(group.PrimaryMembers, s.User) || slices.Contains(group.SupplementaryMembers, s.User)) {
		return ErrQuery
	}
	if s.Dataset != "" {
		if p.Dataset.Name == "" {
			return ErrQuery
		}
		if p.Pool.Name == "" {
			return ErrUnavailable
		}
	}
	return nil
}

// Keep partial observations for explaining a removed or ineligible selection.
func (g *generation) accessFacts(ctx context.Context, s AccessSelection) (AccessPreview, error) {
	p := AccessPreview{Generation: g.id}
	d := g.identities.directory
	for _, u := range d.Users {
		if u.Name == s.User {
			p.User = detachUser(u)
			break
		}
	}
	for _, group := range d.Groups {
		if group.Name == s.Group {
			p.Group = detachGroup(group)
			break
		}
	}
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
		return p, nil
	}
	pool, _, child := strings.Cut(p.Dataset.Name, "/")
	for _, v := range g.snapshot.Pools.Data {
		if v.Name == pool {
			p.Pool = v
			break
		}
	}
	if p.Pool.Name == "" {
		return p, nil
	}
	if !child {
		p.Blockers = append(p.Blockers, "A pool root cannot be shared. Choose a dedicated child filesystem.")
	}
	if p.Pool.Health != "ONLINE" {
		p.Blockers = append(p.Blockers, "The pool is not online and healthy. Resolve pool health before reviewing access.")
	}
	p.Mount, p.Blockers = g.mounts.inspect(s.Dataset, p.Blockers)
	return p, nil
}

func (p *AccessPreview) propose() {
	p.Pending = append(slices.Clone(p.User.Pending),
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
}
