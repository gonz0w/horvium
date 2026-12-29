// SPDX-License-Identifier: BSD-3-Clause
package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/gonz0w/horvium/internal/service"
)

func TestShareRootCommand(t *testing.T) {
	args := []string{"-config", "/etc/horvium.conf", "-dataset", "tank/photos", "-mount", "/data/photos"}
	calls := 0
	inspect := func(ctx context.Context, config, dataset, mount string) (service.ShareRootReport, error) {
		calls++
		if config != args[1] || dataset != args[3] || mount != args[5] {
			t.Fatal("changed target")
		}
		return service.ShareRootReport{Dataset: dataset, Mount: mount, Blockers: []string{"not empty"}}, nil
	}
	var output bytes.Buffer
	if err := runShareInspect(context.Background(), args, &output, inspect); err != nil || !strings.Contains(output.String(), `"Blockers":["not empty"]`) {
		t.Fatal("missing first-use report", err)
	}
	for _, bad := range [][]string{args[:4], append(args, "extra"), append(args, "-dataset", "tank/new")} {
		if err := runShareInspect(context.Background(), bad, &output, inspect); err == nil {
			t.Fatal("invalid or ambiguous input accepted")
		}
	}
	if calls != 1 {
		t.Fatal("invalid selection reached inspection")
	}
}
