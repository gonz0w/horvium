//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
)

// Create fully written files in a fresh private directory. All three use
// identical filler and one identical, newline-terminated identification.
func syntheticScan(ctx context.Context, parent string, size, late int, read func(context.Context, string, []string, int) (readOutput, error), emit func(int, string, [3][4]int64)) (result error) {
	const text = "Horvium scan fixture\n"
	const marker = "@(#)" + text
	if ctx.Err() != nil || size < len(marker) || size > 128<<20 || late < 2 || late > size-len(marker) {
		return errKernelProbes
	}
	dir, err := os.MkdirTemp(parent, "horvium-scan-")
	if err != nil {
		return errKernelProbes
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			result = errKernelProbes
		}
	}()

	files := os.DirFS(dir)
	offsets := [3]int{0, late / 2, late}
	data := bytes.Repeat([]byte{'a'}, size)
	check := func(create bool) error {
		for i, name := range []string{"E", "M", "L"} {
			if ctx.Err() != nil {
				return errKernelProbes
			}
			offset := offsets[i]
			copy(data[offset:], marker)
			if create {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
					return errKernelProbes
				}
			}
			got, err := kernelFile(files, name, int64(size))
			if err != nil || !bytes.Equal(got, data) {
				return errKernelProbes
			}
			for j := range len(marker) {
				data[offset+j] = 'a'
			}
		}
		return nil
	}
	if err := check(true); err != nil {
		return err
	}
	for i, order := range []string{"EML", "ELM", "MEL", "MLE", "LEM", "LME"} {
		var rows [3][4]int64
		for j, name := range order {
			if ctx.Err() != nil {
				return errKernelProbes
			}
			row := &rows[j]
			c := context.WithValue(ctx, cpuKey{}, row)
			out, err := read(c, "/usr/bin/what", []string{"-qs", filepath.Join(dir, string(name))}, 4096)
			if err != nil || ctx.Err() != nil || out.consumed != len(out.data) || string(out.data) != text ||
				row[0] != 1 || row[1] <= 0 || row[2] < 0 || row[3] < 0 {
				return errKernelProbes
			}
		}
		emit(i+1, order, rows)
	}
	return check(false)
}
