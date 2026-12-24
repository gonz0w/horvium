//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitCPUJoinedOnly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := lifecycleContext(context.Background(), "startup", time.Now())
		var b backingTimingSlot
		b.beginPass(ctx, "zfs", 0)
		c := b.probeContext(ctx, "pool-id")
		timing := ctx.Value(startupTimingKey{}).(*startupTiming)
		var slot commandSlot
		waited, reads := 0, 0
		run := func(delay time.Duration, valid bool) error {
			return ownedCommand(c, &slot, 10*time.Millisecond, func() (commandCalls, error) {
				calls := fakeOwnedCalls(&ownerEvents{})
				calls.wait = func() error { time.Sleep(delay); waited++; return nil }
				calls.usage = func() (time.Duration, time.Duration, bool) {
					if waited == 0 {
						t.Error("CPU read before Wait")
					}
					reads++
					return 2111 * time.Microsecond, 333 * time.Microsecond, valid
				}
				return calls, nil
			})
		}
		if err := run(time.Millisecond, true); err != nil {
			t.Fatal(err)
		}
		if err := run(2*time.Millisecond, false); err != nil {
			t.Fatal(err)
		}
		if err := run(time.Second, true); !errors.Is(err, ErrCleanupDebt) {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if waited != 3 || reads != 2 || timing.cpu[0][2] != [4]int64{1, 1000, 2111, 333} {
			t.Fatal(waited, reads, timing.cpu)
		}
		if _, _, ok := commandUsage(c, &exec.Cmd{})(); ok {
			t.Fatal("absent ProcessState counted")
		}
		if commandUsage(ctx, &exec.Cmd{}) != nil {
			t.Fatal("unscoped command included")
		}
	})
}

func TestWaitCPUInspections(t *testing.T) {
	for _, kind := range []string{"ufs", "zfs"} {
		ctx := lifecycleContext(context.Background(), "startup", time.Now())
		timing := ctx.Value(startupTimingKey{}).(*startupTiming)
		var slot commandSlot
		run := func(c context.Context) {
			t.Helper()
			err := ownedCommand(c, &slot, time.Second, func() (commandCalls, error) {
				calls := fakeOwnedCalls(&ownerEvents{})
				calls.usage = func() (time.Duration, time.Duration, bool) { return time.Microsecond, 2 * time.Microsecond, true }
				return calls, nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		b, _ := persistentFixture(kind)
		original := b.read
		b.read = func(c context.Context, p, name string, n int) (readOutput, error) {
			run(c)
			return original(c, p, name, n)
		}
		rows := systemCaptures()
		system := useSource(func(c context.Context, p systemProbe, name string, n int) (readOutput, error) {
			run(c)
			return testOutput(rows[p]), nil
		})
		for range 24 {
			for range 2 {
				if _, err := b.collect(ctx); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := system.Collect(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if !completeWaitCPU(ctx, kind) {
			t.Fatal(timing.cpu)
		}
		for _, inspection := range timing.cpu {
			counts := [5]int64{24, 24, 24, 12, 48}
			if kind == "ufs" {
				counts[2] = 0
			}
			for i, row := range inspection {
				if row[0] != counts[i] || row[2] != counts[i] || row[3] != 2*counts[i] {
					t.Fatal(row)
				}
			}
		}
		line := lifecycleCPULine(ctx, kind, "first")
		if !strings.HasPrefix(line, cpuPrefix) || len(line) > 2048 || !json.Valid([]byte(strings.TrimPrefix(line, cpuPrefix))) || strings.Contains(lifecycleTimingLine(ctx, kind, "first"), "cpu_us") {
			t.Fatal(line)
		}
		if lifecycleCPULine(ctx, kind, strings.Repeat("x", 2048)) != "" || lifecycleCPULine(context.Background(), kind, "first") != "" {
			t.Fatal("unbounded or unscoped CPU record")
		}
		timing.cpu[3][4][0]--
		if completeWaitCPU(ctx, kind) {
			t.Fatal("incomplete sample accepted")
		}
	}
}

const cpuPrefix = "POLICY_ROOT_LIFECYCLE_CPU "

func lifecycleCPULine(ctx context.Context, kind, mode string) string {
	t, _ := ctx.Value(startupTimingKey{}).(*startupTiming)
	if t == nil {
		return ""
	}
	data, err := json.Marshal(struct {
		Filesystem string        `json:"filesystem"`
		Mode       string        `json:"mode"`
		CPU        inspectionCPU `json:"cpu_us"`
	}{kind, mode, t.cpu})
	if err != nil || len(cpuPrefix)+len(data) > 2048 {
		return ""
	}
	return cpuPrefix + string(data)
}
