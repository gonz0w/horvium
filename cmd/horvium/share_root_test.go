// SPDX-License-Identifier: BSD-3-Clause
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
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

func TestShareRootReportDelivery(t *testing.T) {
	args := []string{"-config", "/etc/horvium.conf", "-dataset", "tank/photos", "-mount", "/data/photos"}
	report := service.ShareRootReport{Dataset: args[3], Mount: args[5], Blockers: []string{"not empty"}, Pending: []string{"verify access"}}
	var failure error
	inspect := func(context.Context, string, string, string) (service.ShareRootReport, error) {
		return report, failure
	}
	var output bytes.Buffer
	var got service.ShareRootReport
	if err := runShareInspect(t.Context(), args, &output, inspect); err != nil || json.Unmarshal(output.Bytes(), &got) != nil ||
		got.Dataset != report.Dataset || got.Mount != report.Mount || len(got.Blockers) != 1 || len(got.Pending) != 1 || !strings.HasSuffix(output.String(), "\n") {
		t.Fatal("incomplete blocked report", err, output.String())
	}
	output.Reset()
	failure = errors.New("mount changed")
	if err := runShareInspect(t.Context(), args, &output, inspect); !errors.Is(err, failure) || output.Len() != 0 {
		t.Fatal("failed inspection emitted a report or lost the error", err, output.String())
	}
	failure = nil
	for _, writer := range []io.Writer{statusBrokenWriter{}, statusShortWriter{}} {
		if err := runShareInspect(t.Context(), args, writer, inspect); err == nil || err.Error() != "output unavailable" {
			t.Errorf("%T: incomplete delivery must return a fixed error, got %v", writer, err)
		}
	}
}
