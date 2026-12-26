//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

const tupleScriptSHA = "99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571"
const tupleCandidateSHA = "01a765e9f1f2bb1210b459bdd640b3e05c197d72ed9ecdc5e71162d3f4cbf33e"
const tupleSearchCommand = `/root/work/.tools/what-differential-native.test "-test.run=^TestWhatScannerChild$" -- tuple 65536`

var errTupleScripts = errors.New("tuple script fixture refused")

type tupleScriptPins struct{ source, candidate string }

func tupleScriptCandidate(source []byte, pins tupleScriptPins) ([]byte, error) {
	if len(source) > 8192 || fmt.Sprintf("%x", sha256.Sum256(source)) != pins.source || bytes.Count(source, []byte("what -qs")) != 1 {
		return nil, errTupleScripts
	}
	index := bytes.Index(source, []byte("what -qs")) + len("what -qs")
	if !bytes.HasPrefix(source[index:], []byte(" \"")) {
		return nil, errTupleScripts
	}
	candidate := bytes.Replace(source, []byte("what -qs"), []byte(tupleSearchCommand), 1)
	if fmt.Sprintf("%x", sha256.Sum256(candidate)) != pins.candidate {
		return nil, errTupleScripts
	}
	return candidate, nil
}

// withTupleScripts creates only disposable fixture copies. The callback must
// return errors so cleanup results can join them. Cleanup failure during a
// callback's Goexit or panic is itself fatal and cannot disappear in a defer.
func withTupleScripts(ctx context.Context, parent, installed string, run func(control, candidate string) error) error {
	return withTupleScriptsPins(ctx, parent, installed, tupleScriptPins{tupleScriptSHA, tupleCandidateSHA}, run)
}

func tupleCleanPath(path string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errTupleScripts
	}
	for current := path; ; current = filepath.Dir(current) {
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errTupleScripts
		}
		if current == filepath.Dir(current) {
			break
		}
	}
	return nil
}

func tupleOwned(info os.FileInfo, private bool, directory bool) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || stat.Uid != uint32(os.Geteuid()) || info.Mode()&(os.ModeSymlink|os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
		return false
	}
	if directory {
		if !info.IsDir() {
			return false
		}
	} else if !info.Mode().IsRegular() {
		return false
	}
	if private {
		return info.Mode().Perm() == 0700
	}
	return info.Mode().Perm()&0022 == 0
}

func tupleRead(root *os.Root, name string, private bool) (data []byte, info os.FileInfo, err error) {
	info, err = root.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !tupleOwned(info, private, false) || info.Size() < 0 || info.Size() > 8192 {
		return nil, nil, errTupleScripts
	}
	file, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			data = nil
		}
	}()
	opened, err := file.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !os.SameFile(info, opened) {
		return nil, nil, errTupleScripts
	}
	data, err = io.ReadAll(io.LimitReader(file, 8193))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) != info.Size() || len(data) > 8192 {
		return nil, nil, errTupleScripts
	}
	return data, info, nil
}

type tupleScriptCopy struct {
	directory, name string
	dir, file       os.FileInfo
	created         bool
	digest          string
}

