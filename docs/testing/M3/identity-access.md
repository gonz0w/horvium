# Record identity and SMB access qualification

Use this record for the identity and permission checks under
[#150](https://github.com/gonz0w/horvium/issues/150). SMB-T02 and SMB-T03
cover identity (M3-SMB-ID-001). SMB-T03 and SMB-T04 cover file exchange,
denial, inheritance and isolation (M3-SMB-ACCESS-001). SMB-T09 covers
withdrawal, credential rotation and permanent removal of the root grant
(M3-SMB-REVOKE-001). The
[M3 Test Design](../../milestones/M3/TDD.md#fixture-and-client-matrix) owns
the fixture, client matrix and complete cases. This record does not authorize
provisioning or execution. A lab and its native and client work need separate
approval. The [first-use procedure](first-use.md) covers the independent host
inspection, which alone cannot establish SMB access or denial.
Use the [blank worksheet](identity-worksheet.md) to organize the observations
for a separately authorized run.

## Identify the run and fixture

Use the separately approved isolated lab and disposable FreeBSD 15.1/amd64
fixture in the Test Design. Record the source commit, binary identities, OS
build, test operator, procedure revision and execution times. Identify the
disposable pool and child filesystem, their GUIDs and mount, the unshared
sibling sentinel, and the unrelated service and export used as continuity
controls. Record expected values outside the target filesystem. Do not use
operator disks, datasets or backup history as fixtures.

Identify synthetic file user A, dedicated group, authenticated nonmember B,
independent administrator and anonymous client by their roles. Record the
independent native observations of A's UID, primary GID, dedicated group and
GID, sole membership, effective identity and root and nested ACLs. Include
observation times, tools and versions. Link the first-use report and its
independent comparison when available. Record its blockers and pending items.
Keep credentials, file contents and host inventory dumps out of the receipt.

For each client cell, record the client and OS build, client and mount versions,
mount options, negotiated dialect, signing, encryption and server identity.
Identify the role and, where established, the session for each attempt. Use separate
sessions and clean credential caches as specified in the Test Design. Link the
server-side evidence of a fresh login to the matching principal and session.
For B, record successful authentication to the same instance before the share
denies access. A missing or incompatible client leaves that matrix cell open.

## Record each case

Use a separate row or receipt for each fixture state, client, role and attempt.
Record the observation time, reviewed and current identity and ACL evidence,
object and session, operation, expected result, actual result, and references to
supporting evidence. Use the following cases from the adopted design.

| Case | Evidence to connect to the result |
| --- | --- |
| Identity or ACL drift | Record the reviewed and changed values for each group membership change, UID or SID replacement under the same name, disabled A, substituted administrator and root ACL change. Record the refusal before activation and the observed effects. |
| Credential separation | Record the management credential's SMB login attempt and A's host administration attempt, with the actual outcomes and corresponding identity evidence. |
| Allowed access | Record A's successful file-user session and the effective UID, group and ACL for root and nested objects. First confirm an uncached read of the ordinary sibling file matches the expected size and digest. |
| Stricter file | In the same share-allowed session, record separate read, write and truncate results for the restricted sibling. Each requires a filesystem denial, zero bytes transferred and unchanged contents and ACL. |
| Other principals | Record B's successful authentication to the same instance and the resulting access denial. Record the anonymous attempt and actual result separately. |

Pair each client observation with its server evidence. For the two sibling
files, record the grant, exact names, object identities and generations, ACL
fingerprints, sizes and content digests before and after the attempts. Record
the measured byte count and the server's reason for each denial. An unexpected
transfer or modification is a failure even if the client displays an error.

The [engineering design](../../milestones/M3/EDD.md) describes the synthetic
stricter-file comparison and its evidence boundaries. A failed connection,
failed authentication, missing file or unidentified cause does not establish
filesystem ACL denial. If the cause or binding to the session and object cannot
be established, record the result as unverified. Do not infer a native or
client result from a synthetic comparison.

## Record exchange and denial

For SMB-T03, use a separate receipt for each direction and client attempt.
Link each receipt to the run, fixture and client details above. Identify the
file-user session, disposable objects and expected lengths and digests without
including file contents. Record each client operation and result, then link the
independent server observation after each close.

1. As A in Finder, create a nested directory and a file with deterministic bytes.
   Close it and record the name, length and digest seen on the server.
2. Reopen the file on Linux as A and compare its length and digest. Record the
   append and rename. After close, compare the server's name, length and digest
   with the expected values. Read the renamed file back in Finder and compare
   its length and digest with the expected values after the append.
3. Repeat the exchange with a new file, starting on Linux and reopening on
   Finder. Record the same comparisons and the Linux readback.
4. Record the length and digest after truncation and close. After deleting a
   disposable child, verify its entry is absent on the server. Keep a known
   file for the denial checks and verify that A can still read it.

From each client, record separate attempts to connect and to access the known
file by name as B, anonymously and as A with a wrong secret. Bind
B's successful authentication to the same server instance and record the
subsequent share denial. Record authentication failure separately from an
authenticated access denial. For every attempt, record the observed response,
whether any data or directory listing was returned, and the server-side hashes,
ACLs and entries before and after. Denial requires no data or listing and
unchanged hashes, ACLs and entries. If the result or its binding cannot be
established, record it as unverified.

## Record inheritance and isolation

For SMB-T04, link each client session and object to the run and fixture above.
For Finder and Linux separately, record creation of files and directories two
levels deep. For each object, record its name, type, parent, owner and inherited
rights. Compare independent server observations with the
[reviewed ACL policy](../../milestones/M3/EDD.md#grant-access-without-granting-control).
Verify that root still owns the share root and A's bound UID owns the new
objects. Check the dedicated group's effective rights on each child. The
owning GID alone cannot establish inheritance. Record the expected and
observed rights and their sources.

Compare client and server modification times at the recorded client precision.
Compare the name sent with the name read back, including names with spaces
and a supported non-ASCII name.

On each client, record the object, operation, expected denial and actual
result for each attempt by A to change the ACL, transfer ownership, grant B
access, remove the share root or follow a link to the sibling sentinel.
Record the expected restriction
and actual result for snapshot and alternate stream checks. Link independent
before and after observations of the affected objects, sentinel and unrelated
export. Include the relevant ownership, ACL, content and entry evidence needed
to identify any change. Report a mismatch, forbidden access, data disclosure
or unexpected change as a failure. If an observation or its binding to the
object and session cannot be established, record the case as unverified.

## Record retirement and withdrawal

For SMB-T09, record the fresh authorization for the specific retirement and
identify the reviewed grant, account and credential generation, dataset, root,
ACL and preserved objects. Link the observations to the run and fixture above.
For credential retirement, record the reviewed account mapping and independent
observations of the scoped credential's status before and after retirement.
Link the retired generation to the server's authentication result for a fresh
login attempt. A share denial alone cannot establish credential retirement.
Keep secrets and raw authentication records out of the receipt.

Link the service withdrawal evidence owned by
[#151](https://github.com/gonz0w/horvium/issues/151). It must identify the old
writable handle on one client and the pending reconnect on the other. Record
uncached reads and writes through the old handle, the reconnect attempt and
the attempt to open a fresh session separately. Record server
denial and bytes committed after revocation, including the observations after
service restart and credential retirement. The expected result is denial and
no new bytes committed. A failed session closure prevents a successful result.
Do not treat a changed configuration as proof of withdrawal.

For permanent removal, link the withdrawal and restart results to the later
ACL observation and fresh denial. Compare the same dataset and root, the root
grant and projected inheritance, and the child ACLs with the reviewed baseline.
Record the newer ACL revision and the identity used for the comparison.
Verify removal of the root grant and projected inheritance, full root denial
and unchanged child ACL decisions. Compare independent observations of data,
ownership, descendants and unrelated accounts and services before and after
removal to confirm preservation. Do not recursively rewrite child
ACLs. Retirement does not authorize reuse of identifiers. Retired IDs remain
quarantined while a file, ACL or restorable copy refers to them.

Record failures and unknown outcomes with their evidence. If closure or
containment cannot be established, preserve the actual result and follow the
design's [isolation and reconciliation requirements](../../milestones/M3/EDD.md#contention-changes-and-recovery).
Do not infer success from a missing observation or automatically restore
access. A previously downloaded copy cannot be recalled.

## Record credential rotation

Record who authorized the rotation and which grant, account, run and original
handle they reviewed. Identify both credential generations without recording
secrets. Use the [withdrawal evidence](#record-retirement-and-withdrawal)
to show when old access ended and how denial was verified through restart
before the new grant.

For the new grant, verify that the newer credential maps to the same account
by Samba name and SID. Confirm the ACL is unchanged from the reviewed
baseline. After replacement, link each client's results to server evidence
for the same rotation and service generation.

| Access path | Evidence to record |
| --- | --- |
| Retired credential | A fresh login refusal on each client and continued denial for every old session and handle. |
| Replacement credential | A distinct new session on each client and fresh results for file exchange, nested directories, contention, outsider denial and isolation. |

Compare the complete tree with the approved baseline, including the files
identified by old handles. Record the observed differences and limitations.

Only permanent removal calls for removing the root grant. Record a refusal
if the baseline changes before intent. If a check fails after intent, keep
the outcome uncertain and preserve evidence for reconciliation without replay or
automatic regrant. A historical rotation record alone does not establish the
later access checks. The Test Design's portable comparisons are synthetic and
do not establish real service, ACL or client behavior.

## Preserve the outcome

For each case, record pass, fail, skip or unverified with the actual result and
limitations. Record the sentinel and unrelated service and export observations
before and after the case. Stop the affected case if fixture identity is
uncertain, an unexpected effect occurs, observations cannot be reconciled or a
required control fails. Preserve useful diagnostics and record authorized
teardown, including any unverified cleanup. Retire verified run-owned disposable
media under the existing retention policy.

Link the compact receipt to #150. Keep missing cases and the wider native,
client, browser, accessibility, recovery and end-to-end gates open. This record
does not itself establish a supported configuration or complete those gates.
