//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The ordered words are independently transcribed from the two domain windows
// and the two policy/system/backing groups in the original startup inspection.
const routeInspection = "BBBBSSBBBBSSPPRRSSBBBBPPRRSSBBBBBBBBSSBBBBSS"

func routeCollectorName(c byte) string {
	return map[byte]string{'B': "backing", 'S': "system", 'P': "property", 'R': "provider"}[c]
}

func routeCommand(t *testing.T, ctx context.Context) context.Context {
	t.Helper()
	next, path, args, err := selectZFSRoute(ctx, "/bin/freebsd-version", []string{"-kru"})
	if err != nil {
		t.Fatal("select", err)
	}
	cmd := exec.Command("/usr/bin/timeout", append([]string{"-s", "KILL", "1.000000", path}, args...)...)
	if err := prepareZFSRoute(next, cmd); err != nil {
		t.Fatal("guard", err)
	}
	launchZFSRoute(next)
	finishZFSRoute(next, nil)
	return next
}

func TestZFSRouteEveryCollectorAndInspection(t *testing.T) {
	for _, arm := range []string{"reference", "candidate"} {
		t.Run(arm, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			ctx = withZFSRoute(ctx, arm)
			deadline, _ := ctx.Deadline()
			for inspection := 0; inspection < 4; inspection++ {
				for i := 0; i < len(routeInspection); i += 2 {
					collection := zfsRouteCollection(ctx, routeCollectorName(routeInspection[i]))
					for pass := 0; pass < 2; pass++ {
						command := routeCommand(t, zfsRouteRequest(zfsRoutePass(collection, pass), true))
						if got, _ := command.Deadline(); got != deadline {
							t.Fatal("routing changed the caller deadline")
						}
					}
				}
			}
			proof, complete := zfsRouteResult(ctx)
			want := "arm=" + arm + ";complete=1;counts=96,48,16,16;selected=176;launched=176;completed=176;error=none"
			if !complete || proof != want {
				t.Fatal(proof, complete)
			}
		})
	}
}

func TestZFSRouteSelectionIsExactAndAbsentByDefault(t *testing.T) {
	for _, arm := range []string{"reference", "candidate"} {
		ctx := withZFSRoute(context.Background(), arm)
		ctx = zfsRouteRequest(zfsRoutePass(zfsRouteCollection(ctx, "backing"), 0), true)
		_, path, args, err := selectZFSRoute(ctx, "/bin/freebsd-version", []string{"-kru"})
		wantPath, wantArgs := "/bin/freebsd-version", []string{"-kru"}
		if arm == "candidate" {
			wantPath, wantArgs = "/bin/sh", []string{"-o", "pipefail", "/root/work/.tools/tuple-candidate/freebsd-version", "-kru"}
		}
		if err != nil || path != wantPath || !reflect.DeepEqual(args, wantArgs) {
			t.Fatal(path, args, err)
		}
	}
	base := context.Background()
	next, path, args, err := selectZFSRoute(base, "/bin/freebsd-version", []string{"-kru"})
	if next != base || path != "/bin/freebsd-version" || !reflect.DeepEqual(args, []string{"-kru"}) || err != nil {
		t.Fatal("ordinary command changed")
	}
}

func TestZFSRouteRejectsMissingChangedAndReorderedRequests(t *testing.T) {
	for _, mode := range []string{"arm", "unmarked", "path", "args", "collector", "pass", "duplicate"} {
		t.Run(mode, func(t *testing.T) {
			arm := "candidate"
			if mode == "arm" {
				arm = "unknown"
			}
			root := withZFSRoute(context.Background(), arm)
			collector, pass := "backing", 0
			if mode == "collector" {
				collector = "system"
			}
			if mode == "pass" {
				pass = 1
			}
			ctx := zfsRouteRequest(zfsRoutePass(zfsRouteCollection(root, collector), pass), true)
			if mode == "unmarked" {
				ctx = root
			}
			path, args := "/bin/freebsd-version", []string{"-kru"}
			if mode == "path" {
				path = "/bin/sh"
			}
			if mode == "args" {
				args = []string{"-k"}
			}
			if mode == "duplicate" {
				routeCommand(t, ctx)
			}
			if _, _, _, err := selectZFSRoute(ctx, path, args); err == nil {
				t.Fatal("accepted", mode)
			}
			if proof, complete := zfsRouteResult(root); complete || strings.Contains(proof, "error=none") {
				t.Fatal("failure disappeared", proof)
			}
		})
	}
}

