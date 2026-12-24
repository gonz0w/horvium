// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/gonz0w/horvium/internal/storage"
)

type nativeActivationRecord struct {
	Version, Generation uint64
	Kind                string
	Binding             struct {
		Installation, Directory, Lock string
		LedgerBacking                 string `json:"ledger_backing"`
		JournalBacking                string `json:"journal_backing"`
	}
	Owner    struct{ ID, Boot, State string }
	Census   string
	Metadata struct{ Pending bool }
	Native   struct{ Pending bool }
	Disarmed bool
}

type closePostChecks struct {
	Closed, Generation, OwnerChanged, Binding, Census bool
	MetadataClear, NativeClear, Armed, BytesChanged   bool
}

func compareClosePost(old, r nativeActivationRecord, before, after []byte) closePostChecks {
	return closePostChecks{
		Closed: r.Owner.State == "closed", Generation: r.Generation == old.Generation+2,
		OwnerChanged: r.Owner.ID != old.Owner.ID, Binding: r.Binding == old.Binding, Census: r.Census == old.Census,
		MetadataClear: !r.Metadata.Pending, NativeClear: !r.Native.Pending, Armed: !r.Disarmed, BytesChanged: !bytes.Equal(before, after),
	}
}

func (c closePostChecks) accepted(injected bool, finishErr error) bool {
	return injected && closePostCategory(finishErr) == "unavailable" && c.Closed && c.Generation && c.OwnerChanged && c.Binding && c.Census &&
		c.MetadataClear && c.NativeClear && c.Armed && c.BytesChanged
}

// Keep collector messages, record contents and identifiers out of the diagnostic.
func closePostCategory(err error) string {
	switch {
	case err == nil:
		return "none"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, storage.ErrDrift):
		return "drift"
	case errors.Is(err, storage.ErrDenied):
		return "denied"
	case errors.Is(err, storage.ErrStateUncertain):
		return "uncertain"
	case errors.Is(err, storage.ErrUnavailable):
		return "unavailable"
	default:
		return "other"
	}
}

func TestRetainedCloseCategory(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, "none"}, {errors.New("private fixture details"), "other"},
		{errors.Join(storage.ErrUnavailable, context.DeadlineExceeded), "deadline"},
		{context.Canceled, "cancelled"}, {storage.ErrDrift, "drift"}, {storage.ErrDenied, "denied"},
		{storage.ErrStateUncertain, "uncertain"}, {errors.Join(storage.ErrUnavailable, nil), "unavailable"},
	} {
		if got := closePostCategory(tc.err); got != tc.want {
			t.Errorf("category %q, want %q", got, tc.want)
		}
	}
}

func TestRetainedClosePost(t *testing.T) {
	var old nativeActivationRecord
	old.Generation = 4
	old.Owner.ID = "original"
	closed := old
	closed.Owner.State = "closed"
	closed.Generation += 2
	closed.Owner.ID = "successor"
	before, after := []byte("before"), []byte("after")
	good := compareClosePost(old, closed, before, after)
	if !good.accepted(true, storage.ErrUnavailable) {
		t.Fatal("intended fault and exact successor refused")
	}
	if good.accepted(false, storage.ErrUnavailable) {
		t.Error("earlier unavailable error passed without injecting the intended fault")
	}
	if good.accepted(true, errors.Join(storage.ErrUnavailable, context.DeadlineExceeded)) {
		t.Error("expired caller accepted as the intended fault")
	}
	if good.accepted(true, nil) {
		t.Error("successful finish accepted as uncertain")
	}
	for _, tc := range []struct {
		name   string
		change func(*nativeActivationRecord)
		failed func(closePostChecks) bool
	}{
		{"state", func(r *nativeActivationRecord) { r.Owner.State = "active" }, func(c closePostChecks) bool { return !c.Closed }},
		{"generation", func(r *nativeActivationRecord) { r.Generation++ }, func(c closePostChecks) bool { return !c.Generation }},
		{"identity", func(r *nativeActivationRecord) { r.Owner.ID = old.Owner.ID }, func(c closePostChecks) bool { return !c.OwnerChanged }},
		{"binding", func(r *nativeActivationRecord) { r.Binding.Lock = "changed" }, func(c closePostChecks) bool { return !c.Binding }},
		{"census", func(r *nativeActivationRecord) { r.Census = "changed" }, func(c closePostChecks) bool { return !c.Census }},
		{"metadata", func(r *nativeActivationRecord) { r.Metadata.Pending = true }, func(c closePostChecks) bool { return !c.MetadataClear }},
		{"native", func(r *nativeActivationRecord) { r.Native.Pending = true }, func(c closePostChecks) bool { return !c.NativeClear }},
		{"disarmed", func(r *nativeActivationRecord) { r.Disarmed = true }, func(c closePostChecks) bool { return !c.Armed }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := closed
			tc.change(&r)
			checks := compareClosePost(old, r, before, after)
			if !tc.failed(checks) || checks.accepted(true, storage.ErrUnavailable) {
				t.Fatalf("mismatch not detected: %+v", checks)
			}
		})
	}
	if same := compareClosePost(old, closed, before, before); same.BytesChanged || same.accepted(true, storage.ErrUnavailable) {
		t.Error("unchanged bytes accepted")
	}
}
