// SPDX-License-Identifier: BSD-3-Clause
package service

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/gonz0w/horvium/internal/admin"
	"github.com/gonz0w/horvium/internal/observation"
)

// ShareRootReport describes first-use prerequisites, never an effective ACL.
type ShareRootReport struct {
	Dataset, Mount         string
	OwnerUID, OwnerGID     uint32
	LocalOwner, LocalGroup LocalMatch
	Empty, NFSv4ACL        bool
	ACL                    []ShareACE `json:",omitempty"`
	Blockers, Pending      []string
}

type rootFacts struct {
	uid, gid    uint32
	empty, nfs4 bool
	acl         []rootACE
}

var (
	errRootACL        = errors.New("cannot read a stable NFSv4 ACL. Check ACL read permission and retry the inspection")
	errMountSelection = errors.New("select the exact unblocked child filesystem and mount point from a current permission preview")
	errMountChanged   = errors.New("mount observations changed or are unavailable. Refresh and select again")
	errRootRead       = errors.New("cannot inspect a stable local ZFS root. Check directory access and mount identity")
)

// InspectShareRoot is called only by the local CLI. Use the same protected
// configuration as management to exclude its state directory and socket.
func InspectShareRoot(ctx context.Context, config, dataset, mount string) (ShareRootReport, error) {
	if strings.HasPrefix(config, mount+"/") || mount == config {
		return ShareRootReport{}, errMountSelection
	}
	c, err := admin.LoadConfig(config)
	if err != nil {
		return ShareRootReport{}, err
	}
	sample := func(ctx context.Context) (observation.MountTable, error) {
		records, e := collectMounts(ctx)
		return observation.MountTable{Records: records, StateDirectory: c.StateDirectory, HelperSocket: c.HelperSocket}, e
	}
	return withLocalNames(ctx, collectLocalIdentities, func() (ShareRootReport, error) {
		return inspectShareRoot(ctx, dataset, mount, sample, readShareRoot)
	})
}

func inspectShareRoot(ctx context.Context, dataset, mount string, sample func(context.Context) (observation.MountTable, error), inspect func(context.Context, observation.MountRecord) (rootFacts, error)) (ShareRootReport, error) {
	if ctx.Err() != nil {
		return ShareRootReport{}, ctx.Err()
	}
	before, err := sample(ctx)
	if err != nil {
		return ShareRootReport{}, errMountChanged
	}
	target, ok := before.ShareRoot(dataset, mount)
	if !ok {
		return ShareRootReport{}, errMountSelection
	}
	before.Records = slices.Clone(before.Records)
	facts, err := inspect(ctx, target)
	if errors.Is(err, errRootACL) {
		return ShareRootReport{}, errRootACL
	}
	if err != nil || ctx.Err() != nil {
		return ShareRootReport{}, errRootRead
	}
	after, err := sample(ctx)
	if err != nil || ctx.Err() != nil || !slices.Equal(before.Records, after.Records) {
		return ShareRootReport{}, errMountChanged
	}
	if current, ok := after.ShareRoot(dataset, mount); !ok || current != target {
		return ShareRootReport{}, errMountChanged
	}
	r := ShareRootReport{Dataset: dataset, Mount: mount, OwnerUID: facts.uid, OwnerGID: facts.gid, Empty: facts.empty, NFSv4ACL: facts.nfs4, Blockers: []string{}}
	if r.OwnerUID != 0 {
		r.Blockers = append(r.Blockers, "The filesystem root is not owned by root. Review ownership before first use.")
	}
	if !r.Empty {
		r.Blockers = append(r.Blockers, "The directory contains visible entries. Select an empty dedicated filesystem for first use.")
	}
	if r.NFSv4ACL {
		entries, findings, err := describeACL(facts.acl)
		if err != nil {
			return ShareRootReport{}, err
		}
		r.ACL = entries
		r.Blockers = append(r.Blockers, findings...)
	} else {
		r.Blockers = append(r.Blockers, "NFSv4 ACL support was not reported. Review the filesystem ACL profile.")
	}
	r.Pending = []string{"Confirm enrollment, filesystem and pool GUIDs, underlying mount protection and export isolation.", "Verify effective identity, Samba mapping, ACL entries and inheritance, and real client access and denial."}
	return r, nil
}
