// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/gonz0w/horvium/internal/observation"
	"github.com/gonz0w/horvium/internal/sharing"
)

// Keep the dedicated group and UID constant while the primary group changes
// either before inspection or between the two local directory observations.
func TestShareRootFirstUseComparison(t *testing.T) {
	target := observation.MountRecord{Type: "zfs", Source: "tank/photos", Path: "/data/photos", FSID: [2]int32{1, 2}}
	sample := func(context.Context) (observation.MountTable, error) {
		return observation.MountTable{StateDirectory: "/var/db/horvium", HelperSocket: "/var/run/h.sock", Records: []observation.MountRecord{target}}, nil
	}
	for _, tc := range []struct {
		name, first           string
		populated, aclChanged bool
	}{
		{name: "changed before inspection", first: "2002"},
		{name: "changed during inspection", first: "2001"},
		{name: "populated", first: "2002", populated: true},
		{name: "unstable ACL", first: "2002", aclChanged: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			primary := tc.first
			collect := func(context.Context) (sharing.LocalDirectory, error) {
				return sharing.ParseLocalDirectory("lee:*:1001:"+primary+"::/:/usr/sbin/nologin\n", "home:*:"+primary+":\nfiles:*:3001:lee\n")
			}
			read := func(context.Context, observation.MountRecord) (rootFacts, error) {
				acl := []rootACE{
					{Tag: 2, ID: 1001, Type: 0x100, Perm: 8},
					{Tag: 8, ID: 3001, Type: 0x100, Perm: 8},
					{Tag: 4, ID: ^uint32(0), Type: 0x100, Perm: 8},
				}
				empty, entries, err := inspectContents(true, func() ([]rootACE, error) { return acl, nil }, func() (bool, error) {
					primary = "2002"
					if tc.aclChanged {
						acl[1].ID++
					}
					return !tc.populated, nil
				})
				return rootFacts{gid: 3001, empty: empty, nfs4: true, acl: entries}, err
			}
			r, err := withLocalNames(t.Context(), collect, func() (ShareRootReport, error) {
				return inspectShareRoot(t.Context(), target.Source, target.Path, sample, read)
			})
			if tc.aclChanged {
				if !errors.Is(err, errRootACL) || !reflect.DeepEqual(r, ShareRootReport{}) {
					t.Fatal("unstable ACL returned a report", r, err)
				}
				return
			}
			if err != nil || r.Empty == tc.populated || len(r.ACL) != 3 || len(r.Pending) == 0 || r.OwnerGID != 3001 {
				t.Fatal(r, err)
			}
			if tc.first != "2002" {
				if len(r.Blockers) != 1 || !strings.Contains(r.Blockers[0], "Local identity records") || r.LocalGroup.State != "unavailable" || r.ACL[1].ID == nil || *r.ACL[1].ID != 3001 {
					t.Fatal("lost directory blocker or numeric evidence", r)
				}
				for _, entry := range r.ACL {
					if entry.Candidate != nil {
						t.Fatal("candidate survived drift", entry)
					}
				}
				return
			}
			if tc.populated {
				if len(r.Blockers) != 1 || !strings.Contains(r.Blockers[0], "visible entries") {
					t.Fatal(r.Blockers)
				}
			} else if len(r.Blockers) != 0 {
				t.Fatal(r.Blockers)
			}
			for i, membership := range []string{"", "supplementary", "supplementary"} {
				want := ShareCandidate{Name: "lee", UID: 1001, PrimaryGID: 2002, Membership: membership}
				if c := r.ACL[i].Candidate; c == nil || *c != want {
					t.Fatalf("entry %d: got %+v, want %+v", i+1, c, want)
				}
			}
		})
	}
}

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

