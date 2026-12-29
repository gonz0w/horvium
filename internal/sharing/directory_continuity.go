// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"slices"
	"strings"
)

// Keep a comparison for one workflow only. The two reads around each
// lookup still have to agree byte for byte. Between observations ignore
// comments, ordering and fields outside the public identity projection.
type directoryPin struct {
	revision uint64
	digest   [sha256.Size]byte
}

func (p *directoryPin) observe(revision uint64, records publicRecords) bool {
	if !records.complete || revision == 0 || p.revision != 0 && p.revision != revision {
		return false
	}
	// publicRows bounds the files and excludes embedded delimiters.
	// Keep duplicate rows and members, even for unrelated accounts.
	var rows []string
	if !publicRows(records.passwd, 7, func(r []string) bool {
		rows = append(rows, "u:"+r[0]+":"+r[2]+":"+r[3]+":"+r[6])
		return true
	}) || !publicRows(records.group, 4, func(r []string) bool {
		members := strings.Split(r[3], ",")
		slices.Sort(members)
		rows = append(rows, "g:"+r[0]+":"+r[2]+":"+strings.Join(members, ","))
		return true
	}) {
		return false
	}
	slices.Sort(rows)
	current := directoryPin{revision, sha256.Sum256([]byte(strings.Join(rows, "\n")))}
	if p.revision == 0 {
		*p = current
	}
	return *p == current
}

// A read-only comparison must never initialize a missing preview.
func (p directoryPin) matches(revision uint64, records publicRecords) bool {
	return p.revision != 0 && p.observe(revision, records)
}
