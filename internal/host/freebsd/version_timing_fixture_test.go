//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestVersionCommandPhases(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := lifecycleContext(context.Background(), "startup", time.Now())
		timing := ctx.Value(startupTimingKey{}).(*startupTiming)
		var slot commandSlot
		run := func(c context.Context, d time.Duration) {
			t.Helper()
			err := ownedCommand(c, &slot, time.Second, func() (commandCalls, error) {
				time.Sleep(d)
				calls := fakeOwnedCalls(&ownerEvents{})
				calls.observe = func(context.Context) error { time.Sleep(2 * d); return nil }
				calls.wait = func() error { time.Sleep(3 * d); return nil }
				calls.proof = func(error, time.Time) error { time.Sleep(d); return nil }
				return calls, nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		var other systemTimingSlot
		run(other.versionContext(ctx, systemVersions), time.Millisecond)
		var b backingTimingSlot
		var s systemTimingSlot
		b.beginPass(ctx, "zfs", 0)
		s.beginCollection(ctx)
		run(s.versionContext(ctx, systemGEOM), time.Millisecond)
		run(b.versionContext(ctx, "zfs-id"), time.Millisecond)
		for i := 0; i < 2; i++ {
			if i == 1 {
				timing.Backing = make([][]int64, 13)
				timing.Collections = make([][4]int64, 7)
			}
			for j, c := range []context.Context{b.versionContext(ctx, "versions"), s.versionContext(ctx, systemVersions)} {
				run(c, time.Millisecond)
				run(c, 2*time.Millisecond)
				if got := timing.VersionUS[2*i+j]; got != [7]int64{2, 3000, 6000, 12000, 2000, 4000, 8000} {
					t.Fatal(i, j, got)
				}
			}
		}
		if completeVersionTiming(ctx) {
			t.Fatal("accepted missing commands")
		}
		for i, n := range []int64{24, 12, 72, 36} {
			timing.VersionUS[i][0] = n
		}
		if !completeVersionTiming(ctx) {
			t.Fatal("complete counts rejected")
		}
	})
}

func TestVersionCommandFailurePrefix(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := lifecycleContext(context.Background(), "startup", time.Now())
		var b backingTimingSlot
		b.beginPass(ctx, "zfs", 0)
		ctx = b.versionContext(ctx, "versions")
		timing := ctx.Value(startupTimingKey{}).(*startupTiming)
		var slot commandSlot
		if err := ownedCommand(ctx, &slot, time.Second, func() (commandCalls, error) { return commandCalls{}, ErrUnavailable }); !errors.Is(err, ErrUnavailable) {
			t.Fatal(err)
		}
		child, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
		defer cancel()
		calls := fakeOwnedCalls(&ownerEvents{})
		calls.observe = func(c context.Context) error { <-c.Done(); return c.Err() }
		calls.wait = func() error { time.Sleep(time.Millisecond); return nil }
		if err := ownedCommand(child, &slot, time.Second, func() (commandCalls, error) { return calls, nil }); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
		want := [7]int64{1, 0, 10000, 1000, 0, 10000, 1000}
		if timing.VersionUS[0] != want {
			t.Fatal(timing.VersionUS)
		}
		calls = fakeOwnedCalls(&ownerEvents{})
		calls.wait = func() error { time.Sleep(time.Second); return nil }
		if err := ownedCommand(ctx, &slot, time.Millisecond, func() (commandCalls, error) { return calls, nil }); !errors.Is(err, ErrCleanupDebt) {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Second)
		if timing.VersionUS[0] != want {
			t.Fatal("late result altered prefix")
		}
	})
}

func TestVersionCommandOriginalReaders(t *testing.T) {
	ctx := lifecycleContext(context.Background(), "startup", time.Now())
	var slot commandSlot
	run := func(c context.Context) {
		t.Helper()
		if err := ownedCommand(c, &slot, time.Second, func() (commandCalls, error) {
			return fakeOwnedCalls(&ownerEvents{}), nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	backing, _ := persistentFixture("zfs")
	original := backing.read
	backing.read = func(c context.Context, p, name string, limit int) (readOutput, error) {
		run(c)
		return original(c, p, name, limit)
	}
	rows := systemCaptures()
	system := useSource(func(c context.Context, p systemProbe, name string, limit int) (readOutput, error) {
		run(c)
		return testOutput(rows[p]), nil
	})
	for range 24 {
		for range 2 {
			if _, err := backing.collect(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := system.Collect(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if !completeVersionTiming(ctx) {
		t.Fatal(ctx.Value(startupTimingKey{}).(*startupTiming).VersionUS)
	}
}
