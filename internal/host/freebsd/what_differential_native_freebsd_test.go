//go:build freebsd && horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	whatBinary  = "/root/work/.tools/what-differential-native.test"
	whatScratch = "/root/work/.tools/what-differential"
	whatFixture = whatScratch + "/input"
)

// The guarded child has a clean environment. Accept only the private
// reexecution and two fixed input choices, never a supplied pathname.
func TestWhatScannerChild(t *testing.T) {
	if flag.NArg() == 0 {
		t.Skip("private differential child")
	}
	if os.Args[0] != whatBinary || os.Geteuid() != 0 || runtime.GOARCH != "amd64" || runtime.NumCPU() != 1 {
		os.Exit(2)
	}
	tuple := tupleArgs(flag.Args())
	if flag.Arg(0) == "tuple" && !tuple {
		os.Exit(3)
	}
	if !tuple && flag.NArg() > 2 {
		os.Exit(2)
	}
	path := whatFixture
	blockSize := whatBlockSize
	switch flag.Arg(0) {
	case "installed", "tuple":
		path = whatInstalled
	case "single":
		blockSize = 1
	case "fixture":
	default:
		os.Exit(2)
	}
	if flag.NArg() == 2 {
		blockSize = whatReadSize(flag.Arg(1))
		if blockSize == 0 || flag.Arg(0) == "single" {
			os.Exit(2)
		}
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		os.Exit(1)
	}
	if err != nil {
		os.Exit(2)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() < 0 || info.Size() > 128<<20 {
		f.Close()
		os.Exit(2)
	}
	if tuple {
		os.Exit(tupleStream(t.Context(), f, os.Stdout))
	}
	os.Exit(whatStream(t.Context(), f, os.Stdout, blockSize))
}

type whatCase struct{ name, input, line string }

func whatCases() []whatCase {
	cases := []whatCase{
		{"empty", "", ""}, {"absent", "\x00\xffnothing", ""}, {"partial", "@(#", ""},
		{"overlap", "@@(#)A", "A\n"}, {"restart", "@(#@(#)B", "B\n"},
	}
	for i := 1; i <= 3; i++ {
		cases = append(cases, whatCase{fmt.Sprintf("split%d", i), strings.Repeat("x", whatBlockSize-i) + "@(#)B\x00tail", "B\n"})
	}
	cases = append(cases,
		whatCase{"eof", "@(#)", "\n"},
		whatCase{"single", "@\x00@(#)B\x00tail", "B\n"},
		whatCase{"binary", "@\x00@(#)\xff\tAB\r\n", "\xff\tAB\r\n"},
		whatCase{"embedded", "@(#)A@(#)B", "A@(#)B\n"},
		whatCase{"first", "@(#)other\x00@(#)FreeBSD 15.1-RELEASE-p3 test\n", "other\n"})
	for i, name := range []string{"nul", "quote", "greater", "slash", "lf"} {
		for j, side := range []string{"before", "after"} {
			prefix := strings.Repeat("x", whatBlockSize-5+j)
			cases = append(cases, whatCase{name + "-" + side, prefix + "@(#)" + "\x00\">\\\n"[i:i+1] + "tail", "\n"})
		}
	}
	for i, name := range []string{"below", "exact", "above"} {
		payload := strings.Repeat("y", whatBudget-2+i)
		cases = append(cases, whatCase{name, "@(#)" + payload, payload + "\n"})
	}
	return append(cases, whatCase{"initial", "......@(#)old", "old\n"},
		whatCase{"missing", "", ""}, whatCase{"replaced", "......@(#)new", "new\n"},
		whatCase{"earlier", "@(#)a\x00@(#)new", "a\n"}, whatCase{"installed", "", ""})
}

// timeout(1) exit 1 cannot prove drain. Keep both commands under the
// original guard and carry their status as a final byte instead. Only
// literal arguments reach "$@". Any stderr counts against consumed.
func whatObserve(t *testing.T, ctx context.Context, name, side string, command ...string) []byte {
	t.Helper()
	args := append([]string{"-c", `"$@"; case $? in 0) printf 0;; 1) printf 1;; *) exit 2;; esac`, "what-status"}, command...)
	out, err := executeNative(ctx, "/bin/sh", args, whatBudget+2)
	if err != nil || out.consumed != len(out.data) || len(out.data) == 0 {
		t.Fatalf("%s %s guard, stream or status failure", name, side)
	}
	return out.data
}

func compareWhat(t *testing.T, ctx context.Context, c whatCase) []byte {
	t.Helper()
	path, mode := whatFixture, "fixture"
	if c.name == "installed" {
		path, mode = whatInstalled, "installed"
	} else if c.name != "missing" {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			t.Fatal("exclusive fixture creation failed")
		}
		defer func() {
			if os.Remove(path) != nil {
				t.Error("fixture removal failed")
			}
		}()
		n, err := f.WriteString(c.input)
		if f.Close() != nil || err != nil || n != len(c.input) {
			t.Fatal("fixture write failed")
		}
	}
	ref := whatObserve(t, ctx, c.name, "reference", "/usr/bin/what", "-qs", path)
	result := "match"
	if mode == "installed" {
		if !bytes.HasPrefix(ref, []byte("FreeBSD 15.1-RELEASE-p3 ")) || !bytes.HasSuffix(ref, []byte("\n0")) || len(ref) > whatBudget+1 {
			t.Fatal("unexpected installed identification")
		}
	} else {
		expected := c.line + "0"
		if c.line == "" {
			expected = "1"
			result = "miss"
		}
		if string(ref) != expected {
			t.Fatalf("%s unexpected reference bytes or status", c.name)
		}
	}
	if c.name == "single" {
		mode = "single"
	}
	got := whatObserve(t, ctx, c.name, "candidate", whatBinary, "-test.run=^TestWhatScannerChild$", "--", mode)
	if !bytes.Equal(ref, got) {
		t.Fatalf("%s candidate bytes or status differ", c.name)
	}
	if len(got)-1 > whatBudget {
		result = "withheld"
	}
	fmt.Println("WHAT_CASE", c.name, result)
	return ref
}

