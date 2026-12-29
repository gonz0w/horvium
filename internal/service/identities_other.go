// SPDX-License-Identifier: BSD-3-Clause
//go:build !freebsd

package service

import (
	"context"

	"github.com/gonz0w/horvium/internal/sharing"
)

func collectLocalIdentities(context.Context) (sharing.LocalDirectory, error) {
	return sharing.LocalDirectory{}, ErrRuntime
}
