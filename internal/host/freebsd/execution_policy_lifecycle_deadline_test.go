//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/storage"
)

func lifecycleContext(c context.Context, stage string, start time.Time) context.Context {
	if stage == "startup" {
		timing := &startupTiming{origin: start, Collections: make([][4]int64, 0, maxSystemCollections), Probes: make(map[systemProbe]probeTiming, 8), Status: "recorded"}
		return context.WithValue(storage.EnableDeadlineProvenance(c, start), startupTimingKey{}, timing)
	}
	return c
}

func lifecycleVersionContext(c context.Context, stage string, start time.Time, arm string) context.Context {
	c = lifecycleContext(c, stage, start)
	if stage == "startup" && arm != "" {
		return withZFSRoute(c, arm)
	}
	return c
}

func lifecycleOutput(t *testing.T, kind string, row policyLifecycleStage, operation error) string {
	t.Helper()
	data, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	scalar := "POLICY_ROOT_LIFECYCLE_STAGE " + string(data)
	if row.Stage != "startup" || row.OperationError != "deadline" {
		return scalar
	}
	record := struct {
		Filesystem string                     `json:"filesystem"`
		Mode       string                     `json:"mode"`
		Caller     string                     `json:"caller_error"`
		Trace      storage.DeadlineProvenance `json:"trace"`
	}{kind, row.Mode, row.CallerError, storage.ExtractDeadlineProvenance(operation)}
	trace, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	return scalar + "\nPOLICY_ROOT_LIFECYCLE_DEADLINE " + string(trace)
}

func TestPolicyLifecycleDeadline(t *testing.T) {
	for _, tc := range []struct {
		kind, mode, status, caller string
		frames                     int
	}{
		{"ufs", "first", "success", "none", 0},
		{"zfs", "first", "complete", "none", 1},
		{"ufs", "restart", "complete", "deadline", 1},
		{"zfs", "restart", "unattributed", "none", 0},
		{"ufs", "first", "ambiguous", "none", 1},
		{"zfs", "restart", "overflow", "none", 13},
	} {
		t.Run(tc.status+tc.caller, func(t *testing.T) {
			start := time.Now()
			if tc.caller == "deadline" {
				start = start.Add(-181 * time.Second)
			}
			original, stop, err := newPolicyLifecycleCaller("startup", start)
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			deadline, _ := original.Deadline()
			c := lifecycleContext(original, "startup", start)
			if d, ok := c.Deadline(); !ok || d != deadline || c.Done() != original.Done() || lifecycleContext(original, "observe", start) != original {
				t.Fatal("caller changed")
			}
			var op error
			owner := tc.status == "success"
			if !owner {
				op = fmt.Errorf("private detail: %w", context.DeadlineExceeded)
			}
			if tc.status == "ambiguous" {
				op = errors.Join(op, context.DeadlineExceeded)
			}
			child, cancel := context.WithDeadline(c, start.Add(90*time.Second))
			defer cancel()
			for i := 0; i < tc.frames; i++ {
				op = storage.AnnotateDeadlineReturn(child, c, op, storage.DeadlineActivation, storage.DeadlineFinalInspection, 90*time.Second)
			}
			row, err := newPolicyLifecycleStage(tc.mode, "startup", start, c, deadline, op, &owner)
			if err != nil {
				t.Fatal(err)
			}
			data, _ := json.Marshal(row)
			scalar := "POLICY_ROOT_LIFECYCLE_STAGE " + string(data)
			got := lifecycleOutput(t, tc.kind, row, op)
			if owner {
				if got != scalar {
					t.Fatal("changed success")
				}
				return
			}
			trace, ok := strings.CutPrefix(got, scalar+"\nPOLICY_ROOT_LIFECYCLE_DEADLINE ")
			var record struct {
				Filesystem string
				Mode       string
				Caller     string `json:"caller_error"`
				Trace      storage.DeadlineProvenance
			}
			if !ok || len(got) > 16<<10 || strings.Contains(got, "private detail") || json.Unmarshal([]byte(trace), &record) != nil || record.Filesystem != tc.kind || record.Mode != tc.mode || record.Caller != tc.caller || record.Trace.Status != tc.status {
				t.Fatalf("wrong deadline record: %.450s", got)
			}
			encoded, _ := json.Marshal(record.Trace)
			if len(encoded) > 8192 || len(record.Trace.Frames) > 12 {
				t.Fatal("trace limit")
			}
			if tc.status == "complete" {
				if len(record.Trace.Frames) != 1 {
					t.Fatal("missing frame")
				}
				f := record.Trace.Frames[0]
				if f.Phase != "final-inspection" || f.ParentDeadlineNS != int64(180*time.Second) || f.ParentAfter != tc.caller {
					t.Fatal("wrong pre-cancel attribution")
				}
			}
		})
	}
}
