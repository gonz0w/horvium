//go:build !horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import "context"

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

func (*backingTimingSlot) versionContext(ctx context.Context, _ string) context.Context { return ctx }
func (*systemTimingSlot) versionContext(ctx context.Context, _ systemProbe) context.Context {
	return ctx
}

type versionCommandTiming struct{}

func beginVersionCommand(context.Context) versionCommandTiming { return versionCommandTiming{} }
func (*versionCommandTiming) started()                         {}
func (*versionCommandTiming) decided(versionStdout, bool)      {}
func (*versionCommandTiming) joined()                          {}

type versionStdout struct{}

func newVersionStdout(context.Context) versionStdout { return versionStdout{} }
func (s sink) firstData(int)                         {}
func (s sink) finished(error)                        {}
