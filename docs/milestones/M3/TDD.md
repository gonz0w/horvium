# Test design for one local SMB share

Cam adopted this test design at `5332e95` on 2026-12-26 in [PR #511](https://github.com/gonz0w/horvium/pull/511#issuecomment-8099081449).
[Issue #149](https://github.com/gonz0w/horvium/issues/149) links the
[PRD](PRD.md) and [engineering design](EDD.md). Adoption does not authorize
native or client tests or qualify a client. All native and client cases remain pending.

## Local identity discovery

Exercise authenticated Users and Groups pages, their APIs and the inventory CLI
against one shared generation. Verify user and group details, sole-local-member
candidates, blockers, pending checks, name and numeric-ID sorting, filtering and
pagination. Check stale observations withhold candidates and unavailable observations
are distinguishable from an empty successful result. Verify the fixed public file
inputs and unprivileged read-only boundary. Native and browser qualification remain
separate pending gates.

Follow primary and supplementary membership links in both directions and
open each identity from a permission preview in HTML and HTMX. Check that
links preserve the generation and allow inspection of non-candidates.
Compare exact, partial, case-mismatched, missing and blank names. Check
candidate filtering, stale records, explicit selections and invalid queries.

On Users and Groups, filter by exact UID and GID in full HTML and HTMX. Cover
blank, zero and the maximum supported value, malformed and duplicate query
parameters, leading zeros and out-of-range values. Include duplicate IDs and
blocked records, combinations with name, exact-name and candidate filters,
counts, paging and selection links. An ID-only filter must not select a record.
Check missing, stale and unavailable observations and confirm that lookup does
not collect or grant access. Keep the filter out of storage, API and CLI queries.

Follow UID and GID links from user and group details, the dataset picker,
selected preview and same-observation and unchanged rechecks in full HTML and
HTMX. Include an unresolved primary group, a different dedicated group, blocked
records and duplicate IDs. From an ID list narrowed by name or candidates,
follow the ID-only lookup. Verify the displayed generation and ID are retained,
other filters and page settings are cleared, no record is selected automatically,
and an empty result remains possible. Preserve exact-name navigation, changed
recheck withholding and freshness handling. Confirm no collection or grant.

For candidate discovery, check primary and supplementary sole members, blocked
and shared groups, and a sole member without the corresponding candidate.
Exercise candidates first on both lists with filtering, descending order and
page boundaries. Verify stale rows hide candidate names and links and return
to name order. Follow a group detail preview from full HTML and HTMX into
the same generation's dataset picker. Check the optional group field through
the inventory API and strict CLI decoder.

Apply **Candidates only** on Users and Groups with a name filter and a small
page size. Check totals, numeric ordering, later pages and selection links.
Open the permission preview in full HTML and HTMX. Distinguish no matches from
stale, superseded and unavailable observations. Verify no candidate rows or
counts leak through stale links. Reject duplicate and malformed filter values
and keep the Console option out of storage and API queries.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-SCOPE-001, exercise the
partial SMB-T02 read-only permission preview. Follow a candidate group from user
detail, filter and page datasets, select an exact dataset and compare its preview
with the authenticated API and CLI at the same generation. Verify identities,
dataset and pool names and GUIDs, intended rights and denials, blockers and pending
independent checks. Reject missing or mixed selections and stale generations, and
withhold intended rights for blocked records. Cover printable ASCII identity names.
Verify no write or grant occurs. Native and browser qualification remain pending.

Start at a selected dataset and follow the account picker into that same
permission preview in full HTML and HTMX. Compare another account without
reselecting the dataset. Cover more than 50 pairs, ordering, numeric IDs,
user and group searches, resetting an empty search, excluded accounts,
blocked datasets, missing pools and stale or superseded observations.
Reject mixed selections and unknown GUIDs. Verify cached reads and unchanged
API inputs. Check keyboard operation and narrow layouts at final qualification.

Verify primary and supplementary membership for candidate pairs and the selected
pair in the dataset picker, permission preview and unchanged recheck. Before
account selection, compare each candidate row's primary group and GID with its
user and candidate group, including a supplementary candidate and an unresolved
primary group that still shows its GID. Follow the resolved primary group link to
its exact name in the same observation. Verify name searches still match only
the user or candidate group and retain filtering and paging behavior.
Exercise full HTML and HTMX and preserve stale handling and changed-selection
withholding. The display does not establish effective membership or access.

From a selected preview for a user with multiple candidate groups, follow
**Compare groups for this user** in full HTML and HTMX. Verify the first
candidate page retains only the dataset GUID, observation and UID, and selects
no pair. Check a single candidate omits the link, the ordinary return link keeps
its prior behavior, an unchanged recheck offers comparison and a changed
recheck does not. In an unblocked first-use reference, check the selected
candidate membership and compare the report only for the same group name and GID.

Filter candidate pairs by primary and supplementary membership, alone and
with partial and exact name searches. Verify the default includes both types,
filtering occurs before paging, and **Apply** starts at the first page. Follow
page links and **Choose another account** in full HTML and HTMX and confirm the
membership filter remains selected. **Clear filter** resets the name, exact
option and membership filter. Check empty results and identity search links,
which retain the name and exact mode without the membership filter. Reject
invalid or duplicate membership values and return fields without both candidate
filter and offset. Keep API and CLI behavior unchanged.

Filter dataset-first candidate pairs by exact UID, primary GID and candidate GID,
separately and together with name and membership filters. Include a supplementary
group whose GID differs from the user's primary GID and compare the latter with
`Candidate.PrimaryGID`. Cover blank, zero and the maximum
supported ID, malformed, duplicate, leading-zero and out-of-range inputs.
Check totals and paging after filtering, empty results, and the same-observation
ID-only Users and Groups links, including blocked records and no preselection.
Show one Groups lookup when both GID filters have the same value and separate
lookups when they differ.
In full HTML and HTMX, verify page links and **Choose another account** retain
all ID filters and **Clear filter** resets them with the other filters. Verify
the UID-only group comparison clears the primary GID filter. Reject invalid
return fields. Preserve API and CLI inputs and qualification limits.

Before choosing an account, compare the candidate picker's pool name, GUID,
reported state, mount path or state, read-only status, nested mount count and blockers with the
selected permission preview. Cover healthy and blocked datasets in full HTML
and HTMX, including an empty search
and a later page. Keep blocked previews inspectable, identify further checks
when no blockers are observed, and retain missing-pool and stale handling.
Verify that the display causes no collection, grant, API or CLI change.

Compare pool names, GUIDs and reported states across both pickers, selected
previews and unchanged rechecks in full HTML and HTMX. Follow **Search pools**
from each, and verify the same generation and pool name substring filter with
no preselection. Include similar pool names and compare GUIDs. Cover blocked
datasets, empty and later picker pages, stale observations and a missing pool
record. A missing pool offers no pool search or dataset selection. Changed
rechecks keep rights withheld and require reselection. Verify that searches
do not trigger collection or change API and CLI behavior.

Compare distinct observed used, available and referenced byte values across
the dataset picker, candidate picker, selected preview and unchanged recheck
preview in full HTML and HTMX. Sort dataset rows by available and referenced
values and verify their order against the displayed values. Cover empty and
blocked rows, missing pools, paging and changed recheck withholding. Confirm
that capacity values do not establish first-use emptiness or access and that
no additional collection, grant, API or CLI change occurs.

Open a candidate from a filtered later page. Follow **Choose another account**
back to the same dataset, generation, filter and page in full HTML and HTMX.
Compare another candidate and clear the filter to return to the first page.
Check direct, identity-first and rechecked previews return to the first
unfiltered candidate page. Reject partial, duplicate and invalid candidate
return fields and keep them out of the API.

Search candidate pairs by an exact user or group name in full HTML and HTMX.
Check full, partial, case-mismatched, missing and empty names against substring
search. Verify matching before paging and that Apply starts at the first page.
Follow page links and **Choose another account** with exact mode selected, then
clear the filter and mode. Exercise no-match recovery by correcting the name or
clearing **Exact name** and applying. Reject invalid or duplicate exact values
and `candidate_exact` without both return fields. Keep the option out of the API
and CLI and retain stale and unavailable observation checks.

From populated and empty candidate results, follow **Search Users** and
**Search Groups** in full HTML and HTMX. Verify the same generation, applied
partial or exact filter, first page and cleared **Candidates only** state.
Inspect a blocked identity and its memberships, and distinguish a missing
identity from an empty candidate result. Follow each candidate user and group
name to the exact matching detail. Exercise empty filters and stale or
superseded observations without adding collection calls or changing preview,
API and CLI behavior.

Compare visible picker rows with selected previews for mount path, read-only
status and nested mount count for confirmed mounts. Cover unavailable, missing,
ambiguous, read-only, nested and overlapping mounts. Verify pool-root
and unhealthy-pool blockers accumulate with mount findings. Keep blocked rows
inspectable and omit selection links and mount details when the pool is absent.
Check filtering, paging, escaping, full and HTMX responses, stale and superseded
generations and unchanged collector call counts. Check narrow screens and
keyboard navigation during final browser qualification.

Open a dataset from a later filtered page in descending usage order. Follow
**Choose another dataset** back to the same results in full HTML and HTMX.
Check **Clear filter** on populated and empty results. It keeps the account,
group, generation, sort, order and page size and returns to the first page.
Reject partial, duplicate and invalid return fields and keep them out of the API.

For M3-SMB-ID-001, M3-SMB-SCOPE-001 and M3-SMB-ACCESS-001, exercise the
partial SMB-T02 recheck through the Console, authenticated API and CLI. Cover no
newer observation, unchanged selection with an updated preview, and changed
selection with before and after differences, withheld rights and reselection.
For a changed selection, follow **Look up user**, **Look up group** and
**Search datasets** in full HTML and HTMX. Verify the comparison's current
generation, exact identity names, substring dataset search and no dataset
preselection. Cover missing and reused names, noncandidates and changed IDs or
GUIDs. For changed UID, primary GID and dedicated GID, follow both before and
after ID links in full HTML and HTMX and verify the current generation and exact
filter. Cover reused and missing old IDs, duplicate and blocked records, and no
automatic selection. Remove the selected user, dedicated group and both in turn.
Check former UID, primary GID and dedicated GID values in the JSON changes and
full HTML and HTMX, with **No longer observed** for the missing bindings. Follow
the former numeric IDs into the current generation, including a primary group
that still exists and reused or absent IDs. Check the missing marker has no ID
link. Require deliberate reselection and keep the fresh Users fallback. Confirm
that no proposed rights or automatic preview appear in the changed result.
For storage-only and missing-identity changes, verify **Original identifiers**
shows the baseline UID, primary GID, dedicated GID, dataset GUID and pool GUID
together in full HTML and HTMX. Check the help directs comparison before
reselection. Keep the differences and current lookups available, with no preview
or automatic selection. Confirm the JSON and CLI results remain unchanged.
Remove the selected dataset and pool separately and together. Verify their former
names and GUIDs and **No longer observed** values in JSON, full HTML and HTMX.
With the dataset absent, cover a surviving pool with unchanged values and one
with a changed GUID and health. Confirm mount comparisons are omitted when either
record is missing and that a changed result withholds pool search and first-use
inspection. API and CLI inputs and the JSON result shape remain unchanged.
For expired and unavailable Console GETs on the permission preview,
dataset-first candidate picker and recheck, exercise full HTML and HTMX.
Verify the alert offers **Choose from the current Users observation** and
**Choose from the current Datasets observation** with no old selection,
generation or filters. Confirm collection guidance, withheld preview and no
automatic collection. Check other errors, refresh submissions and API and CLI
behavior remain unchanged.
Vary selected names, IDs, primary and supplementary groups, membership, pool and
dataset GUIDs, pool health, visible mount checks and blockers. Usage changes alone
do not change the selection. Cover current and retained prior baseline, expired,
stale and unavailable observations and unchanged normal preview generation rules.
Verify no writes, retention extension or new authority. Native, browser and
end-to-end qualification remain pending.

Submit the selected preview collection form with and without HTMX. Check the
fixed recheck destination, original selection, repeat submissions during and
after collection, updated baseline and changed-selection recovery. Reject
unknown, duplicate, incomplete, expired and mismatched input without collecting.
When a newer observation is already available, verify HTMX replaces the
workspace with the validated comparison and replaces the URL with its recheck
GET. Confirm that changed selections withhold proposed rights, unchanged
selections advance the baseline, and neither starts another collection. When
the generation is unchanged, including during an active collection, confirm
the status and recheck link remain available. The standard form still redirects.
For an expired baseline or unavailable observation, require 409 or 503
respectively. Verify the standard form renders a full recovery page and HTMX
retargets the workspace. Both responses offer fresh Users and Datasets links
without the prior selection, generation or filters, and withhold proposed rights.
Confirm no collection begins. Preserve the other error and success paths and
the API and CLI contracts.
Keep existing CSRF and body limits. Check the ordinary refresh fallback for
unavailable mount observations and oversized form data. Verify the live status
announcement and keyboard navigation during final browser qualification.

For M3-SMB-SCOPE-001 and M3-SMB-ACCESS-001, cover the partial SMB-T01/T02
mount observation in the permission preview. Exercise mounted, missing, ambiguous
and unavailable states, including read-only and nested mounts. Withhold proposed
rights for unavailable or inconsistent observations, missing or multiple matches,
stacked or nested mounts, read-only mounts, root, management path overlap and
detected nullfs aliases. Cover observed non-ZFS/non-UFS ancestor mounts and
exact `.zfs` components in dataset and mount paths. Check component boundaries,
including similar names and unrelated mounts, and allow ZFS and UFS ancestors.
Preserve mounted facts and other blockers in both pickers and selected previews.
Verify changed blockers appear on recheck and withhold proposed rights and the
first-use reference. Exercise full HTML and HTMX and verify displayed values are
limited to observed facts. Confirm these checks use the existing observation.
Exercise two mount samples bracketing inventory collection and overlap with
`/etc`, `/boot`, `/dev`, `/root` and management paths.
Mount identity, path safety, exports, enrollment and ACL checks remain independent.
Native, browser and end-to-end qualification remain pending.

For the selected preview's first-use reference, check the dataset, mount, user,
UID, primary GID, dedicated group and GID in full HTML and HTMX. Include a
supplementary dedicated group whose GID differs from the primary GID. Verify the fixed command
uses quoted variables without inserting observed values. Cover same-observation
and unchanged rechecks. Withhold the reference for picker, blocked, changed,
stale and unavailable selections. Confirm it initiates no command, collection,
report upload or permission change, and leaves API and CLI behavior unchanged.

For the native first-use checks in SMB-T01 and SMB-T02, follow the
[disposable FreeBSD procedure](../../testing/M3/first-use.md). Record the
identity comparison separately from client access and denial. A completed
inspection alone cannot satisfy M3-SMB-ID-001.

For M3-SMB-SCOPE-001 and M3-SMB-ACCESS-001, require caller access to the
protected configuration and directory. Check for an exact, unique, unblocked
mount before and after inspection. Verify the descriptor walk follows no
symlinks. Check the bounded one-entry emptiness observation,
root ownership, NFSv4 ACL capability, output fields and omission of child names.
Require a complete newline-terminated JSON report on exit zero, including when
blocked. Inspection failure returns no report. Check that an output error or
short write returns nonzero with `output unavailable`. Partial output must be
discarded. [Check delivery](../../testing/M3/first-use.md#check-report-delivery)
before interpreting report fields. Unavailable, mismatched or unsafe targets
and changed mounts return nonzero. Verify no
token, network or writes and retain the GUID, enrollment and qualification gates.
The [mount and root cases](../../testing/M3/first-use.md#compare-mount-and-root-identity-cases)
record the fixture observations and completed ownership blocker separately.
In [`TestShareRootMountSamples`](../../../internal/service/share_root_test.go),
verify that a failed first sample prevents inspection. A failed second sample,
a change elsewhere in the mount table or a final selection conflict must
withhold the entire report even if the root read succeeded. These in-memory
checks leave FreeBSD mount behavior unverified.

In [`TestShareRootInterruptedInspection`](../../../internal/service/share_root_test.go),
cancel the context during either local identity read, the root read or the
final mount sample. Check the error at each stage and verify that no later
read runs. Even cancellation during the last identity read must discard the
completed root observations. Inject a root read error and a wrapped ACL
error separately. Require distinct diagnostics and a zero-value report for
every interrupted inspection.

For supported NFSv4 ACLs, verify the ordered array, one-based indices, principals,
numeric named-user and named-group IDs, entry types, rights and flag lists. Require
two matching reads from the held descriptor around the directory check and enforce
the 254-entry bound. Failed, malformed, unknown or changed ACLs return nonzero with
no partial report. Unsupported capability omits the array.
Compare the [sampling outcomes](../../testing/M3/first-use.md#compare-acl-sampling-outcomes)
on the native fixture. The portable
[`TestShareRootACLSampleBoundaries`](../../../internal/service/share_acl_test.go)
checks the entry limit, reordered or shortened second samples and read failures
with synthetic inputs. Verify that a failed first read, zero entries or more
than 254 entries prevent the directory read. A directory error prevents the
second ACL read. Check malformed entries separately during ACL decoding.

Check entry-indexed blockers for explicit broad `everyone@` access and non-owner control grants,
preserved earlier findings, separate pending checks and zero exit for completed
blocked inspection. Check an indexed finding for a non-owner allow entry with
`delete` applying to the root, and for any allow entry with `execute` and
`file_inherit`, including `owner@` and `inherit_only`. Cover `delete_child`
alone, traversal without file inheritance, non-allow entries and `inherit_only`
root deletion as negative cases. Verify these ACL findings survive changed or
unavailable local records, with numeric evidence preserved and candidates
withheld. Verify candidate behavior for stable records.
Inheritance, deny order and effective rights remain subject to
independent ACL review. Verify no ACL data is exposed over HTTP and retain native,
browser and end-to-end qualification gates.
The [first-use case table](../../testing/M3/first-use.md#compare-indexed-acl-findings)
connects these indexed findings with their controls for fixture evidence.

For local name matching, bracket the inspection with directory observations.
Check duplicate UID zero, equal user and group numbers, missing and duplicate
named IDs, symbolic principals, and preservation of existing blockers. With
changed or unavailable observations require one directory blocker, no names,
and unchanged numeric IDs. Confirm local matches independently on FreeBSD
before relying on them during the client access and denial checks.
The [first-use identity cases](../../testing/M3/first-use.md#compare-local-identity-matches-and-candidates)
separate local name matching from candidate review.

For the single-user review, compare direct user, sole supplementary member
and current owning group entries pointing to the same account. Check named
groups with primary and supplementary membership and the current `group@`
membership in the JSON candidate. Require numeric `PrimaryGID` for direct
users, named groups and current `group@` candidates. Change the primary GID
while retaining the UID and supplementary dedicated group, and verify the
reported value supports comparison with the preview. Omit `Membership` on a
direct user and omit the candidate for `inherit_only` `group@`. Compare the
reported membership with the preview only when the group name and ID identify the same group.
Check strict consumers can accept the added `PrimaryGID` field and optional
`Membership`. Check that a different account references both indices. Cover shared groups, blocked users, propagating
and inherit-only owning groups, deny and ancillary-only entries. Withhold all
candidates on directory drift or failure. For stable, changed and unavailable
directory observations, check one indexed inheritance blocker per `group@`
allow entry beyond ancillary reads with `file_inherit`, `directory_inherit` or
`inherit_only`. Cover combined flags, entries without those flags, deny entries
and ancillary-only rights. On directory drift or failure, retain the separate
directory blocker and numeric IDs without names or candidates. Retain the
independent native and client gates.

## Evidence needed for each requirement

| Requirement | Stable tests | Pass condition |
| --- | --- | --- |
| M3-SMB-SCOPE-001 | SMB-T01, SMB-T02 | Only the selected mounted filesystem can become reachable. Substitution and overlap leave existing exports unchanged. |
| M3-SMB-ID-001 | SMB-T02, SMB-T03 | One current authorized binding works. A stale or different binding fails. File credentials confer no management access. |
| M3-SMB-ACCESS-001 | SMB-T03, SMB-T04 | Both clients exchange exact bytes. Inherited rights match and outsiders cannot access data. |
| M3-SMB-APPLY-001 | SMB-T01, SMB-T05 | Review and independent validation precede effects. Invalid edits preserve the working service. |
| M3-SMB-CLIENT-001 | SMB-T03, SMB-T04, SMB-T06 | Cross-client metadata and content agree. Conflicting operations respect the lock and recover after release. |
| M3-SMB-RECOVERY-001 | SMB-T05, SMB-T07, SMB-T08 | Failures leave verified prior service or explicit containment and recovery work. Management restart preserves healthy file access. |
| M3-SMB-REVOKE-001 | SMB-T08, SMB-T09 | Revoke blocks existing and new access without deleting data. Recovery cannot restore a withdrawn grant. |

## Fixture and client matrix

Before implementation, write failing portable tests for typed intent, permission
decisions, configuration generation, validator errors, stale plans, bounded
observations and interrupted job transitions. Simulate native results only in
those tests. Use the [test levels](../../testing/strategy.md) below for actual
behavior. Require a separately approved, isolated lab with no operator data.

Use the pinned FreeBSD 15.1/amd64 target with a disposable pool, a dedicated
empty child filesystem and an unshared sibling containing a known sentinel.
Keep a second unrelated service and export as continuity controls. Use
synthetic local users A (member) and B (authenticated nonmember), an independent
administrator and an anonymous client. Prepare disposable credentials outside
the test log. Confirm B authenticates to the same instance from
server-side evidence before the share denies access. Do not grant B another
export on that instance.

| Client | Required observations | Scope |
| --- | --- | --- |
| macOS Finder | Connect by server and share, copy files in both directions, rename and delete, reconnect with fresh credentials. Use an instrumented process on the same mount for explicit locks and byte checks. | #149 path and #151 |
| Linux kernel SMB client | Mount with a separate credential context per principal. Repeat those operations, metadata checks and lock tests in both client roles. | #149 path and #151 |
| BSD SMB client | Pin an actual client and repeat the same allowed, denied, metadata and contention matrix. Record unavailable features individually. | Required for broader #151 and #132 acceptance |

Record exact OS builds, client and mount versions, options, negotiated dialect,
signing, encryption, server identity and authenticated session for each cell.
Use separate client sessions and clean credential caches. Verify a fresh
server-side login before attributing an outcome to a principal. A missing or
incompatible client leaves that cell open. The [M1 continuity test](../../testing/M1/file-continuity.md)
used a loopback guest read and cannot substitute for this matrix.

## Cases and observable results

**SMB-T01 · Review and target identity (T1–T3).** Capture configuration,
listeners, dataset GUIDs, mounts, ACLs and service observations before review.
Try an unauthorized actor, replay, expired grant, case-colliding name, changed
dataset under the same path, missing mount, populated initial target, nested
mount and overlapping NFS or SMB export. Race two conflicting submissions.
Each refusal must have no effect. At most one reviewed request can publish.
A valid grant creates only the owned configuration and intended exposure.
Reboot without the mount and verify the backing directory stays unreachable.

**SMB-T02 · Identity and permissions (T1–T4).** Change group membership,
replace a UID or SID under the same name, disable A, substitute an administrator
and alter the root ACL between review and publication. Reject each stale grant
before activation. Verify a management credential cannot log in to SMB and
A cannot administer the host. Inspect the effective UID, group and ACL for
the root and nested objects. Confirm the server denies a file with a stricter
filesystem ACL even when the share allows A.

Use the [identity and access record](../../testing/M3/identity-access.md)
to connect the native observations to each client result. Keep the stricter
file denial for A separate from the share denial for authenticated B in
SMB-T03. Neither result substitutes for the other.
The [blank worksheet](../../testing/M3/identity-worksheet.md) organizes these
observations and the related SMB-T03, SMB-T04 and SMB-T09 evidence.

The bounded [#150 pickup](https://github.com/gonz0w/horvium/issues/150#issuecomment-8099104217)
adds portable synthetic decision coverage for comparing the reviewed file-only
identity, dedicated group, credential binding and root ACL profile with fresh
typed observations. In [the portable tests](../../../internal/sharing/identity_test.go),
`TestIdentityMembership` accepts a single primary or supplementary member.
`TestIdentityInvalid` rejects unsafe mappings even if both observations agree.
`TestIdentityReviewDrift` rejects changes even when each observation is valid
on its own. The scoped [roster comparison](../../../internal/sharing/roster.go)
adds synthetic SMB-T02 coverage for primary and supplementary membership in both
directions. The user's group list must agree with independently collected primary
account records and group rosters. Exercise exact qualified group references
including generation, aliases, duplicates, stale references, hidden extra
dedicated-group members and drift with unchanged summary revisions. Reordering
must not change the decision. Mutate the original input after review and verify
that the reviewed baseline remains unchanged. Exercise the synthetic bounds of 64 total grantee
groups including primary and 256 bytes per name, without treating them as native
support limits. The existing credential and ACL checks remain required. This
does not establish native identity or ACL behavior,
client access or denial. Those real native/client checks remain required for
#150 acceptance.

For M3-SMB-ID-001 and M3-SMB-ACCESS-001, exercise the private portable
[permission planner](../../../internal/sharing/plan.go) using supplied
observations. Require explicit matching account, group and enrollment, a
preparing empty filesystem and a complete qualified root with the dedicated
group and no other rights. Accept an entirely ungranted root and an already
matching profile, showing the before and desired rights and whether a grant is
needed. Reject partial or unexpected rights and mismatched scope. Replan from
fresh evidence and refuse drift before use. Independently review the supplied
postconditions against the complete scope. Require a strictly newer ACL
generation for a grant and the same generation for an unchanged profile.
Keep the existing grant checks mandatory. These tests do not perform native
ACL writes, establish trusted observations or demonstrate real client access.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-REVOKE-001 and
M3-SMB-RECOVERY-001, exercise the private
[effective ACL comparison](../../../internal/sharing/effective_acl.go) as an
SMB-T02/T04/T08/T09 subset. Supply 108 normalized single-operation decisions
for the grantee including creator, dedicated group, guest and outsider across ten
root, nine projected-directory and eight projected-file operations each. Bind the
exact assignment, membership revision, service epoch, profile, held location
and ACL generation.
Rebuild and compare rights and reject missing, duplicate, unknown and extra
grants. Cover preparation, confirmation, rotation, recovery and removal. Require
full denial on the root and prospective children after withdrawal while preserving
existing descendants. These synthetic tests do not translate native ACEs, probe
files, establish a public interface, change the journal or qualify native/client
behavior.

For portable SMB-T02/T03/T04/T07/T08/T09, omit each of the 108 decisions
in turn from the access evaluation. Accept reordered decisions. Reject
stale scope or credential evidence and suspend on failed reconciliation.
A prior service instance at successor cutover must leave rotation uncertain
without replay. Change only the dedicated-group decisions on each object,
the restricted sibling, exchanged files, peer views and nested directories.
Repeat at outage and withdrawal checkpoints. Require root denial and
unchanged descendant decisions through terminal recovery.

For M3-SMB-ID-001 and M3-SMB-ACCESS-001, exercise the portable
[permission workflow](../../../internal/sharing/workflow.go) with supplied
providers as an SMB-T02 subset. Cover a successful change and unchanged profile,
explicit intent and operation binding, actor and authorization revision, finite
lifetime, a single pending review and single consumption. Refuse stale authority,
expired or mismatched review, changed preview and concurrent work. Require intent
acknowledgement before a conditional rights change and recheck after recording.
Require a fresh independent confirmation and completion acknowledgement before
reporting success. Exercise interruption and provider failures at each boundary,
including uncertain writes and acknowledgements. Verify that uncertainty blocks
new work and that read-only inspection distinguishes prior, desired and unknown
without clearing the block or replaying an effect. These synthetic cases do not
qualify actual authorization, persistence, reservations, acquisition, ACL writes
or native and client behavior. End-to-end tests remain deferred to final integration.

For M3-SMB-ID-001 and M3-SMB-ACCESS-001, exercise the portable permission journal
as an SMB-T02 subset using a synthetic byte store. Check explicit commissioning,
canonical bounded versioned records, checksum and installation binding, trusted
head matching and conditional replacement. Reject missing, malformed, stale and
foreign records. Reserve the operation before returning the preview, record intent
before the conditional change and record completion with the observed ACL
generation. Exercise failure and restart at each publication boundary. After
restart, reject old approvals, preserve the operation high-water mark, restore an
unresolved intent for inspection without replay and retain the terminal
disposition until the next reservation. These tests do not qualify production
durability, fencing, retained history, trusted observations, authorization or ACL
writes. Native and client checks remain pending, with end-to-end tests deferred
until final integration.

For M3-SMB-ID-001, M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise
the private [journal publication contract](../../../internal/sharing/publication.go)
as an SMB-T02/T08/T09 subset using in-memory providers. Check the supplied
exclusive fence, independently pinned installation and head, bounded reads and
canonical transition validation. Exercise exclusive staging, file sync and close,
predecessor and fence rechecks, conditional installation, directory sync, exact
readback and independent head acknowledgement. Inject failures at publication
boundaries and verify that a failed owner retires without replay or reset, while
ambiguous installation remains for reconciliation. Exercise the operator
lifecycle including suspension. These tests use no real files and do not qualify
production persistence or fencing, service effects or native/client behavior.

For M3-SMB-ID-001 and M3-SMB-ACCESS-001, exercise the private local selection
integration in `internal/sharing/local.go` as an SMB-T02 subset. Select the exact
account, dedicated group and enrolled target against a qualified binding. Build
the roster from a complete local revisioned inventory of supplied resolved users,
group references and supplementary UID/GID pairs. Independently compare the
selected user and complete group set with effective lookups and public records.
Cover synthetic bounds of 256 users, 256 groups and 64 groups per user including
primary. Reject aliases, duplicate IDs, dangling or duplicate edges and extra
dedicated-group members, including hidden primary and supplementary members.
Cover the dedicated group as either the
primary or a supplementary group, with the selected user as its sole member.
Require qualified group generations and matching public snapshots around
effective lookup. Reject stale selections, aliases, extra public or effective
members, partial sources and inconsistent Samba, privilege, credential, history or target evidence.
Exercise membership inventory drift before and after intent recording, during
recovery inspection and during established access checks.
These tests use supplied observations and do not establish native acquisition,
production authorization, durable storage, ACL writes or real client behavior.
Native and client qualification remains pending, with end-to-end testing deferred
until final integration. The inventory changes no journal format.

For synthetic populated access and recovery, pin complete local membership and the
target mount/export digest before public reads and group qualification. Require the
entire membership, mappings and active bindings, including unrelated rows, to agree
before and after and across all five requested outage checkpoints. Recheck borrowed
inventory evidence through final admission callbacks without recollection. Accept
membership reordering and observation-local mapping labels. Keep unrelated records
out of the journal and across runs. Preserve suspension and no replay. These checks
establish no native qualification or new authority.

For portable SMB-T02/T09 first-use local ACL preparation, bind complete membership,
SMB mappings and active bindings, including unrelated rows, to a detached preview.
Compare them around intent, conditional change or no-op, confirmation and publication
callbacks. Require both valid passes to agree for active and restore readiness,
including selective restore. Check that two matching passes still report a stale
reservation when a pending preview differs. Cancel it and verify that readiness
uses only the recorded plan and fresh observations. Allow equivalent ordering and snapshot-local labels
across observations. Refuse before intent and report uncertainty afterward without
replay. Keep unrelated rows out of durable storage and public diagnostics, and verify
restart cannot recover approval or volatile inventory. These synthetic checks add no
new authority or native qualification.

For synthetic reconciliation and read-only catalog audit, bind the initial grant
observation to complete local membership, SMB mappings and active bindings through
populated access checks. Cover startup, live and direct reconciliation. Recheck
borrowed observations through final admission, including unpopulated grants and
interrupted preparation findings. Allow equivalent ordering and snapshot-local labels.
Refuse inconsistent evidence, preserve holds and no replay, and disclose no partial
catalog result. Keep unrelated rows private and transient. These checks grant no new
authority or native qualification.

For portable active credential continuity, change eligibility, the reviewed
credential and the service epoch independently during callbacks in local preparation,
established access including recovery admission, and rotation and removal preview
and intent. Supply a clean later observation and require detection of earlier drift.
Refuse before intent and report uncertainty without replay after intent, until
deliberate withdrawal begins. Exercise the intended lifecycle transitions, detached
previews and unchanged journal format. These synthetic checks do not qualify native
behavior.

For M3-SMB-ID-001 and M3-SMB-ACCESS-001, exercise the private portable
[established access verification](../../../internal/sharing/access.go) as an
SMB-T02/T04 subset. Bind a completed permission operation and current journal
head to the exact named selection, including after restart. Rebuild the established
grant and accept an empty filesystem for grant-only rechecking. For a populated
filesystem, require the existing inheritance and login separation comparisons,
a successful control read and explicit restricted-file denials in the same
file-user session. Recheck the grant after the supplied run. Cover changed and
unchanged permission preparations and reject incomplete, stale, mixed or drifting
observations, mismatched selection and uncompleted operations. Verify that the
comparison performs no replay or writes. These synthetic tests do not qualify
trusted acquisition, authorization, production persistence, native ACL behavior
or real client access and denial. End-to-end testing remains deferred to final
integration.

For synthetic SMB-T02/T03/T04/T07/T08/T09 populated access, require an independent
complete tree digest and scoped inventory. Cross-check the six samples, control and
restricted sibling, root ownership and temporary ID separation including outage
objects. Recheck borrowed tree evidence across callbacks. Cover startup and live
recovery, catalog audits, successor access and all five optional outage checkpoints.
Preserve suspension and audit semantics and leave empty-grant checks unchanged.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, exercise corroborated synthetic SMB3 session evidence as an
SMB-T02/T03/T04/T07/T08 subset. For each client require evidence for file-user
exchange and authenticated nonmember denial. Independently pin nonsecret server and
network identity, client OS build, client and mount version and option fingerprints,
and exact SMB3 dialect. Match complete client and server observations to grant scope,
principal, credential label, client and session. Require distinct clean credential
contexts, fresh authentication, signing and encryption. Reject missing, duplicate,
stale, substituted and downgraded evidence. Cover established verification, rotation
controls and successor proof, audit, startup and reconciliation. Preserve existing
access and refusal checks and failed-login diagnostics. These synthetic tests handle
no credentials, perform no actual probes and add no native qualification, public API,
journal format or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, extend synthetic SMB3 corroboration across all eight
contention trials and optional management/helper outage continuity as an
SMB-T02/T03/T06/T07/T08 subset. Bind holder, peer, required reconnects, baseline
held logins and fresh logins to client and server observations, pinned profiles and
the exact grant, run, principal and session. Require fresh authentication, signing,
encryption and separate clean credential contexts. Enforce session ID and context ID
uniqueness within each namespace across exchange, nonmember, contention and outage,
even when outage controls and observations agree on a reused ID. Reject missing or
surplus reconnect and baseline evidence. Cover rotation controls before intent and
successor proof, queued and immediate trials, audit, startup, reconciliation and
outage checks. Preserve ordinary paths and diagnostics. These synthetic tests use no
real credentials or probes and add no native behavior, public API, format or #151
behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, exercise supplied effective server identity as an
SMB-T02/T03/T06/T07/T08 subset for every authorized file-user SMB session.
Match account name, UID, SID, generation, primary GID and exact canonical ascending
effective GIDs including primary once, up to 64 groups. Bind membership and
credential revisions, run, service epoch, client, session and credential context.
Require complete fresh non-guest non-administrator evidence without substitution.
Cover both exchange sessions, lock holders and peers, reconnects and held and fresh
sessions at each of five optional outage steps. Reject extra evidence for unused
slots. Preserve separate outsider login and denial checks, independent
directory lookup and existing diagnostics. Cover rotation, startup, suspension,
pending approval invalidation and catalog audit. These synthetic tests perform no
real probes, secret handling or service effects, add no public API, format change,
#151 behavior or native execution, and require external complete inventory, trusted
acquisition and process fencing.

For the same synthetic access and removal checks, pin authenticated nonmember B
against validated local membership and active SMB bindings. Bind account, primary
GID, sorted complete effective GIDs excluding the dedicated group, and membership
and credential generations. Match effective non-guest non-administrator identity
on both client logins and each denied operation through active access, rotation,
removal and terminal recovery, including run, epoch, client, session and context.
Reject identity on unauthenticated attempts. These tests establish no native
acquisition.

For authenticated nonmember B, require a separate supplied role inventory for the
UID, SID and every effective GID at pinned generations. Exclude direct or inherited
host administration, management, privileged helper and Samba administration authority
under the same service epoch and privilege and membership revisions. Reject changes from
granted to denied or denied to granted during lookup. Check both sides of access
and cutover, the rotation and removal baselines, all three removal stages and
terminal recovery. These synthetic checks establish no native qualification.

For B's synthetic identifier quarantine as an SMB-T02/T03/T08/T09 subset, pin group
names through the assignment digest, history revision and reference presence per
identifier and source. Require separate exact current UID, SID and GID assignments,
rejecting retired or reused identifiers and stale file, ACL and restorable references.
Within one observation require shared GIDs to agree on exact object tokens for each
source. Check borrowed identifier rows for both accounts around lookup and accept
equivalent ordering. Cover access, rotation and removal baselines, final removal and
terminal recovery. Reject object replacement during final callbacks even when
the reference count and generation match. Keep object tokens out of the journal.

For synthetic SMB-T02/T03/T08/T09, check A and B against one public passwd
and group snapshot. Test independent user, group and Samba results before and
after access and rotation cutover and at rotation and removal baselines. Reject
aliases, extra memberships, shell access, disabled local accounts and conflicting
forward or reverse lookups. Verify exact GIDs, group digest, generations,
service epoch and source and membership revisions. At all three removal stages
and in terminal recovery, require explicit disabled Samba results for A and
active results for B. Reject a missing reverse result, reactivation or a
directory observation from another run or stage. Native checks remain open.

For portable SMB-T02/T03/T07/T08/T09, vary public account and group identity
fields without advancing the revision. Verify refusal before intent, uncertainty
after intent without replay, stale reservation reporting and no partial restore.
Invalidate only the first nonmember lookup or passwd entry and require a denial
failure before access sampling. Change one outage checkpoint, then all five in
agreement with each other but in conflict with the access baseline. Neither
exercise earns credit. Check the successor before cutover and each removal
sample. Permit reordered rows, members and comments between observations while
keeping paired byte comparisons around lookup.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001,
M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise paired synthetic client and
server SMB refusal evidence as an SMB-T02/T03/T07/T08/T09 subset. On both clients
require anonymous, wrong file-label and management identity refusals during populated
verification, retired identity refusal at rotation cutover, and wrong-label refusal
at every optional outage step. Bind grant and run, pinned client, server and network,
presentation and unique clean context. Require fresh explicit authentication refusal
without principal or session. Reject missing, duplicate, stale, substituted, cached,
guest or transport outcomes and context reuse across positive, refusal, lock, cutover
or outage checks within the exercise. Reuse the removal comparison and preserve
independent login separation, denial matrices, removal and diagnostics. Cover approval
drift, pre-intent controls, uncertain cutover, audit, startup and reconciliation.
These synthetic tests use no credentials or probes and add no native behavior, public
API, format change or #151 behavior.

For synthetic SMB-T02/T03/T07/T08/T09, require eight supplementary paired SMB
operation denials per administrator presentation set, covering connect, list, read
and write on each client. Cover populated access, all five optional outage steps,
successor access at cutover, all three removal stages and terminal recovery. Require
eight separate retired A denials at rotation cutover. Bind refusal contexts, file and
root, scope and checkpoint. Require zero disclosure and writes and unchanged namespace,
content and ACL. Preserve the existing 24 denials. These supplied observations add
no public interface, secrets, real effects or qualification.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001,
M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise fresh paired client and
server observations as an SMB-T02/T03/T04/T08/T09 subset. Require pairs for all
24 login and access denials and 64 authorized-user isolation attempts. Bind exact
operation, run, grant, subject, object, route, reason, counts and unchanged state
to the reviewed client profile, server, network and existing clean login context.
Distinguish authenticated outsider denial from anonymous, wrong-label or retired
authentication refusal and file-user ACL denial. Reject missing, mixed, stale,
cached, contradictory and substituted observations. Cover populated verification,
rotation, all three removal checkpoints, terminal recovery, startup, suspension
and catalog audit. Preserve unordered coverage and independent login, preservation
and diagnostic checks. These synthetic tests perform no actual probes, credential
handling or effects, add no public API, format change, #151 behavior or native
execution, and require external complete inventory, freshness and process fencing.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
the private [access denial comparison](../../../internal/sharing/denials.go) as
an SMB-T02/T03/T07/T08 subset. Require 24 explicit supplied attempts across two
synthetic client contexts, three identities and four operations. Each context
checks a valid outsider, anonymous access and a wrong file-user credential label
against connect, root listing, and known control-file read and write. Require
distinct valid outsider sessions with authorization denial. Require authentication
refusal without login or session for the other identities. Bind the run, grant,
original positive control session and object generations. Compare supplied
namespace, control content and ACL fingerprints before and after, requiring zero
disclosure or changes. Cover established and rotated grants, startup and suspension.
These synthetic tests handle no secrets, perform no real effects, change no journal
format and do not qualify clients.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
the private [authorized exchange comparison](../../../internal/sharing/exchange.go)
as an SMB-T02/T03/T04/T07/T08 subset. Require supplied ordered exchanges in both
directions across two synthetic client contexts with distinct file-user sessions
and one disposable file per direction in the control parent. Check create and
write, peer reopen and append, rename, origin readback, truncate, peer verification
and deletion. Require exact deterministic lengths and digests on client and server,
names, grant, run, parent and object generations, owner and inherited permissions.
Cover established and rotated grants, startup and suspension. These synthetic
tests handle no secrets, perform no actual probes, writes or other real effects,
change no journal format and do not qualify clients.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, exercise the private
[nested-directory comparison](../../../internal/sharing/nested.go) as an
SMB-T02/T03/T04/T07/T08 subset. Have each synthetic authorized client create
two directory levels rooted at the verified share. Check distinct object IDs,
parent generations, owner, effective and inherited permissions, and client,
session and grant bindings. Require the peer to rename the inner directory and
the creator to look it up, with exact names containing spaces and non-ASCII
characters, safe destination and prior-name absence. Require a complete file
exchange in the renamed child using the existing byte and precision checks, then
bottom-up empty-directory removal and verified absence. Preserve ordinary exchange,
isolation and contention checks. Cover rotation, live reconciliation, startup,
holds and approval invalidation. These synthetic tests perform no actual file
operations or client/service changes and add no public API, journal change,
clearance or #151 behavior.

For portable synthetic SMB name checks, require `strings.EqualFold` sibling
uniqueness along control, restricted and named removal or containment file paths,
including ancestors. Reject stream and path separators. After restart an ambiguous
named file must leave removal blocked with possible exposure and no replay.
Check both exchange create and rename names under the control
parent and both outer directory names at the root against the entire pinned
inventory for access, outage and rotation. Preserve names elsewhere. These checks
establish no real normalization or Samba behavior, native qualification or new authority.

For M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and M3-SMB-RECOVERY-001, exercise
fresh peer visibility as an SMB-T03/T04/T08 subset. After every ordinary and nested
file exchange and directory setup and cleanup operation in both directions, require
an uncached observation from the other file-user client. Cover 32 file and 12
directory steps. Bind reviewed peer profile, server, network, identity, session and
context, exact operation, run, grant, parent and object generations, owner and
inheritance. Compare names, old-name absence, length, digest, visible modification
time at peer precision and deletion, preserving independent actor and server checks.
An absence sample identifies the pre-delete object. Reject missing, stale, cached,
mixed, substituted and contradictory observations. Cover populated access, rotation,
startup, suspension, pending approval invalidation and catalog audit with existing
exchange diagnostics. These synthetic tests perform no real probes, secret handling
or service effects, add no public API, format change, #151 behavior or native
execution, and require external complete inventory, trusted acquisition and process fencing.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, exercise the private
[contention comparison](../../../internal/sharing/contention.go) as an
SMB-T02/T03/T04/T06/T07/T08 subset. Require eight independent trials covering
both authorized client roles, exclusive overlapping byte ranges and deny-write
opens, normal release and a disconnected holder. Bind unique supplied sessions
per trial to the same verified file-user login and run. Require a fresh
authenticated holder reconnect after disconnect and distinct inherited fixture
files. Require independently supplied request IDs. Check either explicit conflict
followed by a distinct retry, or a bounded queued request still pending at release
and acquired afterward with the same ID. Require no committed conflicting writes,
bounded elapsed time, observed release and successful reacquisition. Compare server content
with fresh reads by both clients. Reject missing steps, replayed sessions,
stale credentials, time reversals and deadlines above the 60-second fixture
limit. Cover established access, rotation, startup, live rechecks,
authorized-exchange suspension and approval invalidation. Trusted acquisition
and freshness remain required. This synthetic comparison adds no
native or client qualification, configuration, lock management, public API,
journal change or #151 behavior.

For M3-SMB-CLIENT-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
per-step contention ownership as an SMB-T06/T08 subset. At every step of all eight
trials require fresh client observations and complete server state bound to the
reviewed profile, server, network, session, context, run, file, mode, step and elapsed
time. Check the exact owner, range or whole-file deny-write open, waiting peer and
request through conflict, release or disconnect, acquisition, write, close and both
uncached reads. Distinguish bounded queued acquisition from immediate refusal with a
distinct retry. Reject missing, stale, mixed or contradictory evidence, early
acquisition, lost waits and lingering locks. Preserve metadata, byte counts, deadline,
session and reconnect checks. Cover populated access, rotation, startup, suspension,
pending approval invalidation and catalog audit with existing exchange diagnostics.
These synthetic tests perform no real probes, lock operations, secret handling or
service effects, add no public API, format change, #151 behavior or native execution,
and require external complete inventory, trusted acquisition and process fencing.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, exercise the private
[visibility comparison](../../../internal/sharing/visibility.go) across
SMB-T02/T03/T04/T06/T07/T08. Check server size and modification time and client
reads at independently measured precision per client from one nanosecond to one
second, truncating timestamps to the applicable quantum. Cover bidirectional
creation, read, append, rename, truncate and deletion and contention. Require
stability without writes and distinguishable advances for both clients on spaced
fixture writes. Cover startup, rotation, live reconciliation, suspension and stale
approvals. These synthetic tests establish no native or #151 behavior and change
no journal format.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
the private [grantee isolation comparison](../../../internal/sharing/isolation.go)
as an SMB-T02/T04/T07/T08 subset. Require 64 supplied refusal attempts across
both verified file-user sessions. For each session deny ACL edits, ownership
transfer and delegation to an outsider on all six tree objects and the restricted
sibling, execution on all four files, root removal, and read and write through a
sibling link, snapshot and alternate stream. Bind client, session, run and object
generations to independent synthetic controls. Require zero data and changes, and
unchanged namespace, ACL and ownership, content, sibling sentinel and unrelated
export fingerprints. Cover established and rotated grants, startup and suspension.
These synthetic tests handle no secrets, perform no actual probes, writes or other
real effects, change no journal format and do not qualify clients.

For M3-SMB-ID-001 and M3-SMB-REVOKE-001, exercise the private portable
[permanent withdrawal workflow](../../../internal/sharing/withdrawal.go) as an
SMB-T04/T08/T09 subset. Bind a completed named grant to fresh, specific
authorization, the original handle and a six-object baseline. Require conditional
removal intent before accepting ordered isolation, closure, retirement and denial
observations through restart. Require fresh denial at a newer root ACL generation
and preserved descendants. Reject missing, stale, reordered, mismatched or
ambiguous evidence and hold for reconciliation. Exercise restart and publication
failures. Check that version 1 records remain compatible and version 2 `removing`
and `removed` records block replay and regrant after reopening, without storing
handles. Retain these records for compatible recovery on rollback. These synthetic
tests do not qualify production persistence, actual service effects, credential
rotation, native behavior or real client access and denial.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001,
M3-SMB-REVOKE-001 and M3-SMB-RECOVERY-001, exercise the private
[removal access comparison](../../../internal/sharing/removal_access.go) as an
SMB-T02/T03/T04/T08/T09 subset. Bind two clients, retired and outsider identities,
independent outsider sessions and an unrelated service to the reviewed removal.
Require fresh supplied denial matrices after retirement, after restart and after ACL
removal. Each matrix has 24 connect, list, known-file read and write denials across
the retired user, anonymous access and outsider on both clients. Distinguish
authentication refusal from authenticated outsider rejection. Require zero disclosure
and writes, unchanged preservation evidence and unrelated service continuity. Reject
missing, replayed or mixed results and retain old-session and handle coverage. Recheck
authority and head, leaving failures uncertain. Cover approval, rotation followed by
removal, restart and history. Historical records do not prove these later checks.
These synthetic tests use no secrets, perform no real probes or service effects and
add no public API, journal change or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001,
M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise synthetic removal login
corroboration as an SMB-T02/T03/T08/T09 subset. On both clients check outcomes
after credential retirement, restart and ACL removal, and during fresh terminal
recovery. Pin nonsecret client, server and network profiles and distinct clean
presentation contexts before intent. Require matching signed and encrypted SMB3
evidence for authenticated outsider sessions, and paired client/server authentication
refusals without principal or session for retired, anonymous and administrator
presentations. Bind exact stage scope, login, session and context. Reject missing, duplicate, stale,
substituted, cached or downgraded evidence and reused contexts across checkpoints
and recovery. Freshness across process loss remains external. Preserve denial matrices,
old-handle checks, preservation, uncertain post-intent outcomes and terminal exposure
warnings. Cover approval drift, cutover, startup, reconciliation and catalog audit.
These synthetic tests use no credentials or live probes and add no native behavior,
public API, format change or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-REVOKE-001 and
M3-SMB-RECOVERY-001, exercise the private
[removal identity comparison](../../../internal/sharing/removal_identities.go)
as an SMB-T02/T08/T09 subset. Pin complete local membership and SMB mapping
baselines from the first grant check at removal and independently supply original
controls at recovery. Require order-independent identical users, groups and edges,
including unrelated entries, fresh identifier quarantine matching reviewed history,
and exclusion of direct and inherited privileges. Require the selected mapping
disabled with no active credential and unchanged unrelated mappings and active
bindings. Treat labels as snapshot-local. Check final removal and after final
callbacks, restart and live reconciliation, including after rotation. Uncertainty
must block completion or warn of possible exposure. These synthetic tests perform
no replay, recovery writes or native probes and add no journal format change,
public API, regrant or #151 behavior. Native checks remain held and end-to-end
testing remains deferred to final integration.

For M3-SMB-ID-001 and M3-SMB-REVOKE-001, exercise the private portable
[credential rotation workflow](../../../internal/sharing/rotation.go) as an
SMB-T02/T08/T09 subset. Bind fresh, specific authority and the original handle
to the established populated grant and run. Require conditional rotation intent,
ordered old-credential withdrawal and denial through restart, then newer SMB
metadata for the same account. Require a fresh full grant with both Samba name
and SID checks and an unchanged ACL. Reject stale, partial, mixed or drifting
evidence. Exercise synthetic publication cuts and restart. Check prior journal
formats remain unchanged, version 3 `rotating` blocks replay and regrant, and
`rotated` requires current checks under the new operation while allowing another
rotation or permanent removal. Retain records for compatible recovery on rollback.
These tests use no secrets and do not qualify actual service or ACL effects,
production persistence, native behavior or real client denial.
The [identity and access record](../../testing/M3/identity-access.md#record-credential-rotation)
connects separately authorized rotation observations to old and successor access.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001,
M3-SMB-REVOKE-001 and M3-SMB-RECOVERY-001, exercise the private
[rotation cutover comparison](../../../internal/sharing/cutover.go) as an
SMB-T02/T03/T04/T06/T08/T09 subset. Bind supplied access controls and the
retired credential label to the reviewed rotation. Before recording `rotated`,
require fresh post-replacement evidence in the successor epoch and rotation run.
Check both old login refusals, continued closure and denial for the complete old
session and handle inventory, distinct successor sessions and the full established
access matrix, including exchange, nested directories, contention, outsider and
isolation checks. Recheck authority, grant and journal. Verify failure after intent
remains uncertain without replay or automatic regrant. Cover confirmation, repeated
rotation, restart and history. Historical rotated records do not retroactively prove
these checks. These synthetic tests handle no secrets, perform no actual service
effects and add no public API, journal change, clearance or #151 behavior.

For synthetic SMB-T02/T03/T04/T06/T07/T08/T09 rotation, require an independently
approved complete tree digest. Check the tree, root ownership, reviewed handle file,
known control and restricted sibling, and disjoint temporary IDs at preview and
before and after intent. Corroborate every retired handle before replacement. At
cutover compare the successor tree with the six samples and old handles, and recheck
borrowed evidence across callbacks. Preserve refusal before intent and uncertainty,
hold and no replay after intent.

For rotation and permanent removal, alter borrowed baseline tree rows during preview
callbacks and require refusal. Confirm with separate pre-intent and post-intent trees,
then alter each across later callbacks through final publication while supplying clean
later copies. Require detection of either drift and accept equivalent row reordering.
Do not retain preview slices between preview and confirmation. Require refusal before
intent and uncertainty with a reconciliation hold and no replay after intent. If
terminal publication was acknowledged, retain the historical outcome.

For synthetic SMB-T08/T09 credential rotation and permanent removal, change each of
the five withdrawal stages, the final borrowed tree, session and handle observations,
identity evidence and live lifecycle during terminal journal publication. After an
acknowledged write, require an uncertain result and a reconciliation hold without
replay. Retain the historical `rotated` or `removed` record. Verify unchanged evidence
can complete and preserve the existing journal format and native qualification limits.

For M3-SMB-ID-001, M3-SMB-APPLY-001 and M3-SMB-REVOKE-001, exercise the
private [operator review](../../../internal/sharing/operator.go) as an
SMB-T01/T02/T08/T09 subset. Cover preparation, rotation and permanent removal
using a named selection, operation and action with owner-supplied details.
Check the bounded before-and-after summary and session disruption, and bind
confirmation to the supplied live administrative session and action authority.
Exercise one owner-bound pending confirmation, cancellation, supersession,
concurrent submissions, restart and replay. Show that first-use preview reserves
the journal without a permission effect before confirmation. Recheck live
authority through the existing workflows and distinguish refusal from uncertain
outcomes. These synthetic tests do not qualify M1 write authority, public
interfaces, #151 configuration, service effects, durable storage or native and
client behavior.

For M3-SMB-ID-001, M3-SMB-APPLY-001 and M3-SMB-RECOVERY-001, exercise
the private [shared reservation owner](../../../internal/sharing/reservations.go)
as an SMB-T01/T02/T08 subset. Test atomic reservation of installation, service,
filesystem GUID, names, UID, GID and SID before the supplied directory opens.
Cover case-folded names within their namespaces, exact commissioned intent and
service binding, conflicting and disjoint operators, the 256-claim limit and
concurrent races. Keep
the reservation through cancellation, preparation, rotation, removal and
reconciliation. Exercise explicit release and stale operator rejection, including
refusal for pending review, uncertain, suspended or unresolved work and stale
heads. These in-process tests do not establish native fencing, M2 integration or
restart authority and change no journal format.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
dedicated-group isolation as an SMB-T02/T07/T08 subset. Cross-check reviewed primary
and supplementary groups against other active claims' dedicated-group GIDs and
case-folded names in both directions, regardless of generation. Restore claims from
journals at startup and later open and check before reserving preparation. Hold old
and new claims through replacement publication and ambiguity. Allow ordinary
non-dedicated group sharing and retain the explicit operator release boundary.
Readiness must report a peer dedicated-group conflict without identifying the peer.
These in-process tests require external complete inventory and fencing and add no
format, public API, native effect, durable registry or #151 behavior.

For SMB-T02/T07/T08, require consistent shared group assignments across active
installations. Ordinary primary or supplementary group sharing requires exact name,
GID and generation. Reject case aliases, renames and reuse at startup and reopening,
during concurrent preparation and replacement, and after a lost acknowledgement.
Preserve dedicated-group isolation and release semantics. Compare otherwise eligible
prospective readiness rows with held groups and one another. Redact peer details in
shared-group conflict diagnostics and preserve earlier failures. These synthetic
tests add no native behavior, public API, journal format or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise ACL
target isolation as an SMB-T02/T07/T08 subset. Reserve mount ID and canonical root
path atomically with reviewed groups. Across distinct filesystems reject reused
mount IDs regardless of generation and equal, ancestor or descendant paths. Allow
sibling paths and repeated filesystem-local root numbers. Cover startup, reopening,
concurrent preparation, replacement publication, lost replies, cancellation and
release. Compare eligible prospective readiness rows with held targets and one
another. Report `acl-target-conflict` without peer details and preserve earlier
failures. External alias resolution, complete mount and export inventory, and
process fencing remain required. These synthetic tests add no live or native
behavior, public API, journal format or #151 behavior.

For M3-SMB-ID-001, M3-SMB-APPLY-001 and M3-SMB-RECOVERY-001, exercise
private [startup admission](../../../internal/sharing/startup.go) as an
SMB-T01/T02/T07/T08 subset. Check a closed zero owner and one-shot startup with
a complete independently pinned revisioned catalog of up to 256 scopes and
heads, including an explicit empty catalog. Require exact separate installation
sources, all reservations before reads, and validation of all journals before
reconciliation. Require fresh heads and catalog confirmation including updated
suspension pins before admission. Inject failures across these boundaries and
verify no partial admission, preservation of already published suspensions,
per-installation success reports, unresolved and suspended holds, and no replay.
These synthetic tests do not establish actual catalog completeness, restart
fencing, production, native or client behavior. The journal format is unchanged.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
the private [live owner recheck](../../../internal/sharing/live.go) as an
SMB-T02/T04/T07/T08 subset. Recheck the complete active set against a supplied
complete pinned catalog of up to 256 entries without restart. Exclude opens and
require nonblocking locks on all operators before callbacks. Check scope, head,
session and recovery policy before the pass and before releasing reports. Reuse
single-operator reconciliation and preserve protective holds and invalidations
after late failures. Return all reports or none, with a blocked result and possible
exposure warning on failure. Cover startup, later opens and releases, contention,
reentry, catalog and policy drift, and stale approvals. External fencing, freshness
and trusted acquisition remain required. These synthetic tests add no service
effects, clearance, public API, format, scheduler or #151 behavior.

For M3-SMB-ID-001, M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise
private [restart reconciliation](../../../internal/sharing/recovery.go) as an
SMB-T02/T07/T08/T09 subset. Require a supplied live administrative session and
distinguish historical operation status from fresh identity and ACL observations.
After restart, reject reusable approval for initial and reserved records. Inspect
interrupted preparation as prior, desired or unknown without attribution or
replay. Recheck completed preparation and established or rotated grants. On
drift or unverifiable completion, revoke pending review and conditionally persist
a version 5 `suspended` hold retaining the original review and any rotation.
Exercise publication ambiguity, independent head checking, local intervention
and reopening without automatic clearance. Warn of possible exposure for pending
withdrawal or rotation and retain the blocked historical removal disposition. Retain newer
records on rollback. These synthetic tests do not establish actual containment,
#151 behavior, production persistence, authorization or native/client behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-RECOVERY-001 and
M3-SMB-REVOKE-001, exercise the optional private
[interrupted-change inspection](../../../internal/sharing/interrupted.go) as an
SMB-T02/T07/T08/T09 subset at startup and live reconciliation. Distinguish prior
active binding at the original epoch, disabled mapping with existing ACL, approved
successor after restart for rotation, and withdrawn root ACL with disabled mapping
after restart for removal. Require the exact journal key, recovery authority and
a run above intent and the last live run, with freshness after reopening supplied
externally. Compare independently supplied pre-change membership and SMB mappings
with unchanged complete membership and unrelated bindings. Check quarantine,
privileges, paired public records around effective forward and reverse lookups
including disabled SMB metadata, service epoch and effective ACL. Missing or mixed
evidence must be unknown. Every finding remains blocked with possible exposure,
without attribution, login probes, replay, completion, clearance, journal changes,
native effects, public API or #151 behavior. Native checks remain held and E2E is last.

For synthetic SMB-T02/T08/T09 interrupted rotation and removal recovery and
containment, require independent nonmember controls, active mapping and membership,
directory resolution against the same public records as the grantee, privileged-role
exclusion and corroborated identifier history. Preserve both accounts' reference
evidence across callbacks, blocked status, possible exposure and no replay. These
supplied checks do not qualify native behavior.

For interrupted rotation and removal recovery, explicit interrupted and suspended
containment, and terminal removal including catalog audit, keep original identity
controls consistent with fresh evidence. Verify borrowed membership, mappings and
active bindings before samples and through final admission. Allow membership
reordering and independent mapping labels between observations, but reject changed
mapping rows or labels within one borrowed snapshot. Preserve blocked history,
exposure warnings, no replay and all-or-none catalog disclosure. Keep rows private
and transient. These synthetic checks do not qualify native behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001,
M3-SMB-REVOKE-001 and M3-SMB-RECOVERY-001, exercise private
[removal recovery](../../../internal/sharing/removal_recovery.go) as an
SMB-T02/T03/T04/T07/T08/T09 subset at restart and live reconciliation. Supply
the original request and isolated activity independently, with separate authority,
exact head, operation and selection. Require a run greater than removal and the
last live check, with freshness across reopening supplied externally. Require new
outsider sessions distinct from original and old activity sessions, denial for all
old sessions and handles, a disabled credential, effective root ACL denial, preserved
tree, two-client denials and unrelated service continuity. Missing or invalid proof
must report zero `removalRun` and possible exposure while preserving the blocked
historical disposition. Verify no replay, writes, native
probes, public API, regrant or #151 behavior. Native checks remain held and
end-to-end testing remains deferred to final integration.

For synthetic SMB-T02/T03/T04/T07/T08/T09 terminal removal recovery, require
fresh ACL and all six permission observations bound to the recovery run against
independent original controls. Use the removal comparison to verify the root grant
withdrawn and descendants unchanged. Check borrowed evidence before and after
recovery callbacks, including catalog checks. Cover direct, restart, live and catalog
access audit. Preserve blocked history, report possible exposure on failure and do
not replay. These observations do not establish native or client qualification.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
private [suspension diagnostics](../../../internal/sharing/suspension.go) as an
SMB-T02/T03/T04/T07/T08 subset. Preserve canonical version 1–4 records without
migration and report the reason unavailable for legacy suspended records. Require
new holds to record the first failed check as a closed code for grant, access
controls, access preconditions, sample collection, inheritance and grant recheck,
login separation, restricted file, denials, exchange, isolation or final head.
Record an attempted run only after accepting fresh controls. Through reconciliation,
startup and authorized history, distinguish the historical failed check from the
live finding and verified access run. Check no automatic clearance or extra probes,
raw messages, secrets, real effects or public interface. Preserve newer holds on
rollback with a compatible reader and no downgrade.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, exercise the separate read-only
[containment inspection](../../../internal/sharing/containment.go) as an
SMB-T02/T03/T07/T08/T09 subset. Require recovery authority, exact head, operation,
selection and installation, and a run newer than the saved failure and last live
run, with freshness across restart supplied externally. Check the complete isolated
session and handle baseline and closed dispositions, reconnect and uncached
read/write denial. Across both clients and IPv4 and IPv6, require explicit isolation
refusals for grantee, outsider and anonymous connect, list and known-file read/write,
zero entries or bytes, unchanged namespace, file and ACL, and a healthy unrelated
service. Report a separate `containmentRun` only on success, retaining diagnosis,
blocked status and possible exposure even then. Routine reconciliation must not
probe a suspended grant. These synthetic tests perform no actual containment,
network or native effect, grant no clearance and add no journal change, public API
or #151 behavior. Native checks remain held and E2E remains last.

For synthetic SMB-T02/T07/T08/T09 suspended-grant containment, independently pin
original memberships, SMB mappings and nonmember controls. Require fresh two-account
identity, shared directory records, roles, history, established root ACL and effective
root and inherited ACL decisions, including after rotation. Preserve both accounts'
reference evidence across callbacks. Verify routine reconciliation and interrupted
comparisons remain unchanged and successful inspection grants no clearance.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001,
M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise private
[interrupted containment inspection](../../../internal/sharing/interrupted_containment.go)
as an SMB-T02/T03/T07/T08/T09 subset. Extend explicit containment inspection to
`rotating` and `removing` intents using the same fresh interrupted identity and ACL
comparison, authority, head and run. Supply original isolated activity and tree
digest controls independently. Require complete old session and handle closure,
reconnect, read and write denials, and two-client IPv4 and IPv6 isolation refusals
for connect, list, read and write. Cover original grantee, outsider and anonymous,
plus the proposed credential for rotation, yielding 64 attempts for rotation and
48 for removal. Bind the current scope including observed epoch and ACL, tree
ownership, content and child ACLs, known file, every handle and unrelated service.
Only a full match reports a separate `containmentRun`. Routine reconciliation
collects no containment evidence. Findings remain blocked with possible exposure
without attribution, recovery writes, replay, clearance, format change,
native/network action, public API or #151 behavior. Native checks remain held and
E2E remains last.

For synthetic SMB-T01/T07/T08/T09, require populated dataset and bounded mount
and other-export checks during interrupted rotation or removal reconciliation and
explicit containment of suspended or interrupted grants. Extend independent tree
digest and preservation checks to suspended grants, requiring the complete tree,
root ownership, known-file name and ACL, and every held file's generation and content.
Check borrowed results before and after callbacks, including catalog callbacks.
Preserve blocked status and possible exposure, and retain the independent interrupted
observation when only containment fails. These supplied observations establish no
real effects, interfaces or qualification.

For synthetic SMB-T02/T03/T04/T07/T08/T09, require independent original
permissions and fresh six-object evidence tied to a complete preserved tree during
interrupted rotation or removal recovery and explicit containment of interrupted and
suspended grants. Only observed withdrawal may clear the root grant. Preserve
descendants across all states, require tree controls to agree and recheck borrowed
evidence across callbacks. Preserve blocked history, possible exposure and the
independent interrupted finding when only containment fails. Do not replay.

For M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise paired fresh client
and isolation-boundary refusals as an SMB-T08/T09 subset. Cover connect, list, read
and write across both clients and IPv4 and IPv6 for grantee, outsider and anonymous,
adding the proposed credential only for interrupted rotation. Before sample collection
validate pinned client profiles, server and network and nonzero distinct context IDs
per attempt. Bind current scope, presentation, operation, object and clean context,
requiring measured zero transfers and unchanged state. Reject missing, mixed, stale,
cached, substituted, unreachable and contradictory outcomes. Preserve unordered
coverage, independent denial, old activity, service and tree checks, replay protection,
blocked status and exposure warnings. Cover suspended and interrupted holds, released
catalog inspection and access audit. These synthetic tests perform no actual probes,
credential handling or effects, add no public API, format change, #151 behavior or
native execution, and require external complete inventory, freshness and process fencing.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-RECOVERY-001 and
M3-SMB-REVOKE-001, exercise retained-history checks and explicit catalog
containment as an SMB-T02/T07/T08/T09 subset. Require history-commissioned
operators to verify the retained prefix before and after direct reconciliation and
explicit containment, accepting only an exact suspension append during reconciliation.
Preflight active and released installations without reopening, with complete pinned
history admission, exact released sources, independent live history and recovery
permits under one administrator session, and two history passes. Inspect suspended
grants and interrupted rotation or removal holds only. Return all eligible reports or
none and retain possible exposure even when evidence matches. Cover late evidence
drift and reentry. Preserve consumed runs on success and late failure for active and
released installations, and reject replay after reopening. Advance verified history
prefixes only on success. Verify no routine reconciliation, approval, clearance,
probes, journal writes or permission changes, and preserve independent active and
read-only paths. These synthetic tests add no format, public API, native or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-RECOVERY-001 and
M3-SMB-REVOKE-001, exercise the private in-process catalog access audit as an
SMB-T02/T07/T08/T09 subset across active and released installations. Require a
complete per-installation report using existing completed-grant and populated-access
checks, including optional continuity, post-removal denial and preservation, suspended
and interrupted containment, and journal-only status for initial, reserved and
preparation-intent phases. Warn on unverified grants without publishing suspension.
Preserve holds, pending reviews and release status. Require complete pins, exact
released sources, compatible stored claims, independent history and recovery permits
under one live administrator, two history passes and final evidence validation.
Preserve consumed runs on late failure and withhold all reports and history advances
on drift. Verify no routine reconciliation, approval, clearance, probes, journal
writes or permission changes, while keeping standalone paths. These synthetic tests
add no native behavior, public API, format change or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
populated-grant reconciliation and startup as an SMB-T02/T04/T07/T08 subset.
Supply separate fresh run controls and bounded evidence for the exact installation,
grant and head under live recovery authority. Check inheritance, login separation,
the control read and stricter-file denial, including a rotated grant. Require grant
and head rechecks and the verified run in the report. Preserve empty-tree checks
and suspend an unverifiable populated grant without automatic clearance. Exercise
strictly increasing runs within a live operator and retain independent freshness
across restart as a trusted input. These synthetic tests perform no real login or
probe and establish no public interface or native acquisition.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and
M3-SMB-RECOVERY-001, exercise the private
[continuity comparison](../../../internal/sharing/continuity.go) as an
SMB-T02/T03/T07/T08 subset. Independently request it through supplied controls
for populated-grant recovery. Require ordered healthy baseline, management down,
management restarted, helper down and helper restarted observations. For both
clients check uncached control reads through existing sessions and open handles,
fresh authenticated connections and reads, wrong-secret login denial, and unchanged
scope, permissions, file and unrelated service. Keep ordinary access checks required
without claiming an outage test. Require full fresh run authority and head checks,
cover startup and live reconciliation including rotation, and report a separate
`continuityRun` only on success. Missing requested, unsolicited or contradictory
evidence must trigger the existing sample-collection hold without replay. These
synthetic tests perform no actual outage, service action or probe, add no public API,
format change or #151 behavior, and do not replace held native and final E2E checks.

For synthetic SMB-T02/T03/T07/T08 continuity, require both clients at all five
optional outage checkpoints to show fresh authenticated B with effective identity
and SMB refusals for anonymous, wrong-label and administrator presentations. Require
24 paired connect, list, read and write denials per checkpoint across B, anonymous
and wrong-label presentations, without disclosure or changes. Bind the fresh
per-client file session, context, elapsed time and component states. These supplied
observations perform no actual outage and do not change ordinary access checks.

For synthetic SMB-T02/T07/T08 continuity, supply identity evidence for A and B at
all five optional checkpoints. Require complete stable membership, local SMB mappings
and active bindings across steps while allowing enumeration reordering and changes to
observation-local labels. Reconcile public records, effective user, group and Samba
lookups, sole dedicated membership, identifier histories and direct and inherited
privilege exclusions against the reviewed identities at each step. Bind scope, elapsed
time and component state. Transient drift must hold startup or audit, including for
rotated grants. These observations establish no real effects, interfaces or qualification.

For synthetic SMB-T02/T03/T04/T07/T08 continuity, require 108 supplied ACL
decisions at each checkpoint for the root and prospective inheritance, and the
unchanged unordered six objects and restricted sibling from the ordinary comparison.
Require 64 paired isolation attempts for held sessions and 64 for fresh sessions
across both clients at each checkpoint, totaling 640 attempts across five steps.
Cover the same direct forbidden operations and sibling-link, snapshot and alternate-
stream routes as the ordinary comparison. Bind scope, elapsed time, component state
and client sessions and contexts. These observations establish no real effects,
interfaces or qualification.

For synthetic SMB-T03/T04/T07/T08 continuity, compare supplied bidirectional ordinary
file exchanges and nested lifecycles on held and fresh session pairs at all five
checkpoints. Require 440 steps across two directions, eight file and fourteen nested
steps, two session pairs and five checkpoints. Use 80 distinct disposable object IDs
separate from the ordinary exercise. Bind run, component states, elapsed time, sessions,
peer contexts, inherited rights, contents, timestamps and cleanup. These observations
establish no real effects, interfaces or qualification.

For synthetic SMB-T06/T07/T08 continuity, require eight supplied lock trials
across each optional management and helper outage, totaling 16 trials and 128
paired steps. Cover both directions, byte-range and deny-write opens, and release
or disconnect. Require the holder to acquire before stop, conflict or queued wait
while stopped, release or disconnect after restart, then acquisition, write, close
and both client reads. Measure trial times relative to the pre-stop checkpoint within
the reviewed deadline and finish management trials before helper stop. Bind checkpoint
states, distinct sessions, contexts, files and request IDs, reconnect and effective
identities. These observations establish no real effects, interfaces or qualification.

For M3-SMB-ACCESS-001, M3-SMB-CLIENT-001 and M3-SMB-RECOVERY-001,
exercise paired restricted-file evidence as an SMB-T02/T03/T04/T07/T08 subset.
On both file-user sessions require a fresh paired client/server uncached control read
followed by distinct filesystem read, write and truncate denials on the restricted
sibling. Bind grant and run, object, generation, ACL, reviewed profiles, session,
login context, measured transfers and unchanged content. Require both endpoints to
match the independently reviewed restricted sibling name exactly for each denial.
Reject missing, substituted or ambiguous names, including in held, fresh and
successor evidence. Preserve the independent
original stricter comparison and unordered denials. Repeat the full sequence for
held and fresh sessions at each of five optional outage steps, binding component
state, elapsed time and the held control handle. Reject stale, mixed, missing, cached,
substituted or contradictory outcomes. Cover populated access, rotation, startup,
live suspension and catalog audit with existing diagnostics. These synthetic tests
perform no real probes, secret handling or service effects and add no public API,
format change, #151 behavior or native execution. Complete inventory, trusted
acquisition and process fencing remain external.

For M3-SMB-ID-001, M3-SMB-APPLY-001, M3-SMB-RECOVERY-001 and
M3-SMB-REVOKE-001, exercise the private read-only
[permission history](../../../internal/sharing/history.go) as an
SMB-T02/T08/T09 subset. Require a live reserved operator, separate history
policy and an independent ordered digest pin with exact count from the initial
record through the current head. Cover the synthetic bounds of 256 records,
192 KiB per record and 8 MiB total. Check canonical transitions and commissioned
scope. Project actors, reviewed identities, generations and phase while
distinguishing pending and suspended effects from historical completion. Reject
incomplete, stale or unauthorized reads without partial disclosure. Verify that
the projection omits raw paths and secrets, performs no service effects and
changes no public API or journal format. Actual retention, custody, freshness and
fencing remain trusted inputs.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
private [history admission](../../../internal/sharing/history_admission.go) as an
SMB-T02/T07/T08 subset. Commission an owner for retained-history verification at
startup, later opens and live catalog reconciliation using separate history
authority and the existing bounded canonical sequence checks. Retain the ordered
prefix count and digest for each open operator. Require all installations to
validate before reconciliation can publish, and recheck histories with only an
exact suspension append allowed during the pass. Check head, recovery and history
policy, session and catalog. Verify no partial admission or reports, preservation
of already published holds, and no repair or replay. Ordinary head-only owners
remain unchanged. Completeness, freshness across reopening, fencing and custody
remain external. These synthetic tests add no format change, native effect, public
API or #151 behavior. Native checks remain held and E2E remains last.

For the same history-commissioned owner, verify history again at release and retain
the installation's exact scope, prefix count and digest, and consumed operation and
access-run numbers across release and later opens. Failed opens must not erase these
values. Accept verified extensions and refuse rollback, rewrite, scope substitution
and reused numbers. Cover the combined limit of 256 held and released installations
without eviction. Verify that no history rows or approvals are retained for reopening
and that head-only owners remain unchanged. External freshness and fencing remain
required. These in-process tests provide no process-loss guarantee and do not replace
held native or final E2E checks.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
the private [catalog history view](../../../internal/sharing/catalog_history.go)
as an SMB-T02/T07/T08 subset. Under a history-commissioned owner, request a detached
view across every active and released installation, using supplied released sources
only for released installations. Require exact scopes, catalog and heads, a shared
live administrator session and independent history permits. Exclude concurrent
changes and verify inputs again after the catalog callback. On success retain
verified prefixes including released extensions without reactivation and preserve
pending reviews. On failure disclose no partial result and advance no partial
checkpoints. Verify no reconciliation or journal mutation and no native,
process-loss or #151 claim.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
the private catalog restoration conflict assessment as an SMB-T02/T07/T08 subset.
Under a history-commissioned owner, require exact pins and released sources, one
live administrator session, independent history and recovery permits, two history
passes and atomic prefix retention. Compare all commissioned scopes, dedicated
groups, reviewed shared assignments and ACL targets under admission rules. Report
every installation with bounded conflict categories only, omitting peer identities
and paths. Preserve pending reviews, release state and existing history inspection
even for conflicting catalogs. Cover mixed and all-released sets, exclusions,
drift and rollback. Verify no reactivation, reconciliation or evidence probes and
no live/native, public API, format or #151 behavior. Do not treat the assessment as
a guarantee of restart success.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
the private [catalog readiness assessment](../../../internal/sharing/readiness.go)
as an SMB-T02/T07/T08 subset. Assess the complete active catalog for a
history-commissioned owner before reserving operations, with one administrator
session and separate history and recovery permits. Compare two rebuilt observations
across the catalog callback. Distinguish needs preparation, already matching profile,
verified current binding, unverified, held and removed, comparing reserved and
completed expectations. For matching results return detached generations and before
and desired group rights, with no paths, secrets or approval. Reject drift without
partial disclosure and preserve pending reviews on success. These synthetic tests
provide no action authority, publication, service effects, access proof, probes,
public API or #151 behavior. Native checks remain held and E2E remains last.

For unverified readiness, require only phase, state and a bounded first-failed
check. Cover selection and local assignment, membership, SMB mapping, identifier
history, public data and roster, effective ACL, preparation policy, grant inputs,
privilege, lookup snapshot, changed evidence and mismatched reserved or completed
expectations. The check identifies the failed comparison without asserting a root
cause. Withhold the whole result if the observations fail different checks. Preserve
held and removed outcomes and verify no additional collection or action authority.
These synthetic tests add no native execution, public API, journal format or #151
behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
private full-catalog readiness as an SMB-T02/T07/T08 subset. Under a
history-commissioned owner, include active and released installations using exact
pins and released sources, one live administrator session, independent history and
recovery permits, and two history and binding passes. Refuse conflicting stored
catalogs before identity collection and retain the conflict-only assessment. Compare
prospective grants with every commissioned and restored claim and one another.
Preserve bounded diagnostics, held and removed states, pending reviews and release
status. Withhold all rows and prefix advances on drift. Cover mixed, all-active and
all-released sets, callback exclusions, stale inputs and rollback. Verify no
reactivation, reconciliation or access probes and no native, public API, format or
#151 behavior. Do not treat the result as a guarantee of restart success.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
private restoration preflight as an SMB-T02/T07/T08 subset. Combine active and
released installations under one administrator session, history and recovery
permits, two history passes and atomic retention. Return detached per-installation
release status, journal phase, recorded possible exposure and suspension detail,
stored conflicts, remaining synthetic history capacity, preparation and
established-change capacity shortfalls independent of eligibility, and bounded
identity and ACL readiness state and failure. If any stored conflict exists, skip
all identity collection and mark readiness unassessed catalog-wide. Otherwise
compare two observations and preserve held and removed states. Exclude paths,
account details, approvals and handles. Cover mixed and all-released sets, conflict,
holds, capacity, drift and rollback, while preserving standalone views. Verify no
action authority, reactivation, reconciliation or access probes, no native, public
API, format or #151 behavior, and no restart guarantee.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
private atomic catalog reopening as an SMB-T02/T07/T08 subset. Under a
history-commissioned owner require at least one release, exact active and released
pins and released sources, one live administrator session, independent history and
recovery permits, two history passes, release continuity and admission against active
and restored claims. Return only newly opened operators. Preserve active reviews,
consumed operation and run numbers, resource reservations and holds, and never
restore approval. Stale authority, collision, rollback and busy operators must cause
no partial admission or prefix advances. Verify no automatic reconciliation, evidence
probes, permission actions or service effects, and preserve independent read-only
views and single opens. These synthetic tests add no native behavior, public API,
format change or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
private atomic catalog release as an SMB-T02/T07/T08 subset. Under a
history-commissioned owner, release an explicit nonempty selection of exact active
operators only after verifying complete active and released pins, exact released
sources, one live administrator session, independent recovery and history permits,
and two history passes. Refuse stale, duplicate, pending, ambiguous, unresolved,
suspended or busy selections. Retain scope, history continuity and consumed operation
and run numbers. Preserve unselected reviews and existing releases, with no partial
retirement or prefix advance on failure. Cover subset and full release, reopening,
replay refusal, drift and callbacks. Verify no service effects, permission changes,
journal writes or automatic reconciliation, while preserving standalone views and
single release. These synthetic tests add no native behavior, public API, format
change or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise
private selective restoration as an SMB-T02/T07/T08 subset. Snapshot unique
nonempty released installation IDs and validate the complete catalog under one live
administrator session, independent history and recovery permits, two history and
identity/ACL passes, and combined resource reservations. Refuse stored conflicts
anywhere, selected prospective conflicts, held, removed or unverified selections,
active or unknown IDs, ambiguous active claims and drift. Accept `bindingVerified`,
`needsPreparation` and `profileMatches` selections. On success return only newly
opened operators and detached whole-catalog readiness. Preserve active reviews,
remaining releases with verified extensions and consumed numbers, without approval
replay. Failure must cause no partial openings or prefix advances. Keep independent
recovery reopening unchanged. These synthetic tests add no native or #151 behavior,
public API, format change, probes, effects or journal writes.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-RECOVERY-001 and
M3-SMB-REVOKE-001, exercise the private
[action history guard](../../../internal/sharing/action_history.go) as an
SMB-T02/T07/T08/T09 subset. For history-commissioned owners, verify the retained
prefix before review and confirmation of preparation, rotation and removal.
Require remaining record count for each sequence and bind separate history policy
and session through preview and confirmation. Verify each acknowledged reservation,
intent and completion as exactly one append before proceeding. An unverified
intent must permit no effect, an unverified completion must remain uncertain, and
broken continuity must block the operator pending independent recovery. External
byte capacity, custody, freshness and fencing remain required. Measure verified
canonical bytes during existing reads against the cumulative 8 MiB and 256-record
bounds. Before preparation review require space for three maximum-size 192 KiB
records, and require two for rotation, removal and confirmation. Refuse insufficient
capacity without publication effects or a broken-history hold. Preserve independent
protective recovery publications. Cover large escaped records and boundaries. These
synthetic tests change no head-only behavior or journal format and establish no public
API, automatic replay, native or process-loss guarantee, or #151 behavior.

For M3-SMB-ID-001, M3-SMB-ACCESS-001 and M3-SMB-RECOVERY-001, exercise the
detached private catalog capacity view as an SMB-T02/T07/T08 subset. Include active
and released installations with history-only permits, pins, two passes and atomic
prefix retention. Report remaining records, bytes and conservative whole-record
capacity without action authority or a free-disk claim. Cover mixed and released
sets, drift and rollback. These synthetic tests add no native behavior, public API,
journal format or #151 behavior.

For M3-SMB-ID-001, exercise the supplied synthetic public passwd and group
records in `internal/sharing/public_records.go` as an SMB-T02 subset. Cover
explicit completeness, the 1 MiB per-file and 4096-byte per-line limits
(excluding LF), final LF, strict ASCII names, canonical decimal IDs, `*` password
placeholders and the selected account's `/usr/sbin/nologin` shell. Reject
duplicate selected names or UIDs and reviewed group names or GIDs. At review
and rechecks, require primary, supplementary and sole dedicated-group membership
to agree with the independent grant. Cover malformed and incomplete records and
membership drift. Fuzz both inputs and verify that adding an unreviewed
membership to an accepted pair causes rejection. These synthetic checks access no host, `master.passwd` or
secrets and establish no acquisition, freshness, NSS, Samba, history, native or
real client access and denial. Those gates remain open.

For M3-SMB-ID-001, exercise the private in-memory lookup contract in
`internal/sharing/resolution.go` as an SMB-T02/T08 subset. Check exact local user
name, UID, primary GID, nologin shell, enabled file-only eligibility and account
generation through both name and UID lookups.
Require group lookups by name and GID to match each reviewed name, GID and
assignment generation. Compare the complete effective group set, including the
primary group, up to 64 groups. Bind the primary GID and complete GID-sorted set
of group names, GIDs and assignment generations by SHA-256 digest to ACL,
withdrawal and removal evidence. Reject stale evidence even when the membership
revision is unchanged. Reordering groups must preserve the digest and decision.
Resolve the local Samba name and canonical SID in both directions. Require the reviewed UID,
account generation and service epoch, an enabled account and the current
active SMB-only credential generation. Vary each lookup separately and both
together at grant review and during inheritance, removal and replacement.
Reject missing, failed, ambiguous, extra, duplicate, stale or inconsistent
results. Refreshing the service epoch alone must leave the old credential
ineligible. Retain credential and history checks.
In-memory observations establish no production lookup, trusted acquisition or
freshness, credential separation in practice, native behavior or real client
access and denial. #150 remains open.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-RECOVERY-001 and
M3-SMB-REVOKE-001, exercise the private
[Samba mapping inventory](../../../internal/sharing/mappings.go) as an
SMB-T02/T08/T09 subset. Require complete local mappings with enabled states and
a separate complete active credential metadata set, each bounded to 256 rows.
Check unique case-folded names, UIDs, local SIDs and nonsecret synthetic
credential labels, with exact membership name, UID and generation. Require one
active SMB-only credential for each enabled mapping and none for disabled
mappings. Bind the selected lifecycle, membership revision and service epoch.
Recheck the same ordered snapshot around callbacks and cover preparation,
established access, rotation, recovery and withdrawal. Treat labels as unique
within a snapshot without claiming continuity across observations. These
synthetic tests establish no actual credential or policy, queries, enforcement,
native qualification or journal format change.

For M3-SMB-ID-001, M3-SMB-REVOKE-001 and M3-SMB-RECOVERY-001, exercise
the private [mapping retirement comparison](../../../internal/sharing/mapping_retirement.go)
as an SMB-T02/T08/T09 subset. Compare complete supplied SMB mappings and active
credential metadata at confirmation, the post-intent recheck, isolation, drain,
retirement, denial, restart and final removal or fresh successor. Require the
original mapping enabled through drain and retained disabled without an active
credential from retirement through restart and final removal. After rotation allow
only the approved successor active. Preserve unrelated mappings and credential
metadata. Accept row reordering and require labels unique only within each snapshot.
Bind stage, scope, membership revision and service epoch. Verify failure after
intent remains uncertain and prevents premature replacement. These synthetic
tests handle no secrets, perform no real queries or effects, change no journal
format and establish no native qualification.

For M3-SMB-ID-001, exercise administrator substitution in the synthetic
`internal/sharing/privilege.go` SMB-T02 subset. Require separate complete,
nonzero revisioned privilege projections before and after identity lookup for
the reviewed UID, Samba SID and all primary and supplementary GIDs, bound to
assignment generations. Require explicit absence of host administration,
management, privileged helper and Samba administration authority for each key.
Reject drift and omitted, duplicate, unknown and stale decisions even when
summary flags are safe. Bind the revision to grant rechecks, ACL and denial
samples. Recheck the live credential after callbacks. These synthetic checks
do not acquire trusted roles or establish enforcement, credential, host, runtime,
native or client behavior. Real native and client access and denial remain
required for #150.

For M3-SMB-ID-001, M3-SMB-ACCESS-001, M3-SMB-RECOVERY-001 and
M3-SMB-REVOKE-001, exercise private [role resolution](../../../internal/sharing/roles.go)
as an SMB-T02/T08/T09 subset. Require complete direct decisions for the UID, SID
and all GIDs up to 66 principals, with up to 256 versioned roles and 4096 total
assignments including nested inheritance. Require explicit presence or absence
of all four privileges on each principal and role. Union direct and inherited
grants, rejecting administration through any path, cycles, duplicate or stale
edges, unknown masks and missing coverage. Valid unrelated roles must not grant
access. Check membership revision, service epoch and privilege revision before
and after lookups and through preparation, rotation, withdrawal and recovery.
These synthetic tests do not establish actual role policy, queries, enforcement,
credentials, native qualification or a journal format change.

For grantee role continuity, bind the complete graph across local grant lookup,
preparation and readiness, rotation and removal grant rechecks, populated access,
recovery and catalog audit. Recheck borrowed principal decisions, role definitions
and inheritance links through admission. Reject differing graphs at the same revision
even when effective exclusions agree. Allow reordered rows and separately validated
authorized epoch transitions. Change a borrowed role decision during final rotation
and removal publication. Require uncertainty without replay and preserve the
published history. Preserve holds, refusal, no replay and private transient
evidence. Compare separately supplied grantee graphs across all five outage checkpoints
and the local grant, and all withdrawal checkpoints and final removal against reviewed
assignments. Recheck borrowed rows through cutover, final publication, interrupted
recovery, containment and terminal recovery including catalog admission. A fresh held
or terminal run binds its first independently validated graph only within that run.
Keep the denial projection independent. These synthetic tests do not establish native
qualification.

For the independent nonmember denial account, bind a consistent complete role graph
across local lookup, populated access and outage evidence, rotation and removal previews,
withdrawal and cutover, removal denial stages and held or terminal recovery. Check
borrowed principal decisions, role definitions and inheritance links through final
admission and publication. Allow row reordering and validate epoch transitions
separately. Preserve holds, uncertainty, no replay and private transient evidence.
Do not add a nonmember requirement for preparation or empty grants. These synthetic
checks do not establish native qualification.

For portable SMB-T02/T03/T07/T08/T09, give both accounts independently valid
graphs at one privilege revision. Reject a missing shared GID assignment in either
direction, a changed common role generation or decision, and a missing inherited
edge. Accept reordered graphs and private assignments to common roles. Verify that
rotation and removal previews refuse before writes and catalog audit reports a
denial failure before sampling. Repeat the same conflict at every outage checkpoint
and require the exercise to fail. Interrupted, suspended and terminal recovery must
retain the hold and withhold credit for contradictory observations.

For synthetic access, cutover, removal and recovery, require paired management
client and server results with fresh clean contexts, a successful management
administrator session and explicit management refusals for A and B, including
the retired A credential at rotation cutover. Require reciprocal SMB administrator
refusals from both file clients. Bind scope, management instance and generation,
account metadata, contexts, session and stage. Cover populated access, cutover,
all three removal stages and terminal recovery. Retain the independent four-row
comparison during populated access. Reject a shared management and SMB instance
or administrator and nonmember aliases before approval. No real logins occur.

For M3-SMB-ID-001, exercise the portable synthetic SMB-T02 credential separation
comparison in `internal/sharing/separation.go`, separately from grant eligibility.
Compare four unordered supplied server-side login results for the reviewed file user
and an independent management administrator. Require successful own-service controls
with the correct principals and distinct synthetic session labels. Require explicit
cross-service authentication refusals in both directions with no session or principal.
Bind all results to one run, the current file identity and credential generation,
service epoch, privilege revision, and independent management instance and credential
generation and the same reviewed sample scope used for ACL evidence. Require
distinct synthetic actor and credential labels. Reject missing, duplicate, mixed-run
or stale results, guest access, transport errors and reused sessions. Recheck the full
grant once. Reject changed observations or session substitution during callbacks and
accept equivalent reordering. These synthetic observations use no secrets, implement no authentication
and perform no host, client or service operations. Real separation, trusted acquisition
and freshness remain pending, as do native and real client access and denial under #150.

For M3-SMB-ID-001, exercise `internal/sharing/snapshot.go` with supplied
memory-backed `ReaderAt` pairs as a portable SMB-T02/T08 subset. Require an
explicit complete revision, exact sizes up to 1 MiB per source, exact-length
reads and EOF. Compare fresh paired observations before and after effective
resolution, and bind the revision across review and rechecks. Reject truncated
records, growth and changed bytes. Recheck the live service epoch and credential
after callbacks. Withdrawal during lookup or the final read must invalidate
the decision. These
checks establish no host reads, path authority, production acquisition or
freshness, and cannot guarantee detection of change-and-restore or stale
providers. Native and real client access and denial remain required for #150.

For M3-SMB-ID-001, M3-SMB-RECOVERY-001 and M3-SMB-REVOKE-001, exercise
the private [identifier quarantine inventory](../../../internal/sharing/quarantine.go)
as an SMB-T02/T08/T09 subset. Supply a complete scoped exact assignment inventory
for UID, Samba SID and all GIDs with names and generations, bounded to 66 rows.
Require separate complete file, ACL and restorable reference sets under the same
nonzero revision, each bounded to 4096 rows. Require a unique nonzero object token
per key per source and exact generation. Reject retired, repeated, stale, missing,
extra, mixed and ambiguous evidence. Rebuild before and after callbacks and cover
preparation, rotation, withdrawal and recovery. Check that the journal records
presence per source and key without object IDs. These synthetic tests perform no
live reads or ID release and establish no durable registry, public API, native
qualification or journal format change.

For grantee and independent denial-account identifier quarantine, keep borrowed
assignments and file, ACL and restorable references stable within each observation
through first-use preparation, populated grant and access checks, five outage and
withdrawal checkpoints, cutover, terminal removal, final publication and catalog
admission. Validate initial populated denial history against independent controls.
Allow reordered rows and distinct tokens between observations. Preserve shared-group
checks, holds, uncertainty and no replay. Keep tokens private and transient, with no
new denial-account requirement for preparation or empty grants. These synthetic tests
do not establish native qualification.

For M3-SMB-ID-001, exercise the portable synthetic retirement safeguard in
`internal/sharing/retirement.go` through grant review and inheritance recheck
as an SMB-T02/T09 subset. Require one row in its own namespace for the UID,
Samba SID and every reviewed GID, including supplementary groups, with exact
generation, complete nonzero history revision and first assignment. Reject
retired or reused identifiers even without remaining references. For each of
files, ACLs and restorable copies, require explicit no references or references
only to the current generation. Reject unknown, mixed and stale references. Reject
missing, extra or duplicate rows and history drift with an unchanged revision.
After all grant provider callbacks, revalidate borrowed roster and history rows.
Reject membership, retirement and reference drift without a revision change.
Equivalent row reordering must preserve the decision. Bind the reviewed history
revision and normalized file, ACL and restorable reference states through ACL
samples, withdrawal and permanent removal. Exercise the 66-row maximum derived
from 64 total groups. This safeguard collects no evidence, maintains no durable
registry, grants no release or reuse authority and performs no revocation.
The supplied synthetic observations cannot detect change-and-restore or replacement
of the caller's slice headers. Trusted acquisition, freshness, native identity and
ACL behavior and real client access and denial remain pending.

For M3-SMB-ID-001 and M3-SMB-REVOKE-001, exercise the private in-memory
[credential lifecycle](../../../internal/sharing/credential.go) as a synthetic
SMB-T02/T08/T09 subset. Bind the account, credential generation and service
identity, instance and operation. Bind the supplied pre-withdrawal writable
handle and original session, a distinct pending reconnect session, service epoch,
the supplied sample scope including identity, service, dataset, root, run and ACL
revisions, file identity and baseline content digest. Reject evidence from another
fixture or filesystem even when file ID and bytes match. Withdrawal must
immediately block eligibility. Require ordered evidence
of blocked new access, closed sessions and handles, credential retirement, and
denial of old handles, reconnects and new logins before and after a distinct
service restart and after permanent removal. At each point require explicit server
denial of uncached read, write, reconnect and new login, zero returned and
committed bytes, and the unchanged baseline digest for the reviewed file. At removal
require an exact match to the original handle scope. Reject
missing, mixed, premature, replayed and out-of-order evidence and block
replacement on ambiguity pending reconciliation. Completed retirement grants
nothing. Only a newer same-account credential may proceed to fresh grant review.
Old credential-bound review and inheritance checks must fail. Permanent removal
requires a separate ACL comparison. Trusted first assignment, persistence,
actual #151 withdrawal and denial, native and client behavior, ACL retirement and
real credentials remain outside this synthetic subset.

For M3-SMB-ID-001, M3-SMB-REVOKE-001 and M3-SMB-RECOVERY-001, exercise
the local [withdrawal activity comparison](../../../internal/sharing/activity.go)
as an SMB-T02/T08/T09 subset. Require complete supplied old-credential activity
at isolation, drain, retirement, denial and restart, and after ACL withdrawal
for permanent removal. Cover up to 256 sessions including the original and pending
reconnect, and 1024 handles including the original writable handle. Require
unique synthetic IDs, exact coverage in any order, session links, file generation
and unchanged content. From drain require explicit closure. From denial require
reconnect denial for each session and zero-byte uncached read and write denial for
each handle. Bind scope, operation, service incarnation and stage, leaving failure
uncertain pending reconciliation. These synthetic tests perform no service effects
or acquisition, use no credentials, change no journal format and establish no
native qualification.

For synthetic SMB-T02/T03/T04/T07/T08/T09, require complete filesystem preservation,
six permission samples and effective ACL evidence at isolation, drain, retirement,
denial and restart for rotation and permanent removal. Bind each stage to its scope
and approved tree, verify old handles and recheck borrowed tree, activity and mapping
evidence across callbacks before replacement and completion. Only final removal may
withdraw root rights. Preserve uncertainty, holds and no replay.

Change an unrelated account between preview and confirmation, then refresh all
supplied observations to match the change. Require refusal before intent for
both rotation and removal. The consumed confirmation cannot be replayed.

For synthetic rotation and permanent removal, require complete membership, identifier
history checks and privilege exclusions for grantee and nonmember at isolation, drain,
retirement, denial and restart. Bind scope and stage, and preserve unrelated users,
groups and edges through rotation successor cutover. Recheck borrowed grant inventories
and stage evidence around authority, replacement and completion. Allow equivalent
ordering and keep identifier tokens within each observation. Refuse before intent and
report uncertainty after intent without replay. These checks grant no new authority
and establish no real credentials or native behavior.

For M3-SMB-REVOKE-001 and M3-SMB-RECOVERY-001, exercise paired fresh client
and server withdrawal refusals as an SMB-T08/T09 subset. From denial onward require
evidence for every old session reconnect and every old handle uncached read and write.
Bind stage, current sample scope, old credential generation and exact isolation
record. Require no issued session or principal, no transferred bytes and unchanged
content. Reject early, missing, mixed, stale, substituted and transport outcomes.
Cover rotation through successor activation, removal through terminal recovery, and
ordinary and interrupted containment. Preserve the independent inventory, closure,
denial and recovery checks and existing bounds. Complete inventory, trusted freshness
and process fencing remain external. These synthetic tests use no real probes or
credentials and add no service effects, acquisition, public API, format change,
native execution or #151 behavior.

**SMB-T03 · Exchange and deny (T3–T4).** From Finder as A, create a nested
directory and a file with deterministic bytes. Close it, reopen on Linux,
compare length and digest, append, rename and read back from Finder. Reverse
roles with a new file. Exercise truncation and deletion of disposable children.
Compare server contents after each close. From both clients as B, anonymous
and A with a wrong secret, attempt connection and direct access by known name.
Require denial, no data or directory listing and unchanged hashes, ACLs and
entries. Distinguish authentication failure from a valid B login denied access.
Use the [identity and access record](../../testing/M3/identity-access.md#record-exchange-and-denial)
to connect both exchange directions and each client denial to server evidence.

**SMB-T04 · Inheritance and isolation (T3–T4).** Repeat creation two levels
deep on each client. Verify owner, inherited rights, modified time at recorded
precision and round-trip names including spaces and a supported non-ASCII name.
A cannot change the ACL, transfer ownership, grant B access, remove the share
root or follow a link to the sibling sentinel. Check snapshot and alternate
stream restrictions. Verify the sentinel and unrelated export independently.
Use the [identity and access record](../../testing/M3/identity-access.md#record-inheritance-and-isolation)
to connect each client's results with the reviewed policy and preservation evidence.

For the portable synthetic SMB-T02/T04 subset of M3-SMB-ACCESS-001, compare
an observed ACL profile with an independent expected profile. Require exact
type `nfsv4`, a nonzero profile revision, and mode handling and inheritance
values each containing 1–64 bytes of lowercase ASCII letters, digits, hyphen
or underscore. Treat both values as opaque. Reject absent, malformed and
mismatched evidence. Check profile binding across grant rechecks, ACL
observations, withdrawal and permanent removal. Keep the independent
qualification flag and effective rights mandatory. These checks select and map
no native values and do not qualify a native profile. Trusted acquisition and
real native and client access and denial remain pending under #150.

The portable synthetic [inheritance comparison](../../../internal/sharing/inheritance.go)
covers parts of SMB-T01, SMB-T02, SMB-T04 and SMB-T09 for M3-SMB-SCOPE-001,
M3-SMB-ID-001 and M3-SMB-ACCESS-001. Recheck membership and compare rights for
the root, two nested directories and one file under each directory. Bind the
expected run, root, pool and filesystem, ACL generation, account, group and
reviewed public identity revision. Bind the root ACL to the supplied mount ID,
held root ID and path, each with its own generation.
Require a lexical canonical absolute non-root UTF-8 path without controls and
with a synthetic maximum of 4096 bytes. Reject missing bindings, noncanonical
paths, same-ID root replacement, mismatched parent generations and drift across
grant, inheritance, stricter-file and removal rechecks. Take bounded value copies
of the six supplied ACL samples before grant callbacks and reject subsequent changes,
including substitution with another valid object. Accept equivalent sample and denial
reordering. These observations cannot detect change-and-restore or replacement of the
caller’s slice headers.
These supplied observations do not resolve paths or operate on a filesystem or
host. Trusted acquisition, symlink and mount safety remain pending.
Require exact object kinds, unique IDs, nonzero object generations and parent links,
root ownership of the root and user ownership of children. Require inherited dedicated-group rights
on children and exact effective user rights. For the grantee, dedicated group, guest and outsider,
require separate explicit allowed and denied masks matching normalized filesystem
rights. Cover directory or file rights, ACL edits, ownership transfer and delegation,
plus root removal on the root or execution on files. Require denial of guest and
outsider access, delegation and file execution. Require an explicit normalized
`renameChild` allowance for the grantee and group and denials for guest and outsider on
the root and inherited directories. This decision covers renaming a child within
its directory independently of create and remove. Reject it on files and reject
missing, conflicting or extra decisions. Use in-memory observations without
mapping native ACL bits or performing renames.
Shuffle the six records and require the same result. Reject omitted objects, repeated IDs, disconnected cycles, mixed
runs and uniformly stale observations. Group access does not imply an owning
GID. Object generations track identity independently of content changes. The comparison
cannot authorize a grant or establish native ACL behavior.
Real native and client
access and denial remain required for #150.

The portable synthetic [target eligibility comparison](../../../internal/sharing/target.go)
covers SMB-T01/T02 for M3-SMB-SCOPE-001. Supply a separate enrollment with a
nonzero revision and complete first-use and current observations. Match both
observations to the enrolled pool and filesystem GUIDs and revision. Match
both locations and their generations to the reviewed ACL target.
Reject missing or mismatched identity, a target that is not a dedicated writable
ZFS data child, an accessible underlying mountpoint, and a populated first-use
observation. Reject content during initial preparation. Allow content in
established use only for the same reviewed identity. Require a fresh grant when
the use stage changes. Check enrollment revision and use stage binding through
grant rechecks, ACL, withdrawal and removal evidence. Reject file samples on
an empty tree and withdrawal handles during preparation.

Use synthetic inputs only. This comparison performs no host read, real enrollment,
mount or path check, write, client or service execution. Trusted acquisition,
prior-use authority, and real native and client access and denial qualification
remain pending under #150.

For synthetic SMB-T01/T02/T07/T08/T09, check a supplied populated dataset and
complete mount and other-export inventories against the enrolled target, reviewed
inventory revision and order-independent digest. Bound each inventory to 256 rows
with explicit counts and zero unused slots. Cover ordinary and successor access,
all five optional outage checkpoints, all five withdrawal stages for rotation and
removal, final removal and terminal recovery. Bind scope, stage and optional
checkpoint. Reject transient remounts, overlapping exports, stale or alternate
backing and surplus rows. These observations establish no real effects, interfaces
or qualification.

The portable synthetic [overlap comparison](../../../internal/sharing/overlap.go)
covers SMB-T01/T02 for M3-SMB-SCOPE-001. Supply a separate complete,
revisioned inventory of mounts and other effective exports across protocols,
with at most 256 rows each. Require exactly one selected mount matching the
target path, mount ID and generation, pool and filesystem. Reject missing,
ambiguous, substituted, nested or alternate mounts, and other exports on the
same filesystem or at equal, ancestor or descendant paths. Exclude only the
exact owned export. Resolve each supplied export to the deepest component-boundary
mount and require matching pool and filesystem. Reject missing or contradictory
backing. Accept unordered rows and unrelated siblings. Bind an order-independent
SHA-256 inventory digest and revision around lookup callbacks and to grant
rechecks, ACL and withdrawal evidence. Reject drift without a revision bump and
retain no unrelated inventory rows in the reviewed grant. These synthetic
comparisons do not guarantee freshness.
Real collection, alias resolution, mount safety, host and service
behavior, runtime and native or client access and denial remain open under #150.

The in-memory synthetic [stricter-file comparison](../../../internal/sharing/stricter.go)
covers the SMB-T02 stricter-file subset of M3-SMB-ACCESS-001. Require a valid
six-object inheritance fixture and a distinct restricted sibling file. Bind supplied
observations to the review, objects and ACL fingerprints. Check each attempt against the
expected generation of the file it addresses. Require a valid independently reviewed
restricted sibling name distinct from the control name under `strings.EqualFold`.
Require exact name matches for all three denials and reject altered names in the
preserved inventory at access and rotation even if the inventory digest is recomputed.
Retain the existing unique-path checks. For the same authenticated,
share-allowed grantee and successful SMB file-user session from those four login
observations, require a successful normal sibling read first with matching size and
digest. Require the same session for all three restricted-file denials and reject
management-session substitution, mixed runs and stale grants. Take bounded value copies of all four attempts before grant
callbacks. Reject subsequent changes, including substituted content or a repaired denial.
Require explicit filesystem denials of read, write and
truncate on the restricted file. Reject missing or duplicate evidence, wrong denial causes, transferred
data on denial, stale identities, and changed content or ACL fingerprints. Ordinary
inheritance remains required. Native and real client acceptance remain open.

**SMB-T05 · Invalid edit and rollback (T2–T4, T6).** Start with verified
access and an open file. Submit malformed configuration, an unsupported option
and a valid parse with broader effective access. Require rejection before live
replacement, no reload, the same active bytes and uninterrupted access. Repeat
from absence and expect no export. Then inject reload failure after publication
and a false success with wrong observed access. Require containment, restoration
of the exact trusted predecessor and fresh A/B checks before reporting rollback.
If prior authority changed or rollback fails, require isolation and a visible
unresolved result. Never overwrite an external edit.

**SMB-T06 · Contention (T4).** Use distinct sessions for A on the two clients.
Hold an exclusive byte-range lock, request a conflicting lock on the other
client and verify no conflicting write takes effect. Release, reacquire and
verify the resulting bytes on both clients. Reverse roles. Repeat with a
deny-write open and a disconnected holder. Bound waits and record the actual
release outcome. A stale lock or silent conflicting write fails the case.

**SMB-T07 · Independent availability (T3–T4, T6).** With a healthy share,
stop and restart management and its helper separately. Check an existing
handle, a new connection, a denied login and the unrelated service throughout.
No Samba restart or permission change may follow the management outage.
Change the owned configuration externally and require drift reporting and
blocked management changes on reconciliation. Repeat with an extra group
member and an edit that widens access. Require immediate containment on
detection and verify that neither new nor established sessions can read
server data until the reviewed rights are restored.

**SMB-T08 · Interrupted changes (T2–T4, T6–T7).** Interrupt after durable
intent, after replacement, during reload and after verification before result
acknowledgement. Include full state storage, lost sync, failed containment,
restored stale state and incompatible upgrade or downgrade. Restart and compare
the live service, state and files independently. Require one attributable
outcome or blocked reconciliation, never blind replay or automatic regrant.
Verify unauthorized network paths stay closed, including IPv6. If isolation
fails, demand an explicit exposure warning and local recovery before continuing.

**SMB-T09 · Withdrawal (T3–T4, T6).** Hold a writable handle on one client
and disconnect the other with reconnect pending. Revoke A. Attempt an uncached
read and write through the old handle, reconnect and open a fresh session.
Verify denial at the server and no new bytes committed after revocation.
Repeat after service restart and credential retirement. A failed session
closure prevents a success result. Preserve data, ownership and unrelated
accounts. A previously downloaded copy cannot be recalled.
Use the [identity and access record](../../testing/M3/identity-access.md#record-retirement-and-withdrawal)
to link credential and ACL retirement to the separate withdrawal evidence.

The synthetic [permanent removal comparison](../../../internal/sharing/removal.go)
covers an SMB-T04/T08/T09 subset for M3-SMB-REVOKE-001, separately from
credential rotation. Bind the full grant, original handle scope and reviewed
six-object fixture baseline. Reject an altered baseline across grant callbacks and
hold withdrawal for reconciliation. Require exact original handle scope at removal and
preserve all six object generations.
Require #516 denial through restart and fresh denial after removal. Compare the
same dataset and root under a newer ACL revision. The root grant and projected
inheritance must be exactly removed. Require full root denial bound to the reviewed
public identity revision and unchanged descendant object ACL decisions, without
inferring reachability through the root. Root denial includes `renameChild` after
permanent removal. Child ACLs, ownership, topology,
supplied file digests and unrelated controls remain unchanged. Reject partial,
mixed and replayed observations and replacement. Removal cannot release IDs. Do not
recursively rewrite children. This synthetic comparison performs no native
credential, ACL or service action, provides no persistence and establishes no
support. Real native and client access and denial remain open for #150.

For M3-SMB-ID-001, M3-SMB-REVOKE-001 and M3-SMB-RECOVERY-001, exercise
the local [removal preservation inventory](../../../internal/sharing/preservation.go)
as an SMB-T02/T08/T09 subset. Supply a complete rooted synthetic inventory of at
most 4096 regular files and directories. Require unique IDs and sibling names,
exact parent generations, owner UID and GID, names, file content and descendant
ACL fingerprints. Pin an order-independent digest in the removal request and
compare it at preview, confirmation, after intent and after removal in a fresh
scope. Cross-check all six samples and withdrawn handles, preserve descendants and
check the root ACL separately. Verify that drift before intent refuses removal and
drift after intent leaves the outcome uncertain. These tests perform no native
traversal, acquisition or service effect and establish no journal format change or
support claim.

## Receipt and stopping rule

For each authorized case record signed source and suite revisions, exact host
and package identities, disposable topology, case ID, client pairing, actions,
expected and observed outcomes, timing limits and sanitized before/after
evidence. Include independent file and ACL observations, config digests,
service identity, job outcome and teardown. Never export secrets or raw host
inventories. Distinguish pass, failure, skip and unobserved steps.

Stop on unexpected exposure, target drift, unbounded activity or uncertain
cleanup. Contain the disposable service, retain failure evidence and verify
session, process, mount, credential and fixture retirement independently.
Require fresh authority before retry. Preserve all failed cases. Only the
maintainer can accept the resulting scope. NFS, SFTP, mixed-protocol access
and broader release qualification require their own evidence.
