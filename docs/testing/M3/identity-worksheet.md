# Identity and SMB evidence worksheet

Copy this blank worksheet for a separately authorized run. Use the
[identity and access record](identity-access.md) and
[M3 Test Design](../../milestones/M3/TDD.md#fixture-and-client-matrix) for
the cases, expected results and fixture requirements. Repeat the client and
attempt sections as needed. A blank field is not a result. This worksheet does
not authorize a lab or execution and does not establish qualification.

Keep credentials, file contents, raw authentication records and host inventory
dumps out of the worksheet and linked receipts.

## Run and fixture

- Run, operator, authorization and procedure revision:
- Signed source and suite revisions, binaries, package versions and OS build:
- Service identity, configuration digest, execution times and time limits:
- Disposable pool and child filesystem, GUIDs and mount:
- Reviewed grant, UID, primary GID, dedicated group and sole membership:
- Independent identity and ACL baseline, observation times and tool versions:
- Sentinel, unrelated service and export controls:
- First-use exit status, sanitized diagnostic, output completeness and delivery result:
- Mount source, path, type, FSID and read-only status before and after:
- Root identity and ownership before and after, observation times and sources:
- Complete first-use report reference, if available:
- First-use independent comparison, blockers, pending items and missing evidence:

## Client context

Give each session or login attempt a short label. Reuse that label for
operations in the same session. For a failed login, leave the session absent
and record where the attempt stopped. Use a new label after rotation.

- Context label, time, fixture state and service generation:
- Credential generation or role only, without secret material:
- Client, OS build, client and mount versions, mount options:
- Server identity, negotiated dialect, signing and encryption:
- Role and session, if established, or failed login and its context:
- Fresh server login observation and matching principal or refusal:
- Evidence references and limitations:

## Attempt

Copy for each fixture state, client, role, object and operation. Link the
ordinary file read to each restricted file attempt in the same session.
For rotation, link each old handle and reconnect to the withdrawal evidence
and record fresh attempts for the replacement credential.

- Attempt label, case, stage, time and related attempts:
- Context label, grant and fixture state:
- Object and parent identities, generations and handle where applicable:
- Operation and expected result:
- Client result, byte count and whether a listing was returned:
- Server result, reason for denial and bytes committed where applicable:
- Current identity and ACL observations against baseline, times and sources:
- Before and after state, including relevant names, rights, sizes and digests:
- Result (pass, fail, skip or unverified), evidence references and limitations:

## Coverage and preservation

List the required client and case cells that remain missing, skipped or
unverified. Include their reasons and links to the relevant attempts.

- SMB-T02 identity and permissions:
- SMB-T03 exchange and denial:
- SMB-T04 inheritance and isolation:
- SMB-T09 withdrawal, rotation or removal, where applicable:
- Per-case sentinel and unrelated service and export observations before and after:
- Preserved data, ownership, ACLs and other relevant controls:
- Failures, uncertain outcomes and useful diagnostics:
- Stop reason, containment, reconciliation and job outcome:
- Authorized teardown of sessions, processes, mounts, credentials and fixture:
- Independent cleanup checks and any unverified cleanup:
- Compact receipt link and remaining qualification gates:
