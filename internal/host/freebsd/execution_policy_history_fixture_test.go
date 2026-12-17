//go:build freebsd && horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gonz0w/horvium/internal/inventory"
	"github.com/gonz0w/horvium/internal/storage"
	"golang.org/x/sys/unix"
)

func TestNativePolicyHistoryUFSSame(t *testing.T)      { nativePolicyHistory(t, "UFS", "Same") }
func TestNativePolicyHistoryUFSOther(t *testing.T)     { nativePolicyHistory(t, "UFS", "Other") }
func TestNativePolicyHistoryUFSMixed(t *testing.T)     { nativePolicyHistory(t, "UFS", "Mixed") }
func TestNativePolicyHistoryUFSCompleted(t *testing.T) { nativePolicyHistory(t, "UFS", "Completed") }
func TestNativePolicyHistoryUFSCancelled(t *testing.T) { nativePolicyHistory(t, "UFS", "Cancelled") }
func TestNativePolicyHistoryZFSSame(t *testing.T)      { nativePolicyHistory(t, "ZFS", "Same") }
func TestNativePolicyHistoryZFSOther(t *testing.T)     { nativePolicyHistory(t, "ZFS", "Other") }
func TestNativePolicyHistoryZFSMixed(t *testing.T)     { nativePolicyHistory(t, "ZFS", "Mixed") }
func TestNativePolicyHistoryZFSCompleted(t *testing.T) { nativePolicyHistory(t, "ZFS", "Completed") }
func TestNativePolicyHistoryZFSCancelled(t *testing.T) { nativePolicyHistory(t, "ZFS", "Cancelled") }

func requireHistoryRoot(t *testing.T) {
	t.Helper()
	requirePolicyFactsVM(t)
	if !executionRoot() || os.Getenv("HORVIUM_CLOSED_STARTUP_OWNER_VM") != "1" || os.Getenv("HORVIUM_POLICY_ROOT_HISTORY_VM") != "1" {
		t.Fatal("owned disposable root history fixture required")
	}
}

func nativePolicyHistory(t *testing.T, kind, name string) {
	if os.Getenv("HORVIUM_POLICY_ROOT_HISTORY_VM") != "1" {
		t.Skip("disposable history fixture only")
	}
	requireHistoryRoot(t)
	var relation string
	nativeMultiplePolicyFactsFixture(t, func(ctx context.Context, policies []storage.Policy, spare inventory.Provider) {
		if len(policies) != 2 || policies[0].PoolGUID == policies[1].PoolGUID {
			t.Fatal("two distinct mirrors required")
		}
		sort.Slice(policies, func(i, j int) bool {
			return "ownership-"+policies[i].PoolGUID+".json" < "ownership-"+policies[j].PoolGUID+".json"
		})
		source, err := newExecutionStartupPolicySource()
		if err != nil {
			t.Fatal(err)
		}
		var first storage.Observation
		for i, p := range policies {
			c, cancel := context.WithTimeout(ctx, 90*time.Second)
			obs, disks, use, e := source(c, p)
			err = errors.Join(e, c.Err(), storage.ValidatePropertyMembers(p, obs, disks), storage.CheckPropertySystemExclusions(obs, use), storage.CheckPropertySystemProviders(p.PoolGUID, use, disks))
			cancel()
			if err != nil || obs.Eligible {
				t.Fatal("native policy baseline", i, err)
			}
			if i == 0 {
				first = obs
			}
		}
		row := historyFixtureRow(t, name, policies[0], policies[1], first)
		domains, mounts := nativeMultiplePolicyMetadataFixture(t, ctx, strings.ToLower(kind), spare, func(jp, lp string) {
			runPolicyHistory(t, ctx, filepath.Join(jp, "history"), filepath.Join(lp, "history"), name, row)
			relation = row.relation
		})
		if !domains || !mounts || relation == "" {
			t.Fatal("history domain teardown or mount restoration")
		}
	})
	fmt.Println("POLICY_ROOT_HISTORY_RESULT", kind, name, relation, "seed_closed=pass metadata_review=pass child_waited=pass child_inventory=pass both_leases=pass native_reads=pass policy_denied=pass no_policy_calls=pass registration_consumed=pass exact_history=pass catalog=pass holds=pass restart=pass leases_released=pass domain_teardown=pass mounts_restored=pass")
}