func TestZFSRouteFailuresRetainSeparatePhases(t *testing.T) {
	for _, mode := range []string{"guard", "launch", "wait", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			root, cancel := context.WithCancel(context.Background())
			defer cancel()
			root = withZFSRoute(root, "candidate")
			ctx := zfsRouteRequest(zfsRoutePass(zfsRouteCollection(root, "backing"), 0), true)
			ctx, path, args, err := selectZFSRoute(ctx, "/bin/freebsd-version", []string{"-kru"})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("/usr/bin/timeout", append([]string{"-s", "KILL", "1.000000", path}, args...)...)
			if mode == "guard" {
				cmd.Args[len(cmd.Args)-1] = "-k"
			}
			prepareErr := prepareZFSRoute(ctx, cmd)
			if mode == "guard" && prepareErr == nil {
				t.Fatal("changed guard accepted")
			}
			if mode == "wait" || mode == "cancel" {
				launchZFSRoute(ctx)
				if mode == "cancel" {
					cancel()
				}
				finishZFSRoute(ctx, errors.New("failed wait or drain"))
			}
			proof, complete := zfsRouteResult(root)
			if complete || !strings.Contains(proof, ";selected=1;") || !strings.Contains(proof, ";completed=0;") {
				t.Fatal(proof)
			}
		})
	}
}

func TestZFSRouteProofSealsFailedPrefixAndRejectsLateEvents(t *testing.T) {
	root := withZFSRoute(t.Context(), "candidate")
	ctx := zfsRouteRequest(zfsRoutePass(zfsRouteCollection(root, "backing"), 0), true)
	ctx, path, args, err := selectZFSRoute(ctx, "/bin/freebsd-version", []string{"-kru"})
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("/usr/bin/timeout", append([]string{"-s", "KILL", "1.000000", path}, args...)...)
	if err := prepareZFSRoute(ctx, cmd); err != nil {
		t.Fatal(err)
	}
	before, complete := zfsRouteResult(root)
	if complete || !strings.HasSuffix(before, "error=launch_incomplete") {
		t.Fatal(before)
	}
	launchZFSRoute(ctx)
	finishZFSRoute(ctx, nil)
	if after, _ := zfsRouteResult(root); after != before {
		t.Fatal("late result changed proof", before, after)
	}
	if _, _, _, err := selectZFSRoute(ctx, "/bin/freebsd-version", []string{"-kru"}); err == nil {
		t.Fatal("sealed routing accepted a new command")
	}
}

func TestZFSRouteNonVersionCommandsPreserveArguments(t *testing.T) {
	ctx := withZFSRoute(t.Context(), "candidate")
	ctx = zfsRouteRequest(zfsRoutePass(zfsRouteCollection(ctx, "backing"), 0), false)
	args := []string{"list", "-H", "-p"}
	next, path, got, err := selectZFSRoute(ctx, "/sbin/zpool", args)
	if err != nil || next != ctx || path != "/sbin/zpool" || !reflect.DeepEqual(got, args) {
		t.Fatal(path, got, err)
	}
}

func TestZFSRouteCollectionOverflowIsBounded(t *testing.T) {
	ctx := withZFSRoute(t.Context(), "candidate")
	for i := 0; i < 100; i++ {
		zfsRouteCollection(ctx, "backing")
	}
	proof, complete := zfsRouteResult(ctx)
	if complete || !strings.HasSuffix(proof, "error=collection_overflow") {
		t.Fatal(proof)
	}
	p := ctx.Value(zfsRouteKey{}).(*zfsRouteProof)
	if p.collections[0] != 48 {
		t.Fatal("unbounded collection count", p.collections)
	}
}
