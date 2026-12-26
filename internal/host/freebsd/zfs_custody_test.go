//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

func zfsCopySetup(t *testing.T) (string, string, []byte, string) {
	t.Helper()
	parent := t.TempDir()
	source := []byte("admitted fixture executable")
	if err := os.WriteFile(filepath.Join(parent, "source.test"), source, 0700); err != nil {
		t.Fatal(err)
	}
	return parent, "source.test", source, fmt.Sprintf("%x", sha256.Sum256(source))
}

func TestZFSCopyCustody(t *testing.T) {
	parent, source, data, digest := zfsCopySetup(t)
	want := errors.New("child failed")
	called := 0
	err := withZFSCopy(t.Context(), parent, source, "helper.test", digest, func() error {
		called++
		got, err := os.ReadFile(filepath.Join(parent, "helper.test"))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatal("helper bytes", err)
		}
		info, err := os.Lstat(filepath.Join(parent, "helper.test"))
		if err != nil || info.Mode().Perm() != 0700 || !info.Mode().IsRegular() {
			t.Fatal("helper mode", err)
		}
		return want
	})
	if called != 1 || !errors.Is(err, want) {
		t.Fatal("callback failure lost", called, err)
	}
	if _, err := os.Lstat(filepath.Join(parent, "helper.test")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("owned helper remains", err)
	}
	got, err := os.ReadFile(filepath.Join(parent, source))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal("source changed", err)
	}
}

func TestZFSCopyRefusesUnsafeInputs(t *testing.T) {
	for _, kind := range []string{"existing", "symlink", "source-writable", "source-hardlink", "digest", "name", "cancelled", "nil"} {
		t.Run(kind, func(t *testing.T) {
			parent, source, _, digest := zfsCopySetup(t)
			helper := filepath.Join(parent, "helper.test")
			ctx := t.Context()
			run := func() error { t.Fatal("unsafe callback"); return nil }
			switch kind {
			case "existing":
				if err := os.WriteFile(helper, []byte("other owner"), 0700); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				if err := os.Symlink(filepath.Join(parent, source), helper); err != nil {
					t.Fatal(err)
				}
			case "source-writable":
				if err := os.Chmod(filepath.Join(parent, source), 0777); err != nil {
					t.Fatal(err)
				}
			case "source-hardlink":
				if err := os.Link(filepath.Join(parent, source), filepath.Join(parent, "alias")); err != nil {
					t.Fatal(err)
				}
			case "digest":
				digest = "bad"
			case "name":
				source = "../source.test"
			case "cancelled":
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				cancel()
			case "nil":
				run = nil
			}
			if err := withZFSCopy(ctx, parent, source, "helper.test", digest, run); err == nil {
				t.Fatal("accepted unsafe input")
			}
			if kind == "existing" {
				got, err := os.ReadFile(helper)
				if err != nil || string(got) != "other owner" {
					t.Fatal("replaced existing helper", err)
				}
			}
		})
	}
}

func TestZFSCopyReportsChangedFiles(t *testing.T) {
	for _, kind := range []string{"helper-bytes", "helper-replaced", "source"} {
		t.Run(kind, func(t *testing.T) {
			parent, source, _, digest := zfsCopySetup(t)
			helper := filepath.Join(parent, "helper.test")
			err := withZFSCopy(t.Context(), parent, source, "helper.test", digest, func() error {
				name := helper
				if kind == "source" {
					name = filepath.Join(parent, source)
				}
				if kind == "helper-replaced" {
					if err := os.Rename(helper, helper+".old"); err != nil {
						return err
					}
				}
				return os.WriteFile(name, []byte("replacement"), 0700)
			})
			if err == nil {
				t.Fatal("missed mutation")
			}
			_, statErr := os.Lstat(helper)
			if kind == "helper-replaced" {
				if statErr != nil {
					t.Fatal("removed replacement", statErr)
				}
			} else if !errors.Is(statErr, os.ErrNotExist) {
				t.Fatal("owned helper retained", statErr)
			}
		})
	}
}

