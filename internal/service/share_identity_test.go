// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gonz0w/horvium/internal/sharing"
)

func TestShareRootLocalNames(t *testing.T) {
	dir, err := sharing.ParseLocalDirectory("root:*:0:0::/:/bin/sh\ntoor:*:0:0::/:/bin/sh\nlee:*:42:42::/:/usr/sbin/nologin\n", "wheel:*:0:root\nfiles:*:42:lee\nteam:*:77:\nother:*:77:\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"stable", "changed", "failed"} {
		t.Run(mode, func(t *testing.T) {
			var order string
			collect := func(context.Context) (sharing.LocalDirectory, error) {
				order += "D"
				if order == "DID" {
					switch mode {
					case "changed":
						return sharing.LocalDirectory{Users: dir.Users}, nil
					case "failed":
						return sharing.LocalDirectory{}, ErrRuntime
					}
				}
				return dir, nil
			}
			r, e := withLocalNames(context.Background(), collect, func() (ShareRootReport, error) {
				order += "I"
				entries, _, err := describeACL([]rootACE{
					{Tag: 1, ID: ^uint32(0), Type: 0x100},
					{Tag: 2, ID: 42, Type: 0x200},
					{Tag: 8, ID: 42, Type: 0x100},
					{Tag: 2, ID: 77, Type: 0x100},
					{Tag: 8, ID: 77, Type: 0x100},
				})
				return ShareRootReport{ACL: entries, Blockers: []string{"prior"}}, err
			})
			b, err := json.Marshal(r)
			s := string(b)
			if e != nil || err != nil || len(r.Blockers) == 0 || order != "DID" || !strings.Contains(s, `"ID":42`) || r.Blockers[0] != "prior" {
				t.Fatal(order, s, e, err)
			}
			if mode != "stable" {
				if len(r.Blockers) != 2 || strings.Contains(s, `"Name"`) || strings.Count(s, `"State":"unavailable"`) != 6 {
					t.Fatal(s)
				}
				return
			}
			for _, want := range []string{
				`"LocalOwner":{"State":"ambiguous"}`,
				`"LocalGroup":{"State":"matched","Name":"wheel"}`,
				`"LocalIdentity":{"State":"matched","Name":"lee"}`,
				`"LocalIdentity":{"State":"matched","Name":"files"}`,
				`"LocalIdentity":{"State":"missing"}`,
				`"LocalIdentity":{"State":"ambiguous"}`,
				"ACL entry 4", "ACL entry 5",
			} {
				if !strings.Contains(s, want) {
					t.Fatalf("missing %s in %s", want, s)
				}
			}
			if strings.Count(s, `"LocalIdentity"`) != 4 || len(r.Blockers) != 3 {
				t.Fatal(s)
			}
		})
	}
}

