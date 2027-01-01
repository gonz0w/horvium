# Inspect local users and groups

Use an authenticated Horvium session to inspect local identity observations before
reviewing a share. The Users and Groups pages show the current inventory generation.
Open a user to inspect the UID, primary GID and group, no-login status, supplementary
groups, candidate groups, blockers and pending checks. Open a group to inspect its
GID, primary and supplementary members, candidate user and blockers. Sort by name,
numeric ID or **Candidates first**, filter results and use pagination to find an
entry. Filtering happens before pagination. In ascending candidate order, entries
with candidates appear first, then names are sorted within each group. Descending
order reverses both. When the observation is stale, candidates are withheld and
candidate sorting uses name order. Refresh and reload to inspect candidates again.

To find one identity by its full name, enter the name in **Filter by name**,
select **Exact name** and choose **Apply**. The match is case-sensitive. An empty
name shows all entries, and you can combine this search with **Candidates only**.
Clear **Exact name** and apply again to search for part of a name.

To look up a numeric ID from a first-use inspection, enter it in **Filter by
UID** on Users or **Filter by GID** on Groups, then choose **Apply**. Use an
ASCII decimal number from 0 through 4294967294, without leading zeros. A blank
field leaves the numeric ID unrestricted. The number combines with the name,
exact-name and candidate filters before counting and pagination. To inspect
every record with that ID, including blocked records, clear the name and
**Candidates only** first. The results include every matching record, including
records with duplicate IDs. The numeric filter alone does not select a record.
Clear the numeric field and choose **Apply** to remove it. If the observation
is stale or unavailable, follow the page's refresh guidance before relying on
candidate checks.

From a user detail, follow **Users with UID** or **Groups with GID** to inspect
records sharing the user's UID or primary GID. The primary GID link is available
even when the primary group name is unresolved. From a group detail, follow
**Groups with GID**. The same links appear in the dataset picker, selected
permission preview and an unchanged recheck. The preview also links the
dedicated group's GID when it differs from the primary GID.

An ID result narrowed by name or **Candidates only** also offers an ID-only
lookup. Each link keeps the displayed observation and ID and clears the name,
candidate and page settings. It lists all matching records, including blocked
records and duplicate IDs, without selecting one. No record may match. Select
an entry to inspect it, or refresh and reload if the observation is stale.

In a user detail, follow a primary or supplementary group link to inspect that
group. In a group detail, follow a primary or supplementary member link to inspect
the user. Each link opens the exact name in the same observation and clears
**Candidates only**, so you can inspect blocked records too. If a local record
has no match, the view says so. Refresh and reload if the observation is stale.

To find only entries with a candidate, select **Candidates only** and choose
**Apply** on Users or Groups. Combine this with the name filter, sort, order and
page size. The count and pages reflect the matching entries. Open an entry to
review its candidate and follow the link to the permission preview. To see all
entries matching the name filter again, clear **Candidates only** and choose
**Apply**. If identity checks are stale or unavailable, the candidate count and
results are unavailable. Request collection and load the current observation.

A candidate group has the selected user as its sole local member. A candidate is
an observation for review, not approval to share. The public local files do not
establish NSS authority, enabled or non-administrator status, Samba or SID mapping,
ACLs or an export.

## Preview permissions in the Console

You can start with a dataset in **Storage** → **Datasets** or with an account
in **Users** or **Groups**. Both paths use the same current observation and
open a read-only permission preview.

### Start with a dataset

1. In **Storage**, open **Datasets** and select the dataset to inspect.
   Follow **Choose a sharing candidate** in its detail. Before choosing an
   account, review the observed **Used**, **Available** and **Referenced**
   bytes, pool name, GUID and reported state, mount point or mount state and
   dataset blockers. Choose **Search pools** to find the pool in **Storage** →
   **Pools** using the same observation. Results can include similar names.
   Compare the GUID before selecting a pool.
   A confirmed mount also shows **Read-only mount** and **Nested mounts**.
   These findings remain visible on later pages and when no candidates match.
   A blocked dataset can still be inspected.
   An empty blocker list leaves further checks to complete and grants no access.