func TestNativeWhatDifferential(t *testing.T) {
	if os.Getenv("HORVIUM_WHAT_DIFFERENTIAL_VM") == "" {
		t.Skip("requires disposable FreeBSD differential fixture")
	}
	if os.Getenv("HORVIUM_NATIVE_VM") != "1" || os.Getenv("HORVIUM_WHAT_DIFFERENTIAL_VM") != "1" || os.Geteuid() != 0 || runtime.GOARCH != "amd64" || runtime.NumCPU() != 1 {
		t.Fatal("requires opted-in single CPU FreeBSD amd64 fixture")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	root := os.DirFS("/")
	before, err := inspectKernelImage(root)
	if err != nil || before.size != 29370112 || before.offset != 20624128 ||
		fmt.Sprintf("%x", before.what) != "378505e2de3a1583f73b67b6764486d92c39e04892d7a1aba7d905fd7c12e8e7" ||
		fmt.Sprintf("%x", before.image) != "cd5788e11ceb1c36a7150a3d5300b39c24db6e32f4e05167602fb391f537c2de" {
		t.Fatal("utility or kernel pin mismatch")
	}
	fmt.Printf("WHAT_SHA256 %x\nIMAGE_SHA256 %x\n", before.what, before.image)
	func() {
		if os.Mkdir(whatScratch, 0700) != nil {
			t.Fatal("private scratch unavailable")
		}
		defer func() {
			if os.Remove(whatScratch) != nil {
				t.Fatal("scratch removal failed")
			}
		}()
		var installed []byte
		for _, c := range whatCases() {
			ref := compareWhat(t, ctx, c)
			if c.name == "installed" {
				installed = ref
			}
			if t.Failed() {
				t.FailNow()
			}
		}
		image, err := kernelFile(root, "boot/kernel/kernel", int64(before.size))
		if err != nil || sha256.Sum256(image) != before.image {
			t.Fatal("kernel copy source drift")
		}
		fmt.Printf("WHAT_CONTROL bytes=%d offsets=0,%d block_bytes=1024,16384,65536\n", before.size, before.offset)
		read := func(ctx context.Context, size int, realImage bool) ([]byte, error) {
			path, mode := whatFixture, "fixture"
			if realImage {
				path, mode = whatInstalled, "installed"
			}
			if size != 0 {
				return whatObserve(t, ctx, mode, "candidate", whatBinary, "-test.run=^TestWhatScannerChild$", "--", mode, fmt.Sprint(size)), nil
			}
			return whatObserve(t, ctx, mode, "reference", "/usr/bin/what", "-qs", path), nil
		}
		err = collectWhatCosts(ctx, whatScratch, image, installed, read, func(round int, order string, rows [8][4]int64) {
			fmt.Printf("WHAT_COST round=%d order=%s us=", round, order)
			for j, row := range rows {
				if j > 0 {
					fmt.Print(" ")
				}
				fmt.Printf("%d,%d,%d", row[1], row[2], row[3])
			}
			fmt.Println()
		})
		if err != nil {
			t.Fatal("search cost comparison failed")
		}
	}()
	after, err := inspectKernelImage(root)
	if err != nil || before != after || ctx.Err() != nil {
		t.Fatal("pin drift or deadline")
	}
	fmt.Println("WHAT_END reverified=true removed=true")
}
