// SPDX-License-Identifier: BSD-3-Clause
//go:build freebsd

package service

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/gonz0w/horvium/internal/observation"
	"golang.org/x/sys/unix"
)

// Every component is opened relative to the last held directory. The target
// comes from the validated mount table, never a path in an HTTP request.
func openShareRoot(ctx context.Context, mount string) (*os.File, error) {
	const flags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_CLOEXEC | unix.O_NONBLOCK
	fd, err := unix.Open("/", flags, 0)
	if err != nil {
		return nil, errRootRead
	}
	for component := range strings.SplitSeq(strings.TrimPrefix(mount, "/"), "/") {
		if ctx.Err() != nil || component == "" || component == "." || component == ".." || component == ".zfs" {
			_ = unix.Close(fd)
			return nil, errRootRead
		}
		next, e := unix.Openat(fd, component, flags, 0)
		_ = unix.Close(fd)
		if e != nil {
			return nil, errRootRead
		}
		fd = next
	}
	return os.NewFile(uintptr(fd), "share-root"), nil
}

func shareRootStat(f *os.File, target observation.MountRecord) (unix.Stat_t, error) {
	var fs unix.Statfs_t
	var st unix.Stat_t
	fd := int(f.Fd())
	if unix.Fstatfs(fd, &fs) != nil || fs.Fsid.Val != target.FSID ||
		fs.Flags&unix.MNT_RDONLY != 0 || unix.ByteSliceToString(fs.Fstypename[:]) != "zfs" ||
		unix.ByteSliceToString(fs.Mntfromname[:]) != target.Source ||
		unix.ByteSliceToString(fs.Mntonname[:]) != target.Path ||
		unix.Fstat(fd, &st) != nil || st.Mode&unix.S_IFMT != unix.S_IFDIR {
		return unix.Stat_t{}, errRootRead
	}
	return st, nil
}

// Ignore access time, which may change as a result of the directory read.
func sameShareRoot(a, b unix.Stat_t) bool {
	return a.Dev == b.Dev && a.Ino == b.Ino && a.Gen == b.Gen && a.Ctim == b.Ctim && a.Mtim == b.Mtim && a.Mode == b.Mode && a.Uid == b.Uid && a.Gid == b.Gid
}

func readShareRoot(ctx context.Context, target observation.MountRecord) (rootFacts, error) {
	held, err := openShareRoot(ctx, target.Path)
	if err != nil {
		return rootFacts{}, err
	}
	defer held.Close()
	before, err := shareRootStat(held, target)
	if err != nil {
		return rootFacts{}, err
	}
	capability, err := unix.Fpathconf(int(held.Fd()), 64) // FreeBSD _PC_ACL_NFS4
	if err != nil || (capability != 0 && capability != 1) || ctx.Err() != nil {
		return rootFacts{}, errRootRead
	}
	names, err := held.Readdirnames(1)
	empty := err == io.EOF && len(names) == 0
	if !empty && (err != nil || len(names) != 1) {
		return rootFacts{}, errRootRead
	}
	// Prove the original path still resolves to the object held across the read.
	reopened, err := openShareRoot(ctx, target.Path)
	if err != nil {
		return rootFacts{}, err
	}
	defer reopened.Close()
	current, err := shareRootStat(reopened, target)
	if err != nil || !sameShareRoot(before, current) {
		return rootFacts{}, errRootRead
	}
	after, err := shareRootStat(held, target)
	if err != nil || !sameShareRoot(before, after) {
		return rootFacts{}, errRootRead
	}
	return rootFacts{uid: before.Uid, gid: before.Gid, empty: empty, nfs4: capability == 1}, nil
}
