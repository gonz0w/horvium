//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

const timingPrefix = "POLICY_ROOT_LIFECYCLE_TIMING "

func lifecycleTimingLine(c context.Context, kind, mode string) string {
	timing, _ := c.Value(startupTimingKey{}).(*startupTiming)
	if timing == nil {
		return ""
	}
	if timing.backingKind != "" && timing.backingKind != kind {
		timing.Status = "invalid"
	}
	data, err := json.Marshal(struct {
		Filesystem string `json:"filesystem"`
		Mode       string `json:"mode"`
		*startupTiming
	}{kind, mode, timing})
	if err != nil || len(data)+len(timingPrefix) > 4096 {
		return timingPrefix + `{"status":"overflow"}`
	}
	return timingPrefix + string(data)
}

func completeStartupTiming(c context.Context, line string) bool {
	timing, _ := c.Value(startupTimingKey{}).(*startupTiming)
	if timing == nil || timing.Status != "recorded" || len(timing.Collections) != maxSystemCollections || !strings.HasPrefix(line, timingPrefix) || len(line) > 4096 || !strings.Contains(line, `"status":"recorded"`) {
		return false
	}
	for _, row := range timing.Collections {
		if row[2] < 0 || row[3] < 0 {
			return false
		}
	}
	for _, p := range []systemProbe{systemVersions, systemGEOM, systemMounts, systemSwap, systemPools} {
		if timing.Probes[p].Count != 2*maxSystemCollections {
			return false
		}
	}
	return true
}

func TestStartupTimingCollections(t *testing.T) {
	for _, fail := range []bool{false, true} {
		start := time.Now()
		caller, cancel := context.WithTimeout(context.Background(), 180*time.Second)
		defer cancel()
		ctx := lifecycleContext(caller, "startup", start)
		calls := 0
		rows := systemCaptures()
		sentinel := errors.New("private fixture detail")
		source := useSource(func(c context.Context, p systemProbe, name string, limit int) (readOutput, error) {
			calls++
			if fail && calls == 17 {
				return readOutput{}, sentinel
			}
			return testOutput(rows[p]), nil
		})
		if _, err := source.Collect(ctx); err != nil {
			t.Fatal(err)
		}
		_, err := source.Collect(ctx)
		if fail && (err != sentinel || calls != 17) || !fail && (err != nil || calls != 20) {
			t.Fatal("changed collection behavior", calls, err)
		}
		line := lifecycleTimingLine(ctx, "zfs", "restart")
		raw, ok := strings.CutPrefix(line, "POLICY_ROOT_LIFECYCLE_TIMING ")
		var got struct {
			Filesystem, Mode, Status string
			Collections              [][4]int64
			Probes                   map[string]struct{ Count int }
			Last                     struct {
				Probe    string
				Position [3]int
			}
		}
		if !ok || len(line) > 4096 || strings.Contains(line, "private") || json.Unmarshal([]byte(raw), &got) != nil || got.Filesystem != "zfs" || got.Mode != "restart" || len(got.Collections) != 2 {
			t.Fatalf("missing bounded timing: %.160s", line)
		}
		if got.Probes["versions"].Count != 4 || got.Probes["geom"].Count != 4 {
			t.Fatal("lost repeated probes")
		}
		if fail && (got.Last.Probe != "geom" || got.Last.Position != [3]int{2, 2, 2}) {
			t.Fatal("lost failing read")
		}
		// Providers also use capture but must not enter system-use accounting.
		other := systemCycle{source: source, bytes: source.bytes, lines: source.records}
		if _, err := other.capture(ctx, systemGEOM, "private"); err != nil || line != lifecycleTimingLine(ctx, "zfs", "restart") {
			t.Fatal("unrelated capture counted")
		}
		if lifecycleTimingLine(lifecycleContext(caller, "observe", start), "ufs", "first") != "" {
			t.Fatal("enabled outside startup")
		}
	}
}

func TestStartupTimingBoundsAndMaximum(t *testing.T) {
	ctx := lifecycleContext(context.Background(), "startup", time.Now())
	timing := ctx.Value(startupTimingKey{}).(*startupTiming)
	for i := 1; i <= maxSystemCollections; i++ {
		var slot systemTimingSlot
		slot.beginCollection(ctx)
		for _, us := range []int{13, 37, 15} {
			slot.recordRead(systemPools, time.Duration(us)*time.Microsecond)
		}
		slot.endPass()
		slot.recordRead(systemSwap, time.Millisecond)
		slot.endPass()
	}
	if got := timing.Probes[systemPools]; got.Count != 72 || got.Total != 24*65 || got.Max != 37 || got.Position != [3]int{1, 1, 2} {
		t.Fatal(got)
	}
	if timing.Status != "recorded" || timing.Last.Position != [3]int{24, 2, 1} {
		t.Fatal("lost last pass")
	}
	var extra systemTimingSlot
	extra.beginCollection(ctx)
	if timing.Status != "overflow" || len(timing.Collections) != 24 || extra.timing != nil {
		t.Fatal("unbounded series")
	}
	line := lifecycleTimingLine(ctx, "ufs", "first")
	if len(line) > 4096 || !strings.Contains(line, `"status":"overflow"`) {
		t.Fatal("missing overflow")
	}
}

func TestStartupTimingSuccessAndTruncation(t *testing.T) {
	ctx := lifecycleContext(context.Background(), "startup", time.Now())
	rows := systemCaptures()
	source := useSource(func(_ context.Context, p systemProbe, _ string, _ int) (readOutput, error) {
		return testOutput(rows[p]), nil
	})
	for i := 0; i < 24; i++ {
		if _, err := source.Collect(ctx); err != nil {
			t.Fatal(err)
		}
		line := lifecycleTimingLine(ctx, "ufs", "first")
		if completeStartupTiming(ctx, line) != (i == 23) {
			t.Fatal("wrong completeness", i)
		}
	}
	if line := lifecycleTimingLine(ctx, strings.Repeat("x", 4096), "first"); len(line) > 4096 || completeStartupTiming(ctx, line) {
		t.Fatal("oversized record accepted")
	}
}
