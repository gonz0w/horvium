# Engineering design for one local SMB share

Cam adopted this design at `5332e95` on 2026-12-26 in [PR #511](https://github.com/gonz0w/horvium/pull/511#issuecomment-8099081449).
[#149](https://github.com/gonz0w/horvium/issues/149) links the
[requirements](PRD.md) and [test design](TDD.md). This is a design for a
controlled first deployment. No service or writer is enabled.

## Local identity discovery

The unprivileged inventory reads the fixed public FreeBSD `/etc/passwd` and
`/etc/group` files using the existing scheduled refresh and generation. Authenticated
Users and Groups pages and `/api/users` and `/api/groups` expose the same observation
as the existing inventory CLI. Users show UID, primary GID and group, no-login
status, supplementary groups, candidates, blockers and pending checks. Groups show
GID, primary and supplementary members, and blockers. A candidate is a local group
whose sole local member is the user. Sorting, filters and pagination use the shared
inventory contract. Stale data withholds candidates and unavailable data is not an
empty successful result. This observation does not establish NSS authority, enabled
or non-administrator status, Samba or SID mapping, ACLs or an export.

Users and Groups accept `exact=true` in the Console. Compare a nonempty name
case-sensitively before pagination, then open the matching detail when no
explicit selection was supplied. An empty name leaves the list unrestricted
by name. The candidate filter can further narrow either list.

Users and Groups accept an optional `id` filter in the Console for UID and GID,
respectively. Blank leaves IDs unrestricted. Otherwise accept canonical ASCII
decimal from 0 through 4294967294, without leading zeros. Match the numeric ID
alongside name and candidate filters before counting, sorting and paging. Keep
every matching record, including duplicate IDs. Retain the filter in detail and
page links. An ID-only query does not select a record. Stale and unavailable
observations retain their existing handling. The API and CLI do not accept this
Console filter, and lookup reads only the cached observation.

Link the user UID and primary GID in user details, and the group GID in group
details, to the corresponding ID-only Users or Groups list in the displayed
generation. Provide the same links in the dataset picker, selected preview and
same-observation or unchanged recheck. The primary GID remains linked when its
group name is unresolved. Link the dedicated group GID separately when it
differs from the primary GID. A list narrowed by ID and name or candidates
offers the same ID-only lookup. These
links clear the name, candidate and page settings and do not select a record.
Show all matching records, including blocked records and duplicates, or an
empty result. Existing exact-name links and freshness rules remain unchanged.
The lookup triggers no collection and changes no API, CLI or permissions.

Link primary and supplementary memberships and the two identities in a
permission preview by exact name within the displayed generation. Drop the
source list's filters and offset so blocked records remain inspectable.
Leave unresolved primary groups unlinked. A missing member shows no exact
match, without substituting another account or refreshing the observation.

The group inventory adds an optional `CandidateUser` name for an unblocked
group with exactly one primary or supplementary member. The member must be
unblocked and list that group as a candidate in the same observation.
Group detail links this pair to the existing dataset picker. The preview
validates the pair again. The reverse lookup stays out of raw local records.

Users and Groups accept `sort=candidates` through the Console, API and inventory
CLI. Sort matching rows before pagination, candidates first and then by name
within each set. Descending reverses both comparisons. Stale observations
withhold both directions of the relationship and fall back to name order.
Existing filters, name and numeric sorts and generation selection remain available.

The Console accepts `candidates=true` on Users and Groups only. Match users
with at least one candidate group and no local blockers, or groups with a
candidate user. Combine this with the name filter before counting, sorting and
paging. Count each matching entry once. Preserve the filter in detail and page
links. If identity checks are stale or unavailable, withhold the filtered rows,
count and page links and offer collection. The API and CLI keep their existing
queries.

## Read-only permission preview

The selected dataset in Storage links to an account picker on the authenticated
Console `/access-preview` page. In this mode require `generation` and
`dataset_guid`. Accept an optional name `filter`, `exact=true`, `membership` and
page `offset` with them. An absent or empty `membership` includes both types.
Accept `primary` or `supplementary` to select one. Resolve the dataset by GUID
in the current cached generation. Require fresh identity, pool and dataset
observations and a matching pool record.
Show the pool name, GUID, reported state, mount path or state and observed
blockers before account selection, including on later pages and when no
candidates match. For a confirmed mount show read-only status and nested mount count, as in the
selected preview. Show unknown details for unconfirmed mounts. Use
the same cached dataset checks as the selected permission preview. Keep blocked
datasets inspectable. An empty blocker list does not complete the independent
checks or grant access.

Use the same candidate pairs as Groups. By default, match a case-sensitive
substring of either name before paging. With `exact=true`, match the complete
user or group name. An empty name does not restrict pairs by name. Optional
`uid`, `primary_gid` and `gid` filters match the user's UID, primary GID and
candidate group's GID exactly. The user's primary GID can differ from the
candidate group's GID.
Accept canonical ASCII decimal IDs from 0 through 4294967294, with no leading
zeros. A blank value is unrestricted. Combine the ID, membership and name
filters before counting and paging. Show 50 pairs per page in
group name order with both numeric IDs and the observed
primary or supplementary membership of each pair. Show the user's primary GID
and resolved primary group in each row, separately from the candidate group and
its GID. Link a resolved primary group to its exact identity detail in the same
generation. Show Unresolved and retain the primary GID when the name is missing.
The name filter continues to match the user or candidate group. Link each user
and candidate group name to its exact identity detail in the same generation.
Provide **Search Users** and **Search Groups** even when no pairs match. These links
carry the applied name filter and exact mode to the corresponding identity list
in the same generation, with its first page and no candidate-only or membership
filter. For an applied UID, primary GID or candidate GID also provide the
corresponding ID-only Users or Groups lookup in the same generation. Show one
Groups lookup when both GID filters have the same value. Include these links for
empty results, leave records unselected and allow blocked records to appear. An empty candidate
list does not establish that an identity is missing. Selecting a pair opens the
existing preview by dataset name in the same generation, which validates the
selection again. A selected
preview can reopen the account picker with its dataset GUID. When a preview
comes from a filtered or later candidate page, its Console link carries both
`candidate_filter` and `candidate_offset` so the return link restores that page.
The link may also carry `candidate_exact=true` and `candidate_membership` with
both fields to preserve exact matching and the `primary` or `supplementary`
membership filter. Carry `candidate_uid`, `candidate_primary_gid` and
`candidate_gid` when the corresponding ID filters are set. Page links retain the
applied filters. Reject partial, duplicate or invalid return fields. Applying a
search starts at the first page.
A direct, identity-first or rechecked preview opens the first unfiltered candidate page.
Clearing the name, exact mode, membership and ID filters also returns to the first
page. No new collection or API and CLI inputs are required.

In the permission preview context, show the selected candidate's observed
membership as primary or supplementary. Show the user's primary GID and, when
resolved, link the primary group by exact name in the same observation. The
candidate group and its GID remain separate. This context also appears in the
dataset picker and an unchanged recheck preview. These public local observations
do not establish effective membership or access. The API and CLI remain unchanged.

When a selected user has more than one candidate group, provide **Compare
groups for this user** in the selected preview and an unchanged recheck. Open
the first candidate page for the same dataset GUID, generation and user UID,
clearing other candidate filters. Do not select a pair. Preserve the existing
**Choose another account** return link. A changed recheck does not offer this
comparison.

An authenticated operator follows a candidate group from user detail to
`/access-preview`, filters and pages observed datasets, and selects one exact dataset.
The preview binds the user and UID, group and GID, dataset and pool names and GUIDs
to one inventory generation. It presents the intended rights and denials described
by this design, blockers and independent checks still pending. Pool roots and pools without `ONLINE`
health withhold intended rights. The observation supplies no evidence of
enrollment, emptiness or actual permissions. The authenticated `GET /api/access-preview` requires
`generation`, `user`, `group` and `dataset`. The inventory CLI accepts the same
selection. A stale generation requires a fresh selection. Public records are limited
to printable ASCII as in local discovery. The preview does not write or grant access
and does not establish native or client qualification.

After candidate validation the Console uses the existing dataset filter, sort
and pagination. It rechecks the page generation and the freshness of identity,
pool and dataset observations under the publication lock. Only the visible
rows (at most 500) need pool lookups and mount checks. Scan the cached pool
records once for the names on this page. Apply the same pool-root, pool health
and mount rules as the individual preview. No host access occurs during lookup.

Show observed used, available and referenced bytes alongside pool name, GUID
and health, mount point or state, each blocker, the dataset name and GUID. For confirmed
mounts show read-only status and nested mount count in the mount point cell.
For other mount states identify the state without inventing those values. Show
the same three byte values in the candidate picker, selected preview and unchanged
recheck preview. A missing pool record leaves the dataset
visible without a link or invented mount facts. Other blocked rows still open
a preview for review. The displayed values and a clear row cannot establish
access or first-use emptiness.
The general dataset inventory, API and CLI keep their existing contracts.

Provide **Search pools** for each matching pool in the dataset picker, the
candidate picker, the selected preview and an unchanged recheck preview. Search
Storage Pools by the pool name as a substring in the same generation. Do not
preselect a pool. Similar names can appear, so the operator compares the GUID.
A dataset row with no pool record offers neither selection nor pool search.
The search reads the cached observation and does not trigger collection.

Console dataset links carry the complete filter, sort, direction, offset and
page size. Validate these together using the dataset query limits, without
reading a second page. Build the return link from those fields and the same
generation, user and group. Clearing the filter resets the offset to zero.
Direct previews without these fields and previews from recheck return to the
default list. Collection and recheck use only the selection.

The selected preview offers **Recheck selection** after a collection request or a
scheduled refresh. Authenticated `GET /access-recheck` and `/api/access-recheck`,
and the `access-recheck` inventory resource, take the original generation, user,
group and dataset. The comparison uses the current observation and the retained
prior baseline only. It compares selected names, UID and GID, primary and
supplementary groups, membership, pool and dataset GUIDs, pool health, visible mount
checks and blockers. Usage counters are excluded. With no newer observation it
reports that state. An unchanged selection returns an updated preview. A changed
selection shows before and after differences, withholds rights and requires a new
selection. The changed Console result also shows the original UID, primary GID,
dedicated GID, dataset GUID and pool GUID together from the validated baseline,
including when only one field changed. In the changed result, **Look up user** and
**Look up group** search the original names exactly in the comparison's current
generation, including noncandidates. **Search datasets** searches for the original dataset name as a
substring in that generation without preselection. For a changed UID, primary
GID or dedicated GID, each numeric before and after value links to the existing
exact ID filter in that current generation. An old ID may be missing or reused. Results
can include duplicate or blocked records. When a selected user or dedicated group
is missing, retain its former UID and primary GID or dedicated GID in the changes
with **No longer observed** for the missing binding. A missing user does not imply
its former primary group is missing. Only numeric values link to an ID search.
These links do not select a record.
For a missing dataset or pool, show the former name and GUID with **No longer
observed** as the current value. Compare the original pool independently even
when the dataset is absent. If the pool is present, report changes to its GUID
and health. Skip mount comparisons unless both records are present. The changed
result withholds the preview, proposed rights, pool search and first-use inspection.
Operators check IDs and GUIDs
and reselect because names can be missing or reused. Retain the fresh Users
fallback. These Console links do not change API or CLI inputs and do not open a
preview automatically. Expired, stale or unavailable observations do not
establish a match.
On an expired or unavailable Console GET for the permission preview,
dataset-first candidate picker or recheck, offer **Choose from the current
Users observation** and **Choose from the current Datasets observation**.
Each starts without the previous selection, generation or filters. Advise the
operator to request collection if needed and reselect.
Normal previews keep their same-generation rules. Recheck adds no writes, retention
extension or authority and does not qualify native, browser or end-to-end behavior.

When the selected preview has mount evidence and fits the existing form bound,
the Console posts the generation, user, group and dataset with the fixed return
value `/access-recheck` to the existing CSRF-protected `/refresh` handler.
Validate the complete comparison before requesting collection. Under the
publication lock, check the baseline is retained and reserve a refresh only
when that generation is still current and no collection is active. The form
uses the updated baseline after an unchanged comparison. It does not extend
retention. Other return paths and the JSON refresh contract reject these fields.

A successful standard submission redirects to the server-built comparison URL.
When validation has already compared a newer retained observation, HTMX shows
that comparison in the workspace and replaces the browser URL with the same
recheck GET. It does not start another collection. A changed selection
withholds proposed rights. An unchanged selection uses the newer baseline.
When the current generation still matches the baseline, including during an
active collection, HTMX keeps the displayed preview and offers the recheck link
in the status message.
If validation finds an expired baseline or unavailable observation, reject the
request without collecting and withhold the stale preview. Render the fresh Users
and Datasets recovery links without selection, generation or filters. Return 409
for an expired baseline and 503 for unavailable inventory. Render the full page
for a standard form and retarget the HTMX response to the workspace. Preserve
other errors, ordinary refresh submissions, and API and CLI behavior.
Collection is asynchronous. Use the existing recheck action after it finishes.
An incomplete picker, a changed selection, unavailable mount data or an
oversized selection keeps the ordinary inventory refresh behavior.

The collection worker obtains a bounded unprivileged FreeBSD mount observation
using `getfsstat` with `MNT_NOWAIT`, with two samples bracketing inventory collection.
The selected dataset displays the mount point,
read-only status and nested mount count when mounted. Missing, ambiguous and
unavailable observations are identified without inventing details. Withhold proposed
rights for unavailable or inconsistent observations, missing or multiple matches,
stacked or nested mounts, read-only mounts, root, detected nullfs aliases and
overlap with management paths or `/etc`, `/boot`, `/dev` or `/root`. Also
block an observed ancestor mount other than ZFS or UFS and an exact `.zfs`
component in the dataset or mount path. Keep mounted facts and other blockers
visible in both pickers and the preview. A recheck reports changed blockers.
Withhold the first-use reference when these blockers are present. These checks
use the collected mount records and add no host probes.
These checks do not establish mount identity, path safety,
export isolation, enrollment or ACL behavior. No privileged helper is added.

For an unblocked mounted selection, the Console presents an **Inspect first use
on FreeBSD** reference, including after a same-observation or unchanged recheck.
Show the dataset, mount, selected user, UID and primary GID, dedicated group
and GID, and candidate membership for comparison with the local report. Compare
each candidate's name, UID and primary GID with the selection. Compare membership
only when the report identifies the same group name and GID. Identify the
dedicated group separately from the user's primary group and the directory owner
group. Provide the fixed
`share-inspect` example with quoted operator-supplied variables and no observed
values interpolated into the command. Do not show this reference for the picker,
blocked, changed, stale or unavailable selections. The Console does not execute
the command or receive its report. The host inspection is independent of the
preview observation. Blockers and pending checks still need review.

The local FreeBSD `share-inspect` command reads a protected configuration and an
exact dataset and mount under the caller's permissions. It uses no token or network.
It requires an exact unique unblocked mount before and after inspection and walks
directories by descriptor without following symlinks. It reports `Dataset`, `Mount`,
`OwnerUID`, `OwnerGID`, `Empty`, `NFSv4ACL`, `Blockers` and `Pending`. Emptiness is
limited to whether one directory entry is visible. Root ownership and NFSv4 ACL
`fpathconf` capability do not establish actual rights. Child names are not returned.
Exit zero means the command wrote a complete newline-terminated JSON report,
even if blocked. Inspection failure returns no report. An output error or short
write returns nonzero with `output unavailable` and may leave partial output,
which must be discarded. An unavailable, mismatched or
unsafe target or changed mount observation returns nonzero. This is not GUID or enrollment
proof and does not grant access or qualify native, browser or end-to-end behavior.

When NFSv4 ACLs are supported, inspection returns an ordered `ACL` array.
The descriptor reader uses the [FreeBSD 15.1 ACL layout and constants](https://github.com/freebsd/freebsd-src/blob/releng/15.1/sys/sys/acl.h). Each
entry has a one-based `Index`, `Principal`, `Type`, `Rights` and `Flags`. Principals
are `owner@`, `group@`, `everyone@`, `user` or `group`. Only numeric named users
and groups carry `ID`. Types are `allow`, `deny`, `audit` and `alarm`. Rights and
flags are string lists. Two ACL reads from the held descriptor must match around
the directory check, with at most 254 entries. Failed, malformed, unknown or
changed ACLs return nonzero without a partial report. Unsupported ACL capability
omits the array. Entry-indexed blockers conservatively identify explicit broad
`everyone@` access and ACL or ownership changes allowed to non-owner principals
or inherited from a propagating owner entry. Flag an allow entry with `delete`
for a non-owner principal when it applies to the root, and an allow entry with
`execute` and `file_inherit` for any principal, including `owner@` and an
`inherit_only` entry. A `delete_child` right alone and directory traversal
without `file_inherit` do not trigger these findings. The warnings depend on the
ACL and remain available if local directory records change or are unavailable.
They do not evaluate effective rights. Review inherited entries, deny order and
the ACL independently. Existing
blockers and pending checks remain distinct, and a completed blocked inspection
still exits zero. ACL data is not exposed over HTTP.

The CLI compares two independent observations from the public local directory
collector before and after root inspection. Only identical parsed observations
supply names. Look up UIDs and GIDs separately. Report `LocalOwner` and
`LocalGroup` for the directory and `LocalIdentity` only on named ACL entries.
Each has a `State` of `matched` with a unique `Name`, `missing` or `ambiguous`.
Missing or ambiguous named entries add indexed blockers. Ownership checks still
use the numeric UID even when several names share UID zero. If either observation
fails or the two differ, mark all matches `unavailable`, omit names and add one
directory blocker while preserving the numeric inspection and ACL-derived
inheritance findings. No membership lists, NSS queries or preview generation
binding are involved.

For candidate matching, use stable directory observations and review allow entries
beyond ancillary reads (`read_named_attributes`, `read_attributes`, `read_acl`
and `synchronize`). Use the existing unblocked local users with candidate groups. A named user
maps directly to that account. A named group maps through the same sole-member
candidate relationship used in the preview. For `group@`, use the current
directory group only. For a `group@` allow entry beyond ancillary reads, add
one indexed blocker when `file_inherit`, `directory_inherit` or `inherit_only`
is present because children can have different groups. This ACL finding remains
when directory records change or are unavailable. Omit the current group
comparison for `inherit_only`. Keep `owner@` and `everyone@` under their
existing checks.

Attach the optional `Candidate` with account `Name`, `UID` and numeric
`PrimaryGID` to each such match, including direct users. For named-group and
current `group@` candidates, add optional `Membership` as `primary` or
`supplementary` from the observed sole-member
relationship. Omit it for direct user candidates. Compare membership with the
preview only for the same group, using the named entry's `ID` and
`LocalIdentity` or `OwnerGID` and `LocalGroup` for `group@`. Strict JSON
consumers must accept the added `PrimaryGID` field. Block an unmatched account
or group by index and identify each candidate whose UID differs from the first, referencing
both entries. The first match has no authority. Compare every candidate manually
with the preview. Deny order and inherited outcomes still require separate review.

## Who owns each change

Use a dedicated Samba instance for one share. This costs a separate service
configuration and listener reservation, but it lets an operator contain a
failed change without restarting an unrelated file service. Decline a host
with conflicting listeners, includes, automatic exports or another writer.
Do not import, rewrite or reload an operator's Samba installation.

| Owner | Authority and limits |
| --- | --- |
| Local administrator | Commissions the server identity, allowed private interfaces and clients, service owner and recovery access. Approves the exact grant, change or removal. A file login never authorizes management. |
| [Identity work #150](https://github.com/gonz0w/horvium/issues/150) | Owns the reviewed local account and group binding, SMB credential lifecycle and explicit root ACL preparation. It must qualify them before export. |
| [SMB work #151](https://github.com/gonz0w/horvium/issues/151) | Owns the dedicated instance's complete generated configuration, activation, access checks, withdrawal and recovery. It cannot provision accounts or change dataset properties. |
| Samba | Authenticates clients and serves files directly. Its private authentication state, locks and open files stay under the native service's control. Management outages must leave healthy file access intact. |

Keep the [local identity decision](../../adr/0003-peer-and-identity-scope.md).
Require a separately qualified file-only account with a dedicated group whose
only effective member is the grantee. Include primary and supplementary
membership in both directions. Bind the reviewed name, UID, GID and Samba
security identifier to one account generation. Reject aliases, reused IDs,
privileged roles, disabled accounts, unresolved mappings or extra members.
Quarantine retired IDs while any ACL, file or restorable copy refers to them.

Use a distinct per-user SMB secret provisioned through a protected local
channel into Samba's credential store. No management token reuse, guest mapping,
shared account, shell access or file login to the helper. Never put credentials
or password material in plans, command arguments, generated share text, audit
records or receipts. A reset invalidates old access, including live sessions,
before a new grant. [M1 administration](../../adr/0005-m1-access-and-state.md)
does not authorize these writes.

## Grant access without granting control

Start with one dedicated, empty, writable ZFS filesystem on the
[enrolled pool](../../adr/0006-storage-ownership-and-plans.md).
Bind the pool and filesystem GUIDs, mount identity, held directory identity,
canonical path and their reviewed generations. Refuse a pool root, system or
management storage, snapshots, nested mounts, alternate paths, symbolic links,
shared ancestors or descendants of another export, and any other protocol
exposing the tree. Inspect the effective configuration, not just the registry.
Require an inaccessible underlying mountpoint and a service start check so a
missing mount never exposes the directory beneath it. Recheck on restart.
After first use, verify the same binding without requiring an empty tree.

Require a prequalified NFSv4 ACL profile on FreeBSD ZFS. Record ACL type,
mode handling and inheritance properties and compare the effective ACL on
disk with the expected profile. [OpenZFS property definitions](https://openzfs.github.io/openzfs-docs/man/master/7/zfsprops.7.html)
inform the design. Qualify the installed implementation independently.
Do not translate POSIX ACLs, change ZFS properties or recursively rewrite data.

| Object | Required effective rights |
| --- | --- |
| Root directory | Root owns it. The dedicated group may list, traverse and create, rename or remove children. It cannot replace the root, take ownership or change its ACL. |
| New files and directories | Map the creator to the bound UID. Inherit group access through nested directories. Permit file reads, writes, truncation and basic attributes. Permit traversal and child operations on directories. Do not grant file execution through the share. |
| All objects | Deny guest and other file identities. Deny delegation, ACL edits and ownership changes by SMB clients, including the creator. Keep privileged local recovery separate. |

Require both the service allowlist and filesystem authorization. An allowed
identity cannot override a filesystem denial. Do not force a common UID or
depend on a hidden share name. Reject a profile if creator rights, inherited
entries, share extensions or alternate paths can grant more access. Deny
access through links, snapshot views and unreviewed streams. Never infer
safety from a mode string alone.

### Portable identity comparison

The private [permission planner](../../../internal/sharing/plan.go) previews
root ACL preparation for an explicitly selected account, dedicated group and
enrolled filesystem. The selected identities and enrollment must match the
supplied grant evidence. Preparation requires the selected filesystem to be
empty and the complete, qualified root to be owned by root, assigned to the
dedicated group, creator-restricted and free of other rights. The root and
projected child rights must either all be zero or already match the complete
profile. Partial or unexpected rights are refused.

The preview records the observed and desired rights and distinguishes a grant
from an unchanged profile. Before use, a fresh plan must match the preview.
An independent postcondition review must match the complete reviewed scope.
A changed grant requires a strictly newer ACL generation, while an unchanged
profile requires the same generation. Existing grant review retains its full
requirements. The planner consumes supplied observations and performs no ACL
write, authority check, service operation or native/client execution. Trusted
acquisition, real permissions and client access and denial remain pending.

The [private comparison](../../../internal/sharing/identity.go) checks two
normalized snapshots for exact equality and requires the profile above.
It accepts one membership entry across both sources. Duplicate entries,
unknown rights and missing generations fail closed. The credential binding
contains a subject and generation, never a secret.

The synthetic ACL profile comparison requires an observed profile and an
independent expected profile. Both must have type `nfsv4`, a nonzero profile
revision, and mode handling and inheritance values. Each value is an opaque
1–64 byte string of lowercase ASCII letters, digits, hyphen or underscore.
Reject absent, malformed or mismatched evidence. Bind the profile through grant
rechecks, ACL observations, withdrawal and permanent removal. The independent
qualification flag and effective rights remain mandatory. This comparison does
not select or map native values or qualify a native profile. Trusted acquisition
and real native and client access and denial remain pending under #150.

The private [effective ACL comparison](../../../internal/sharing/effective_acl.go)
requires 108 supplied decisions, each for one operation. The four principals
are the grantee including creator rights, the dedicated group, guest and outsider. Each
principal has decisions for ten root, nine projected-directory and eight
projected-file operations. The evidence binds the exact assignment, membership
revision, service epoch, profile, held location and ACL generation. It rebuilds and
checks rights and rejects omissions, duplicates, unknown decisions and extra grants.

The comparison applies during preparation, confirmation, rotation, recovery and
removal. After withdrawal it requires full denial on the root and prospective
children while preserving existing descendants. These synthetic decisions do not
translate native ACEs, probe files, provide a public interface, change the journal
or qualify native and client behavior.

Ordinary and successor access require an independent 108-decision evaluation
for the exact access run, credential, service instance and reviewed target.
The local checks around collection remain mandatory. Each existing object
also carries separate dedicated-group decisions. These follow the six
samples and derived objects through exchanges, outages and withdrawal.
The restricted sibling denies every group operation. Permanent removal
requires explicit group denial on the root while preserving the decisions
on existing descendants.

The private [permission workflow](../../../internal/sharing/workflow.go) brings
this preview into a single-owner first-use sequence. One pending review binds
explicit intent and operation number to an actor, authorization revision and a
finite lifetime supplied by its owner. A matching review is consumed once. The
workflow rechecks authority and the preview, requires acknowledgement of intent
before any effect, then rechecks after recording. If a change is needed, it asks
the supplied provider for a conditional change of the dedicated group rights.
It independently confirms fresh observations and requires acknowledgement of
completion before reporting prepared or unchanged. An unchanged profile needs
no write.

Uncertain outcomes block further work. Read-only inspection compares the
observed state with the prior and desired profiles or reports unknown. Inspection
does not clear the block or replay an effect. The workflow uses synthetic supplied
providers and does not establish real authorization, a durable journal,
reservations, trusted acquisition or a production ACL writer. Native and client
qualification remain pending under #150. End-to-end tests are deferred until
final integration.

The private permission journal in
[`journal.go`](../../../internal/sharing/journal.go) and
[`journal_record.go`](../../../internal/sharing/journal_record.go) connects
that workflow to a supplied byte store. A single bounded, canonical, versioned
JSON record contains a checksum and is bound to the installation and an
independently supplied head digest. Publication uses conditional replacement.
Only an explicitly commissioned initial record can start a journal. Missing,
malformed, stale or foreign records refuse opening.

The journal reserves an operation before returning a preview, records intent
before a conditional permission change and records completion with the observed
ACL generation. Restart invalidates approvals and retains the operation high-water
mark. An unresolved intent is restored for inspection only and is never replayed.
The current terminal disposition remains available until the next reservation.

This portable journal is exercised with a synthetic byte store. Its owner must
supply a trusted head, durable storage, fencing, retained history, fresh
observations, authorization and the ACL writer. A checksum detects record damage
and does not establish authority or durable publication. Native and client
qualification remain pending under #150.

The private [journal publication contract](../../../internal/sharing/publication.go)
uses a supplied exclusive fenced directory and independently pinned installation
and head. It bounds reads and validates canonical transitions before creating an
exclusive stage. Publication requires file sync and close, predecessor and fence
rechecks, conditional installation, directory sync, exact readback and an
independent head acknowledgement. A failed owner retires without replay or reset.
An ambiguous installation is retained for reconciliation.

The contract changes no journal wire format and is exercised with in-memory
providers. It creates no real files and changes no M2 namespace. Production
persistence and fencing, service effects and native/client qualification remain
pending under #150.

The private [local selection integration](../../../internal/sharing/local.go)
accepts exact public account and dedicated group names and an enrolled target.
The selection must match an explicit qualified binding. Each observation uses a
complete, local, revisioned [membership inventory](../../../internal/sharing/membership.go)
of supplied resolved users, group references and supplementary UID/GID pairs.
It rejects aliases, duplicate IDs, dangling or duplicate edges and any extra
dedicated-group member, including a primary or supplementary member absent from
the public files. The selected user and complete group set must also match
independent effective lookups and supplied public passwd and group records.
Synthetic bounds are 256 users, 256 groups and 64 groups per user including the
primary group. Group references include qualified generations. The public record
snapshot must match before and after effective lookup, and the existing Samba,
privilege, credential lifecycle, history and target checks remain required. The
resulting observations feed the journaled permission workflow and are refreshed
at its rechecks.

The synthetic comparison pins complete local membership and the target mount/export
digest before public reads and group qualification. Ordinary populated access and
recovery require the entire membership, mappings and active bindings, including
unrelated rows, to agree before and after and across all five requested outage
checkpoints. Borrowed inventory evidence is rechecked through final admission
callbacks without recollection. Membership order is immaterial and mapping labels
are local between observations. Unrelated records are stored neither in the journal
nor across runs. Existing suspension and no-replay rules remain. This adds no native
qualification or new authority.

First-use local ACL preparation also binds complete membership, SMB mappings and
active bindings, including unrelated rows, to a detached preview. It compares them
around intent, conditional change or no-op, confirmation and publication callbacks.
Active and restore readiness require both valid passes to agree, including selective
restore. While a preparation review is pending, a mismatch with its private
inventory reports a stale reservation. Cancellation discards that inventory.
Equivalent ordering and snapshot-local labels are allowed across observations.
Drift before intent refuses the change. Drift afterward is uncertain and is not replayed.
Unrelated rows are not retained durably or exposed in public diagnostics. Restart
cannot recover approval or the volatile inventory. These synthetic checks add no new
authority or native qualification.

The initial grant observation remains bound to complete local membership, SMB
mappings and active bindings through populated access checks in startup, live and
direct reconciliation, and read-only catalog audit. Borrowed observations are
rechecked through final admission, including for unpopulated grants and interrupted
preparation findings. Equivalent ordering and snapshot-local labels remain allowed.
Inconsistent evidence is refused while holds, no replay and all-or-none catalog
disclosure remain in effect. Unrelated rows stay private and transient. These synthetic
checks grant no new authority or native qualification.

The supplied active credential lifecycle is also rechecked across callbacks. Local
preparation, established access and recovery admission, and rotation and removal
preview and intent require the reviewed credential, eligibility and service epoch
to remain consistent until deliberate withdrawal begins. A clean later observation
cannot conceal drift in an earlier borrowed observation. Drift before intent refuses
the change. Drift after intent leaves the outcome uncertain without replay. Deliberate lifecycle
transitions remain valid. Preview state remains detached and the journal format is
unchanged. These comparisons do not establish native behavior.

This integration uses supplied sources. It does not collect native records,
handle secrets, provide a management interface or write ACLs. Trusted native
acquisition, production authority and storage, and client access and denial
remain pending under #150. The inventory changes no journal format and establishes
no native enumeration or qualification.

The private [established access verification](../../../internal/sharing/access.go)
connects a completed permission operation to a later observation, including after
restart. It checks the current supplied journal head and the exact named selection,
then rebuilds the established grant. An empty filesystem can receive a grant-only
recheck. For a populated filesystem, the supplied run combines the existing
inheritance and login separation comparisons with a successful control-file read
and explicit filesystem denials for a restricted sibling in the same file-user
session. A fresh grant after the run must still match. Partial, stale, mixed or
drifting evidence is refused.

Populated access requires an independent complete tree digest and scoped inventory.
The check cross-references the six samples, control and restricted sibling, root
ownership and separation of temporary IDs, including outage objects. Borrowed tree
evidence is rechecked across callbacks. The requirement applies to startup and live
recovery, catalog audits, successor access and all five optional outage checkpoints.
The preserved inventory must match the independently reviewed restricted sibling
name at access and credential rotation, even when its tree digest is recomputed.
Existing suspension and audit semantics remain, and empty-grant checks are unchanged.

These checks consume supplied synthetic observations. They do not acquire authority,
read the host, write permissions or operate a service. Trusted acquisition,
production authority and storage, native ACL behavior and real client access and
denial remain pending under #150.

Populated access verification also requires corroborated synthetic SMB3 session
evidence for file-user exchange and authenticated nonmember denial on each client.
Independent nonsecret controls pin server and network identity, client OS build,
client and mount version and option fingerprints, and the exact SMB3 dialect for
each client. Complete client and server observations must match grant scope,
principal, credential label, client and session. Require distinct clean credential
contexts, fresh authentication, signing and encryption. Missing, duplicate, stale,
substituted or downgraded evidence is refused.

The same corroboration covers all eight contention trials and optional management
and helper outage continuity. Holder, peer, required reconnects, baseline held
logins and fresh logins bind client and server observations to pinned profiles and
the exact grant, run, principal and session. Fresh authentication, signing,
encryption and separate clean credential contexts remain required. Session IDs and
context IDs must each be unique across exchange, nonmember, contention and outage
evidence. Reject reuse even when the outage controls and observations agree.
Reject missing or surplus reconnect and baseline evidence.

Every authorized file-user SMB session also requires supplied effective server
identity matching the reviewed local grant. Evidence binds account name, UID, SID,
generation, primary GID and the exact canonical ascending effective GIDs, including
the primary once and at most 64 groups. It also binds membership and credential
revisions, run, service epoch, client, session and credential context. Evidence must
be complete, fresh, non-guest and non-administrator, without substitution. This
covers both exchange sessions, lock holders and peers, reconnects, and held and fresh
sessions at each optional outage step. Extra evidence for unused slots is refused.
Separate outsider login and denial checks, independent directory lookup and existing
diagnostics remain required.

The authenticated nonmember B is pinned against validated local membership and
active SMB bindings, including account, primary GID, sorted complete effective GIDs
excluding the dedicated group, and membership and credential generations. Both
client logins and each denied operation must match this effective non-guest,
non-administrator identity through active access, rotation, removal and terminal
recovery. Evidence binds run, epoch, client, session and context. Unauthenticated
attempts must not carry an identity. These supplied observations establish no native
acquisition.

A separate supplied role inventory reviews B's UID, SID and every effective GID
at their pinned generations. It excludes direct and inherited host administration,
management, privileged helper and Samba administration authority under the same
service epoch and privilege and membership revisions. Compare decisions before and after
directory lookup. Check both sides of access and cutover, the rotation and removal
baselines, all three removal stages and terminal recovery. Native qualification
remains pending.

The synthetic nonmember identifier quarantine pins B's group names through the
assignment digest, history revision and reference presence for each identifier and
source. A separate inventory checks exact current UID, SID and GID assignments and
rejects retired or reused identifiers and stale file, ACL or restorable references.
Within one observation, shared GIDs must agree on exact object tokens for each source.
Borrowed identifier rows for both accounts are checked around lookup, independent of
order. The checks cover access, rotation and removal baselines, final removal and
terminal recovery. Recheck both inventories after final removal and recovery
callbacks. Object tokens stay in memory and the journal format is unchanged.

Check both accounts against the same supplied public passwd and group records.
Compare independent user, effective group and Samba lookups before and after
access and rotation cutover, and when establishing rotation and removal baselines.
Both local users must remain enabled and file-only with the nologin shell.
At each of the three removal stages and during terminal recovery, require both
Samba lookup directions to show A disabled and B active. Bind the directory
observation to the run and stage. Check the group digest, exact GIDs, generations,
service epoch and source and membership revisions. Native acquisition remains
unqualified. The journal format is unchanged.

Before sampling populated access, recovery compares the first nonmember directory
observation with independent controls. A private digest binds the source revision
to every supplied account name, UID, primary GID and shell, and every group name,
GID and supplementary member list. The comparison includes unrelated entries
and preserves duplicate counts. Ordering and comments may differ between separate
observations. Paired reads around each lookup still require byte equality.

Local preparation and withdrawal previews retain only the digest and revision
for this comparison. Readiness, access, all five outage checkpoints, rotation
and all three removal samples must agree with their respective baselines. A
fresh recovery run establishes its own baseline. Preparation and empty grants
require no additional denial controls. The digest is transient and cannot
establish trusted acquisition or detect drift across restarts.

Paired client and server SMB refusal evidence is also required on both clients for
anonymous, wrong file-label and management identity presentations during populated
verification, the retired identity at rotation cutover, and the wrong label at each
optional outage step. Each refusal binds the grant and run, pinned client, server and
network, presentation and a unique clean context. It must show fresh explicit
authentication refusal without principal or session. Missing, duplicate, stale,
substituted, cached, guest or transport outcomes and context reuse across positive,
refusal, lock, cutover or outage checks in the exercise are refused. The removal
comparison is reused. Independent login separation, denial matrices, removal and
diagnostics remain required.

Each administrator presentation set also requires eight paired SMB operation
denials, covering connect, list, read and write on each client. These supplement
the existing 24 denials during populated access, all five optional outage steps,
successor access at cutover, all three removal stages and terminal recovery.
Rotation cutover additionally requires eight separate denials for retired A. Bind
refusal contexts, file and root, scope and checkpoint. Require zero disclosure and
writes and unchanged namespace, content and ACL. These supplied synthetic checks
add no public interface, secrets, real effects or qualification.

The checks apply through established verification, rotation controls and successor
proof, audit, startup and reconciliation. Existing access, refusal and failed-login
diagnostics remain required. These supplied observations handle no credentials,
perform no actual probes and add no native qualification, public API, journal format
or #151 behavior.

The private [access denial comparison](../../../internal/sharing/denials.go)
adds 24 explicit supplied attempts to populated access verification. Two synthetic
client contexts each exercise a valid outsider, anonymous access and a wrong
file-user credential label against connect, root listing, and known control-file
read and write. The valid outsider must log in with distinct sessions and receive
authorization denial. Anonymous and wrong-credential attempts require authentication
refusal without a login or session. Bind attempts to the run, grant, original positive
control session and object generations. Supplied namespace, control content and
ACL fingerprints must match before and after, with no disclosure or changes.
The checks cover established and rotated grants, startup and suspension. They
handle no secrets, perform no real effects, change no journal format and do not
qualify clients.

The 24 login and access denials and 64 authorized-user isolation attempts require
fresh paired client and server observations. Each pair binds the exact operation,
run, grant, subject, object, route, reason, counts and unchanged state to the reviewed
client profile, server, network and existing clean login context. Authenticated
outsider denial remains distinct from anonymous, wrong-label or retired authentication
refusal and file-user ACL denial. Missing, mixed, stale, cached, contradictory or
substituted observations are refused. Coverage may be unordered, and independent
login, preservation and diagnostic checks remain required.

Populated verification and rotation require both sets of observations. Each
removal checkpoint and terminal recovery require the 24 denials with the retired
label replacing the wrong label. Startup, suspension and catalog audit use the
checks for the current phase. The comparison performs
no actual probes, credential handling or effects, and adds no public API, format
change, #151 behavior or native execution. Complete inventory, trusted freshness and
process fencing remain external.

The private [authorized exchange comparison](../../../internal/sharing/exchange.go)
requires supplied ordered exchanges in both directions across two synthetic client
contexts with distinct file-user sessions. Each direction uses one disposable file
in the control parent. The sequence covers create and write, peer reopen and append,
rename, origin readback, truncate, peer verification and deletion. It checks exact
deterministic lengths and digests on client and server, names, grant, run, parent
and object generations, owner and inherited permissions. The comparison covers
established and rotated grants, startup and suspension. It handles no secrets,
performs no actual probes, writes or other real effects, changes no journal format
and does not qualify clients.

The private [nested-directory comparison](../../../internal/sharing/nested.go)
checks supplied observations in which each authorized client creates two directory
levels beneath the verified share. It binds distinct object IDs, parent generations,
owner, effective and inherited permissions, client, session and grant. The peer
renames the inner directory and the creator looks it up. The comparison requires
exact names containing spaces and non-ASCII characters, a safe destination and
absence of the prior name. A complete file exchange in the renamed child uses the
existing byte and precision checks. Empty directories are then removed bottom-up
and their absence verified. Ordinary exchange, isolation and contention checks
remain required. Rotation, live reconciliation, startup, holds and approval
invalidation retain these checks. This synthetic comparison performs no actual file
operations or client/service changes and adds no public API, journal change,
clearance or #151 behavior.

Synthetic SMB name checks require sibling uniqueness using `strings.EqualFold`
along control, restricted and named removal or containment file paths, including
their ancestors. Each component must pass the same single-name checks as the
known file, excluding stream and path separators.
Both exchange create and rename names under the control parent and
both outer directory names at the root must be free against the entire pinned
inventory for access, outage and rotation. Names elsewhere remain unchanged. This
comparison establishes no real normalization or Samba behavior, native qualification
or new authority.

The other file-user client supplies a fresh uncached observation after every
ordinary and nested file exchange and directory setup and cleanup operation in both
directions. The comparison covers 32 file and 12 directory steps. It binds the reviewed
peer profile, server, network, identity, session and context, exact operation, run,
grant, parent and object generations, owner and inheritance. It compares names,
old-name absence, length, digest, visible modification time at peer precision and
deletion, alongside independent actor and server checks. An absence observation
identifies the object before deletion. Missing, stale, cached, mixed, substituted
or contradictory observations are refused.

These synthetic checks cover populated access, rotation, startup, suspension,
pending approval invalidation and catalog audit with existing exchange diagnostics.
They perform no real probes, secret handling or service effects and add no public API,
format change, #151 behavior or native execution. Complete inventory, trusted
acquisition and process fencing remain external.

The private [contention comparison](../../../internal/sharing/contention.go)
adds eight independent trials to populated access verification. Both authorized
client roles exercise exclusive overlapping byte ranges and deny-write opens,
with normal release and a disconnected holder. Each trial has unique supplied
sessions bound to the same verified file-user login and run, and a disconnected
holder requires a fresh authenticated reconnect. Trials use distinct inherited
fixture files. Each trial uses independently supplied request IDs and requires
either an explicit conflict followed by a distinct retry, or a bounded queued
request still pending at release and acquired afterward with the same ID. Both
paths require no committed conflicting writes, bounded elapsed time, observed
release, successful reacquisition, and exact server
and client digests on fresh reads. The synthetic holder locks bytes [1, 5)
and the peer requests [3, 7), or the holder denies writing the whole file.
After release the peer replaces four bytes, changing `abcdefgh` to `abcWXYZh`,
then closes the file. The eight observations use strictly increasing positive
elapsed milliseconds through the supplied deadline, capped at 60 seconds per
trial. This fixture limit sets no production timeout.

Every step of all eight trials also requires fresh client observations and complete
server lock state. Evidence binds the reviewed profile, server, network, session,
context, run, file, mode, step and elapsed time. It checks the exact owner, range
or whole-file deny-write open, waiting peer and request through conflict, release or
disconnect, acquisition, write, close and both uncached reads. Bounded queued
acquisition remains distinct from immediate refusal with a distinct retry. Missing,
stale, mixed or contradictory evidence, early acquisition, lost waits and lingering
locks fail. Existing metadata, byte counts, deadline, session and reconnect checks
remain required. Complete inventory, trusted acquisition and process fencing remain
external.

The comparison integrates with established access, rotation, startup and live
rechecks, authorized-exchange suspension and approval invalidation. This synthetic
comparison requires trusted acquisition and freshness. It adds no
native or client qualification, configuration, lock management, public API,
journal change or #151 behavior.

The private [visibility comparison](../../../internal/sharing/visibility.go)
checks server size and modification time and client reads at independently measured
precision for each client, from one nanosecond to one second. Client timestamps
are truncated to the applicable quantum. The comparison covers bidirectional
creation, read, append, rename, truncate and deletion as well as contention. It
requires stable timestamps without writes and distinguishable advances for both
clients on spaced fixture writes. These supplied synthetic observations do not
establish native or #151 behavior and change no journal format.

The private [grantee isolation comparison](../../../internal/sharing/isolation.go)
requires 64 supplied refusal attempts across both verified file-user sessions.
Each session must show denial of ACL edits, ownership transfer and delegation to
an outsider on all six tree objects and the restricted sibling, execution on all
four files, root removal, and read and write through a sibling link, snapshot and
alternate stream. Attempts bind client, session, run and object generations to
independent synthetic controls. They must disclose no data and make no changes.
Namespace, ACL and ownership, content, sibling sentinel and unrelated export
fingerprints remain unchanged. The comparison covers established and rotated
grants, startup and suspension. It handles no secrets, performs no actual probes,
writes or other real effects, changes no journal format and does not qualify clients.

The private [permanent withdrawal workflow](../../../internal/sharing/withdrawal.go)
connects a completed named grant to removal. A fresh, specific authorization,
the exact original handle and a six-object baseline are required. It conditionally
records removal intent before accepting supplied observations in order for
isolation, closure, credential retirement and denial through restart. Removal
requires a fresh denial at a newer root ACL generation and unchanged descendants.
Ambiguity requires reconciliation.

Version 1 journal records remain unchanged. Version 2 adds only the `removing`
and `removed` states, retaining the original completed review, removal operation,
actor, authorization revision and expiry, run, and terminal ACL generation and
service incarnation. It stores no handles. Both states block replay and regrant,
including after reopening. Retain the records for compatible recovery when
withdrawing this source change.

This workflow compares supplied synthetic observations and performs no service
effects, credential rotation or native/client execution. Production persistence,
trusted authorization and acquisition, actual revocation and real client denial
remain pending under #150.

The private [removal access comparison](../../../internal/sharing/removal_access.go)
binds two clients, retired and outsider identities, independent outsider sessions
and an unrelated service to the reviewed removal. It requires three fresh supplied
denial matrices after retirement, after restart and after ACL removal. Each matrix
has 24 connect, list, known-file read and write denials across the retired user,
anonymous access and outsider on both clients. It distinguishes authentication
refusal from rejection of an authenticated outsider and requires zero disclosure
and writes, unchanged preservation evidence and unrelated service continuity.
Missing, replayed or mixed results fail. Existing old-session and handle coverage
remains required. Authority and head are rechecked, and failure remains uncertain.
The comparison covers approval, rotation followed by removal, restart and history.
Historical records remain history and do not prove these later checks.

Removal also corroborates synthetic SMB3 login outcomes on both clients after
credential retirement, restart and ACL removal, and during fresh terminal recovery.
Nonsecret client, server and network profiles and distinct clean presentation
contexts are pinned before intent. Authenticated outsider sessions require matching
signed and encrypted SMB3 evidence. Retired, anonymous and administrator presentations
require paired client and server refusals without a principal or session.
Evidence binds exact stage scope, login, session and context. Missing, duplicate,
stale, substituted, cached or downgraded evidence and context reuse across the
three checkpoints and recovery are refused. Freshness across process loss remains
external. Existing denial matrices, old-handle checks, preservation, uncertain
post-intent outcomes and terminal exposure warnings remain required.

These synthetic observations contain no secrets, perform no real probes or service
effects and add no public API, journal change or #151 behavior.

The private [removal identity comparison](../../../internal/sharing/removal_identities.go)
pins complete local membership and SMB mapping baselines from the first grant
check at removal. Recovery uses independently supplied original controls. At final
removal and after final callbacks, including after rotation and at restart or live
reconciliation, it requires order-independent identical users, groups and edges,
including unrelated entries. A fresh identifier quarantine comparison must match
reviewed history and direct and inherited privileges must remain excluded. The
selected mapping must be disabled with no active credential, while unrelated
mappings and active bindings remain unchanged. Labels are local to each snapshot.
Uncertainty blocks completion or warns of possible exposure. This synthetic
comparison performs no replay, recovery writes or native probes, and adds no
journal format change, public API, regrant or #151 behavior.

The private [credential rotation workflow](../../../internal/sharing/rotation.go)
connects an established named grant to a newer SMB credential for the same
account. It requires fresh, specific authority and the original handle bound to
the populated grant and run. It conditionally records rotation intent before
accepting ordered withdrawal of the old credential and denial through restart.
The successor requires newer credential metadata, a fresh full grant including
both Samba name and SID checks, and an unchanged ACL.

Version 3 retains the original prepared review and latest rotation metadata.
Its `rotating` state blocks replay and regrant. Its `rotated` state requires
current checks under the new operation and permits a further rotation or permanent
removal. Earlier journal formats remain unchanged. Revert the source change to
withdraw it, retaining records for compatible recovery. These synthetic checks
handle no secrets and perform no real service or ACL effects. Trusted acquisition,
production persistence and real native/client qualification remain pending under
#150.

The private [rotation cutover comparison](../../../internal/sharing/cutover.go)
binds supplied access controls and the retired credential label to the reviewed
rotation. Before recording `rotated`, it requires fresh post-replacement evidence
in the successor epoch and rotation run. It compares both old login refusals,
continued closure and denial for the complete old session and handle inventory,
distinct successor sessions and the full established access matrix, including
exchange, nested directories, contention, outsider and isolation checks. It
rechecks authority, grant and journal. Failure after intent remains uncertain,
without replay or automatic regrant. Historical rotated records remain history
and do not prove these later checks were performed.

Rotation requires an independently approved complete tree digest. Preview and the
checks before and after intent compare the tree, root ownership, reviewed handle file,
known control and restricted sibling, and disjoint temporary IDs. Every retired handle
is corroborated before replacement. At cutover the successor tree is compared with the
six samples and old handles, and borrowed evidence is rechecked across callbacks. Drift
before intent refuses the change. Failure after intent remains uncertain and held,
without replay.

For rotation and permanent removal, borrowed baseline tree rows are checked against
the approved digest throughout preview callbacks. Confirmation checks the separate
pre-intent and post-intent trees through final publication. A clean later copy cannot
replace an earlier tree that drifted. Equivalent row ordering is accepted. Preview
slices are not retained between preview and confirmation.

Before reporting credential rotation or permanent removal complete, recheck all five
withdrawal stages, the final borrowed tree, session and handle observations, identity
evidence and live lifecycle after the terminal journal publication callback. If the
write was acknowledged but this evidence drifted, retain the historical `rotated` or
`removed` record, return uncertain and hold for reconciliation without replay.
These checks add no journal format or native behavior.

This synthetic comparison handles no secrets, performs no actual service effects
and adds no public API, journal change, clearance or #151 behavior.

The private [operator review](../../../internal/sharing/operator.go) gives the
identity portion of preparation, credential rotation and permanent removal a
common review and confirmation flow. A request names the selection, operation
and action. The owner supplies the remaining details. The review presents a
bounded before-and-after summary and identifies session disruption, while binding
the supplied live administrative session and action authority. One pending
confirmation belongs to its owner. Cancellation, supersession, concurrent
submissions, restart and replay are handled without accepting an old confirmation.

The first-use preview still reserves its journal operation. It performs no
permission effect before confirmation. The existing workflows recheck live
authority and preserve uncertain outcomes for reconciliation. This private
synthetic flow handles no secrets and provides no public interface, M1 write
authority, #151 configuration, service effects or durable storage. Native and
client qualification remain pending under #150.

The private [shared reservation owner](../../../internal/sharing/reservations.go)
atomically reserves the installation, service, filesystem GUID, user and group
names, UID, GID and SID before opening the supplied directory. User and group
names are case-folded within their respective namespaces. The reservation requires
the exact commissioned intent and service binding. All cooperating operators
share a single table with a synthetic limit of 256 simultaneous claims.
Disjoint operators can proceed independently. Failed admission releases only
the provisional claim. The trusted owner must restore existing holds before
admitting new work after a process restart.

The owner holds the reservation for the operator lifetime through cancellation,
preparation, rotation, removal and reconciliation. Explicit release retires the
operator and refuses pending reviews, uncertain, suspended or unresolved work,
or a stale head. This in-process contract changes no journal format and supplies
no native fencing, M2 integration or restart authority.

Reviewed primary and supplementary groups are cross-checked against other active
claims' dedicated-group GIDs and case-folded names in both directions, regardless
of generation. Claims are restored from journals at startup and later open and
checked before reserving preparation. Replacement retains both old and new claims
through publication and ambiguity. Ordinary sharing of non-dedicated groups remains
possible. Readiness reports a peer dedicated-group conflict without identifying the
peer. The existing explicit operator release boundary remains in effect. This
in-process check requires an externally complete inventory and fencing. It adds no
format, public API, native effect, durable registry or #151 behavior.

Ordinary primary or supplementary group sharing across active installations
requires the exact same name, GID and generation. Case aliases, renames and reuse
are refused during startup and reopening, concurrent preparation, replacement and
lost acknowledgement. Readiness also compares otherwise eligible prospective rows
with held groups and one another. Its shared-group conflict finding does not identify
the peer and preserves earlier failures. Dedicated-group isolation and the explicit
release boundary remain in effect.

ACL target isolation reserves the mount ID and canonical root path atomically with
reviewed groups. Across distinct filesystems it refuses a reused mount ID regardless
of generation and equal, ancestor or descendant paths. Sibling paths and repeated
filesystem-local root numbers are allowed. The reservation applies through startup,
reopening, concurrent preparation, replacement publication, lost replies,
cancellation and release. Readiness compares eligible prospective rows with held
targets and one another, reporting an `acl-target-conflict` without peer details
and preserving earlier failures. External alias resolution, complete mount and
export inventory, and process fencing remain required. This synthetic check adds no
live or native behavior, public API, journal format or #151 behavior.

The private [startup admission](../../../internal/sharing/startup.go) begins with
a closed owner and makes one attempt to restore the catalog. A complete,
independently pinned, revisioned catalog supplies up to 256 scopes and heads,
including an explicit empty catalog. Separate installation sources must match
the catalog exactly. Startup reserves every scope before reading and validates
every journal before reconciliation. Admission requires fresh heads and catalog
confirmation, including any updated suspension pins.

Failure admits no partial set and preserves any suspensions already published.
Success supplies per-installation reports, retains unresolved and suspended holds
and never replays an operation. The contract changes no journal format. Actual
catalog completeness and restart fencing remain trusted inputs, and production,
native and client behavior remain unqualified.

The private [live owner recheck](../../../internal/sharing/live.go) lets a running
owner reconcile its complete active set without restart against a supplied complete
pinned catalog of up to 256 entries. It excludes opens and takes nonblocking locks
on all operators before callbacks. It checks scope, head, session and recovery
policy before the pass and again before releasing reports. It reuses single-operator
reconciliation and retains protective holds and invalidations even if a later
check fails. A pass returns all reports or none. A failed pass is blocked and warns
of possible exposure.

External fencing, freshness and trusted acquisition remain required. This synthetic
contract adds no service effects, clearance, public API, format, scheduler or #151
behavior.

The private [restart reconciliation](../../../internal/sharing/recovery.go) uses
a supplied live administrative session and a separate recovery decision bound
to the installation and operation. It reports historical status separately
from fresh identity and ACL observations. An initial or reserved record
provides no reusable approval after restart. Interrupted preparation can be
inspected as prior, desired or unknown without attributing an effect or replaying
it. Completed preparation and established or rotated grants receive fresh checks.
Pending withdrawal or rotation produces a possible exposure warning. A completed
removal retains a separate blocked historical disposition.

The optional private [interrupted-change inspection](../../../internal/sharing/interrupted.go)
uses supplied evidence for a `rotating` or `removing` operation at startup or live
reconciliation. It can distinguish the prior active binding at the original epoch,
a disabled mapping with the existing ACL, an approved successor after restart for
rotation, or a withdrawn root ACL with a disabled mapping after restart for removal.
It requires the exact journal key, recovery authority and a run above intent and the
last live run. Freshness after reopening remains external.

The inspection compares independently supplied pre-change membership and SMB
mappings with complete current membership and unrelated bindings. It checks
quarantine, privileges, paired public records around effective forward and reverse
lookups including disabled SMB metadata, service epoch and effective ACL. Missing or
mixed evidence is unknown. Every finding is observational and remains blocked with
possible exposure. It attributes no effect and performs no login probes, replay,
completion, clearance, journal changes or native effects. It adds no public API or
#151 behavior. Native checks remain held and E2E remains last.

Interrupted rotation and removal recovery and containment also require independent
nonmember controls, active mapping and membership, directory resolution against the
same public records as the grantee, exclusion from privileged roles and corroborated
identifier history. Reference evidence for both accounts remains stable across
callbacks. Findings remain blocked with possible exposure and authorize no replay.
These supplied checks are synthetic and do not qualify native behavior.

Original identity controls and fresh evidence remain consistent through interrupted
rotation and removal recovery, explicit interrupted and suspended containment, and
terminal removal including catalog audit. Borrowed membership, mappings and active
bindings are verified before samples and through final admission. Membership may
reorder and mapping labels may differ between observations, but changed mapping rows
or labels within one borrowed snapshot fail. Blocked history, exposure warnings, no
replay and all-or-none catalog disclosure remain. Rows are neither durable nor public.

The private [removal recovery comparison](../../../internal/sharing/removal_recovery.go)
checks supplied fresh evidence at restart and live reconciliation. It requires an
independently supplied original request and isolated activity, separate authority,
exact head, operation and selection, and a run greater than both the removal run
and the last live check. Freshness across reopening remains an external obligation.
New outsider sessions must differ from the original and old activity sessions.
The comparison requires denial for all old sessions and handles, a disabled
credential, effective root ACL denial, preserved tree, two-client denials and
unrelated service continuity. Missing or invalid proof reports zero `removalRun`
and possible exposure, separately from the historical disposition. It performs no
replay, writes or native probes and adds no public API,
regrant or #151 behavior. Native checks remain held and end-to-end testing remains
deferred to final integration.

Terminal removal recovery also compares fresh ACL and all six permission
observations bound to the recovery run against independent original controls. It
uses the removal comparison to require the root grant withdrawn and descendants
unchanged. Borrowed evidence is checked before and after recovery callbacks,
including catalog checks. This applies to direct, restart, live and catalog access
audit. The blocked historical disposition remains, failure warns of possible exposure,
and no operation is replayed. These observations are synthetic and do not establish
native or client qualification.

For a populated grant, reconciliation and startup also use the established access
verification with separate supplied fresh run controls and bounded evidence for
the exact installation, grant and head under live recovery authority. The run
checks inheritance, login separation, a control read and stricter-file denial,
including after rotation. It rechecks the grant and head and reports the verified
run. Empty-tree checks remain available. An unverifiable populated grant is
suspended without automatic clearance. Runs increase strictly within a live
operator. Independent freshness after reopening remains a trusted input.
Routine reconciliation of a suspended record permits only the existing grant
comparison. It reports no verified access run and does not collect login or file
observations again.

The separate read-only [containment inspection](../../../internal/sharing/containment.go)
accepts supplied evidence for a suspended grant under recovery authority. It binds
the exact head, operation, selection and installation to a run newer than the saved
failure and last live run. Freshness across restart remains external. It checks a
complete isolated session and handle baseline, closed dispositions, reconnect and
uncached read/write denials. Across both clients and IPv4 and IPv6, it requires
explicit isolation refusals for grantee, outsider and anonymous connect, list and
known-file read/write, with zero entries or bytes. Namespace, file and ACL remain
unchanged and an unrelated service remains healthy. A separate `containmentRun`
is reported only on success. Diagnosis, blocked status and possible exposure remain
even then. This synthetic inspection performs no actual containment, network or
native effect, grants no clearance and adds no journal change, public API or #151
behavior. Native checks remain held and end-to-end testing remains deferred to
final integration.

Explicit containment inspection of a suspended grant also requires independently
pinned original memberships, SMB mappings and nonmember controls. It compares fresh
two-account identity, shared directory records, roles, history, established root ACL
and effective root and inherited ACL decisions, including after rotation. Reference
evidence for both accounts remains stable across callbacks. This synthetic check adds
no routine reconciliation, interrupted-change handling or clearance.

The private [interrupted containment inspection](../../../internal/sharing/interrupted_containment.go)
extends the explicit inspection to `rotating` and `removing` intents. It requires
the same fresh interrupted identity and ACL comparison, authority, head and run,
plus independently supplied original isolated activity and tree digest controls.
It checks complete old session and handle closure, reconnect, read and write
denials, and isolation refusals across two clients and IPv4 and IPv6 for connect,
list, read and write. Subjects are the original grantee, outsider and anonymous,
with the proposed credential also included for rotation. This yields 64 attempts
for rotation and 48 for removal. Evidence binds the current scope, observed epoch
and ACL, tree ownership, content and child ACLs, known file, every handle and the
unrelated service.

Only a full match reports a separate `containmentRun`. Ordinary reconciliation
does not collect containment evidence. Findings remain blocked with possible
exposure and attribute no effect. The synthetic inspection performs no recovery
writes, replay, clearance or native/network action and adds no format change,
public API or #151 behavior. Native checks remain held and E2E remains last.

Interrupted rotation and removal reconciliation and explicit containment of
suspended or interrupted grants require the populated dataset and bounded mount
and other-export checks. Suspended-grant inspection also requires an independent
tree digest and preservation comparison. It checks the complete tree, root
ownership, known-file name and ACL, and each held file's generation and content.
Borrowed results are checked before and after callbacks, including catalog callbacks.
Blocked status and possible exposure remain. If only containment fails, the
independent interrupted observation is preserved. These supplied synthetic checks
establish no real effects, interfaces or qualification.

Interrupted rotation and removal recovery and explicit containment of interrupted
and suspended grants require independently supplied original permissions and fresh
six-object evidence tied to a complete preserved tree. Only observed withdrawal may
clear the root grant. Descendants remain unchanged in every state, and independent
tree controls must agree. Borrowed evidence is rechecked across callbacks. Blocked
history and possible exposure remain, with the independent interrupted finding
preserved if only containment fails. No operation is replayed.

Containment inspection requires paired fresh client and isolation-boundary refusal
observations for connect, list, read and write across both clients and IPv4 and IPv6.
The subjects are grantee, outsider and anonymous, with the proposed credential added
only for interrupted rotation. Before sample collection, validate pinned client
profiles, server and network and nonzero distinct context IDs per attempt. Bind each
observation to current scope, presentation, operation, object and clean context, with
measured zero transfers and unchanged state. Missing, mixed, stale, cached,
substituted, unreachable and contradictory outcomes are refused. Coverage may be
unordered. Independent denial, old activity, service and tree checks, replay
protection, blocked status and exposure warnings remain required.

This synthetic comparison covers suspended and interrupted holds, released catalog
inspection and access audit. It performs no actual probes, credential handling or
effects, and adds no public API, format change, #151 behavior or native execution.
Complete inventory, trusted freshness and process fencing remain external.

History-commissioned operators verify their retained prefix before and after direct
reconciliation and explicit containment inspection. Reconciliation accepts only an
exact suspension append. A separate private catalog containment inspection preflights
active and released installations without reopening. It requires complete pinned
history admission, exact released sources and independent live history and recovery
permits under one administrator session, with two history passes. It inspects only
suspended grants and interrupted rotation or removal holds, returning all eligible
reports or none. Possible exposure remains even when evidence matches. Consumed runs
are retained for active and released installations on success and late failure, so
later reopening under the same owner rejects replay. Verified history prefixes
advance only on success. Freshness across process loss requires external fencing.
The inspection performs no routine reconciliation, approval, clearance, probes,
journal writes or permission changes. Independent active and read-only paths remain
available. This synthetic inspection adds no format, public API, native or #151 behavior.

The private in-process catalog access audit reports every active and released
installation. It uses existing completed-grant and populated-access checks, including
optional continuity, post-removal denial and preservation, and suspended or interrupted
containment. Initial, reserved and preparation-intent phases receive journal-only
status. An unverified grant produces a warning without publishing suspension. The audit
preserves holds, pending reviews and release status.

The audit requires complete pins, exact released sources, compatible stored claims,
independent history and recovery permits under one live administrator, two history
passes and final evidence validation. Consumed runs remain consumed on late failure.
Drift withholds all reports and history advances. It performs no routine reconciliation,
approval, clearance, probes, journal writes or permission changes. Standalone paths
remain available. This synthetic audit adds no native behavior, public API, format
change or #151 behavior.

The private [continuity comparison](../../../internal/sharing/continuity.go) can
be independently requested through supplied controls during populated-grant
recovery. It checks five ordered observations: healthy baseline, management down,
management restarted, helper down and helper restarted. For both clients it requires
uncached control reads through existing sessions and open handles, fresh authenticated
connections and reads, wrong-secret login denial, and unchanged scope, permissions,
file and unrelated service. Ordinary access checks remain required and alone make
no outage claim. With full fresh run authority and head checks, startup and live
reconciliation include rotated grants. A separate `continuityRun` is reported only
on success. Missing requested, unsolicited or contradictory evidence triggers the
existing sample-collection hold without replay.

At each of the five checkpoints, both clients also require fresh authenticated B
with effective identity and SMB refusals for anonymous, wrong-label and administrator
presentations. Each checkpoint requires 24 paired connect, list, read and write
denials across B, anonymous and wrong-label presentations, without disclosure or
changes. Evidence binds the fresh per-client file session, context, elapsed time and
component states. These supplied observations perform no actual outage and do not
change ordinary access checks.

Each checkpoint also compares supplied identity evidence for A and B. Complete
membership, local SMB mappings and active bindings must remain stable across steps,
while enumeration may reorder and observation-local labels may change. Public
records, effective user, group and Samba lookups, sole dedicated membership,
identifier histories and direct and inherited privilege exclusions must match the
reviewed identities at each step. Evidence binds scope, elapsed time and component
state. Transient drift holds startup or audit, including for rotated grants. These
synthetic observations establish no real effects, interfaces or qualification.

Each checkpoint requires 108 supplied ACL decisions for the root and prospective
inheritance, and the same unordered six objects and restricted sibling as the ordinary
comparison. It also requires 64 paired isolation attempts for held sessions and 64
for fresh sessions across both clients, totaling 640 attempts across five steps.
These cover the same direct forbidden operations and sibling-link, snapshot and
alternate-stream routes as the ordinary comparison. Evidence binds scope, elapsed
time, component state and client sessions and contexts. The checks are synthetic and
establish no real effects, interfaces or qualification.

Each checkpoint also compares supplied bidirectional ordinary file exchanges and
nested lifecycles on held and fresh session pairs. The five steps cover 440 operation
steps, with two directions of eight file and fourteen nested steps for each session
pair, and 80 distinct disposable object IDs separate from the ordinary exercise.
Evidence binds run, component states, elapsed time, sessions, peer contexts,
inherited rights, contents, timestamps and cleanup. These synthetic observations
establish no real effects, interfaces or qualification.

Each optional management and helper outage also has eight supplied lock trials,
for 16 trials and 128 paired steps. They cover both directions, byte-range and
deny-write opens, and release or disconnect. The holder acquires before the stop,
the peer conflicts or waits while stopped, and release or disconnect follows restart.
The peer then acquires, writes and closes, and both clients read. Trial times are
relative to the pre-stop checkpoint and stay within the reviewed deadline. Management
trials finish before helper stop. Evidence binds checkpoint states, distinct sessions,
contexts, files and request IDs, reconnect and effective identities. These synthetic
observations establish no real effects, interfaces or qualification.

Both file-user sessions require fresh paired client and server evidence for an
uncached control read followed by distinct filesystem read, write and truncate
denials on the restricted sibling. Evidence binds grant and run, object, generation,
reviewed sibling name, ACL, reviewed profiles, session, login context, measured transfers and unchanged
content. The original stricter comparison and unordered denial coverage remain
independent. Each of the five optional outage steps repeats the full sequence for
held and fresh sessions, binding component state, elapsed time and the held control
handle. Stale, mixed, missing, cached, substituted or contradictory outcomes fail.
The checks cover populated access, rotation, startup, live suspension and catalog
audit with existing diagnostics. Complete inventory, trusted acquisition and process
fencing remain external.

This synthetic comparison performs no actual outage, service action or probe, and
adds no public API, format change or #151 behavior. Native checks remain held and
end-to-end testing remains deferred to final integration.

If a completed grant has drifted or cannot be verified, reconciliation revokes any
pending review and conditionally records a version 5 `suspended` hold preserving
the original review and any rotation. The hold has no automatic clearance, even
after restart. An unacknowledged hold requires an independent head check and
local intervention. Versions 1–4 remain readable in their canonical bytes without
migration. A legacy suspended record has no available failure reason. Retain newer
holds on rollback with a compatible reader and do not downgrade them.
These supplied synthetic observations establish no actual containment, #151
behavior, production persistence, authorization, native or client qualification.
They perform no real login or probe and expose no public interface.

Private [suspension diagnostics](../../../internal/sharing/suspension.go) record
the first failed check using a closed code for grant, access controls, access
preconditions, sample collection, inheritance and grant recheck, login separation,
restricted file, denials, exchange, isolation or final head. An attempted run is
recorded only after accepting fresh controls. Reconciliation, startup and authorized
history distinguish this historical failed check from the live finding and a
verified access run. Diagnostics perform no extra probes and expose no raw messages,
secrets or public interface. They perform no real effects and do not clear a hold.

The private [permission history](../../../internal/sharing/history.go) provides
an authorized read-only view from the initial record through the current pinned
head under a live reserved operator. A separate history policy and independently
pinned ordered record digests establish the expected sequence and exact count.
The synthetic bounds are 256 records, 192 KiB per record and 8 MiB total.
The view checks canonical transitions and commissioned scope, then projects actors,
reviewed identities, generations and phase. It distinguishes pending or suspended
effects from historical completion. Incomplete, stale or unauthorized reads fail
without partial disclosure.

The projection exposes no raw paths or secrets and performs no service effects.
It adds no public API or journal format. Actual retention, custody, freshness and
fencing remain trusted inputs.

The private [history admission](../../../internal/sharing/history_admission.go)
supports an owner commissioned to verify retained history at startup, later opens
and live catalog reconciliation. A separate history authority permits the existing
bounded canonical sequence checks. Each open operator retains its ordered prefix
count and digest. Before reconciliation can publish, the owner validates every
installation. It rechecks histories during the pass, allowing only an exact
suspension append, and checks head, recovery and history policy, session and catalog.
Failure admits no partial set or reports and preserves already published holds.
It performs no repair or replay. Ordinary head-only owners remain unchanged.

The history-commissioned owner revalidates history at release and retains the
installation's exact scope, prefix count and digest, and consumed operation and
access-run numbers across release and later opens. Failed opens cannot erase these
values. Reopening accepts verified extensions and refuses rollback, rewrite, scope
substitution and reused numbers. Held and released installations share a limit of
256, with no eviction. The owner retains no history rows or approvals for reopening.
This in-process continuity provides no guarantee after process loss.

Completeness, freshness across reopening, fencing and custody remain external.
This synthetic contract adds no format change, native effect, public API or #151
behavior. Native checks remain held and E2E remains last.

The private [catalog history view](../../../internal/sharing/catalog_history.go)
provides a detached, all-or-none permission history for every active and released
installation under a history-commissioned owner. Released installations use only
supplied released sources. The view requires exact scopes, catalog and heads, a
shared live administrator session and independent history permits. It excludes
concurrent changes and verifies the inputs again after the catalog callback.
Successful reads retain verified prefixes, including released extensions, without
reactivating an installation. Failure advances no partial checkpoints and discloses
no partial result. Successful reads preserve pending reviews. The view performs no
reconciliation or journal mutation and establishes no native, process-loss or #151
behavior.

The private catalog restoration conflict assessment examines active and released
installations under a history-commissioned owner. It requires exact pins and
released sources, one live administrator session, independent history and recovery
permits, two history passes and atomic prefix retention. It compares all commissioned
scopes, dedicated groups, reviewed shared assignments and ACL targets under the
admission rules. Every installation receives only bounded conflict categories, with
no peer identity or path. Pending reviews, release state and history inspection
remain available even for conflicting catalogs.

The assessment covers mixed and all-released sets, exclusions, drift and rollback.
It performs no reactivation, reconciliation or evidence probes, establishes no
live or native behavior, and adds no public API, format change or #151 behavior.
It does not guarantee a successful restart.

The private [catalog readiness assessment](../../../internal/sharing/readiness.go)
is a read-only identity and ACL assessment of the complete active catalog for a
history-commissioned owner before reserving operations. It uses one administrator
session and separate history and recovery permits, comparing two rebuilt observations
across the catalog callback. It distinguishes needs preparation, already matching
profile, verified current binding, unverified, held and removed, comparing reserved
and completed expectations. Matching results contain detached generations and
before and desired group rights, with no paths, secrets or approval. Drift discloses
no partial result. Successful assessment preserves pending reviews.

An unverified readiness result contains only phase, state and a bounded first-failed
check. Checks cover selection and local assignment, membership, SMB mapping,
identifier history, public data and roster, effective ACL, preparation policy,
grant inputs, privilege, lookup snapshot, changed evidence and mismatched reserved
or completed expectations. The code identifies the comparison that failed and does
not establish its root cause. Different failed checks across the two observations
withhold the whole result. Held and removed outcomes remain distinct. Diagnostics
perform no additional collection and grant no action authority.

The assessment provides no action authority, publication, service effects, access
proof, probes, public API or #151 behavior. Native checks remain held and E2E remains
last.

The private full-catalog readiness view extends that assessment to active and
released installations under a history-commissioned owner. It requires exact pins
and released sources, one live administrator session, independent history and
recovery permits, and two history and binding passes. Conflicting stored catalogs
are refused before identity collection, while the conflict-only assessment remains
available. Prospective grants are compared against every commissioned and restored
claim and one another. Bounded diagnostics, held and removed states, pending reviews
and release status are preserved. Drift withholds all rows and prefix advances.

Mixed, all-active and all-released sets are supported by the synthetic comparison.
It performs no reactivation, reconciliation or access probes, adds no native behavior,
public API, format change or #151 behavior, and does not guarantee restart success.

The private restoration preflight combines active and released installations under
one administrator session, independent history and recovery permits, two history
passes and atomic retention. Detached rows report release status, journal phase,
recorded possible exposure and suspension detail, stored conflicts, remaining
synthetic history capacity, preparation and established-change capacity shortfalls
independent of eligibility, and bounded identity and ACL readiness state and failure.
Any stored conflict skips identity collection and marks readiness unassessed across
the catalog. Otherwise the preflight compares two observations and preserves held and
removed states. Rows omit paths, account details, approvals and handles. It grants no
action authority or restart guarantee. Standalone views remain available. This synthetic
comparison performs no reactivation, reconciliation or access probes and adds no
native behavior, public API, format change or #151 behavior.

Private catalog reopening admits all released installations atomically in process
under a history-commissioned owner. It requires at least one release, exact active
and released pins and released sources, one live administrator session, independent
history and recovery permits, two history passes, release continuity and admission
against active and restored claims. It returns only newly opened operators and
preserves active reviews, consumed operation and run numbers, resource reservations
and holds. Approval is never restored. Stale authority, collision, rollback or busy
operators prevent partial admission and prefix advances.

Reopening performs no automatic reconciliation, evidence probes, permission
actions or service effects. Independent read-only views and single opens remain
available. This synthetic contract adds no native behavior, public API, format change
or #151 behavior.

Private catalog release retires an explicit nonempty selection of exact active
operators atomically in process under a history-commissioned owner. It verifies
complete active and released pins, exact released sources, a shared live administrator
session, independent recovery and history permits, and two history passes. Stale,
duplicate, pending, ambiguous, unresolved, suspended or busy selections are refused.
Successful release retains scope, history continuity and consumed operation and run
numbers, while preserving unselected reviews and existing releases. Failure causes no
partial retirement or prefix advance.

Release performs no service effects, permission changes, journal writes or automatic
reconciliation. Standalone views and single release remain available. This synthetic
contract adds no native behavior, public API, format change or #151 behavior.

Private selective restoration snapshots a unique nonempty selection of released
installation IDs. It validates the complete catalog under one live administrator
session, independent history and recovery permits, two history and identity/ACL
passes, and combined resource reservations. Stored conflicts anywhere, selected
prospective conflicts, held, removed or unverified selections, active or unknown
IDs, ambiguous active claims and drift are refused. Selections with `bindingVerified`,
`needsPreparation` or `profileMatches` are eligible.

Success returns only newly opened operators and detached readiness for the whole
catalog. It preserves active reviews, remaining releases with verified extensions,
and consumed numbers, without replaying approval. Failure causes no partial opens or
prefix advances. Independent recovery reopening remains unchanged. This synthetic
contract adds no native or #151 behavior, public API, format change, probes, effects
or journal writes.

The private [action history guard](../../../internal/sharing/action_history.go)
requires history-commissioned owners to verify the retained prefix before review
and confirmation of preparation, rotation and removal. It checks that enough record
count remains for the sequence and binds a separate history policy and session
through preview and confirmation. Each acknowledged reservation, intent and
completion must verify as exactly one append before proceeding. An unverified intent
permits no effect. An unverified completion is uncertain. Broken continuity blocks
the operator pending independent recovery. Existing reads measure verified canonical
bytes against the cumulative 8 MiB and 256-record bounds. Before preparation review
the guard requires room for three maximum-size 192 KiB records. Rotation, removal
and confirmation require two. Insufficient capacity refuses without publication
effects or a broken-history hold. Independent protective recovery publications
remain available.

External byte capacity, custody, freshness and fencing remain required. This
synthetic guard changes no head-only behavior or journal format, provides no public
API, automatic replay, native or process-loss guarantee, and adds no #151 behavior.

The detached private catalog capacity view covers active and released installations
using history-only permits, pins, two passes and atomic prefix retention. It reports
remaining records, bytes and conservative whole-record capacity. It grants no action
authority and makes no free-disk claim. The synthetic view adds no native behavior,
public API, journal format or #151 behavior.

The private [roster comparison](../../../internal/sharing/roster.go) compares
scoped normalized observations. It cross-checks the grantee's primary and
supplementary group list against independently collected primary account records
and group rosters in both directions. Group references must be qualified and
exact, including generation. Aliases, duplicates, stale references and hidden
extra members of the dedicated group fail closed. Drift fails even when summary
revisions are unchanged. Ordering is immaterial. The synthetic comparison bounds
the grantee to 64 total groups including the primary group and names to 256 bytes.
Native limits still require measurement. The credential and ACL checks above
remain required.

The reverse search must include every primary record matching the grantee or
the dedicated group and every group naming the grantee. Include the primary
and dedicated groups even without supplementary entries. Preserve all members
of the dedicated group. For other groups, retain only entries referring to
the grantee. Restricting this search to groups listed by the user could hide
extra membership. Review copies the validated group references so later
changes to the input cannot alter the baseline.

The private [public-record comparison](../../../internal/sharing/public_records.go)
uses explicitly complete, supplied synthetic FreeBSD 15.1
[passwd(5)](https://man.freebsd.org/cgi/man.cgi?manpath=FreeBSD+15.1-RELEASE&query=passwd&sektion=5)
and [group(5)](https://man.freebsd.org/cgi/man.cgi?manpath=FreeBSD+15.1-RELEASE&query=group&sektion=5)
text. Each file is limited to 1 MiB, each line to 4096 bytes excluding LF,
and a final LF is required. It accepts a strict ASCII name subset, canonical
decimal IDs and only `*` password placeholders. The selected account must use
`/usr/sbin/nologin`. The selected name and UID and each reviewed group name
and GID must be unique. Case variants of those names fail closed. Empty
lines and full-line comments beginning with `#` are ignored. At review and rechecks it cross-checks primary,
supplementary and sole dedicated-group membership against an independent grant.
This comparison performs no host access, collection or runtime qualification and
uses neither `master.passwd` nor secrets. Trusted acquisition and freshness, NSS,
Samba, history and real client access and denial remain required.

The private in-memory [lookup comparison](../../../internal/sharing/resolution.go)
requires independent effective lookups to agree with the public records and
reviewed roster at grant review and rechecks, including inheritance, removal and
replacement. User lookups by name and UID must agree exactly on local name, UID,
primary GID, nologin shell, enabled file-only eligibility and account generation.
Group lookups by name and GID must each match the reviewed name, GID and
assignment generation. The complete effective group set must match, including
the primary group and at most 64 groups. An order-independent SHA-256 digest
binds the primary GID and the complete GID-sorted set of group names, GIDs and
assignment generations to ACL, withdrawal and removal evidence. Stale evidence
fails even when the membership revision is unchanged.
Local Samba lookups by name and canonical SID must agree in both directions,
including UID, service, instance, operation, enabled status, the same
account generation and the current active SMB-only credential generation. A
refreshed service epoch cannot make an old credential acceptable. The lookup
provider must report ambiguous or nonlocal results as failures. Missing, failed, extra,
duplicate, stale or inconsistent observations fail closed. Existing credential
and history checks remain required. This contract supplies no production lookup
provider and establishes no trusted acquisition or freshness, credential separation
in practice, native behavior or real client access and denial.

The private [Samba mapping inventory](../../../internal/sharing/mappings.go)
compares complete supplied local account mappings and enabled states with a
separate complete set of active credential metadata. Each set has a synthetic
limit of 256 rows. Credential labels are unique nonsecret synthetic values.
Mappings require unique case-folded names, UIDs and local SIDs, and exact
membership name, UID and generation. Every enabled mapping has one active
SMB-only credential and a disabled mapping has none. The selected lifecycle,
membership revision and service epoch must match. The same ordered snapshot is
rechecked around callbacks. Labels distinguish credentials within a snapshot and
do not establish continuity across observations.

This comparison applies through preparation, established access, rotation,
recovery and withdrawal. It implements no actual credential or policy, query or
enforcement, changes no journal format and establishes no native qualification.

The private [mapping retirement comparison](../../../internal/sharing/mapping_retirement.go)
checks complete supplied SMB mappings and active credential metadata for local
rotation and permanent removal. It compares confirmation and the post-intent
recheck, isolation, drain, retirement, denial, restart and final removal or fresh
successor. The original mapping remains enabled through drain, then remains disabled
without an active credential from retirement through restart and final removal.
After rotation only the approved successor is active. Unrelated mappings and
credential metadata remain unchanged. Rows may reorder, and nonsecret labels are
unique within each snapshot without implying continuity between snapshots.

Evidence binds stage, scope, membership revision and service epoch. Failure after
intent remains uncertain and cannot authorize premature replacement. This synthetic
comparison handles no secrets, performs no real queries or effects, changes no
journal format and establishes no native qualification.

The private synthetic [privilege comparison](../../../internal/sharing/privilege.go)
requires a separate complete, nonzero revisioned projection before and after
identity lookup. It covers the reviewed UID, Samba SID and every primary and
supplementary GID, each bound to its assignment generation. For every key it
requires explicit absence of host administration, management, privileged helper
and Samba administration authority. Drift and omitted, duplicate, unknown or
stale decisions fail closed even when summary flags appear safe. Bind the revision
to grant rechecks, ACL and denial samples, and check the live credential after
callbacks. This synthetic comparison acquires no trusted roles and provides no
enforcement, credentials, host or runtime behavior. Native and real client access
and denial remain open under #150.

The local [role resolution](../../../internal/sharing/roles.go) replaces supplied
effective privilege summaries with complete direct decisions for up to 66 reviewed
principals, covering the UID, SID and all GIDs. It also accepts up to 256 versioned
roles and 4096 total assignments, including nested inheritance. Every principal
and role must explicitly state presence or absence of all four privileges. The
comparison unions direct and inherited grants and refuses administration through
any path, cycles, duplicate or stale edges, unknown masks and missing coverage.
Valid unrelated roles do not grant access. Membership revision, service epoch and
privilege revision are checked before and after lookups and through preparation,
rotation, withdrawal and recovery. This synthetic comparison implements no actual
role policy, queries, enforcement or credentials, changes no journal format and
establishes no native qualification.

The complete grantee role graph is bound across local grant lookup, preparation and
readiness, rotation and removal grant rechecks, populated access, recovery and catalog
audit. Borrowed principal decisions, role definitions and inheritance links are
rechecked through admission. Graphs at the same revision must agree even when their
effective exclusions agree. Rows may reorder and authorized epoch transitions are
allowed with separate epoch validation. Holds, refusal, no replay and private transient
evidence remain. Separately supplied grantee identity evidence is also compared:
all five outage checkpoints must agree with one another and the local grant, and
all withdrawal checkpoints and final removal must match reviewed assignments.
Borrowed rows are rechecked through cutover, final publication, interrupted recovery,
containment and terminal recovery, including catalog admission. A fresh held or terminal
run binds its first independently validated graph only within that run. The denial
projection remains independent.

The independent nonmember denial account is also bound to a consistent complete role
graph across local lookup, populated access and outage evidence, rotation and removal
previews, withdrawal and cutover, removal denial stages and held or terminal recovery.
Borrowed principal decisions, role definitions and inheritance links are checked through
final admission and publication. Row order may vary and epoch validation remains
separate. Holds, uncertainty, no replay and private transient evidence remain. This adds
no nonmember requirement for preparation or empty grants and establishes no native
qualification.

At one privilege revision, the independently supplied grantee and denial-account
graphs must agree on shared GID decisions, common role definitions and outgoing
inheritance for shared subjects. This comparison applies across populated access,
outage, rotation, removal and held or terminal recovery. Compare subjects by GID or role
ID before checking generation so a changed generation cannot hide a shared subject.
Account-specific nodes may inherit common roles independently. Row order does
not matter. Both graphs still require individual validation. The comparison adds
no durable state or denial controls for preparation or empty grants.

The portable synthetic [credential separation comparison](../../../internal/sharing/separation.go)
is separate from grant eligibility. It compares four unordered supplied server-side
login results for the reviewed file user and an independent management administrator.
The file user must log in to SMB and the administrator to management, with the
correct principals and distinct synthetic session labels. Management credentials
must fail SMB authentication and file credentials must fail management
authentication. Neither refusal may produce a session or principal. Bind every result to one run, the current
file identity and credential generation, service epoch, privilege revision, and the
independent management instance and credential generation. Actor and credential
labels must be distinct. Bind the four results to the same reviewed sample scope
used for ACL evidence. Reject missing, duplicate, mixed-run or stale results.
Guest access, transport errors and reused sessions fail the comparison.
Recheck the full grant once and reject observations changed during callbacks, while
accepting equivalent reordering. This comparison uses no secrets,
implements no authentication and performs no host, client or service operation.
Real separation, trusted acquisition and freshness remain pending under #150.

Additional paired synthetic management client and server results require fresh clean
contexts, a successful management administrator session and explicit management
refusals for A and B, including the retired A credential at rotation cutover. Both
file clients must also show reciprocal SMB refusals for the administrator. Evidence
binds scope, management instance and generation, account metadata, contexts, session
and stage. It covers populated access, cutover, all three removal stages and terminal
recovery. Populated access still requires the original four-row comparison.
Require distinct actors and credential labels and separate management and SMB
instances before rotation or removal approval. No real logins are performed.

The private [snapshot reader](../../../internal/sharing/snapshot.go) takes supplied
memory-backed `ReaderAt` pairs at grant review and rechecks. Each source requires
an explicit complete revision and exact size of at most 1 MiB. Reads require the
declared length and EOF. Paired observations before and after effective
resolution must agree byte for byte. The source revision is bound across review and rechecks.
After the final provider callback, the live service epoch and credential are checked
again, so withdrawal during lookup invalidates the decision. This does not read
host files or establish path authority, production acquisition or freshness. It
cannot detect change-and-restore between observations or guarantee a provider is
not stale. Native and real client access and denial remain open.

The private [retirement comparison](../../../internal/sharing/retirement.go) is part
of grant review and the inheritance recheck. It requires one normalized row
for the UID, Samba SID and each reviewed GID, including supplementary groups,
in separate namespaces. The history must be complete with a nonzero revision.
Each row must match the current generation and a first assignment. Retired or reused
identifiers fail even when no references remain. For files, ACLs and restorable
copies, each row must explicitly state either no references or references only
to the current generation. Unknown, mixed or stale references, missing, extra
or duplicate rows, and changes to any reference state or revision fail
closed. A change from no references to current references needs a fresh
review. Row order is immaterial. The existing 64-group bound yields at most
66 rows. After all grant provider callbacks, revalidate the borrowed roster and
history rows against the reviewed baseline. Reject membership, retirement and
reference drift even when revisions are unchanged, while accepting equivalent
row reordering. Bind the reviewed history revision and normalized file, ACL and
restorable reference states through ACL samples, withdrawal and permanent removal.
These supplied synthetic observations cannot detect change-and-restore or
replacement of the caller's slice headers. This comparison performs no live
lookup, maintains no durable registry, and grants no release or reuse authority.

The local [identifier quarantine inventory](../../../internal/sharing/quarantine.go)
replaces supplied retirement summaries with a scoped, complete inventory of exact
assignments for the UID, Samba SID and all GIDs, including names and generations.
It accepts at most 66 assignments. Separate complete file, ACL and restorable
reference sets share one nonzero revision and contain at most 4096 rows each.
Each source requires a unique nonzero object token per key and the exact generation.
Retired, repeated, stale, missing, extra, mixed or ambiguous evidence is refused.
Grant review rebuilds the inventory around provider callbacks during preparation,
rotation, withdrawal and recovery. The journal retains reference presence per
source and key. Object tokens remain local to the inspection. This synthetic contract performs no live reads or ID release,
establishes no durable registry or native qualification, and changes no public API
or journal format.
Trusted acquisition, freshness and real native and client qualification remain pending.

For the grantee and independent denial account, borrowed assignments and file, ACL
and restorable references remain stable within each observation through first-use
preparation, populated grant and access checks, five outage and withdrawal checkpoints,
cutover, terminal removal, final publication and catalog admission. Initial populated
denial history is checked against independent controls. Rows may reorder and tokens
may differ between observations. Shared-group checks, holds, uncertainty and no replay
remain. Tokens stay private and transient. Preparation and empty grants gain no new
denial-account requirement. These checks establish no native qualification.

The private in-memory [credential lifecycle](../../../internal/sharing/credential.go)
binds an account, credential generation, service identity, instance and operation.
The portable SMB-T09 withdrawal comparison also binds the supplied pre-withdrawal
writable handle and original session, a distinct pending reconnect session, service
epoch, file identity, generation and baseline content digest. The supplied scope
binds the identity, dataset, root, run and ACL revision. Evidence from another
fixture or filesystem fails even if its file ID and bytes match. Withdrawal
immediately blocks eligibility. Ordered evidence must establish
that new access is blocked,
sessions and handles are closed, the credential is retired, and old handles,
reconnects and new logins are denied both before and after a distinct service
restart. At each point, explicit server denial of uncached read, write, reconnect
and new login must report zero returned and committed bytes and an unchanged
baseline digest. Permanent removal requires the same denial and digest evidence
for the reviewed file and an exact match to the original handle scope. Missing,
mixed, replayed or out-of-order evidence is rejected. Ambiguous
transitions remain blocked for reconciliation. Completed retirement grants no
access. Only a newer credential for the same account can proceed to fresh grant
review. Old credential-bound review and inheritance checks fail. A separate ACL
comparison is required for permanent removal. One owner serializes the
synthetic transitions. Each observation confirms all prior steps. Operation
numbers increase on withdrawal and service instance numbers increase on restart.
The owner must supply the current state. A stale copy cannot establish freshness.

This synthetic lifecycle does not establish trusted first assignment or persistence,
perform #151 withdrawal or denial, retire ACLs, or use real credentials. Native
and client access and denial remain required for #150.

The local [withdrawal activity comparison](../../../internal/sharing/activity.go)
requires complete supplied activity for the old credential at isolation, drain,
retirement, denial and restart. Permanent removal also checks activity after ACL
withdrawal. The synthetic inventory includes up to 256 sessions, including the
original and pending reconnect, and 1024 handles, including the original writable
handle. It requires unique synthetic IDs, exact coverage in any order, session
links, file generation and unchanged content. From drain onward each session and
handle must be explicitly closed. From denial onward every session requires
reconnect denial and every handle requires zero-byte uncached read and write
denial. Evidence binds scope, operation, service incarnation and stage. Failure
leaves the outcome uncertain pending reconciliation.

Rotation and permanent removal require complete filesystem preservation, six
permission samples and effective ACL evidence at isolation, drain, retirement,
denial and restart. Each stage binds its scope to the approved tree and verifies
old handles. Borrowed tree, activity and mapping evidence is rechecked across
callbacks before replacement and completion. Only final removal may withdraw root
rights. Uncertainty remains held without replay.

The pending operator review holds a private copy of membership, mappings and
active bindings. Confirmation must match that copy before writing intent. No
borrowed rows or provider callbacks are needed from the preview. The journal
format stays unchanged.

At each of those five stages, rotation and permanent removal also require complete
synthetic membership, identifier history checks and privilege exclusions for the
grantee and nonmember. Evidence binds scope and stage. Unrelated users, groups and
edges remain unchanged through rotation successor cutover. Borrowed grant inventories
and stage evidence are rechecked around authority, replacement and completion.
Equivalent ordering is allowed, and identifier tokens remain scoped to each
observation. Failure before intent refuses the change. Failure afterward is uncertain
and does not authorize replay. These checks grant no new authority and establish no
real credentials or native behavior.

From denial onward, every old session reconnect refusal and every old handle's
uncached read and write refusals require paired fresh client and server evidence.
The evidence binds stage, current sample scope, old credential generation and the
exact isolation record. It must show no issued session or principal, no transferred
bytes and unchanged content. Early, missing, mixed, stale, substituted and transport
outcomes are refused. These checks apply through rotation successor activation,
permanent removal and terminal recovery, and ordinary and interrupted containment.
The independent inventory, closure, denial and recovery checks and their existing
bounds remain required. Complete inventory, trusted freshness and process fencing
remain external.

These supplied observations perform no service effects or acquisition, contain no
credentials, change no journal format and establish no native qualification.

The private [inheritance comparison](../../../internal/sharing/inheritance.go)
rechecks the grant with fresh membership and compares normalized effective rights
for a synthetic root, two nested directories and one file under each directory
(six records). It binds the expected run, root, pool and filesystem, ACL
generation, account, group, credential, membership and reviewed public identity
revisions. The reviewed root ACL also binds the supplied mount identity and
generation, held root ID and generation, and path and path generation. The
path is lexical, canonical and absolute, non-root, valid UTF-8 without controls,
and at most 4096 bytes in this synthetic contract. Missing bindings, a same-ID
root replacement, mismatched parent generations or drift at grant, inheritance,
stricter-file or removal rechecks fail. The comparison takes bounded value copies
of the six supplied ACL samples before grant callbacks and rejects changed samples
afterward, including a substituted valid object. Equivalent sample and denial
reordering is accepted. These observations cannot detect change-and-restore or
replacement of the caller’s slice headers.
Object kinds, unique IDs, nonzero object generations and parent links must match.
A generation tracks object identity independently of content changes. UID 0
owns the root directory and the user owns the children. Children must inherit
dedicated-group rights and have exactly the expected effective user rights.
The grantee, dedicated group, guest and outsider each have separate allow and deny masks
matching normalized filesystem rights. Applicable operations include directory or
file rights, ACL edits, ownership transfer and delegation, plus root removal on
the root or execution on files. The normalized `renameChild` decision covers
renaming a child within its directory independently of create and remove. It is
required on the root and inherited directories, with explicit grantee and group allowances
and denials for both guest and outsider. It does not apply to files. The
comparison maps no native ACL bit and performs no rename. Guest and outsider
access, delegation and file execution must be denied. Omitted, conflicting or
extra decisions fail.
Dedicated-group access does not imply that the group owns the objects.

The portable synthetic [target eligibility comparison](../../../internal/sharing/target.go)
uses a separate enrollment with a nonzero revision and complete supplied
first-use and current observations. Both observations must match the enrolled
pool and filesystem GUIDs and revision, and the reviewed ACL location including
its generations. Require a dedicated,
writable ZFS data child, an inaccessible underlying mountpoint and an empty
first-use observation. Initial preparation must remain empty. Established use may
contain data only with the same reviewed identity. A change of use stage requires
a fresh grant. Bind the enrollment revision and use stage through grant rechecks,
ACL, withdrawal and removal evidence. The six-object fixture requires an
established, populated tree. A writable handle requires established use.

These are synthetic inputs. The comparison does not read a host, enroll a real
target, check mounts or paths, write data, or execute clients or services.
Trusted acquisition, authority for prior use, and real native and client access
and denial qualification remain pending under #150.

The portable synthetic [overlap comparison](../../../internal/sharing/overlap.go)
uses a separate complete, revisioned inventory of supplied mounts and other
effective exports across protocols, bounded to 256 rows each. Exactly one
selected mount must match the ACL target's path, mount ID and generation, pool
and filesystem. Missing, ambiguous, substituted, nested or alternate mounts
fail. Other exports on the same filesystem or at equal, ancestor or descendant
paths fail. Each supplied export must resolve to the deepest component-boundary
mount, with matching pool and filesystem. Missing or contradictory backing fails.
The supplier excludes only the exact owned export. Unordered rows and unrelated
siblings are allowed. An order-independent SHA-256 inventory digest and revision
bind lookup callbacks, grant rechecks, ACL and withdrawal evidence. Drift fails
even without a revision bump. The reviewed grant retains no unrelated inventory
rows. The supplier must resolve aliases and advance the revision on changes.
This comparison does not guarantee freshness.
Trusted collection, alias resolution, mount safety and real native and client
access and denial remain open under #150.

The supplied populated dataset and complete mount and other-export inventories
are checked against the enrolled target, reviewed inventory revision and
order-independent digest during ordinary and successor access, all five optional
outage checkpoints, all five withdrawal stages for rotation and removal, final
removal and terminal recovery. Each inventory has at most 256 rows with an explicit
count and zero unused slots. Evidence binds scope, stage and any optional checkpoint.
Transient remounts, overlapping exports, stale or alternate backing and surplus
rows are refused. These synthetic observations establish no real effects, interfaces
or qualification.

The private in-memory synthetic [stricter-file comparison](../../../internal/sharing/stricter.go)
requires that valid six-object inheritance fixture and a distinct restricted sibling
file. Supplied observations bind the review, objects and ACL fingerprints to the
successful SMB file-user session from the four login observations. The normal read
and all three restricted-file denials must use that same authenticated, share-allowed
grantee and session, never the management session. Each attempt must match
the generation of the file it addresses. The restricted sibling has an independently
reviewed valid name that differs from the control name under `strings.EqualFold`.
Every restricted-file denial must match that name exactly. A normal sibling read must
succeed first with the matching size and content digest. The comparison takes bounded
value copies of all four attempts before grant callbacks and rejects changes afterward,
including substituted content or a repaired denial. Read, write and truncate on the restricted
file must each be explicitly denied by the filesystem, with no data transferred.
Missing, duplicate or stale evidence, other denial causes, and changed content or
ACL fingerprints fail. This comparison does not relax ordinary inheritance or
establish trusted acquisition, freshness, native or client behavior.

The private synthetic [permanent removal comparison](../../../internal/sharing/removal.go)
is separate from credential rotation. It binds the full grant and reviewed
six-object fixture baseline, including all six object generations and the original
handle scope. It rejects an altered baseline across grant callbacks and retains the
existing withdrawal reconciliation. It requires the lifecycle denial through restart,
then fresh post-removal denial and a newer ACL revision for the same dataset and
root. The root grant and its projected inheritance must be removed, with full
root denial bound to the reviewed public identity revision. Descendant object
ACL decisions remain unchanged. Root denial includes `renameChild` after permanent
removal. Reachability through the root is a separate check.
The original handle scope must match exactly at removal. Existing object generations,
child ACLs, ownership, topology, supplied file digests and unrelated controls
must remain unchanged. Supplied fingerprints cover the namespace, existing
child ACLs, each file and unrelated identities and services. The producer
must establish completeness and freshness. No recursive rewrite occurs. Partial, mixed or
replayed observations fail closed. Removal grants no replacement or identifier
reuse authority. This comparison performs no native credential, ACL or service
action, provides no persistence and establishes no support.

The local [removal preservation inventory](../../../internal/sharing/preservation.go)
checks a complete supplied rooted synthetic tree of up to 4096 objects. It requires
unique object IDs and sibling names, regular files and directories, exact parent
generations, owner UID and GID, names, file content and descendant ACL fingerprints.
The removal request pins an order-independent digest. The inventory is compared
before removal at preview, confirmation and after intent, then after removal in a
fresh scope. It cross-checks the six samples and all withdrawn handles. Descendants
must remain unchanged while the root ACL is checked separately. Drift before intent
refuses removal. Drift after intent leaves the outcome uncertain.

This synthetic comparison performs no native traversal, acquisition or service
effect, changes no journal format and establishes no support claim.

A future trusted collector must establish freshness, unique local resolution,
complete group enumeration in both directions, ID reuse history, credential
scope and effective rights including inheritance. It must reject unrepresentable
or incomplete evidence. No collector or runtime caller exists in this slice.
These supplied observations perform no path resolution, filesystem or host
operation. Trusted acquisition and symlink and mount safety remain pending.
A match alone cannot authorize export, prove a mount or grant client access.

## Review and activation

Use typed management requests and a narrow privileged receiver. The receiver
resolves native inputs itself. Accept no caller path, configuration fragment,
shell text or service command. Bind a short-lived single-use review to the
actor's authorization, action, share name, exact identity and scope, ACL and
membership, listener policy, package, current and proposed configuration
digests, and expected session disruption. Reject collisions under Samba's
name matching, substitutions, separators and ambiguous encodings. Display
the normalized resource and permission difference before approval.

1. Serialize conflicting identity, export, mount and storage work under the
   shared operation owner. Take reservations in a fixed order across the
   service, dataset and identity. Refuse concurrent edits and stale reviews.
   Require exclusive administrative control. Locks cannot fence external root.
2. Recheck authority, generation, storage and service state immediately before
   effects. Persist intent and a protected prior configuration or proof of
   absence on system storage independent of the data pool. Use the durability
   and no-replay principles of [ADR 0007](../../adr/0007-durable-storage-jobs.md).
   This design adds no operation to the M2 allowlist.
3. Generate the complete candidate privately. Require authenticated SMB3 with
   signing and encryption on the approved network. Exclude guest, automatic
   home and printer shares, arbitrary includes and unreviewed modules. Run
   the package-matched [testparm](https://www.samba.org/samba/docs/current/man-html/testparm.1.html)
   against the staged input. Compare its effective settings with the reviewed
   intent. Reject warnings, unsupported settings, extra shares or changed inputs
   before touching the live file or daemon.
4. Publish only the owned file by same-directory replacement with file and
   directory sync. Validate the installed bytes again. Start only the explicitly
   commissioned instance or request its scoped reload. Keep access closed to
   ordinary clients during a transition that could expose unverified rights.
   Permit only the isolated verification clients until the checks pass.
5. Verify the running instance, listeners, effective share, mapping and ACL.
   Require fresh authorized and denied client observations before reporting
   verified access. An operator supplies client proof without giving Horvium
   a reusable file password. Release the transition restriction and confirm
   normal access on the approved network. Record the durable result.

Each operation has a fixed command set, bounded output, one finite deadline
including cleanup and a single owner for each child wait. Before implementation
review, bind numeric limits for request size, membership, configuration,
observations, time and retained history to measured target costs. Reject
overflow or incomplete inspection. Never evict unresolved recovery records.

## Contention, changes and recovery

Use Samba's SMB share modes and byte-range locking. A conflicting open or
overlapping exclusive lock must fail or wait within the test deadline. After
release, require a fresh read of the committed bytes. Check ordinary names,
file sizes and modification times at measured client precision. Finder tags,
resource forks, alternate streams and cross-protocol locking are outside this
profile. Preserve unrelated files, including client-created metadata.

A [Samba reload](https://www.samba.org/samba/docs/current/man-html/smb.conf.5.html)
does not update existing connections. For withdrawal or reduced rights, block
new connections first, close affected sessions and handles, and verify that
old handles, reconnects and new logins cannot use the revoked grant. Keep the
share isolated if closure cannot be proved. Never report revocation merely
because a configuration file changed. Retain data and identity bindings for
recovery. Retire credentials and ACL grants separately under #150.

| Observation | Required disposition |
| --- | --- |
| Staging fails | Discard only owned staging files. Keep the prior service, sessions, bytes and permissions unchanged. An initial grant stays absent. |
| Publication or reload fails | Contain the affected share. Restore the verified prior file or absence only if identities, storage and prior authority still match. Revalidate, reload and prove earlier access and denials before declaring rollback. |
| Revocation fails or the old grant is unsafe | Never restore revoked access. Keep the dedicated instance isolated or stopped. If containment itself fails, report possible exposure and require local intervention immediately. |
| Crash, lost acknowledgement, drift or unknown live state | Block new changes. Immediately isolate the instance if access may have widened. Report possible exposure if isolation fails. Reconcile durable intent, current identities, file digests, daemon state and actual access before any further effect. Never blindly replay. Refuse stale backups and automatic reactivation after an unresolved change. |

Record actor, reviewed identities, effect boundaries, prior and resulting
generations, bounded reasons, containment and recovery status. Exclude secrets,
file contents and raw native output. For upgrade or downgrade, require a
compatible configuration, credential store and state reader before activation.
Preserve the last verified state and never roll back data or resurrect a
retired identity to repair configuration.

## Remaining qualification before exposure

The owner accepted the dedicated-instance boundary, access profile and
recovery rules in #511. Pin the exact Samba package and tools after
[dependency review](../../engineering/dependency-policy.md#fixture-only-native-file-daemons).
Qualify credential provisioning, the privileged contract, limits, exclusive
namespace control, transition isolation and recovery on the pinned host before
exposure. No existing M1 package, M2 enrollment or design review proves those
capabilities.
