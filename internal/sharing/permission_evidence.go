// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Both endpoints report the operation in the context of the login or
// refusal already required for this presentation. Neither can substitute
// for the independent checks on the supplied outcome.
type observedPermission interface {
	denialOutcome | isolationOutcome | restrictedOutcome
}

type permissionObservation[T observedPermission] struct {
	outcome         T
	server, network [32]byte
	identity        loginIdentity
	context         uint64
	fresh           bool
}

type permissionEvidence[T observedPermission] struct {
	profile        clientProfile
	cacheClean     bool
	client, server permissionObservation[T]
}

func (p *permissionEvidence[T]) matches(profiles *sessionProfiles, client int, id loginIdentity, context uint64, outcome T) bool {
	want := permissionObservation[T]{
		outcome: outcome, server: profiles.server, network: profiles.network,
		identity: id, context: context, fresh: true,
	}
	return p.cacheClean && p.profile == profiles.clients[client] && p.client == want && p.server == want
}
