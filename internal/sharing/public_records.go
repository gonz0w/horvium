// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strconv"
	"strings"
)

// Synthetic decoder limits, not qualified host collection budgets.
const (
	maxPublicBytes = 1 << 20
	maxPublicLine  = 4096
)

// Supplied public records only. No filesystem access, secrets, or evidence
// of NSS authority. The producer must rule out truncation at a row boundary.
type publicRecords struct {
	passwd, group string
	complete      bool
}

// Read the entire input, including unrelated rows after a match. Only the
// bounded reviewed projection survives this comparison, never the source.
func publicRows(text string, fields int, accept func([]string) bool) bool {
	if len(text) == 0 || len(text) > maxPublicBytes || text[len(text)-1] != '\n' {
		return false
	}
	for line := range strings.SplitSeq(text[:len(text)-1], "\n") {
		if len(line) > maxPublicLine {
			return false
		}
		for i := 0; i < len(line); i++ {
			if line[i] < ' ' || line[i] > '~' {
				return false
			}
		}
		if line == "" || line[0] == '#' {
			continue
		}
		row := strings.SplitN(line, ":", fields+1)
		if len(row) != fields || !publicName(row[0]) || row[1] != "*" || !accept(row) {
			return false
		}
	}
	return true
}

func publicName(name string) bool {
	if len(name) == 0 || len(name) > maxNameBytes || name[0] == '-' {
		return false
	}
	for i, c := range name {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_', c == '-', c == '.':
		case c == '$' && i == len(name)-1 && i > 0:
		default:
			return false
		}
	}
	return true
}

// ParsePublicID accepts canonical decimal UIDs and GIDs from public records.
// System rows can have ID zero. Grants require separate, stricter checks.
func ParsePublicID(s string) (uint32, bool) {
	if len(s) == 0 || len(s) > 10 || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	id, err := strconv.ParseUint(s, 10, 32)
	return uint32(id), err == nil && uint32(id) != ^uint32(0)
}

func (p publicRecords) matches(s observation, groups []groupRef) bool {
	return p.project(s, groups, nil)
}

// Populate reverse rows only from validated public records. Callers must
// discard the entire projection if any later row fails validation.
func (p publicRecords) project(s observation, groups []groupRef, reverse *roster) bool {
	return p.projectAccount(s, groups, reverse, true)
}

// A denial control can share ordinary groups with other users. Only
// the grant projection enforces sole membership of its dedicated group.
func (p publicRecords) projectAccount(s observation, groups []groupRef, reverse *roster, dedicated bool) bool {
	if !p.complete {
		return false
	}
	found := false
	accountsOK := publicRows(p.passwd, 7, func(row []string) bool {
		uid, uok := ParsePublicID(row[2])
		gid, gok := ParsePublicID(row[3])
		if !uok || !gok {
			return false
		}
		if uid != s.user.uid && !strings.EqualFold(row[0], s.user.name) {
			// Primary members need not appear in the group member list.
			return !dedicated || gid != s.group.gid
		}
		if found || row[0] != s.user.name || uid != s.user.uid ||
			gid != s.group.primaryGID || row[6] != "/usr/sbin/nologin" {
			return false
		}
		found = true
		return true
	})
	if !accountsOK || !found {
		return false
	}

	// Keep the names indexed after consuming a GID so a later alias or
	// duplicate cannot pass as an unrelated group.
	names := make(map[string]bool, len(groups))
	expected := make(map[uint32]groupRef, len(groups))
	for _, g := range groups {
		key := strings.ToLower(g.name)
		if names[key] {
			return false
		}
		names[key] = true
		expected[g.gid] = g
	}
	seen := make(map[uint32]bool, len(groups))
	ok := publicRows(p.group, 4, func(row []string) bool {
		gid, valid := ParsePublicID(row[2])
		if !valid {
			return false
		}
		ref, reviewed := expected[gid]
		knownName := names[strings.ToLower(row[0])]
		if knownName != reviewed || (reviewed && (ref.name != row[0] || seen[gid])) {
			return false
		}
		member := false
		if row[3] != "" {
			for who := range strings.SplitSeq(row[3], ",") {
				if !publicName(who) {
					return false
				}
				if strings.EqualFold(who, s.user.name) {
					if member || who != s.user.name {
						return false
					}
					member = true
				} else if dedicated && gid == s.group.gid {
					return false
				}
			}
		}
		if member != (reviewed && gid != s.group.primaryGID) {
			return false
		}
		if reviewed {
			seen[gid] = true
			if reverse != nil {
				record := groupRecord{group: ref, qualified: true}
				if member {
					record.supplementary = []account{s.user}
				} else {
					reverse.primaryRecords = append(reverse.primaryRecords, primaryRecord{s.user, ref})
				}
				reverse.groups = append(reverse.groups, record)
			}
		}
		return true
	})
	return ok && len(seen) == len(expected)
}
