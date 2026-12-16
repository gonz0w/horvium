// SPDX-License-Identifier: BSD-3-Clause
//go:build !freebsd

package freebsd

import (
	"context"
	"github.com/gonz0w/horvium/internal/storage"
)

func PropertySupervisorProcess(args []string) (bool, int) {
	if len(args) > 0 && args[0] == supervisorArgument {
		return true, 1
	}
	return false, 0
}

func propertySetOwnedSupervised(context.Context, storage.PropertyIntent, [16]byte, func(context.Context) error) (*supervisorCompletion, error) {
	return nil, ErrUnsupported
}
