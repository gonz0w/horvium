// SPDX-License-Identifier: BSD-3-Clause
package sharing

import (
	"fmt"
	"testing"
)

func fixtureMappings(f *localFixture) smbInventory {
	c := f.lifecycle.binding
	return smbInventory{complete: true, local: true, membership: f.revision, epoch: f.lifecycle.epoch(),
		mappings: []smbMapping{{c.subject, true}}, active: []activeBinding{{c, 1}}}
}

func addOther(f *localFixture) {
	f.members.users[1].enabled = true
	f.adjustMappings = func(m *smbInventory) {
		other := account{"other", 1010, 4, m.mappings[0].user.sid}
		other.sid.rid++
		m.mappings = append(m.mappings, smbMapping{other, true})
		m.active = append(m.active, activeBinding{credential{other, 2, true, true}, 2})
	}
}

func TestSMBMappingsSelection(t *testing.T) {
	for name, change := range map[string]func(*smbInventory){
		"partial":          func(m *smbInventory) { m.complete = false },
		"nonlocal":         func(m *smbInventory) { m.local = false },
		"epoch":            func(m *smbInventory) { m.epoch.operation++ },
		"membership":       func(m *smbInventory) { m.membership++ },
		"missing selected": func(m *smbInventory) { m.mappings = m.mappings[1:]; m.active = m.active[1:] },
		"alias":            func(m *smbInventory) { m.mappings[1].user.name = "Reader" },
		"same uid":         func(m *smbInventory) { m.mappings[1].user.uid = 1001 },
		"same sid": func(m *smbInventory) {
			m.mappings[1].user.sid = m.mappings[0].user.sid
			m.active[1].binding.subject = m.mappings[1].user
		},
		"foreign domain": func(m *smbInventory) {
			m.mappings[1].user.sid.domain[1]++
			m.active[1].binding.subject = m.mappings[1].user
		},
		"stale account": func(m *smbInventory) {
			m.mappings[1].user.generation++
			m.active[1].binding.subject = m.mappings[1].user
		},
		"disabled":         func(m *smbInventory) { m.mappings[0].enabled = false },
		"dangling":         func(m *smbInventory) { m.mappings = m.mappings[:1] },
		"missing active":   func(m *smbInventory) { m.active = m.active[:1] },
		"shared":           func(m *smbInventory) { m.active[1].label = 1 },
		"no label":         func(m *smbInventory) { m.active[0].label = 0 },
		"stale credential": func(m *smbInventory) { m.active[0].binding.generation++ },
		"inactive":         func(m *smbInventory) { m.active[1].binding.active = false },
		"mixed use":        func(m *smbInventory) { m.active[1].binding.smbOnly = false },
		"wrong principal":  func(m *smbInventory) { m.active[1].binding.subject = m.mappings[0].user },
		"duplicate":        func(m *smbInventory) { m.mappings = append(m.mappings, m.mappings[1]) },
	} {
		t.Run(name, func(t *testing.T) {
			o, f, s := operatorCase(t, prepareAccess)
			addOther(f.localFixture)
			both := f.adjustMappings
			f.adjustMappings = func(m *smbInventory) { both(m); change(m) }
			if _, ok := o.review(prepareAccess, 10, s); ok || f.store.writes != 0 || f.steps != "" {
				t.Fatal("accepted ambiguous mapping")
			}
		})
	}
}

