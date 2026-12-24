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
