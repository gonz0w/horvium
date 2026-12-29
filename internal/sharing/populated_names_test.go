// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"strings"
	"testing"
)

func addSibling(h *preservationTree, row preservedObject, name string) {
	row.id, row.name = 9999, name
	h.rows = append(h.rows, row)
}

func TestPopulatedNames(t *testing.T) {
	p, f, s := completedLocal(t, true)
	f.target.current.contents = populatedTree
	for _, name := range []string{"café east.txt", "CAFÉ WEST.TXT", "NEW CAFÉ EAST.TXT", "new café west.txt", "ÉQUIPE EAST", "équipe west", "RESTRICTED", "control", "ancestor", "stream", "separator", "elsewhere"} {
		t.Run(name, func(t *testing.T) {
			c := newStricterCase(t)
			h := &c.inventory
			objects := h.index()
			row := objects[c.f.control]
			switch name {
			case "control":
				addSibling(h, row, strings.ToUpper(row.name))
			case "stream":
				h.rows[9].name = "restricted:stream"
			case "separator":
				h.rows[9].name = "sub\\restricted"
			case "ancestor":
				for i := range h.rows {
					if h.rows[i].id == row.parent {
						h.rows[i].name = "Parent"
						addSibling(h, h.rows[i], "PARENT")
						break
					}
				}
			case "ÉQUIPE EAST", "équipe west":
				h.rows[6].name = name
			case "elsewhere":
				h.rows[7].name = "CAFÉ WEST.TXT"
			default:
				addSibling(h, row, name)
			}
			c.f.treeDigest = h.index().digest()
			if c.f.treeDigest == [32]byte{} {
				t.Fatal("invalid fixture")
			}
			want := name == "elsewhere"
			if p.verifyAccess(9, s, 77, c.f.accessControl, c.results) != want {
				t.Error("access")
			}
			r, _ := c.results()
			trace := outageTrace(c.f.accessControl, &r)
			if trace.matches(outageControls(), c.f.accessControl, c.f.tree.grant, 77, &r) != want {
				t.Error("outage")
			}
		})
	}
}

func TestOccupiedRotationDestination(t *testing.T) {
	o, b, s := operatorCase(t, rotateAccess)
	h := &b.rotationInventory
	addSibling(h, h.index()[b.approved.control.control], "new CAFÉ west.txt")
	b.approved.control.treeDigest = h.index().digest()
	if _, ok := o.review(rotateAccess, 10, s); ok || b.store.writes != 3 || b.retiredCalls != 0 {
		t.Fatal("rotation preview")
	}
}

func aliasWithdrawalFile(b *removalBackend) {
	for i := range b.before.rows {
		if b.before.rows[i].id == b.request.target.file {
			b.before.rows[i].name = "record"
			addSibling(&b.before, b.before.rows[i], "RECORD")
			break
		}
	}
	b.request.treeDigest = b.before.index().digest()
	b.pinRemovalAccess()
}

func TestAmbiguousWithdrawalName(t *testing.T) {
	p, b := removalWorkflowCase(t)
	aliasWithdrawalFile(b)
	if p.removeLocal(b.request) != removalRefused || b.store.writes != 3 || b.calls != 0 {
		t.Error("removal advanced")
	}
	o, f := containmentCase(t, true)
	aliasWithdrawalFile(f.removalBackend)
	if r, ok := o.inspectContainment(); !ok || r.containmentRun != 0 || !r.blocked || !r.possibleExposure {
		t.Error("ambiguous containment", r)
	}
}

func TestAmbiguousRemovalRestart(t *testing.T) {
	_, f := completedRemoval(t)
	writes := f.store.writes
	aliasWithdrawalFile(f.removalBackend)
	f.evidence.tree.rows = f.before.rows
	r, ok := f.restart(t).reconcile()
	if !ok || !r.possibleExposure || !r.blocked || r.phase != "removed" || r.removalRun != 0 || f.removed.reads != 1 || writes != f.store.writes || f.calls != 1 {
		t.Fatal("ambiguous removal after restart", r)
	}
}