2. Compare the candidate users and groups, including their UIDs and GIDs.
   Each row also shows the user's **Primary group** and primary GID. Follow a
   resolved primary group name to inspect its exact record in the same
   observation. An unresolved name appears as **Unresolved**, with the primary
   GID still shown. **Membership** shows whether the candidate group is the
   user's primary or a supplementary group in the local observation. The list
   shows up to 50 pairs per page, ordered by group name. To narrow it, enter
   part of a user or candidate group name in **Filter by user or candidate
   group**. Select **Exact name** to match a full name. Both searches are
   case-sensitive. An empty name does not restrict the
   results by name. Select **Primary** or **Supplementary** under **Membership**
   to narrow the pairs by relationship, or leave **All memberships** selected.
   To use IDs from first-use inspection, enter an exact **UID**, **Primary GID**
   or **Candidate GID**. Compare **Primary GID** with `Candidate.PrimaryGID`
   in the report. The candidate GID identifies the dedicated group, which can
   differ from the user's primary GID. Use ASCII decimal from 0 through 4294967294
   without leading zeros. A blank field leaves that ID unrestricted. These IDs
   combine with the name and membership filters before counting and paging.
   Choose **Apply** to start at the first page. Choose **Clear filter** to clear
   the name, exact-name option, membership and ID filters and show all pairs
   from the first page.
   Follow a candidate user or group name to inspect that exact identity's
   memberships and local blockers in the same observation.
3. Choose **Preview permissions** for a pair. Review the dataset and pool
   identifiers, observed blockers, proposed permissions, required denials and
   independent checks described below. A blocked dataset can still be opened
   for review. Use **Choose another account** to return to the same filtered
   page, search mode, membership and ID filters and compare another candidate
   for the same dataset and observation. Page links keep these filters too.
   A direct, identity-first or rechecked preview opens the first unfiltered
   candidate page instead.

If an exact search has no matching pairs, check the spelling and case, or clear
**Exact name** and choose **Apply** to search for part of a name. You can also
clear or change the filter. A search with no candidate pairs does not establish
that the identity is missing. Choose **Search Users** or **Search Groups** to
inspect all matching identities, including blocked records. These links keep the
applied name and search mode in the same observation, start at the first page
and leave **Candidates only** clear. They do not apply the candidate membership
or ID filters. When a UID, primary GID or candidate GID is applied, follow
**Users with UID** or **Groups with GID** to inspect every matching local record
in the same observation, including blocked records. These ID-only links remain available
when no candidate pairs match and do not select a record. When the two GID
filters have the same value, one Groups link covers both. If the selected
dataset's pool record is unavailable, or the observation
is stale or unavailable, request collection,
load the current observation and select the dataset again. A candidate remains
a starting point for review. The preview does not grant access.

### Start with a user or group

1. In **Users**, open an account and follow a candidate group under **Sharing
   eligibility**. Alternatively, open a group in **Groups** and follow its
   candidate user to the permission preview. If there is no candidate, inspect
   the local blockers first. The selected user and group keep the same generation
   when you continue to the dataset picker.
2. Filter the dataset list by name, sort it or move between pages. Compare the
   observed **Used**, **Available** and **Referenced** bytes, pool name, GUID,
   health, mount path or state and blockers for each visible dataset. For a confirmed
   mount, the mount point cell also shows **Read-only mount** and **Nested
   mounts**. Use **Sort by** to order the rows by any of the three byte values.
   Choose **Search pools** on a row to search the pool name in the same
   observation. Results can include similar names and no pool is preselected.
   Compare the GUID before choosing a pool. Choose the exact dataset to open its
   permission preview. A blocked dataset can still be opened for review. If its
   pool record is unavailable, its row offers neither pool search nor dataset
   selection. Refresh the observation and retry before selecting it. To remove a filter, including when
   no datasets match, use **Clear filter**. The list returns to the first page
   and keeps the sort, order and page size.
3. Check the UID, GID, pool and dataset names and both GUIDs. A pool root or a
   pool whose health is anything other than `ONLINE` blocks the preview. An
   empty list of blockers still leaves independent checks to complete, both in the
   dataset list and in the selected preview. The selected preview also shows
   the three observed byte values. They do not establish that the dataset is
   empty or that access is possible.
4. Compare proposed permissions with required denials. The selected user would
   be able to manage files within the share. Only the administrator could
   change its ACL. Review the outstanding checks before planning any change.

Follow the user or group name in the permission preview to inspect that identity
in the same observation. The preview shows the candidate membership type and
the user's primary group and primary GID separately from the candidate group
and GID. Follow the primary group name when it is resolved to inspect its exact
record in that observation. The same context appears before dataset selection
and in an unchanged recheck preview. These local records do not establish
effective membership or client access. The preview and identity views are read-only.

