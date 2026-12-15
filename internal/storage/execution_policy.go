// SPDX-License-Identifier: BSD-3-Clause
package storage

import (
	"context"
	"github.com/gonz0w/horvium/internal/inventory"
)

// Trusted native observations only. The original locked ledger supplies policy;
// no caller policy, boolean, descriptor or reconstructed receipt grants authority.
type ExecutionStartupPolicySource func(context.Context, Policy) (Observation, []inventory.DiskObservation, PoolSystemUse, error)

func checkExecutionStartupPolicyFacts(p Policy, o Observation, disks []inventory.DiskObservation, system PoolSystemUse) error {
	if o.Eligible {
		return ErrDenied
	}
	if err := ValidatePropertyMembers(p, o, disks); err != nil {
		return err
	}
	if err := CheckPropertySystemExclusions(o, system); err != nil {
		return err
	}
	return CheckPropertySystemProviders(o.PoolGUID, system, disks)
}
func checkExecutionStartupPolicyCatalog(c StateCatalog) error {
	if len(c.Jobs) != 0 || c.Nonterminal != 0 || c.Terminal != 0 {
		return ErrDenied
	}
	return nil
}

// A newly reviewed ledger must still contain zero jobs. Only the original
// activation can retain its single acknowledged job across later observations.
// The journal snapshot independently binds its full history and census.
func checkExecutionOwnerCatalog(c StateCatalog, ownerJob string) error {
	if ownerJob == "" {
		return checkExecutionStartupPolicyCatalog(c)
	}
	if len(c.Jobs) != 1 || c.Jobs[0].ID != ownerJob {
		return ErrDenied
	}
	switch c.Jobs[0].State {
	case JobSucceeded, JobFailed, JobCancelled:
		if c.Terminal == 1 && c.Nonterminal == 0 {
			return nil
		}
	case JobQueued, JobApplying, JobObserving, JobReconcileRequired:
		if c.Terminal == 0 && c.Nonterminal == 1 {
			return nil
		}
	}
	return ErrDenied
}
