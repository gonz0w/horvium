// SPDX-License-Identifier: BSD-3-Clause
//go:build !freebsd

package service

import (
	"context"
	"github.com/gonz0w/horvium/internal/observation"
)

func collectMounts(context.Context) ([]observation.MountRecord, error) { return nil, ErrRuntime }
