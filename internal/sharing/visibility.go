// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The owner independently measures each client's timestamp quantum. The
// two positions follow the verified exchange logins, even after reconnect.
type clientPrecision [2]uint64

func (p clientPrecision) valid() bool {
	for _, q := range p {
		if q == 0 || q > 1_000_000_000 {
			return false
		}
	}
	return true
}

// Call after validating both quanta. Synthetic writes are spaced so that
// neither client can mistake the previous timestamp for the new one.
func (p clientPrecision) advances(before, after uint64) bool {
	for _, q := range p {
		if after/q <= before/q {
			return false
		}
	}
	return true
}

func (p clientPrecision) visible(ns uint64, client int) uint64 {
	return ns - ns%p[client]
}

type fileMetadata struct{ size, modifiedNS uint64 }

// Server samples span the hold, conflict, release and acquisition. Only
// the successful peer write changes the file, without changing its size.
func (t *lockTrial) visibleFiles(p clientPrecision, holder int) bool {
	before, after := t.steps[0].serverFile.modifiedNS, t.steps[4].serverFile.modifiedNS
	if !p.advances(0, before) || !p.advances(before, after) {
		return false
	}
	for i := range t.steps {
		a := &t.steps[i]
		server := fileMetadata{8, before}
		if i >= 4 {
			server.modifiedNS = after
		}
		var client fileMetadata
		switch i {
		case 6:
			client = fileMetadata{8, p.visible(after, 1-holder)}
		case 7:
			client = fileMetadata{8, p.visible(after, holder)}
		}
		if a.serverFile != server || a.clientFile != client {
			return false
		}
	}
	return true
}
