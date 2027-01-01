// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"cmp"
	"errors"
	"slices"
	"strings"
)

// LocalFileLimit bounds each public identity file before parsing.
const LocalFileLimit = maxPublicBytes

const (
	maxLocalRows          = 4096
	maxLocalRelationships = 32768
)

// LocalDirectory contains public local records and limited sharing checks.
// It does not establish effective NSS, credential, privilege or ACL authority.
type LocalDirectory struct {
	Users  []LocalUser
	Groups []LocalGroup
}

type LocalUser struct {
	Name                                         string
	UID, PrimaryGID                              uint32
	PrimaryGroup                                 string
	Supplementary, Candidates, Blockers, Pending []string
	NoLogin                                      bool
}

type LocalGroup struct {
	Name                                           string
	GID                                            uint32
	PrimaryMembers, SupplementaryMembers, Blockers []string
}

var errLocalDirectory = errors.New("local identity records are malformed or exceed collection limits")

// localRows applies the existing public-record syntax and size bounds while
// permitting an empty public password placeholder. Password values are never
// returned. Unsupported private records invalidate the entire observation.
func localRows(text string, fields int, accept func([]string) bool) bool {
	if len(text) == 0 || len(text) > LocalFileLimit || text[len(text)-1] != '\n' {
		return false
	}
	for line := range strings.SplitSeq(text[:len(text)-1], "\n") {
		if len(line) > maxPublicLine {
			return false
		}
		for i := range line {
			if line[i] < ' ' || line[i] > '~' {
				return false
			}
		}
		if line == "" || line[0] == '#' {
			continue
		}
		row := strings.SplitN(line, ":", fields+1)
		if len(row) != fields || !publicName(row[0]) || (row[1] != "*" && row[1] != "") || !accept(row) {
			return false
		}
	}
	return true
}

func localSystemAccount(name string) bool {
	if strings.HasPrefix(name, "_") {
		return true
	}
	switch strings.ToLower(name) {
	case "root", "toor", "daemon", "operator", "bin", "tty", "kmem", "games", "news", "man", "sshd", "smmsp", "mailnull", "bind", "unbound", "proxy", "uucp", "pop", "www", "auditdistd", "tcpdump", "hast", "nobody", "ntpd", "dhcp":
		return true
	}
	return false
}

func localSystemGroup(name string) bool {
	if strings.HasPrefix(name, "_") {
		return true
	}
	switch strings.ToLower(name) {
	case "root", "wheel", "operator", "daemon", "bin", "tty", "kmem", "sys", "mail", "sshd", "authpf", "network", "log", "audit", "auditdistd", "sudo", "admin", "administrators", "ntpd", "dhcp", "mailnull", "smmsp", "bind", "unbound", "proxy", "uucp", "dialer", "pop", "www", "tcpdump", "hast", "nobody", "nogroup", "games", "news", "man":
		return true
	}
	return false
}