func TestSMBMappingsDrift(t *testing.T) {
	o, f, s := operatorCase(t, prepareAccess)
	var live []activeBinding
	f.adjustMappings = func(m *smbInventory) { live = m.active }
	f.effective = lookupHook{f.effective, func() { live[0].label++ }}
	if _, ok := o.review(prepareAccess, 10, s); ok || f.store.writes != 0 {
		t.Fatal("lookup changed metadata")
	}
	o, f, s = operatorCase(t, prepareAccess)
	r, ok := o.review(prepareAccess, 10, s)
	if !ok {
		t.Fatal("review")
	}
	f.adjustMappings = func(m *smbInventory) {
		if f.reads == 4 {
			m.active = nil
		}
	}
	if o.confirm(r) != accessUncertain || f.steps != "W" || f.store.writes != 2 {
		t.Fatal("post-write loss")
	}
	p, b, sel := completedLocal(t, true)
	b.target.current.contents = populatedTree
	c := newStricterCase(t)
	if p.verifyAccess(9, sel, 77, c.f.accessControl, func() (accessResults, bool) {
		b.adjustMappings = func(m *smbInventory) { m.mappings = nil }
		return c.results()
	}) {
		t.Fatal("access after mapping disappeared")
	}
}

func TestSMBMappingsLifecycle(t *testing.T) {
	p, b := rotationCase(t)
	old := b.lifecycle.binding
	b.afterReplacement = func() {
		b.adjustMappings = func(m *smbInventory) { m.active = append(m.active, activeBinding{old, 3}) }
	}
	if p.rotateLocal(b.approved) != rotationUncertain || b.store.writes != 4 || b.lifecycle.phase != reconcile {
		t.Fatal("prior credential still active")
	}
	p, m := removalWorkflowCase(t)
	m.adjustMappings = func(h *smbInventory) {
		if m.store.writes == 4 {
			h.active[0].binding.generation++
		}
	}
	if p.removeLocal(m.request) != removalUncertain || m.calls != 0 {
		t.Fatal("withdrawal after drift")
	}
	_, f, _ := recoveryCase(t, rotateAccess)
	f.adjustMappings = func(m *smbInventory) { m.mappings[0].enabled = false }
	c, src, _, _ := startupCase(f)
	result := new(operationOwner).start(c, src)
	if result.blocked || !result.possibleExposure || result.installations[42].report.phase != "suspended" || f.checks.reads != 0 {
		t.Fatal("recovery accepted disabled mapping")
	}
}

func TestSMBMappingsBounds(t *testing.T) {
	f, _ := localCase()
	h := fixtureMappings(f)
	m := f.members
	m.revision = f.revision
	m.users = m.users[:1:1]
	for i := 1; i < 256; i++ {
		u := h.mappings[0].user
		u.name = fmt.Sprintf("user%d", i)
		u.uid += uint32(i)
		u.sid.rid += uint32(i)
		m.users = append(m.users, resolvedUser{name: u.name, uid: u.uid, generation: u.generation, enabled: true})
		h.mappings = append(h.mappings, smbMapping{u, true})
		h.active = append(h.active, activeBinding{credential{u, 1, true, true}, uint64(i + 1)})
	}
	valid := func() bool { return h.matches(m, f.lifecycle.binding, f.lifecycle.epoch()) }
	if !valid() {
		t.Fatal("exact bound")
	}
	h.active = append(h.active, h.active[0])
	if valid() {
		t.Fatal("excess credentials")
	}
	h.active = h.active[:255]
	h.mappings[255].enabled = false
	if !valid() {
		t.Fatal("disabled unrelated account")
	}
	h.mappings = append(h.mappings, h.mappings[0])
	if valid() {
		t.Fatal("excess mappings")
	}
}

func TestSMBMappingsIndependentOrder(t *testing.T) {
	for _, drift := range []bool{false, true} {
		o, f, s := operatorCase(t, prepareAccess)
		addOther(f.localFixture)
		both := f.adjustMappings
		var rows []smbMapping
		f.adjustMappings = func(h *smbInventory) {
			both(h)
			h.active[0], h.active[1] = h.active[1], h.active[0]
			rows = h.mappings
		}
		if drift {
			f.effective = lookupHook{f.effective, func() { rows[0], rows[1] = rows[1], rows[0] }}
		}
		r, ok := o.review(prepareAccess, 10, s)
		if drift {
			if ok || f.store.writes != 0 {
				t.Fatal("reordered during lookup")
			}
		} else if !ok || o.confirm(r) != accessPrepared {
			t.Fatal("independent mapping and credential order")
		}
	}
}
