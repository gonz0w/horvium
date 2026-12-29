// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"strings"
)

// Separate enumerations of the local Samba accounts and all active
// credential bindings. Labels identify credentials only within this
// observation. They are neither secrets nor persistent identifiers.
type smbInventory struct {
	complete, local bool
	membership      uint64
	epoch           serviceEpoch
	mappings        []smbMapping
	active          []activeBinding
}

type smbMapping struct {
	user    account
	enabled bool
}

type activeBinding struct {
	binding credential
	label   uint64
}

// Membership has independently established unique names and UIDs. Users
// without SMB accounts need no mapping. Disabled mappings still reserve IDs.
func (h smbInventory) matches(m membershipInventory, want credential, epoch serviceEpoch) bool {
	if !h.complete || !h.local || h.membership == 0 || h.membership != m.revision || h.epoch != epoch ||
		len(m.users) > maxMembershipRows || len(h.mappings) == 0 || len(h.mappings) > maxMembershipRows ||
		len(h.active) == 0 || len(h.active) > len(h.mappings) {
		return false
	}
	users := make(map[uint32]resolvedUser, len(m.users))
	for _, u := range m.users {
		users[u.uid] = u
	}
	names := make(map[string]bool)
	sids := make(map[localSID]bool)
	pending := make(map[account]bool)
	for _, row := range h.mappings {
		u := row.user
		local, ok := users[u.uid]
		if !ok || !localID(u.uid) || !publicName(u.name) || u.name != local.name || u.generation != local.generation ||
			u.sid.domain != want.subject.sid.domain || u.sid.rid == 0 || sids[u.sid] || names[strings.ToLower(u.name)] {
			return false
		}
		delete(users, u.uid)
		names[strings.ToLower(u.name)] = true
		sids[u.sid] = true
		if row.enabled {
			if !local.enabled {
				return false
			}
			pending[u] = true
		}
	}
	labels := make(map[uint64]bool)
	found := false
	for _, row := range h.active {
		c := row.binding
		if len(c.subject.name) > maxNameBytes || !pending[c.subject] || !c.active || !c.smbOnly || c.generation == 0 || row.label == 0 || labels[row.label] {
			return false
		}
		labels[row.label] = true
		delete(pending, c.subject)
		if c == want {
			found = true
		}
	}
	return found && len(pending) == 0
}

// Retain bounded copies only until the final grant check. Even valid
// replacements of borrowed rows during provider callbacks invalidate the run.
type mappingCheck struct {
	live     smbInventory
	mappings []smbMapping
	active   []activeBinding
}

func (h smbInventory) capture() *mappingCheck {
	return &mappingCheck{h, slices.Clone(h.mappings), slices.Clone(h.active)}
}

// Held and removed samples may change the selected credential. Their
// transition checks validate that change separately. Bound untrusted rows
// before copying and compare labels only within this one observation.
func (h smbInventory) captureRecovery() *mappingCheck {
	if len(h.mappings) > maxMembershipRows || len(h.active) > len(h.mappings) {
		return nil
	}
	return h.capture()
}

func (c *mappingCheck) sameRows() bool {
	return c != nil && slices.Equal(c.live.mappings, c.mappings) && slices.Equal(c.live.active, c.active)
}

func (c *mappingCheck) unchanged(m membershipInventory, want credential, epoch serviceEpoch) bool {
	return c.sameRows() && c.live.matches(m, want, epoch)
}
