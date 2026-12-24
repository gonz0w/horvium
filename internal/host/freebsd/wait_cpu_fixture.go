//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"os/exec"
	"syscall"
	"time"
)

// Four inspections, each with backing version, filesystem, pool,
// then version and other commands for system-use, properties and providers
// respectively. Entries hold paired count, elapsed, user and system
// microseconds.
type inspectionCPU [4][9][4]int64
type cpuKey struct{}

func (s *backingTimingSlot) probeContext(ctx context.Context, probe string) context.Context {
	if s.t == nil || len(s.t.Backing) == 0 {
		return ctx
	}
	group := 0
	switch probe {
	case "versions":
		ctx = s.versionContext(ctx, probe)
	case "ufs-id", "zfs-id":
		group = 1
	case "pool-id":
		group = 2
	default:
		return ctx
	}
	return context.WithValue(ctx, cpuKey{}, &s.t.cpu[(len(s.t.Backing)-1)/12][group])
}

func (s *systemTimingSlot) probeContext(ctx context.Context, probe systemProbe) context.Context {
	if s.timing == nil || len(s.timing.Collections) == 0 {
		return ctx
	}
	group := 4
	if probe == systemVersions {
		ctx = s.versionContext(ctx, probe)
		group = 3
	}
	return context.WithValue(ctx, cpuKey{}, &s.timing.cpu[(len(s.timing.Collections)-1)/6][group])
}

func propertyCPUContext(ctx context.Context, p poolProbe) context.Context {
	return policyCPUContext(ctx, 5, p == poolVersions)
}

func providerCPUContext(ctx context.Context, p systemProbe) context.Context {
	return policyCPUContext(ctx, 7, p == systemVersions)
}

// Each policy collects properties and providers just before the third
// or fourth system-use collection. Bind only CPU, leaving version phase
// and stdout samples scoped to the original two readers.
func policyCPUContext(ctx context.Context, group int, version bool) context.Context {
	t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
	if t == nil {
		return ctx
	}
	n := len(t.Collections)
	if n >= maxSystemCollections || (n%6 != 2 && n%6 != 3) || len(t.Backing) != 2*n {
		t.Status = "invalid"
		return ctx
	}
	if !version {
		group++
	}
	return context.WithValue(ctx, cpuKey{}, &t.cpu[n/6][group])
}

type waitUsage func() (time.Duration, time.Duration, bool)

// The only reader is the caller after owner.done. Never wait again or
// inspect ProcessState on a late owner still inside its cleanup reserve.
func commandUsage(ctx context.Context, cmd *exec.Cmd) waitUsage {
	if ctx.Value(cpuKey{}) == nil {
		return nil
	}
	return func() (time.Duration, time.Duration, bool) {
		state := cmd.ProcessState
		if state == nil {
			return 0, 0, false
		}
		if usage, ok := state.SysUsage().(*syscall.Rusage); !ok || usage == nil {
			return 0, 0, false
		}
		return state.UserTime(), state.SystemTime(), true
	}
}

func (v *probeCommandTiming) recordCPU(elapsed time.Duration) {
	if v.cpu == nil || v.usage == nil {
		return
	}
	user, system, ok := v.usage()
	if !ok || user < 0 || system < 0 {
		return
	}
	v.cpu[0]++
	v.cpu[1] += elapsed.Microseconds()
	v.cpu[2] += user.Microseconds()
	v.cpu[3] += system.Microseconds()
}

func completeWaitCPU(ctx context.Context, kind string) bool {
	t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
	if t == nil || kind != t.backingKind {
		return false
	}
	pools := t.Probes[systemPoolGUID].Count
	if pools%48 != 0 {
		return false
	}
	// Two policies, two passes each, two leaves per mirror.
	want := [...]int64{24, 24, 24, 12, 12 * (4 + 3*int64(pools/48)), 4, 28, 4, 28}
	if kind == "ufs" {
		want[2] = 0
	}
	for _, inspection := range t.cpu {
		for i, row := range inspection {
			if row[0] != want[i] {
				return false
			}
		}
	}
	return true
}
