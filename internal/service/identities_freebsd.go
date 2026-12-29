// SPDX-License-Identifier: BSD-3-Clause
//go:build freebsd

package service

import (
	"context"
	"io"
	"os"

	"github.com/gonz0w/horvium/internal/sharing"
	"golang.org/x/sys/unix"
)

// Only Serve's unprivileged collector reads these public records. No path
// comes from the request or from the account data.
func collectLocalIdentities(ctx context.Context) (sharing.LocalDirectory, error) {
	const flags = unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_CLOEXEC
	dir, err := unix.Open("/etc", flags|unix.O_DIRECTORY, 0)
	if err != nil {
		return sharing.LocalDirectory{}, ErrRuntime
	}
	defer unix.Close(dir)
	var st unix.Stat_t
	if unix.Fstat(dir, &st) != nil || st.Uid != 0 || st.Mode&0022 != 0 {
		return sharing.LocalDirectory{}, ErrRuntime
	}
	return localDirectory(ctx, func(name string) (string, error) {
		fd, err := unix.Openat(dir, name, flags|unix.O_NONBLOCK, 0)
		if err != nil {
			return "", ErrRuntime
		}
		f := os.NewFile(uintptr(fd), name)
		defer f.Close()
		var before, after unix.Stat_t
		if unix.Fstat(fd, &before) != nil || before.Mode&unix.S_IFMT != unix.S_IFREG ||
			before.Uid != 0 || before.Nlink != 1 || before.Mode&0022 != 0 || before.Mode&0004 == 0 ||
			before.Size <= 0 || before.Size > sharing.LocalFileLimit {
			return "", ErrRuntime
		}
		data, err := io.ReadAll(io.LimitReader(f, sharing.LocalFileLimit+1))
		if err != nil || int64(len(data)) != before.Size || unix.Fstat(fd, &after) != nil ||
			after.Size != before.Size || before.Ctim != after.Ctim || before.Mtim != after.Mtim {
			return "", ErrRuntime
		}
		return string(data), nil
	})
}
