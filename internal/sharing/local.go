// SPDX-License-Identifier: BSD-3-Clause
package sharing

type localSelection struct {
	user, group string
	target      enrollment
}

type localFacts struct {
	nonmemberDirectory              directoryEvidence
	nonmemberIDs                    identifierInventory
	nonmemberRoles                  roleInventory
	mappings                        smbInventory
	evaluation                      aclEvaluation
	requiredService                 uint64
	assignment                      permissionIntent
	members                         membershipInventory
	unique, unprivileged, dedicated bool
	qualifiedGroup                  func(groupRef) bool
	source                          publicSource
	effective                       identityView
	roles                           func() roleInventory
	ids                             identifierInventory
	lifecycle                       *credentialLifecycle
	target                          targetEvidence
	inventory                       targetInventory
	profile                         aclProfile
	acl                             rootACL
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
	e, _ := p.observeChecked(i)
	return e
}

func (p localProvider) observeChecked(i permissionIntent) (grantEvidence, readinessCheck) {
	f, ok := p.collect(i)
	if !ok || !f.unique || !f.unprivileged || !f.dedicated || f.assignment != i ||
		f.qualifiedGroup == nil || f.effective == nil || f.lifecycle == nil ||
		f.target.selected != i.target || f.lifecycle.binding.subject != i.user {
		return grantEvidence{}, checkAssignment
	}
	c := f.lifecycle.binding
	primary, groups, ok := f.members.project(i.user, i.group)
	if !ok {
		return grantEvidence{}, checkMembership
	}
	if !f.mappings.matches(f.members, c, f.lifecycle.epoch()) {
		return grantEvidence{}, checkMappings
	}
	mappings := f.mappings.capture()
	// Resolve borrowed role rows before directory or qualification callbacks
	// can change them. Only denial controls require this second principal.
	initialNonmember := f.nonmemberRoles.resolve(f.members.revision, f.lifecycle.epoch())
	history, ok := f.ids.project(i.user, groups)
	if !ok {
		return grantEvidence{}, checkIdentifiers
	}
	ids, other := f.ids.capture(), f.nonmemberIDs.capture()
	if ids == nil {
		return grantEvidence{}, checkIdentifiers
	}
	members, ok := f.members.snapshot()
	if !ok {
		return grantEvidence{}, checkMembership
	}
	if !f.inventory.isolated(f.acl) {
		return grantEvidence{}, checkGrantInputs
	}
	baseline := &localInventoryBaseline{members: members, target: f.inventory.digest()}
	if initialNonmember.complete {
		baseline.denial = f.nonmemberRoles.detached()
	}
	first := firstRecords(f.source)
	if first == nil {
		return grantEvidence{}, checkPublicRecords
	}
	g := membership{group: i.group.name, gid: i.group.gid, groupGeneration: i.group.generation,
		userGroupsGeneration: f.members.revision, primaryGID: primary, member: i.user,
		complete: true, dedicated: f.dedicated, userGroupsQualified: true}
	if primary == g.gid {
		g.primaryCount = 1
	} else {
		g.supplementary = true
		g.supplementaryCount = 1
	}
	binding := observation{user: i.user, enabled: true, fileOnly: true, unique: f.unique, unprivileged: f.unprivileged,
		group: g, secretBinding: c, acl: f.acl}
	r, ok := f.localRoster(binding, first.records, groups)
	if !ok {
		return grantEvidence{}, checkRoster
	}
	if !f.evaluation.matches(i, f.members.revision, f.acl, f.lifecycle.epoch()) {
		return grantEvidence{}, checkEffectiveACL
	}
	return grantEvidence{baseline: baseline, nonmemberDirectory: f.nonmemberDirectory, initialNonmember: initialNonmember, nonmemberRoles: f.nonmemberRoles, requiredService: f.requiredService, target: f.target, expectedProfile: f.profile, inventory: f.inventory, roles: grantRoleSource{localRoles{f.roles, f.members.revision, f.evaluation.epoch}, &baseline.roles},
		source: f.source, initialRecords: first, members: &f.members, mappings: mappings, effective: f.effective, binding: binding,
		roster: r, history: history, ids: ids, nonmemberIDs: other, lifecycle: f.lifecycle}, ""
}

func (f localFacts) localRoster(b observation, records publicRecords, groups []groupRef) (roster, bool) {
	r := roster{principal: b.user}
	for _, g := range groups {
		if !f.qualifiedGroup(g) {
			return roster{}, false
		}
		if g.gid == b.group.primaryGID {
			r.primary = g
		} else {
			r.supplementary = append(r.supplementary, g)
		}
	}
	if !records.project(b, groups, &r) {
		return roster{}, false
	}
	r.complete = true
	return r, true
}
