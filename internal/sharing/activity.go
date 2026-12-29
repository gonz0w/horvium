// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The provider enumerates every old-credential session and handle at
// isolation, then supplies explicit dispositions, including closed entries.
// IDs are unique within their respective namespaces for this withdrawal.
type withdrawalTrace struct {
	identities   [5]withdrawalIdentity
	filesystems  [5]withdrawalFilesystem
	targets      [5]targetProof
	dispositions [5]mappingDisposition
	steps        [5]withdrawalObservation
	activity     [5]withdrawalActivity
}

type withdrawalActivity struct {
	scope    sampleScope
	stage    credentialPhase
	complete bool
	sessions []sessionStatus
	handles  []handleStatus
}

type sessionRecord struct {
	id      uint64
	pending bool // Pending reconnect at isolation.
}

type sessionStatus struct {
	client, server          reconnectObservation
	record                  sessionRecord
	closed, reconnectDenied bool
}

type handleRecord struct {
	id, session, file, generation uint64
	writable                      bool
	content                       [32]byte
}

type handleStatus struct {
	client, server handleObservation
	record         handleRecord
	closed         bool
	denial         withdrawalDenial
}

type activityBaseline struct {
	originalGeneration uint64
	sessions           map[uint64]sessionRecord
	handles            map[uint64]handleRecord
}

func (a withdrawalActivity) bounded() bool {
	return a.complete && len(a.sessions) >= 2 && len(a.sessions) <= 256 && len(a.handles) > 0 && len(a.handles) <= 1024
}

// Keep independent value copies. Two opens of one file must identify
// the same object generation and baseline bytes.
func (a withdrawalActivity) baseline(t withdrawalTarget, removal *removalReview) *activityBaseline {
	if !a.bounded() {
		return nil
	}
	b := &activityBaseline{
		originalGeneration: t.scope.credentialGeneration,
		sessions:           make(map[uint64]sessionRecord, len(a.sessions)),
		handles:            make(map[uint64]handleRecord, len(a.handles)),
	}
	for i := range a.sessions {
		row := &a.sessions[i]
		s := row.record
		if s.id == 0 || b.sessions[s.id].id != 0 {
			return nil
		}
		b.sessions[s.id] = s
	}
	if b.sessions[t.session] != (sessionRecord{t.session, false}) || b.sessions[t.reconnectSession] != (sessionRecord{t.reconnectSession, true}) {
		return nil
	}
	files := make(map[uint64]handleRecord)
	for i := range a.handles {
		row := &a.handles[i]
		h := row.record
		if h.id == 0 || b.handles[h.id].id != 0 || b.sessions[h.session].id == 0 || h.file == 0 || h.file == t.scope.location.root || h.generation == 0 || h.content == [32]byte{} {
			return nil
		}
		if prior, ok := files[h.file]; ok && (prior.generation != h.generation || prior.content != h.content) {
			return nil
		}
		// Removal independently samples a subset of the tree. An open
		// file cannot contradict a sampled file or alias a directory.
		if removal != nil {
			for _, object := range removal.objects {
				if object.id == h.file && (object.kind != fileSample || object.generation != h.generation || object.content != h.content) {
					return nil
				}
			}
		}
		files[h.file] = h
		b.handles[h.id] = h
	}
	if b.handles[t.handle] != (handleRecord{t.handle, t.session, t.file, t.fileGeneration, true, t.content}) {
		return nil
	}
	return b
}

func (b *activityBaseline) matches(a withdrawalActivity, stage credentialPhase, scope sampleScope) bool {
	if b == nil || !a.bounded() || a.stage != stage || a.scope != scope || len(a.sessions) != len(b.sessions) || len(a.handles) != len(b.handles) {
		return false
	}
	w := activityWitness{scope: scope, stage: stage, originalGeneration: b.originalGeneration, fresh: true}
	closed, denied := stage >= drained, stage >= denialVerified
	sessions := make(map[uint64]bool)
	for i := range a.sessions {
		row := &a.sessions[i]
		id := row.record.id
		if id == 0 || sessions[id] || b.sessions[id] != row.record || row.closed != closed || row.reconnectDenied != denied || !row.corroborated(w) {
			return false
		}
		sessions[id] = true
	}
	handles := make(map[uint64]bool)
	for i := range a.handles {
		row := &a.handles[i]
		id := row.record.id
		var want withdrawalDenial
		if denied {
			want = withdrawalDenial{uncachedReadDenied: true, writeDenied: true, countsObserved: true, content: row.record.content}
		}
		if id == 0 || handles[id] || b.handles[id] != row.record || row.closed != closed || row.denial != want || !row.corroborated(w) {
			return false
		}
		handles[id] = true
	}
	return true
}

// Consume lifecycle transitions once. Retain a read-only comparison for
// the borrowed rows through replacement and the final owner callbacks.
func (c *credentialLifecycle) withdraw(trace *withdrawalTrace, bindings *withdrawalPins, n nonmemberControl, g grantReview, intent permissionIntent, digest [32]byte) (*activityBaseline, func() bool) {
	target := c.target
	b := trace.activity[0].baseline(target, c.removal)
	if b == nil || !bindings.grants.valid() {
		c.hold()
		return nil, nil
	}
	original := trace.filesystems[0].objects
	if c.removal != nil {
		original = c.removal.objects
	}
	validStep := func(i int, scope sampleScope, stage credentialPhase) bool {
		return trace.identities[i].matches(bindings, g, n, scope, stage) && b.matches(trace.activity[i], stage, scope) &&
			bindings.checkStep(trace.dispositions[i], stage, scope, target.binding) &&
			trace.filesystems[i].matches(scope, stage, g, intent, digest, original, b)
	}
	var scopes [5]sampleScope
	var identifiers recoveryChecks
	for i, o := range trace.steps {
		scope := target.scope
		scope.epoch = serviceEpoch{o.service, o.incarnation, o.operation}
		if !trace.targets[i].matches(scope, o.stage, restrictedCheckpoint{}) || !validStep(i, scope, o.stage) || !c.observe(o) {
			c.hold()
			return nil, nil
		}
		x := &trace.identities[i]
		identifiers.retain(captureIdentifiers(x.ids, x.visitorIDs))
		if !bindings.roles.retainGraph(x.roles, &bindings.grants) || !bindings.denial.retainGraph(x.visitorRoles, &bindings.grants) {
			c.hold()
			return nil, nil
		}
		scopes[i] = scope
	}
	return b, func() bool {
		if !bindings.grants.valid() || !identifiers.valid() {
			return false
		}
		for i, scope := range scopes {
			if !validStep(i, scope, trace.steps[i].stage) {
				return false
			}
		}
		return true
	}
}
