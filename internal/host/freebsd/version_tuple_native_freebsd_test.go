//go:build freebsd && horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// Keep expected failures inside fixed shell assertions. The guard itself
// must still exit successfully and prove drain, including on a wrong path.
func tupleNegativeControls(ctx context.Context) error {
	const pipeline = "(printf 'valid\\n'; exit 7) | sed -n 'p'; "
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"-c", pipeline + "[ \"$?\" = 0 ] || exit 2"}, "valid\n"},
		{[]string{"-o", "pipefail", "-c", pipeline + "[ \"$?\" = 7 ] || exit 2"}, "valid\n"},
		{[]string{"-o", "pipefail", "-c", "\"$@\" | sed -n 'p'; [ \"$?\" = 3 ] || exit 2", "tuple-path", whatBinary, "-test.run=^TestWhatScannerChild$", "--", "tuple", "65536", "/boot/other/kernel"}, ""},
	} {
		out, err := executeNative(ctx, "/bin/sh", tc.args, whatBudget)
		if err != nil || !tupleMatches(out, tc.want) {
			return errVersionComponents
		}
	}
	return ctx.Err()
}

func tupleIdentity() (kernelImage, error) {
	root := os.DirFS("/")
	for _, path := range []string{whatBinary, whatInstalled, "/usr/bin/what"} {
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0022 != 0 || info.Sys().(*syscall.Stat_t).Uid != 0 {
			return kernelImage{}, errVersionComponents
		}
	}
	binary, err := kernelFile(root, whatBinary[1:], 64<<20)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(binary)) != os.Getenv("HORVIUM_TEST_BINARY_SHA256") {
		return kernelImage{}, errVersionComponents
	}
	image, err := inspectKernelImage(root)
	if err != nil || image.size != 29370112 || image.offset != 20624128 ||
		fmt.Sprintf("%x", image.what) != "378505e2de3a1583f73b67b6764486d92c39e04892d7a1aba7d905fd7c12e8e7" ||
		fmt.Sprintf("%x", image.image) != "cd5788e11ceb1c36a7150a3d5300b39c24db6e32f4e05167602fb391f537c2de" {
		return kernelImage{}, errVersionComponents
	}
	return image, nil
}

func TestNativeVersionTuple(t *testing.T) {
	if os.Getenv("HORVIUM_VERSION_TUPLE_VM") == "" {
		t.Skip("requires disposable FreeBSD tuple fixture")
	}
	if os.Getenv("HORVIUM_NATIVE_VM") != "1" || os.Getenv("HORVIUM_VERSION_TUPLE_VM") != "1" || os.Geteuid() != 0 || runtime.GOARCH != "amd64" || runtime.NumCPU() != 1 {
		t.Fatal("requires opted-in single CPU FreeBSD amd64 fixture")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	before, err := tupleIdentity()
	if err != nil {
		t.Fatal("initial tuple identity failed")
	}
	fmt.Printf("WHAT_SHA256 %x\nIMAGE_SHA256 %x\nSCRIPT_SHA256 %s\nCANDIDATE_SHA256 %s\n", before.what, before.image, tupleScriptSHA, tupleCandidateSHA)
	fmt.Print("LOADERS")
	for _, digest := range before.loader {
		if digest == [32]byte{} {
			fmt.Print(" absent")
		} else {
			fmt.Printf(" %x", digest)
		}
	}
	fmt.Println()
	err = withTupleScripts(ctx, "/root/work/.tools", tupleInstalled, func(control, candidate string) error {
		if err := tupleNegativeControls(ctx); err != nil {
			return err
		}
		fmt.Println("NEGATIVE masked=true strict=true path=true")
		return collectVersionTuples(ctx, control, candidate, executeNative, func(round int, arm byte, row [4]int64) {
			if round == 1 && arm == 'A' {
				fmt.Println("TRIPLET ABC exact=true")
			}
			fmt.Printf("TUPLE round=%d arm=%c us=%d,%d,%d\n", round, arm, row[1], row[2], row[3])
		})
	})
	if err != nil {
		t.Fatal("version tuple comparison or private script cleanup failed")
	}
	after, err := tupleIdentity()
	if err != nil || before != after || ctx.Err() != nil {
		t.Fatal("tuple identity drift or deadline")
	}
	fmt.Println("TUPLE_END reverified=true removed=true")
}
