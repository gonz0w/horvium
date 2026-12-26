//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

func zfsFileName(name string) bool {
	return name != "." && name != "" && filepath.Base(name) == name && filepath.Clean(name) == name
}

func zfsSingleFile(info os.FileInfo) bool {
	s, ok := info.Sys().(*syscall.Stat_t)
	return ok && s.Nlink == 1
}

func zfsReadBinary(root *os.Root, name string, private bool) (data []byte, info os.FileInfo, result error) {
	if !zfsFileName(name) {
		return nil, nil, errTupleScripts
	}
	info, err := root.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !tupleOwned(info, private, false) || !zfsSingleFile(info) || info.Size() <= 0 || info.Size() > 64<<20 {
		return nil, nil, errTupleScripts
	}
	file, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, nil, err
	}
	defer func() { result = errors.Join(result, file.Close()) }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, nil, errors.Join(errTupleScripts, err)
	}
	data, err = io.ReadAll(io.LimitReader(file, (64<<20)+1))
	after, statErr := file.Stat()
	named, nameErr := root.Lstat(name)
	if err != nil || statErr != nil || nameErr != nil || int64(len(data)) != info.Size() ||
		!os.SameFile(info, after) || !os.SameFile(info, named) || !zfsSingleFile(after) ||
		after.Mode() != info.Mode() || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
		return nil, nil, errors.Join(errTupleScripts, err, statErr, nameErr)
	}
	return data, info, nil
}

