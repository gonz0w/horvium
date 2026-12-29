// SPDX-License-Identifier: BSD-3-Clause
//go:build freebsd

package service

import (
	"context"
	"io"
	"os"
	"runtime"
	"strings"
	"unsafe"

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
	empty, acl, err := inspectContents(capability == 1, func() ([]rootACE, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return readRootACL(int(held.Fd()))
	}, func() (bool, error) {
		names, e := held.Readdirnames(1)
		if e == io.EOF && len(names) == 0 {
			return true, nil
		}
		if e != nil || len(names) != 1 {
			return false, errRootRead
		}
		return false, nil
	})
	if err != nil {
		return rootFacts{}, err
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
	return rootFacts{uid: before.Uid, gid: before.Gid, empty: empty, nfs4: capability == 1, acl: acl}, nil
}

// Same fixed FreeBSD ABI as the private storage state reader, but only
// ACL_TYPE_NFS4 and only on the directory held by this inspection.
func readRootACL(fd int) ([]rootACE, error) {
	const nfs4 = 4
	var acl struct {
		Max, Count uint32
		Spare      [4]int32
		Entries    [maxRootEntries]rootACE
	}
	acl.Max = maxRootEntries
	_, _, errno := unix.Syscall(unix.SYS___ACL_GET_FD, uintptr(fd), nfs4, uintptr(unsafe.Pointer(&acl)))
	runtime.KeepAlive(&acl)
	if errno != 0 || acl.Max != maxRootEntries || acl.Count == 0 || acl.Count > maxRootEntries || acl.Spare != [4]int32{} {
		return nil, errRootACL
	}
	return acl.Entries[:acl.Count], nil
}
