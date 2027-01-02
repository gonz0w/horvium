// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestShareRootACL(t *testing.T) {
	const special = ^uint32(0)
	entries := []rootACE{
		{Tag: 1, ID: special, Type: 0x100, Perm: 0xfff9},
		{Tag: 2, ID: 0, Type: 0x200, Perm: 0x2000},
		{Tag: 8, ID: 1200, Type: 0x100, Perm: 0x19, Flags: 0x83},
		{Tag: 4, ID: special, Type: 0x100, Perm: 0x4000},
		{Tag: 64, ID: special, Type: 0x100, Perm: 0x8},
	}
	rows, blockers, err := describeACL(entries)
	if err != nil || len(rows) != 5 || rows[1].Type != "deny" || rows[1].ID == nil || *rows[1].ID != 0 || rows[0].Principal != "owner@" || rows[0].ID != nil {
		t.Fatal("lost ACL order or principal", rows, err)
	}
	if g := rows[2]; g.Index != 3 || g.Principal != "group" || g.ID == nil || *g.ID != 1200 || !slices.Contains(g.Rights, "list_directory") || !slices.Contains(g.Rights, "add_file") || !slices.Contains(g.Flags, "file_inherit") || !slices.Contains(g.Flags, "inherited") {
		t.Fatal("missing group inheritance or rights", g)
	}
	if len(blockers) != 3 || !strings.Contains(blockers[0], "entry 3 lists execute with file_inherit") ||
		!strings.Contains(blockers[1], "entry 4 lists ACL or ownership changes") || !strings.Contains(blockers[2], "entry 5 lists broad rights") {
		t.Fatal("wrong entry warnings", blockers)
	}
	data, _ := json.Marshal(rows[0])
	if strings.Contains(string(data), `"ID"`) {
		t.Fatal("invented numeric owner")
	}
	for _, bad := range []rootACE{{Tag: 64, ID: 1, Type: 0x100}, {Tag: 8, ID: special, Type: 0x100}, {Tag: 2, Type: 0x8000}, {Tag: 2, Type: 0x100, Perm: 4}, {Tag: 2, Type: 0x100, Flags: 0x40}, {Tag: 16, Type: 0x100}} {
		if r, b, e := describeACL(append(entries, bad)); e == nil || r != nil || b != nil {
			t.Fatal("malformed ACL leaked partial results", bad)
		}
	}
}

func TestShareRootACLSamples(t *testing.T) {
	for _, mode := range []string{"stable", "change", "unavailable", "unsupported"} {
		var calls string
		entries := []rootACE{{Tag: 1, ID: ^uint32(0), Perm: 0x8, Type: 0x100}}
		empty, rows, e := inspectContents(mode != "unsupported", func() ([]rootACE, error) {
			calls += "A"
			if mode == "unavailable" {
				return nil, errors.New("unavailable")
			}
			return entries, nil
		}, func() (bool, error) {
			calls += "D"
			if mode == "change" {
				entries[0].Perm = 0x10
			}
			return true, nil
		})
		switch mode {
		case "stable":
			if e != nil || !empty || len(rows) != 1 || calls != "ADA" {
				t.Fatal("missing stable sample", calls, e)
			}
		case "unsupported":
			if e != nil || !empty || rows != nil || calls != "D" {
				t.Fatal("unsupported ACL queried")
			}
		default:
			if e == nil || rows != nil || empty {
				t.Fatal("incomplete sample published", mode)
			}
		}
	}
}

