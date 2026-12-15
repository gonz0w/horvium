//go:build freebsd && !horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"github.com/gonz0w/horvium/internal/storage"
)

const originalPropertyFixtureAvailable = false

func seedOriginalPropertyFixture(context.Context, string, string, storage.Policy) error {
	return ErrUnsupported
}
