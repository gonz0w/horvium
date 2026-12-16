// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"testing"

	"github.com/gonz0w/horvium/internal/storage"
)

// Model only the contested slot. Portable fixtures have no original native
// activation and cannot enter the real launch or publication path.
func reserveFixtureLaunch(o *commissionedExecutionOwner, b *propertyBackend) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.reserveLaunchLocked(b)
}

func TestExecutionOwnerGlobalPermitAndUsedRetirement(t *testing.T) {
	ctx := context.Background()
	finished, released := 0, 0
	o, err := commissionExecutionOwner(ctx, newExecutionOwnerRegistry(), func() bool { return true }, func(context.Context) (executionOwnerSource, error) {
		return executionOwnerSource{observe: func(context.Context) (storage.ExecutionDomainsObservation, error) {
			return storage.ExecutionDomainsObservation{}, nil
		}, finish: func(context.Context) error { finished++; return nil }, release: func() error { released++; return nil }}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	a, b := &propertyBackend{owner: o}, &propertyBackend{owner: o}
	a.original, b.original = a, b
	copied := &propertyBackend{owner: o, original: a}
	if err = reserveFixtureLaunch(o, copied); !errors.Is(err, storage.ErrDenied) || o.used {
		t.Fatal("copied backend reserved the original slot", err)
	}
	if err = reserveFixtureLaunch(o, a); err != nil {
		t.Fatal(err)
	}
	if err = reserveFixtureLaunch(o, b); !errors.Is(err, storage.ErrDenied) {
		t.Fatal("second backend acquired shared permit", err)
	}
	copy := &commissionedExecutionOwner{original: o, registry: o.registry, source: o.source, root: o.root}
	if copy.acquireLaunch(ctx, b) == nil {
		t.Fatal("copied owner acquired permit")
	}
	if o.FinishIdle(ctx) == nil || finished != 0 {
		t.Fatal("used owner invoked unused retirement")
	}
	o.suspendLaunch(a)
	if reserveFixtureLaunch(o, b) == nil {
		t.Fatal("uncertain owner resumed another backend")
	}
	if o.Close() == nil || released != 0 {
		t.Fatal("pending owner released original leases", released)
	}
	if o.launch != a || !o.blocked {
		t.Fatal("failed close lost the suspended original permit")
	}
}

func TestPropertyBackendBusyGlobalPermitRetainsQueuedJob(t *testing.T) {
	f := backendSetup(t)
	j, execution := backendAdmission(t, f)
	o, err := commissionExecutionOwner(context.Background(), newExecutionOwnerRegistry(), func() bool { return true }, func(context.Context) (executionOwnerSource, error) {
		return executionOwnerSource{observe: func(context.Context) (storage.ExecutionDomainsObservation, error) {
			return storage.ExecutionDomainsObservation{}, nil
		}, finish: func(context.Context) error { return nil }, release: func() error { return nil }}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	f.b.owner, f.b.original = o, f.b
	first := &propertyBackend{owner: o}
	first.original = first
	if reserveFixtureLaunch(o, first) != nil {
		t.Fatal("first backend")
	}
	_, err = execution.Run(context.Background(), j.Job().ID)
	if err == nil || backendCalls(f, "applying") != 0 || backendCalls(f, "apply") != 0 || backendState(f.durable) != storage.JobQueued {
		t.Fatal("busy gate changed durable queued work", err, f.calls)
	}
}

func TestPropertyBackendCopiedOriginalRejectedBeforeCallbacks(t *testing.T) {
	f := backendSetup(t)
	f.b.original = f.b
	copy := &propertyBackend{original: f.b, root: f.b.root, clock: f.b.clock, clearance: f.b.clearance, initial: f.b.initial}
	if _, _, err := copy.ObserveProperty(context.Background(), storage.Intent{}); err == nil || len(f.calls) != 0 {
		t.Fatal("copied backend reached original callback", err)
	}
}

func TestExecutionOwnerNoLaunchWithoutPolicyRuntime(t *testing.T) {
	ctx := context.Background()
	finished := false
	o, err := commissionExecutionOwner(ctx, newExecutionOwnerRegistry(), func() bool { return true }, func(context.Context) (executionOwnerSource, error) {
		return executionOwnerSource{observe: func(context.Context) (storage.ExecutionDomainsObservation, error) {
			return storage.ExecutionDomainsObservation{}, nil
		}, finish: func(context.Context) error { finished = true; return nil }, release: func() error { return nil }}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	b := &propertyBackend{owner: o}
	b.original = b
	if err = o.acquireLaunch(ctx, b); !errors.Is(err, storage.ErrDenied) || o.launch != nil || o.used {
		t.Fatal("empty-only owner granted or consumed a permit", err)
	}
	if err = o.FinishIdle(ctx); err != nil || !finished {
		t.Fatal("refusal consumed unused retirement", err)
	}
	if err = o.Close(); err != nil {
		t.Fatal(err)
	}
}
