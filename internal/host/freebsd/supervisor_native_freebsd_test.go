// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"github.com/gonz0w/horvium/internal/storage"
	"golang.org/x/sys/unix"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"
)

const supervisorFixtureArgument = "--horvium-test-property-supervisor"

func nativeSupervisorFixtureProcess(args []string) (bool, int) {
	if len(args) == 0 || args[0] != supervisorFixtureArgument {
		return false, 0
	}
	if len(args) != 3 || os.Getuid() != 0 || os.Geteuid() != 0 {
		return true, 1
	}
	mode, dir := args[1], args[2]
	if mode != "completion-without-wait" && mode != "completion-before-wait" && mode != "normal" && mode != "escaped" && mode != "normal-escaped" && mode != "residual" && mode != "stable-escaped" {
		return true, 1
	}
	request, response := supervisorPipe(3), supervisorPipe(4)
	if request == nil || response == nil {
		return true, 1
	}
	defer request.Close()
	defer response.Close()
	code := runPropertySupervisor(request, response, func(ctx context.Context, _ storage.PropertyIntent) error {
		if os.WriteFile(filepath.Join(dir, "launched"), []byte("owned fixture"), 0600) != nil {
			return ErrUnavailable
		}
		if mode == "normal" || mode == "completion-without-wait" || mode == "completion-before-wait" {
			return nil
		}
		if mode == "residual" {
			c := exec.Command(os.Args[0], "-test.run=^TestNativePropertyControlGuardChild$", "--", dir, "child")
			if c.Start() != nil {
				return ErrUnavailable
			}
			until := time.Now().Add(time.Second)
			for time.Now().Before(until) {
				if _, e := os.Stat(filepath.Join(dir, "child")); e == nil {
					return nil
				}
				time.Sleep(5 * time.Millisecond)
			}
			return ErrUnavailable
		}
		if mode == "stable-escaped" {
			return stableHeldExecutor(ctx, dir, 5, 6)
		}
		ctx, stop := context.WithTimeout(ctx, 4*time.Second)
		defer stop()
		if mode == "normal-escaped" {
			_, err := executeNative(ctx, os.Args[0], []string{"-test.run=^TestNativePropertyControlGuardChild$", "--", dir, "supervised-escaped"}, 128)
			return err
		}
		_, err := executeNative(ctx, os.Args[0], []string{"-test.run=^TestProbeTreeProcess$", "--", "escaped-child", filepath.Join(dir, "child"), filepath.Join(dir, "probe")}, 128)
		return err
	})
	if mode == "completion-without-wait" || mode == "completion-before-wait" {
		if code != 0 || os.WriteFile(filepath.Join(dir, "completed"), nil, 0600) != nil {
			return true, 1
		}
		if mode == "completion-without-wait" {
			time.Sleep(4 * time.Second)
		}
	}
	return true, code
}
func supervisorLiveIntent(t testing.TB) storage.PropertyIntent {
	t.Helper()
	p, o, err := policySource(func(string) (storage.Policy, error) { return collectionPolicy(), nil }).Collect(context.Background(), "100")
	if err != nil {
		t.Fatal(err)
	}
	o.Eligible = true
	at := time.Now().UTC()
	plan, err := storage.Build(at, "owned-supervisor-fixture", p, o, storage.Intent{FilesystemGUID: "101", Property: storage.Quota, Value: "2097152"})
	if err != nil {
		t.Fatal(err)
	}
	i, err := plan.CapturePropertyIntent(at, "owned-supervisor-fixture", p, o)
	if err != nil {
		t.Fatal(err)
	}
	return i
}
func TestNativeSupervisedOwner(t *testing.T) {
	if len(flag.Args()) != 1 {
		return
	}
	recoveryOptIn(t)
	dir := flag.Args()[0]
	i := supervisorLiveIntent(t)
	data, _ := storage.EncodePropertyIntent(i)
	owner, err := bindBootOwner(readNativeBoot)
	if err != nil {
		t.Fatal(err)
	}
	_ = exchangePropertySupervisor(context.Background(), i, data, owner, func(c *exec.Cmd) {
		c.Args = []string{os.Args[0], supervisorFixtureArgument, "escaped", dir}
	})
}
func TestNativeExecutorSupervision(t *testing.T) {
	recoveryOptIn(t)
	t.Run("boot-identity", func(t *testing.T) {
		a, err := readNativeBoot()
		if err != nil {
			t.Fatal("actual raw kernel boot identity", err)
		}
		b, err := readNativeBoot()
		if err != nil || a != b {
			t.Fatal("kernel boot identity changed in one boot")
		}
		if os.WriteFile(".tools/supervisor-boot.bin", a[:], 0600) != nil {
			t.Fatal("owned boot witness")
		}
		output := recoveryCommand(t, "/root/work/.tools/executor-observer", "abi")
		if strings.TrimSpace(output) != "SUPERVISOR_NATIVE_ABI status=80 kill=80 pid=0 acquire=2 statuscmd=4 killcmd=6" || unsafe.Sizeof(nativeReaperStatus{}) != 80 || unsafe.Sizeof(nativeReaperKill{}) != 80 {
			t.Fatal("unsupported native reaper layout", output)
		}
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		defer w.Close()
		for _, f := range []*os.File{r, w} {
			var st unix.Stat_t
			fd := f.Fd()
			flags, e := unix.FcntlInt(fd, unix.F_GETFL, 0)
			if unix.Fstat(int(fd), &st) != nil || e != nil || !validSupervisorPipe(uint32(st.Mode), st.Uid, uint64(st.Nlink), flags) {
				t.Fatal("actual root anonymous pipe provenance", st.Mode, st.Uid, st.Nlink, flags, e)
			}
		}
		fmt.Print(output)
	})
	t.Run("clock-independent", func(t *testing.T) {
		original, err := readNativeBoot()
		if err != nil {
			t.Fatal(err)
		}
		before := time.Now()
		shifted := unix.NsecToTimeval(before.Add(time.Minute).UnixNano())
		if unix.Settimeofday(&shifted) != nil {
			t.Fatal("disposable guest clock shift")
		}
		defer func() {
			restored := unix.NsecToTimeval(time.Now().Add(-time.Minute).UnixNano())
			if unix.Settimeofday(&restored) != nil {
				t.Error("restore owned guest clock")
			}
		}()
		current, err := readNativeBoot()
		if err != nil || current != original {
			t.Fatal("boot identity depends on civil clock")
		}
	})
	for _, mode := range []string{"ready-success", "residual-descendant-denied", "peer-before-launch", "foreign-handshake", "normal-escaped", "guard-first", "supervisor-first", "owner-death"} {
		if !t.Run(mode, func(t *testing.T) {
			if mode == "guard-first" || mode == "supervisor-first" {
				runStableCutController(t, "supervision-"+mode, "")
				return
			}
			dir := t.TempDir()
			i := supervisorLiveIntent(t)
			data, _ := storage.EncodePropertyIntent(i)
			owner, err := bindBootOwner(readNativeBoot)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "peer-before-launch" || mode == "foreign-handshake" {
				r, w, _ := os.Pipe()
				sr, sw, _ := os.Pipe()
				defer r.Close()
				defer w.Close()
				defer sr.Close()
				defer sw.Close()
				c := exec.Command(os.Args[0], supervisorFixtureArgument, "normal", dir)
				c.ExtraFiles = []*os.File{r, sw}
				if c.Start() != nil {
					t.Fatal("owned child start")
				}
				r.Close()
				sw.Close()
				token := [16]byte{7}
				if writeSupervisorRequest(w, token, owner.identity, data) != nil || readSupervisorFrame(sr, 1, token, owner.identity) != nil {
					t.Fatal("actual ready")
				}
				if mode == "foreign-handshake" {
					f := supervisorFrame(2, [16]byte{8}, owner.identity)
					w.Write(f[:])
				}
				w.Close()
				if c.Wait() == nil {
					t.Fatal("peer loss/foreign handshake accepted")
				}
				if _, e := os.Stat(filepath.Join(dir, "launched")); !errors.Is(e, os.ErrNotExist) {
					t.Fatal("denied handshake launched fixture")
				}
				return
			}
			if mode == "ready-success" || mode == "residual-descendant-denied" {
				if e := exchangePropertySupervisor(context.Background(), i, data, owner, func(c *exec.Cmd) {
					m := "normal"
					if mode == "residual-descendant-denied" {
						m = "residual"
					}
					c.Args = []string{os.Args[0], supervisorFixtureArgument, m, dir}
				}); (e == nil) != (mode == "ready-success") {
					t.Fatal("actual reaper completion classification", e)
				}
				if _, e := os.Stat(filepath.Join(dir, "launched")); e != nil {
					t.Fatal("fixture consumer was not executed")
				}
				if mode == "residual-descendant-denied" {
					assertProbeStopped(t, fixturePID(t, filepath.Join(dir, "child")))
				}
				return
			}
			done := make(chan error, 1)
			var parent *exec.Cmd
			joined := false
			var joinEnd time.Time
			joinTimer := func() *time.Timer {
				if joinEnd.IsZero() {
					joinEnd = time.Now().Add(12 * time.Second)
				}
				return time.NewTimer(max(0, time.Until(joinEnd)))
			}
			if mode == "owner-death" {
				parent = exec.Command(os.Args[0], "-test.run=^TestNativeSupervisedOwner$", "--", dir)
				parent.Env = os.Environ()
				if parent.Start() != nil {
					t.Fatal("original helper fixture")
				}
				go func() { done <- parent.Wait() }()
			} else {
				go func() {
					done <- exchangePropertySupervisor(context.Background(), i, data, owner, func(c *exec.Cmd) {
						m := "escaped"
						if mode == "normal-escaped" {
							m = mode
						}
						c.Args = []string{os.Args[0], supervisorFixtureArgument, m, dir}
					})
				}()
			}
			joinOriginal := func() {
				if mode == "normal-escaped" {
					for _, name := range []string{"release", "parent-release"} {
						if os.WriteFile(filepath.Join(dir, name), nil, 0600) != nil {
							t.Error("owned fixture release failed")
						}
					}
				}
				if !joined {
					if parent != nil {
						// This original Go Process serializes Signal with its sole
						// Wait; no observed PID can construct this authority.
						if err := parent.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
							t.Error("original owner fixture stop", err)
						}
					}
					timer := joinTimer()
					defer timer.Stop()
					select {
					case <-done:
						joined = true
					case <-timer.C:
						t.Error("original fixture join unknown; retain guest cleanup debt")
					}
				}
			}
			t.Cleanup(joinOriginal)
			probeFile := "probe"
			if mode == "normal-escaped" {
				probeFile = "parent"
			}
			probe := recoveryInspect(t, fixturePID(t, filepath.Join(dir, probeFile)))
			child := recoveryInspect(t, fixturePID(t, filepath.Join(dir, "child")))
			guard := recoveryInspect(t, probe.PPID)
			supervisor := recoveryInspect(t, guard.PPID)
			if !probe.Found || !child.Found || !guard.Found || !supervisor.Found || supervisor.Reaper != supervisor.PID || supervisor.ReaperFlags != 1 || guard.Reaper != guard.PID || guard.Descendants < 2 || child.PGID == probe.PGID {
				t.Fatal("actual isolated supervisor/reaper/escaped lineage")
			}
			t.Cleanup(func() {
				joinOriginal()
				for _, p := range []recoveryProcess{supervisor, guard, probe, child} {
					assertProbeStopped(t, p.PID)
				}
			})
			if mode == "normal-escaped" {
				if os.WriteFile(filepath.Join(dir, "release"), nil, 0600) != nil || os.WriteFile(filepath.Join(dir, "parent-release"), nil, 0600) != nil {
					t.Fatal("owned child release")
				}
			}
			if mode == "owner-death" {
				if err := parent.Process.Kill(); err != nil {
					t.Fatal("original owner fixture stop", err)
				}
			}
			timer := joinTimer()
			defer timer.Stop()
			select {
			case e := <-done:
				joined = true
				if (e == nil) != (mode == "normal-escaped") {
					t.Fatal("actual supervisor completion differs", e)
				}
			case <-timer.C:
				t.Fatal("owned original consumer did not join")
			}
			// When the owner dies the independent supervisor keeps its bounded duties.
			until := time.Now().Add(7 * time.Second)
			for time.Now().Before(until) {
				p := recoveryInspect(t, supervisor.PID)
				if !recoverySame(supervisor, p) || p.Zombie {
					break
				}
				time.Sleep(20 * time.Millisecond)
			}
			for _, p := range []recoveryProcess{supervisor, guard, probe, child} {
				assertProbeStopped(t, p.PID)
			}
		}) {
			return // A denied cut cannot be followed by more native work.
		}
	}
	if !t.Failed() {
		fmt.Println("SUPERVISOR_RESULT before=pass")
	}
}
func TestNativeSupervisorBootAfter(t *testing.T) {
	recoveryOptIn(t)
	before, err := os.ReadFile(".tools/supervisor-boot.bin")
	if err != nil || len(before) != 16 {
		t.Fatal("owned pre-reboot native identity")
	}
	after, err := readNativeBoot()
	if err != nil || string(before) == string(after[:]) {
		t.Fatal("real reboot did not change kernel identity")
	}
	if os.Remove(".tools/supervisor-boot.bin") != nil {
		t.Fatal("owned boot witness teardown")
	}
	fmt.Println("SUPERVISOR_RESULT after=pass")
}

func TestNativeSupervisorPropertyControls(t *testing.T) {
	recoveryOptIn(t)
	f := recoverySetup(t)
	source, err := NewPoolPropertySource()
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(context.Background(), 120*time.Second)
	defer stop()
	nativePropertyControl(t, ctx, source, f.Policy.PoolGUID, f.Policy.PoolName)
	t.Run("fixture-teardown", func(t *testing.T) {
		for _, pool := range []struct{ name, guid string }{{f.Policy.PoolName, f.Policy.PoolGUID}, {f.MetadataName, f.MetadataGUID}} {
			if strings.TrimSpace(recoveryCommand(t, "/sbin/zpool", "get", "-H", "-p", "-o", "value", "guid", pool.name)) != pool.guid {
				t.Fatal("owned retained-control pool identity")
			}
			recoveryCommand(t, "/sbin/zpool", "destroy", pool.name)
		}
		if os.RemoveAll(recoveryRoot) != nil {
			t.Fatal("owned retained-control fixture removal")
		}
	})
	if !t.Failed() {
		fmt.Println("SUPERVISOR_CONTROLS_RESULT pass")
	}
}

// These cases consume the actual original private channel and actual cmd.Wait.
// A completed frame alone must never create a receipt for the shared owner.
func TestNativeOwnedSupervisorAuthorizationAndWait(t *testing.T) {
	recoveryOptIn(t)
	for _, mode := range []string{"normal", "slow-authorization", "cancel-at-ready", "revoked-at-ready", "start-failure", "ready-failure", "completion-without-wait"} {
		if !t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			intent := supervisorLiveIntent(t)
			encoded, err := storage.EncodePropertyIntent(intent)
			if err != nil {
				t.Fatal(err)
			}
			owner, err := bindBootOwner(readNativeBoot)
			if err != nil {
				t.Fatal(err)
			}
			var token [16]byte
			if err = allocatePropertySupervisor(&token); err != nil {
				t.Fatal(err)
			}
			calls := 0
			ctx, cancelParent := context.WithCancel(context.Background())
			defer cancelParent()
			if mode == "completion-without-wait" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 2*time.Second)
				defer cancel()
			}
			completion, err := completeOwnedPropertySupervisor(ctx, intent, encoded, owner, token, func(phase context.Context) error {
				calls++
				if mode == "slow-authorization" {
					select {
					case <-time.After(11 * time.Second):
					case <-phase.Done():
						return phase.Err()
					}
				}
				if mode == "cancel-at-ready" {
					cancelParent()
				}
				if mode == "revoked-at-ready" {
					return storage.ErrDenied
				}
				return nil
			}, func(command *exec.Cmd) {
				childMode := "normal"
				if mode == "completion-without-wait" {
					childMode = mode
				}
				command.Args = []string{os.Args[0], supervisorFixtureArgument, childMode, dir}
				if mode == "start-failure" {
					command.Path = filepath.Join(dir, "absent")
				}
				if mode == "ready-failure" {
					command.Args = []string{os.Args[0], supervisorFixtureArgument, "invalid", dir}
				}
			})
			if mode == "completion-without-wait" {
				if _, e := os.Stat(filepath.Join(dir, "completed")); e != nil {
					t.Fatal("completion frame boundary not reached", e)
				}
			}
			if mode == "normal" || mode == "slow-authorization" {
				if err != nil || completion == nil || completion.original != completion || completion.token != token || calls != 1 {
					t.Fatal("original normal completion receipt", err)
				}
			} else if err == nil || completion != nil {
				t.Fatal("failure fabricated original completion", mode, err)
			}
			if (mode == "cancel-at-ready" || mode == "revoked-at-ready") && calls != 1 {
				t.Fatal("denial missed the original authorization boundary")
			}
			if mode == "cancel-at-ready" || mode == "revoked-at-ready" || mode == "start-failure" || mode == "ready-failure" {
				if _, e := os.Stat(filepath.Join(dir, "launched")); !errors.Is(e, os.ErrNotExist) {
					t.Fatal("denied launch had an effect", mode)
				}
			}
		}) {
			return // A denied cut cannot be followed by more native work.
		}
	}
}

