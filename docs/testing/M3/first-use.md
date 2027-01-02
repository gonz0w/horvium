# FreeBSD first-use inspection qualification

Use this procedure to compare a permission preview with an independent local
first-use report on a disposable FreeBSD fixture. The result records observed
inspection behavior for [#150](https://github.com/gonz0w/horvium/issues/150)
and part of SMB-T02. It does not establish that a share is ready or that a
client can access or is denied access to files. Native execution requires its
own authorization. This document does not authorize provisioning or execution.

## Prepare an authorized fixture

Follow the [M3 Test Design fixture matrix](../../milestones/M3/TDD.md#fixture-and-client-matrix)
and [native qualification policy](../local-qualification.md). Use the pinned
FreeBSD 15.1/amd64 target, a disposable pool, a dedicated empty child dataset
and a separate sibling with a sentinel. Keep the unrelated service and export
as continuity controls. Use an eligible synthetic file-only account A and a dedicated group.
Keep credentials out of the evidence. Confirm the sentinel and continuity controls before and
after each case. Record the expected values outside the target filesystem.
Do not use operator disks, datasets or backup history as fixtures.

Record the authorized source commit and binary identities, OS build, fixture
identity and topology, pool and dataset GUIDs, mount, and test operator. Obtain
independent observations of the local user, UID, primary GID, group name and
GID, sole-member relationship, mount identity, root ownership and ordered ACL.
Use the authorized lab's tools and record their versions. The Console and host
inspection sample independently, so record when each observation was made.

Use matching service and CLI builds. The caller must be able to read the
protected service configuration, parent directories, target directory and ACL.
With separate Console authorization, select the current user, dedicated group
and mounted dataset. If that step is unavailable, record the comparison as
unverified. Never infer a preview from the local report.
Record the observation generation, selection, blockers and **Inspect first use
on FreeBSD** reference. The reference is available only for an unblocked mounted
preview and a same-observation or unchanged recheck. Record a blocked, changed,
stale or unavailable selection separately. Follow the [operator guide](../../operations/M3-local-identities.md#inspect-first-use-on-the-host)
for its interpretation.

## Compare the host report

On the FreeBSD host, set `CONFIG` to the absolute path of the protected service
configuration. Set `DATASET` and `MOUNT` to the exact values in the reference.
Use a fresh output stream for each case. Run the command from any working
directory on that host.

```sh
horvium share-inspect -config "$CONFIG" -dataset "$DATASET" -mount "$MOUNT"
```

### Check report delivery

Keep standard output separate from diagnostics. In the
[worksheet](identity-worksheet.md#run-and-fixture), record the exit status,
sanitized diagnostic and whether the output was complete. Link a report only
if it meets the first condition below.

| Observation | Disposition |
| --- | --- |
| Exit zero and a complete newline-terminated JSON report | Inspection completed. Read `Blockers` and `Pending`. A completed report can still be blocked. |
| Nonzero status with `output unavailable` | Report output is unavailable or incomplete. Discard any output, even a fragment that parses as JSON, and leave the comparison unverified. |
| Inspection fails before delivery | Expect nonzero status and empty standard output. Record the diagnostic. Any report bytes in this case fail the check. |
| Exit zero but the observed output is empty, malformed or missing its final newline | Record a failed delivery check. Discard the output. |
| Exit status or output was not captured | Record the missing evidence and leave the comparison unverified. |

Without a complete report and a confirmed zero exit status, stop the field
comparison. A negative test can meet its expected failure condition without
providing any identity evidence.

The portable synthetic [interrupted inspection test](../../../internal/service/share_root_test.go)
checks cancellation during either local identity read, the root read or the
final mount sample. It also checks a root read error and a wrapped ACL error.
In each case the service stops reading and returns no report. A completed
inspection with blockers still returns a report. These tests do not establish
how FreeBSD or the CLI handles process signals.

### Compare report fields

For a completed report, compare `Dataset`, `Mount`, `OwnerUID`, `OwnerGID`,
`Empty`, `NFSv4ACL`, `LocalOwner`, `LocalGroup`, `Blockers` and `Pending`
against the independent observations. Where supported, compare the ordered
`ACL` entries, their indices, principals, IDs, types, rights and flags with the
independent ACL observation. A matching report does not establish the pool or
dataset GUID, enrollment, effective identity or rights, or ACL inheritance.
Keep those checks and every `Pending` item open until separately verified.

For the candidate cases, use an NFSv4 ACL with explicit allow entries for
the user, the dedicated group and `group@` that include `list_directory`.
Use the dedicated group as the directory group and omit inheritance flags
for this baseline. Expect a candidate for each of those three entries.
Compare each `Candidate` name, UID and
`PrimaryGID` with the selected user and the independent local records. Compare
a named group's entry `ID` and matched `LocalIdentity` with the selected group
and GID. For `group@`, compare `OwnerGID` and matched `LocalGroup` with that
group and GID. Only compare `Membership` with the preview when the group name
and GID match. Direct user candidates omit `Membership`. An `inherit_only`
`group@` entry omits the candidate. Review indexed blockers and ACL order even
when candidates agree.

## Exercise the fixture cases

Use separately recorded disposable fixture states for a sole primary member
and a sole supplementary member whose dedicated GID differs from the primary
GID. Expect `primary` on both group entries in the first case and
`supplementary` on both in the second. Check a changed primary GID between
the preview and inspection while the UID and dedicated supplementary group
remain the same. A fresh host report should show the
current `PrimaryGID`, allowing the difference from the earlier preview to be
recognized. Refresh and reselect before using a current comparison. Do not
treat the older preview as a current binding.

Exercise the following results on disposable fixtures and record each result
independently.

- A visible entry in the target directory produces a completed JSON report
  with `Empty` false and a blocker. Confirm the report omits the entry name.
  Do not clear an existing directory to make this check pass.
- A missing or unsafe target, changed mount, or unreadable or unstable ACL
  causes inspection to fail with nonzero status and empty standard output.
  Record the diagnostic. Treat any partial report as a failure of the case.
- A filesystem reporting no NFSv4 ACL support returns a completed report
  with `NFSv4ACL` false, an omitted `ACL` array and a blocker.
- If the local directory changes between the two host samples or either
  read fails, expect a directory blocker and no candidates. Numeric IDs and ACL-derived findings remain available
  when inspection otherwise completes.

Exit zero means the inspection completed, including when blockers are present.
It does not mean the target is approved for use. Record a skip for each case
that cannot be exercised. A capability blocker leaves ACL comparisons open.

### Compare mount and root identity cases

Use only the disposable fixture states authorized for the run. Before and
after inspection, independently record the mount source, path, filesystem
type, filesystem ID (FSID) and read-only status. Compare the root directory's
device, inode, generation, mode and ownership. Record observation times,
sources and the delivery outcome. Skip cases outside the authorized fixture.

| Case | Expected result |
| --- | --- |
| Stable exact child mount | An exact, unique, unblocked writable ZFS child mount can produce a completed report. Compare its `Dataset`, `Mount`, `OwnerUID` and `OwnerGID` with independent observations and review any blockers and pending checks. |
| Unsafe or mismatched target | Expect nonzero status and no report for a missing, ambiguous or read-only mount, another mount inside the selected tree, or a dataset and path that do not match. |
| Unsafe path | Expect nonzero status and no report for a symbolic link in the path, a `.zfs` component or an ancestor mount other than ZFS or UFS. |
| Changed mount or root | Expect nonzero status and no report if mount records change during inspection, a sample fails or the reopened path identifies a different directory. Check for a changed FSID even when the path is unchanged. |
| Stable non-root owner | If all reads and delivery succeed, expect exit zero, the observed nonzero `OwnerUID` and a root ownership blocker. |

The inspection compares the full mount records before and after reading.
It checks the directory held open across the read and reopens the path to
verify the same root. The JSON report does not expose those mount and
root identity comparisons. It does not establish pool or filesystem GUIDs,
enrollment or protection of the underlying mountpoint. Keep those independent
checks pending until verified. Apply the [delivery decision](#check-report-delivery)
before interpreting any output.

The portable synthetic [mount sampling test](../../../internal/service/share_root_test.go)
compares equal records in distinct samples and checks failed initial and final
samples, an unrelated mount's changed FSID, and unchanged records with a final
state-directory overlap. The overlap is a supplied test condition. The local
CLI loads its configuration once and uses it for both mount samples. These
synthetic checks do not establish FreeBSD mount or root behavior. Native
qualification remains pending.

### Compare ACL sampling outcomes

For a filesystem reporting NFSv4 ACL support, the inspection reads the held
directory's ACL before and after the emptiness check. The two ordered samples
must match. The inspection accepts 1 to 254 entries. Compare the completed
report's one-based indices and ordered entries with an independent observation.
The report does not expose the two samples separately.

| Case | Expected result |
| --- | --- |
| Supported and stable | If both reads match and the entries are valid, a completed report includes the ordered `ACL` array. Review `Blockers` and `Pending` separately. |
| Failed, changed or invalid ACL | Either read failing, a reordered or shortened sample, an empty or oversized ACL, or a malformed or unknown entry causes inspection to fail without a report. |
| Directory read failure | If the emptiness check fails, inspection stops without a report. Do not infer that the directory was empty. |
| Unsupported capability | The emptiness check still runs. A completed report has `NFSv4ACL` false, omits `ACL` and includes a capability blocker. |

Record each actual result and diagnostic under the
[delivery decision](#check-report-delivery). The portable
[ACL sample tests](../../../internal/service/share_acl_test.go) use synthetic
inputs. They do not establish FreeBSD behavior, effective rights or client
access. Native qualification remains pending.

### Compare indexed ACL findings

Use separately recorded fixture states with NFSv4 ACL support. Compare each
entry's one-based `Index`, type, principal, rights and flags with the independent
ACL observation. For each `allow` entry, match each expected blocker to its
index. The control excludes only the finding in that row.

| Finding | Expect this blocker | Control without this blocker |
| --- | --- | --- |
| Root deletion | Any principal except `owner@` with `delete` applying to the root | `delete_child` alone, `owner@` with `delete`, or `delete` with `inherit_only` |
| File execution | `execute` with `file_inherit`, even for `owner@` or with `inherit_only` | Directory traversal with `execute` but no `file_inherit` |
| Owning group inheritance | `group@` with rights beyond ancillary reads and at least one of `file_inherit`, `directory_inherit` or `inherit_only` | The same rights without those flags, or only ancillary reads with those flags |
| Broad access | `everyone@` with rights beyond ancillary reads | `everyone@` with only ancillary reads |
| ACL or ownership changes | `write_acl` or `write_owner` for any principal except `owner@`, or for `owner@` with `file_inherit` or `directory_inherit` | `owner@` with the same rights and neither inheritance flag |

A named group with `delete` and `execute`, `file_inherit` and no `inherit_only`
should produce both the root deletion and file execution findings at the same
index. A `deny`, `audit` or `alarm` entry produces none of these findings.
A preceding `deny` does not suppress a later `allow` finding.

The ancillary reads are `read_named_attributes`, `read_attributes`, `read_acl`
and `synchronize`. Repeat relevant cases when local directory observations
change or are unavailable. Expect the directory blocker, withheld candidates,
preserved numeric IDs and the same ACL-derived findings when inspection otherwise
completes. Record other blockers and `Pending` separately. These indexed findings
do not evaluate deny order, inheritance or effective client rights.

### Compare local identity matches and candidates

Use only fixture states within the authorized run. If a state is unavailable,
record that case as skipped. Compare each result with independent local records
sampled around the inspection. A name match and a file-account candidate are
separate observations. Only a unique match has `State` set to `matched` and
includes `Name`. For named ACL entries, check these fields in `LocalIdentity`.

| Case | Expected report |
| --- | --- |
| Equal user and group numbers | Resolve `LocalOwner` by UID and `LocalGroup` by GID independently, even when the numbers are equal. Named user and group ACL IDs use their respective namespaces. |
| Missing or duplicate IDs | An absent ID gives `missing`. Multiple records for the same ID, including UID zero, give `ambiguous`. A named ACL entry in either state has an indexed blocker and no candidate. |
| Symbolic principals | `owner@`, `group@` and `everyone@` remain symbolic. Compare `group@` with the separately reported `LocalGroup` and `OwnerGID` when reviewing its candidate. |
| Changed or unavailable directory | Expect `unavailable` matches, one directory blocker, no names or candidates, and preserved numeric IDs and existing ACL findings when inspection otherwise completes. |
| Shared group or blocked user | For a matched named group with multiple members or a matched blocked user, an `allow` entry with `list_directory` has an indexed blocker and no candidate. |
| Different candidate UIDs | Compare each candidate's UID with the first candidate's UID. For each mismatch, expect a blocker identifying both entry indices. |

As controls, compare a `deny` entry and an `allow` entry limited to ancillary
reads. Neither supplies a candidate or triggers a missing-candidate blocker.
Keep any name lookup blockers. A match does not establish effective identity,
membership or access.

## Stop, preserve evidence and close the fixture

Stop the affected case if the target or fixture identity is uncertain, an
unexpected effect occurs, observations cannot be reconciled, or a required
control fails. Record the actual result and keep the broader gate open. Do not
repeat or modify a fixture outside the authorized run plan. Preserve useful
failure diagnostics and avoid collecting secrets or host inventory dumps.

For each case, retain a compact receipt with source and binary identity,
FreeBSD build, fixture and input identities, commands and tools, observation
times, exit status, relevant report fields, independent comparison, pass,
failure or skip, and limitations. Record the sentinel and continuity controls,
the outcome of authorized teardown and any unverified cleanup. Retire only
verified run-owned disposable media under the existing retention policy.

Native inspection, real SMB client access and denial, browser and manual
accessibility, recovery and end-to-end acceptance remain separate gates. Link
actual evidence to the owning issue without marking those gates complete from
this procedure alone.

For a separately authorized SMB run, link this receipt from the
[identity and access record](identity-access.md). Reconfirm the identity and
filesystem on the active share before comparing client results. The empty
first-use directory cannot establish access to a populated share.
