// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"time"
)

const (
	supervisorReadyLimit         = 10 * time.Second
	supervisorAuthorizationLimit = 135 * time.Second
	supervisorEffectLimit        = 10 * time.Second
)

// Ready permits one fresh check only. Neither peer can extend the original
// plan. The parent also retains its caller's earlier deadline and cancellation.
func supervisorAuthorizationDeadline(ready, expires time.Time) time.Time {
	limit := ready.Add(supervisorAuthorizationLimit)
	if expires.Before(limit) {
		return expires
	}
	return limit
}

func authorizeSupervisorReady(parent context.Context, ready, expires time.Time, check func(context.Context) error) error {
	if check == nil {
		return ErrUnavailable
	}
	ctx, cancel := context.WithDeadline(parent, supervisorAuthorizationDeadline(ready, expires))
	defer cancel()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := check(ctx); err != nil {
		return err
	}
	return ctx.Err()
}
