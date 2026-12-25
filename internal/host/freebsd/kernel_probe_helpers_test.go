//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
)

type kernelProbeSample struct {
	round int
	probe string
	cpu   [4]int64
}

var errKernelProbes = errors.New("kernel probe diagnostic incomplete")

func collectKernelProbes(ctx context.Context, read func(context.Context, string, []string, int) (readOutput, error), emit func(kernelProbeSample)) error {
	var whatReference []byte
	collect := func(round int, probe string) error {
		if ctx.Err() != nil {
			return errKernelProbes
		}
		path, args := "/bin/freebsd-version", []string{"-k"}
		if probe == "what" {
			path, args = "/usr/bin/what", []string{"-qs", "/boot/kernel/kernel"}
		}
		var cpu [4]int64
		out, err := read(context.WithValue(ctx, cpuKey{}, &cpu), path, args, 4096)
		if err != nil || ctx.Err() != nil || out.consumed != len(out.data) || len(out.data) > 4096 || cpu[0] != 1 || cpu[1] <= 0 || cpu[2] < 0 || cpu[3] < 0 {
			return errKernelProbes
		}
		if probe == "what" {
			prefix := []byte("FreeBSD 15.1-RELEASE-p3 ")
			if !bytes.HasPrefix(out.data, prefix) || len(out.data) <= len(prefix)+1 || out.data[len(out.data)-1] != '\n' {
				return errKernelProbes
			}
			for _, b := range out.data[len(prefix) : len(out.data)-1] {
				if b < 0x20 || b > 0x7e {
					return errKernelProbes
				}
			}
			if whatReference == nil {
				whatReference = bytes.Clone(out.data)
			} else if !bytes.Equal(out.data, whatReference) {
				return errKernelProbes
			}
		} else if string(out.data) != "15.1-RELEASE-p3\n" {
			return errKernelProbes
		}
		emit(kernelProbeSample{round: round, probe: probe, cpu: cpu})
		return nil
	}
	for round := 1; round <= 4; round++ {
		order := [2]string{"what", "installed"}
		if round%2 == 0 {
			order = [2]string{"installed", "what"}
		}
		for _, probe := range order {
			if err := collect(round, probe); err != nil {
				return err
			}
		}
	}
	return nil
}
