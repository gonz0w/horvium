// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"github.com/gonz0w/horvium/internal/storage"
	"os"
	"time"
)

// Historical component fixtures deliberately supply their own clearance; the
// production constructor requires the registered original execution owner.
func newFixturePropertyBackend(state *storage.StateDirectory, guid string, clearance func(context.Context) error) (*propertyBackend, error) {
	if !nativeSupported {
		return nil, ErrUnsupported
	}
	if os.Geteuid() != 0 {
		return nil, ErrPermission
	}
	if state == nil || clearance == nil {
		return nil, storage.ErrDenied
	}
	if err := storage.ValidatePoolSelection(guid, "selection"); err != nil {
		return nil, err
	}
	initial, err := NewPropertyStateSource(state)
	if err != nil {
		return nil, err
	}
	b := &propertyBackend{guid: guid, root: func() bool { return os.Geteuid() == 0 }, clock: time.Now, clearance: clearance, initial: initial.Collect, admit: state.PublishPropertySubmission}
	b.claim = func(id string) (*propertyBackendClaim, error) {
		claim, err := state.ClaimPropertyState(id)
		if err != nil {
			return nil, err
		}
		source, err := NewPropertyClaimSource(claim)
		if err != nil {
			return nil, err
		}
		return &propertyBackendClaim{collect: source.Collect, verify: claim.VerifyPropertyApplyingAcknowledgement, applying: claim.PublishApplyingPropertyJob, successor: claim.PublishPropertyJobSuccessor, control: func(j storage.PropertyJob, live func(context.Context) error) (*propertyControl, error) {
			return newPropertyClaimControl(claim, j, live)
		}}, nil
	}
	return b, nil
}
