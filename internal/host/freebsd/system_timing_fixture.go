//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"time"
)

type startupTimingKey struct{}

// The original factory calls the system source serially. Each child owns
// one record. Four inspections of two policies make at most 4*6 collections.
const maxSystemCollections = 24

type startupTiming struct {
	cpu inspectionCPU
	// Review backing/system, then activation backing/system.
	// Paired count, first/EOF offsets, positive EOF count and last pair.
	StdoutUS [4][6]int64 `json:"stdout_us"`
	// Count, three cumulative phase times and the last three phase times.
	VersionUS   [4][7]int64 `json:"version_us"`
	backingKind string
	Backing     [][]int64 `json:"backing_us"`
	origin      time.Time
	Collections [][4]int64                  `json:"collections"` // offset, elapsed, pass 1, pass 2 (us)
	Probes      map[systemProbe]probeTiming `json:"probes"`
	Last        probeRead                   `json:"last"`
	Status      string                      `json:"status"`
}

type probeRead struct {
	Probe    systemProbe `json:"probe"`
	Position [3]int      `json:"position"` // one-based collection, pass, read
	US       int64       `json:"us"`
}
type probeTiming struct {
	Count    int    `json:"count"`
	Total    int64  `json:"sum"`
	Max      int64  `json:"max"`
	Position [3]int `json:"pos"`
}

// Only SystemUseSource.Collect binds this slot. Provider captures using
// systemCycle on the same caller therefore remain outside the totals.
type systemTimingSlot struct {
	timing                      *startupTiming
	begin, passStart, readStart time.Time
	pass, read                  int
}

func (s *systemTimingSlot) beginCollection(ctx context.Context) {
	t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
	if t == nil {
		return
	}
	if len(t.Collections) >= maxSystemCollections {
		t.Status = "overflow"
		return
	}
	s.timing = t
	s.begin = time.Now()
	s.passStart = s.begin
	s.pass = 1
	t.Collections = append(t.Collections, [4]int64{s.begin.Sub(t.origin).Microseconds(), 0, -1, -1})
}

func (s *systemTimingSlot) endPass() {
	if s.timing == nil {
		return
	}
	end := time.Now()
	rows := s.timing.Collections
	row := &rows[len(rows)-1]
	row[1] = end.Sub(s.begin).Microseconds()
	row[1+s.pass] = end.Sub(s.passStart).Microseconds()
	s.passStart = end
	s.pass++
	s.read = 0
}

func (s *systemTimingSlot) beginRead() {
	if s.timing != nil {
		s.readStart = time.Now()
	}
}

func (s *systemTimingSlot) endRead(p systemProbe) {
	if s.timing != nil {
		s.recordRead(p, time.Since(s.readStart))
	}
}

func (s *systemTimingSlot) recordRead(p systemProbe, elapsed time.Duration) {
	t := s.timing
	switch p {
	case systemVersions, systemGEOM, systemMounts, systemSwap, systemPools, systemPoolGUID, systemPoolTopologyGUID, systemPoolTopologyPath:
	default:
		t.Status = "invalid"
		return
	}
	s.read++
	pos := [3]int{len(t.Collections), s.pass, s.read}
	us := elapsed.Microseconds()
	t.Last = probeRead{p, pos, us}
	entry := t.Probes[p]
	if entry.Count == 0 || us > entry.Max {
		entry.Max, entry.Position = us, pos
	}
	entry.Count++
	entry.Total += us
	t.Probes[p] = entry
}
