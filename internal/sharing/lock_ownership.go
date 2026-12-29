// SPDX-License-Identifier: BSD-3-Clause
package sharing

// A zero claim means no owner or waiter. In deny-write mode the range
// fields are zero because the claim applies to the entire fixture file.
type lockClaim struct {
	client, session, request uint64
	offset, length           uint64
}

// Normalized observations use the reviewed trial's file, mode and grant.
// The step includes the request, elapsed time and measured transfer result.
type lockObservation struct {
	checkpoint      restrictedCheckpoint
	scope           sampleScope
	file            exchangeFile
	mode            lockMode
	server, network [32]byte
	identity        loginIdentity
	context         uint64
	step            lockStep
	fresh           bool
}

type lockInventory struct {
	lockObservation
	owner, waiter lockClaim
	complete      bool
}

type lockEvidence struct {
	profile  clientProfile
	client   lockObservation
	server   lockInventory
	uncached bool
}

// Called after the independent step and metadata checks. The queued
// request remains pending at release. A refused request never queues.
func (t *lockTrial) ownership(c *accessControl, trial int, w lockWindow) bool {
	b := c.contention.trials[trial]
	holder, peer := trial/4, 1-trial/4
	initial := lockClaim{client: t.holder.client, session: b.holder}
	writer := lockClaim{client: t.peer.client, session: b.peer, request: b.retry}
	if t.mode == exclusiveRange {
		initial.offset, initial.length = 1, 4
		writer.offset, writer.length = 3, 4
	}
	var queued lockClaim
	if b.retry == 0 {
		writer.request = b.request
		queued = writer
	}
	for i, step := range t.steps {
		client, context := peer, b.contexts[1]
		var owner, waiter lockClaim
		switch step.outcome {
		case heldLock:
			client, context = holder, b.contexts[0]
			owner = initial
		case rangeConflict, openConflict, waitingLock:
			owner, waiter = initial, queued
		case releasedLock, disconnectedLock:
			client, context = holder, b.contexts[0]
			waiter = queued
		case acquiredLock, committedWrite:
			owner = writer
		case closedWriter:
			// The writer has relinquished its claim before either read.
		case freshRead:
			if i == 7 {
				client, context = holder, b.contexts[0]
				if b.reconnect != 0 {
					context = b.contexts[2]
				}
			}
		default:
			return false
		}
		event := lockObservation{checkpoint: w[min(i, 2)],
			scope: t.sample.scope, file: b.file, mode: t.mode,
			server: c.sessions.server, network: c.sessions.network,
			identity: c.login.file, context: context, step: step, fresh: true,
		}
		want := lockInventory{lockObservation: event, owner: owner, waiter: waiter, complete: true}
		e := &t.evidence[i]
		if e.profile != c.sessions.clients[client] || e.client != event || e.server != want || e.uncached != (step.outcome == freshRead) {
			return false
		}
	}
	return true
}
