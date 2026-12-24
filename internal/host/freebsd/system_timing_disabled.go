//go:build !horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"os/exec"
)

// Normal builds have no timing state, clock reads or context lookups.
type systemTimingSlot struct{}

func (*systemTimingSlot) beginCollection(context.Context) {}
func (*systemTimingSlot) endPass()                        {}
func (*systemTimingSlot) beginRead()                      {}
func (*systemTimingSlot) endRead(systemProbe)             {}

type backingTimingSlot struct{}

func (*backingTimingSlot) beginPass(context.Context, string, int) {}
func (*backingTimingSlot) beginRead()                             {}
func (*backingTimingSlot) endRead(string)                         {}

func (*backingTimingSlot) probeContext(ctx context.Context, _ string) context.Context { return ctx }
func (*systemTimingSlot) probeContext(ctx context.Context, _ systemProbe) context.Context {
	return ctx
}

type probeCommandTiming struct{}

func beginProbeCommand(context.Context) probeCommandTiming         { return probeCommandTiming{} }
func (*probeCommandTiming) started()                               {}
func (*probeCommandTiming) decided(versionStdout, waitUsage, bool) {}
func (*probeCommandTiming) joined()                                {}

type versionStdout struct{}

func newVersionStdout(context.Context) versionStdout { return versionStdout{} }
func (s sink) firstData(int)                         {}
func (s sink) finished(error)                        {}

type waitUsage struct{}

func commandUsage(context.Context, *exec.Cmd) waitUsage { return waitUsage{} }

func propertyCPUContext(ctx context.Context, _ poolProbe) context.Context   { return ctx }
func providerCPUContext(ctx context.Context, _ systemProbe) context.Context { return ctx }
