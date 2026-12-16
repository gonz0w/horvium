// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSupervisorReadyAuthorizationBounds(t *testing.T) {
	start := time.Now()
	for _, tc := range []struct {
		name               string
		caller, plan, want time.Duration
	}{
		{"full", 4 * time.Minute, 5 * time.Minute, 135 * time.Second},
		{"earlier-caller", time.Second, 5 * time.Minute, time.Second},
		{"earlier-plan", time.Minute, 2 * time.Second, 2 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithDeadline(context.Background(), start.Add(tc.caller))
			defer cancel()
			var checked context.Context
			err := authorizeSupervisorReady(ctx, start, start.Add(tc.plan), func(c context.Context) error {
				checked = c
				d, ok := c.Deadline()
				if !ok || !d.Equal(start.Add(tc.want)) {
					t.Fatalf("ready deadline %v, want %v", d, start.Add(tc.want))
				}
				return nil
			})
			if err != nil || checked == nil || checked.Err() == nil {
				t.Fatal("authorization context not retired", err)
			}
		})
	}
	if supervisorEffectLimit != 10*time.Second {
		t.Fatal("native effect limit changed")
	}
}

func TestSupervisorReadyRefusesLostAuthority(t *testing.T) {
	for _, mode := range []string{"cancelled", "cancel-at-ready", "expired", "revoked", "missing"} {
		t.Run(mode, func(t *testing.T) {
			parent, cancel := context.WithCancel(context.Background())
			defer cancel()
			at := time.Now()
			expires := at.Add(time.Minute)
			calls := 0
			check := func(context.Context) error {
				calls++
				if mode == "cancel-at-ready" {
					cancel()
				}
				if mode == "revoked" {
					return ErrPermission
				}
				return nil
			}
			want := 1
			switch mode {
			case "cancelled":
				cancel()
				want = 0
			case "expired":
				expires = at.Add(-time.Second)
				want = 0
			case "missing":
				check = nil
				want = 0
			}
			err := authorizeSupervisorReady(parent, at, expires, check)
			if err == nil || calls != want || mode == "revoked" && !errors.Is(err, ErrPermission) {
				t.Fatal("lost authority accepted or callback count wrong", calls, err)
			}
		})
	}
}
