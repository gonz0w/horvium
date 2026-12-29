// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
	"strings"
)

// One supplied synthetic filesystem. The root ACL is checked separately
// because it is the only permission change expected during removal.
type preservationTree struct {
	complete bool
	scope    sampleScope
	rows     []preservedObject
}

type preservedObject struct {
	id, generation, parent, parentGeneration uint64
	uid, gid                                 uint32
	kind                                     sampleKind
	name                                     string
	acl, content                             [32]byte
}

type preservationIndex map[uint64]preservedObject

func (h preservationTree) index() preservationIndex {
	if !h.complete || len(h.rows) < 6 || len(h.rows) > 4096 {
		return nil
	}
	root := h.scope.location.root
	type entry struct {
		parent uint64
		name   string
	}
	names := make(map[entry]bool)
	objects := make(preservationIndex, len(h.rows))
	children := make(map[uint64][]uint64)
	for _, o := range h.rows {
		if o.id == 0 || o.generation == 0 || objects[o.id].id != 0 || o.uid == ^uint32(0) || o.gid == ^uint32(0) ||
			(o.kind != fileSample && o.kind != directorySample) || (o.kind == fileSample) != (o.content != [32]byte{}) {
			return nil
		}
		if o.id == root {
			if o.parent != 0 || o.parentGeneration != 0 || o.generation != h.scope.location.rootGeneration || o.kind != directorySample || o.name != "" || o.acl != [32]byte{} {
				return nil
			}
		} else {
			if o.parent == 0 || o.parentGeneration == 0 || o.acl == [32]byte{} || len(o.name) == 0 || len(o.name) > 255 || o.name == "." || o.name == ".." || strings.ContainsAny(o.name, "/\x00") {
				return nil
			}
			key := entry{o.parent, o.name}
			if names[key] {
				return nil
			}
			names[key] = true
			children[o.parent] = append(children[o.parent], o.id)
		}
		objects[o.id] = o
	}
	// Unique IDs and exactly one parent per non-root object make cycles
	// unreachable from the root. Walk iteratively even for a deep tree.
	if root == 0 || objects[root].id == 0 {
		return nil
	}
	queue := []uint64{root}
	for i := 0; i < len(queue); i++ {
		parent := objects[queue[i]]
		for _, id := range children[parent.id] {
			if parent.kind != directorySample || objects[id].parentGeneration != parent.generation {
				return nil
			}
			queue = append(queue, id)
		}
	}
	if len(queue) != len(objects) {
		return nil
	}
	return objects
}

// Sort private IDs and length-prefix names so input order is immaterial.
// The enclosing scope is compared separately as the epoch and ACL advance.
func (objects preservationIndex) digest() [32]byte {
	if objects == nil {
		return [32]byte{}
	}
	ids := make([]uint64, 0, len(objects))
	for id := range objects {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	h := sha256.New()
	var buf [8]byte
	for _, id := range ids {
		o := objects[id]
		for _, v := range [...]uint64{o.id, o.generation, o.parent, o.parentGeneration, uint64(o.uid), uint64(o.gid), uint64(o.kind), uint64(len(o.name))} {
			binary.BigEndian.PutUint64(buf[:], v)
			h.Write(buf[:])
		}
		h.Write([]byte(o.name))
		h.Write(o.acl[:])
		h.Write(o.content[:])
	}
	return [32]byte(h.Sum(nil))
}

// Keep each validated baseline local to its preview or execution. The
// provider may return fresh storage on the next read, so recheck the
// original rows too. The digest covers every row independent of order.
func (p *withdrawalPins) retainTree(tree preservationTree, digest [32]byte) {
	p.grants.retain(func() bool { return tree.index().digest() == digest })
}

func (h preservationTree) matches(scope sampleScope, pin [32]byte, review removalReview, activity *activityBaseline) bool {
	if h.scope != scope || pin == [32]byte{} {
		return false
	}
	return h.index().matches(scope, pin, review.acl, review.objects[:], activity)
}

func (objects preservationIndex) matches(scope sampleScope, pin [32]byte, acl rootACL, samples []accessSample, activity *activityBaseline) bool {
	if len(samples) != 6 || pin == [32]byte{} {
		return false
	}
	root := objects[scope.location.root]
	if root.uid != acl.ownerUID || root.gid != acl.groupGID {
		return false
	}
	if objects.digest() != pin {
		return false
	}
	for _, s := range samples {
		o, ok := objects[s.id]
		if !ok || s.scope != scope || o.kind != s.kind || o.generation != s.generation || o.parent != s.parent || o.parentGeneration != s.parentGeneration || o.uid != s.ownerUID || o.content != s.content {
			return false
		}
	}
	return activity == nil || objects.matchesHandles(activity)
}

func (objects preservationIndex) matchesHandles(activity *activityBaseline) bool {
	for _, handle := range activity.handles {
		o := objects[handle.file]
		if o.kind != fileSample || o.generation != handle.generation || o.content != handle.content {
			return false
		}
	}
	return true
}
