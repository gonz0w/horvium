// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Keep a bounded value snapshot across provider callbacks. The supplier
// must reject truncation and omit only the exact owned export.
type targetProof struct {
	scope                   sampleScope
	stage                   credentialPhase
	checkpoint              restrictedCheckpoint
	dataset                 datasetObservation
	complete                bool
	revision                uint64
	mountCount, exportCount int
	mounts                  [maxInventoryRows]mountRecord
	exports                 [maxInventoryRows]exportRecord
}

func (p *targetProof) matches(scope sampleScope, stage credentialPhase, step restrictedCheckpoint) bool {
	if p.scope != scope || p.stage != stage || p.checkpoint != step ||
		scope.use.stage != established || scope.use.revision == 0 ||
		!p.complete || p.revision != scope.inventoryRevision ||
		p.mountCount < 1 || p.mountCount > len(p.mounts) || p.exportCount < 0 || p.exportCount > len(p.exports) {
		return false
	}
	want := datasetObservation{
		enrolled: enrollment{scope.poolGUID, scope.filesystemGUID, scope.use.revision},
		location: scope.location, kind: zfsDataChild, contents: populatedTree,
		complete: true, dedicated: true, writable: true, underlayInaccessible: true,
	}
	if p.dataset != want {
		return false
	}
	for _, m := range p.mounts[p.mountCount:] {
		if m != (mountRecord{}) {
			return false
		}
	}
	for _, x := range p.exports[p.exportCount:] {
		if x != (exportRecord{}) {
			return false
		}
	}
	v := targetInventory{revision: p.revision, complete: p.complete, mounts: p.mounts[:p.mountCount], otherExports: p.exports[:p.exportCount]}
	a := rootACL{poolGUID: scope.poolGUID, filesystemGUID: scope.filesystemGUID, location: scope.location}
	return v.isolated(a) && v.digest() == scope.inventoryDigest
}
