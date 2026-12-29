// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "slices"

// Private comparison labels, not protocol encodings or client support claims.
type smbDialect uint8

const (
	smb300 smbDialect = iota + 1
	smb302
	smb311
)

// Independently pinned, nonsecret fingerprints. Each client uses separate
// credential contexts for the file user and authenticated nonmember.
type sessionControls struct {
	management managementControl
	sessionProfiles
	contexts [2][2]uint64
	refused  [2][3]uint64 // Anonymous, wrong file label, management identity.
}

type sessionProfiles struct {
	server, network [32]byte
	clients         [2]clientProfile
}

type clientProfile struct {
	client                          uint64
	build, software, mount, options [32]byte
	dialect                         smbDialect
}

type negotiatedSession struct {
	scope             sampleScope
	server, network   [32]byte
	client, session   uint64
	identity          loginIdentity
	dialect           smbDialect
	signed, encrypted bool
}

// The client supplies its environment and cache state. The server
// corroborates negotiation and reports the fresh authenticated principal.
type sessionEvidence struct {
	effective                       sessionIdentity // Effective identity for either authenticated file account.
	client, server                  negotiatedSession
	build, software, mount, options [32]byte
	context                         uint64
	cacheClean, fresh               bool
	principal                       uint64
}

// Session and credential context tokens occupy independent namespaces.
// Check the entire exercise, including fresh logins after a disconnect.
func (c *accessControl) sessionsDistinct(outage *continuityControl, logins []loginObservation, retired *[3]uint64) bool {
	d := &c.sessions
	if !d.valid([2]uint64{c.denial.clients[0].id, c.denial.clients[1].id}) {
		return false
	}
	contexts := map[uint64]bool{0: true}
	reserve := func(id uint64) bool {
		if contexts[id] {
			return false
		}
		contexts[id] = true
		return true
	}
	if retired != nil {
		for _, id := range retired {
			if !reserve(id) {
				return false
			}
		}
	}
	for _, id := range d.management.contexts {
		if !reserve(id) {
			return false
		}
	}
	if d.management.session == 0 {
		return false
	}
	sessions := map[uint64]bool{0: true, d.management.session: true}
	file := [2]uint64{c.session, c.exchange.peer}
	for i := range d.clients {
		outsider := c.denial.clients[i]
		for _, id := range d.contexts[i] {
			if !reserve(id) {
				return false
			}
		}
		for _, id := range d.refused[i] {
			if !reserve(id) {
				return false
			}
		}
		for _, id := range [...]uint64{file[i], outsider.session} {
			if sessions[id] {
				return false
			}
			sessions[id] = true
		}
	}
	add := func(session, context uint64) bool {
		if sessions[session] || !reserve(context) {
			return false
		}
		sessions[session] = true
		return true
	}
	reserveTrials := func(control *contentionControl) bool {
		for i, t := range control.trials {
			if !add(t.holder, t.contexts[0]) || !add(t.peer, t.contexts[1]) {
				return false
			}
			if i%2 == 1 {
				if !add(t.reconnect, t.contexts[2]) {
					return false
				}
			} else if t.reconnect != 0 || t.contexts[2] != 0 {
				return false
			}
		}
		return true
	}
	if !reserveTrials(&c.contention) {
		return false
	}
	if outage != nil {
		// Outage sessions also exclude prior management logins.
		for _, login := range logins {
			sessions[login.session] = true
		}
		for i := range outage.locks {
			if !reserveTrials(&outage.locks[i]) {
				return false
			}
		}
		for j, id := range outage.heldSessions {
			if !add(id, outage.heldContexts[j]) {
				return false
			}
		}
		for i, pair := range outage.sessions {
			for j, id := range pair {
				login := outage.logins[i][j]
				if !add(id, outage.contexts[i][j]) || !reserve(outage.deniedContexts[i][j]) ||
					!add(login.session, login.context) || !reserve(login.anonymous) || !reserve(login.admin) {
					return false
				}
			}
		}
	}
	return true
}

// Exchange and denial checks independently bind these four session IDs
// to the operations they performed. Neither endpoint alone suffices.
func (r *accessResults) corroborated(c *accessControl, scope sampleScope, effective sessionIdentity) bool {
	if !c.sessionsDistinct(nil, nil, nil) {
		return false
	}
	file := [2]uint64{c.session, c.exchange.peer}
	for i := range c.sessions.clients {
		for j, id := range [...]loginIdentity{c.login.file, c.denial.outsider} {
			session := [2]uint64{file[i], c.denial.clients[i].session}[j]
			want := c.sessions.expectedSession(scope, i, id, session, c.sessions.contexts[i][j])
			if j == 0 {
				want.bindIdentity(effective)
			} else {
				want.bindIdentity(c.denial.nonmember.identity(scope))
			}
			// Four distinct expected sessions fill the fixed-size array.
			if !slices.Contains(r.sessions[:], want) {
				return false
			}
		}
	}
	return true
}

func (d *sessionProfiles) valid(ids [2]uint64) bool {
	if d.server == [32]byte{} || d.network == [32]byte{} || d.clients[0].client == d.clients[1].client {
		return false
	}
	for i, p := range d.clients {
		if p.client == 0 || p.client != ids[i] || p.build == [32]byte{} || p.software == [32]byte{} || p.mount == [32]byte{} || p.options == [32]byte{} {
			return false
		}
		switch p.dialect {
		case smb300, smb302, smb311:
		default:
			return false
		}
	}
	return true
}

func (c *sessionProfiles) expectedSession(scope sampleScope, client int, id loginIdentity, session, context uint64) sessionEvidence {
	p := c.clients[client]
	facts := negotiatedSession{
		scope: scope, server: c.server, network: c.network,
		client: p.client, session: session, identity: id, dialect: p.dialect,
		signed: true, encrypted: true,
	}
	return sessionEvidence{
		client: facts, server: facts, build: p.build, software: p.software,
		mount: p.mount, options: p.options, context: context,
		cacheClean: true, fresh: true, principal: id.actor,
	}
}