func TestNativeOwnedSupervisorRetainsOriginalWait(t *testing.T) {
	recoveryOptIn(t)
	dir := t.TempDir()
	intent := supervisorLiveIntent(t)
	encoded, err := storage.EncodePropertyIntent(intent)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := bindBootOwner(readNativeBoot)
	if err != nil {
		t.Fatal(err)
	}
	var token [16]byte
	if err = allocatePropertySupervisor(&token); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	releaseWait := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releaseWait) }) }
	type result struct {
		completion *supervisorCompletion
		err        error
	}
	done := make(chan result, 1)
	joined := false
	defer func() {
		release()
		cancel()
		if !joined {
			select {
			case <-done:
			case <-time.After(12 * time.Second):
				t.Error("original supervisor join unknown; retain guest cleanup debt")
			}
		}
	}()
	go func() {
		completion, e := completeOwnedPropertySupervisorWait(ctx, intent, encoded, owner, token,
			func(context.Context) error { return nil },
			func(command *exec.Cmd) {
				command.Args = []string{os.Args[0], supervisorFixtureArgument, "completion-before-wait", dir}
			}, func(command *exec.Cmd) error {
				<-releaseWait
				return command.Wait()
			})
		done <- result{completion, e}
	}()
	until := time.Now().Add(3 * time.Second)
	completed := false
	for time.Now().Before(until) {
		if _, e := os.Stat(filepath.Join(dir, "completed")); e == nil {
			completed = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !completed {
		t.Error("original completion frame boundary not reached")
		return
	}
	select {
	case got := <-done:
		joined = true
		t.Fatal("completion returned before original wait", got.err)
	case <-time.After(50 * time.Millisecond):
	}
	release()
	select {
	case got := <-done:
		joined = true
		if got.err != nil || got.completion == nil || got.completion.original != got.completion || got.completion.token != token {
			t.Fatal("original wait did not yield its completion receipt", got.err)
		}
	case <-ctx.Done():
		t.Fatal("original supervisor wait acknowledgment missing")
	}
}
