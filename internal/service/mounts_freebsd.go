// SPDX-License-Identifier: BSD-3-Clause
//go:build freebsd

package service

import (
	"context"

	"github.com/gonz0w/horvium/internal/observation"
	"golang.org/x/sys/unix"
)

// Use the kernel's cached mount table. Do not open or traverse any mount point.
func collectMounts(ctx context.Context) ([]observation.MountRecord, error) {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n <= 0 || n > observation.MaxMountRecords || ctx.Err() != nil {
		return nil, ErrRuntime
	}
	// One spare slot makes growth or a truncated table detectable.
	buf := make([]unix.Statfs_t, n+1)
	count, err := unix.Getfsstat(buf, unix.MNT_NOWAIT)
	if err != nil || count != n {
		return nil, ErrRuntime
	}
	records := make([]observation.MountRecord, n)
	for i := range records {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		fs := &buf[i]
		r := observation.MountRecord{FSID: fs.Fsid.Val, Type: unix.ByteSliceToString(fs.Fstypename[:]), Path: unix.ByteSliceToString(fs.Mntonname[:]), ReadOnly: fs.Flags&unix.MNT_RDONLY != 0}
		if r.Type == "zfs" || r.Type == "nullfs" {
			r.Source = unix.ByteSliceToString(fs.Mntfromname[:])
			if len(r.Source) >= len(fs.Mntfromname)-1 {
				return nil, ErrRuntime
			}
		}
		if len(r.Path) >= len(fs.Mntonname)-1 {
			return nil, ErrRuntime
		}
		records[i] = r
	}
	return records, nil
}
