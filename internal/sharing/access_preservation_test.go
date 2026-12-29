// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"slices"
	"testing"
)

func TestAccessUnopenedFileContent(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	c := newStricterCase(t)
	if !p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
		t.Fatal("baseline")
	}
	c.rows[1].content[0]++
	if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
		t.Fatal("accepted changed unopened file")
	}
}

func TestPopulatedTreeControls(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	for name, change := range map[string]func(*stricterCase){
		"root":            func(c *stricterCase) { c.inventory.rows[0].gid++ },
		"known":           func(c *stricterCase) { c.inventory.rows[5].name = "other" },
		"sibling":         func(c *stricterCase) { c.inventory.rows[9].acl[0]++ },
		"renamed sibling": func(c *stricterCase) { c.inventory.rows[9].name = "other" },
		"exchange":        func(c *stricterCase) { c.inventory.rows[8].id = c.f.exchange.files[0].id },
		"nested":          func(c *stricterCase) { c.inventory.rows[8].id = c.f.nested[1].inner.id },
		"lock":            func(c *stricterCase) { c.inventory.rows[8].id = c.f.contention.trials[0].file.id },
	} {
		c := newStricterCase(t)
		change(&c)
		c.f.treeDigest = c.inventory.index().digest()
		if c.f.treeDigest == [32]byte{} || p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
			t.Fatal(name)
		}
	}
	c := newStricterCase(t)
	slices.Reverse(c.inventory.rows)
	if !p.verifyAccess(9, s, 77, c.f.accessControl, c.results) {
		t.Fatal("ordering")
	}
	c.f.treeDigest = [32]byte{}
	if p.verifyAccess(9, s, 77, c.f.accessControl, func() (accessResults, bool) { t.Fatal("collected without digest"); return c.results() }) {
		t.Fatal("missing control")
	}
}

func TestAccessTreeRecovery(t *testing.T) {
	_, f, _ := recoveryCase(t, rotateAccess)
	c, src, _, _ := startupCase(f)
	var owner operationOwner
	start := owner.start(c, src)
	if start.blocked || start.installations[42].report.accessRun == 0 {
		t.Fatal("startup")
	}
	f.checks.during = func(v *recoverySamples) { v.results.inventory.rows[8].name = "changed" }
	got := owner.reconcileAll(c)
	r := got.reports[42]
	if !got.possibleExposure || !r.blocked || r.phase != "suspended" || r.accessRun != 0 || r.failure.Run != f.checks.run {
		t.Fatal("missing hold", got)
	}
}

func TestAccessTreeContinuity(t *testing.T) {
	f := newStricterCase(t)
	r, _ := f.results()
	c, d := f.f.accessControl, outageControls()
	trace := outageTrace(c, &r)
	check := func() bool { return trace.matches(d, c, f.f.tree.grant, 77, &r) }
	for i := range trace {
		h := &trace[i].policy.inventory
		slices.Reverse(h.rows)
		if !check() {
			t.Fatal("ordering", i)
		}
		h.rows[1].content[0]++
		if check() {
			t.Fatal("outage drift", i)
		}
		h.rows[1].content[0]--
	}
	for _, id := range []uint64{d.objects[2][1].nested[0].file.id, d.objects[0][0].files[1].id, d.locks[1].trials[0].file.id} {
		r.inventory.rows[8].id = id
		c.treeDigest = r.inventory.index().digest()
		if c.treeDigest == [32]byte{} || d.objectsDistinct(&c, &r.tree, r.inventory) {
			t.Fatal("outage alias", id)
		}
	}
}

func TestAccessTreeCatalogRecheck(t *testing.T) {
	for _, outage := range []bool{false, true} {
		owner, _, f, c := readinessCase(t, rotateAccess)
		var row *preservedObject
		f.checks.during = func(v *recoverySamples) {
			row = &v.results.inventory.rows[8]
			if outage {
				v.continuity = outageTrace(f.checks.sample.f.accessControl, &v.results)
				row = &v.continuity[3].policy.inventory.rows[7]
			}
		}
		if outage {
			f.checks.adjust = func(c *recoveryControls) { c.continuity = outageControls() }
		}
		pin := c.pinned
		c.pinned = func(rev uint64, p []installationPin) bool {
			if row != nil {
				row.uid++
				row = nil
			}
			return pin(rev, p)
		}
		events, reads := f.dir.events, f.checks.reads
		got := owner.auditAccess(c, nil)
		if !got.blocked || !got.possibleExposure || got.reports != nil || f.dir.events != events || f.checks.reads != reads+1 || row != nil {
			t.Fatal("partial audit", outage, got)
		}
	}
}

func TestAccessTreeAuthority(t *testing.T) {
	for _, repair := range []bool{false, true} {
		o, f, s := recoveryCase(t, rotateAccess)
		requestOutage(f)
		supply := f.checks.during
		var row *preservedObject
		f.checks.during = func(v *recoverySamples) {
			supply(v)
			row = &v.continuity[2].policy.inventory.rows[8]
			if repair {
				row.uid++
			}
		}
		authorized := func() bool {
			if row != nil {
				if repair {
					row.uid--
				} else {
					row.uid++
				}
				row = nil
			}
			return true
		}
		r := recoveryReport{operation: 9, selection: s}
		if got := o.checkAccess(&r, initialAccessGrant(t, o), nil, authorized); got.Check != failedCollection || r.accessRun != 0 || r.continuityRun != 0 || row != nil {
			t.Fatal(repair, got)
		}
	}
}
