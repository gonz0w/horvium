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

// A local selection starts its first read before building the roster.
// Retain the immutable bytes only through this observation.
type recordBaseline struct {
	records  publicRecords
	revision uint64
}

func firstRecords(source publicSource) *recordBaseline {
	if source == nil {
		return nil
	}
	pair := source.snapshot()
	records, ok := pair.read()
	if !ok {
		return nil
	}
	return &recordBaseline{records, pair.revision}
}

// Compare both inputs around the independent effective lookups. The
// serialized owner must still supply current, trusted sources. Two reads
// cannot detect a change that is undone between observations.
func (e grantEvidence) checkSnapshot(groups []groupRef, epoch serviceEpoch) (uint64, bool) {
	return e.mappingSnapshot(groups, epoch, true)
}

func (e grantEvidence) mappingSnapshot(groups []groupRef, epoch serviceEpoch, active bool) (uint64, bool) {
	if e.source == nil {
		return 0, false
	}
	first := e.initialRecords
	if first == nil {
		first = firstRecords(e.source)
	}
	if first == nil || !first.records.matches(e.binding, groups) || !matchesResolution(e.effective, e.binding, groups, epoch, active) {
		return 0, false
	}
	last := e.source.snapshot()
	if last.revision != first.revision {
		return 0, false
	}
	after, ok := last.read()
	if !ok || first.records != after {
		return 0, false
	}
	return first.revision, true
}
