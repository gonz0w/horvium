# PRD for one local SMB share

Cam (`@gonz0w`) adopted this document, the [engineering design](EDD.md) and
[Test Design](TDD.md) at `5332e95` on 2026-12-26 in [PR #511](https://github.com/gonz0w/horvium/pull/511#issuecomment-8099081449)
for [#149](https://github.com/gonz0w/horvium/issues/149). Native and client
execution retain separate authority and acceptance gates.

## Operator outcome

An operator selects one enrolled, dedicated, empty ZFS filesystem and gives one
existing local user read and write access through SMB. The operator can review
the selected filesystem and identity, apply a validated share configuration,
check access from Finder and a Linux client, and remove access without deleting
file data. The service continues independently when management restarts.

This bounded first-release path provides a starting point for M3. The parent
[sharing acceptance gate #132](https://github.com/gonz0w/horvium/issues/132)
remains open until its wider identity, protocol and client evidence is complete.
The adopted design does not qualify FreeBSD, Samba or a client version.

## Requirements

Local identity discovery helps an authenticated operator inspect users, groups and
possible dedicated-group candidates before sharing. A candidate requires the user
to be the sole local member. Discovery alone does not establish sharing eligibility.
Operators can bring candidates to the top of either identity list and start
the same permission preview from a group or a user.
Operators can look up an exact local name, follow memberships in either
direction and inspect both identities from the permission preview without
switching observations.
Operators can narrow either list to entries with sharing candidates and tell
an empty search from a check that needs a fresh observation.
Operators can filter Users by UID and Groups by GID to inspect local records
for an ID reported by first-use inspection. All matches remain visible, including
duplicate IDs. An ID filter alone does not select a record.
From identity details and permission preview context, operators can follow a
UID or GID link to all matching local records in the same observation. The
primary GID remains available for this lookup when its group name is unresolved.
The dedicated group's GID is separate when it differs from the primary GID.
An ID list narrowed by name or candidates also offers the ID-only lookup.
Operators inspecting a dataset can find a candidate by part or all of a user or
group name and preview the pair's permissions. They can return to the same
filtered page and search mode to compare another account without finding the
dataset again.
They can also filter candidate pairs by exact UID, primary GID and
dedicated-group GID, combined with name and membership. The primary GID can be
compared with `Candidate.PrimaryGID` in the first-use report. From those filters
they can inspect all local records with each ID in the same observation,
including when no pair matches. The ID lookup does not select a record.
When a selected user has multiple candidate groups, operators can open the
same dataset's candidate list filtered to that user's UID. They choose a pair
deliberately. This comparison is also available after an unchanged recheck.
They can see whether each candidate group is the user's primary or a
supplementary group and filter the candidates by that relationship. Candidate
rows and the preview identify the user's primary group and GID separately from
the candidate group. A resolved primary group links to its exact record in the
same observation. An unresolved primary group still shows the primary GID.
Before choosing an account, they can review the selected dataset's pool name,
GUID, reported state, mount observation and blockers, including when no
candidates match. They can search pools in the same observation and compare
the GUID before choosing a pool from the results.
For a confirmed mount, the observation includes read-only status and nested
mount count.
An empty blocker list still leaves independent checks to complete.
From the candidate list, operators can inspect either identity or search all
local users and groups for the applied name, including blocked records, in the
same observation. An empty candidate result does not establish that an
identity is missing.
Before selecting a dataset, operators can compare observed used, available and
referenced bytes, pool name, GUID and health, mounts and blockers across the
visible rows in the permission picker. Confirmed mounts include read-only status and nested
mount count. Unavailable observations do not imply either value. The same byte
values appear when choosing an account, in the selected preview and in an
unchanged recheck preview. These values do
not establish first-use emptiness or access.
Each row with a matching pool can search for that pool in the same observation.
The selected preview and unchanged recheck preview offer the same pool search.
Search results may contain similar names and do not preselect a pool.
Operators can return from a preview to the same results and clear a filter
without starting over from Users or Groups.
An authenticated operator can review a read-only permission preview for an exact
observed user, candidate group and dataset. Blockers and independent pending checks
remain visible. This partial SMB-T02 outcome grants no access.
An operator can recheck the selected preview against a newer observation and see
whether the selection changed before choosing it again. An operator can request
collection from a selected preview and continue to the same comparison without
recovering the original selection from browser history.
If a newer observation is already available, the Console shows the comparison
immediately. A changed selection withholds proposed rights. An unchanged
selection advances the preview to the newer observation.
If a permission preview, dataset-first candidate picker or recheck encounters an
expired or unavailable observation, operators can start again from the current
Users or Datasets observation. They request collection if needed and reselect.
The same recovery is available when a selected preview's collection request
is rejected because the observation expired or became unavailable. The stale
preview is withheld and the rejected request does not start collection.
When a selection changes, operators can look up the original identity names and
search the original dataset name in the comparison's current observation before
checking identifiers and selecting again. The Console shows the original UID,
primary GID, dedicated GID, dataset GUID and pool GUID together even when only
one field changed. Changed numeric UID, primary GID and
dedicated GID values link from the comparison to matching local records
in the current observation. When a selected user or dedicated group is missing,
the comparison keeps its former IDs and reports that their bindings are no longer
observed. The old primary GID can still match a group. Names and IDs can be missing
or reused, and IDs can match multiple or blocked records. Only numeric values link
to ID searches. A lookup does not select a record.
When the selected dataset or pool is no longer observed, the comparison retains
its former name and GUID. It checks the original pool independently when the
dataset is missing and reports a changed pool GUID or health. Mount comparisons
require both records. The changed result withholds the preview and its pool search
and first-use inspection reference until a new selection is made.
The preview reports available mount observations and withholds proposed rights
when those observations identify a blocker or cannot be used.
The preview and both pickers also flag an observed ancestor mount that is not
ZFS or UFS, or an exact `.zfs` component in the dataset or mount path. They
retain the mounted facts and other blockers. A recheck reports changes to these
blockers. A blocked selection does not offer the first-use reference.
An operator can inspect the selected filesystem locally before first use without
changing it. This inspection does not authorize a grant.
An unblocked mounted selection provides a first-use inspection reference with
the dataset, mount, selected user, UID and primary GID, dedicated group and GID,
and candidate membership. Operators compare each report candidate's name, UID
and primary GID with the selection. They compare membership only when the report
identifies the same group name and GID. The same reference appears after an
unchanged recheck.
A fixed command example uses
operator-supplied variables. Blocked and changed selections do not offer it.
When supported, inspection presents ordered NFSv4 ACL entries and conservative
blockers for review. Operators can compare numeric owner and named ACL IDs
with local names and identify missing, ambiguous or unavailable matches.
They can also see which local file accounts the allow entries identify and
spot conflicting candidates before comparing them with the selected user.
For a group-based candidate, the inspection reports whether that account is a
primary or supplementary member. Operators compare membership with the preview
when both observations identify the same group.
An indexed warning for qualifying `group@` inheritance remains available when
local directory records change or cannot be read during inspection.
Inspection also flags ACL entries that could allow a non-owner to delete the
share root or allow execution on inherited files. The warnings identify entries
for review. Effective rights still require independent verification.

| ID | Observable result |
| --- | --- |
| M3-SMB-SCOPE-001 | The share targets one enrolled, dedicated, empty ZFS filesystem. Fresh identity and mount checks confirm that it is the selected filesystem. The operation refuses conflicting or overlapping exports and does not modify other datasets or existing shares. An observed name alone grants no authority. |
| M3-SMB-ID-001 | The share uses one existing qualified non-administrator local user and a dedicated local group with that user as its only member. A scoped SMB credential is separate from management authentication. [#150](https://github.com/gonz0w/horvium/issues/150) owns identity, credential and root ACL prerequisites. Account creation is outside this slice. Missing, changed or ambiguous identity, membership or credential prevents application. |
| M3-SMB-ACCESS-001 | The authorized user can read, write, create, rename and delete within the share. New files and directories inherit the adopted access policy. A different user and an unauthenticated client cannot read or change data. The user cannot grant access to another identity or escape the selected filesystem. Access depends on both service policy and the verified filesystem ACL. |
| M3-SMB-APPLY-001 | An authorized operator reviews the share, identity, permissions and effect before application. Horvium validates an isolated owned configuration and its prerequisites before making it active. Invalid input or failed validation leaves the prior working configuration available. A failed or uncertain activation is visible and blocks another change until reconciled. Unrelated service configuration is preserved. [#151](https://github.com/gonz0w/horvium/issues/151) owns the SMB configuration and service outcome. |
| M3-SMB-CLIENT-001 | Finder and Linux clients exercise allowed and denied access, file and directory operations, metadata, inheritance, concurrent access and conflicting locks. The Test Design records exact client and server versions and actual results. BSD client interoperability remains a broader M3 acceptance gate. |
| M3-SMB-RECOVERY-001 | A management outage does not stop an already running file service. A restart or failed reload reports actual observed state. Configuration or identity drift suspends further changes until the operator resolves it. Restoration of a prior configuration is verified before reporting recovery. Unknown outcomes remain visible and do not become success through retry alone. |
| M3-SMB-REVOKE-001 | Revocation closes the share to new access and addresses existing sessions and open handles before success is reported. The scoped credential and mapping are retired through their own reviewed lifecycle. Revocation preserves dataset contents, ownership and unrelated identities or services. |

## Boundary and decisions

This packet specifies a dedicated empty filesystem, one existing user and a
single-member group so that the first permission outcome can be examined before
supporting shared groups or adoption of populated trees. The engineering design
sets out the adopted ACL, service ownership, publication and recovery rules.

The slice excludes account creation, populated or overlapping exports, multiple
users per share, guest access, directory services, cross-protocol sharing, NFS,
SFTP and a Shares dashboard. These exclusions do not remove the wider M3 and
release requirements. The existing M1 continuity fixture used a private read-only
share in disposable guests. It does not establish the access, ACL, locking or real
client behavior required here. See the [continuity evidence](../../testing/M1/file-continuity.md).

The current target for future qualification is FreeBSD 15.1/amd64. Each result
must bind its actual source, package, target, client and fixture versions. Samba
packaging, licensing and security maintenance require their existing
[dependency review](../../engineering/dependency-policy.md#fixture-only-native-file-daemons).
No package selection or additional service is approved by this packet.

Before a rollout, the identity and storage prerequisites, actual FreeBSD behavior,
client access and denial, recovery and security checks in the Test Design must
pass on disposable fixtures. Unsupported or unobserved behavior remains open.
No test, deployment or live host change is authorized by this packet.
