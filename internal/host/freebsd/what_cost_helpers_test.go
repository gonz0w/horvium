//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
)

// reference includes the wrapper's trailing success byte. Only the line
// goes into the copy. Keep control preparation and checks outside timing.
func collectWhatCosts(ctx context.Context, dir string, image, reference []byte,
	read func(ctx context.Context, size int, installed bool) ([]byte, error),
	emit func(int, string, [8][4]int64)) (result error) {
	if ctx.Err() != nil || !bytes.HasSuffix(reference, []byte("\n0")) || len(reference) > whatBudget+1 ||
		len(image) < len(reference)+3 || len(image) > 128<<20 {
		return errKernelProbes
	}
	control := bytes.Clone(image)
	copy(control, "@(#)")
	copy(control[4:], reference[:len(reference)-1])
	path := filepath.Join(dir, "input")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errKernelProbes
	}
	defer func() {
		if os.Remove(path) != nil {
			result = errKernelProbes
		}
	}()
	n, err := f.Write(control)
	if f.Close() != nil || err != nil || n != len(control) {
		return errKernelProbes
	}
	verified := func() bool {
		data, err := kernelFile(os.DirFS(dir), "input", int64(len(control)))
		return err == nil && bytes.Equal(data, control) && ctx.Err() == nil
	}
	if !verified() {
		return errKernelProbes
	}

	// A-D use the early copy, E-H the installed image. Zero selects what.
	// Each search/input occurs once per position and follows each other
	// search/input exactly once within the eight rounds.
	sizes := [...]int{0, 1024, 16384, 65536}
	for i, order := range []string{"ABHCGDFE", "BCADHEGF", "CDBEAFHG", "DECFBGAH", "EFDGCHBA", "FGEHDACB", "GHFAEBDC", "HAGBFCED"} {
		var rows [8][4]int64
		for j, id := range order {
			if ctx.Err() != nil {
				return errKernelProbes
			}
			row := &rows[j]
			data, err := read(context.WithValue(ctx, cpuKey{}, row), sizes[(id-'A')%4], id >= 'E')
			if err != nil || ctx.Err() != nil || !bytes.Equal(data, reference) || row[0] != 1 || row[1] <= 0 || row[2] < 0 || row[3] < 0 {
				return errKernelProbes
			}
		}
		emit(i+1, order, rows)
	}
	if !verified() {
		return errKernelProbes
	}
	return nil
}

// Only these exact sizes are accepted by the private timing child.
func whatReadSize(arg string) int {
	switch arg {
	case "1024":
		return 1024
	case "16384":
		return 16384
	case "65536":
		return 65536
	default:
		return 0
	}
}
