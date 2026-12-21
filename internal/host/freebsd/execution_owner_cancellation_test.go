// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/storage"
)

type ownerWaitContext struct {
	context.Context
	checked func()
}

func (c ownerWaitContext) Err() error {
	err := c.Context.Err()
	c.checked()
	return err
}

func TestOwnerCancellationDuringObservation(t *testing.T) {
	for _, operation := range []string{"observe", "finish"} {
		t.Run(operation, func(t *testing.T) {
			live, stop := context.WithTimeout(context.Background(), 5*time.Second)
			defer stop()
			waiting, cancel := context.WithCancel(live)
			defer cancel()
			entered, checked := make(chan struct{}), make(chan struct{})
			contender := ownerWaitContext{waiting, sync.OnceFunc(func() { close(checked) })}
			registry := newExecutionOwnerRegistry()
			root := func() bool { return true }
			factories, reads, finishes, releases := 0, 0, 0, 0
			factory := func(context.Context) (executionOwnerSource, error) {
				factories++
				return executionOwnerSource{
					observe: func(c context.Context) (storage.ExecutionDomainsObservation, error) {
						reads++
						if reads == 1 {
							// Cancel after the contender samples a live context and before
							// this observation releases the commissioned owner's mutex.
							close(entered)
							select {
							case <-checked:
								cancel()
							case <-c.Done():
								return storage.ExecutionDomainsObservation{}, c.Err()
							}
						}
						return storage.ExecutionDomainsObservation{}, nil
					},
					finish:  func(context.Context) error { finishes++; return nil },
					release: func() error { releases++; return nil },
				}, nil
			}
			owner, err := commissionExecutionOwner(live, registry, root, factory)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				select {
				case <-entered:
				case <-live.Done():
					done <- live.Err()
					return
				}
				if operation == "finish" {
					done <- owner.FinishIdle(contender)
					return
				}
				got, e := owner.Observe(contender)
				if got != (storage.ExecutionDomainsObservation{}) {
					t.Error("cancelled observation returned metadata")
				}
				done <- e
			}()
			_, err = owner.Observe(live)
			select {
			case e := <-done:
				if !errors.Is(e, context.Canceled) {
					t.Fatal("contender", e)
				}
			case <-live.Done():
				t.Fatal("contender did not return")
			}
			if err != nil || reads != 1 || finishes != 0 || releases != 0 {
				t.Fatalf("cancelled caller affected original operation: err=%v reads=%d finishes=%d releases=%d", err, reads, finishes, releases)
			}
			if _, err = owner.Observe(live); err != nil {
				t.Fatal("original observation retired", err)
			}
			if owner.FinishIdle(live) != nil || owner.FinishIdle(live) == nil || owner.Close() != nil || owner.Close() != nil {
				t.Fatal("original lifecycle after cancellation")
			}
			if other, e := commissionExecutionOwner(live, registry, root, factory); other != nil || !errors.Is(e, storage.ErrDenied) {
				t.Fatal("registration reused", e)
			}
			if factories != 1 || reads != 2 || finishes != 1 || releases != 1 {
				t.Fatal("unexpected callback counts", factories, reads, finishes, releases)
			}
		})
	}
}
