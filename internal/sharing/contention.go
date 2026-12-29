// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "crypto/sha256"

// The owner supplies independent file and session tokens for each trial.
// These are observations of synthetic fixtures, never usable lock handles.
type contentionControl struct {
	deadlineMS uint64
	trials     [8]trialControl
}

type trialControl struct {
	contexts [3]uint64 // Holder, peer and optional reconnect.
	// Zero retry reserves a single request through release. An immediate
	// refusal requires a new request after release.
	request, retry          uint64
	file                    exchangeFile
	holder, peer, reconnect uint64
}

type lockMode uint8

const (
	exclusiveRange lockMode = iota + 1
	denyWriteOpen
)

type lockOutcome uint8

const (
	heldLock lockOutcome = iota + 1
	rangeConflict
	waitingLock
	openConflict
	releasedLock
	disconnectedLock
	acquiredLock
	committedWrite
	closedWriter
	freshRead
)

// Every step belongs to this one file and its verified grant and run.
// Elapsed time is cumulative from the start of the trial.
type lockTrial struct {
	evidence                [8]lockEvidence
	sessions                [3]sessionEvidence
	sample                  accessSample
	mode                    lockMode
	holder, peer, reconnect clientLogin
	steps                   [8]lockStep
}

type lockStep struct {
	request, pending                    uint64
	serverFile, clientFile              fileMetadata
	client, session, elapsedMS          uint64
	outcome                             lockOutcome
	offset, length, committed, returned uint64
	countsObserved                      bool
	server, observed                    [32]byte
}

// Called only after the ordinary exchange verified the two clients,
// credential, inherited sibling permissions and positive login evidence.
func (r *accessResults) contentionMatches(c accessControl) bool {
	return r.trialsMatch(c, &r.contention, lockWindow{})
}

func (r *accessResults) trialsMatch(c accessControl, rows *[8]lockTrial, w lockWindow) bool {
	d := c.contention
	if !c.exchange.precision.valid() || d.deadlineMS == 0 || d.deadlineMS > 60000 {
		return false
	}
	files := map[uint64]bool{0: true, c.target: true}
	for _, s := range r.tree {
		files[s.id] = true
	}
	sessions := map[uint64]bool{0: true, c.exchange.peer: true}
	for _, l := range r.logins {
		sessions[l.session] = true
	}
	for i, client := range c.denial.clients {
		sessions[client.session] = true
		files[c.exchange.files[i].id] = true
	}
	base := r.exchange.traces[0][0].sample
	base.content = sha256.Sum256([]byte("abcdefgh"))
	requests := make(map[uint64]bool)
	for i, b := range d.trials {
		if b.request == 0 || requests[b.request] {
			return false
		}
		requests[b.request] = true
		if b.retry != 0 {
			if requests[b.retry] {
				return false
			}
			requests[b.retry] = true
		}
		if files[b.file.id] || b.file.generation == 0 {
			return false
		}
		files[b.file.id] = true
		base.id, base.generation = b.file.id, b.file.generation
		t := &rows[i]
		if t.sample != base {
			return false
		}
		// Reverse the holder after both release paths for both lock modes.
		holder, peer := r.exchange.logins[i/4], r.exchange.logins[1-i/4]
		holder.login.session, peer.login.session = b.holder, b.peer
		if w != (lockWindow{}) {
			holder.login.scope.managementGeneration = w[0].management.generation
			peer.login.scope.managementGeneration = w[0].management.generation
		}
		if t.holder != holder || t.peer != peer {
			return false
		}
		if i%2 == 1 {
			holder.login.session = b.reconnect
			if w != (lockWindow{}) {
				holder.login.scope.managementGeneration = w[2].management.generation
			}
			if b.reconnect == 0 || t.reconnect != holder {
				return false
			}
		} else if b.reconnect != 0 || t.reconnect != (clientLogin{}) {
			return false
		}
		ids := []uint64{b.holder, b.peer}
		if b.reconnect != 0 {
			ids = append(ids, b.reconnect)
		}
		for _, id := range ids {
			if sessions[id] {
				return false
			}
			sessions[id] = true
		}
		mode := exclusiveRange
		if i%4 >= 2 {
			mode = denyWriteOpen
		}
		if t.mode != mode || !t.matchesSteps(d.deadlineMS, b) || !t.visibleFiles(c.exchange.precision, i/4) || !t.ownership(&c, i, w) {
			return false
		}
	}
	return true
}

