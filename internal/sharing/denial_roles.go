// SPDX-License-Identifier: BSD-3-Clause
package sharing

// The initial populated grant is observed before access controls arrive.
// Its role graph must survive lookup and agree with the later denial checks.
// Preparation and empty grants do not need a denial account.
func (p *identityPins) localDenial(e grantEvidence, checks *recoveryChecks) bool {
	return p.retainDenial(e, checks) && e.baseline.roles.expected.agreesOnAuthority(e.baseline.denial)
}

// Recovery retains the initial observations here and compares authority
// after consuming the control run so a disagreement records failedDenials.
func (p *identityPins) retainDenial(e grantEvidence, checks *recoveryChecks) bool {
	if e.baseline == nil || !e.nonmemberIDs.unchanged() || !e.baseline.denial.sameGraph(e.nonmemberRoles) {
		return false
	}
	if !p.denial.complete {
		p.denial = e.baseline.denial
	}
	checks.retain(e.nonmemberIDs.unchanged)
	return p.denial.retainGraph(e.nonmemberRoles, checks)
}
