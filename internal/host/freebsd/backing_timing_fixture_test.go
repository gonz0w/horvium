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

	"github.com/gonz0w/horvium/internal/storage"
)

func TestBackingTimingPrefix(t *testing.T) {
	for _, kind := range []string{"ufs", "zfs"} {
		n := 4
		if kind == "zfs" {
			n = 6
		}
		for fail := 0; fail <= n; fail++ {
			ctx := lifecycleContext(context.Background(), "startup", time.Now())
			source, _ := persistentFixture(kind)
			original := source.read
			calls := 0
			sentinel := errors.New("private failure")
			source.read = func(c context.Context, p, name string, limit int) (readOutput, error) {
				calls++
				if calls == fail {
					return readOutput{}, sentinel
				}
				return original(c, p, name, limit)
			}
			_, err := source.collect(ctx)
			if fail == 0 && (err != nil || calls != n) || fail != 0 && (err != sentinel || calls != fail) {
				t.Fatal("changed reader result", kind, fail, calls, err)
			}
			line := lifecycleTimingLine(ctx, kind, "first")
			var result struct {
				Rows   [][]int64 `json:"backing_us"`
				Status string
			}
			if json.Unmarshal([]byte(strings.TrimPrefix(line, timingPrefix)), &result) != nil || len(result.Rows) != 1 || len(result.Rows[0]) != calls || result.Status != "recorded" || strings.Contains(line, "private") || strings.Contains(line, "md7") {
				t.Errorf("%s failure %d missing or unsafe probe prefix: %.180s", kind, fail, line)
			}
		}
	}
}

func TestBackingTimingBounds(t *testing.T) {
	for _, kind := range []string{"ufs", "zfs"} {
		ctx := lifecycleContext(context.Background(), "startup", time.Now())
		source, _ := persistentFixture(kind)
		tlog := ctx.Value(startupTimingKey{}).(*startupTiming)
		for i := 1; i <= 48; i++ {
			if _, err := source.collect(ctx); err != nil {
				t.Fatal(err)
			}
			if completeBackingTiming(ctx, kind) != (i == 48) {
				t.Fatal("wrong backing inventory", kind, i)
			}
		}
		// Exercise the joint encoding with all probe classes, both passes,
		// and six-digit durations for every backing read.
		for _, row := range tlog.Backing {
			for i := range row {
				row[i] = 123456
			}
		}
		for i := 0; i < 24; i++ {
			tlog.Collections = append(tlog.Collections, [4]int64{int64(i) * 5000000, 2000000, 1000000, 1000000})
		}
		for _, p := range []systemProbe{systemVersions, systemGEOM, systemMounts, systemSwap, systemPools, systemPoolGUID, systemPoolTopologyGUID, systemPoolTopologyPath} {
			tlog.Probes[p] = probeTiming{Count: 48, Total: 5000000, Max: 500000, Position: [3]int{24, 2, 12}}
		}
		tlog.Last = probeRead{Probe: systemPoolTopologyPath, Position: [3]int{24, 2, 17}, US: 123456}
		for i, count := range []int64{24, 12, 72, 36} {
			tlog.StdoutUS[i] = [6]int64{count, -12345678, -12345, 0, -123456, -123}
			tlog.VersionUS[i] = [7]int64{count, 1234567, 12345678, 123456, 12345, 123456, 1234}
		}
		line := lifecycleTimingLine(ctx, kind, "restart")
		if len(line) > 4096 || !completeStartupTiming(ctx, line) || !strings.Contains(line, `"backing_us":[[`) {
			t.Fatal("lost full timing output", kind, len(line))
		}
		tlog.Backing[47] = tlog.Backing[47][:1]
		if completeBackingTiming(ctx, kind) {
			t.Fatal("accepted partial pass")
		}
		if _, err := source.collect(ctx); err != nil || len(tlog.Backing) != 48 || tlog.Status != "overflow" {
			t.Fatal("unbounded backing collection", err)
		}
	}
}

func TestBackingTimingOriginalDeadline(t *testing.T) {
	ctx := lifecycleContext(context.Background(), "startup", time.Now())
	source, _ := persistentFixture("zfs")
	source.totalTimeout = 45 * time.Second
	source.commandTimeout = 10 * time.Second
	original := source.read
	calls := 0
	source.read = func(c context.Context, p, name string, limit int) (readOutput, error) {
		calls++
		if calls == 5 {
			return readOutput{}, context.DeadlineExceeded
		}
		return original(c, p, name, limit)
	}
	_, err := source.collect(ctx)
	trace := storage.ExtractDeadlineProvenance(err)
	timing := ctx.Value(startupTimingKey{}).(*startupTiming)
	if !errors.Is(err, context.DeadlineExceeded) || calls != 5 || len(timing.Backing) != 1 || len(timing.Backing[0]) != 5 || trace.Status != "complete" || len(trace.Frames) != 2 || trace.Frames[0].Site != "backing-command" || trace.Frames[1].Site != "backing-collector" {
		t.Fatal("lost deadline or failed probe")
	}
	var slot backingTimingSlot
	slot.beginPass(ctx, "zfs", 0)
	slot.beginRead()
	slot.endRead("private")
	if timing.Status != "invalid" || strings.Contains(lifecycleTimingLine(ctx, "zfs", "first"), "private") {
		t.Fatal("accepted unknown probe")
	}
	other := lifecycleContext(context.Background(), "observe", time.Now())
	if _, err := source.collect(other); err != nil || lifecycleTimingLine(other, "zfs", "first") != "" {
		t.Fatal("timed unrelated operation")
	}
}
