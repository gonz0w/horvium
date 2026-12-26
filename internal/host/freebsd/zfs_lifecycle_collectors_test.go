//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/storage"
)

// Exercise the real two-pass collectors with synthetic reader output. The
// final inspection represents the position after acknowledgement. This does
// not publish a journal, acquire leases or run a native command.
func TestZFSStartupCollectorRouting(t *testing.T) {
	for _, arm := range []string{"reference", "candidate"} {
		t.Run(arm, func(t *testing.T) { checkZFSCollectors(t, arm, 0, "", 0) })
	}
	for _, collector := range []byte("BSPR") {
		for _, fault := range []string{"patch", "exit"} {
			for _, inspection := range []int{1, 4} {
				name := "review"
				if inspection == 4 {
					name = "after-ack"
				}
				t.Run(routeCollectorName(collector)+"/"+fault+"/"+name, func(t *testing.T) {
					checkZFSCollectors(t, "candidate", collector, fault, inspection)
				})
			}
		}
	}
}

func checkZFSCollectors(t *testing.T, arm string, target byte, fault string, failAt int) {
	t.Helper()
	ctx := withZFSRoute(lifecycleContext(t.Context(), "startup", time.Now()), arm)
	// Two independent domain windows surround the two policy collections.
	const window = "BBSBBS"
	const inspectionOrder = window + "PRSBB" + "PRSBB" + window
	properties := propertyCaptures()
	observation := providerObservation(t)
	for inspection := 1; inspection <= 4; inspection++ {
		for _, c := range []byte(inspectionOrder) {
			pass := 0
			inject := c == target && inspection == failAt
			version := func(child context.Context) (readOutput, error) {
				pass++
				if inject && pass == 2 && fault == "exit" {
					cmd, _, _, err := selectZFSRoute(child, "/bin/freebsd-version", []string{"-kru"})
					if err != nil {
						t.Fatal(err)
					}
					finishZFSRoute(cmd, ErrExit)
					return readOutput{}, ErrExit
				}
				routeCommand(t, child)
				release := "14.5-RELEASE"
				if inject && pass == 2 {
					release += "-p1"
				}
				return testOutput(strings.Repeat(release+"\n", 3)), nil
			}
			var err error
			var empty bool
			switch c {
			case 'B':
				source, _ := persistentFixture("zfs")
				read := source.read
				source.read = func(child context.Context, p, n string, limit int) (readOutput, error) {
					if p == "versions" {
						return version(child)
					}
					return read(child, p, n, limit)
				}
				v, e := source.collect(ctx)
				err, empty = e, v == (persistentBackingIdentity{})
			case 'P':
				source := propertySource(func(child context.Context, p poolProbe, _ string, _ int) (readOutput, error) {
					if p == poolVersions {
						return version(child)
					}
					return testOutput(properties[p]), nil
				})
				v, e := source.Collect(ctx, "100", "tank")
				err, empty = e, reflect.DeepEqual(v, storage.Observation{})
			case 'S', 'R':
				rows := systemCaptures()
				if c == 'R' {
					rows = providerCaptures()
				}
				read := providerTestReader(rows)
				reader := func(child context.Context, p systemProbe, n string, limit int) (readOutput, error) {
					if p == systemVersions {
						return version(child)
					}
					return read(child, p, n, limit)
				}
				if c == 'R' {
					v, e := providersForTest(reader).Collect(ctx, observation)
					err, empty = e, v == nil
				} else {
					v, e := useSource(reader).Collect(ctx)
					err, empty = e, reflect.DeepEqual(v, storage.PoolSystemUse{})
				}
			}
			if pass != 2 {
				t.Fatal("independent version reads", pass, err)
			}
			if inject {
				want := ErrExit
				if fault == "patch" {
					want = storage.ErrDrift
					if c == 'B' {
						want = ErrUnavailable
					}
				}
				if !empty || !errors.Is(err, want) {
					t.Fatal("failed collector returned partial or wrong result", err)
				}
				if proof, ok := zfsRouteResult(ctx); ok {
					t.Fatal("failed prefix accepted", proof)
				}
				return
			}
			if err != nil || empty {
				t.Fatal("valid collection", string(c), err)
			}
		}
	}
	if proof, ok := zfsRouteResult(ctx); !ok || target != 0 {
		t.Fatal(proof)
	}
}

func TestZFSVersionScope(t *testing.T) {
	for _, arm := range []string{"", "candidate", "reference"} {
		for _, stage := range policyLifecycleStages {
			start := time.Now()
			parent, cancel, err := newPolicyLifecycleCaller(stage, start)
			if err != nil {
				t.Fatal(err)
			}
			ctx := lifecycleVersionContext(parent, stage, start, arm)
			want, _ := parent.Deadline()
			deadline, ok := ctx.Deadline()
			cancel()
			proof, _ := zfsRouteResult(ctx)
			if !ok || deadline != want || !errors.Is(ctx.Err(), context.Canceled) ||
				(proof != "") != (arm != "" && stage == "startup") || (proof != "" && !strings.HasPrefix(proof, "arm="+arm+";")) {
				t.Fatal(stage, arm, "changed caller or unexpected routing", proof)
			}
		}
	}
}
