//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestVersionTupleChild(t *testing.T) {
	valid := []string{"tuple", "65536", "/boot/kernel/kernel"}
	if !tupleArgs(valid) {
		t.Fatal("pinned selection denied")
	}
	for _, args := range [][]string{nil, valid[:2], append(slices.Clone(valid), "extra"), {"installed", "65536", valid[2]}, {"tuple", "1024", valid[2]}, {"tuple", "65536", "/boot/other/kernel"}, {"tuple", "65536", "/boot/kernel/./kernel"}} {
		if tupleArgs(args) {
			t.Fatal("accepted changed selection")
		}
	}
	for _, tc := range []struct {
		data         string
		closeFault   bool
		code, length int
	}{
		{"@(#)" + strings.Repeat("a", 4095), false, 0, 4096},
		{"@(#)" + strings.Repeat("a", 4096), false, 2, 0},
		{"@(#)release", true, 2, 0}, {"no marker", false, 1, 0},
	} {
		in := &whatInput{Reader: strings.NewReader(tc.data), fail: tc.closeFault}
		var out bytes.Buffer
		if tupleStream(t.Context(), in, &out) != tc.code || !in.closed || out.Len() != tc.length {
			t.Fatal("invalid scanner result")
		}
	}
}

func TestVersionTupleOrder(t *testing.T) {
	const distinct = "15.1-RELEASE-p1\n15.1-RELEASE-p2\n15.1-RELEASE-p3\n"
	if !tupleMatches(readOutput{[]byte(distinct), len(distinct)}, distinct) ||
		tupleMatches(readOutput{[]byte("15.1-RELEASE-p2\n15.1-RELEASE-p1\n15.1-RELEASE-p3\n"), len(distinct)}, distinct) {
		t.Fatal("order not preserved")
	}
	var calls, emitted string
	read := func(ctx context.Context, path string, args []string, limit int) (readOutput, error) {
		if limit != 4096 {
			t.Fatal("capture budget")
		}
		switch {
		case path == "/bin/freebsd-version" && slices.Equal(args, []string{"-kru"}):
			calls += "A"
		case path == "/bin/sh" && slices.Equal(args, []string{"-o", "pipefail", "control", "-kru"}):
			calls += "B"
		case path == "/bin/sh" && slices.Equal(args, []string{"-o", "pipefail", "candidate", "-kru"}):
			calls += "C"
		default:
			t.Fatal("unexpected command")
		}
		row, _ := ctx.Value(cpuKey{}).(*[4]int64)
		if len(calls) <= 3 {
			if row != nil {
				t.Fatal("timed correctness triplet")
			}
		} else {
			if row == nil || *row != [4]int64{} {
				t.Fatal("missing or stale wait slot")
			}
			*row = [4]int64{1, int64(len(calls)), 3, 4}
		}
		data := bytes.Repeat([]byte("15.1-RELEASE-p3\n"), 3)
		return readOutput{data, len(data)}, nil
	}
	err := collectVersionTuples(t.Context(), "control", "candidate", read, func(round int, arm byte, row [4]int64) {
		if round != len(emitted)/3+1 || row != [4]int64{1, int64(len(emitted) + 4), 3, 4} {
			t.Fatal("misattributed wait")
		}
		emitted += string(arm)
	})
	if err != nil || calls != "ABCABCACBBACBCACABCBA" || emitted != calls[3:] {
		t.Fatalf("sequence %q %q %v", calls, emitted, err)
	}
}

func TestVersionTupleRefusal(t *testing.T) {
	for _, fault := range []string{"short", "extra", "status", "stderr", "drift", "missing", "duplicate", "elapsed", "user", "system", "cancel", "absent", "debt"} {
		t.Run(fault, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			calls, samples := 0, 0
			read := func(c context.Context, _ string, _ []string, _ int) (readOutput, error) {
				calls++
				row, _ := c.Value(cpuKey{}).(*[4]int64)
				if row != nil {
					*row = [4]int64{1, 100, 4, 5}
				}
				data := bytes.Repeat([]byte("15.1-RELEASE-p3\n"), 3)
				out := readOutput{data, len(data)}
				if calls == 6 {
					switch fault {
					case "short":
						out.data = data[16:]
						out.consumed = len(out.data)
					case "extra":
						out.data = append(data, '\n')
						out.consumed++
					case "status":
						return out, ErrExit
					case "stderr":
						out.consumed++
					case "drift":
						data[14] = '4'
					case "missing":
						row[0] = 0
					case "duplicate":
						row[0] = 2
					case "elapsed":
						row[1] = 0
					case "user":
						row[2] = -1
					case "system":
						row[3] = -1
					case "cancel":
						cancel()
					case "absent":
						return readOutput{}, os.ErrNotExist
					case "debt":
						return out, ErrCleanupDebt
					}
				}
				return out, nil
			}
			err := collectVersionTuples(ctx, "control", "candidate", read, func(int, byte, [4]int64) { samples++ })
			if err == nil || calls != 6 || samples != 2 {
				t.Fatal("fault accepted or measurements continued")
			}
		})
	}
}
