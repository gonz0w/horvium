// SPDX-License-Identifier: BSD-3-Clause
//go:build !freebsd

package service

import (
	"context"

	"github.com/gonz0w/horvium/internal/observation"
)

func readShareRoot(context.Context, observation.MountRecord) (rootFacts, error) {
	return rootFacts{}, errRootRead
}
