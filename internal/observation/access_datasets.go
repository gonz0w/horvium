// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"strings"

	"github.com/gonz0w/horvium/internal/inventory"
)

type AccessDataset struct {
	inventory.Dataset
	Pool     inventory.Pool
	Mount    MountSummary
	Blockers []string
}

// Share the exact pool and mount checks with the selected preview.
func (t MountTable) datasetChecks(dataset, health string) (MountSummary, []string) {
	var blockers []string
	if !strings.Contains(dataset, "/") {
		blockers = append(blockers, "A pool root cannot be shared. Choose a dedicated child filesystem.")
	}
	if health != "ONLINE" {
		blockers = append(blockers, "The pool is not online and healthy. Resolve pool health before reviewing access.")
	}
	return t.inspect(dataset, blockers)
}

// AccessDatasets checks just the visible page. The picker has already
// validated the account pair against this explicit generation.
func (m *Manager) AccessDatasets(ctx context.Context, q Query) (Page[AccessDataset], error) {
	if q.Generation == "" {
		return Page[AccessDataset]{}, ErrQuery
	}
	page, err := m.Datasets(ctx, q)
	if err != nil {
		return Page[AccessDataset]{}, err
	}
	select {
	case m.readers <- struct{}{}:
		defer func() { <-m.readers }()
	default:
		return Page[AccessDataset]{}, ErrBusy
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	// Publication can advance between detaching the page and checking mounts.
	g := m.current
	if g == nil || g.id != q.Generation {
		return Page[AccessDataset]{}, ErrExpired
	}
	for _, section := range []int{identitySection, 2, 3} {
		f := m.freshness(g, section)
		if f.Status != inventory.OK {
			return Page[AccessDataset]{}, ErrUnavailable
		}
		if f.Stale {
			return Page[AccessDataset]{}, ErrExpired
		}
	}

	// Bound the index by page size rather than the total pool count.
	pools := make(map[string]inventory.Pool, len(page.Rows))
	for _, ds := range page.Rows {
		pool, _, _ := strings.Cut(ds.Name, "/")
		pools[pool] = inventory.Pool{}
	}
	for i, pool := range g.snapshot.Pools.Data {
		if i%256 == 0 && ctx.Err() != nil {
			return Page[AccessDataset]{}, ctx.Err()
		}
		if _, visible := pools[pool.Name]; visible {
			pools[pool.Name] = pool
		}
	}
	out := Page[AccessDataset]{Generation: page.Generation, Total: page.Total, Offset: page.Offset, More: page.More, Freshness: page.Freshness}
	for _, ds := range page.Rows {
		if err := ctx.Err(); err != nil {
			return Page[AccessDataset]{}, err
		}
		pool, _, _ := strings.Cut(ds.Name, "/")
		row := AccessDataset{Dataset: ds, Pool: pools[pool]}
		if row.Pool.Health == "" {
			row.Blockers = []string{"No matching pool was observed. Refresh the inventory before choosing this dataset."}
		} else {
			row.Mount, row.Blockers = g.mounts.datasetChecks(ds.Name, row.Pool.Health)
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}
