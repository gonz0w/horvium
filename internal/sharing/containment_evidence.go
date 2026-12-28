// SPDX-License-Identifier: BSD-3-Clause
package sharing

// One presentation, indexed by reviewed client, IPv4/IPv6 and operation
// (connect, list, read, write). Row order in the supplied matrix is immaterial.
type containmentContexts [2][2][4]uint64

type containmentRequest struct {
	scope              sampleScope
	client             uint64
	family             uint8
	presented          loginIdentity
	operation          denialOperation
	object, generation uint64
	name               string
}

type containmentObservation struct {
	containmentRequest
	server, network              [32]byte
	context                      uint64
	result                       activityResult
	fresh, countsObserved        bool
	entries, returned, committed uint64
	before, after                denialState
}

type containmentEvidence struct {
	profile          clientProfile
	cacheClean       bool
	client, boundary containmentObservation
}

func (c *containmentControls) validEndpoints(rotating bool) bool {
	if !c.profiles.valid(c.clients) {
		return false
	}
	seen := map[uint64]bool{0: true}
	for i := range c.contexts {
		if i == 3 && !rotating {
			return c.contexts[i] == (containmentContexts{})
		}
		for _, client := range c.contexts[i] {
			for _, family := range client {
				for _, id := range family {
					if seen[id] {
						return false
					}
					seen[id] = true
				}
			}
		}
	}
	return true
}

// The caller has checked the request against the reviewed grant, object
// and operation. A connectivity failure is not an isolation refusal.
func (a *containmentAttempt) confirmed(c *containmentControls, contexts *containmentContexts) bool {
	client, family := 0, 0
	if a.client == c.clients[1] {
		client = 1
	}
	if a.family == 6 {
		family = 1
	}
	want := containmentObservation{
		containmentRequest: a.containmentRequest,
		server:             c.profiles.server, network: c.profiles.network,
		context: contexts[client][family][a.operation-denyConnect],
		result:  activityRefused, fresh: true, countsObserved: true, before: c.state, after: c.state,
	}
	return a.proof.cacheClean && a.proof.profile == c.profiles.clients[client] &&
		a.proof.client == want && a.proof.boundary == want
}
