// SPDX-License-Identifier: BSD-3-Clause
package sharing

import "fmt"

// An immutable, bounded in-memory view for a single review. Lookups must
// refuse missing, ambiguous, partial or nonlocal results. Native acquisition,
// freshness and authority are separate from comparing these observations.
type identityView interface {
	userByName(string) (resolvedUser, bool)
	userByUID(uint32) (resolvedUser, bool)
	effectiveGroups(uint32) ([]uint32, bool)
	groupByName(string) (groupRef, bool)
	groupByGID(uint32) (groupRef, bool)
	sambaByName(string) (resolvedSamba, bool)
	sambaBySID(string) (resolvedSamba, bool)
}

type resolvedUser struct {
	name              string
	uid, primary      uint32
	shell             string
	generation        uint64
	enabled, fileOnly bool
}

// Metadata only. An instance restart is not evidence that a replacement
// credential has reached either lookup index.
type resolvedSamba struct {
	name                                    string
	uid                                     uint32
	sid                                     string
	epoch                                   serviceEpoch
	accountGeneration, credentialGeneration uint64
	enabled, credentialActive, smbOnly      bool
}

// Compare the validated public-file projection with independent effective
// lookups. No provider or provider-owned slice survives the review.
// An interrupted change may leave a disabled mapping. Require explicit
// inactive metadata in both indexes, never a missing lookup.
func matchesResolution(view identityView, s observation, groups []groupRef, epoch serviceEpoch, active bool) bool {
	if view == nil || len(groups) == 0 || len(groups) > maxGroups {
		return false
	}
	u := s.user
	want := userResolution(u, s.group.primaryGID)
	if got, ok := view.userByName(u.name); !ok || got != want {
		return false
	}
	if got, ok := view.userByUID(u.uid); !ok || got != want {
		return false
	}

	// The primary GID must occur exactly once in this normalized set.
	// Check the size before walking any provider-owned data.
	ids, ok := view.effectiveGroups(u.uid)
	if !ok || len(ids) != len(groups) {
		return false
	}
	members := make(map[uint32]bool, len(ids))
	for _, id := range ids {
		if members[id] {
			return false
		}
		members[id] = true
	}
	for _, g := range groups {
		if !members[g.gid] {
			return false
		}
		if got, ok := view.groupByName(g.name); !ok || got != g {
			return false
		}
		if got, ok := view.groupByGID(g.gid); !ok || got != g {
			return false
		}
	}

	samba := sambaResolution(u, s.secretBinding.generation, epoch, active)
	if got, ok := view.sambaByName(u.name); !ok || got != samba {
		return false
	}
	got, ok := view.sambaBySID(samba.sid)
	return ok && got == samba
}

func userResolution(u account, primary uint32) resolvedUser {
	return resolvedUser{
		name: u.name, uid: u.uid, primary: primary, shell: "/usr/sbin/nologin",
		generation: u.generation, enabled: true, fileOnly: true,
	}
}

func sambaResolution(u account, generation uint64, epoch serviceEpoch, active bool) resolvedSamba {
	// Derive the one permitted spelling from the reviewed local SID.
	// Never use an unverified forward result as the reverse lookup key.
	d := u.sid.domain
	sid := fmt.Sprintf("S-1-5-21-%d-%d-%d-%d", d[0], d[1], d[2], u.sid.rid)
	return resolvedSamba{
		name: u.name, uid: u.uid, sid: sid, epoch: epoch,
		accountGeneration: u.generation, credentialGeneration: generation,
		enabled: active, credentialActive: active, smbOnly: true,
	}
}
