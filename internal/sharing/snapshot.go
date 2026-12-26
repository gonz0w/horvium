// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "io"

// The owner supplies a coherent pair and retains ownership of both readers.
// No paths or credentials cross this boundary.
type publicSource interface {
	snapshot() publicPair
}

type publicPair struct {
	passwd, group publicInput
	revision      uint64
	complete      bool
}

type publicInput struct {
	reader io.ReaderAt
	size   int64
}

// A one-byte overread requires the reader to report EOF at the exact
// declared boundary. A complete-looking prefix with an I/O error fails.
func (in publicInput) read() (string, bool) {
	if in.reader == nil || in.size <= 0 || in.size > maxPublicBytes {
		return "", false
	}
	buf := make([]byte, int(in.size)+1)
	n, err := in.reader.ReadAt(buf, 0)
	if n != int(in.size) || err != io.EOF {
		return "", false
	}
	return string(buf[:n]), true
}

func (p publicPair) read() (publicRecords, bool) {
	if !p.complete || p.revision == 0 {
		return publicRecords{}, false
	}
	passwd, ok := p.passwd.read()
	if !ok {
		return publicRecords{}, false
	}
	group, ok := p.group.read()
	if !ok {
		return publicRecords{}, false
	}
	return publicRecords{passwd: passwd, group: group, complete: true}, true
}

// Compare both inputs around the independent effective lookups. The
// serialized owner must still supply current, trusted sources. Two reads
// cannot detect a change that is undone between observations.
func (e grantEvidence) checkSnapshot(groups []groupRef, epoch serviceEpoch) (uint64, bool) {
	if e.source == nil {
		return 0, false
	}
	first := e.source.snapshot()
	before, ok := first.read()
	if !ok || !before.matches(e.binding, groups) || !matchesResolution(e.effective, e.binding, groups, epoch) {
		return 0, false
	}
	last := e.source.snapshot()
	if last.revision != first.revision {
		return 0, false
	}
	after, ok := last.read()
	if !ok || before != after {
		return 0, false
	}

	// Providers can invalidate a previously eligible grant. No more
	// callbacks may run after checking the current owner state.
	c := e.lifecycle
	if !c.eligible(e.binding.secretBinding) || c.epoch() != epoch {
		return 0, false
	}
	return first.revision, true
}
