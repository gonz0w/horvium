// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The owner supplies observations from a completed exercise. Recovery
// never stops a service or makes a connection. Zero controls and a zero
// trace leave an ordinary populated comparison unchanged.
type continuityControl struct {
	deniedContexts                                   [5][2]uint64
	heldContexts                                     [2]uint64
	contexts                                         [5][2]uint64
	requested                                        bool
	priorManagement, helper, priorHelper, nextHelper uint64
	unrelated, incarnation                           uint64
	heldSessions, handles                            [2]uint64
	sessions                                         [5][2]uint64
}

type componentState uint8

const (
	componentRunning componentState = iota + 1
	componentStopped
)

type componentObservation struct {
	instance, generation uint64
	state                componentState
}

type continuityClient struct {
	heldIdentity                sessionIdentity // After baseline, recheck the still-open session.
	deniedProof                 refusalEvidence
	openedProof, connectedProof sessionEvidence
	client, handle              uint64
	uncached                    bool
	existing, fresh             fileAttempt
	opened, connected, denied   loginObservation
	unrelated                   serviceCheck
}

type continuityStep struct {
	restricted             [2]restrictedContinuity
	elapsedMS              uint64
	management, helper     componentObservation
	permissions, namespace [32]byte
	clients                [2]continuityClient
}

type continuityTrace [5]continuityStep

func (d continuityControl) valid(c accessControl, scope sampleScope, logins [4]loginObservation) bool {
	if !d.requested || d.priorManagement == 0 || d.priorManagement >= c.login.managementGeneration ||
		d.priorHelper == 0 || d.nextHelper <= d.priorHelper || d.incarnation == 0 ||
		d.handles[0] == 0 || d.handles[1] == 0 || d.handles[0] == d.handles[1] {
		return false
	}
	instances := map[uint64]bool{0: true}
	for _, id := range [...]uint64{scope.epoch.service, c.login.managementInstance, d.helper, d.unrelated} {
		if instances[id] {
			return false
		}
		instances[id] = true
	}
	return c.sessionsDistinct(&d, logins[:], nil)
}

// The baseline establishes both held sessions before either outage.
// Require a fresh login and a separate explicit refusal at every step.
// The ordinary access comparison independently verifies both original
// logins and the control read, including the file's bytes and ACL.
func (t *continuityTrace) matches(d continuityControl, c accessControl, g grantReview, run uint64, r *accessResults) bool {
	if d == (continuityControl{}) {
		return *t == (continuityTrace{})
	}
	scope := g.sampleScope(run)
	if !d.valid(c, scope, r.logins) {
		return false
	}
	management := componentObservation{c.login.managementInstance, d.priorManagement, componentRunning}
	helper := componentObservation{d.helper, d.priorHelper, componentRunning}
	effective := g.fileIdentity(run)
	for i := range t {
		effective.checkpoint = i + 1
		s := &t[i]
		switch i {
		case 0:
			if s.elapsedMS != 0 {
				return false
			}
		case 1:
			management.state = componentStopped
		case 2:
			management.generation, management.state = c.login.managementGeneration, componentRunning
		case 3:
			helper.state = componentStopped
		case 4:
			helper.generation, helper.state = d.nextHelper, componentRunning
		}
		if (i > 0 && s.elapsedMS <= t[i-1].elapsedMS) || s.management != management || s.helper != helper ||
			s.permissions != c.isolation.permissions || s.namespace != c.denial.namespace {
			return false
		}
		for j, who := range r.exchange.logins {
			existing := r.attempts[0]
			existing.session = d.heldSessions[j]
			var opened loginObservation
			if i == 0 {
				opened = who.login
				opened.scope.managementGeneration = d.priorManagement
				opened.session = existing.session
			}
			connected := who.login
			connected.scope.managementGeneration = management.generation
			connected.session = d.sessions[i][j]
			fresh := existing
			fresh.session = connected.session
			denied := loginObservation{scope: connected.scope, presented: loginIdentity{c.login.file.actor, c.denial.wrongLabel}, service: smbLogin, result: authenticationRefused}
			unrelated := serviceCheck{scope, who.client, d.unrelated, d.incarnation, c.isolation.unrelated, true}
			want := continuityClient{client: who.client, handle: d.handles[j], uncached: true,
				existing: existing, fresh: fresh, opened: opened, connected: connected, denied: denied, unrelated: unrelated}
			if i == 0 {
				want.openedProof = c.sessions.expectedSession(scope, j, c.login.file, opened.session, d.heldContexts[j])
				want.openedProof.bindIdentity(effective)
			} else {
				want.heldIdentity = effective.at(who.client, d.heldSessions[j], d.heldContexts[j])
			}
			want.connectedProof = c.sessions.expectedSession(scope, j, c.login.file, connected.session, d.contexts[i][j])
			want.connectedProof.bindIdentity(effective)
			want.deniedProof = c.sessions.expectedRefusal(scope, j, denied.presented, d.deniedContexts[i][j])
			step := restrictedCheckpoint{s.elapsedMS, management, helper}
			files := &s.restricted[j]
			if s.clients[j] != want ||
				!files.held.matches(&c, scope, j, d.heldSessions[j], d.heldContexts[j], d.handles[j], step) ||
				!files.fresh.matches(&c, scope, j, d.sessions[i][j], d.contexts[i][j], 0, step) {
				return false
			}
		}
	}
	return true
}