// ParseLocalDirectory returns detached public names, local membership and
// candidate dedicated groups. An apparently suitable account still requires
// every pending native and service check before it can receive a grant.
func ParseLocalDirectory(passwd, group string) (LocalDirectory, error) {
	out := LocalDirectory{Users: []LocalUser{}, Groups: []LocalGroup{}}
	users := make(map[string]int)
	userNames := make(map[string][]int)
	userIDs := make(map[uint32]int)
	primary := make(map[uint32][]int)
	emptyPasswords := make([]bool, 0)
	if !localRows(passwd, 7, func(row []string) bool {
		uid, validUID := ParsePublicID(row[2])
		gid, validGID := ParsePublicID(row[3])
		if _, duplicate := users[row[0]]; duplicate || !validUID || !validGID || len(out.Users) == maxLocalRows {
			return false
		}
		name := strings.Clone(row[0])
		i := len(out.Users)
		users[name] = i
		userNames[strings.ToLower(name)] = append(userNames[strings.ToLower(name)], i)
		userIDs[uid]++
		primary[gid] = append(primary[gid], i)
		emptyPasswords = append(emptyPasswords, row[1] == "")
		out.Users = append(out.Users, LocalUser{Name: name, UID: uid, PrimaryGID: gid, NoLogin: row[6] == "/usr/sbin/nologin"})
		return true
	}) || len(out.Users) == 0 {
		return LocalDirectory{}, errLocalDirectory
	}
	groups := make(map[string]int)
	groupNames := make(map[string]int)
	groupIDs := make(map[uint32][]int)
	memberships := 0
	if !localRows(group, 4, func(row []string) bool {
		gid, validGID := ParsePublicID(row[2])
		if _, duplicate := groups[row[0]]; duplicate || !validGID || len(out.Groups) == maxLocalRows {
			return false
		}
		name := strings.Clone(row[0])
		g := LocalGroup{Name: name, GID: gid}
		if row[3] != "" {
			for who := range strings.SplitSeq(row[3], ",") {
				memberships++
				if !publicName(who) || memberships > maxLocalRelationships {
					return false
				}
				g.SupplementaryMembers = append(g.SupplementaryMembers, strings.Clone(who))
			}
		}
		groups[name] = len(out.Groups)
		groupNames[strings.ToLower(name)]++
		groupIDs[gid] = append(groupIDs[gid], len(out.Groups))
		out.Groups = append(out.Groups, g)
		return true
	}) || len(out.Groups) == 0 {
		return LocalDirectory{}, errLocalDirectory
	}

	ambiguous := make([]bool, len(out.Users))
	for i := range out.Users {
		u := &out.Users[i]
		u.Pending = []string{
			"Effective NSS lookups and local source authority remain unverified.",
			"Account enablement and administrative privileges require independent verification.",
			"Samba credentials, SID and management credential separation remain unverified.",
			"Dataset enrollment, mount safety and NFSv4 ACLs remain unverified.",
		}
		if u.UID == 0 || localSystemAccount(u.Name) {
			u.Blockers = append(u.Blockers, "This is a system or administrative account. Select a dedicated file account.")
		}
		if !u.NoLogin {
			u.Blockers = append(u.Blockers, "The login shell is not /usr/sbin/nologin. Use a file-only account.")
		}
		if emptyPasswords[i] {
			u.Blockers = append(u.Blockers, "The public password field is empty. Verify account authentication locally.")
		}
		if userIDs[u.UID] != 1 {
			u.Blockers = append(u.Blockers, "Another local account uses this UID. Resolve the identity alias.")
			ambiguous[i] = true
		}
		if len(userNames[strings.ToLower(u.Name)]) != 1 {
			u.Blockers = append(u.Blockers, "Local account names differ only by letter case. Resolve the name alias.")
			ambiguous[i] = true
		}
		matches := groupIDs[u.PrimaryGID]
		if len(matches) != 1 {
			u.Blockers = append(u.Blockers, "The primary GID must identify exactly one local group. Repair the group assignment.")
		} else {
			u.PrimaryGroup = out.Groups[matches[0]].Name
		}
	}

	for i := range out.Groups {
		g := &out.Groups[i]
		unsafe := false
		if g.GID == 0 || localSystemGroup(g.Name) {
			g.Blockers = append(g.Blockers, "This is a system or administrative group. Choose a dedicated file group.")
			unsafe = true
		}
		if len(groupIDs[g.GID]) != 1 || groupNames[strings.ToLower(g.Name)] != 1 {
			g.Blockers = append(g.Blockers, "The group name or GID is ambiguous. Resolve the group alias.")
			unsafe = true
		}
		affected := make(map[int]bool)
		counts := make(map[int]int)
		for _, j := range primary[g.GID] {
			memberships++
			if memberships > maxLocalRelationships {
				return LocalDirectory{}, errLocalDirectory
			}
			g.PrimaryMembers = append(g.PrimaryMembers, out.Users[j].Name)
			affected[j] = true
			counts[j]++
		}
		unknown := false
		for _, who := range g.SupplementaryMembers {
			j, exact := users[who]
			if !exact {
				unknown = true
				for _, alias := range userNames[strings.ToLower(who)] {
					memberships++
					if memberships > maxLocalRelationships {
						return LocalDirectory{}, errLocalDirectory
					}
					affected[alias] = true
				}
				continue
			}
			if !affected[j] || out.Users[j].PrimaryGID != g.GID {
				// List the group once even when its source repeats a member.
				if counts[j] == 0 {
					out.Users[j].Supplementary = append(out.Users[j].Supplementary, g.Name)
				}
			}
			affected[j] = true
			counts[j]++
		}
		if unknown {
			g.Blockers = append(g.Blockers, "A listed member has no exact local account. Repair the member name or account.")
			unsafe = true
		}
		duplicate, alias := false, false
		for j, count := range counts {
			duplicate = duplicate || count != 1
			alias = alias || ambiguous[j]
		}
		if duplicate || alias {
			g.Blockers = append(g.Blockers, "Membership is duplicated or identifies an ambiguous account. Repair the membership records.")
			unsafe = true
		}
		if unsafe {
			for j := range affected {
				out.Users[j].Blockers = append(out.Users[j].Blockers, "A primary or supplementary group is privileged or has inconsistent records. Review group membership.")
			}
		}
		if len(g.PrimaryMembers)+len(g.SupplementaryMembers) != 1 {
			g.Blockers = append(g.Blockers, "A dedicated group must have exactly one local membership entry.")
		}
		slices.Sort(g.PrimaryMembers)
		slices.Sort(g.SupplementaryMembers)
	}
	// Account blockers are complete after all groups have been inspected.
	// Apply them to sole-member groups without depending on input ordering.
	for i := range out.Groups {
		g := &out.Groups[i]
		if len(g.PrimaryMembers)+len(g.SupplementaryMembers) == 1 {
			members := g.PrimaryMembers
			if len(members) == 0 {
				members = g.SupplementaryMembers
			}
			if j, ok := users[members[0]]; ok && (len(out.Users[j].Blockers) != 0 || 1+len(out.Users[j].Supplementary) > maxGroups) {
				g.Blockers = append(g.Blockers, "The only local member has account or membership blockers. Review that account.")
			}
		}
	}
	for i := range out.Users {
		u := &out.Users[i]
		slices.Sort(u.Supplementary)
		u.Supplementary = slices.Compact(u.Supplementary)
		if 1+len(u.Supplementary) > maxGroups {
			u.Blockers = append(u.Blockers, "The account exceeds the supported group observation limit.")
		}
		slices.Sort(u.Blockers)
		u.Blockers = slices.Compact(u.Blockers)
		if len(u.Blockers) == 0 {
			for _, j := range groupIDs[u.PrimaryGID] {
				if len(out.Groups[j].Blockers) == 0 {
					u.Candidates = append(u.Candidates, out.Groups[j].Name)
				}
			}
			for _, name := range u.Supplementary {
				if len(out.Groups[groups[name]].Blockers) == 0 {
					u.Candidates = append(u.Candidates, name)
				}
			}
			slices.Sort(u.Candidates)
			if len(u.Candidates) == 0 {
				u.Blockers = append(u.Blockers, "No local group has this account as its only member. Select or prepare a dedicated group.")
			}
		}
	}
	slices.SortFunc(out.Users, func(a, b LocalUser) int { return cmp.Compare(a.Name, b.Name) })
	slices.SortFunc(out.Groups, func(a, b LocalGroup) int { return cmp.Compare(a.Name, b.Name) })
	return out, nil
}
