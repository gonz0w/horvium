//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"io"
	"testing"
	"testing/synctest"
	"time"
)

func TestVersionCommandStdout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := lifecycleContext(context.Background(), "startup", time.Now())
		var b backingTimingSlot
		b.beginPass(ctx, "zfs", 0)
		ctx = b.versionContext(ctx, "versions")
		timing := ctx.Value(startupTimingKey{}).(*startupTiming)
		var slot commandSlot
		run := func(ctx context.Context, data bool, eofAfter time.Duration, readErr, observeErr error) error {
			return ownedCommand(ctx, &slot, time.Second, func() (commandCalls, error) {
				calls := fakeOwnedCalls(&ownerEvents{})
				calls.stdout = newVersionStdout(ctx)
				output := &capture{limit: 64}
				done := make(chan error, 1)
				calls.readers = append(calls.readers, done)
				go func() {
					stderr := sink{capture: output, stdout: calls.stdout}
					_, _ = stderr.Write([]byte("ignored"))
					stderr.finished(nil)
					stdout := sink{capture: output, keep: true, stdout: calls.stdout}
					_, _ = stdout.Write(nil)
					time.Sleep(time.Millisecond)
					if data {
						_, _ = stdout.Write([]byte("first"))
						time.Sleep(time.Millisecond)
						_, _ = stdout.Write([]byte("second"))
					}
					time.Sleep(eofAfter)
					stdout.finished(readErr)
					done <- readErr
				}()
				calls.observe = func(c context.Context) error { time.Sleep(5 * time.Millisecond); return observeErr }
				return calls, nil
			})
		}
		if err := run(ctx, true, time.Millisecond, nil, nil); err != nil {
			t.Fatal(err)
		}
		if got := timing.StdoutUS[0]; got != [6]int64{1, -4000, -2000, 0, -4000, -2000} {
			t.Fatal(got)
		}
		if err := run(ctx, true, 4*time.Millisecond, nil, nil); err != nil {
			t.Fatal(err)
		}
		want := [6]int64{2, -8000, -1000, 1, -4000, 1000}
		if got := timing.StdoutUS[0]; got != want {
			t.Fatal(got)
		}
		if err := run(ctx, false, time.Millisecond, nil, nil); err != nil {
			t.Fatal(err)
		}
		if err := run(ctx, true, time.Millisecond, io.ErrUnexpectedEOF, nil); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatal(err)
		}
		if err := run(ctx, true, time.Millisecond, nil, ErrUnavailable); !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
		child, cancel := context.WithTimeout(ctx, 4*time.Millisecond)
		defer cancel()
		if err := run(child, true, time.Millisecond, nil, nil); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
		if got := timing.StdoutUS[0]; got != want {
			t.Fatal("missing event counted", got)
		}
		if completeStdoutTiming(ctx) {
			t.Fatal("incomplete accepted")
		}
		for i, n := range []int64{24, 12, 72, 36} {
			timing.StdoutUS[i][0] = n
		}
		if !completeStdoutTiming(ctx) {
			t.Fatal("full pairs rejected")
		}
	})
}

func TestVersionCommandLateStdout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := lifecycleContext(context.Background(), "startup", time.Now())
		var system systemTimingSlot
		system.beginCollection(ctx)
		if newVersionStdout(system.versionContext(ctx, systemGEOM)).events != nil {
			t.Fatal("timed unrelated command")
		}
		ctx = system.versionContext(ctx, systemVersions)
		timing := ctx.Value(startupTimingKey{}).(*startupTiming)
		var slot commandSlot
		err := ownedCommand(ctx, &slot, time.Millisecond, func() (commandCalls, error) {
			calls := fakeOwnedCalls(&ownerEvents{})
			calls.stdout = newVersionStdout(ctx)
			dst := sink{capture: &capture{limit: 32}, keep: true, stdout: calls.stdout}
			done := make(chan error, 1)
			calls.readers = append(calls.readers, done)
			go func() {
				time.Sleep(5 * time.Millisecond)
				_, _ = dst.Write([]byte("late"))
				dst.finished(nil)
				done <- nil
			}()
			return calls, nil
		})
		if !errors.Is(err, ErrCleanupDebt) {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
		if timing.StdoutUS != [4][6]int64{} {
			t.Fatal("late output published")
		}
	})
}