func TestShareRootACLCandidates(t *testing.T) {
	dir, err := sharing.ParseLocalDirectory(
		"lee:*:42:42::/:/usr/sbin/nologin\npat:*:43:43::/:/usr/sbin/nologin\nadminuser:*:44:44::/:/bin/sh\n",
		"files:*:42:\npics:*:43:\nlogin:*:44:\nextra:*:45:lee\nshared:*:46:lee,pat\n")
	if err != nil {
		t.Fatal(err)
	}
	const special = ^uint32(0)
	inspect := func() (ShareRootReport, error) {
		rows, blockers, e := describeACL([]rootACE{
			{Tag: 2, ID: 42, Type: 0x100, Perm: 8},
			{Tag: 8, ID: 45, Type: 0x100, Perm: 8},
			{Tag: 4, ID: special, Type: 0x100, Perm: 8},
			{Tag: 8, ID: 43, Type: 0x100, Perm: 8},
			{Tag: 8, ID: 46, Type: 0x100, Perm: 8},
			{Tag: 2, ID: 44, Type: 0x100, Perm: 8},
			{Tag: 4, ID: special, Type: 0x100, Perm: 8, Flags: 9},
			{Tag: 4, ID: special, Type: 0x100, Perm: 8, Flags: 2},
			{Tag: 2, ID: 43, Type: 0x200, Perm: 8},
			{Tag: 8, ID: 46, Type: 0x100, Perm: 0x9240},
		})
		return ShareRootReport{OwnerGID: 42, ACL: rows, Blockers: blockers}, e
	}
	r, err := withLocalNames(context.Background(), func(context.Context) (sharing.LocalDirectory, error) { return dir, nil }, inspect)
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range r.ACL {
		b, err := json.Marshal(row)
		if err != nil {
			t.Fatal(err)
		}
		want := ""
		switch i + 1 {
		case 1:
			want = `"Candidate":{"Name":"lee","UID":42,"PrimaryGID":42}`
		case 2:
			want = `"Candidate":{"Name":"lee","UID":42,"PrimaryGID":42,"Membership":"supplementary"}`
		case 3, 8:
			want = `"Candidate":{"Name":"lee","UID":42,"PrimaryGID":42,"Membership":"primary"}`
		case 4:
			want = `"Candidate":{"Name":"pat","UID":43,"PrimaryGID":43,"Membership":"primary"}`
		}
		if !strings.Contains(string(b), want) || (want == "" && strings.Contains(string(b), `"Candidate"`)) {
			t.Fatalf("unexpected account for entry %d: %s", i+1, b)
		}
	}
	if len(r.Blockers) != 5 {
		t.Fatal(r.Blockers)
	}
	for i, want := range []string{"ACL entry 7", "ACL entry 8", "ACL entry 4", "ACL entry 5", "ACL entry 6"} {
		if !strings.Contains(r.Blockers[i], want) {
			t.Fatal(r.Blockers)
		}
	}
	if !strings.Contains(r.Blockers[2], "entry 1") {
		t.Fatal(r.Blockers)
	}

	for _, mode := range []string{"changed", "first failed", "last failed"} {
		t.Run(mode, func(t *testing.T) {
			calls := 0
			changed, err := withLocalNames(context.Background(), func(context.Context) (sharing.LocalDirectory, error) {
				calls++
				if calls == 1 && mode == "first failed" || calls == 2 && mode == "last failed" {
					return sharing.LocalDirectory{}, ErrRuntime
				}
				if calls == 2 && mode == "changed" {
					return sharing.LocalDirectory{Users: dir.Users}, nil
				}
				return dir, nil
			}, inspect)
			if err != nil || len(changed.Blockers) != 3 {
				t.Fatal(changed.Blockers, err)
			}
			for i, want := range []string{"ACL entry 7 uses group@ inheritance", "ACL entry 8 uses group@ inheritance", "Local identity records changed or are unavailable"} {
				if !strings.Contains(changed.Blockers[i], want) {
					t.Fatal(changed.Blockers)
				}
			}
			data, e := json.Marshal(changed)
			if e != nil || strings.Contains(string(data), `"Candidate"`) || strings.Contains(string(data), `"Name"`) || !strings.Contains(string(data), `"ID":45`) || changed.OwnerGID != 42 {
				t.Fatal("unexpected local identity evidence", string(data), e)
			}
		})
	}
}