func TestZFSCopyGoexitReportsCleanupFailure(t *testing.T) {
	parent, source, _, digest := zfsCopySetup(t)
	done := make(chan any, 1)
	go func() {
		defer func() { done <- recover() }()
		_ = withZFSCopy(context.Background(), parent, source, "helper.test", digest, func() error {
			if err := os.WriteFile(filepath.Join(parent, "helper.test"), []byte("changed"), 0700); err != nil {
				panic(err)
			}
			runtime.Goexit()
			return nil
		})
	}()
	if panicValue := <-done; panicValue == nil {
		t.Fatal("Goexit hid cleanup failure")
	}
	if _, err := os.Lstat(filepath.Join(parent, "helper.test")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("owned helper remains", err)
	}
}

func TestZFSFilesRejectChangedCustody(t *testing.T) {
	for _, kind := range []string{"helper", "source", "installed", "control", "candidate", "same-byte-helper-replacement", "candidate-mode"} {
		t.Run(kind, func(t *testing.T) {
			parent, installed, script := tupleScriptSetup(t)
			binary := []byte("fixture executable")
			if err := os.WriteFile(filepath.Join(parent, "source.test"), binary, 0700); err != nil {
				t.Fatal(err)
			}
			digest := fmt.Sprintf("%x", sha256.Sum256(binary))
			pins := tupleTestPins(script)
			checked := false
			_ = withZFSCopy(t.Context(), parent, "source.test", "helper.test", digest, func() error {
				return withTupleScriptsPins(t.Context(), parent, installed, pins, func(control, candidate string) error {
					inspect := func() (string, error) { return "kernel-and-loader", nil }
					before, err := zfsFilesIdentity(parent, "source.test", "helper.test", installed, pins, inspect)
					if err != nil {
						return err
					}
					file := filepath.Join(parent, "helper.test")
					switch kind {
					case "source":
						file = filepath.Join(parent, "source.test")
					case "installed":
						file = installed
					case "control":
						file = control
					case "candidate", "candidate-mode":
						file = candidate
					}
					if kind == "same-byte-helper-replacement" {
						if err := os.Rename(file, file+".old"); err != nil {
							return err
						}
						if err := os.WriteFile(file, binary, 0700); err != nil {
							return err
						}
					} else if kind == "candidate-mode" {
						if err := os.Chmod(file, 0777); err != nil {
							return err
						}
					} else if err := os.WriteFile(file, []byte("changed"), 0700); err != nil {
						return err
					}
					after, err := zfsFilesIdentity(parent, "source.test", "helper.test", installed, pins, inspect)
					if err == nil && after == before {
						t.Fatal("custody mutation hidden", kind)
					}
					checked = true
					return nil
				})
			})
			if !checked {
				t.Fatal("mutation check not reached")
			}
		})
	}
}

func TestZFSFilesIdentity(t *testing.T) {
	parent, installed, source := tupleScriptSetup(t)
	binary := []byte("fixture executable")
	if err := os.WriteFile(filepath.Join(parent, "source.test"), binary, 0700); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(binary))
	pins := tupleTestPins(source)
	err := withZFSCopy(t.Context(), parent, "source.test", "helper.test", digest, func() error {
		return withTupleScriptsPins(t.Context(), parent, installed, pins, func(_, _ string) error {
			inspect := func() (string, error) { return "kernel-and-loader", nil }
			identity, err := zfsFilesIdentity(parent, "source.test", "helper.test", installed, pins, inspect)
			if err != nil || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(identity) {
				t.Fatal(identity, err)
			}
			next, err := zfsFilesIdentity(parent, "source.test", "helper.test", installed, pins, inspect)
			if err != nil || next != identity {
				t.Fatal("unstable identity", err)
			}
			changed, err := zfsFilesIdentity(parent, "source.test", "helper.test", installed, pins, func() (string, error) { return "changed-loader", nil })
			if err != nil || changed == identity {
				t.Fatal("loader drift missed", err)
			}
			if _, err := zfsFilesIdentity(parent, "source.test", "helper.test", installed, pins, func() (string, error) { return "", errors.New("bad kernel") }); err == nil {
				t.Fatal("inspection failure hidden")
			}
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}