When the selected user has more than one candidate group, choose **Compare
groups for this user** to open the first candidate page for that UID and the
same dataset and observation. Other candidate filters are cleared. Review the
groups and choose a pair deliberately. The link also appears after an unchanged
recheck. A changed recheck requires reselection and does not offer it. **Choose
another account** keeps its existing return behavior.

Use **Choose another dataset** to return to the same filtered page, sort, order
and page size in the same observation. A preview opened without picker context,
including a rechecked preview, returns to the default dataset list. If the
observation is stale or unavailable, refresh it and select again.

The preview never grants access. To compare a selected preview with a newer
observation, wait for the scheduled refresh or choose **Request collection**.
When the preview has mount evidence and the selection fits the form limit, the
request keeps the selected user, group, dataset and observation for the comparison.
With progressive interaction, if a newer observation is already available the
comparison appears immediately. The browser address changes to that recheck.
Otherwise, use **Recheck selection** in the collection status after collection
finishes. With a standard form, the request opens the comparison directly. If it
says **No newer observation**, wait for collection to finish and use **Recheck
selection** again. An active collection or newer observation does not trigger
another collection.

An unchanged selection shows an updated preview with the current observed byte
values. Its **Search pools** link searches the pool name in that observation
without preselecting a result. Compare the GUID because similar names can appear.
The selected preview also offers this search. Use its recheck link for the
next comparison. If the selection changed, review the **Before** and **After**
values. **Original identifiers** shows the UID, primary GID, dedicated GID,
dataset GUID and pool GUID from the original observation together, even when
only one field changed. Compare them with the current observation before
selecting again. Use **Look up user** or **Look up group** to find the original
name in the observation shown as current in the comparison. These exact searches
include identities without sharing candidates. For a changed UID, primary GID or
dedicated GID, each number in **Before** and **After** offers a link to find
matching users or groups in that same current observation. If the selected user
or dedicated group is no longer observed, the comparison keeps its former IDs
in **Before** and reports **No longer observed** for those bindings in **After**.
The old primary GID can still identify a group even when the user is missing.
Only numbers offer ID searches. An old ID may now
match different records, multiple records, blocked records or no records.
These searches do not select a record. **Search datasets** searches for the
original dataset name in that observation without selecting a dataset. Names can
be missing or reused. When the selected dataset or pool is no longer observed,
the comparison shows its former name and GUID with **No longer observed** in
**After**. It still compares the original pool when the dataset is missing and
reports a changed pool GUID or health. Mount details are compared only when both
records are present. Check the UID, GID and dataset and pool GUIDs, then select
the identity and dataset again. The comparison withholds proposed rights until
you make a new selection. The changed result also withholds the preview, pool
search and first-use inspection reference. You can also start again from
**Users**.

If a preview, dataset-first candidate picker or recheck reports an expired or
unavailable observation, request collection if needed. Follow
**Choose from the current Users observation** or **Choose from the current
Datasets observation**, then make a fresh selection. These links do not carry
the previous selection, generation or filters. The same choices appear if a
selected preview's collection request is rejected because its observation
expired or became unavailable. The rejected request starts no collection.
When mount evidence is unavailable or the selection exceeds the form limit,
use the standard collection request and choose a fresh selection afterward.
Normal previews still require one matching generation.

Recheck compares identity names and IDs, primary and supplementary groups and
membership, pool and dataset GUIDs, pool health, visible mount checks and blockers.
Usage counters do not affect the comparison. It uses only the current observation
and retained prior baseline and does not extend retention or grant authority.

The authenticated `GET /access-recheck` and `GET /api/access-recheck` accept the
original `generation`, `user`, `group` and `dataset`. The CLI uses the same inputs
with `inventory -resource access-recheck` and the existing endpoint and protected
token input.

The selected dataset and both pickers show the observed mount point, read-only
status and nested mount count when mounted. Missing, ambiguous or unavailable
mount observations do not supply those details. A dataset row with no pool
record reports the mount as unavailable. Mount blockers withhold proposed
rights and the first-use inspection reference. The preview and both pickers flag
an observed ancestor mount other than ZFS or UFS, and an exact `.zfs` path
component in the selected dataset or mount. Mounted facts and other blockers
remain visible. If these blockers change, the recheck reports the change.
Review the mount path and its ancestors on the host before selecting again.
The observation does not establish mount identity, path safety, exports,
enrollment or ACL behavior. Those checks remain independent.

