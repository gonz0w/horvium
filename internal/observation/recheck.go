// SPDX-License-Identifier: BSD-3-Clause
package observation

import (
	"context"
	"strconv"
	"strings"

	"github.com/gonz0w/horvium/internal/sharing"
)

type AccessChange struct{ Field, Before, After string }

// AccessIdentifiers keeps the validated baseline visible during reselection.
type AccessIdentifiers struct {
	UID, PrimaryGID, DedicatedGID uint32
	DatasetGUID, PoolGUID         string
}

type AccessRecheck struct {
	Original          *AccessIdentifiers `json:"-"`
	Selection         AccessSelection
	CurrentGeneration string
	Changes           []AccessChange
	Preview           *AccessPreview
}

func (m *Manager) AccessRecheck(ctx context.Context, s AccessSelection) (AccessRecheck, error) {
	if s.Dataset == "" {
		return AccessRecheck{}, ErrQuery
	}
	return m.access(ctx, s, true)
}

// RefreshAccess validates the comparison before reserving collection. If
// publication already advanced, another refresh could evict the baseline.
// Return the validated comparison so the caller can display newer evidence
// without resolving the baseline a second time.
func (m *Manager) RefreshAccess(ctx context.Context, s AccessSelection) (bool, AccessRecheck, error) {
	result, err := m.AccessRecheck(ctx, s)
	if err != nil {
		return false, AccessRecheck{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, AccessRecheck{}, err
	}
	if _, err := m.resolve(s.Generation); err != nil {
		return false, AccessRecheck{}, err
	}
	if m.current.id != s.Generation || m.collecting {
		return false, result, nil
	}
	err = m.refreshLocked()
	return err == nil, result, err
}

// Membership names are sorted by discovery. Include their numeric bindings
// so a group replaced under the same name cannot silently carry forward.
func supplementary(g *generation, u sharing.LocalUser) string {
	if len(u.Supplementary) == 0 {
		return "None"
	}
	ids := make(map[string]uint32)
	for _, group := range g.identities.directory.Groups {
		ids[group.Name] = group.GID
	}
	names := make([]string, 0, len(u.Supplementary))
	for _, name := range u.Supplementary {
		names = append(names, name+" ("+accessID(ids[name])+")")
	}
	return strings.Join(names, ", ")
}

func accessID(id uint32) string { return strconv.FormatUint(uint64(id), 10) }

func mountID(g *generation, dataset string) [2]int32 {
	for _, r := range g.mounts.Records {
		if r.Type == "zfs" && r.Source == dataset {
			return r.FSID
		}
	}
	return [2]int32{}
}

func compareAccess(old, latest *generation, a, b AccessPreview) []AccessChange {
	var changes []AccessChange
	add := func(field, before, after string) {
		if before == after {
			return
		}
		if before == "" {
			before = "(none)"
		}
		if after == "" {
			after = "(none)"
		}
		changes = append(changes, AccessChange{field, before, after})
	}
	if b.User.Name == "" {
		add("User", a.User.Name, "No longer observed")
		add("UID", accessID(a.User.UID), "No longer observed")
		add("Primary GID", accessID(a.User.PrimaryGID), "No longer observed")
	} else {
		add("UID", accessID(a.User.UID), accessID(b.User.UID))
		add("Primary group", a.User.PrimaryGroup, b.User.PrimaryGroup)
		add("Primary GID", accessID(a.User.PrimaryGID), accessID(b.User.PrimaryGID))
		add("Supplementary groups", supplementary(old, a.User), supplementary(latest, b.User))
		add("Account blockers", strings.Join(a.User.Blockers, " "), strings.Join(b.User.Blockers, " "))
	}
	if b.Group.Name == "" {
		add("Group", a.Group.Name, "No longer observed")
		add("GID", accessID(a.Group.GID), "No longer observed")
	} else {
		add("GID", accessID(a.Group.GID), accessID(b.Group.GID))
		add("Primary members", strings.Join(a.Group.PrimaryMembers, ", "), strings.Join(b.Group.PrimaryMembers, ", "))
		add("Supplementary members", strings.Join(a.Group.SupplementaryMembers, ", "), strings.Join(b.Group.SupplementaryMembers, ", "))
		add("Group blockers", strings.Join(a.Group.Blockers, " "), strings.Join(b.Group.Blockers, " "))
	}
	if b.Dataset.Name == "" {
		add("Dataset", a.Dataset.Name, "No longer observed")
		add("Dataset GUID", a.Dataset.GUID, "No longer observed")
	} else {
		add("Dataset GUID", a.Dataset.GUID, b.Dataset.GUID)
	}
	if b.Pool.Name == "" {
		add("Pool", a.Pool.Name, "No longer observed")
		add("Pool GUID", a.Pool.GUID, "No longer observed")
		return changes
	}
	add("Pool GUID", a.Pool.GUID, b.Pool.GUID)
	add("Pool health", a.Pool.Health, b.Pool.Health)
	if b.Dataset.Name == "" {
		return changes
	}
	add("Mount state", a.Mount.State, b.Mount.State)
	add("Mount point", a.Mount.Path, b.Mount.Path)
	if a.Mount.State == "mounted" && b.Mount.State == "mounted" {
		add("Read-only mount", strconv.FormatBool(a.Mount.IsReadOnly()), strconv.FormatBool(b.Mount.IsReadOnly()))
		add("Nested mounts", strconv.Itoa(*a.Mount.Nested), strconv.Itoa(*b.Mount.Nested))
		if mountID(old, a.Dataset.Name) != mountID(latest, b.Dataset.Name) {
			add("Filesystem identifier", "Previously observed", "Different identifier")
		}
	}
	add("Storage blockers", strings.Join(a.Blockers, " "), strings.Join(b.Blockers, " "))
	return changes
}
