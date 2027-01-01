// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/sharing"
)

func TestAccessCandidates(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	dir := sharing.LocalDirectory{Users: []sharing.LocalUser{{Name: "reader", UID: 1201, PrimaryGID: 2000, PrimaryGroup: "files-00"}, {Name: "writer", UID: 1202, PrimaryGID: 2100, Candidates: []string{"writer-files"}}, {Name: "blocked", UID: 1203, Candidates: []string{"unsafe"}, Blockers: []string{"Local blocker"}}}}
	// Supply reverse order to exercise ordering independently of collection order.
	for i := 54; i >= 0; i-- {
		name := fmt.Sprintf("files-%02d", i)
		dir.Users[0].Candidates = append(dir.Users[0].Candidates, name)
		dir.Groups = append(dir.Groups, sharing.LocalGroup{Name: name, GID: uint32(2000 + i), PrimaryMembers: []string{"reader"}})
	}
	dir.Groups = append(dir.Groups, sharing.LocalGroup{Name: "writer-files", GID: 3000, SupplementaryMembers: []string{"writer"}}, sharing.LocalGroup{Name: "unsafe", GID: 3001, PrimaryMembers: []string{"blocked"}}, sharing.LocalGroup{Name: "unclaimed", GID: 3002, PrimaryMembers: []string{"reader"}})
	reads := 0
	m, err := NewWithIdentities(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) { return sample(now, 1), nil }), nil, func(context.Context) (sharing.LocalDirectory, error) {
		reads++
		return dir, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	id := m.State().CurrentID
	page, err := m.AccessCandidates(ctx, id, "1", CandidateQuery{})
	if err != nil || page.Dataset.Name != "fixture/data-00000" || page.Dataset.GUID != "1" || page.Total != 56 || len(page.Rows) != 50 || !page.More || page.Rows[0].Group != "files-00" || page.Rows[49].Group != "files-49" || page.Rows[0].UID != 1201 || page.Rows[0].GID != 2000 || !page.Rows[0].Primary {
		t.Fatal("first candidate page", page, err)
	}
	reader, writer, blocked, last, primary := uint32(1201), uint32(1202), uint32(1203), uint32(2054), uint32(2100)
	readerPrimary, dedicated := uint32(2000), uint32(3000)
	for _, tc := range []struct {
		query       CandidateQuery
		total, rows int
		first       string
	}{
		{CandidateQuery{UID: &reader, Offset: 50}, 55, 5, "files-50"},
		{CandidateQuery{UID: &reader, GID: &last}, 1, 1, "files-54"},
		{CandidateQuery{UID: &writer, GID: &last}, 0, 0, ""},
		{CandidateQuery{GID: &primary}, 0, 0, ""},
		{CandidateQuery{PrimaryGID: &primary}, 1, 1, "writer-files"},
		{CandidateQuery{PrimaryGID: &primary, UID: &writer, GID: &dedicated, Membership: "supplementary"}, 1, 1, "writer-files"},
		{CandidateQuery{PrimaryGID: &dedicated, GID: &dedicated}, 0, 0, ""},
		{CandidateQuery{PrimaryGID: &readerPrimary, Offset: 50}, 55, 5, "files-50"},
		{CandidateQuery{UID: &blocked}, 0, 0, ""},
		{CandidateQuery{Membership: "primary", Offset: 50}, 55, 5, "files-50"},
		{CandidateQuery{Membership: "supplementary", Filter: "files"}, 1, 1, "writer-files"},
		{CandidateQuery{Membership: "supplementary", Filter: "reader", ExactName: true}, 0, 0, ""},
	} {
		got, err := m.AccessCandidates(ctx, id, "1", tc.query)
		if err != nil || got.Total != tc.total || len(got.Rows) != tc.rows || got.More || (tc.rows > 0 && got.Rows[0].Group != tc.first) {
			t.Fatal("membership filter", tc.query, got, err)
		}
	}
	if _, err := m.AccessCandidates(ctx, id, "1", CandidateQuery{Membership: "unknown"}); !errors.Is(err, ErrQuery) {
		t.Fatal("invalid membership", err)
	}
	page.Rows[0].User = "mutated"
	page, err = m.AccessCandidates(ctx, id, "1", CandidateQuery{Offset: 50})
	if err != nil || page.Total != 56 || len(page.Rows) != 6 || page.More || page.Rows[0].Group != "files-50" || page.Rows[5].User != "writer" || page.Rows[5].GID != 3000 || page.Rows[5].Primary {
		t.Fatal("second candidate page", page, err)
	}
	if page.Rows[0].PrimaryGroup != "files-00" || page.Rows[0].PrimaryGID != 2000 ||
		page.Rows[5].PrimaryGroup != "" || page.Rows[5].PrimaryGID != 2100 {
		t.Fatal("primary group context lost across users", page.Rows)
	}
	for _, tc := range []struct {
		filter string
		total  int
	}{{"reader", 55}, {"writer", 1}, {"files-05", 1}, {"Writer", 0}, {"unsafe", 0}, {"unclaimed", 0}, {"missing", 0}} {
		page, err := m.AccessCandidates(ctx, id, "1", CandidateQuery{Filter: tc.filter})
		if err != nil || page.Total != tc.total || (len(page.Rows) > 0 && page.Rows[0].User == "mutated") {
			t.Fatal("candidate search", tc.filter, page, err)
		}
	}
	for filter, total := range map[string]int{"": 56, "reader": 55, "read": 0, "Reader": 0, "files-54": 1, "files": 0, "unsafe": 0} {
		page, err := m.AccessCandidates(ctx, id, "1", CandidateQuery{Filter: filter, ExactName: true})
		if err != nil || page.Total != total || len(page.Rows) != min(total, AccessCandidatePageSize) {
			t.Fatal("exact candidate search", filter, page, err)
		}
	}
	page, err = m.AccessCandidates(ctx, id, "1", CandidateQuery{Filter: "reader", Offset: 100})
	if err != nil || page.Total != 55 || len(page.Rows) != 0 || page.More || reads != 1 {
		t.Fatal("out of range page or collection", page, err, reads)
	}
}

