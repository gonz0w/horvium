// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/sharing"
)

func TestAccessRecheck(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	snap := sample(now, 1)
	mounts := testMountTable()
	passwd := "reader:*:1201:2301::/:/usr/sbin/nologin\n"
	groups := "files:*:2301:\n"
	m, err := NewWithSharing(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) { return snap, nil }), nil, func(context.Context) (sharing.LocalDirectory, error) {
		return sharing.ParseLocalDirectory(passwd, groups)
	}, func(context.Context) (MountTable, error) { return mounts, nil })
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	s := AccessSelection{m.State().CurrentID, "reader", "files", "fixture/data-00000"}
	baseline := s
	unchanged := func() {
		t.Helper()
		r, e := m.AccessRecheck(ctx, s)
		if e != nil || r.Selection != s || r.CurrentGeneration != m.State().CurrentID || r.Preview == nil || r.Preview.Generation != r.CurrentGeneration || len(r.Changes) != 0 {
			t.Fatal("lost unchanged selection", r, e)
		}
	}
	unchanged()
	snap.Datasets.Data[0].Used++
	m.collect(ctx)
	unchanged()
	if _, err := m.AccessPreview(ctx, s); !errors.Is(err, ErrExpired) {
		t.Fatal("old normal preview accepted")
	}
	s.Generation = m.State().CurrentID
	passwd = "reader:*:2201:2301::/:/usr/sbin/nologin\n"
	snap.Datasets.Data[0].GUID = "342"
	mounts.Records[0].ReadOnly = true
	m.collect(ctx)
	r, e := m.AccessRecheck(ctx, s)
	if e != nil || r.Preview != nil || len(r.Changes) < 3 {
		t.Fatal("changed binding offered rights", r, e)
	}
	found := false
	for _, v := range r.Changes {
		if v.Field == "UID" && v.Before == "1201" && v.After == "2201" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing UID difference", r)
	}
	if _, e = m.AccessRecheck(ctx, baseline); !errors.Is(e, ErrExpired) {
		t.Fatal("expired baseline", e)
	}
	s.Generation = m.State().CurrentID
	groups += "files2:*:2345:reader\n"
	snap.Datasets.Data = nil
	m.collect(ctx)
	r, e = m.AccessRecheck(ctx, s)
	if e != nil || r.Preview != nil || len(r.Changes) < 2 {
		t.Fatal("missing dataset or group change", r, e)
	}
	now = now.Add(2 * time.Minute)
	if _, e = m.AccessRecheck(ctx, s); !errors.Is(e, ErrExpired) {
		t.Fatal("stale recheck", e)
	}
}

func TestAccessRecheckMissingBindingScope(t *testing.T) {
	before := AccessPreview{
		User:  sharing.LocalUser{Name: "reader", UID: 1001, PrimaryGID: 2001},
		Group: sharing.LocalGroup{Name: "files", GID: 3001},
	}
	for _, tc := range []struct {
		name    string
		current AccessPreview
		want    []AccessChange
	}{
		{"user", AccessPreview{Group: before.Group}, []AccessChange{{"User", "reader", "No longer observed"}, {"UID", "1001", "No longer observed"}, {"Primary GID", "2001", "No longer observed"}}},
		{"group", AccessPreview{User: before.User}, []AccessChange{{"Group", "files", "No longer observed"}, {"GID", "3001", "No longer observed"}}},
	} {
		before.Dataset.Name, tc.current.Dataset.Name = "vault/photos", "vault/photos"
		before.Pool.Name, tc.current.Pool.Name = "vault", "vault"
		g := &generation{}
		got := compareAccess(g, g, before, tc.current)
		if !slices.Equal(got, tc.want) {
			t.Errorf("missing %s changed unexpected bindings: %v", tc.name, got)
		}
	}
}
