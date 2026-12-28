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
	server, network [32]byte
	clients         [2]clientProfile
}

type clientProfile struct {
	client                          uint64
	build, software, mount, options [32]byte
	dialect                         smbDialect
	contexts                        [2]uint64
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
	client, server                  negotiatedSession
	build, software, mount, options [32]byte
	context                         uint64
	cacheClean, fresh               bool
	principal                       uint64
}

func (c *accessControl) validSessions() bool {
	d := &c.sessions
	if d.server == [32]byte{} || d.network == [32]byte{} || d.clients[0].client == d.clients[1].client {
		return false
	}
	contexts := map[uint64]bool{0: true}
	sessions := map[uint64]bool{0: true}
	file := [2]uint64{c.session, c.exchange.peer}
	for i, p := range d.clients {
		outsider := c.denial.clients[i]
		if p.client == 0 || p.client != outsider.id || p.build == [32]byte{} || p.software == [32]byte{} || p.mount == [32]byte{} || p.options == [32]byte{} {
			return false
		}
		switch p.dialect {
		case smb300, smb302, smb311:
		default:
			return false
		}
		for _, id := range p.contexts {
			if contexts[id] {
				return false
			}
			contexts[id] = true
		}
		for _, id := range [...]uint64{file[i], outsider.session} {
			if sessions[id] {
				return false
			}
			sessions[id] = true
		}
	}
	return true
}

// Exchange and denial checks independently bind these four session IDs
// to the operations they performed. Neither endpoint alone suffices.
func (r *accessResults) corroborated(c *accessControl, scope sampleScope) bool {
	if !c.validSessions() {
		return false
	}
	file := [2]uint64{c.session, c.exchange.peer}
	for i, p := range c.sessions.clients {
		for j, id := range [...]loginIdentity{c.login.file, c.denial.outsider} {
			session := [2]uint64{file[i], c.denial.clients[i].session}[j]
			facts := negotiatedSession{
				scope: scope, server: c.sessions.server, network: c.sessions.network,
				client: p.client, session: session, identity: id, dialect: p.dialect,
				signed: true, encrypted: true,
			}
			want := sessionEvidence{
				client: facts, server: facts, build: p.build, software: p.software,
				mount: p.mount, options: p.options, context: p.contexts[j],
				cacheClean: true, fresh: true, principal: id.actor,
			}
			// Four distinct expected sessions fill the fixed-size array.
			if !slices.Contains(r.sessions[:], want) {
				return false
			}
		}
	}
	return true
}