func TestShareRootMountSamples(t *testing.T) {
	target := observation.MountRecord{Type: "zfs", Source: "tank/photos", Path: "/data/photos", FSID: [2]int32{1, 2}}
	unrelated := observation.MountRecord{Type: "ufs", Source: "/dev/test", Path: "/other", FSID: [2]int32{3, 4}}
	facts := rootFacts{gid: 1001, empty: true, nfs4: true, acl: []rootACE{{Tag: 1, ID: ^uint32(0), Type: 0x100, Perm: 8}}}
	unavailable := errors.New("mount sample unavailable")
	for _, tc := range []struct {
		name                     string
		firstErr, secondErr      error
		unrelatedChange, blocked bool
		wantErr                  error
		wantCalls                string
	}{
		{name: "equal distinct samples", wantCalls: "MRM"},
		{name: "first sample fails", firstErr: unavailable, wantErr: errMountChanged, wantCalls: "M"},
		{name: "second sample fails", secondErr: unavailable, wantErr: errMountChanged, wantCalls: "MRM"},
		{name: "unrelated mount changes", unrelatedChange: true, wantErr: errMountChanged, wantCalls: "MRM"},
		{name: "final selection blocked", blocked: true, wantErr: errMountChanged, wantCalls: "MRM"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := observation.MountTable{StateDirectory: "/var/db/horvium", HelperSocket: "/var/run/h.sock", Records: []observation.MountRecord{target, unrelated}}
			after := before
			after.Records = slices.Clone(before.Records)
			if tc.unrelatedChange {
				after.Records[1].FSID[0]++
			}
			if tc.blocked {
				after.StateDirectory = target.Path + "/state"
			}
			var calls string
			samples := 0
			sample := func(context.Context) (observation.MountTable, error) {
				calls += "M"
				samples++
				if samples == 1 {
					return before, tc.firstErr
				}
				if samples != 2 {
					t.Fatal("unexpected additional mount sample")
				}
				return after, tc.secondErr
			}
			inspect := func(_ context.Context, got observation.MountRecord) (rootFacts, error) {
				calls += "R"
				if got != target {
					t.Fatal("inspection received a different target", got)
				}
				return facts, nil
			}
			report, err := inspectShareRoot(t.Context(), target.Source, target.Path, sample, inspect)
			if !errors.Is(err, tc.wantErr) || calls != tc.wantCalls {
				t.Fatalf("error %v, calls %q; want %v, %q", err, calls, tc.wantErr, tc.wantCalls)
			}
			if tc.wantErr != nil {
				if !reflect.DeepEqual(report, ShareRootReport{}) {
					t.Fatal("failed mount comparison returned a report", report)
				}
			} else if report.Dataset != target.Source || report.Mount != target.Path || report.OwnerGID != facts.gid || !report.Empty || !report.NFSv4ACL || len(report.ACL) != 1 || len(report.Blockers) != 0 || len(report.Pending) == 0 {
				t.Fatal("equal samples lost the completed report", report)
			}
		})
	}
}

func TestShareRootInterruptedInspection(t *testing.T) {
	target := observation.MountRecord{Type: "zfs", Source: "tank/photos", Path: "/data/photos", FSID: [2]int32{1, 2}}
	table := observation.MountTable{StateDirectory: "/var/db/horvium", HelperSocket: "/var/run/h.sock", Records: []observation.MountRecord{target}}
	facts := rootFacts{gid: 1001, empty: true, nfs4: true, acl: []rootACE{{Tag: 1, ID: ^uint32(0), Type: 0x100, Perm: 8}}}
	for _, tc := range []struct {
		name, cancelAfter string
		rootErr, wantErr  error
		wantCalls         string
	}{
		{name: "cancel before inspection", cancelAfter: "D", wantErr: context.Canceled, wantCalls: "D"},
		{name: "cancel during root read", cancelAfter: "DMR", wantErr: errRootRead, wantCalls: "DMR"},
		{name: "cancel during second mount sample", cancelAfter: "DMRM", wantErr: errMountChanged, wantCalls: "DMRM"},
		{name: "cancel during final directory sample", cancelAfter: "DMRMD", wantErr: context.Canceled, wantCalls: "DMRMD"},
		{name: "root read fails", rootErr: errors.New("root read unavailable"), wantErr: errRootRead, wantCalls: "DMR"},
		{name: "wrapped ACL error", rootErr: fmt.Errorf("root read: %w", errRootACL), wantErr: errRootACL, wantCalls: "DMR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls string
			record := func(call string) {
				calls += call
				if !strings.HasPrefix(tc.wantCalls, calls) {
					t.Fatalf("unexpected read sequence %q, want %q", calls, tc.wantCalls)
				}
				if calls == tc.cancelAfter {
					cancel()
				}
			}
			collect := func(context.Context) (sharing.LocalDirectory, error) {
				record("D")
				return sharing.LocalDirectory{}, nil
			}
			sample := func(context.Context) (observation.MountTable, error) {
				record("M")
				return table, nil
			}
			read := func(_ context.Context, got observation.MountRecord) (rootFacts, error) {
				record("R")
				if got != target {
					t.Fatal("inspection received a different target", got)
				}
				return facts, tc.rootErr
			}
			report, err := withLocalNames(ctx, collect, func() (ShareRootReport, error) {
				return inspectShareRoot(ctx, target.Source, target.Path, sample, read)
			})
			if err != tc.wantErr || calls != tc.wantCalls {
				t.Fatalf("error %v, calls %q; want %v, %q", err, calls, tc.wantErr, tc.wantCalls)
			}
			if !reflect.DeepEqual(report, ShareRootReport{}) {
				t.Fatal("interrupted inspection returned a report", report)
			}
		})
	}
}