func TestShareRootGroupMembership(t *testing.T) {
	// The same account can be the sole member of two groups in different ways.
	// A group@ entry follows the inspected directory's group.
	for _, tc := range []struct {
		primary, other string
		primaryID      uint32
		want           [4]string
	}{
		{"42", "45", 42, [4]string{"supplementary", "primary", "supplementary", ""}},
		{"45", "42", 45, [4]string{"primary", "supplementary", "primary", ""}},
	} {
		dir, err := sharing.ParseLocalDirectory("lee:*:100:"+tc.primary+"::/:/usr/sbin/nologin\n", "home:*:"+tc.primary+":\nextra:*:"+tc.other+":lee\n")
		if err != nil {
			t.Fatal(err)
		}
		report, err := withLocalNames(context.Background(), func(context.Context) (sharing.LocalDirectory, error) { return dir, nil }, func() (ShareRootReport, error) {
			rows, blockers, e := describeACL([]rootACE{
				{Tag: 4, ID: ^uint32(0), Type: 0x100, Perm: 8},
				{Tag: 8, ID: 42, Type: 0x100, Perm: 8},
				{Tag: 8, ID: 45, Type: 0x100, Perm: 8},
				{Tag: 2, ID: 100, Type: 0x100, Perm: 8},
			})
			return ShareRootReport{OwnerGID: 45, ACL: rows, Blockers: blockers}, e
		})
		if err != nil || len(report.Blockers) != 0 || len(report.ACL) != 4 {
			t.Fatal(report, err)
		}
		for i, entry := range report.ACL {
			want := ShareCandidate{Name: "lee", UID: 100, PrimaryGID: tc.primaryID, Membership: tc.want[i]}
			if entry.Candidate == nil || *entry.Candidate != want {
				t.Fatalf("entry %d, primary GID %s: want %+v, got %+v", entry.Index, tc.primary, want, entry.Candidate)
			}
		}
	}
}

func TestShareRootCandidateWithScopeBlockers(t *testing.T) {
	dir, err := sharing.ParseLocalDirectory("lee:*:42:45::/:/usr/sbin/nologin\n", "files:*:45:\n")
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"stable", "changed", "unavailable"} {
		calls := 0
		report, err := withLocalNames(context.Background(), func(context.Context) (sharing.LocalDirectory, error) {
			calls++
			if mode == "changed" && calls == 2 {
				return sharing.LocalDirectory{Users: dir.Users}, nil
			}
			if mode == "unavailable" {
				return sharing.LocalDirectory{}, ErrRuntime
			}
			return dir, nil
		}, func() (ShareRootReport, error) {
			rows, blockers, e := describeACL([]rootACE{{Tag: 8, ID: 45, Type: 0x100, Perm: 0x0801, Flags: 1}})
			return ShareRootReport{ACL: rows, Blockers: blockers}, e
		})
		if err != nil || len(report.ACL) != 1 || len(report.Blockers) < 2 || !strings.Contains(report.Blockers[0], "entry 1 lists delete") || !strings.Contains(report.Blockers[1], "entry 1 lists execute") {
			t.Fatal(report, err)
		}
		row := report.ACL[0]
		if mode == "stable" {
			if len(report.Blockers) != 2 || row.Candidate == nil || row.Candidate.Name != "lee" || row.Candidate.Membership != "primary" {
				t.Fatal(report)
			}
		} else if len(report.Blockers) != 3 || row.Candidate != nil || row.LocalIdentity == nil || row.LocalIdentity.State != "unavailable" || row.ID == nil || *row.ID != 45 {
			t.Fatal(report)
		}
	}
}

func TestShareRootCandidatePrimaryGID(t *testing.T) {
	for primary, id := range map[string]uint32{"2001": 2001, "2002": 2002} {
		dir, err := sharing.ParseLocalDirectory("lee:*:1001:"+primary+"::/:/usr/sbin/nologin\n", "home:*:"+primary+":\nfiles:*:3001:lee\n")
		if err != nil {
			t.Fatal(err)
		}
		report, err := withLocalNames(context.Background(), func(context.Context) (sharing.LocalDirectory, error) { return dir, nil }, func() (ShareRootReport, error) {
			rows, blockers, e := describeACL([]rootACE{
				{Tag: 2, ID: 1001, Type: 0x100, Perm: 8},
				{Tag: 8, ID: 3001, Type: 0x100, Perm: 8},
				{Tag: 4, ID: ^uint32(0), Type: 0x100, Perm: 8},
			})
			return ShareRootReport{OwnerGID: 3001, ACL: rows, Blockers: blockers}, e
		})
		if err != nil || len(report.ACL) != 3 || len(report.Blockers) != 0 {
			t.Fatal(report, err)
		}
		for _, row := range report.ACL {
			if row.Candidate == nil || row.Candidate.PrimaryGID != id {
				t.Fatalf("entry %d primary GID %s: %+v", row.Index, primary, row.Candidate)
			}
		}
	}
}
