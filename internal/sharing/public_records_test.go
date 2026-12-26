// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

func TestPublicAgreement(t *testing.T) {
	a, b := multiGroup(), multiGroup()
	b.records().passwd = "# generated\nroot:*:0:0::/root:/bin/sh\n" + b.records().passwd + "other:*:2002:3001::/:/bin/sh\n"
	b.records().group = "photos:*:3002:reader\nwheel:*:0:root\narchive:*:3001:other,reader\nfiles:*:2001:\n"
	if !matchesGrant(a, b) {
		t.Fatal("valid reordered records with unrelated accounts rejected")
	}
	b.records().group += "hidden:*:4300:reader\n"
	if matchesGrant(a, b) {
		t.Fatal("unreviewed supplementary membership accepted")
	}
	f, e, rows := inheritanceCase(t)
	e.records().passwd += "extra:*:1900:2001::/:/usr/sbin/nologin\n"
	if f.matches(e, rows) {
		t.Fatal("additional primary member survived recheck")
	}
}

func TestPublicRefusal(t *testing.T) {
	base := *multiGroup().records()
	for name, change := range map[string]func(*publicRecords){
		"missing group file":         func(p *publicRecords) { p.group = "" },
		"unterminated group":         func(p *publicRecords) { p.group = strings.TrimSuffix(p.group, "\n") },
		"wrong UID":                  func(p *publicRecords) { p.passwd = strings.Replace(p.passwd, "1001", "1002", 1) },
		"non ASCII name":             func(p *publicRecords) { p.group += "grüp:*:88:\n" },
		"empty name":                 func(p *publicRecords) { p.group += ":*:88:\n" },
		"embedded dollar":            func(p *publicRecords) { p.group += "a$b:*:88:\n" },
		"primary repeated":           func(p *publicRecords) { p.group = strings.Replace(p.group, "2001:", "2001:reader", 1) },
		"partial":                    func(p *publicRecords) { p.complete = false },
		"absent user":                func(p *publicRecords) { p.passwd = "root:*:0:0::/:/bin/sh\n" },
		"duplicate":                  func(p *publicRecords) { p.passwd += p.passwd },
		"UID alias":                  func(p *publicRecords) { p.passwd += "alias:*:1001:3001::/:/bin/sh\n" },
		"name alias":                 func(p *publicRecords) { p.passwd += "READER:*:2002:3001::/:/bin/sh\n" },
		"wrong GID":                  func(p *publicRecords) { p.passwd = strings.Replace(p.passwd, "2001", "3001", 1) },
		"shell":                      func(p *publicRecords) { p.passwd = strings.Replace(p.passwd, "/usr/sbin/nologin", "/bin/sh", 1) },
		"extra primary":              func(p *publicRecords) { p.passwd += "second:*:2002:2001::/:/bin/sh\n" },
		"supplementary in dedicated": func(p *publicRecords) { p.group = strings.Replace(p.group, "2001:", "2001:second", 1) },
		"group alias":                func(p *publicRecords) { p.group += "alias:*:3002:\n" },
		"group name alias":           func(p *publicRecords) { p.group += "FILES:*:5001:\n" },
		"duplicate group":            func(p *publicRecords) { p.group += "files:*:2001:\n" },
		"missing primary group":      func(p *publicRecords) { p.group = strings.TrimPrefix(p.group, "files:*:2001:\n") },
		"missing supplementary":      func(p *publicRecords) { p.group = strings.Replace(p.group, "3001:reader", "3001:", 1) },
		"duplicate supplementary":    func(p *publicRecords) { p.group = strings.Replace(p.group, "reader", "reader,reader", 1) },
		"case alias member":          func(p *publicRecords) { p.group += "other:*:900:Reader\n" },
		"wheel":                      func(p *publicRecords) { p.group += "wheel:*:0:reader\n" },
		"private format":             func(p *publicRecords) { p.passwd += "x:*:1003:10::0:0::/:/bin/sh\n" },
		"unsupported password field": func(p *publicRecords) { p.passwd = strings.Replace(p.passwd, "*", "x", 1) },
		"unsupported group field":    func(p *publicRecords) { p.group += "extra:x:90:\n" },
		"malformed tail":             func(p *publicRecords) { p.group += "invalid\n" },
		"NIS":                        func(p *publicRecords) { p.passwd += "+:*:0:0::/:/bin/sh\n" },
		"embedded NUL":               func(p *publicRecords) { p.group += "extra:*:99:x\x00y\n" },
		"separator":                  func(p *publicRecords) { p.group += "extra:*:99:x,,y\n" },
		"space":                      func(p *publicRecords) { p.group += "extra:*:99:x, reader\n" },
		"unterminated":               func(p *publicRecords) { p.passwd = strings.TrimSuffix(p.passwd, "\n") },
		"CRLF":                       func(p *publicRecords) { p.group += "extra:*:123:\r\n" },
	} {
		t.Run(name, func(t *testing.T) {
			e := multiGroup()
			change(e.records())
			if *e.records() == base || matchesGrant(e, e) || matchesGrant(multiGroup(), e) {
				t.Fatal("accepted missing or inconsistent records")
			}
		})
	}
}

func TestPublicLimits(t *testing.T) {
	for _, bad := range []string{"", "01", "-1", "+1", " 9", "4294967295", "4294967296", "3a"} {
		e := multiGroup()
		e.records().group += "extra:*:" + bad + ":\n"
		if matchesGrant(e, e) {
			t.Fatalf("accepted ID %q", bad)
		}
	}
	e := grantFixture()
	line := "x:*:99:3000::/:/bin/sh"
	e.records().passwd += strings.Replace(line, "::", ":"+strings.Repeat("x", maxPublicLine-len(line))+":", 1) + "\n"
	if !matchesGrant(e, e) {
		t.Fatal("line at limit rejected")
	}
	e.records().passwd = strings.Replace(e.records().passwd, ":3000:", ":3000:x", 1)
	if matchesGrant(e, e) {
		t.Fatal("oversized line accepted")
	}
	e = grantFixture()
	count := maxPublicBytes - len(e.records().group)
	e.records().group += strings.Repeat("#"+strings.Repeat("x", 1022)+"\n", count/1024) + "#" + strings.Repeat("x", count%1024-2) + "\n"
	if len(e.records().group) != maxPublicBytes || !matchesGrant(e, e) {
		t.Fatal("file at limit rejected")
	}
	e.records().group += "#\n"
	if matchesGrant(e, e) {
		t.Fatal("oversized file accepted")
	}
}

func FuzzPublicRecords(f *testing.F) {
	p := *multiGroup().records()
	f.Add(p.passwd, p.group)
	f.Add("", "")
	f.Fuzz(func(t *testing.T, passwd, group string) {
		e := multiGroup()
		e.records().passwd, e.records().group = passwd, group
		if _, ok := reviewGrant(e); ok {
			e.records().group += "hidden:*:5500:reader\n"
			if _, ok := reviewGrant(e); ok {
				t.Fatal("hidden membership ignored")
			}
		}
	})
}
