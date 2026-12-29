// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/sharing"
)

func TestLocalDirectoryGenerations(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	dir := sharing.LocalDirectory{
		Users:  []sharing.LocalUser{{Name: "anna", UID: 101, Candidates: []string{"staff"}}, {Name: "bob", UID: 99}},
		Groups: []sharing.LocalGroup{{Name: "staff", GID: 200, PrimaryMembers: []string{"anna"}}},
	}
	var fail bool
	m, err := NewWithIdentities(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) { return sample(now, 0), nil }), nil, func(context.Context) (sharing.LocalDirectory, error) {
		if fail {
			return dir, errors.New("source unavailable")
		}
		return dir, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	first := m.State().CurrentID
	users, err := m.Users(ctx, Query{Sort: "uid", Limit: 1})
	if err != nil || !users.More || users.Rows[0].Name != "bob" || users.Generation != first {
		t.Fatal("numeric order", err)
	}
	groups, err := m.Groups(ctx, Query{Generation: first, Filter: "sta"})
	if err != nil || len(groups.Rows) != 1 {
		t.Fatal("group filter")
	}
	groups.Rows[0].PrimaryMembers[0] = "mutated"
	dir.Groups[0].PrimaryMembers[0] = "changed"
	groups, _ = m.Groups(ctx, Query{})
	if groups.Rows[0].PrimaryMembers[0] != "anna" {
		t.Fatal("borrowed group rows")
	}
	users, _ = m.Users(ctx, Query{})
	if len(users.Rows[0].Candidates) != 1 {
		t.Fatal("missing local candidate")
	}
	users.Rows[0].Candidates[0] = "mutated"
	users, _ = m.Users(ctx, Query{})
	if users.Rows[0].Candidates[0] != "staff" {
		t.Fatal("borrowed user evidence")
	}
	now = now.Add(2 * time.Minute)
	users, _ = m.Users(ctx, Query{})
	if !users.Freshness.Stale || len(users.Rows[0].Candidates) != 0 {
		t.Fatal("stale candidate")
	}
	fail = true
	m.collect(ctx)
	users, err = m.Users(ctx, Query{})
	if err != nil || users.Freshness.Status != inventory.Unavailable || len(users.Rows) != 0 || m.State().Pools.Status != inventory.OK {
		t.Fatal("identity failure mixed with storage", err)
	}
	if _, err = m.Groups(ctx, Query{Sort: "uid"}); !errors.Is(err, ErrQuery) {
		t.Fatal("invalid sort")
	}
	m.collect(ctx)
	if _, err = m.Users(ctx, Query{Generation: first}); !errors.Is(err, ErrExpired) {
		t.Fatal("expired generation")
	}
}