In the permission preview JSON, check `Mount.State` first. Only `mounted` includes `Path`, `ReadOnly`
and `Nested`. For `missing`, check the selected filesystem on the host. For
`ambiguous`, resolve duplicate or stacked mounts. For `unavailable`, refresh
and retry. Collection requires stable samples with at most 4,096 visible mounts.
Use matching service and CLI versions.

## Inspect first use on the host

An unblocked mounted preview includes **Inspect first use on FreeBSD** with the
dataset, mount point, selected user, UID and primary GID, and dedicated group
and GID. The same reference appears in an unchanged recheck and includes
**Candidate membership**. Use these values to compare the local report, including
each ACL `Candidate` name, UID and `PrimaryGID`. The dedicated group
can differ from the user's primary group and from the directory owner group.
Review `Blockers` and `Pending` in the report. The host observation is independent
of the preview, so confirm the selection again if the facts differ or have changed.

Use the exact dataset name and mount point on the FreeBSD host. The caller needs
access to the protected configuration and the
directory, including read access to the parent directories. Use the absolute
path to the same configuration used by the service. The local command does
not contact the management API or require a token. It checks the current
mount independently of the preview generation.

```sh
horvium share-inspect -config "$CONFIG" -dataset "$DATASET" -mount "$MOUNT"
```

Set the three variables to the reviewed values before running the command. The
Console displays the example but does not execute it or receive the report.
Read `Blockers` first. A non-root owner, a visible entry or missing NFSv4 ACL
support blocks first use. Select a different empty filesystem if the directory
contains data. Do not clear an existing directory to make this check pass.

The JSON reports `Dataset`, `Mount`, `OwnerUID`, `OwnerGID`, `LocalOwner`,
`LocalGroup`, `Empty`, `NFSv4ACL`, `Blockers` and `Pending`. Empty means no entry
was visible in a one-entry check.
NFSv4 ACL capability does not establish effective rights, and child names are not
returned. Exit zero means the command wrote a complete JSON report ending in a
newline, including when blockers remain. An inspection failure returns nonzero
without a report. An output error or short write returns nonzero with the
diagnostic `output unavailable`. Discard any partial output.

`LocalOwner` and `LocalGroup` compare the numeric owner IDs with the public local
user and group records. Named user and group ACL entries also have a
`LocalIdentity` result. Compare their IDs and any matched names with the user and
group in the preview. The command samples the local directory around inspection,
independently of the preview generation. A match does not establish effective NSS
identity, Samba mapping, group membership or client access.

Each result has a `State`. `matched` includes the unique matching `Name`.
`missing` means no local record has that ID, and `ambiguous` means more than one
does. Review an entry's index in `Blockers` when a named ACL identity is missing
or ambiguous. If the local directory is unavailable or changes during inspection,
the result is `unavailable`, a blocker is reported, and numeric IDs remain
available for review. Check the local directory as described below, then retry.
Special principals such as `owner@`, `group@` and `everyone@` remain symbolic.
To inspect a numeric owner or named ACL ID in the Console, use the UID or GID
filter on Users or Groups. Clear any name and candidate filters to include all
matching local records. The Console shows its own observation, which may differ
from the independent host inspection.

Some allow entries also include a `Candidate` with a local account `Name`,
`UID` and numeric `PrimaryGID`. Compare each value with the permission preview,
even when the dedicated supplementary group is unchanged.
The candidate comes from the stable public local records and the existing
unblocked inventory checks. Named users and groups can have a candidate, as can
`group@` for the current directory's group. A group must have one eligible local
member. Entries granting only `read_named_attributes`, `read_attributes`,
`read_acl` or `synchronize` do not receive a candidate from this check.

A group-based candidate includes `Membership`, either `primary` or
`supplementary`. Compare it with **Candidate membership** in the preview only
when both observations refer to the same group. For a named group, compare the
ACL entry's `ID` and `LocalIdentity` name with the selected group and GID. For
`group@`, compare `OwnerGID` and the `LocalGroup` name with that group and GID.
A direct user candidate omits `Membership`. Strict JSON consumers must accept
the added `PrimaryGID` field and optional `Membership`.

Review the indexed blockers for resolved entries without a candidate and for
entries that identify conflicting candidate UIDs. A `group@` allow entry with
rights beyond the ancillary reads above is also flagged if it has `file_inherit`,
`directory_inherit` or `inherit_only`. The indexed warning remains if the local
directory changes or cannot be read. An `inherit_only` `group@` entry does not
include a candidate. This inspection does not evaluate inheritance or effective
access, and it does not bind the local result to the preview generation. Review
the ACL and complete the pending checks before taking further action.

