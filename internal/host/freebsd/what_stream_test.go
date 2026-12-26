//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
)

type whatInput struct {
	io.Reader
	fail   bool
	closed bool
}

func (f *whatInput) Close() error {
	f.closed = true
	if f.fail {
		return io.ErrClosedPipe
	}
	return nil
}

type whatShortWrite struct{}

func (whatShortWrite) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestWhatStream(t *testing.T) {
	for _, tc := range []struct {
		input  string
		fail   bool
		status int
		want   string
	}{
		{"@(#)ok", false, 0, "ok\n"}, {"none", false, 1, ""}, {"@(#)ok", true, 2, ""}, {"none", true, 2, ""},
		{"@(#)" + strings.Repeat("x", 4097), false, 2, ""},
	} {
		f := &whatInput{Reader: strings.NewReader(tc.input), fail: tc.fail}
		var out bytes.Buffer
		if status := whatStream(t.Context(), f, &out, whatBlockSize); status != tc.status || out.String() != tc.want || !f.closed {
			t.Fatalf("unexpected result status=%d bytes=%d closed=%t", status, out.Len(), f.closed)
		}
	}
	for _, w := range []io.Writer{whatShortWrite{}, whatFailedWrite{}} {
		f := &whatInput{Reader: strings.NewReader("@(#)ok")}
		if whatStream(t.Context(), f, w, whatBlockSize) != 2 || !f.closed {
			t.Fatal("output fault accepted")
		}
	}
}

type whatFailedWrite struct{}

func (whatFailedWrite) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

// One lookahead byte lets the differential compare an oversized line in
// full before withholding it. The status byte travels separately.
const whatBudget = 4096
const whatBlockSize = 1024

func whatStream(ctx context.Context, f io.ReadCloser, out io.Writer, blockSize int) int {
	return boundedWhatStream(ctx, f, out, blockSize, whatBudget+1)
}

func boundedWhatStream(ctx context.Context, f io.ReadCloser, out io.Writer, blockSize, limit int) int {
	line, found, err := scanWhatBlock(ctx, f, blockSize, limit)
	if f.Close() != nil || err != nil || ctx.Err() != nil {
		return 2
	}
	if !found {
		return 1
	}
	if n, err := out.Write(line); err != nil || n != len(line) {
		return 2
	}
	return 0
}
