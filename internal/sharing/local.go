// SPDX-License-Identifier: BSD-3-Clause
package sharing

type localSelection struct {
	user, group string
	target      enrollment
}

type localFacts struct {
	assignment                      permissionIntent
	groupRevision                   uint64
	unique, unprivileged, dedicated bool
	// The effective reverse lookup includes primary and supplementary
	// membership, including identities absent from the public files.
	soleMember     func(groupRef) (account, bool)
	qualifiedGroup func(groupRef) bool
	source         publicSource
	effective      identityView
	roles          privilegeSource
	history        idHistory
	lifecycle      *credentialLifecycle
	target         targetEvidence
	inventory      targetInventory
	profile        aclProfile
	acl            rootACL
}

type localBackend interface {
	resolve(localSelection) (permissionIntent, bool)
	collect(permissionIntent) (localFacts, bool)
	authority(permissionIntent) (permissionAuthority, uint64)
	change(permissionReview) bool
}

type localPermissions struct {
	*permissionWorkflow
	backend localBackend
}

// Selection uses a separately commissioned, qualified assignment. The
// backend must refuse ambiguous or nonlocal identities and supply a coherent
// view per observation. A name never substitutes for the pinned assignment.
type localProvider struct{ localBackend }

func openLocalPermissions(b localBackend, s permissionStore, installation uint64, head [32]byte) (*localPermissions, bool) {
	if b == nil {
		return nil, false
	}
	w, ok := openPermissions(localProvider{b}, s, installation, head)
	if !ok {
		return nil, false
	}
	return &localPermissions{w, b}, true
}

func (p *localPermissions) selectLocal(op uint64, s localSelection) (permissionReview, bool) {
	if !publicName(s.user) || !publicName(s.group) || s.target.poolGUID == 0 ||
		s.target.filesystemGUID == 0 || s.target.revision == 0 {
		return permissionReview{}, false
	}
	return p.previewWith(op, func() (permissionIntent, bool) {
		i, ok := p.backend.resolve(s)
		return i, ok && i.user.name == s.user && i.group.name == s.group && i.target == s.target
	})
}

// Rebuild from independent inputs on every preview, precondition check,
// confirmation and recovery inspection. No provider-supplied roster or
// previously successful selection is reused.
func (p localProvider) observe(i permissionIntent) grantEvidence {
	f, ok := p.collect(i)
	if !ok || !f.unique || !f.unprivileged || !f.dedicated || f.soleMember == nil || f.assignment != i || f.groupRevision == 0 ||
		f.qualifiedGroup == nil || f.effective == nil || f.lifecycle == nil ||
		f.target.selected != i.target || f.lifecycle.binding.subject != i.user {
		return grantEvidence{}
	}
	c := f.lifecycle.binding
	first := firstRecords(f.source)
	if first == nil {
		return grantEvidence{}
	}
	member, ok := f.soleMember(i.group)
	if !ok || member != i.user {
		return grantEvidence{}
	}
	u, ok := f.effective.userByName(i.user.name)
	if !ok || u.name != i.user.name || u.uid != i.user.uid || u.generation != i.user.generation ||
		!u.enabled || !u.fileOnly || u.shell != "/usr/sbin/nologin" || !localID(u.primary) {
		return grantEvidence{}
	}
	g := membership{group: i.group.name, gid: i.group.gid, groupGeneration: i.group.generation,
		userGroupsGeneration: f.groupRevision, primaryGID: u.primary, member: member,
		complete: true, dedicated: f.dedicated, userGroupsQualified: true}
	if u.primary == g.gid {
		g.primaryCount = 1
	} else {
		g.supplementary = true
		g.supplementaryCount = 1
	}
	binding := observation{user: i.user, enabled: u.enabled, fileOnly: u.fileOnly, unique: f.unique, unprivileged: f.unprivileged,
		group: g, secretBinding: c, acl: f.acl}
	r, ok := f.localRoster(binding, first.records)
	if !ok {
		return grantEvidence{}
	}
	return grantEvidence{target: f.target, expectedProfile: f.profile, inventory: f.inventory, roles: f.roles,
		source: f.source, initialRecords: first, effective: f.effective, binding: binding,
		roster: r, history: f.history, lifecycle: f.lifecycle}
}

func (f localFacts) localRoster(b observation, records publicRecords) (roster, bool) {
	ids, ok := f.effective.effectiveGroups(b.user.uid)
	if !ok || len(ids) == 0 || len(ids) > maxGroups {
		return roster{}, false
	}
	r := roster{principal: b.user}
	groups := make([]groupRef, 0, len(ids))
	seen := make(map[uint32]bool, len(ids))
	// A lookup can reuse its scratch buffer on the very next call.
	for _, id := range append([]uint32(nil), ids...) {
		if !localID(id) || seen[id] {
			return roster{}, false
		}
		seen[id] = true
		g, ok := f.effective.groupByGID(id)
		if !ok || g.gid != id || !publicName(g.name) || g.generation == 0 || !f.qualifiedGroup(g) {
			return roster{}, false
		}
		groups = append(groups, g)
		if id == b.group.primaryGID {
			r.primary = g
		} else {
			r.supplementary = append(r.supplementary, g)
		}
	}
	if !seen[b.group.primaryGID] || !seen[b.group.gid] || !records.project(b, groups, &r) {
		return roster{}, false
	}
	r.complete = true
	return r, true
}