func TestShareRootACLSampleBoundaries(t *testing.T) {
	// Keep the fixture bound independent of the implementation constant.
	ordered := make([]rootACE, 254)
	for i := range ordered {
		ordered[i] = rootACE{Tag: 2, ID: uint32(1000 + i), Perm: 8, Type: 0x100}
	}
	wantRows := slices.Clone(ordered)
	reordered := slices.Clone(ordered)
	reordered[0], reordered[1] = reordered[1], reordered[0]
	oversized := append(slices.Clone(ordered), rootACE{Tag: 2, ID: 1254, Perm: 8, Type: 0x100})
	unavailable := errors.New("sample unavailable")
	for _, tc := range []struct {
		name              string
		first, second     []rootACE
		secondErr, dirErr error
		wantErr           error
		wantCalls         string
	}{
		{name: "254 ordered entries", first: ordered, second: ordered, wantCalls: "ADA"},
		{name: "empty first sample", wantErr: errRootACL, wantCalls: "A"},
		{name: "255 entries", first: oversized, wantErr: errRootACL, wantCalls: "A"},
		{name: "reordered second sample", first: ordered, second: reordered, wantErr: errRootACL, wantCalls: "ADA"},
		{name: "shortened second sample", first: ordered, second: ordered[:253], wantErr: errRootACL, wantCalls: "ADA"},
		{name: "second read fails", first: ordered, second: ordered, secondErr: unavailable, wantErr: errRootACL, wantCalls: "ADA"},
		{name: "directory read fails", first: ordered, dirErr: unavailable, wantErr: errRootRead, wantCalls: "AD"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls string
			reads := 0
			empty, rows, err := inspectContents(true, func() ([]rootACE, error) {
				calls += "A"
				reads++
				if reads == 1 {
					return tc.first, nil
				}
				if reads != 2 {
					t.Fatal("unexpected additional ACL read")
				}
				return tc.second, tc.secondErr
			}, func() (bool, error) {
				calls += "D"
				return true, tc.dirErr
			})
			if !errors.Is(err, tc.wantErr) || calls != tc.wantCalls {
				t.Fatalf("error %v, calls %q; want %v, %q", err, calls, tc.wantErr, tc.wantCalls)
			}
			if tc.wantErr != nil {
				if empty || rows != nil {
					t.Fatal("failed inspection published partial results", empty, len(rows))
				}
			} else if !empty || !slices.Equal(rows, wantRows) {
				t.Fatal("stable boundary sample lost emptiness or ACL order", empty, len(rows))
			}
		})
	}
}

func TestShareRootGroupInheritance(t *testing.T) {
	const special = ^uint32(0)
	rows, blockers, err := describeACL([]rootACE{
		{Tag: 4, ID: special, Type: 0x100, Perm: 8, Flags: 1},
		{Tag: 4, ID: special, Type: 0x100, Perm: 8, Flags: 2},
		{Tag: 4, ID: special, Type: 0x100, Perm: 8, Flags: 8},
		{Tag: 4, ID: special, Type: 0x100, Perm: 8, Flags: 11},
		{Tag: 4, ID: special, Type: 0x100, Perm: 8, Flags: 0x80},
		{Tag: 4, ID: special, Type: 0x200, Perm: 8, Flags: 3},
		{Tag: 4, ID: special, Type: 0x100, Perm: 0x9240, Flags: 3},
		{Tag: 8, ID: 42, Type: 0x100, Perm: 8, Flags: 3},
	})
	if err != nil || len(rows) != 8 || len(blockers) != 4 {
		t.Fatal(blockers, err)
	}
	for i, want := range []string{"entry 1", "entry 2", "entry 3", "entry 4"} {
		if !strings.Contains(blockers[i], want+" uses group@ inheritance") {
			t.Fatal(blockers)
		}
	}
}

func TestShareRootDeleteAndFileExecution(t *testing.T) {
	const special = ^uint32(0)
	rows, blockers, err := describeACL([]rootACE{
		{Tag: 8, ID: 42, Type: 0x100, Perm: 0x0801, Flags: 3},
		{Tag: 1, ID: special, Type: 0x100, Perm: 0x0801, Flags: 9},
		{Tag: 2, ID: 43, Type: 0x100, Perm: 0x0800, Flags: 0x80},
		{Tag: 4, ID: special, Type: 0x100, Perm: 0x0800},
	})
	if err != nil || len(rows) != 4 || len(blockers) != 5 {
		t.Fatal(blockers, err)
	}
	for i, want := range []string{"entry 1 lists delete", "entry 1 lists execute", "entry 2 lists execute", "entry 3 lists delete", "entry 4 lists delete"} {
		if !strings.Contains(blockers[i], want) {
			t.Fatal(blockers)
		}
	}

	// Root ownership, traversal and deleting children have different scopes.
	_, blockers, err = describeACL([]rootACE{
		{Tag: 1, ID: special, Type: 0x100, Perm: 0x0801},
		{Tag: 8, ID: 42, Type: 0x100, Perm: 0x0101, Flags: 2},
		{Tag: 8, ID: 42, Type: 0x100, Perm: 0x0800, Flags: 9},
		{Tag: 2, ID: 43, Type: 0x100, Perm: 1, Flags: 0x80},
		{Tag: 2, ID: 43, Type: 0x200, Perm: 0x0801, Flags: 1},
		{Tag: 2, ID: 43, Type: 0x400, Perm: 0x0801, Flags: 1},
		{Tag: 2, ID: 43, Type: 0x800, Perm: 0x0801, Flags: 1},
	})
	if err != nil || len(blockers) != 0 {
		t.Fatal(blockers, err)
	}
}
