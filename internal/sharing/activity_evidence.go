// SPDX-License-Identifier: BSD-3-Clause
package sharing

// A transport failure cannot establish that the service refused access.
type activityResult uint8

const (
	activityRefused activityResult = iota + 1
	activityUnreachable
	activityAllowed
)

// At cutover the current scope can describe a successor. The affected
// sessions and handles still belong to the original credential generation.
type activityWitness struct {
	scope              sampleScope
	stage              credentialPhase
	originalGeneration uint64
	fresh              bool
}

type reconnectObservation struct {
	activityWitness
	record             sessionRecord
	result             activityResult
	principal, session uint64
}

type handleObservation struct {
	activityWitness
	record                   handleRecord
	read, write              activityResult
	uncached, countsObserved bool
	returned, committed      uint64
	after                    [32]byte
}

// Before denial verification neither endpoint may claim a result.
func (s *sessionStatus) corroborated(w activityWitness) bool {
	var want reconnectObservation
	if w.stage >= denialVerified {
		want = reconnectObservation{activityWitness: w, record: s.record, result: activityRefused}
	}
	return s.client == want && s.server == want
}

func (h *handleStatus) corroborated(w activityWitness) bool {
	var want handleObservation
	if w.stage >= denialVerified {
		want = handleObservation{
			activityWitness: w, record: h.record, read: activityRefused, write: activityRefused,
			uncached: true, countsObserved: true, after: h.record.content,
		}
	}
	return h.client == want && h.server == want
}
