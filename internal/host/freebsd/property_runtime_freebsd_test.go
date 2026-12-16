// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/storage"
	"golang.org/x/sys/unix"
)

// The outer fixture owns the data and metadata fixtures, including their
// post-run preservation checks. Each operation below has its own finite
// allowance under that ceiling. No phase can renew a plan or worker deadline.
func TestNativeOriginalPropertyBackend(t *testing.T) {
	if !originalPropertyFixtureAvailable || os.Getenv("HORVIUM_NATIVE_VM") != "1" || os.Getenv("HORVIUM_PROPERTY_VM") != "1" || os.Getenv("HORVIUM_CLOSED_STARTUP_OWNER_VM") != "1" {
		t.Skip("existing tagged disposable property/startup fixture required")
	}
	if !executionRoot() {
		t.Fatal("original root fixture required")
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()
	cleaned := false
	nativePropertySystemFixtureWithClaim(t, ctx, func(name string, ok bool) {
		if name != "claim_fixture_teardown" || !ok || cleaned {
			t.Fatal("owned original backend teardown", name)
		}
		cleaned = true
	}, func(policy storage.Policy, ordinary string, disk inventory.Provider) {
		t.Logf("ORIGINAL_PROPERTY_PHASE data_setup elapsed_ns=%d", time.Since(start).Nanoseconds())
		nativePropertyClaimFixturePhase(t, ctx, policy, ordinary, disk, "original-owner")
	})
	if !cleaned || ctx.Err() != nil {
		t.Fatal("original backend fixture teardown missing or late", ctx.Err())
	}
	t.Logf("ORIGINAL_PROPERTY_PHASE fixture_total elapsed_ns=%d", time.Since(start).Nanoseconds())
}

func nativeOriginalPropertyBackendFixture(t *testing.T, fixture context.Context, anchor string, policy storage.Policy) {
	t.Helper()
	phase := func(name string, limit time.Duration) (context.Context, func()) {
		started := time.Now()
		c, stop := context.WithTimeout(fixture, limit)
		return c, func() {
			t.Helper()
			defer stop()
			t.Logf("ORIGINAL_PROPERTY_PHASE %s elapsed_ns=%d limit_s=%d", name, time.Since(started).Nanoseconds(), int(limit/time.Second))
			if err := c.Err(); err != nil {
				t.Errorf("original backend phase %s exceeded its allowance: %v", name, err)
			}
		}
	}
	ctx, finish := phase("metadata", 135*time.Second)
	defer func() {
		if finish != nil {
			finish()
		}
	}()
	next := func(name string, limit time.Duration) {
		finish()
		finish = nil
		if t.Failed() {
			t.FailNow()
		}
		ctx, finish = phase(name, limit)
	}
	command := func(c context.Context, args ...string) (string, error) {
		out, err := execute(c, "/sbin/zfs", args, 4096)
		return string(out.data), err
	}
	var fs unix.Statfs_t
	if unix.Statfs(anchor, &fs) != nil || unix.ByteSliceToString(fs.Fstypename[:]) != "zfs" {
		t.Fatal("original metadata fixture mount")
	}
	pool := unix.ByteSliceToString(fs.Mntfromname[:])
	if !strings.HasPrefix(pool, "horvium_claim_") || strings.ContainsAny(pool, "/ \t\r\n") {
		t.Fatal("owned metadata pool")
	}
	original, err := command(ctx, "get", "-H", "-p", "-o", "value,source", "quota", policy.PoolName)
	if err != nil || strings.TrimSpace(original) != "0\tdefault" {
		t.Fatal("original quota fixture", err)
	}
	type domain struct{ dataset, path, guid string }
	var domains []domain
	var owner *commissionedExecutionOwner
	changed := false
	defer func() {
		if finish != nil {
			finish()
			finish = nil
		}
		started := time.Now()
		defer func() { t.Logf("ORIGINAL_PROPERTY_PHASE cleanup elapsed_ns=%d", time.Since(started).Nanoseconds()) }()
		clean, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if owner != nil {
			if e := owner.Close(); e != nil {
				t.Error("original owner remains pending; domain teardown deferred to outer owned pool", e)
				return
			}
		}
		if changed {
			guid, e := command(clean, "get", "-H", "-p", "-o", "value", "guid", policy.PoolName)
			if e != nil || strings.TrimSpace(guid) != policy.Scopes[0].GUID {
				t.Error("original data GUID before fixture restore")
				return
			}
			if _, e = command(clean, "inherit", "-S", "quota", policy.PoolName); e != nil {
				t.Error("original quota restoration", e)
				return
			}
			got, e := command(clean, "get", "-H", "-p", "-o", "value,source", "quota", policy.PoolName)
			if e != nil || got != original {
				t.Error("exact quota/source restoration", e)
				return
			}
			t.Log("ORIGINAL_PROPERTY_RESTORE quota=pass source=pass")
		}
		for i := len(domains) - 1; i >= 0; i-- {
			d := domains[i]
			guid, e := command(clean, "get", "-H", "-p", "-o", "value", "guid", d.dataset)
			if e != nil || d.guid == "" || strings.TrimSpace(guid) != d.guid {
				t.Error("original metadata dataset before cleanup")
				return
			}
			if _, e = command(clean, "destroy", d.dataset); e != nil {
				t.Error("owned original domain cleanup", e)
				return
			}
			if e = os.Remove(d.path); e != nil && !errors.Is(e, os.ErrNotExist) {
				t.Error("owned original mountpoint cleanup", e)
				return
			}
		}
	}()
	for _, name := range []string{"runtime-journal", "runtime-ledger"} {
		d := domain{dataset: pool + "/" + name, path: filepath.Join(anchor, name)}
		if _, e := command(ctx, "create", "-o", "mountpoint="+d.path, d.dataset); e != nil {
			t.Fatal("owned sibling metadata dataset", e)
		}
		guid, e := command(ctx, "get", "-H", "-p", "-o", "value", "guid", d.dataset)
		d.guid = strings.TrimSpace(guid)
		domains = append(domains, d)
		if e != nil || d.guid == "" || os.Chmod(d.path, 0700) != nil {
			t.Fatal("owned domain identity/mode", e)
		}
	}
	journal, ledger := filepath.Join(domains[0].path, "owner"), filepath.Join(domains[1].path, "owner")
	next("seed", 135*time.Second)
	if err = seedOriginalPropertyFixture(ctx, journal, ledger, policy); err != nil {
		t.Fatal("existing original policy seed", err)
	}
	next("activation", 180*time.Second)
	owner, err = activateNativeClosedExecutionOwner(ctx, journal, ledger)
	if err != nil {
		t.Fatal("actual registered original startup", err)
	}
	backend, err := newPropertyBackend(owner, policy.PoolGUID)
	if err != nil {
		t.Fatal("actual original backend construction", err)
	}
	// Observe the cost of each real owner check without changing its inputs,
	// results, deadline or the original coordinator/backend identity.
	clearance := backend.clearance
	backend.clearance = func(c context.Context) error {
		started := time.Now()
		e := clearance(c)
		t.Logf("ORIGINAL_PROPERTY_CLEARANCE elapsed_ns=%d ok=%t", time.Since(started).Nanoseconds(), e == nil)
		return e
	}
	coordinator := storage.NewPropertyCoordinator(backend)
	selection := storage.Intent{FilesystemGUID: policy.Scopes[0].GUID, Property: storage.Quota, Value: "2097152"}
	next("review", 135*time.Second)
	review, err := coordinator.Review(ctx, "original-native-backend", selection)
	if err != nil {
		t.Fatal("actual original review", err)
	}
	if review.ExpiresAt.Sub(review.CreatedAt) != 5*time.Minute {
		t.Fatal("original plan lifetime")
	}
	readyChecks := 0
	ready := backend.readyClearance
	backend.readyClearance = func(c context.Context) error {
		started := time.Now()
		e := ready(c)
		readyChecks++
		t.Logf("ORIGINAL_PROPERTY_READY check=%d elapsed_ns=%d remaining_ns=%d ok=%t", readyChecks, time.Since(started).Nanoseconds(), time.Until(review.ExpiresAt).Nanoseconds(), e == nil)
		return e
	}
	next("submit", 5*time.Minute)
	queued, duplicate, err := coordinator.Submit(ctx, "original-native-backend", review.ID, strings.Repeat("8", 64))
	if err != nil || duplicate {
		t.Fatal("journaled original admission", err)
	}
	next("claim", 30*time.Second)
	worker, err := coordinator.ClaimPropertyExecution(ctx, "original-native-backend", queued.Job().ID)
	if err != nil {
		t.Fatal("original worker handoff", err)
	}
	next("execution", 10*time.Minute)
	changed = true
	outcome, err := worker.Run(ctx, queued.Job().ID)
	if err != nil || readyChecks != 2 || backendState(outcome) != storage.JobSucceeded || backend.completion == nil || backend.completion.original != backend.completion {
		t.Fatal("actual owner/journal/backend/supervisor execution", backendState(outcome), err)
	}
	next("verification", 135*time.Second)
	raw, err := os.ReadFile(filepath.Join(ledger, "job-"+outcome.Job().ID+".json"))
	expected, encodingErr := storage.EncodePropertyJob(outcome)
	if err != nil || encodingErr != nil || !bytes.Equal(raw, expected) {
		t.Fatal("exact durable original outcome", err)
	}
	_, record := readActivationFixture(t, journal)
	if record.Owner.State != "active" || record.Metadata.Pending || record.Native.Pending || owner.launch != nil || backend.permit {
		t.Fatal("native pending/permit released before exact outcome")
	}
	if owner.FinishIdle(ctx) == nil {
		t.Fatal("used original owner fabricated unused close")
	}
	actual, err := command(ctx, "get", "-H", "-p", "-o", "value,source", "quota", policy.PoolName)
	if err != nil || strings.TrimSpace(actual) != "2097152\tlocal" {
		t.Fatal("independent original native postcondition", err)
	}
	second, err := newPropertyBackend(owner, policy.PoolGUID)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = second.ObserveProperty(ctx, selection); !errors.Is(err, storage.ErrDenied) {
		t.Fatal("terminal job did not return the expected pool hold denial", err)
	}
	if owner.Close() != nil || nativeActivationLockHeld(t, journal) || nativeActivationLockHeld(t, ledger) {
		t.Fatal("original used owner release")
	}
	owner = nil
	t.Log("ORIGINAL_PROPERTY_BACKEND_RESULT startup=pass journal=pass supervisor_wait=pass exact_outcome=pass native_clear=pass permit=pass hold=pass used_retirement_denied=pass")
}