// A parent owns the exclusive helper copy through every child wait. A callback
// must return errors so they join cleanup failures. Goexit and panic retain the
// existing tuple-custody rule that cleanup failure cannot disappear in a defer.
func withZFSCopy(ctx context.Context, parent, sourceName, helperName, digest string, run func() error) (result error) {
	if ctx == nil || run == nil || !zfsFileName(sourceName) || !zfsFileName(helperName) || sourceName == helperName {
		return errTupleScripts
	}
	expected, err := hex.DecodeString(digest)
	if err != nil || len(expected) != sha256.Size || fmt.Sprintf("%x", expected) != digest {
		return errTupleScripts
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := tupleCleanPath(parent); err != nil {
		return err
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, root.Close()) }()
	parentInfo, err := root.Stat(".")
	if err != nil || !tupleOwned(parentInfo, false, true) {
		return errors.Join(errTupleScripts, err)
	}
	source, sourceInfo, err := zfsReadBinary(root, sourceName, false)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(source)) != digest {
		return errors.Join(errTupleScripts, err)
	}
	file, err := root.OpenFile(helperName, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0700)
	if err != nil {
		return err
	}
	helperInfo, statErr := file.Stat()
	started, returned := false, false
	defer func() {
		var cleanup error
		if err := tupleCleanPath(parent); err != nil {
			cleanup = errors.Join(cleanup, err)
		}
		if named, err := os.Lstat(parent); err != nil || !os.SameFile(parentInfo, named) {
			cleanup = errors.Join(cleanup, errTupleScripts, err)
		}
		data, current, err := zfsReadBinary(root, sourceName, false)
		if err != nil || !os.SameFile(sourceInfo, current) || fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
			cleanup = errors.Join(cleanup, errTupleScripts, err)
		}
		data, current, err = zfsReadBinary(root, helperName, true)
		if err != nil || helperInfo == nil || !os.SameFile(helperInfo, current) || fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
			cleanup = errors.Join(cleanup, errTupleScripts, err)
		}
		if named, err := root.Lstat(helperName); err == nil && helperInfo != nil && os.SameFile(helperInfo, named) {
			cleanup = errors.Join(cleanup, root.Remove(helperName))
			if _, err := root.Lstat(helperName); !errors.Is(err, os.ErrNotExist) {
				cleanup = errors.Join(cleanup, errTupleScripts, err)
			}
		} else {
			cleanup = errors.Join(cleanup, errTupleScripts, err)
		}
		if started && !returned && cleanup != nil {
			panic(cleanup)
		}
		result = errors.Join(result, cleanup)
	}()
	if statErr != nil {
		return errors.Join(statErr, file.Close())
	}
	n, writeErr := file.Write(source)
	if n != len(source) {
		writeErr = errors.Join(writeErr, io.ErrShortWrite)
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	data, current, err := zfsReadBinary(root, helperName, true)
	if err != nil || !os.SameFile(helperInfo, current) || fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
		return errors.Join(errTupleScripts, err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	started = true
	result = run()
	returned = true
	return errors.Join(result, ctx.Err())
}

// The digest binds file identity as well as content, including loader/kernel
// observations supplied by the native inspector. Every child recomputes it.
func zfsFilesIdentity(parent, sourceName, helperName, installed string, pins tupleScriptPins, inspect func() (string, error)) (identity string, result error) {
	if inspect == nil {
		return "", errTupleScripts
	}
	for _, path := range []string{parent, installed, filepath.Join(parent, "tuple-control"), filepath.Join(parent, "tuple-candidate")} {
		if err := tupleCleanPath(path); err != nil {
			return "", err
		}
	}
	root, err := os.OpenRoot(parent)
	if err != nil {
		return "", err
	}
	defer func() {
		result = errors.Join(result, root.Close())
		if result != nil {
			identity = ""
		}
	}()
	sourceRoot, err := os.OpenRoot(filepath.Dir(installed))
	if err != nil {
		return "", err
	}
	defer func() {
		result = errors.Join(result, sourceRoot.Close())
		if result != nil {
			identity = ""
		}
	}()
	hash := sha256.New()
	add := func(name string, info os.FileInfo, data []byte) error {
		stat, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return errTupleScripts
		}
		size := info.Size()
		if info.IsDir() {
			size = 0
		}
		fmt.Fprintf(hash, "%q %d %d %d %d %d %d %x\n", name, stat.Dev, stat.Ino, stat.Uid, stat.Gid, info.Mode(), size, sha256.Sum256(data))
		return nil
	}
	for _, name := range []string{".", "tuple-control", "tuple-candidate"} {
		info, err := root.Lstat(name)
		if err != nil || !tupleOwned(info, name != ".", true) {
			return "", errors.Join(errTupleScripts, err)
		}
		if err := add(name, info, nil); err != nil {
			return "", err
		}
	}
	installedParent, err := sourceRoot.Stat(".")
	if err != nil || !tupleOwned(installedParent, false, true) {
		return "", errors.Join(errTupleScripts, err)
	}
	if err := add("installed-parent", installedParent, nil); err != nil {
		return "", err
	}
	var binaryHash [32]byte
	for i, name := range []string{sourceName, helperName} {
		data, info, err := zfsReadBinary(root, name, i == 1)
		if err != nil {
			return "", err
		}
		digest := sha256.Sum256(data)
		if i == 0 {
			binaryHash = digest
		} else if digest != binaryHash {
			return "", errTupleScripts
		}
		if err := add(name, info, data); err != nil {
			return "", err
		}
	}
	for i, name := range []string{filepath.Base(installed), "tuple-control/freebsd-version", "tuple-candidate/freebsd-version"} {
		selected := root
		if i == 0 {
			selected = sourceRoot
		}
		data, info, err := tupleRead(selected, name, i > 0)
		want := pins.source
		if i == 2 {
			want = pins.candidate
		}
		if err != nil || !zfsSingleFile(info) || fmt.Sprintf("%x", sha256.Sum256(data)) != want {
			return "", errors.Join(errTupleScripts, err)
		}
		if err := add(name, info, data); err != nil {
			return "", err
		}
	}
	native, err := inspect()
	if err != nil || native == "" {
		return "", errors.Join(errTupleScripts, err)
	}
	fmt.Fprintf(hash, "%q\n", native)
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}
