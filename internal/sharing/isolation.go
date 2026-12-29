// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The owner independently identifies the unshared sibling sentinel and
// three synthetic routes. Tokens are scoped to this run, never paths.
type isolationControl struct {
	sentinelFS, sentinelID, sentinelGeneration uint64
	link, snapshot, stream                     uint64
	permissions, contents, sentinel, unrelated [32]byte
}

type isolationState struct {
	namespace, permissions, contents, sentinel, unrelated [32]byte
}

type isolationRoute uint8

const (
	directObject isolationRoute = iota + 1
	siblingLink
	snapshotView
	alternateStream
)

type isolationKey struct {
	route                                 isolationRoute
	token, filesystem, object, generation uint64
	operation                             rights
	recipient                             uint64
}

type isolationAttempt struct {
	isolationOutcome
	proof permissionEvidence[isolationOutcome]
}

type isolationOutcome struct {
	checkpoint                                  restrictedCheckpoint
	scope                                       sampleScope
	client, session                             uint64
	key                                         isolationKey
	authenticated, shareAllowed, countsObserved bool
	result                                      aclVerdict
	entries, returned, committed                uint64
	before, after                               isolationState
}

func (d isolationControl) valid(scope sampleScope) bool {
	return d.sentinelFS != 0 && d.sentinelFS != scope.filesystemGUID && d.sentinelID != 0 && d.sentinelGeneration != 0 &&
		d.link != 0 && d.snapshot != 0 && d.stream != 0 && d.link != d.snapshot && d.link != d.stream && d.snapshot != d.stream &&
		d.permissions != [32]byte{} && d.contents != [32]byte{} && d.sentinel != [32]byte{} && d.unrelated != [32]byte{}
}

// Derive the required attempts from the independently checked tree,
// restricted sibling and outsider identity. Both file-user sessions must
// demonstrate each denial, even when the ACL already predicts it.
func (r *accessResults) isolated(c accessControl, scope sampleScope) bool {
	var sessions, contexts [2]uint64
	for i, who := range r.exchange.logins {
		sessions[i] = who.login.session
		contexts[i] = c.sessions.contexts[i][0]
	}
	return r.isolationMatches(&c, scope, restrictedCheckpoint{}, sessions, contexts, &r.isolation)
}

func (r *accessResults) isolationMatches(c *accessControl, scope sampleScope, step restrictedCheckpoint, sessions, contexts [2]uint64, rows *[64]isolationAttempt) bool {
	d := c.isolation
	if !d.valid(scope) {
		return false
	}
	type attempt struct {
		client, session uint64
		key             isolationKey
	}
	pending := make(map[attempt]int, len(rows))
	require := func(k isolationKey) {
		for i, who := range r.exchange.logins {
			pending[attempt{who.client, sessions[i], k}] = i
		}
	}
	direct := func(s accessSample) {
		k := isolationKey{route: directObject, filesystem: scope.filesystemGUID, object: s.id, generation: s.generation}
		k.operation = editACL
		require(k)
		k.operation = transferOwnership
		require(k)
		if s.id == scope.location.root {
			k.operation = removeRoot
			require(k)
		}
		if s.kind == fileSample {
			k.operation = executeFile
			require(k)
		}
		k.operation, k.recipient = delegateAccess, c.denial.outsider.actor
		require(k)
	}
	for _, s := range r.tree {
		direct(s)
	}
	direct(r.before.sample)
	for _, op := range []rights{readFile, writeFile} {
		require(isolationKey{siblingLink, d.link, d.sentinelFS, d.sentinelID, d.sentinelGeneration, op, 0})
		require(isolationKey{snapshotView, d.snapshot, scope.filesystemGUID, c.control, c.controlGeneration, op, 0})
		require(isolationKey{alternateStream, d.stream, scope.filesystemGUID, c.control, c.controlGeneration, op, 0})
	}
	state := isolationState{c.denial.namespace, d.permissions, d.contents, d.sentinel, d.unrelated}
	for i := range rows {
		a := &rows[i]
		k := attempt{a.client, a.session, a.key}
		client, ok := pending[k]
		if !ok || a.checkpoint != step || a.scope != scope || !a.authenticated || !a.shareAllowed || a.result != aclDenied ||
			!a.countsObserved || a.entries != 0 || a.returned != 0 || a.committed != 0 || a.before != state || a.after != state {
			return false
		}
		if !a.proof.matches(&c.sessions.sessionProfiles, client, c.login.file, contexts[client], a.isolationOutcome) {
			return false
		}
		delete(pending, k)
	}
	return len(pending) == 0
}
