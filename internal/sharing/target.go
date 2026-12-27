// SPDX-License-Identifier: BSD-3-Clause
package sharing

// These are supplied observations. The owner must establish enrollment,
// continuity after first use and the origin of both observations.
type enrollment struct {
	poolGUID, filesystemGUID, revision uint64
}

type targetStage uint8

const (
	preparing targetStage = iota + 1
	established
)

type datasetKind uint8

const (
	zfsDataChild datasetKind = iota + 1
	poolRoot
	systemStorage
	managementStorage
	snapshotStorage
)

type treeContents uint8

const (
	emptyTree treeContents = iota + 1
	populatedTree
)

type datasetObservation struct {
	enrolled                                            enrollment
	location                                            aclLocation
	kind                                                datasetKind
	contents                                            treeContents
	complete, dedicated, writable, underlayInaccessible bool
}

type targetEvidence struct {
	selected         enrollment
	stage            targetStage
	initial, current datasetObservation
}

// The ACL already binds the GUIDs and location. Retain the enrollment
// revision and stage with it, allowing contents to change after first use.
type targetUse struct {
	revision uint64
	stage    targetStage
}

func (t targetEvidence) eligible(a rootACL) bool {
	if t.selected.revision == 0 || t.selected.poolGUID != a.poolGUID || t.selected.filesystemGUID != a.filesystemGUID {
		return false
	}
	want := datasetObservation{
		enrolled: t.selected, location: a.location, kind: zfsDataChild, contents: emptyTree,
		complete: true, dedicated: true, writable: true, underlayInaccessible: true,
	}
	if t.initial != want {
		return false
	}
	switch t.stage {
	case preparing:
		return t.current == want
	case established:
		if t.current.contents == populatedTree {
			want.contents = populatedTree
		}
		return t.current == want
	default:
		return false
	}
}
