// SPDX-License-Identifier: BSD-3-Clause
package sharing

// Record the first check that could not be verified. This is historical
// evidence of an incomplete verification, never a diagnosis of its cause.
type failedCheck string

const (
	failedGrant         failedCheck = "grant"
	failedControls      failedCheck = "access-controls"
	failedPreconditions failedCheck = "access-preconditions"
	failedCollection    failedCheck = "sample-collection"
	failedInheritance   failedCheck = "inheritance-or-grant"
	failedLogin         failedCheck = "login-separation"
	failedRestricted    failedCheck = "restricted-file"
	failedDenials       failedCheck = "access-denials"
	failedExchange      failedCheck = "authorized-exchange"
	failedIsolation     failedCheck = "grantee-isolation"
	failedHead          failedCheck = "final-head"
)

// Run identifies accepted controls, never a successful access observation.
// Legacy suspensions have no detail and cannot acquire one on reopen.
type suspensionDetail struct {
	Check failedCheck
	Run   uint64
}

func (d *suspensionDetail) valid(version uint64) bool {
	if version == 4 {
		return d == nil
	}
	if version != 5 || d == nil {
		return false
	}
	switch d.Check {
	case failedGrant, failedControls:
		return d.Run == 0
	case failedPreconditions, failedCollection, failedInheritance, failedLogin, failedRestricted, failedDenials, failedExchange, failedIsolation, failedHead:
		return d.Run != 0
	}
	return false
}
