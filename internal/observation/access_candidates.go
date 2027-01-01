// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/gonz0w/horvium/internal/inventory"
)

const AccessCandidatePageSize = 50

type AccessCandidate struct {
	User, Group, PrimaryGroup string
	UID, GID, PrimaryGID      uint32
	Primary                   bool
}

type CandidateQuery struct {
	UID, GID, PrimaryGID *uint32
	Membership           string
	Filter               string
	Offset               int
	ExactName            bool
}

func (q CandidateQuery) ValidMembership() bool {
	return q.Membership == "" || q.Membership == "primary" || q.Membership == "supplementary"
}

func (q CandidateQuery) matches(name string) bool {
	if q.ExactName && q.Filter != "" {
		return name == q.Filter
	}
	return strings.Contains(name, q.Filter)
}

type AccessCandidatePage struct {
	Dataset AccessDataset
	Rows    []AccessCandidate
	Total   int
	More    bool
}

// AccessCandidates lists observed candidate pairs for one exact dataset. The
// chosen pair still requires AccessPreview validation before proposing rights.
func (m *Manager) AccessCandidates(ctx context.Context, generation, datasetGUID string, q CandidateQuery) (AccessCandidatePage, error) {
	offset := q.Offset
	_, err := m.query(Query{Generation: generation, Filter: q.Filter, Offset: offset, Limit: AccessCandidatePageSize})
	if err != nil || !q.ValidMembership() || generation == "" || datasetGUID == "" || len(datasetGUID) > m.config.Limits.MaxFieldBytes {
		return AccessCandidatePage{}, ErrQuery
	}
	if err := ctx.Err(); err != nil {
		return AccessCandidatePage{}, err
	}
	select {
	case m.readers <- struct{}{}:
		defer func() { <-m.readers }()
	default:
		return AccessCandidatePage{}, ErrBusy
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	g, err := m.resolve(generation)
	if err != nil || g != m.current {
		return AccessCandidatePage{}, ErrExpired
	}
	fresh := func() error {
		for _, section := range []int{identitySection, 2, 3} {
			f := m.freshness(g, section)
			if f.Status != inventory.OK {
				return ErrUnavailable
			}
			if f.Stale {
				return ErrExpired
			}
		}
		return nil
	}
	if err := fresh(); err != nil {
		return AccessCandidatePage{}, err
	}
	var dataset inventory.Dataset
	for i, d := range g.snapshot.Datasets.Data {
		if i%256 == 0 && ctx.Err() != nil {
			return AccessCandidatePage{}, ctx.Err()
		}
		if d.GUID == datasetGUID {
			dataset = d
			break
		}
	}
	if dataset.Name == "" {
		return AccessCandidatePage{}, ErrQuery
	}
	poolName, _, _ := strings.Cut(dataset.Name, "/")
	checked := AccessDataset{Dataset: dataset}
	for i, pool := range g.snapshot.Pools.Data {
		if i%256 == 0 && ctx.Err() != nil {
			return AccessCandidatePage{}, ctx.Err()
		}
		if pool.Name == poolName {
			checked.Pool = pool
			break
		}
	}
	if checked.Pool.Health == "" {
		return AccessCandidatePage{}, ErrUnavailable
	}
	checked.Mount, checked.Blockers = g.mounts.datasetChecks(dataset.Name, checked.Pool.Health)
	// The public directory bounds this index and the matching group indices.
	users := g.identities.directory.Users
	userIndex := make(map[string]int, len(users))
	for i, user := range users {
		if i%256 == 0 && ctx.Err() != nil {
			return AccessCandidatePage{}, ctx.Err()
		}
		if len(user.Blockers) == 0 {
			userIndex[user.Name] = i
		}
	}
	groups := g.identities.groups
	indices := make([]int, 0, len(groups))
	for i, group := range groups {
		if i%256 == 0 && ctx.Err() != nil {
			return AccessCandidatePage{}, ctx.Err()
		}
		primary := len(group.PrimaryMembers) == 1
		if q.Membership != "" && (q.Membership == "primary") != primary {
			continue
		}
		user, known := userIndex[group.CandidateUser]
		if !known || (q.GID != nil && group.GID != *q.GID) {
			continue
		}
		if (q.UID != nil && users[user].UID != *q.UID) || (q.PrimaryGID != nil && users[user].PrimaryGID != *q.PrimaryGID) {
			continue
		}
		if group.CandidateUser != "" && (q.matches(group.Name) || q.matches(group.CandidateUser)) {
			indices = append(indices, i)
		}
	}
	slices.SortFunc(indices, func(a, b int) int { return cmp.Compare(groups[a].Name, groups[b].Name) })
	if err := ctx.Err(); err != nil {
		return AccessCandidatePage{}, err
	}
	if err := fresh(); err != nil {
		return AccessCandidatePage{}, err
	}
	page := AccessCandidatePage{Dataset: checked, Total: len(indices), Rows: make([]AccessCandidate, 0)}
	if offset >= len(indices) {
		return page, nil
	}
	end := offset + min(AccessCandidatePageSize, len(indices)-offset)
	page.More = end < len(indices)
	for _, i := range indices[offset:end] {
		group := groups[i]
		user := users[userIndex[group.CandidateUser]]
		page.Rows = append(page.Rows, AccessCandidate{
			User: group.CandidateUser, Group: group.Name,
			UID: user.UID, GID: group.GID,
			PrimaryGroup: user.PrimaryGroup, PrimaryGID: user.PrimaryGID,
			Primary: len(group.PrimaryMembers) == 1,
		})
	}
	return page, nil
}
