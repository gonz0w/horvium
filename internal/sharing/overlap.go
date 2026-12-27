// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
	"strings"
)

// Supplied, normalized evidence only. The owner must include effective
// exports across protocols, excluding only the exact owned export.
type targetInventory struct {
	revision     uint64
	complete     bool
	mounts       []mountRecord
	otherExports []exportRecord
}

type mountRecord struct {
	mount, generation        uint64
	poolGUID, filesystemGUID uint64
	path                     string
}

type exportRecord struct {
	poolGUID, filesystemGUID uint64
	path                     string
}

const maxInventoryRows = 256

// Both paths are canonical. A shared string prefix alone is not ancestry.
func containsPath(parent, child string) bool {
	return parent == "/" || parent == child || (len(child) > len(parent) && child[len(parent)] == '/' && strings.HasPrefix(child, parent))
}

// Only the ACL target is under review. Ancestor mounts can be legitimate,
// but exports of an ancestor can expose the target through another path.
func (v targetInventory) isolated(a rootACL) bool {
	if !v.complete || v.revision == 0 || len(v.mounts) == 0 || len(v.mounts) > maxInventoryRows || len(v.otherExports) > maxInventoryRows {
		return false
	}
	l := a.location
	want := mountRecord{l.mount, l.mountGeneration, a.poolGUID, a.filesystemGUID, l.canonicalPath}
	ids := make(map[uint64]bool, len(v.mounts))
	paths := make(map[string]bool, len(v.mounts))
	for _, m := range v.mounts {
		if m.mount == 0 || m.generation == 0 || m.poolGUID == 0 || m.filesystemGUID == 0 ||
			!canonicalAbsolute(m.path) || ids[m.mount] || paths[m.path] {
			return false
		}
		ids[m.mount], paths[m.path] = true, true
		if m.mount == l.mount {
			if m != want {
				return false
			}
		} else if m.filesystemGUID == a.filesystemGUID || containsPath(l.canonicalPath, m.path) {
			return false
		}
	}
	if !ids[l.mount] {
		return false
	}
	for _, x := range v.otherExports {
		if x.poolGUID == 0 || x.filesystemGUID == 0 || !canonicalAbsolute(x.path) || !v.backs(x) ||
			x.filesystemGUID == a.filesystemGUID || containsPath(x.path, l.canonicalPath) || containsPath(l.canonicalPath, x.path) {
			return false
		}
	}
	return true
}

// A nested mount shadows its ancestors, regardless of inventory order.
func (v targetInventory) backs(x exportRecord) bool {
	var best mountRecord
	for _, m := range v.mounts {
		if len(m.path) > len(best.path) && containsPath(m.path, x.path) {
			best = m
		}
	}
	return best.mount != 0 && best.poolGUID == x.poolGUID && best.filesystemGUID == x.filesystemGUID
}

// Digest validated rows without retaining or reordering the supplier's slices.
// Mount paths are unique and equal export paths have identical backing.
// The grant binds the revision separately.
func (v targetInventory) digest() [32]byte {
	mounts, exports := slices.Clone(v.mounts), slices.Clone(v.otherExports)
	slices.SortFunc(mounts, func(a, b mountRecord) int { return strings.Compare(a.path, b.path) })
	slices.SortFunc(exports, func(a, b exportRecord) int { return strings.Compare(a.path, b.path) })
	h := sha256.New()
	put := func(n uint64) {
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], n)
		h.Write(buf[:])
	}
	backing := func(pool, fs uint64, path string) {
		put(pool)
		put(fs)
		put(uint64(len(path)))
		h.Write([]byte(path))
	}
	put(uint64(len(mounts)))
	for _, m := range mounts {
		put(m.mount)
		put(m.generation)
		backing(m.poolGUID, m.filesystemGUID, m.path)
	}
	put(uint64(len(exports)))
	for _, x := range exports {
		backing(x.poolGUID, x.filesystemGUID, x.path)
	}
	return [32]byte(h.Sum(nil))
}
