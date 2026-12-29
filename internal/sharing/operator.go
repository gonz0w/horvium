// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "sync"

type localAction uint8

const (
	prepareAccess localAction = iota + 1
	rotateAccess
	removeAccess
)

type operatorOutcome uint8

const (
	accessRefused operatorOutcome = iota
	accessPrepared
	accessUnchanged
	accessRotated
	accessRemoved
	accessUncertain
)

// Only the owner supplies a live, non-reusable session identity, independent
// action policy and private details. This does not authenticate an operator.
type operatorSession struct {
	actor, session uint64
	administrator  bool
}

type operatorBackend interface {
	localBackend
	rotationSource
	removalSource
	liveSession() operatorSession
	rotationDetails(localSelection, uint64) (rotationRequest, bool)
	removalDetails(localSelection, uint64) (removalRequest, bool)
}

type groupRights struct{ root, childDirs, childFiles rights }

func (a rootACL) groupRights() groupRights { return groupRights{a.root, a.childDirs, a.childFiles} }

// The reference has process-local identity only. No session, handle,
// credential material or mutable evidence is returned to the reviewer.
type operatorReview struct {
	reference                           *byte
	action                              localAction
	operation, actor, revision, expires uint64
	selection                           localSelection
	user                                account
	group                               groupRef
	membershipRevision, aclGeneration   uint64
	before, after                       groupRights
	credentialBefore, credentialAfter   uint64
	disruptsSessions                    bool
}

type pendingAction struct {
	// Detached values only. No provider callbacks survive the preview.
	identities    identityPins
	historyPolicy permissionAuthority
	review        operatorReview
	session       operatorSession
	policy        permissionAuthority
	prepare       permissionReview
	rotate        rotationRequest
	remove        removalRequest
}

// Keep the same session and action decision through every existing
// authority check, including those after publishing intent.
type operatorGuard struct {
	operatorBackend
	active *pendingAction
	claim  *operationClaim
}

func (g *operatorGuard) check(a permissionAuthority, now uint64) (permissionAuthority, uint64) {
	p := g.active
	if p == nil || a.actor != p.session.actor || g.liveSession() != p.session {
		return permissionAuthority{}, now
	}
	if p.policy == (permissionAuthority{}) {
		p.policy = a
	}
	if a != p.policy {
		return permissionAuthority{}, now
	}
	return a, now
}

func (g *operatorGuard) resolve(s localSelection) (permissionIntent, bool) {
	if g.claim != nil {
		i := g.claim.scope.intent
		if s != (localSelection{i.user.name, i.group.name, i.target}) {
			return permissionIntent{}, false
		}
	}
	i, ok := g.operatorBackend.resolve(s)
	return i, ok && (g.claim == nil || i == g.claim.scope.intent)
}

// Preparation rechecks the pinned intent directly. Also require that
// the operator's original names still resolve to that same assignment.
func (g *operatorGuard) collect(i permissionIntent) (localFacts, bool) {
	selection := localSelection{i.user.name, i.group.name, i.target}
	if got, ok := g.resolve(selection); !ok || got != i {
		return localFacts{}, false
	}
	f, ok := g.operatorBackend.collect(i)
	if g.claim != nil {
		f.requiredService = g.claim.scope.service
	}
	return f, ok
}

func (g *operatorGuard) authority(i permissionIntent) (permissionAuthority, uint64) {
	return g.check(g.operatorBackend.authority(i))
}
func (g *operatorGuard) rotationAuthority(r rotationRequest) (permissionAuthority, uint64) {
	return g.check(g.operatorBackend.rotationAuthority(r))
}
func (g *operatorGuard) removalAuthority(r removalRequest) (permissionAuthority, uint64) {
	return g.check(g.operatorBackend.removalAuthority(r))
}

// This owner exclusively holds its local workflow. Serialize review and
// consumption as well as the lower-level workflow calls.
type localOperator struct {
	historyPin          historyPermit // Last accepted sequence for this open operator.
	mu                  sync.Mutex
	guard               *operatorGuard
	local               *localPermissions
	pending             *pendingAction
	last, lastAccessRun uint64
	reopenRequired      bool
	closed              bool
}

func openOperator(b operatorBackend, s permissionStore, installation uint64, head [32]byte) (*localOperator, bool) {
	if b == nil {
		return nil, false
	}
	guard := &operatorGuard{operatorBackend: b}
	local, ok := openLocalPermissions(guard, s, installation, head)
	if !ok {
		return nil, false
	}
	return &localOperator{guard: guard, local: local, last: local.last}, true
}

