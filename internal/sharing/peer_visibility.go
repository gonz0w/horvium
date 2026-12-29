// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The nonacting client checks the result after each close. For deletion
// the sample identifies the object being checked, and the view must be absent.
type peerObservation struct {
	checkpoint                     restrictedCheckpoint
	profile                        clientProfile
	server, network                [32]byte
	identity                       loginIdentity
	session, context               uint64
	sample                         accessSample
	requested                      string
	fresh, uncached, oldNameAbsent bool
}

type peerFile struct {
	peerObservation
	directory string
	operation exchangeOperation
	state     exchangeState
}

type peerDirectory struct {
	peerObservation
	operation directoryOperation
	state     directoryView
}

// Both positions follow the exchange logins checked against the grant.
type exchangeObservers struct {
	checkpoint restrictedCheckpoint
	control    *accessControl
	logins     [2]clientLogin
}

func (o *exchangeObservers) peer(actor int, sample accessSample, requested string, oldNameAbsent bool) peerObservation {
	i := 1 - actor
	c := &o.control.sessions
	return peerObservation{checkpoint: o.checkpoint,
		profile: c.clients[i], server: c.server, network: c.network, identity: o.control.login.file,
		session: o.logins[i].login.session, context: c.contexts[i][0],
		sample: sample, requested: requested, oldNameAbsent: oldNameAbsent, fresh: true, uncached: true,
	}
}
