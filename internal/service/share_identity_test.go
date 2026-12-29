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
