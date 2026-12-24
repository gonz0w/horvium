//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"time"
)

// Only the two instrumented readers bind this key. Other consumers of
// freebsd-version (including provider captures) remain outside the sums.
type versionTimingKey struct{}
type versionGroup struct {
	timing *startupTiming
	index  int
}

var versionCounts = [...]int64{24, 12, 72, 36}

func (s *backingTimingSlot) versionContext(ctx context.Context, probe string) context.Context {
	if s.t == nil || probe != "versions" {
		return ctx
	}
	group := 0
	if len(s.t.Backing) > 12 {
		group = 2
	}
	return context.WithValue(ctx, versionTimingKey{}, versionGroup{s.t, group})
}
func (s *systemTimingSlot) versionContext(ctx context.Context, probe systemProbe) context.Context {
	if s.timing == nil || probe != systemVersions {
		return ctx
	}
	group := 1
	if len(s.timing.Collections) > 6 {
		group = 3
	}
	return context.WithValue(ctx, versionTimingKey{}, versionGroup{s.timing, group})
}

type probeCommandTiming struct {
	cpu                       *[4]int64
	usage                     waitUsage
	stdout                    versionStdout
	row                       *[7]int64
	start, launched, retiring time.Time
}

func beginProbeCommand(ctx context.Context) probeCommandTiming {
	group, ok := ctx.Value(versionTimingKey{}).(versionGroup)
	cpu, _ := ctx.Value(cpuKey{}).(*[4]int64)
	if !ok && cpu == nil {
		return probeCommandTiming{}
	}
	v := probeCommandTiming{cpu: cpu, start: time.Now()}
	if ok {
		v.row = &group.timing.VersionUS[group.index]
	}
	return v
}
func (v *probeCommandTiming) started() {
	if v.row != nil {
		v.launched = time.Now()
	}
}
func (v *probeCommandTiming) decided(stdout versionStdout, usage waitUsage, observedExit bool) {
	v.usage = usage
	if v.row != nil {
		v.retiring = time.Now()
		if observedExit {
			v.stdout = stdout
		}
	}
}

// Only the caller publishes totals, after owner.done synchronizes the
// timestamps. A late owner cannot write into a returned startup record.
func (v *probeCommandTiming) joined() {
	if v.start.IsZero() {
		return
	}
	end := time.Now()
	v.recordCPU(end.Sub(v.start))
	if v.row == nil || v.retiring.IsZero() {
		return
	}
	phases := [3]time.Duration{v.launched.Sub(v.start), v.retiring.Sub(v.launched), end.Sub(v.retiring)}
	v.stdout.publish(v.retiring)
	v.row[0]++
	for i, d := range phases {
		v.row[i+1] += d.Microseconds()
		v.row[i+4] = d.Microseconds()
	}
}

func completeVersionTiming(ctx context.Context) bool {
	t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
	if t == nil {
		return false
	}
	for i, want := range versionCounts {
		if t.VersionUS[i][0] != want {
			return false
		}
	}
	return true
}
