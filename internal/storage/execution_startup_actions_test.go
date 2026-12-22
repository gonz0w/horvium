// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// Model only the authority visible to the caller. Never inspect the review's
// or activation's private state to decide which operation should succeed.
func FuzzExecutionStartupActions(f *testing.F) {
	const (
		readReview byte = iota
		activate
		readActive
		finish
		closeReview
		closeActive
		operations
	)
	// The high two bits select the outcome. Close has no context.
	const (
		early byte = 1 << 6
		late  byte = 2 << 6
		fail  byte = 3 << 6
	)
	f.Add([]byte{})
	f.Add([]byte{readActive, finish, closeActive, closeReview})
	f.Add([]byte{activate, closeReview, readActive, closeActive})
	f.Add([]byte{early + readReview, early + activate, activate, early + readActive, early + finish})
	for _, fault := range []byte{late, fail} {
		f.Add([]byte{fault + readReview})
		f.Add([]byte{fault + activate})
		f.Add([]byte{activate, fault + readActive})
		f.Add([]byte{activate, fault + finish})
	}

	f.Fuzz(func(t *testing.T, actions []byte) {
		if len(actions) > 64 {
			return
		}
		var calls, want [operations]int
		var outcome byte
		var cancel context.CancelFunc
		produce := func(op byte) error {
			calls[op]++
			switch outcome {
			case late:
				cancel() // Producer still returns a nominal success.
			case fail:
				return ErrDrift
			}
			return nil
		}
		read := func(op byte) func(context.Context) (ExecutionDomainsObservation, error) {
			return func(context.Context) (ExecutionDomainsObservation, error) {
				return ExecutionDomainsObservation{census: "original"}, produce(op)
			}
		}
		r := startupReviewFixture(read(readReview), func() error { calls[closeReview]++; return nil })
		candidate := restartActivationFixture(read(readActive), func() error { calls[closeActive]++; return nil })
		candidate.finish = func(context.Context) error { return produce(finish) }
		r.activate = func(context.Context) (*ExecutionRestartActivation, error) {
			return candidate, produce(activate)
		}

		// Probe with fresh contexts even when a generated prefix ends on a fault.
		// This also exercises a stale review after transfer and repeated release.
		probes := []byte{readReview, activate, readReview, activate, closeReview,
			readActive, finish, readActive, finish, closeActive, closeReview, closeActive}
		var issued *ExecutionRestartActivation
		reviewLive, activeLive := true, false
		for step, action := range slices.Concat(actions, probes) {
			op := (action & 0x3f) % operations
			outcome = action & 0xc0
			ctx, stop := context.WithCancel(context.Background())
			cancel = stop
			if outcome == early {
				cancel()
			}

			live := reviewLive
			if op == readActive || op == finish {
				live = activeLive
			}
			entered := op < closeReview && live && outcome != early
			success := entered && outcome == 0
			if entered {
				want[op]++
			}
			var err error
			switch op {
			case readReview, readActive:
				var got, expected ExecutionDomainsObservation
				if op == readReview {
					got, err = r.Observe(ctx)
					if entered && !success {
						reviewLive = false
					}
				} else {
					got, err = issued.Observe(ctx)
					if entered && !success {
						activeLive = false
					}
				}
				if success {
					expected.census = "original"
				}
				if got != expected {
					t.Fatalf("step %d: wrong observation or metadata leaked on denial", step)
				}
			case activate:
				var got *ExecutionRestartActivation
				got, err = r.Activate(ctx)
				if entered {
					reviewLive = false
					if success {
						issued, activeLive = candidate, true
					} else {
						want[closeActive]++ // Dispose of the unissued partial result.
					}
				}
				if (success && got != candidate) || (!success && got != nil) {
					t.Fatalf("step %d: wrong activation", step)
				}
			case finish:
				err = issued.FinishIdle(ctx)
				if entered {
					activeLive = false
				}
			case closeReview:
				err = r.Close()
				success = issued == nil
				if success {
					reviewLive = false
					want[closeReview] = 1
				}
			case closeActive:
				err = issued.Close()
				success = issued != nil
				if success {
					activeLive = false
					want[closeActive] = 1
				}
			}
			stop()
			if (err == nil) != success || calls != want {
				t.Fatalf("step %d action %d: err=%v success wanted=%t calls=%v want=%v", step, action, err, success, calls, want)
			}
			if live && op < closeReview && !success {
				cause := context.Canceled
				if outcome == fail {
					cause = ErrDrift
				}
				if !errors.Is(err, cause) {
					t.Fatalf("step %d: lost %v in %v", step, cause, err)
				}
			}
		}
	})
}
