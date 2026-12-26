//go:build !horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"os/exec"
)

func zfsRouteCollection(ctx context.Context, _ string) context.Context { return ctx }
func zfsRoutePass(ctx context.Context, _ int) context.Context          { return ctx }
func zfsRouteRequest(ctx context.Context, _ bool) context.Context      { return ctx }
func selectZFSRoute(ctx context.Context, path string, args []string) (context.Context, string, []string, error) {
	return ctx, path, args, nil
}
func prepareZFSRoute(context.Context, *exec.Cmd) error { return nil }
func launchZFSRoute(context.Context)                   {}
func finishZFSRoute(context.Context, error)            {}
