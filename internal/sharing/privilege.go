// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The source must include effective authority, including indirect roles.
// It supplies no credentials and cannot grant or change privileges.
type privilegeSource interface {
	privileges() privilegeSnapshot
}

type privilegeSnapshot struct {
	revision uint64
	complete bool
	rows     []privilegeRow
}

type privilegeRow struct {
	key             idKey
	generation      uint64
	denied, granted privilege
}

type privilege uint8

const (
	hostAdmin privilege = 1 << iota
	managementAccess
	helperAccess
	sambaAdmin
	allPrivileges = hostAdmin | managementAccess | helperAccess | sambaAdmin
)

// Consume each expected key exactly once. The account and groups have
// already passed roster and assignment validation. No borrowed rows survive.
func (p privilegeSnapshot) excludesAdmin(user account, groups []groupRef) bool {
	if !p.complete || p.revision == 0 || len(groups) > maxGroups || len(p.rows) != 2+len(groups) {
		return false
	}
	pending := make(map[idKey]uint64, len(p.rows))
	pending[idKey{uid: user.uid}] = user.generation
	pending[idKey{sid: user.sid}] = user.generation
	for _, g := range groups {
		pending[idKey{gid: g.gid}] = g.generation
	}
	for _, row := range p.rows {
		generation, ok := pending[row.key]
		if !ok || row.generation != generation || row.granted != 0 || row.denied != allPrivileges {
			return false
		}
		delete(pending, row.key)
	}
	return len(pending) == 0
}
