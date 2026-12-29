// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"strings"
)

// Independent synthetic identities for the second file-user session and
// the two disposable children. The first session supplied the control read.
type exchangeControl struct {
	precision clientPrecision
	peer      uint64
	files     [2]exchangeFile
}
type exchangeFile struct{ id, generation uint64 }
type clientLogin struct {
	client uint64
	login  loginObservation
}
type exchangeRun struct {
	logins [2]clientLogin
	traces [2]exchangeTrace
}

type exchangeTrace [8]exchangeStep

type exchangeOperation uint8

const (
	createClosed exchangeOperation = iota + 1
	reopenRead
	appendClosed
	renameClosed
	originRead
	truncateClosed
	peerRead
	deleteClosed
)

type exchangeState struct {
	modifiedNS uint64
	name       string
	size       uint64
	digest     [32]byte
	absent     bool
}

type exchangeStep struct {
	checkpoint                     restrictedCheckpoint
	peer                           peerFile
	directory                      string
	requested                      string
	destinationFree                bool
	client, session                uint64
	operation                      exchangeOperation
	sample                         accessSample
	transferred                    uint64
	closed, success, oldNameAbsent bool
	observed, server               exchangeState
}

// The existing positive login, sibling read, inheritance and denial checks
// establish the session and parent independently of the exchange records.
func (r *accessResults) exchanged(c accessControl) bool {
	x := &r.exchange
	peer := c.exchange.peer
	if peer == 0 || peer == c.session || c.exchange.files[0].id == c.exchange.files[1].id {
		return false
	}
	var login loginObservation
	for _, row := range r.logins {
		if row.session == peer {
			return false
		}
		if row.session == c.session {
			login = row
		}
	}
	for i, client := range c.denial.clients {
		if peer == client.session {
			return false
		}
		if i == 1 {
			login.session = peer
		}
		if x.logins[i] != (clientLogin{client.id, login}) {
			return false
		}
	}
	observers := exchangeObservers{control: &c, logins: x.logins}
	return observers.filesMatch(&r.tree, &x.traces)
}

func (o *exchangeObservers) filesMatch(tree *[6]accessSample, traces *[2]exchangeTrace) bool {
	c := o.control
	if !c.exchange.precision.valid() {
		return false
	}
	var control accessSample
	for _, row := range tree {
		if row.id == c.exchange.files[0].id || row.id == c.exchange.files[1].id {
			return false
		}
		if row.id == c.control {
			control = row
		}
	}
	for i, file := range c.exchange.files {
		if file.id == 0 || file.generation == 0 || file.id == c.target {
			return false
		}
		// Each new sibling must have the same parent, owner, inherited
		// permissions and explicit decisions as the verified control file.
		sibling := control
		sibling.id, sibling.generation = file.id, file.generation
		if !traces[i].direction(i, sibling, "", c.denial.name, o) {
			return false
		}
	}
	return true
}

func exchangeNames(i int) (direction, name, renamed string) {
	direction = [2]string{"east", "west"}[i]
	name = "café " + direction + ".txt"
	return direction, name, "new " + name
}

// Compare supplied observations only. The final sample identifies the
// file immediately before deletion. Both clients and the server must then see absence.
func (trace *exchangeTrace) direction(i int, sample accessSample, directory, controlName string, observers *exchangeObservers) bool {
	precision := observers.control.exchange.precision
	original, name, renamed := exchangeNames(i)
	if strings.EqualFold(name, controlName) || strings.EqualFold(renamed, controlName) {
		return false
	}
	const suffix = "-peer"
	body := original
	var modified uint64
	for j := range trace {
		a := &trace[j]
		op := exchangeOperation(j + 1)
		if a.directory != directory || a.requested != name || a.destinationFree != (op == createClosed || op == renameClosed) {
			return false
		}
		actor := i
		var count int
		switch op {
		case createClosed:
			count = len(body)
		case reopenRead, peerRead:
			actor = 1 - i
			count = len(body)
		case appendClosed:
			actor = 1 - i
			body += suffix
			count = len(suffix)
		case renameClosed:
			actor = 1 - i
			name = renamed
		case originRead:
			count = len(body)
		case truncateClosed:
			body = ""
		case deleteClosed:
		default:
			return false
		}
		who := observers.logins[actor]
		sample.content = sha256.Sum256([]byte(body))
		state := exchangeState{name: name, size: uint64(len(body)), digest: sample.content}
		switch op {
		case createClosed, appendClosed, truncateClosed:
			if !precision.advances(modified, a.server.modifiedNS) {
				return false
			}
			modified = a.server.modifiedNS
		case deleteClosed:
			state = exchangeState{absent: true}
			modified = 0
		}
		state.modifiedNS = modified
		clientState := state
		clientState.modifiedNS = precision.visible(modified, actor)
		peerState := state
		peerState.modifiedNS = precision.visible(modified, 1-actor)
		absent := op == renameClosed || op == deleteClosed
		peer := peerFile{peerObservation: observers.peer(actor, sample, a.requested, absent), directory: directory, operation: op, state: peerState}
		if a.checkpoint != observers.checkpoint || a.peer != peer || a.operation != op || !a.success || !a.closed || a.client != who.client || a.session != who.login.session ||
			a.sample != sample || a.transferred != uint64(count) || a.oldNameAbsent != absent ||
			a.observed != clientState || a.server != state {
			return false
		}
	}
	return true
}
