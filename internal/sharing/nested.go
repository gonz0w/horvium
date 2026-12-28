// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "strings"

// All six tokens refer to new objects in this run. The supplier must
// establish completeness and freshness independently of the samples.
type nestedControl struct{ outer, inner, file exchangeFile }

type directoryOperation uint8

const (
	makeDirectory directoryOperation = iota + 1
	moveDirectory
	findDirectory
	dropDirectory
)

type directoryView struct {
	name       string
	modifiedNS uint64
	absent     bool
}

// Names are synthetic relative paths for comparison only. For removal,
// sample and empty describe the directory just before the operation.
// Both client views and the server view describe the result.
type directoryStep struct {
	peer                                                   peerDirectory
	operation                                              directoryOperation
	client, session                                        uint64
	requested, destination                                 string
	sample                                                 accessSample
	empty, closed, success, destinationFree, oldNameAbsent bool
	observed, server                                       directoryView
}

type nestedTrace struct {
	setup   [4]directoryStep
	files   exchangeTrace
	cleanup [2]directoryStep
}

// Derive the directory rights from an already verified child and the file
// rights from the ordinary exchange. Rebind each parent from the root down.
func (r *accessResults) nestedMatches(c accessControl) bool {
	if !c.exchange.precision.valid() {
		return false
	}
	used := map[uint64]bool{0: true, c.target: true}
	var root, dir accessSample
	for _, s := range r.tree {
		used[s.id] = true
		if s.kind == directorySample {
			if s.parent == 0 {
				root = s
			} else {
				dir = s
			}
		}
	}
	for _, file := range c.exchange.files {
		used[file.id] = true
	}
	for _, trial := range c.contention.trials {
		used[trial.file.id] = true
	}
	for i, b := range c.nested {
		for _, obj := range [...]exchangeFile{b.outer, b.inner, b.file} {
			if used[obj.id] || obj.generation == 0 {
				return false
			}
			used[obj.id] = true
		}
		outer := dir
		outer.content = [32]byte{}
		outer.id, outer.generation = b.outer.id, b.outer.generation
		outer.parent, outer.parentGeneration = root.id, root.generation
		inner := outer
		inner.id, inner.generation = b.inner.id, b.inner.generation
		inner.parent, inner.parentGeneration = outer.id, outer.generation
		file := r.exchange.traces[i][0].sample
		file.id, file.generation = b.file.id, b.file.generation
		file.parent, file.parentGeneration = inner.id, inner.generation
		x := &r.nested[i]
		folder := [2]string{"équipe east", "équipe west"}[i]
		if strings.EqualFold(folder, c.denial.name) {
			return false
		}
		old, renamed := folder+"/first child", folder+"/second child"
		p := c.exchange.precision
		observers := exchangeObservers{&c, r.exchange.logins}
		first, second := x.setup[0].server.modifiedNS, x.setup[1].server.modifiedNS
		if !p.advances(0, first) || second < first || x.files[0].server.modifiedNS < second {
			return false
		}
		if !x.setup[0].matches(makeDirectory, outer, folder, "", first, i, &observers) ||
			!x.setup[1].matches(makeDirectory, inner, old, "", second, i, &observers) ||
			!x.setup[2].matches(moveDirectory, inner, old, renamed, second, 1-i, &observers) ||
			!x.setup[3].matches(findDirectory, inner, renamed, "", second, i, &observers) ||
			!x.files.direction(i, file, renamed, "", &observers) ||
			!x.cleanup[0].matches(dropDirectory, inner, renamed, "", 0, 1-i, &observers) ||
			!x.cleanup[1].matches(dropDirectory, outer, folder, "", 0, i, &observers) {
			return false
		}
	}
	return true
}

func (s *directoryStep) matches(op directoryOperation, sample accessSample, name, dest string, ns uint64, actor int, observers *exchangeObservers) bool {
	who := observers.logins[actor]
	precision := observers.control.exchange.precision
	want := directoryStep{operation: op, client: who.client, session: who.login.session, requested: name, destination: dest,
		sample: sample, empty: true, closed: true, success: true, destinationFree: op == makeDirectory || op == moveDirectory, oldNameAbsent: op == moveDirectory || op == dropDirectory}
	if op == moveDirectory {
		name = dest
	}
	want.server = directoryView{name: name, modifiedNS: ns}
	if op == dropDirectory {
		want.server = directoryView{absent: true}
	}
	want.observed = want.server
	want.observed.modifiedNS = precision.visible(ns, actor)
	want.peer = peerDirectory{peerObservation: observers.peer(actor, sample, want.requested, want.oldNameAbsent), operation: op, state: want.server}
	want.peer.state.modifiedNS = precision.visible(ns, 1-actor)
	return *s == want
}