func runPolicyHistory(t *testing.T, ctx context.Context, j, l, name string, row policyHistoryRow) {
	system, err := NewSystemUseSource()
	if err != nil {
		t.Fatal(err)
	}
	operation := func(stage string, run func(context.Context) error) {
		t.Helper()
		c, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		if e := run(c); e != nil || c.Err() != nil {
			t.Fatal(stage, e, c.Err())
		}
	}
	operation("seed", func(c context.Context) error {
		return storage.SeedExecutionPolicyHistoryFixture(c, j, l, readNativeExecutionBacking, system.Collect, readNativeActivationBoot, row.policies, row.records)
	})
	journal := map[string][]byte{"writer.lock": {}, "execution.json": nil}
	beforeJ, beforeL := historyNamespace(t, j, journal), historyNamespace(t, l, row.files)
	var record nativeActivationRecord
	if json.Unmarshal(beforeJ["execution.json"].data, &record) != nil || record.Generation != 2 || record.Owner.State != "closed" || record.Metadata.Pending || record.Native.Pending || record.Disarmed || !historyLocks(j, l, false) {
		t.Fatal("expected released closed generation 2")
	}
	unchanged := func() {
		t.Helper()
		if ctx.Err() != nil || !historyLocks(j, l, false) || !reflect.DeepEqual(beforeJ, historyNamespace(t, j, journal)) || !reflect.DeepEqual(beforeL, historyNamespace(t, l, row.files)) {
			t.Fatal("history, identity or lock drift", ctx.Err())
		}
	}
	operation("ordinary metadata review", func(c context.Context) error {
		review, e := storage.ReviewExecutionStartup(c, j, l, readNativeExecutionBacking, system.Collect, readNativeActivationBoot)
		if review == nil {
			return errors.Join(e, errors.New("missing metadata review"))
		}
		return errors.Join(e, review.Close())
	})
	unchanged()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPolicyHistoryRootChild$", "-test.timeout=150s", "-test.count=1")
	cmd.Env = append(os.Environ(), "GOMAXPROCS=1", "HORVIUM_POLICY_HISTORY_CHILD="+name, "HORVIUM_RESTART_JOURNAL="+j, "HORVIUM_RESTART_LEDGER="+l, "HORVIUM_HISTORY_BOOT="+record.Owner.Boot)
	output, e := cmd.CombinedOutput()
	if e != nil || cmd.ProcessState == nil || !cmd.ProcessState.Success() || string(output) != historyChildResult(name)+"\nPASS\n" {
		t.Fatalf("history child Wait or inventory: %v %.16384s", e, output)
	}
	unchanged()
	operation("independent catalog readback", func(c context.Context) error {
		return storage.VerifyExecutionPolicyHistoryFixture(c, j, l, row.policies, row.records)
	})
	unchanged()
}

// Probe the original lock names independently. A failed open or an unexpected
// flock error proves neither retention nor release.
func historyLocks(j, l string, held bool) bool {
	for _, path := range []string{j, l} {
		fd, e := unix.Open(filepath.Join(path, "writer.lock"), unix.O_RDWR|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
		if e != nil {
			return false
		}
		e = unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB)
		if unix.Close(fd) != nil || held && e != unix.EWOULDBLOCK || !held && e != nil {
			return false
		}
	}
	return true
}

type historyObject struct {
	identity unix.Stat_t
	data     []byte
}