func (o *localOperator) review(action localAction, op uint64, s localSelection) (operatorReview, bool) {
	if !o.mu.TryLock() {
		return operatorReview{}, false
	}
	defer o.mu.Unlock()
	if o.closed || o.reopenRequired || op <= o.last || !publicName(s.user) || !publicName(s.group) || s.target.poolGUID == 0 || s.target.filesystemGUID == 0 || s.target.revision == 0 {
		return operatorReview{}, false
	}
	session := o.guard.liveSession()
	if !session.administrator || session.actor == 0 || session.session == 0 {
		return operatorReview{}, false
	}
	p := &pendingAction{session: session}
	slots := changeRecords
	if action == prepareAccess {
		slots = preparationRecords
	}
	if !o.beginAction(p, slots) {
		return operatorReview{}, false
	}
	defer o.endAction()
	var g grantReview
	var pins withdrawalPins
	switch action {
	case prepareAccess:
		r, ok := o.local.selectLocal(op, s)
		if !ok {
			return operatorReview{}, false
		}
		p.prepare = r
		g = grantReview(r.plan.scope)
	case rotateAccess, removeAccess:
		var ok bool
		g, ok = o.reviewEstablished(p, action, op, s, &pins)
		if !ok {
			return operatorReview{}, false
		}
	default:
		return operatorReview{}, false
	}
	if o.historyPin.count != 0 && !o.checkActionHistory(p, false, 0) {
		return operatorReview{}, false
	}
	if !pins.grants.valid() {
		return operatorReview{}, false
	}
	p.identities = pins.identityPins
	b := g.binding
	r := operatorReview{reference: new(byte), action: action, operation: op, actor: session.actor, revision: p.policy.revision, expires: p.policy.expires, selection: s,
		user: b.user, group: groupRef{b.group.group, b.group.gid, b.group.groupGeneration}, membershipRevision: b.group.userGroupsGeneration,
		aclGeneration: b.acl.generation, before: b.acl.groupRights(), after: b.acl.groupRights(), credentialBefore: b.secretBinding.generation,
		credentialAfter: b.secretBinding.generation, disruptsSessions: action != prepareAccess}
	switch action {
	case prepareAccess:
		r.before = p.prepare.plan.before.groupRights()
	case rotateAccess:
		r.credentialAfter = p.rotate.next.generation
	case removeAccess:
		r.after = groupRights{}
		r.credentialAfter = 0
	}
	p.review = r
	o.pending, o.last = p, op
	return r, true
}

func (o *localOperator) reviewEstablished(p *pendingAction, action localAction, op uint64, s localSelection, pins *withdrawalPins) (grantReview, bool) {
	l := o.local
	j, g, ok := l.completedGrant(l.last, s)
	if !ok {
		return grantReview{}, false
	}
	if action == rotateAccess {
		r, ok := o.guard.rotationDetails(s, op)
		if !ok || r.selection != s || r.operation != op || r.grant != l.last || !r.matches(g) {
			return grantReview{}, false
		}
		decision := func() permissionAuthority { return l.validDecision(o.guard.rotationAuthority(r)) }
		if decision() == (permissionAuthority{}) {
			return grantReview{}, false
		}
		tree := o.guard.rotationTree(r)
		live := l.rotationBaseline(j, g, r, pins, tree)
		if live == nil || !j.currentHead() || decision() == (permissionAuthority{}) ||
			!r.preservesTree(tree, g.binding.acl, nil) {
			return grantReview{}, false
		}
		pins.grants.retain(g.activeCheck(live))
		p.rotate = r
	} else {
		r, ok := o.guard.removalDetails(s, op)
		if !ok || r.selection != s || r.operation != op || r.preparation != l.last || l.removalDecision(o.guard, r) == (permissionAuthority{}) {
			return grantReview{}, false
		}
		live, _, valid := l.removalBaseline(j, g, r, pins)
		if !valid || !j.currentHead() || l.removalDecision(o.guard, r) == (permissionAuthority{}) {
			return grantReview{}, false
		}
		pins.grants.retain(g.activeCheck(live))
		p.remove = r
	}
	return g, pins.grants.valid()
}

func (o *localOperator) cancel(r operatorReview) bool {
	if !o.mu.TryLock() {
		return false
	}
	defer o.mu.Unlock()
	if o.pending == nil || o.pending.review != r || o.guard.liveSession() != o.pending.session {
		return false
	}
	o.pending = nil
	if r.action == prepareAccess {
		o.local.clearPreview()
	}
	return true
}

func (o *localOperator) confirm(r operatorReview) operatorOutcome {
	if !o.mu.TryLock() {
		return accessRefused
	}
	defer o.mu.Unlock()
	p := o.pending
	if p == nil || r.reference != p.review.reference {
		return accessRefused
	}
	// Consume a matching reference even if its summary was edited or its
	// session expired. A stale reference cannot cancel a newer review.
	o.pending = nil
	if p.review.action == prepareAccess {
		defer o.local.clearPreview()
	}
	if r != p.review || o.guard.liveSession() != p.session {
		return accessRefused
	}
	if !o.beginAction(p, changeRecords) {
		return accessRefused
	}
	defer o.endAction()
	switch r.action {
	case prepareAccess:
		switch o.local.apply(p.prepare) {
		case permissionPrepared:
			return accessPrepared
		case permissionUnchanged:
			return accessUnchanged
		case permissionUncertain:
			return accessUncertain
		}
	case rotateAccess:
		switch o.local.rotateReviewed(p.rotate, p.identities) {
		case rotationComplete:
			return accessRotated
		case rotationUncertain:
			return accessUncertain
		}
	case removeAccess:
		switch o.local.removeReviewed(p.remove, p.identities) {
		case removalComplete:
			return accessRemoved
		case removalUncertain:
			return accessUncertain
		}
	}
	return accessRefused
}
