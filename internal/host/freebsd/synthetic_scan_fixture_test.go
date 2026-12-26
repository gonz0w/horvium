//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyntheticScanBalancedAndClean(t *testing.T) {
	root := t.TempDir()
	var order, reported string
	var previous *[4]int64
	err := syntheticScan(t.Context(), root, 256, 161, func(c context.Context, path string, args []string, limit int) (readOutput, error) {
		if path != "/usr/bin/what" || len(args) != 2 || args[0] != "-qs" || limit != 4096 || filepath.Dir(filepath.Dir(args[1])) != root {
			t.Fatal("unexpected command")
		}
		data, err := os.ReadFile(args[1])
		if err != nil || len(data) != 256 {
			t.Fatal("wrong fixture size", err)
		}
		position := filepath.Base(args[1])
		offset := map[string]int{"E": 0, "M": 80, "L": 161}[position]
		want := bytes.Repeat([]byte{'a'}, 256)
		copy(want[offset:], "@(#)Horvium scan fixture\n")
		if !bytes.Equal(data, want) {
			t.Fatal("unexpected marker or filler", position)
		}
		order += position
		row := c.Value(cpuKey{}).(*[4]int64)
		if row == previous || *row != [4]int64{} {
			t.Fatal("timing slot reused")
		}
		previous = row
		*row = [4]int64{1, int64(len(order)), 2, 3}
		return testOutput("Horvium scan fixture\n"), nil
	}, func(round int, sequence string, rows [3][4]int64) {
		if round != len(reported)/3+1 || rows[2][1] != int64(len(order)) {
			t.Fatal("incorrect round or sample")
		}
		reported += sequence
	})
	if err != nil || order != "EMLELMMELMLELEMLME" || reported != order {
		t.Fatal(err, order, reported)
	}
	checkScanCleanup(t, root)
}

func checkScanCleanup(t *testing.T, root string) {
	t.Helper()
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatal("synthetic scratch remains", err)
	}
}

func TestSyntheticScanRefusesDriftAndStops(t *testing.T) {
	for _, mode := range strings.Fields("wrong stderr missing negative cancelled failed modified") {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			calls := 0
			err := syntheticScan(ctx, root, 256, 160, func(c context.Context, _ string, args []string, _ int) (readOutput, error) {
				calls++
				row := c.Value(cpuKey{}).(*[4]int64)
				*row = [4]int64{1, 4, 2, 3}
				out := testOutput("Horvium scan fixture\n")
				if calls == 18 && mode == "modified" {
					if err := os.WriteFile(args[1], []byte("drift"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if calls == 5 {
					switch mode {
					case "wrong":
						out = testOutput("other\n")
					case "stderr":
						out.consumed++
					case "missing":
						row[0] = 0
					case "negative":
						row[2] = -1
					case "cancelled":
						cancel()
					case "failed":
						return out, errors.New("probe failed")
					}
				}
				return out, nil
			}, func(int, string, [3][4]int64) {})
			if err == nil || (mode != "modified" && calls != 5) || (mode == "modified" && calls != 18) {
				t.Fatal(err, calls)
			}
			checkScanCleanup(t, root)
		})
	}
}

func TestSyntheticScanBounds(t *testing.T) {
	for _, dims := range [][2]int{{0, 0}, {128<<20 + 1, 1}, {100, 1}, {100, 99}, {100, -1}} {
		if syntheticScan(t.Context(), t.TempDir(), dims[0], dims[1], nil, nil) == nil {
			t.Fatal("invalid geometry", dims)
		}
	}
}