When supported, `ACL` lists entries in order with one-based `Index`, `Principal`,
`Type`, `Rights` and `Flags`. Numeric named users and groups also have `ID`.
Unsupported capability omits `ACL`. Read the entries in their original order.

- Match each blocker to its `Index`. For example, an `allow` entry for
  `everyone@` containing `list_directory` calls for review even if a preceding
  `deny` entry might restrict that access.
- Review `write_acl` and `write_owner` entries for non-owner principals and
  inheritable owner entries. Check `file_inherit`, `directory_inherit` and
  `inherit_only` before drawing conclusions about the directory or its children.
  Rights use directory labels. An inherited file entry can give those bits a
  different meaning.
- Review an `allow` entry flagged for `delete` on the root for a non-owner
  principal. `inherit_only` entries do not apply to the root. `delete_child`
  concerns children and alone does not trigger this warning.
- Review an `allow` entry flagged for `execute` with `file_inherit`, including
  `owner@` and `inherit_only` entries. On a directory, `execute` also permits
  traversal. File inheritance can carry that bit to files.
- Check `Pending` separately. These findings flag individual rules. They do
  not evaluate group membership or deny order or prove client access.

The caller also needs permission to read the ACL when NFSv4 ACLs are supported.
Failed, malformed, unknown or changed ACL observations return nonzero without a
partial report. The inspection compares two reads from the held directory descriptor.
An unavailable, mismatched or unsafe target or a changed mount observation returns nonzero.
Check the mount and its ancestors, then refresh the preview. Only local ZFS or
UFS ancestor mounts are supported.
The command checks the exact unique unblocked mount before and after and does not
follow symlinks in its descriptor walk. It does not prove GUID or enrollment and
does not change files or grant access. Native and browser qualification remain pending.

## Inspect the same selection from the CLI

Use your management endpoint and a protected token file. Start with the users
result. Copy its `Generation` into the remaining commands. Replace `USER` with
the exact account name, `GROUP` with one of its `Candidates` and `DATASET` with
the full dataset name, including the pool. Quote names containing spaces.

```sh
horvium inventory -endpoint http://127.0.0.1:8088 -resource users < /protected/operator/token
horvium inventory -endpoint http://127.0.0.1:8088 -resource groups -generation GENERATION < /protected/operator/token
horvium inventory -endpoint http://127.0.0.1:8088 -resource datasets -generation GENERATION < /protected/operator/token
horvium inventory -endpoint http://127.0.0.1:8088 -resource access-preview -generation GENERATION -user USER -group GROUP -dataset DATASET < /protected/operator/token
# After collection, use the original generation to compare the two observations.
horvium inventory -endpoint http://127.0.0.1:8088 -resource access-recheck -generation GENERATION -user USER -group GROUP -dataset DATASET < /protected/operator/token
```

If `Changes` is empty and `CurrentGeneration` differs from the original,
`Preview` describes the current selection. Use `CurrentGeneration` on the next
recheck. If `Changes` contains differences, `Preview` is absent or null.

The authenticated API accepts `GET /api/access-preview` with all four parameters
`generation`, `user`, `group` and `dataset`. If the generation expires, start
again with the current users result.

Use the existing `-sort`,
`-filter`, `-offset` and `-limit` options to navigate lists. See the
[development inventory guide](M1-development.md) for token and refresh handling.
Sort users by `name`, `uid` or `candidates` and groups by `name`, `gid` or
`candidates`. For example, add `-sort candidates` to either inventory command to
list candidates first. The name filter is case-sensitive. Follow the link between
Users and Groups to keep the same observation.

The group list API and CLI include an optional `CandidateUser` when an unblocked
group has exactly one unblocked local member and that user's candidate groups
include the group. The member may be primary or supplementary. Stale observations
withhold the field. Strict JSON consumers must accept the added optional field. A
candidate is a starting point for review and does not grant permissions.

## If the directory is unavailable

When data is stale, candidates are withheld. Refresh and reload the inventory
before relying on it. An unavailable observation is reported separately from an
empty result. If the directory remains unavailable, check that both public files
are stable, root-owned, world-readable regular files without additional hard links
or group or other write access. Each must fit within 1 MiB and 4,096 records.
All public record lines must use printable ASCII, including display names.
Unsupported records, duplicate names and excessive membership expansion can
prevent collection. Native and browser qualification remain pending.
