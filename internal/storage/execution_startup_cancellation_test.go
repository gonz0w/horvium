// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// Signal only after sampling the caller's real cancellation state. The
// observation holding the mutex cancels the contender before returning.
type startupWaitContext struct {
	context.Context
	checked func()
}

func (c startupWaitContext) Err() error {
	err := c.Context.Err()
	c.checked()
	return err
}

func TestStartupCancellationDuringObservation(t *testing.T) {
	for _, operation := range []string{"review-observe", "activate", "active-observe", "finish"} {
		t.Run(operation, func(t *testing.T) {
			live, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			waiting, cancel := context.WithCancel(live)
			defer cancel()
			entered, checked := make(chan struct{}), make(chan struct{})
			contender := startupWaitContext{waiting, sync.OnceFunc(func() { close(checked) })}
			reads, transfers, finishes, releases := 0, 0, 0, 0
			want := ExecutionDomainsObservation{census: "original"}
			read := func(ctx context.Context) (ExecutionDomainsObservation, error) {
				reads++
				if reads == 1 {
					close(entered)
					select {
					case <-checked:
						cancel()
					case <-ctx.Done():
						return ExecutionDomainsObservation{}, ctx.Err()
					}
				}
				return want, nil
			}
			a := restartActivationFixture(read, func() error { releases++; return nil })
			a.finish = func(context.Context) error { finishes++; return nil }
			r := startupReviewFixture(read, func() error { t.Error("review released transferred leases"); return nil })
			r.activate = func(context.Context) (*ExecutionRestartActivation, error) { transfers++; return a, nil }
			transfer := func() {
				t.Helper()
				if got, err := r.Activate(live); err != nil || got != a {
					t.Fatal("live transfer", err)
				}
			}
			active := operation == "active-observe" || operation == "finish"
			observe := r.Observe
			if active {
				transfer()
				observe = a.Observe
			}
			before := transfers

			// Start the competing call inside the original observation's lifetime.
			// No sleeps or assumptions about how long the mutex waiter takes to run.
			done := make(chan error, 1)
			go func() {
				select {
				case <-entered:
				case <-live.Done():
					done <- live.Err()
					return
				}
				var err error
				switch operation {
				case "activate":
					var got *ExecutionRestartActivation
					got, err = r.Activate(contender)
					if got != nil {
						t.Error("cancelled transfer returned an activation")
					}
				case "finish":
					err = a.FinishIdle(contender)
				default:
					var got ExecutionDomainsObservation
					got, err = observe(contender)
					if got != (ExecutionDomainsObservation{}) {
						t.Error("cancelled observation returned metadata")
					}
				}
				done <- err
			}()
			got, err := observe(live)
			select {
			case e := <-done:
				if !errors.Is(e, context.Canceled) {
					t.Fatal("contender", e)
				}
			case <-live.Done():
				t.Fatal("contender did not return")
			}
			if err != nil || got != want || reads != 1 || transfers != before || finishes != 0 || releases != 0 {
				t.Fatalf("cancelled caller affected original operation: err=%v reads=%d transfers=%d finishes=%d releases=%d", err, reads, transfers, finishes, releases)
			}
			if got, err = observe(live); err != nil || got != want {
				t.Fatal("original observation retired", err)
			}
			if !active {
				transfer()
			}
			if !errors.Is(r.Close(), ErrDenied) || a.FinishIdle(live) != nil || a.FinishIdle(live) == nil || a.Close() != nil || a.Close() != nil {
				t.Fatal("original lifecycle after cancellation")
			}
			if reads != 2 || transfers != 1 || finishes != 1 || releases != 1 {
				t.Fatal("unexpected callback counts", reads, transfers, finishes, releases)
			}
		})
	}
}
