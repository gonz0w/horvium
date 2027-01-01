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

func TestAccessPreview(t *testing.T) {
	now := time.Now().UTC()
	ctx := context.Background()
	health := "ONLINE"
	unavailable := false
	m, err := NewWithSharing(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) {
		snap := sample(now, 1)
		snap.Pools.Data[0].Health = health
		snap.Datasets.Data = append(snap.Datasets.Data, inventory.Dataset{Name: "fixture", GUID: "3"})
		return snap, nil
	}), nil, func(context.Context) (sharing.LocalDirectory, error) {
		if unavailable {
			return sharing.LocalDirectory{}, ErrUnavailable
		}
		return sharing.ParseLocalDirectory("reader:*:1234:1234::/:/usr/sbin/nologin\nother:*:2222:2222::/:/usr/sbin/nologin\n", "staff:*:1234:\nfiles:*:3456:reader\nother:*:2222:\n")
	}, func(context.Context) (MountTable, error) { return testMountTable(), nil })
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	sel := AccessSelection{Generation: m.State().CurrentID, User: "reader", Group: "files", Dataset: "fixture/data-00000"}
	p, err := m.AccessPreview(ctx, sel)
	if err != nil || p.Generation != sel.Generation || p.User.UID != 1234 || p.Group.GID != 3456 || p.Pool.Name != "fixture" || p.Dataset.Name != sel.Dataset || len(p.Allowed) == 0 || len(p.Denied) == 0 || len(p.Blockers) != 0 || len(p.Pending) == 0 {
		t.Fatal("incomplete permission preview", p, err)
	}
	p.Group.SupplementaryMembers[0] = "other"
	picker := sel
	picker.Dataset = ""
	if pick, e := m.AccessPreview(ctx, picker); e != nil || pick.Group.SupplementaryMembers[0] != "reader" || len(pick.Allowed) > 0 {
		t.Fatal("picker or borrowed rows", e)
	}
	for _, bad := range []AccessSelection{{User: "reader", Group: "files", Dataset: sel.Dataset}, {sel.Generation, "other", "files", sel.Dataset}, {sel.Generation, "reader", "files", "fixture/data"}} {
		if _, e := m.AccessPreview(ctx, bad); !errors.Is(e, ErrQuery) {
			t.Fatal("inexact selection", bad, e)
		}
	}
	root := sel
	root.Dataset = "fixture"
	if p, e := m.AccessPreview(ctx, root); e != nil || len(p.Blockers) == 0 || len(p.Allowed)+len(p.Denied) > 0 {
		t.Fatal("root preview", e)
	}
	now = now.Add(2 * time.Minute)
	if _, e := m.AccessPreview(ctx, sel); !errors.Is(e, ErrExpired) {
		t.Fatal("stale selection", e)
	}
	health = "DEGRADED"
	m.collect(ctx)
	if _, e := m.AccessPreview(ctx, sel); !errors.Is(e, ErrExpired) {
		t.Fatal("superseded selection", e)
	}
	sel.Generation = m.State().CurrentID
	if p, e := m.AccessPreview(ctx, sel); e != nil || len(p.Blockers) == 0 || len(p.Allowed) > 0 {
		t.Fatal("degraded pool", e)
	}
	unavailable = true
	m.collect(ctx)
	sel.Generation = m.State().CurrentID
	if _, e := m.AccessPreview(ctx, sel); !errors.Is(e, ErrUnavailable) {
		t.Fatal("missing identity evidence", e)
	}
}

func TestAccessDatasetPage(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	m, err := NewWithSharing(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) {
		snap := sample(now, 1)
		snap.Pools.Data[0].Health = "DEGRADED"
		snap.Datasets.Data = append(snap.Datasets.Data, inventory.Dataset{Name: "fixture", GUID: "2"}, inventory.Dataset{Name: "other/data", GUID: "3"})
		return snap, nil
	}), nil, func(context.Context) (sharing.LocalDirectory, error) {
		return sharing.ParseLocalDirectory("reader:*:1201:2301::/:/usr/sbin/nologin\n", "files:*:2301:\n")
	}, func(context.Context) (MountTable, error) { return testMountTable(), nil })
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	q := Query{Generation: m.State().CurrentID, Limit: 1}
	page, err := m.AccessDatasets(ctx, q)
	if err != nil || len(page.Rows) != 1 || page.Rows[0].Name != "fixture" || page.Rows[0].Pool.Health != "DEGRADED" || len(page.Rows[0].Blockers) != 3 || page.Total != 3 || !page.More {
		t.Fatal("root and pool checks", page, err)
	}
	q.Filter = "data"
	q.Offset = 1
	page, err = m.AccessDatasets(ctx, q)
	if err != nil || len(page.Rows) != 1 || page.Rows[0].Name != "other/data" || page.Rows[0].Pool != (inventory.Pool{}) || len(page.Rows[0].Blockers) == 0 || page.More || page.Total != 2 {
		t.Fatal("missing pool", page, err)
	}
	m.collect(ctx)
	if page, e := m.AccessDatasets(ctx, q); !errors.Is(e, ErrExpired) || len(page.Rows) != 0 {
		t.Fatal("superseded picker", page, e)
	}
	q.Generation = m.State().CurrentID
	now = now.Add(2 * time.Minute)
	if _, e := m.AccessDatasets(ctx, q); !errors.Is(e, ErrExpired) {
		t.Fatal("stale picker", e)
	}
}
