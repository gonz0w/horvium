//go:build freebsd && horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestNativeVersionComponents(t *testing.T) {
	if os.Getenv("HORVIUM_VERSION_COMPONENTS_VM") == "" {
		t.Skip("requires disposable FreeBSD version component fixture")
	}
	if os.Getenv("HORVIUM_NATIVE_VM") != "1" || os.Getenv("HORVIUM_VERSION_COMPONENTS_VM") != "1" || os.Geteuid() != 0 || runtime.GOARCH != "amd64" || runtime.NumCPU() != 1 {
		t.Fatal("requires opted-in one-CPU disposable FreeBSD amd64 fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	err := collectVersionComponents(ctx, func(c context.Context, flags string) (readOutput, error) {
		return executeNative(c, "/bin/freebsd-version", []string{flags}, 4096)
	}, func(sample versionComponentSample) {
		fmt.Printf("VERSION_COMPONENT round=%d flags=%s elapsed_us=%d user_us=%d system_us=%d\n", sample.round, sample.flags, sample.cpu[1], sample.cpu[2], sample.cpu[3])
	})
	if err != nil {
		t.Fatal(err)
	}
	// Verify the loader selection and first identification marker outside
	// the command intervals. The full hash pass warms the image.
	root := os.DirFS("/")
	before, err := inspectKernelImage(root)
	if err != nil || ctx.Err() != nil {
		t.Fatal(errVersionComponents)
	}
	fmt.Printf("KERNEL_IMAGE bytes=%d marker_offset=%d sha256=%x what_sha256=%x\n", before.size, before.offset, before.image, before.what)
	if err := collectKernelProbes(ctx, executeNative, func(sample kernelProbeSample) {
		fmt.Printf("KERNEL_PROBE round=%d probe=%s elapsed_us=%d user_us=%d system_us=%d\n", sample.round, sample.probe, sample.cpu[1], sample.cpu[2], sample.cpu[3])
	}); err != nil {
		t.Fatal(err)
	}
	after, err := inspectKernelImage(root)
	if err != nil || after != before || ctx.Err() != nil {
		t.Fatal(errVersionComponents)
	}
	fmt.Println("KERNEL_IMAGE reverified=true")
}
