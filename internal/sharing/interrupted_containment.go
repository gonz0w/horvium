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
	successorLabel uint64
}

type isolationProof struct {
	samples   containmentSamples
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
	treeDigest   [32]byte
	objects      []accessSample
}

func (i *interruptedInspection) interruptedControls(key recoveryKey) (interruptedControls, bool) {
	c, p, ok := i.source.inspectionControls(key)
	a := &p.controls
	if !ok || a.key != key || a.run != c.run ||
		i.rotating != (p.successorLabel != 0) || p.successorLabel == a.grantee.credentialLabel || p.successorLabel == a.outsider.credentialLabel {
		return c, false
	}
	i.treeDigest = c.treeDigest
	i.pins = p
	i.old = a.baseline(i.prior, i.rotating)
	return c, i.old != nil
}

func (i *interruptedInspection) interruptedSamples(key recoveryKey, run uint64) (interruptedSamples, bool) {
	v, p, ok := i.source.inspectionSamples(key, run)
	i.proof, i.scope, i.objects = p, v.scope, v.objects
	i.initialMatch = ok && i.matches()
	return v, ok
}

func (i *interruptedInspection) matches() bool {
	// The handles belong to the old grant. All observations of their
	// disposition and of new attempts belong to the corroborated live scope.
	c := i.pins.controls
	c.target.scope = i.scope
	if c.treeDigest != i.treeDigest || !i.proof.samples.matches(&c, i.old, i.prior.binding.acl, i.objects) {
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
