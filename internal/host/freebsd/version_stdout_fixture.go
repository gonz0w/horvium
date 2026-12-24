//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"time"
)

// One stdout reader writes the two monotonic timestamps. Only the caller
// receiving owner.done (after the reader joins) can publish a pair.
type versionStdout struct{ events *stdoutEvents }
type stdoutEvents struct {
	first, eof time.Time
	row        *[6]int64
}

func newVersionStdout(ctx context.Context) versionStdout {
	group, ok := ctx.Value(versionTimingKey{}).(versionGroup)
	if !ok {
		return versionStdout{}
	}
	return versionStdout{events: &stdoutEvents{row: &group.timing.StdoutUS[group.index]}}
}

func (s sink) firstData(n int) {
	if e := s.stdout.events; s.keep && e != nil && n > 0 && e.first.IsZero() {
		e.first = time.Now()
	}
}

func (s sink) finished(err error) {
	if e := s.stdout.events; s.keep && e != nil && err == nil {
		e.eof = time.Now()
	}
}

func (s versionStdout) publish(exit time.Time) {
	e := s.events
	if e == nil || e.first.IsZero() || e.eof.IsZero() {
		return
	}
	first, eof := e.first.Sub(exit).Microseconds(), e.eof.Sub(exit).Microseconds()
	row := e.row
	row[0]++
	row[1] += first
	row[2] += eof
	if eof > 0 {
		row[3]++
	}
	row[4], row[5] = first, eof
}

func completeStdoutTiming(ctx context.Context) bool {
	t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
	if t == nil {
		return false
	}
	for i, n := range versionCounts {
		if t.StdoutUS[i][0] != n {
			return false
		}
	}
	return true
}
