// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"context"
	"os"
)

// Only the original activation installs these native closures. No decoder,
// reopened lease, receipt value or caller readiness flag can construct them.
type executionPropertyRuntime struct {
	state   *StateDirectory
	check   func(context.Context) (ExecutionDomainsObservation, error)
	publish func(context.Context, *PropertyStateClaim, PropertyJob) (PropertyJob, bool, error)
	native  func(context.Context, PropertyJob, string, bool) error
}

func (a *ExecutionRestartActivation) runtimeLive() error {
	if a == nil || a.original != a || a.runtime == nil || a.runtime.state == nil || a.runtime.check == nil || a.runtime.publish == nil || a.runtime.native == nil {
		return ErrDenied
	}
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		return ErrDenied
	}
	if a.closed || a.blocked {
		return ErrStateUncertain
	}
	return nil
}

// PropertyRuntimeState borrows the original state object; it opens no directory
// and grants no native authority. The registered helper retains the activation.
func (a *ExecutionRestartActivation) PropertyRuntimeState() (*StateDirectory, error) {
	if a == nil || a.original != a {
		return nil, ErrDenied
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if e := a.runtimeLive(); e != nil {
		return nil, e
	}
	return a.runtime.state, nil
}

func (a *ExecutionRestartActivation) CheckPropertyRuntime(ctx context.Context) error {
	if ctx == nil || a == nil || a.original != a {
		return ErrDenied
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	if e := a.runtimeLive(); e != nil {
		return e
	}
	_, e := a.runtime.check(ctx)
	if e != nil {
		a.blocked = true
	}
	return e
}

func (a *ExecutionRestartActivation) PublishRuntimePropertyJob(ctx context.Context, claim *PropertyStateClaim, next PropertyJob) (PropertyJob, bool, error) {
	if ctx == nil || a == nil || a.original != a {
		return PropertyJob{}, false, ErrDenied
	}
	if e := ctx.Err(); e != nil {
		return PropertyJob{}, false, e
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return PropertyJob{}, false, e
	}
	if e := a.runtimeLive(); e != nil {
		return PropertyJob{}, false, e
	}
	a.used = true
	j, duplicate, e := a.runtime.publish(ctx, claim, next)
	if e != nil {
		a.blocked = true
	}
	return j, duplicate, e
}

// The registered original helper alone supplies the supervisor token. Native
// clearing is invoked only after its original channel/wait and exact outcome.
func (a *ExecutionRestartActivation) transitionRuntimePropertyNative(ctx context.Context, job PropertyJob, supervisor string, complete bool) error {
	if ctx == nil || a == nil || a.original != a {
		return ErrDenied
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if e := ctx.Err(); e != nil {
		return e
	}
	if e := a.runtimeLive(); e != nil {
		return e
	}
	a.used = true
	e := a.runtime.native(ctx, job, supervisor, complete)
	if e != nil {
		a.blocked = true
	}
	return e
}

func (a *ExecutionRestartActivation) BeginRuntimePropertyNative(ctx context.Context, job PropertyJob, supervisor string) error {
	return a.transitionRuntimePropertyNative(ctx, job, supervisor, false)
}
func (a *ExecutionRestartActivation) CompleteRuntimePropertyNative(ctx context.Context, job PropertyJob, supervisor string) error {
	return a.transitionRuntimePropertyNative(ctx, job, supervisor, true)
}
