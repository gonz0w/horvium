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
	"runtime"
	"strings"
	"testing"
	"time"
)

func tupleTestPins(source []byte) tupleScriptPins {
	candidate := bytes.Replace(source, []byte("what -qs"), []byte(tupleSearchCommand), 1)
	return tupleScriptPins{fmt.Sprintf("%x", sha256.Sum256(source)), fmt.Sprintf("%x", sha256.Sum256(candidate))}
}

func TestTupleScriptsTransform(t *testing.T) {
	source := []byte("#!/bin/sh\n# preserved notice\nwhat -qs \"${dir}/${kernel}\" | sed -n 'p'\n")
	pins := tupleTestPins(source)
	got, err := tupleScriptCandidate(source, pins)
	want := bytes.Replace(source, []byte("what -qs"), []byte(tupleSearchCommand), 1)
	if err != nil || !bytes.Equal(got, want) || !bytes.HasSuffix(got, []byte(" \"${dir}/${kernel}\" | sed -n 'p'\n")) {
		t.Fatalf("transformation %q %v", got, err)
	}
	for _, item := range []struct {
		name   string
		source []byte
		pins   tupleScriptPins
	}{
		{"wrong-source", source, tupleScriptPins{strings.Repeat("0", 64), pins.candidate}},
		{"wrong-candidate", source, tupleScriptPins{pins.source, strings.Repeat("0", 64)}},
		{"missing", []byte("#!/bin/sh\n"), tupleTestPins([]byte("#!/bin/sh\n"))},
		{"duplicate", append(append([]byte{}, source...), source...), tupleTestPins(append(append([]byte{}, source...), source...))},
		{"unquoted", []byte("what -qs ${kernel}\n"), tupleTestPins([]byte("what -qs ${kernel}\n"))},
		{"altered-suffix", bytes.Replace(source, []byte("${kernel}"), []byte("other"), 1), pins},
	} {
		t.Run(item.name, func(t *testing.T) {
			if output, err := tupleScriptCandidate(item.source, item.pins); err == nil || output != nil {
				t.Fatalf("accepted %q %v", output, err)
			}
		})
	}
	if tupleScriptSHA != "99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571" || tupleCandidateSHA != "01a765e9f1f2bb1210b459bdd640b3e05c197d72ed9ecdc5e71162d3f4cbf33e" {
		t.Fatal("pins changed")
	}
}

func TestTupleScriptsLifecycle(t *testing.T) {
	parent, installed, source := tupleScriptSetup(t)
	called := false
	err := withTupleScriptsPins(context.Background(), parent, installed, tupleTestPins(source), func(control, candidate string) error {
		called = true
		if filepath.Base(control) != "freebsd-version" || filepath.Base(candidate) != "freebsd-version" || filepath.Dir(control) == filepath.Dir(candidate) {
			return errors.New("bad paths")
		}
		for _, path := range []string{control, candidate} {
			file, err := os.Lstat(path)
			if err != nil {
				return err
			}
			dir, err := os.Lstat(filepath.Dir(path))
			if err != nil {
				return err
			}
			if file.Mode().Perm() != 0700 || dir.Mode().Perm() != 0700 {
				return errors.New("unsafe private mode")
			}
		}
		got, err := os.ReadFile(control)
		if err != nil {
			return err
		}
		if !bytes.Equal(got, source) {
			return errors.New("changed control")
		}
		got, err = os.ReadFile(candidate)
		if err != nil {
			return err
		}
		want := bytes.Replace(source, []byte("what -qs"), []byte(tupleSearchCommand), 1)
		if !bytes.Equal(got, want) {
			return errors.New("bad candidate")
		}
		return nil
	})
	if err != nil || !called {
		t.Fatalf("run %t %v", called, err)
	}
	tupleScriptsGone(t, parent)
	original, err := os.ReadFile(installed)
	if err != nil || !bytes.Equal(original, source) {
		t.Fatal("installed file changed")
	}
}

