// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"
	"testing"

	"github.com/gonz0w/horvium/internal/observation"
)

func TestShareRootInspection(t *testing.T) {
	ctx := context.Background()
	selected := observation.MountRecord{Type: "zfs", Source: "tank/photos", Path: "/data/photos", FSID: [2]int32{1, 2}}
	records := []observation.MountRecord{selected}
	calls, opens := 0, 0
	drift := false
	sample := func(context.Context) (observation.MountTable, error) {
		calls++
		if drift && calls%2 == 0 {
			records[0].FSID[0]++
		}
		return observation.MountTable{StateDirectory: "/var/db/horvium", HelperSocket: "/var/run/h.sock", Records: records}, nil
	}
	facts := rootFacts{gid: 1001, empty: true, nfs4: true, acl: []rootACE{{Tag: 1, ID: ^uint32(0), Perm: 0xfff9, Type: 0x100}}}
	inspect := func(_ context.Context, got observation.MountRecord) (rootFacts, error) {
		opens++
		if got != selected {
			t.Fatal("unexpected target", got)
		}
		return facts, nil
	}
	run := func() (ShareRootReport, error) {
		return inspectShareRoot(ctx, selected.Source, selected.Path, sample, inspect)
	}
	report, err := run()
	if err != nil || calls != 2 || opens != 1 || report.Dataset != selected.Source || report.Mount != selected.Path || report.OwnerGID != 1001 || !report.Empty || !report.NFSv4ACL || len(report.ACL) != 1 || report.ACL[0].Principal != "owner@" || len(report.Blockers) != 0 || len(report.Pending) == 0 {
		t.Fatal("incomplete root observation", report, err)
	}
	facts = rootFacts{uid: 1001}
	if r, e := run(); e != nil || len(r.Blockers) != 3 {
		t.Fatal("missing first-use blockers", r, e)
	}
	drift = true
	if r, e := run(); e == nil || r.Dataset != "" {
		t.Fatal("changed mount returned a report")
	}
	drift = false
	records[0] = selected
	opens = 0
	for _, pair := range [][2]string{{"tank", selected.Path}, {"tank/photos@snap", selected.Path}, {"tank/other", selected.Path}, {selected.Source, "/data/../data/photos"}, {selected.Source, "/data"}} {
		if _, err := inspectShareRoot(ctx, pair[0], pair[1], sample, inspect); err == nil {
			t.Fatal("accepted wrong target", pair)
		}
	}
	records = append(records, observation.MountRecord{Type: "ufs", Path: "/data/photos/sub"})
	if _, err := run(); err == nil || opens != 0 {
		t.Fatal("opened an unsafe target")
	}
}
