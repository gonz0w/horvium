//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestWhatCostPairs(t *testing.T) {
	dir := t.TempDir()
	image := []byte("1234567890123456@(#)same\x00rest")
	original := bytes.Clone(image)
	var sequence string
	rounds := 0
	read := func(ctx context.Context, size int, installed bool) ([]byte, error) {
		data, err := os.ReadFile(filepath.Join(dir, "input"))
		if err != nil || string(data) != "@(#)same\n0123456@(#)same\x00rest" {
			t.Fatal("control bytes")
		}
		id := byte('A')
		if installed {
			id += 4
		}
		switch size {
		case 0:
		case 1024:
			id++
		case 16384:
			id += 2
		case 65536:
			id += 3
		default:
			t.Fatal("unexpected size")
		}
		sequence += string(id)
		row := ctx.Value(cpuKey{}).(*[4]int64)
		if *row != [4]int64{} {
			t.Fatal("stale sample")
		}
		*row = [4]int64{1, int64(len(sequence)), 2, 3}
		return []byte("same\n0"), nil
	}
	err := collectWhatCosts(t.Context(), dir, image, []byte("same\n0"), read, func(round int, order string, rows [8][4]int64) {
		rounds++
		if rounds != round || order != sequence[len(sequence)-8:] {
			t.Fatal("round mismatch")
		}
		for j, row := range rows {
			if row != [4]int64{1, int64((round-1)*8 + j + 1), 2, 3} {
				t.Fatal("misattributed sample")
			}
		}
	})
	if err != nil || rounds != 8 || sequence != "ABHCGDFEBCADHEGFCDBEAFHGDECFBGAHEFDGCHBAFGEHDACBGHFAEBDCHAGBFCED" || !bytes.Equal(image, original) {
		t.Fatalf("pairing %q %v", sequence, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "input")); !os.IsNotExist(err) {
		t.Fatal("control left behind")
	}
}

func TestWhatCostRejectsFaults(t *testing.T) {
	for _, fault := range []string{"status", "line", "command", "missing", "duplicate", "elapsed", "user", "system", "cancel", "drift", "occupied", "cleanup"} {
		t.Run(fault, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			dir := t.TempDir()
			file := filepath.Join(dir, "input")
			write := func() {
				if os.WriteFile(file, []byte("original"), 0600) != nil {
					t.Fatal("setup")
				}
			}
			if fault == "occupied" {
				write()
			}
			calls := 0
			read := func(ctx context.Context, _ int, _ bool) ([]byte, error) {
				calls++
				row := ctx.Value(cpuKey{}).(*[4]int64)
				*row = [4]int64{1, 123, 2, 3}
				if calls == 2 {
					switch fault {
					case "status":
						return []byte("same\n1"), nil
					case "line":
						return []byte("else\n0"), nil
					case "command":
						return nil, errors.New("guard")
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
					case "drift":
						write()
					case "cleanup":
						if os.Remove(file) != nil {
							t.Fatal("remove")
						}
					}
				}
				return []byte("same\n0"), nil
			}
			rounds := 0
			err := collectWhatCosts(ctx, dir, []byte("1234567890123456@(#)same"), []byte("same\n0"), read, func(int, string, [8][4]int64) { rounds++ })
			if err == nil {
				t.Fatal("fault accepted")
			}
			data, e := os.ReadFile(file)
			if fault == "occupied" {
				if calls != 0 || string(data) != "original" {
					t.Fatal("overwrote existing file")
				}
			} else if !os.IsNotExist(e) {
				t.Fatal("scratch leak")
			} else if fault != "drift" && fault != "cleanup" && (calls != 2 || rounds != 0) {
				t.Fatal("continued after failed observation")
			}
		})
	}
}

type whatSizedReader struct {
	*bytes.Reader
	width int
	reads int
}

func (r *whatSizedReader) Read(p []byte) (int, error) {
	if len(p) != r.width {
		return 0, errors.New("wrong read request size")
	}
	r.reads++
	return r.Reader.Read(p)
}
func (*whatSizedReader) Close() error { return nil }

func TestWhatCostReadSizes(t *testing.T) {
	for _, size := range []int{1024, 16384, 65536} {
		arg := fmt.Sprint(size)
		if whatReadSize(arg) != size {
			t.Fatal("child size mismatch")
		}
		for split := 1; split <= 3; split++ {
			data := append(bytes.Repeat([]byte{'x'}, size-split), []byte("@(#)same\n")...)
			input := &whatSizedReader{Reader: bytes.NewReader(data), width: size}
			var out bytes.Buffer
			if whatStream(t.Context(), input, &out, whatReadSize(arg)) != 0 || out.String() != "same\n" || input.reads != 2 {
				t.Fatalf("width %d split %d", size, split)
			}
		}
	}
	for _, arg := range []string{"", "0", "1", "1025", "65537", "016384", "16KiB", "-1"} {
		if whatReadSize(arg) != 0 {
			t.Fatalf("unapproved width %q", arg)
		}
	}
}