func TestTupleScriptsFailures(t *testing.T) {
	for _, mode := range []string{"callback", "cancel", "source-drift", "copy-drift", "replace-copy", "mode-drift", "unexpected-file"} {
		t.Run(mode, func(t *testing.T) {
			parent, installed, source := tupleScriptSetup(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			fault := errors.New("callback failed")
			err := withTupleScriptsPins(ctx, parent, installed, tupleTestPins(source), func(control, candidate string) error {
				switch mode {
				case "callback":
					return fault
				case "cancel":
					cancel()
				case "source-drift":
					return os.WriteFile(installed, []byte("changed"), 0700)
				case "copy-drift":
					return os.WriteFile(control, []byte("changed"), 0700)
				case "replace-copy":
					if err := os.Remove(candidate); err != nil {
						return err
					}
					return os.WriteFile(candidate, bytes.Replace(source, []byte("what -qs"), []byte(tupleSearchCommand), 1), 0700)
				case "mode-drift":
					return os.Chmod(candidate, 0755)
				case "unexpected-file":
					return os.WriteFile(filepath.Join(filepath.Dir(control), "unexpected"), []byte("retained"), 0600)
				}
				return nil
			})
			if err == nil {
				t.Fatal("accepted failure")
			}
			if mode == "callback" && !errors.Is(err, fault) {
				t.Fatal("lost callback error")
			}
			if mode == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatal("lost cancellation")
			}
			if mode != "unexpected-file" && mode != "replace-copy" {
				tupleScriptsGone(t, parent)
			}
		})
	}
}

func TestTupleScriptsRejectUnsafe(t *testing.T) {
	for _, mode := range []string{"relative", "unclean", "parent-symlink", "source-symlink", "source-mode", "stale-control", "stale-candidate", "wrong-pin", "cancelled"} {
		t.Run(mode, func(t *testing.T) {
			parent, installed, source := tupleScriptSetup(t)
			pins := tupleTestPins(source)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch mode {
			case "relative":
				parent = "relative"
			case "unclean":
				parent = parent + "/../" + filepath.Base(parent)
			case "parent-symlink":
				link := filepath.Join(filepath.Dir(parent), "link")
				if err := os.Symlink(parent, link); err != nil {
					t.Fatal(err)
				}
				parent = link
			case "source-symlink":
				link := installed + ".link"
				if err := os.Symlink(installed, link); err != nil {
					t.Fatal(err)
				}
				installed = link
			case "source-mode":
				if err := os.Chmod(installed, 0777); err != nil {
					t.Fatal(err)
				}
			case "stale-control":
				if err := os.Mkdir(filepath.Join(parent, "tuple-control"), 0700); err != nil {
					t.Fatal(err)
				}
			case "stale-candidate":
				if err := os.Mkdir(filepath.Join(parent, "tuple-candidate"), 0700); err != nil {
					t.Fatal(err)
				}
			case "wrong-pin":
				pins.source = strings.Repeat("0", 64)
			case "cancelled":
				cancel()
			}
			called := false
			err := withTupleScriptsPins(ctx, parent, installed, pins, func(string, string) error { called = true; return nil })
			if err == nil || called {
				t.Fatalf("unsafe input ran %t %v", called, err)
			}
		})
	}
}

func tupleScriptSetup(t *testing.T) (string, string, []byte) {
	t.Helper()
	root := t.TempDir()
	parent := filepath.Join(root, "scratch")
	if err := os.Mkdir(parent, 0700); err != nil {
		t.Fatal(err)
	}
	installed := filepath.Join(root, "installed")
	source := []byte("#!/bin/sh\n# preserved notice\nwhat -qs \"${dir}/${kernel}\" | sed -n 'p'\n")
	if err := os.WriteFile(installed, source, 0700); err != nil {
		t.Fatal(err)
	}
	return parent, installed, source
}

func tupleScriptsGone(t *testing.T, parent string) {
	t.Helper()
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 0 {
		t.Fatalf("scratch remains %v %v", entries, err)
	}
}

func TestTupleScriptsGoexitCleanup(t *testing.T) {
	for _, failCleanup := range []bool{false, true} {
		parent, installed, source := tupleScriptSetup(t)
		done := make(chan any, 1)
		go func() {
			defer func() { done <- recover() }()
			_ = withTupleScriptsPins(context.Background(), parent, installed, tupleTestPins(source), func(control, candidate string) error {
				if failCleanup {
					if err := os.WriteFile(filepath.Join(filepath.Dir(control), "unexpected"), []byte("retained"), 0600); err != nil {
						panic(err)
					}
				}
				runtime.Goexit()
				return nil
			})
		}()
		select {
		case recovered := <-done:
			if (recovered != nil) != failCleanup {
				t.Fatalf("Goexit cleanup failure %t, recovered %v", failCleanup, recovered)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("Goexit cleanup did not finish")
		}
		if !failCleanup {
			tupleScriptsGone(t, parent)
		}
	}
}