func withTupleScriptsPins(ctx context.Context, parent, installed string, pins tupleScriptPins, run func(string, string) error) (result error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	if run == nil {
		return errTupleScripts
	}
	if err := tupleCleanPath(parent); err != nil {
		return err
	}
	if err := tupleCleanPath(installed); err != nil {
		return err
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, root.Close()) }()
	parentInfo, err := root.Stat(".")
	if err != nil {
		return err
	}
	if !tupleOwned(parentInfo, false, true) {
		return errTupleScripts
	}
	sourceRoot, err := os.OpenRoot(filepath.Dir(installed))
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, sourceRoot.Close()) }()
	sourceParent, err := sourceRoot.Stat(".")
	if err != nil {
		return err
	}
	source, sourceInfo, err := tupleRead(sourceRoot, filepath.Base(installed), false)
	if err != nil {
		return err
	}
	candidate, err := tupleScriptCandidate(source, pins)
	if err != nil {
		return err
	}
	copies := []tupleScriptCopy{{directory: "tuple-control", name: "tuple-control/freebsd-version", digest: pins.source}, {directory: "tuple-candidate", name: "tuple-candidate/freebsd-version", digest: pins.candidate}}
	callbackStarted, callbackReturned := false, false
	defer func() {
		var cleanup error
		if err := tupleCleanPath(parent); err != nil {
			cleanup = errors.Join(cleanup, err)
		}
		if err := tupleCleanPath(installed); err != nil {
			cleanup = errors.Join(cleanup, err)
		}
		if named, err := os.Lstat(filepath.Dir(installed)); err != nil || !os.SameFile(sourceParent, named) {
			cleanup = errors.Join(cleanup, errTupleScripts, err)
		}
		if named, err := os.Lstat(parent); err != nil || !os.SameFile(parentInfo, named) {
			cleanup = errors.Join(cleanup, errTupleScripts, err)
		}
		current, currentInfo, err := tupleRead(sourceRoot, filepath.Base(installed), false)
		if err != nil || !os.SameFile(sourceInfo, currentInfo) || !bytes.Equal(source, current) {
			cleanup = errors.Join(cleanup, errTupleScripts, err)
		}
		for _, copy := range copies {
			if !copy.created {
				continue
			}
			dir, err := root.Lstat(copy.directory)
			if err != nil || !os.SameFile(copy.dir, dir) || !tupleOwned(dir, true, true) {
				cleanup = errors.Join(cleanup, errTupleScripts, err)
				continue
			}
			if copy.file != nil {
				data, info, err := tupleRead(root, copy.name, true)
				if err != nil || !os.SameFile(copy.file, info) || fmt.Sprintf("%x", sha256.Sum256(data)) != copy.digest {
					cleanup = errors.Join(cleanup, errTupleScripts, err)
				}
				named, err := root.Lstat(copy.name)
				if err == nil && os.SameFile(copy.file, named) {
					cleanup = errors.Join(cleanup, root.Remove(copy.name))
				} else {
					cleanup = errors.Join(cleanup, errTupleScripts, err)
				}
			}
			cleanup = errors.Join(cleanup, root.Remove(copy.directory))
			if _, err := root.Lstat(copy.directory); !errors.Is(err, os.ErrNotExist) {
				cleanup = errors.Join(cleanup, errTupleScripts, err)
			}
		}
		if callbackStarted && !callbackReturned && cleanup != nil {
			panic(cleanup)
		}
		result = errors.Join(result, cleanup)
	}()
	for i, data := range [][]byte{source, candidate} {
		copy := &copies[i]
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := root.Mkdir(copy.directory, 0700); err != nil {
			return err
		}
		copy.created = true
		copy.dir, err = root.Lstat(copy.directory)
		if err != nil {
			return err
		}
		if !tupleOwned(copy.dir, true, true) {
			return errTupleScripts
		}
		file, err := root.OpenFile(copy.name, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0700)
		if err != nil {
			return err
		}
		copy.file, err = file.Stat()
		if err != nil {
			return errors.Join(err, file.Close())
		}
		n, writeErr := file.Write(data)
		if n != len(data) {
			writeErr = errors.Join(writeErr, io.ErrShortWrite)
		}
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return err
		}
	}
	// Reopen both copies before handing paths to the guarded command owner.
	for _, copy := range copies {
		data, info, err := tupleRead(root, copy.name, true)
		if err != nil || !os.SameFile(copy.file, info) || fmt.Sprintf("%x", sha256.Sum256(data)) != copy.digest {
			return errors.Join(errTupleScripts, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	callbackStarted = true
	result = run(filepath.Join(parent, copies[0].name), filepath.Join(parent, copies[1].name))
	callbackReturned = true
	return errors.Join(result, ctx.Err())
}
