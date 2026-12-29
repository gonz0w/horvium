// SPDX-License-Identifier: BSD-3-Clause
package sharing

type continuityObjects struct {
	files  [2]exchangeFile
	nested [2]nestedControl
}

type continuityExchange struct {
	files  [2]exchangeTrace
	nested [2]nestedTrace
}

// Disposable IDs must be independent even when the same session uses
// the same names again after a successful cleanup.
func (d *continuityControl) objectsDistinct(c *accessControl, tree *[6]accessSample, inventory preservationTree) bool {
	used := map[uint64]bool{0: true, c.target: true}
	if len(inventory.rows) > 4096 {
		return false
	}
	for _, o := range inventory.rows {
		used[o.id] = true
	}
	for _, s := range tree {
		used[s.id] = true
	}
	for _, trial := range c.contention.trials {
		used[trial.file.id] = true
	}
	for i, b := range c.nested {
		used[c.exchange.files[i].id], used[b.outer.id], used[b.inner.id], used[b.file.id] = true, true, true, true
	}
	for _, locks := range d.locks {
		for _, trial := range locks.trials {
			if used[trial.file.id] || trial.file.generation == 0 {
				return false
			}
			used[trial.file.id] = true
		}
	}
	for _, pair := range d.objects {
		for _, x := range pair {
			for i, b := range x.nested {
				for _, obj := range [...]exchangeFile{x.files[i], b.outer, b.inner, b.file} {
					if used[obj.id] || obj.generation == 0 {
						return false
					}
					used[obj.id] = true
				}
			}
		}
	}
	return true
}

// The session checks already established each actor and credential.
// Rebind the ordinary exchange expectations to this checkpoint only.
func (x *continuityExchange) matches(c accessControl, r *accessResults, objects continuityObjects, sessions, contexts [2]uint64, step restrictedCheckpoint) bool {
	if x == nil {
		return false
	}
	c.exchange.files, c.nested = objects.files, objects.nested
	o := exchangeObservers{control: &c, logins: r.exchange.logins, checkpoint: step}
	for i := range o.logins {
		o.logins[i].login.session = sessions[i]
		c.sessions.contexts[i][0] = contexts[i]
	}
	return o.filesMatch(&r.tree, &x.files) && o.nestedMatch(&r.tree, &x.files, &x.nested)
}