func TestAccessCandidatesWithholding(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	unavailable, missingPool, unavailablePools, unavailableDatasets := false, false, false, false
	m, err := NewWithIdentities(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) {
		snap := sample(now, 1)
		snap.Pools.Data[0].Health = "DEGRADED"
		snap.Datasets.Data = append(snap.Datasets.Data, inventory.Dataset{Name: "fixture", GUID: "2"})
		if missingPool {
			snap.Pools.Data = nil
		}
		if unavailablePools {
			snap.Pools.Status, snap.Pools.Data = inventory.Unavailable, nil
		}
		if unavailableDatasets {
			snap.Datasets.Status, snap.Datasets.Data = inventory.Unavailable, nil
		}
		return snap, nil
	}), nil, func(context.Context) (sharing.LocalDirectory, error) {
		if unavailable {
			return sharing.LocalDirectory{}, ErrUnavailable
		}
		return sharing.ParseLocalDirectory("reader:*:1201:2301::/:/usr/sbin/nologin\n", "files:*:2301:\n")
	})
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	m.collect(ctx)
	id := m.State().CurrentID
	if page, err := m.AccessCandidates(ctx, id, "2", CandidateQuery{}); err != nil || page.Dataset.Name != "fixture" || page.Total != 1 {
		t.Fatal("blocked dataset cannot be inspected", page, err)
	}
	check := func(generation, guid, filter string, offset int, want error) {
		t.Helper()
		page, err := m.AccessCandidates(ctx, generation, guid, CandidateQuery{Filter: filter, Offset: offset})
		if !errors.Is(err, want) || page.Total != 0 || len(page.Rows) != 0 || page.Dataset.Name != "" {
			t.Fatal("candidate rejection", generation, guid, filter, offset, page, err, want)
		}
	}
	for _, tc := range []struct {
		generation, guid, filter string
		offset                   int
	}{{"", "1", "", 0}, {strings.Repeat("x", 65), "1", "", 0}, {id, "", "", 0}, {id, "unknown", "", 0}, {id, "1", "line\n", 0}, {id, "1", string([]byte{0xff}), 0}, {id, "1", strings.Repeat("x", m.config.Limits.MaxFieldBytes+1), 0}, {id, "1", "", -1}} {
		check(tc.generation, tc.guid, tc.filter, tc.offset, ErrQuery)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := m.AccessCandidates(cancelled, id, "1", CandidateQuery{}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled candidate query", err)
	}
	for range cap(m.readers) {
		m.readers <- struct{}{}
	}
	check(id, "1", "", 0, ErrBusy)
	for range cap(m.readers) {
		<-m.readers
	}
	clockReads := 0
	m.now = func() time.Time {
		clockReads++
		if clockReads > 3 {
			return now.Add(2 * time.Minute)
		}
		return now
	}
	check(id, "1", "", 0, ErrExpired)
	m.now = func() time.Time { return now }
	now = now.Add(2 * time.Minute)
	check(id, "1", "", 0, ErrExpired)
	m.collect(ctx)
	check(id, "1", "", 0, ErrExpired)
	missingPool = true
	m.collect(ctx)
	check(m.State().CurrentID, "1", "", 0, ErrUnavailable)
	missingPool, unavailable = false, true
	m.collect(ctx)
	check(m.State().CurrentID, "1", "", 0, ErrUnavailable)
	unavailable, unavailablePools = false, true
	m.collect(ctx)
	check(m.State().CurrentID, "1", "", 0, ErrUnavailable)
	unavailablePools, unavailableDatasets = false, true
	m.collect(ctx)
	check(m.State().CurrentID, "1", "", 0, ErrUnavailable)
}
