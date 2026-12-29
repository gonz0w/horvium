// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const localPasswd = "root:*:0:0::/root:/bin/sh\ntoor:*:0:0::/root:\nreader:*:1001:1001:Reader:/home/reader:/usr/sbin/nologin\nother:*:1002:1002::/home/other:/usr/sbin/nologin\n"
const localGroup = "wheel:*:0:root\nreader:*:1001:\nother:*:1002:\nfiles:*:2001:reader\nshared:*:3001:reader,other\n"

func directoryUser(t *testing.T, d LocalDirectory, name string) LocalUser {
	t.Helper()
	for _, u := range d.Users {
		if u.Name == name {
			return u
		}
	}
	t.Fatalf("missing user %q", name)
	return LocalUser{}
}

func TestLocalDirectoryMembership(t *testing.T) {
	d, err := ParseLocalDirectory(localPasswd, localGroup)
	if err != nil {
		t.Fatal(err)
	}
	u := directoryUser(t, d, "reader")
	if u.UID != 1001 || u.PrimaryGID != 1001 || u.PrimaryGroup != "reader" || !u.NoLogin || len(u.Blockers) != 0 || !slices.Equal(u.Supplementary, []string{"files", "shared"}) || !slices.Equal(u.Candidates, []string{"files", "reader"}) {
		t.Fatal("wrong account or membership", u)
	}
	if len(u.Pending) < 4 {
		t.Fatal("missing limits", u.Pending)
	}
	root := directoryUser(t, d, "root")
	if len(root.Blockers) == 0 || len(root.Candidates) != 0 {
		t.Fatal("root eligible", root)
	}
	var files, shared LocalGroup
	for _, g := range d.Groups {
		if g.Name == "files" {
			files = g
		}
		if g.Name == "shared" {
			shared = g
		}
	}
	if !slices.Equal(files.SupplementaryMembers, []string{"reader"}) || len(files.PrimaryMembers) != 0 || len(files.Blockers) != 0 || len(shared.Blockers) == 0 {
		t.Fatal("wrong dedicated group results", files, shared)
	}
}

func TestLocalDirectoryEligibility(t *testing.T) {
	for _, tc := range []struct{ name, passwd, group string }{
		{"system account", strings.ReplaceAll(localPasswd, "reader", "ntpd"), strings.ReplaceAll(localGroup, "reader", "ntpd")},
		{"system group", localPasswd, localGroup + "dhcp:*:4001:reader\n"},
		{"empty account password", strings.Replace(localPasswd, "reader:*:", "reader::", 1), localGroup},
		{"login shell", strings.Replace(localPasswd, "/usr/sbin/nologin", "/bin/sh", 1), localGroup},
		{"wheel", localPasswd, strings.Replace(localGroup, "0:root", "0:root,reader", 1)},
		{"operator", localPasswd, localGroup + "operator:*:5:reader\n"},
		{"UID alias", localPasswd + "alias:*:1001:1002::/:/usr/sbin/nologin\n", localGroup},
		{"case alias", localPasswd + "READER:*:2000:1002::/:/usr/sbin/nologin\n", localGroup},
		{"group ID alias", localPasswd, localGroup + "alias:*:2001:\n"},
		{"group name alias", localPasswd, localGroup + "FILES:*:4001:\n"},
		{"missing primary", localPasswd, strings.Replace(localGroup, "reader:*:1001:\n", "", 1)},
		{"unknown member", localPasswd, strings.Replace(localGroup, "2001:reader", "2001:reader,missing", 1)},
		{"case member", localPasswd, strings.Replace(localGroup, "2001:reader", "2001:Reader", 1)},
		{"duplicate member", localPasswd, strings.Replace(localGroup, "2001:reader", "2001:reader,reader", 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := ParseLocalDirectory(tc.passwd, tc.group)
			if err != nil {
				t.Fatal(err)
			}
			name := "reader"
			if tc.name == "system account" {
				name = "ntpd"
			}
			u := directoryUser(t, d, name)
			if len(u.Candidates) != 0 || len(u.Blockers) == 0 {
				t.Fatal("ambiguous or privileged user eligible", u)
			}
		})
	}
}

func TestLocalDirectoryMalformed(t *testing.T) {
	for _, tc := range []struct{ name, passwd, group string }{
		{"absent", "", localGroup},
		{"unterminated", strings.TrimSuffix(localPasswd, "\n"), localGroup},
		{"private account", localPasswd + "bad:*:2000:2000::0:0::/:/bin/sh\n", localGroup},
		{"private hash", strings.Replace(localPasswd, "root:*:", "root:credential-material:", 1), localGroup},
		{"bad ID", strings.Replace(localPasswd, "1001:1001:", "01001:1001:", 1), localGroup},
		{"overflow", strings.Replace(localGroup, "2001:", "4294967296:", 1), localGroup},
		{"NIS", localPasswd + "+:*:0:0::/:/bin/sh\n", localGroup},
		{"member separator", localPasswd, localGroup + "bad:*:4001:reader,,other\n"},
		{"control", localPasswd, localGroup + "bad:*:4001:rea\x00der\n"},
		{"duplicate name", localPasswd + "reader:*:4001:1001::/:/bin/sh\n", localGroup},
		{"duplicate group name", localPasswd, localGroup + "files:*:4001:\n"},
		{"oversize", strings.Repeat("#", LocalFileLimit) + "\n", localGroup},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, err := ParseLocalDirectory(tc.passwd, tc.group)
			if err == nil || len(d.Users) != 0 || len(d.Groups) != 0 || strings.Contains(err.Error(), "credential-material") {
				t.Fatal("partial or sensitive failure", d, err)
			}
		})
	}
}

func TestLocalDirectoryOrderAndBounds(t *testing.T) {
	d, err := ParseLocalDirectory(localPasswd, localGroup)
	if err != nil {
		t.Fatal(err)
	}
	reverse := func(s string) string {
		rows := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
		slices.Reverse(rows)
		return strings.Join(rows, "\n") + "\n"
	}
	other, err := ParseLocalDirectory(reverse(localPasswd), reverse(localGroup))
	if err != nil || !reflect.DeepEqual(d, other) {
		t.Fatal("order changed decisions", err)
	}
	var rows strings.Builder
	for i := 0; i <= maxLocalRows; i++ {
		fmt.Fprintf(&rows, "user%d:*:%d:1001::/:/usr/sbin/nologin\n", i, i+10000)
	}
	if d, err := ParseLocalDirectory(rows.String(), localGroup); err == nil || len(d.Users) != 0 {
		t.Fatal("unbounded account count")
	}
}

func TestLocalDirectoryEmptyPublicPassword(t *testing.T) {
	d, err := ParseLocalDirectory(localPasswd, strings.Replace(localGroup, "files:*:", "files::", 1))
	if err != nil || len(directoryUser(t, d, "reader").Candidates) == 0 {
		t.Fatal("empty public group field", err)
	}
}