// The holder protects [1,5) and the contender requests [3,7). A deny-write
// open instead protects the entire file. Only after release may the peer
// replace bytes [3,7), close and verify the result from both clients.
func (t *lockTrial) matchesSteps(deadline uint64, b trialControl) bool {
	before, after := t.sample.content, sha256.Sum256([]byte("abcWXYZh"))
	hold := lockStep{client: t.holder.client, session: t.holder.login.session, outcome: heldLock, server: before, countsObserved: true}
	conflict := lockStep{client: t.peer.client, session: t.peer.login.session, outcome: openConflict, server: before, countsObserved: true}
	if t.mode == exclusiveRange {
		hold.offset, hold.length = 1, 4
		conflict.offset, conflict.length, conflict.outcome = 3, 4, rangeConflict
	}
	release, acquire := hold, conflict
	release.outcome, acquire.outcome = releasedLock, acquiredLock
	conflict.request = b.request
	acquire.request = b.retry
	if b.retry == 0 {
		conflict.outcome = waitingLock
		release.pending = b.request
		acquire.request = b.request
	}
	reader := t.holder
	if t.reconnect.login.session != 0 {
		release.outcome = disconnectedLock
		reader = t.reconnect
	}
	write := lockStep{client: t.peer.client, session: t.peer.login.session, outcome: committedWrite, offset: 3, length: 4, committed: 4, server: after, countsObserved: true}
	closePeer := lockStep{client: t.peer.client, session: t.peer.login.session, outcome: closedWriter, server: after, countsObserved: true}
	write.request, closePeer.request = acquire.request, acquire.request
	read := closePeer
	read.request = 0
	read.outcome, read.length, read.returned, read.observed = freshRead, 8, 8, after
	other := read
	other.client, other.session = reader.client, reader.login.session
	var elapsed uint64
	for i, want := range [...]lockStep{hold, conflict, release, acquire, write, closePeer, read, other} {
		got := t.steps[i]
		if got.elapsedMS <= elapsed || got.elapsedMS > deadline {
			return false
		}
		elapsed = got.elapsedMS
		want.elapsedMS = elapsed
		// File metadata is checked across the whole trace by visibleFiles.
		want.serverFile, want.clientFile = got.serverFile, got.clientFile
		if got != want {
			return false
		}
	}
	return true
}

// Login and contention checks have already established the expected
// clients, role order and sessions. Only disconnect trials reconnect.
func (r *accessResults) contentionSessions(c *accessControl, scope sampleScope, effective sessionIdentity) bool {
	return trialSessions(c, scope, effective, &r.contention, 0)
}

func trialSessions(c *accessControl, scope sampleScope, effective sessionIdentity, rows *[8]lockTrial, reconnectStep int) bool {
	for i, b := range c.contention.trials {
		holder := i / 4
		var required [3]sessionEvidence
		required[0] = c.sessions.expectedSession(scope, holder, c.login.file, b.holder, b.contexts[0])
		required[1] = c.sessions.expectedSession(scope, 1-holder, c.login.file, b.peer, b.contexts[1])
		required[0].bindIdentity(effective)
		required[1].bindIdentity(effective)
		if i%2 == 1 {
			required[2] = c.sessions.expectedSession(scope, holder, c.login.file, b.reconnect, b.contexts[2])
			reader := effective
			reader.checkpoint = reconnectStep
			required[2].bindIdentity(reader)
		}
		if rows[i].sessions != required {
			return false
		}
	}
	return true
}
