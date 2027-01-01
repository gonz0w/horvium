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
		if e != nil || len(page.Rows) != 1 || page.Rows[0].Pool != p.Pool || !reflect.DeepEqual(page.Rows[0].Mount, p.Mount) || !reflect.DeepEqual(page.Rows[0].Blockers, p.Blockers) {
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
	baseline := AccessSelection{m.State().CurrentID, "reader", "files", "fixture/data-00000"}
	table.Records[1] = MountRecord{Type: "autofs", Path: "/"}
	check("mounted", true)
	result, err := m.AccessRecheck(ctx, baseline)
	if err != nil || result.Preview != nil || len(result.Changes) != 1 || result.Changes[0].Field != "Storage blockers" {
		t.Fatal("ancestor change retained preview", result, err)
	}
	table = testMountTable()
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

func TestAccessInspectionPaths(t *testing.T) {
	for _, tc := range []struct {
		dataset, mount, kind, ancestor string
		blocked                        bool
	}{
		{"tank/files", "/data/files", "autofs", "/data", true},
		{"tank/files", "/data/files", "nfs", "/data", true},
		{"tank/files", "/data/files", "ufs", "/data", false},
		{"tank/files", "/data/files", "zfs", "/data", false},
		{"tank/files", "/database/files", "autofs", "/data", false},
		{"tank/files", "/data/.zfs/sub", "ufs", "/", true},
		{"tank/files", "/data/.zfs", "ufs", "/", true},
		{"tank/.zfs/sub", "/data/files", "ufs", "/", true},
		{"tank/.zfs-old", "/data/.zfs-old", "ufs", "/", false},
	} {
		table := testMountTable()
		table.Records[0] = MountRecord{Type: "zfs", Source: tc.dataset, Path: tc.mount}
		table.Records[1] = MountRecord{Type: tc.kind, Source: "other", Path: tc.ancestor}
		summary, blockers := table.datasetChecks(tc.dataset, "ONLINE")
		_, ok := table.ShareRoot(tc.dataset, tc.mount)
		if summary.State != "mounted" || summary.Path != tc.mount || (len(blockers) > 0) != tc.blocked || ok == tc.blocked {
			t.Errorf("%+v: summary %v blockers %v inspection %t", tc, summary, blockers, ok)
		}
	}
}
