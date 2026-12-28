// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Effective server-side file identity, separate from the SMB principal
// label and directory lookups. The normalized set includes the primary
// GID exactly once in ascending order and has no data beyond count.
type sessionIdentity struct {
	user                                  account
	primary                               uint32
	groups                                [maxGroups]uint32
	count                                 int
	membership, credential                uint64
	epoch                                 serviceEpoch
	run, client, session, context         uint64
	checkpoint                            int // One-based outage step, zero outside continuity checks.
	complete, fresh, guest, administrator bool
}

// Expectations come from the reviewed grant, never from the supplied
// session or its client. Grant review already validated and sorted groups.
func (g *grantReview) fileIdentity(run uint64) sessionIdentity {
	b := &g.binding
	id := sessionIdentity{
		user: b.user, primary: b.group.primaryGID, membership: b.group.userGroupsGeneration,
		credential: b.secretBinding.generation, epoch: g.epoch, run: run, complete: true, fresh: true,
	}
	for i, group := range g.groups {
		if group.generation == 0 {
			break
		}
		id.groups[i] = group.gid
		id.count++
	}
	return id
}

func (id sessionIdentity) at(client, session, context uint64) sessionIdentity {
	id.client, id.session, id.context = client, session, context
	return id
}

func (s *sessionEvidence) bindIdentity(id sessionIdentity) {
	s.effective = id.at(s.server.client, s.server.session, s.context)
}
