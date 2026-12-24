//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"time"
)

// Each of four inspections checks two domain windows (four backing
// collections each) and two policy pairs (two collections each).
const maxBackingCollections = 4 * (2*4 + 2*2)

type backingTimingSlot struct {
	t     *startupTiming
	pass  int
	start time.Time
}

func backingOrder(kind string) []string {
	switch kind {
	case "ufs":
		return []string{"versions", "ufs-id"}
	case "zfs":
		return []string{"versions", "zfs-id", "pool-id"}
	}
	return nil
}

func (s *backingTimingSlot) beginPass(ctx context.Context, kind string, pass int) {
	if pass == 0 {
		t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
		if t == nil {
			return
		}
		if len(t.Backing) >= maxBackingCollections {
			t.Status = "overflow"
			return
		}
		if len(t.Backing) == 0 {
			t.backingKind = kind
		}
		t.Backing = append(t.Backing, make([]int64, 0, 6))
		s.t = t
	}
	if s.t == nil {
		return
	}
	t := s.t
	order := backingOrder(kind)
	if kind != t.backingKind || len(order) == 0 || len(t.Backing[len(t.Backing)-1]) != pass*len(order) {
		t.Status = "invalid"
		s.t = nil
		return
	}
	s.pass = pass
}

func (s *backingTimingSlot) beginRead() {
	if s.t != nil {
		s.start = time.Now()
	}
}

func (s *backingTimingSlot) endRead(probe string) {
	if s.t == nil {
		return
	}
	elapsed := time.Since(s.start).Microseconds()
	t := s.t
	row := &t.Backing[len(t.Backing)-1]
	order := backingOrder(t.backingKind)
	index := len(*row) - s.pass*len(order)
	if index < 0 || index >= len(order) || probe != order[index] {
		t.Status = "invalid"
		s.t = nil
		return
	}
	// Keep the final attempted read even when it returns a deadline.
	*row = append(*row, elapsed)
}

func completeBackingTiming(ctx context.Context, kind string) bool {
	t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
	if t == nil || t.Status != "recorded" || t.backingKind != kind || len(t.Backing) != maxBackingCollections {
		return false
	}
	width := 2 * len(backingOrder(kind))
	for _, row := range t.Backing {
		if len(row) != width {
			return false
		}
	}
	return true
}
