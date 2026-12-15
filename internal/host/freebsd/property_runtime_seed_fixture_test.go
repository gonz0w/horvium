//go:build freebsd && horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"github.com/gonz0w/horvium/internal/storage"
)

const originalPropertyFixtureAvailable = true

func seedOriginalPropertyFixture(ctx context.Context, journal, ledger string, policy storage.Policy) error {
	system, err := NewSystemUseSource()
	if err != nil {
		return err
	}
	return storage.SeedExecutionPolicyFixture(ctx, journal, ledger, readNativeExecutionBacking, system.Collect, readNativeActivationBoot, []storage.Policy{policy})
}
