// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/sharing"
)

func testMountTable() MountTable {
	return MountTable{StateDirectory: "/var/db/horvium", HelperSocket: "/var/run/h.sock", Records: []MountRecord{
		{Type: "zfs", Source: "fixture/data-00000", Path: "/data"},
		{Type: "ufs", Path: "/database"},
	}}
}

func TestAccessPreviewMounts(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	table := testMountTable()
	var fail, drift bool
	calls := 0
	m, err := NewWithSharing(DefaultConfig(), sourceFunc(func(context.Context, string) (inventory.Snapshot, error) { return sample(now, 1), nil }), nil, func(context.Context) (sharing.LocalDirectory, error) {
		return sharing.ParseLocalDirectory("reader:*:1201:2301::/:/usr/sbin/nologin\n", "files:*:2301:\n")
	}, func(context.Context) (MountTable, error) {
		calls++
		if fail {
			return MountTable{}, ErrUnavailable
		}
		if drift && calls%2 == 0 {
			table.Records[0].Path = "/changed"
		}
		return table, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	m.now = func() time.Time { return now }
	check := func(state string, blocked bool) MountSummary {
		t.Helper()
		m.collect(ctx)
		if m.State().Pools.Status != inventory.OK {
			t.Fatal("mount failure suppressed storage")
		}
		s := AccessSelection{m.State().CurrentID, "reader", "files", "fixture/data-00000"}
		p, e := m.AccessPreview(ctx, s)
		if e != nil || p.Mount.State != state || (len(p.Blockers) > 0) != blocked || (len(p.Allowed) == 0) != blocked || (len(p.Denied) == 0) != blocked {
			t.Fatalf("mount %s, got %+v, blockers %v, error %v", state, p.Mount, p.Blockers, e)
		}
		page, e := m.AccessDatasets(ctx, Query{Generation: s.Generation})
		if e != nil || len(page.Rows) != 1 || page.Rows[0].PoolHealth != p.Pool.Health || !reflect.DeepEqual(page.Rows[0].Mount, p.Mount) || !reflect.DeepEqual(page.Rows[0].Blockers, p.Blockers) {
			t.Fatal("picker differs from selected mount preview", page, e)
		}
		candidates, e := m.AccessCandidates(ctx, s.Generation, p.Dataset.GUID, CandidateQuery{Filter: "absent"})
		if e != nil || candidates.Total != 0 || !reflect.DeepEqual(candidates.Dataset, page.Rows[0]) {
			t.Fatal("candidate search differs from dataset picker", candidates, e)
		}
		wire, err := json.Marshal(p.Mount)
		if err != nil || (strings.Contains(string(wire), `"ReadOnly"`) != (state == "mounted")) {
			t.Fatal("invented or lost mount details", string(wire))
		}
		return p.Mount
	}
	if got := check("mounted", false); got.Path != "/data" || *got.Nested != 0 || *got.ReadOnly || calls != 2 {
		t.Fatal("wrong mount or read count", got, calls)
	}
	table.Records[0].ReadOnly = true
	if !*check("mounted", true).ReadOnly {
		t.Fatal("read-only flag lost")
	}
	table = testMountTable()
	table.Records[1].Path = "/data/child"
	if *check("mounted", true).Nested != 1 {
		t.Fatal("nested mount missed")
	}
	table.Records[1].Path = "/data"
	check("ambiguous", true)
	table = testMountTable()
	table.Records[1] = MountRecord{Type: "nullfs", Source: "/data/sub", Path: "/other"}
	check("mounted", true)
	table = testMountTable()
	table.Records[1] = table.Records[0]
	table.Records[1].Path = "/other"
	check("ambiguous", true)
	for _, path := range []string{"/", "/var/db", "/var/db/horvium/files", "/var/run", "/etc"} {
		table = testMountTable()
		table.Records[0].Path = path
		check("mounted", true)
	}
	table.Records[0].Type = "ufs"
	check("missing", true)
	table = testMountTable()
	table.Records[0].Path = "/bad/../path"
	check("unavailable", true)
	table = testMountTable()
	fail = true
	check("unavailable", true)
	fail = false
	drift = true
	check("unavailable", true)
}
