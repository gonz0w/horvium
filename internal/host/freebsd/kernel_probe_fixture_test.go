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

const kernelProbeWhatFixture = "FreeBSD 15.1-RELEASE-p3 GENERIC amd64: synthetic fixture\n"

func kernelProbeFixtureOutput(path string) string {
	if path == "/usr/bin/what" {
		return kernelProbeWhatFixture
	}
	return "15.1-RELEASE-p3\n"
}

func TestKernelProbesBalancedSamples(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var paths []string
	var samples []kernelProbeSample
	var previous *[4]int64
	err := collectKernelProbes(ctx, func(c context.Context, path string, args []string, limit int) (readOutput, error) {
		paths = append(paths, path)
		want := []string{"-k"}
		if path == "/usr/bin/what" {
			want = []string{"-qs", "/boot/kernel/kernel"}
		} else if path != "/bin/freebsd-version" {
			t.Fatal("unexpected command")
		}
		if !reflect.DeepEqual(args, want) || limit != 4096 {
			t.Fatal(args, limit)
		}
		row, ok := c.Value(cpuKey{}).(*[4]int64)
		if !ok || row == previous || *row != [4]int64{} {
			t.Fatal("fresh command CPU slot required")
		}
		previous = row
		if got, ok := c.Deadline(); !ok || !got.Equal(deadlineForVersionComponents(t, ctx)) {
			t.Fatal("caller deadline changed")
		}
		*row = [4]int64{1, 25, 40, 3}
		return testOutput(kernelProbeFixtureOutput(path)), nil
	}, func(sample kernelProbeSample) { samples = append(samples, sample) })
	want := []string{"/usr/bin/what", "/bin/freebsd-version", "/bin/freebsd-version", "/usr/bin/what", "/usr/bin/what", "/bin/freebsd-version", "/bin/freebsd-version", "/usr/bin/what"}
	if err != nil || !reflect.DeepEqual(paths, want) || len(samples) != 8 {
		t.Fatal(err, paths, samples)
	}
	for i, sample := range samples {
		probe := "installed"
		if want[i] == "/usr/bin/what" {
			probe = "what"
		}
		if sample.round != 1+i/2 || sample.probe != probe || sample.cpu != [4]int64{1, 25, 40, 3} {
			t.Fatal(sample)
		}
	}
}

func TestKernelProbesStopAtFirstInvalidResult(t *testing.T) {
	for _, bad := range []string{"error", "missing-pair", "duplicate-pair", "zero-elapsed", "negative-user", "negative-system", "release", "extra-line", "missing-newline", "empty", "stderr", "cancelled", "over-limit"} {
		for _, failAt := range []int{0, 1, 3, 7} {
			t.Run(bad+"-"+string(rune('a'+failAt)), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls, emitted := 0, 0
				err := collectKernelProbes(ctx, func(c context.Context, path string, _ []string, _ int) (readOutput, error) {
					index := calls
					calls++
					row := c.Value(cpuKey{}).(*[4]int64)
					*row = [4]int64{1, 25, 2, 3}
					data := kernelProbeFixtureOutput(path)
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
						case "release":
							data = strings.Replace(data, "p3", "p4", 1)
						case "extra-line":
							data += "extra\n"
						case "missing-newline":
							data = strings.TrimSuffix(data, "\n")
						case "empty":
							data = ""
						case "cancelled":
							cancel()
						case "over-limit":
							data = "FreeBSD 15.1-RELEASE-p3 " + strings.Repeat("x", 4096) + "\n"
						}
					}
					out := testOutput(data)
					if index == failAt && bad == "stderr" {
						out.consumed++
					}
					return out, nil
				}, func(kernelProbeSample) { emitted++ })
				if err == nil || calls != failAt+1 || emitted != failAt || strings.Contains(err.Error(), "private") {
					t.Fatal(err, calls, emitted)
				}
			})
		}
	}
}

func TestKernelProbesWhatIdentityAndStability(t *testing.T) {
	for _, bad := range []string{"empty-remainder", "tab", "control", "unicode", "drift"} {
		ctx := context.Background()
		calls, emitted := 0, 0
		err := collectKernelProbes(ctx, func(c context.Context, path string, _ []string, _ int) (readOutput, error) {
			index := calls
			calls++
			*c.Value(cpuKey{}).(*[4]int64) = [4]int64{1, 25, 2, 3}
			data := kernelProbeFixtureOutput(path)
			if index == 0 && bad != "drift" {
				switch bad {
				case "empty-remainder":
					data = "FreeBSD 15.1-RELEASE-p3 \n"
				case "tab":
					data = "FreeBSD 15.1-RELEASE-p3 x\ty\n"
				case "control":
					data = "FreeBSD 15.1-RELEASE-p3 x\x00y\n"
				case "unicode":
					data = "FreeBSD 15.1-RELEASE-p3 xéy\n"
				}
			}
			if index == 3 && bad == "drift" {
				data = "FreeBSD 15.1-RELEASE-p3 changed printable identification\n"
			}
			return testOutput(data), nil
		}, func(kernelProbeSample) { emitted++ })
		want := 1
		if bad == "drift" {
			want = 4
		}
		if err == nil || calls != want || emitted != want-1 {
			t.Fatal(bad, err, calls, emitted)
		}
	}
}

func TestKernelProbesAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := collectKernelProbes(ctx, func(context.Context, string, []string, int) (readOutput, error) {
		t.Fatal("cancelled diagnostic launched command")
		return readOutput{}, nil
	}, func(kernelProbeSample) { t.Fatal("cancelled diagnostic emitted sample") })
	if err == nil {
		t.Fatal("cancelled diagnostic accepted")
	}
}
