//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestVersionComponentsBalancedSamples(t *testing.T) {
	want := []string{"-kru", "-u", "-ru", "-kru", "-ku", "-ru", "-ku", "-u", "-kru", "-ku", "-kru", "-ru", "-u", "-kru", "-u", "-ku", "-ru"}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	var flags []string
	var samples []versionComponentSample
	var previous *[4]int64
	err := collectVersionComponents(ctx, func(c context.Context, flag string) (readOutput, error) {
		flags = append(flags, flag)
		row, ok := c.Value(cpuKey{}).(*[4]int64)
		if !ok || row == previous || *row != [4]int64{} {
			t.Fatal("fresh command CPU slot required")
		}
		previous = row
		if got, ok := c.Deadline(); !ok || !got.Equal(deadlineForVersionComponents(t, ctx)) {
			t.Fatal("caller deadline changed")
		}
		*row = [4]int64{1, 25, 40, 3}
		return testOutput(versionComponentOutput(flag)), nil
	}, func(sample versionComponentSample) { samples = append(samples, sample) })
	if err != nil || !reflect.DeepEqual(flags, want) || len(samples) != len(want) {
		t.Fatal(err, flags, samples)
	}
	for i, sample := range samples {
		round := 0
		if i > 0 {
			round = 1 + (i-1)/4
		}
		if sample.round != round || sample.flags != want[i] || sample.cpu != [4]int64{1, 25, 40, 3} {
			t.Fatal(sample)
		}
	}
}

func deadlineForVersionComponents(t *testing.T, ctx context.Context) time.Time {
	t.Helper()
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Fatal("missing fixture deadline")
	}
	return deadline
}

func versionComponentOutput(flag string) string {
	count := map[string]int{"-u": 1, "-ru": 2, "-ku": 2, "-kru": 3}[flag]
	return strings.Repeat("15.1-RELEASE-p3\n", count)
}

func TestVersionComponentsStopAtFirstInvalidResult(t *testing.T) {
	for _, bad := range []string{"error", "missing-pair", "duplicate-pair", "zero-elapsed", "negative-user", "negative-system", "drift", "extra-line", "missing-newline", "empty", "stderr", "cancelled"} {
		for _, failAt := range []int{0, 1, 4, 9, 16} {
			t.Run(bad+"-"+string(rune('a'+failAt)), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls, emitted := 0, 0
				err := collectVersionComponents(ctx, func(c context.Context, flag string) (readOutput, error) {
					index := calls
					calls++
					row := c.Value(cpuKey{}).(*[4]int64)
					*row = [4]int64{1, 25, 2, 3}
					data := versionComponentOutput(flag)
					if index == failAt {
						switch bad {
						case "error":
							return testOutput(data), errors.New("private diagnostic detail")
						case "missing-pair":
							row[0] = 0
						case "duplicate-pair":
							row[0] = 2
						case "zero-elapsed":
							row[1] = 0
						case "negative-user":
							row[2] = -1
						case "negative-system":
							row[3] = -1
						case "drift":
							data = strings.Replace(data, "p3", "p4", 1)
						case "extra-line":
							data += "15.1-RELEASE-p3\n"
						case "missing-newline":
							data = strings.TrimSuffix(data, "\n")
						case "empty":
							data = ""
						case "cancelled":
							cancel()
						}
					}
					out := testOutput(data)
					if index == failAt && bad == "stderr" {
						out.consumed++
					}
					return out, nil
				}, func(versionComponentSample) { emitted++ })
				if err == nil || calls != failAt+1 || emitted != failAt || strings.Contains(err.Error(), "private") {
					t.Fatal(err, calls, emitted)
				}
			})
		}
	}
}

func TestVersionComponentsAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := collectVersionComponents(ctx, func(context.Context, string) (readOutput, error) {
		t.Fatal("cancelled fixture launched command")
		return readOutput{}, nil
	}, func(versionComponentSample) { t.Fatal("cancelled fixture emitted sample") })
	if err == nil {
		t.Fatal("cancelled fixture accepted")
	}
}
