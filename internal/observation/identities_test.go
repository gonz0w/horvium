// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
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

func TestIdentityCandidateOrder(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	dir, err := sharing.ParseLocalDirectory(
		"adminuser:*:40:40::/:/bin/sh\nzoe:*:42:42::/:/usr/sbin/nologin\n",
		"accounts:*:40:\nphotos:*:41:zoe\nwork:*:42:\nfamily:*:43:zoe,adminuser\n")
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewWithIdentities(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) { return sample(now, 0), nil }), nil, func(context.Context) (sharing.LocalDirectory, error) { return dir, nil })
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	q := Query{Generation: m.State().CurrentID, Sort: "candidates", Limit: 1}
	users, err := m.Users(ctx, q)
	if err != nil || !users.More || users.Rows[0].Name != "zoe" {
		t.Fatal("user candidate order", users, err)
	}
	for i, name := range []string{"photos", "work", "accounts", "family"} {
		q.Offset = i
		groups, e := m.Groups(ctx, q)
		if e != nil || groups.Total != 4 || len(groups.Rows) != 1 || groups.Rows[0].Name != name {
			t.Fatal("group candidate order", groups, e)
		}
		b, _ := json.Marshal(groups.Rows[0])
		if strings.Contains(string(b), `"CandidateUser":"zoe"`) != (i < 2) || i >= 2 && strings.Contains(string(b), "CandidateUser") {
			t.Fatal(string(b))
		}
	}
	q.Offset, q.Descending, q.Filter = 0, true, "o"
	groups, err := m.Groups(ctx, q)
	if err != nil || groups.Total != 3 || groups.Rows[0].Name != "accounts" {
		t.Fatal("reverse filtered order", groups, err)
	}
	now = now.Add(2 * time.Minute)
	q.Descending, q.Filter, q.Limit = false, "", 10
	groups, err = m.Groups(ctx, q)
	b, _ := json.Marshal(groups.Rows)
	if err != nil || !groups.Freshness.Stale || groups.Rows[0].Name != "accounts" || strings.Contains(string(b), "CandidateUser") {
		t.Fatal("stale group candidates", groups, err)
	}
	users, err = m.Users(ctx, q)
	if err != nil || users.Rows[0].Name != "adminuser" || len(users.Rows[1].Candidates) != 0 {
		t.Fatal("stale user candidates", users, err)
	}
}

func TestIdentityCandidatesOnly(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	dir := sharing.LocalDirectory{
		Users: []sharing.LocalUser{
			{Name: "anna", UID: 300, Candidates: []string{"photos", "work"}},
			{Name: "zoe", UID: 100, Candidates: []string{"family"}},
			{Name: "blocked", UID: 200, Candidates: []string{"unsafe"}, Blockers: []string{"Local blocker"}},
			{Name: "admin", UID: 0},
		},
		Groups: []sharing.LocalGroup{
			{Name: "photos", GID: 20, PrimaryMembers: []string{"anna"}},
			{Name: "work", GID: 30, SupplementaryMembers: []string{"anna"}},
			{Name: "family", GID: 10, PrimaryMembers: []string{"zoe"}},
			{Name: "unsafe", GID: 40, PrimaryMembers: []string{"blocked"}},
			{Name: "accounts", GID: 50},
		},
	}
	reads := 0
	var unavailable bool
	m, err := NewWithIdentities(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) { return sample(now, 0), nil }), nil, func(context.Context) (sharing.LocalDirectory, error) {
		reads++
		if unavailable {
			return sharing.LocalDirectory{}, errors.New("directory unavailable")
		}
		return dir, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	id := m.State().CurrentID
	blocked := uint32(200)
	byID := Query{Generation: id, IdentityID: &blocked}
	if users, err := m.Users(ctx, byID); err != nil || users.Total != 1 || len(users.Rows) != 1 || users.Rows[0].Name != "blocked" {
		t.Fatal("numeric filter hid a blocked user", users, err)
	}
	if _, err := m.ValidateDatasetQuery(byID); !errors.Is(err, ErrQuery) {
		t.Fatal("dataset accepted identity ID", err)
	}
	if _, err := m.Pools(ctx, byID); !errors.Is(err, ErrQuery) {
		t.Fatal("pool accepted identity ID", err)
	}
	if _, err := m.Providers(ctx, byID); !errors.Is(err, ErrQuery) {
		t.Fatal("provider accepted identity ID", err)
	}
	q := Query{Generation: id, CandidatesOnly: true, Sort: "uid", Descending: true, Limit: 1}
	users, err := m.Users(ctx, q)
	if err != nil || users.Total != 2 || !users.More || len(users.Rows) != 1 || users.Rows[0].Name != "anna" {
		t.Fatal("candidate users before paging", users, err)
	}
	q.Offset = 1
	users, err = m.Users(ctx, q)
	if err != nil || users.Total != 2 || users.More || len(users.Rows) != 1 || users.Rows[0].Name != "zoe" {
		t.Fatal("second candidate user page", users, err)
	}
	q.Offset, q.Filter = 0, "ann"
	users, err = m.Users(ctx, q)
	if err != nil || users.Total != 1 || users.More || len(users.Rows) != 1 || users.Rows[0].Name != "anna" {
		t.Fatal("candidate user name filter", users, err)
	}
	q.Sort, q.Filter = "gid", "o"
	for offset, name := range []string{"work", "photos"} {
		q.Offset = offset
		groups, err := m.Groups(ctx, q)
		if err != nil || groups.Total != 2 || groups.More != (offset == 0) || len(groups.Rows) != 1 || groups.Rows[0].Name != name {
			t.Fatal("candidate groups before paging", groups, err)
		}
	}
	q.Filter = "missing"
	groups, err := m.Groups(ctx, q)
	if err != nil || groups.Total != 0 || groups.More || len(groups.Rows) != 0 || groups.Freshness.Stale {
		t.Fatal("empty candidate search", groups, err)
	}
	q = Query{Generation: id, CandidatesOnly: true}
	if _, err := m.Datasets(ctx, q); !errors.Is(err, ErrQuery) {
		t.Fatal("datasets accepted candidate filter", err)
	}
	if _, err := m.Pools(ctx, q); !errors.Is(err, ErrQuery) {
		t.Fatal("pools accepted candidate filter", err)
	}
	if _, err := m.Providers(ctx, q); !errors.Is(err, ErrQuery) {
		t.Fatal("providers accepted candidate filter", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := m.Users(cancelled, q); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled candidate query", err)
	}
	if reads != 1 {
		t.Fatal("candidate queries triggered collection", reads)
	}
	checkWithheld := func(label string, status inventory.Status) {
		t.Helper()
		for _, sort := range []string{"name", "candidates"} {
			q.Sort = sort
			users, err := m.Users(ctx, q)
			if err != nil || users.Generation != q.Generation || !users.Freshness.Stale || users.Freshness.Status != status || users.Total != 0 || users.More || len(users.Rows) != 0 {
				t.Fatal(label, "users", users, err)
			}
			groups, err := m.Groups(ctx, q)
			if err != nil || groups.Generation != q.Generation || !groups.Freshness.Stale || groups.Freshness.Status != status || groups.Total != 0 || groups.More || len(groups.Rows) != 0 {
				t.Fatal(label, "groups", groups, err)
			}
		}
	}
	now = now.Add(2 * time.Minute)
	checkWithheld("expired observation", inventory.OK)
	m.collect(ctx)
	checkWithheld("superseded observation", inventory.OK)
	unavailable = true
	m.collect(ctx)
	q.Generation = m.State().CurrentID
	checkWithheld("unavailable observation", inventory.Unavailable)
}
