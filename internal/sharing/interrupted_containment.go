// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Original controls and fresh evidence are each supplied alongside the
// corresponding identity inputs. Routine recovery never requests these.
type interruptedInspectionSource interface {
	inspectionControls(recoveryKey) (interruptedControls, isolationPins, bool)
	inspectionSamples(recoveryKey, uint64) (interruptedSamples, isolationProof, bool)
}

type isolationPins struct {
	controls       containmentControls
	treeDigest     [32]byte
	successorLabel uint64
}

type isolationProof struct {
	samples   containmentSamples
	tree      preservationTree
	successor [16]containmentAttempt
}

// Adapt one inspection to the normal interrupted comparison. Snapshot old
// activity before any further provider callbacks. Check borrowed results
// both before and after lookup, authority and head callbacks.
type interruptedInspection struct {
	source       interruptedInspectionSource
	prior        grantReview
	rotating     bool
	pins         isolationPins
	old          *activityBaseline
	proof        isolationProof
	scope        sampleScope
	initialMatch bool
}

func (i *interruptedInspection) interruptedControls(key recoveryKey) (interruptedControls, bool) {
	c, p, ok := i.source.inspectionControls(key)
	a := &p.controls
	if !ok || a.key != key || a.run != c.run || p.treeDigest == [32]byte{} ||
		i.rotating != (p.successorLabel != 0) || p.successorLabel == a.grantee.credentialLabel || p.successorLabel == a.outsider.credentialLabel {
		return c, false
	}
	i.pins = p
	i.old = a.baseline(i.prior, i.rotating)
	return c, i.old != nil
}

func (i *interruptedInspection) interruptedSamples(key recoveryKey, run uint64) (interruptedSamples, bool) {
	v, p, ok := i.source.inspectionSamples(key, run)
	i.proof, i.scope = p, v.scope
	i.initialMatch = ok && i.matches()
	return v, ok
}

func (i *interruptedInspection) preserved() bool {
	tree := i.proof.tree
	if tree.scope != i.scope {
		return false
	}
	objects := tree.index()
	if objects.digest() != i.pins.treeDigest {
		return false
	}
	root := objects[i.scope.location.root]
	acl := i.prior.binding.acl
	if root.uid != acl.ownerUID || root.gid != acl.groupGID {
		return false
	}
	c := &i.pins.controls
	file := objects[c.target.file]
	if file.name != c.name || file.acl != c.state.acl {
		return false
	}
	for _, h := range i.old.handles {
		o := objects[h.file]
		if o.kind != fileSample || o.generation != h.generation || o.content != h.content {
			return false
		}
	}
	return true
}

func (i *interruptedInspection) matches() bool {
	// The handles belong to the old grant. All observations of their
	// disposition and of new attempts belong to the corroborated live scope.
	c := i.pins.controls
	c.target.scope = i.scope
	if !i.proof.samples.matches(&c, i.old) || !i.preserved() {
		return false
	}
	if !i.rotating {
		return i.proof.successor == [16]containmentAttempt{}
	}
	next := loginIdentity{c.grantee.actor, i.pins.successorLabel}
	return c.refusals(i.proof.successor[:], []loginIdentity{next}, c.contexts[3:])
}

func (o *localOperator) inspectInterrupted(r recoveryReport, permit recoveryPermit, checks *recoveryChecks) (recoveryReport, bool) {
	src, ok := o.guard.operatorBackend.(interruptedInspectionSource)
	if !ok {
		return r, true
	}
	prior, _ := o.local.journal.interruptedGrant()
	inspection := interruptedInspection{source: src, prior: prior, rotating: r.phase == "rotating"}
	report, ok := o.compareInterrupted(r, permit, &inspection, checks)
	if ok && report.interrupted.run != 0 && inspection.initialMatch && inspection.matches() {
		checks.retain(inspection.matches)
		report.containmentRun = report.interrupted.run
	}
	return report, ok
}