// The largest row has a lock, two owners and fourteen jobs. Bound the
// directory scan and each read, keeping the whole snapshot below 17 * 64 KiB.
func historyNamespace(t *testing.T, path string, want map[string][]byte) map[string]historyObject {
	t.Helper()
	if len(want) > 17 {
		t.Fatal("history inventory limit")
	}
	fd, e := unix.Open(path, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if e != nil {
		t.Fatal(e)
	}
	dir := os.NewFile(uintptr(fd), path)
	defer func() {
		if err := dir.Close(); err != nil {
			t.Error(err)
		}
	}()
	identity := func(fd int) unix.Stat_t {
		var s unix.Stat_t
		if unix.Fstat(fd, &s) != nil || s.Uid != 0 {
			t.Fatal("protected object required")
		}
		// Reading may update access time and the filesystem's block accounting.
		s.Atim = unix.Timespec{}
		s.Blocks = 0
		return s
	}
	root := identity(fd)
	if root.Mode&07777 != 0700 {
		t.Fatal("unprotected directory")
	}
	entries, e := dir.ReadDir(len(want) + 1)
	if e != nil || len(entries) != len(want) {
		t.Fatal("unexpected history namespace", e)
	}
	objects := map[string]historyObject{".": {identity: root}}
	for _, entry := range entries {
		name := entry.Name()
		expected, known := want[name]
		if _, duplicate := objects[name]; !known || duplicate {
			t.Fatal("unexpected history name")
		}
		child, e := unix.Openat(fd, name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC|unix.O_NONBLOCK, 0)
		if e != nil {
			t.Fatal(e)
		}
		file := os.NewFile(uintptr(child), name)
		func() {
			defer func() {
				if e := file.Close(); e != nil {
					t.Error(e)
				}
			}()
			s := identity(child)
			if s.Dev != root.Dev || s.Mode&unix.S_IFMT != unix.S_IFREG || s.Mode&07777 != 0600 || s.Nlink != 1 || s.Size < 0 || s.Size > 64<<10 {
				t.Fatal("unexpected history object", name)
			}
			data, e := io.ReadAll(io.LimitReader(file, s.Size+1))
			if e != nil || int64(len(data)) != s.Size || expected != nil && !bytes.Equal(data, expected) || identity(child) != s {
				t.Fatal("history content drift", name, e)
			}
			objects[name] = historyObject{s, data}
		}()
	}
	if identity(fd) != root {
		t.Fatal("directory changed during readback")
	}
	return objects
}

func historyChildResult(name string) string {
	return "POLICY_ROOT_HISTORY_CHILD_RESULT " + name + " both_leases=pass native_reads=pass policy_denied=pass no_policy_calls=pass registration_consumed=pass leases_released=pass"
}

// Only the original policy review's denial counts. A failed factory, a
// missing native observation or a delayed cancellation cannot substitute.
func TestPolicyHistoryRootChild(t *testing.T) {
	name := os.Getenv("HORVIUM_POLICY_HISTORY_CHILD")
	if name == "" {
		t.Skip("owned history child only")
	}
	requireHistoryRoot(t)
	j, l := os.Getenv("HORVIUM_RESTART_JOURNAL"), os.Getenv("HORVIUM_RESTART_LEDGER")
	if runtime.GOMAXPROCS(0) != 1 || !filepath.IsAbs(j) || !filepath.IsAbs(l) || j == l {
		t.Fatal("bounded history child required")
	}
	policy, err := newExecutionStartupPolicySource()
	if err != nil {
		t.Fatal(err)
	}
	system, err := NewSystemUseSource()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	valid := true
	var trace []string
	check := func(c context.Context) {
		d, ok := c.Deadline()
		valid = valid && ok && deadline.Equal(d) && c.Err() == nil && executionRoot() && historyLocks(j, l, true)
	}
	boot := func(c context.Context) ([16]byte, error) {
		check(c)
		id, e := readNativeActivationBoot(c)
		check(c)
		valid = valid && e == nil && hex.EncodeToString(id[:]) == os.Getenv("HORVIUM_HISTORY_BOOT")
		trace = append(trace, "boot")
		return id, e
	}
	read := func(c context.Context, fd int) (storage.ExecutionBackingObservation, error) {
		check(c)
		o, e := readNativeExecutionBacking(c, fd)
		check(c)
		var s unix.Stat_t
		valid = valid && e == nil && unix.Fstat(fd, &s) == nil
		which := "unknown"
		for label, path := range map[string]string{"journal": j, "ledger": l} {
			var named unix.Stat_t
			if unix.Lstat(path, &named) == nil && named.Dev == s.Dev && named.Ino == s.Ino {
				which = label
			}
		}
		trace = append(trace, which)
		return o, e
	}
	collect := func(c context.Context) (storage.PoolSystemUse, error) {
		check(c)
		use, e := system.Collect(c)
		check(c)
		valid = valid && e == nil
		trace = append(trace, "system")
		return use, e
	}
	calls := 0
	traced := func(c context.Context, p storage.Policy) (storage.Observation, []inventory.DiskObservation, storage.PoolSystemUse, error) {
		calls++
		return policy(c, p)
	}
	denied := false
	owner, err := commissionExecutionOwner(ctx, nativeExecutionOwners, executionRoot, func(c context.Context) (executionOwnerSource, error) {
		review, e := storage.ReviewExecutionPolicyStartup(c, j, l, read, collect, boot, traced)
		denied = review == nil && historyDeniedOnly(e) && c.Err() == nil
		if review != nil {
			e = errors.Join(e, review.Close())
		}
		return executionOwnerSource{}, e
	})
	if owner != nil || !denied || !historyDeniedOnly(err) || calls != 0 || !valid || strings.Join(trace, " ") != "boot journal ledger system journal ledger system" || !historyLocks(j, l, false) {
		t.Fatal("policy refusal", err, trace, calls, valid)
	}
	entered := false
	again, err := commissionExecutionOwner(ctx, nativeExecutionOwners, executionRoot, func(context.Context) (executionOwnerSource, error) {
		entered = true
		return executionOwnerSource{}, storage.ErrDenied
	})
	if entered || again != nil || err != storage.ErrDenied || ctx.Err() != nil || !executionRoot() || !historyLocks(j, l, false) {
		t.Fatal("registration not consumed or locks held", err)
	}
	fmt.Println(historyChildResult(name))
}
