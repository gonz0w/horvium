// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"encoding/hex"

	"github.com/gonz0w/horvium/internal/storage"
)

// Backend callbacks never hold the coordinator mutex while waiting on a busy
// backend. The owner serializes only original transitions, not native process
// lifetime; launch retains that single permit across applying, wait and outcome.
// Nested storage order is activation, pair, journal lease, ledger lease.
func (o *commissionedExecutionOwner) acquireLaunch(ctx context.Context, b *propertyBackend) error {
	if ctx == nil || b == nil || !o.originalOwner() {
		return storage.ErrDenied
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	if e := o.liveLocked(); e != nil {
		return e
	}
	if o.launch != nil || b.owner != o || b.original != b || o.source.runtime == nil {
		return storage.ErrDenied
	}
	if e := o.source.runtime.CheckPropertyRuntime(ctx); e != nil {
		o.blocked = true
		return e
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	return o.reserveLaunchLocked(b)
}

// The original owner holds mu. Reserving a slot alone never authorizes a
// native effect. beginNative requires the same activation and durable job.
func (o *commissionedExecutionOwner) reserveLaunchLocked(b *propertyBackend) error {
	if e := o.liveLocked(); e != nil {
		return e
	}
	if o.launch != nil || b == nil || b.original != b || b.owner != o {
		return storage.ErrDenied
	}
	o.used = true
	o.launch = b
	return nil
}

func (o *commissionedExecutionOwner) checkLaunch(ctx context.Context, b *propertyBackend, selected string) error {
	if ctx == nil || b == nil || !o.originalOwner() {
		return storage.ErrDenied
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	if e := o.liveLocked(); e != nil {
		return e
	}
	if b.original != b || b.owner != o || o.source.runtime == nil || b.permit && o.launch != b {
		return storage.ErrDenied
	}
	var e error
	if selected == "" {
		if !b.permit || o.launch != b {
			return storage.ErrDenied
		}
		e = o.source.runtime.CheckPropertyRuntime(ctx)
	} else {
		if selected != b.guid {
			return storage.ErrDenied
		}
		e = o.source.runtime.CheckPropertyRuntimeBinding(ctx, selected)
	}
	if e != nil {
		o.blocked = true
		return e
	}
	return nil
}

func (o *commissionedExecutionOwner) suspendLaunch(b *propertyBackend) {
	if !o.originalOwner() {
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	// Lost admission acknowledgement also suspends an idle shared owner.
	if o.launch == nil || o.launch == b {
		o.blocked = true
	}
}

func (o *commissionedExecutionOwner) beginNative(ctx context.Context, b *propertyBackend) error {
	if ctx == nil || b == nil || !o.originalOwner() {
		return storage.ErrDenied
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	if e := o.liveLocked(); e != nil {
		return e
	}
	if o.launch != b || !b.permit || o.source.runtime == nil {
		return storage.ErrDenied
	}
	e := o.source.runtime.BeginRuntimePropertyNative(ctx, b.current, hex.EncodeToString(b.supervisor[:]))
	if e != nil {
		o.blocked = true
	}
	return e
}

func (o *commissionedExecutionOwner) completeNative(ctx context.Context, b *propertyBackend) error {
	if ctx == nil || b == nil || !o.originalOwner() {
		return storage.ErrDenied
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	if e := o.liveLocked(); e != nil {
		return e
	}
	if o.launch != b || !b.permit || !b.quiet || b.completion == nil || b.completion.original != b.completion || b.completion.token != b.supervisor || b.controlErr != nil || !b.matched || b.digest == "" || o.source.runtime == nil {
		return storage.ErrDenied
	}
	if e := o.source.runtime.CompleteRuntimePropertyNative(ctx, b.current, hex.EncodeToString(b.supervisor[:])); e != nil {
		o.blocked = true
		return e
	}
	o.launch = nil
	return nil
}

func (o *commissionedExecutionOwner) publishRuntimeJob(ctx context.Context, claim *storage.PropertyStateClaim, next storage.PropertyJob) (storage.PropertyJob, bool, error) {
	if ctx == nil || !o.originalOwner() {
		return storage.PropertyJob{}, false, storage.ErrDenied
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return storage.PropertyJob{}, false, e
	}
	if e := o.liveLocked(); e != nil {
		return storage.PropertyJob{}, false, e
	}
	if o.source.runtime == nil {
		return storage.PropertyJob{}, false, storage.ErrDenied
	}
	o.used = true
	ack, duplicate, e := o.source.runtime.PublishRuntimePropertyJob(ctx, claim, next)
	if e != nil {
		o.blocked = true
	}
	return ack, duplicate, e
}
