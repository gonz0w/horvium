# Property executor recovery mechanism: EDD and Test Design amendment

Status: Accepted design amendment; implementation/native gates pending. Date: 2026-10-08.
Owner: Cam (`@gonz0w`). [Issue 19](https://github.com/gonz0w/horvium/issues/19).
[PRD](PRD.md), [EDD](EDD.md), [Test Design](TDD.md),
[runtime contract](property-runtime.md),
[ADR 0009](../../adr/0009-property-executor-recovery-mechanism.md).

This is the concrete mechanism decision portion of M2-RUNTIME-001. Maintainer
merge of PR 106 accepted the [experiment](../../research/M2/executor-recovery.md)
at source `318ef8ac155f4004051ad6f4287fa8de2109a5a5`. That evidence remains bound
to executed source `de3f028a8e579ece4843bcca59a8cbeb06d4588f`. Maintainer merge of [PR 107](https://github.com/gonz0w/horvium/pull/107) at source
`02a995e5681f38b4a40141402dd2d0a9f0244933` accepted this mechanism and test plan.
Acceptance does not convert research into runtime qualification.

## Scope and trusted boundary

The first assembled effect remains one allowlisted quota/reference-quota or
compression change on a reviewed enrolled filesystem GUID. No pool creation,
scrub, resilver, arbitrary program, same-boot process adoption or automatic replay
is covered. Only the original root helper may publish execution state. Clients
receive bounded projections, never serialized authority.

The trusted OS-root boundary includes provisioning, restoring and administrating
the host. Ordinary service users cannot edit either state domain. Root tampering,
unannounced whole-host rollback and VM memory snapshot resume cannot be detected
by a root-owned file alone. Such environments do not qualify automatic clearance.
An operator declaration cannot substitute for executor quiescence: unresolved
same-boot execution still requires a changed qualified kernel boot ID.

## Native identity and supervision

Pinned primary FreeBSD `kern_mib.c` exposes `kern.boot_id` as a read-only sixteen
byte value, generated once after random seeding and retained by the kernel.
Unseeded access can fail. This is source evidence, not an executed native claim:
[14.5 source](https://github.com/freebsd/freebsd-src/blob/231eee334c098a8398bc959202415c48058f67f0/sys/kern/kern_mib.c),
[15.1 source](https://github.com/freebsd/freebsd-src/blob/e38a7085f3a8ecd317c947591fe42b5ca9ab317b/sys/kern/kern_mib.c).
Require exact raw length, successful repeated reads and equality throughout an
original incarnation; failure or a changed identity during operation revokes
clearance. Do not decode these random bytes as a UUID or use a string API that
can trim a trailing zero. Use the existing accepted FreeBSD syscall boundary,
with a fixed-size bounded read rather than allocating from an unchecked kernel
length. A random boot identity has a probabilistic collision assumption and is
not external anti-rollback attestation.

A dedicated root supervisor acquires `PROC_REAP_ACQUIRE` on itself **before**
spawning the guard. Source acquisition does not retroactively attach existing
children. `PROC_REAP_STATUS` must identify the supervisor's own reaper, not init
or an ancestor. The native definitions/implementation are the starting evidence:
[14.5 implementation](https://github.com/freebsd/freebsd-src/blob/231eee334c098a8398bc959202415c48058f67f0/sys/kern/kern_procctl.c),
[15.1 implementation](https://github.com/freebsd/freebsd-src/blob/e38a7085f3a8ecd317c947591fe42b5ca9ab317b/sys/kern/kern_procctl.c),
[header observations](../../research/M2/executor-recovery.md).

Use Go with the existing approved syscall adapter and FreeBSD-only fixed native
structures/constants. Verify each supported architecture's layout against native
headers before claiming support; an unsupported layout returns unavailable. The
1088-byte research `kinfo_proc` is not copied into runtime. No shell or new C
runtime component is required. Process identifiers/timestamps may aid sanitized
diagnostics but cannot grant clearance or select an unrelated process to kill.

The supervisor handles exactly one validated fixed native operation. Original
inherited private descriptors carry a bounded typed request, launch handshake and
completion; no public socket or future user-facing command syntax is chosen here.
Only the helper holding the original leases and global permit may authorize the
effect, after pending state and applying acknowledgement. Copied payloads, a new
connection or reconstructed owner cannot repeat that authorization. Before the
handshake, peer loss forbids launch. After authorization, peer loss cannot imply
the effect was absent; the supervisor retains its original bounded work/cleanup
duties and the journal remains pending.

The supervisor waits for the actual guard/control, reaps adopted children and
requires its owned reaper to have zero children/descendants before reporting
completion. Bound native output and inspection polling. Kernel reaper operations
target the supervisor's own owned subtree; do not signal saved bare PIDs or a
machine-wide process list. Signal delivery, utility exit, a killed count, an empty
pipe or a status sample while an original child can still fork are insufficient.
No nested reaper or escaped-session behavior is assumed covered until tested.

The completion report is accepted only from the original live supervisor channel,
followed by an actual wait for that supervisor. Supervisor death, unsupported
inspection, unresolved descendants, lost acknowledgement or deadline exhaustion
keeps the global slot suspended and pending state intact. A replacement helper
does not attach to a survivor or fabricate its completion. Reaper ownership is
userspace containment evidence; it is not a general fence for asynchronous kernel
storage work. Actual synchronous property-control completion and independent
postcondition observation still need the listed native gates.

### Authorization timing amendment — 2026-12-15

For the original owned supervisor, bound ready by ten seconds. After ready,
allow at most 135 seconds for fresh authorization, capped by the plan expiry
and the caller's earlier deadline or cancellation. The supervisor remains inert
until it receives the exact authorization frame and EOF. Check the original
owner, root identity, plan and full fresh claim before that frame. A late,
cancelled or revoked check must not launch the effect. No phase renews the
five-minute plan lifetime or the original 145-second control limit.

Bound the native effect and completion exchange separately to ten seconds,
subject to the caller's earlier deadline. Preserve the original supervisor wait,
reaper drain fence and exact completion/EOF requirements. Uncertain completion
retains pending state and suspends the owner. Timing changes do not permit
cached authority, reconstructed receipts or replay.

For the disposable original-backend fixture, use finite preparation, startup,
review, submission, claim, execution and verification phases under one outer
fixture ceiling. Record elapsed time for each phase and run cleanup under its
own finite context. These fixture allowances do not extend the plan or control
deadlines. Preserve the failed December 15 review and teardown observation in
the [candidate record](../../testing/M2/property-runtime-owner.md).

### Active-runtime inspection amendment — 2026-12-16

This amendment applies only to the original active runtime owner. It reduces
repeated native policy reads while keeping every observation fresh. A full
inspection encloses every native policy read within before-and-after joint-domain
backing, system-use, census and journal observations. Current policy system use
must be bound to both original metadata domains. Publication, shared-permit and
both ready-time check boundaries always require full inspection.

For repeated liveness checks around an independent initial or claim collection,
the single-selected-policy path may omit a duplicate policy-native read. Each
check still verifies the original leases and objects, both backing identities on
both sides, complete current system-use exclusions for metadata, boot identity,
original journal acknowledgement and canonical policy census, jobs and holds.
The independent collection must itself validate the selected pool, members,
providers, system use, reservation and baseline. Multiple policies or a policy
that does not match the selected policy require full inspection. Do not reuse a
cached observation or a previous successful check as current authority.

The risk is missing new drift or metadata overlap between collection and effect.
Fail closed on changed objects, backing, system use, census, boot or journal
acknowledgement. The original root, clock, cancellation, authority and plan
expiry checks still apply. Durable ordering, exact acknowledgements, original
wait and the #415 reaper drain fence are unchanged. This does not expand startup,
recovery, registration or write authority.

Require regression coverage for the single-policy path, both backing and
system-use boundaries, journal and census drift, original-owner and policy
mismatch, multiple-policy fallback, cancellation and lost authority. Verify
that full checks occur at publication, permit and both ready-time boundaries,
and that independent collections still enforce pool, member, provider,
reservation and baseline checks. One affected disposable 15.1 backend rerun is
authorized after review. Require the actual quota outcome, exact restoration,
guest inventory and independent host teardown. No result is implied by approval.

## Independent execution journal

The [private file persistence component](../../testing/M2/execution-journal-persistence.md)
implements a separate pre-existing lease and original durable receipt under this
contract. Its fixed relative filename/staging format is reviewed in that change.
It does not commission the domain, produce persistent bindings, reconstruct an
owner on reopen or compose the startup/global/native-clearance protocol.


Provision one root-owned journal domain on verified local system UFS/ZFS storage,
outside routine ledger exports and the ledger's rollback/snapshot scope. It can
share a boot disk; a new physical disk is not required. A separate ZFS dataset
can provide a distinct restore scope; on UFS, only the qualified file-level
ledger restore procedure may preserve this distinction. A whole-filesystem
restore that replaces both domains is not a ledger-only restore.

The root provisioning workflow establishes one registered ledger binding and
original lifetime leases for both domains. Use the accepted ancestor/descriptor,
UID/mode/ACL, no-follow, single-link, local filesystem and sync/rename discipline;
never repair an unsafe namespace or replace lock objects to obtain clearance.
Acquire the journal lease before the ledger lease everywhere. Only one helper
and registered ledger can own the global launch slot. A different directory or
reconstructed lease cannot mint another writer. Recheck original objects around
every acknowledged transition and revoke on drift or closure.

Journal version 1 has these accepted bounded logical fields. This defines the
immediate internal format obligation, not a config schema or public API. Exact
encoding and pathname must be reviewed with its implementation, not improvised
in a handler.

| Logical field | Required meaning |
|---|---|
| Version and generation | Known version, monotonically advancing unsigned generation; overflow denies writes |
| Installation/ledger binding | Fresh random provisioning identity plus verified protected directory and persistent native system-backing identity; replacements require explicit recovery |
| Original helper incarnation | Fresh random owner identity, exact raw boot ID and active/closed lifecycle; historical identities grant no authority |
| Confirmed census | Domain-separated SHA-256 of the complete sorted validated namespace, length-prefixed names/sizes and exact record content hashes; include the original lock binding |
| Metadata transition | At most one pending before/expected-after census and exact predecessor/successor binding; absence means a confirmed idle publication boundary |
| Native launch | At most one pending original job/submission, reviewed pool/filesystem GUIDs, intent digest and original boot/helper/supervisor identities; absence means no unresolved launch under this protocol |
| Restore barrier | Explicit disarmed state for an in-progress restoration/rebinding; cannot become eligible through ordinary restart |

Bound one encoded journal to 64 KiB, with no embedded inventory or copied job
history. Keep the existing 64 MiB ledger byte cap, ownership count, 64 pending
and 1000 terminal job limits. Compute the complete census by streaming validated
records under the original writer; retain hashes/summaries rather than every file
body. Unknown entries, temporary/orphan files, newer versions, truncated records,
missing bindings, unsupported filesystem identity and over-limit data deny
writes. Hashes detect damage/ledger-only rollback, not root edits or joint rollback.
Measure the cost of full census confirmation; indexing is not silently introduced
to avoid that cost.

## Publication and launch ordering

Keep all runtime ownership/job mutations under the same owner and journal protocol,
including enrollment, admission, progress, outcomes and later hold resolution.
The old private publishers remain useful components; a runtime caller must not
bypass the journal. There is no assumed atomic transaction across directories.

1. Validate the complete current census against the confirmed digest. Validate the
   typed successor and compute the expected resulting digest without changing files.
   Reserve bounded publication capacity in both domains.
2. Sync a journal metadata-pending transition with before/after digests, then
   acknowledge that transition only after file and directory sync.
3. Publish the single exact successor using the existing ledger durability
   discipline. Confirm its acknowledged bytes and complete resulting census.
4. Sync journal confirmation of that census and clear only the metadata-pending
   transition. Return success only after this final acknowledgement. Any failure,
   lost acknowledgement or unexpected census revokes live authority; leave
   recoverable pending intent, never undo a potentially completed effect.

Native launch has an independent pending state that survives steps 1–4. Acquire
the shared global permit and repeat the accepted authority/policy/identity/deadline
checks; durably set native-pending **before** publishing applying intent. Publish
applying with the metadata protocol, establish the original supervisor and its
reaper, then release the one-time launch handshake. A supervisor fork/start/ready
failure starts no control but still requires conservative pending recovery if its
publication or completion is uncertain.

After actual control/descendant completion, independently observe the property
and publish the exact outcome with the metadata protocol. Clear native-pending
and release the global permit only after original supervisor completion/wait,
postcondition observation and exact durable outcome/journal confirmation.
No caller disconnect, session expiry, worker return or helper shutdown can skip
those duties. Retained pool holds are unchanged; even a confirmed success does
not automatically permit another mutation on that pool.

```mermaid
flowchart TD
    Review[Original accepted job and global permit] --> Pending[Sync native pending]
    Pending --> Applying[Journal and acknowledge applying]
    Applying --> Ready[Original supervisor acquires reaper]
    Ready --> Effect[One-time fixed native launch]
    Effect --> Reap[Wait control and reap all descendants]
    Reap --> Observe[Independent property observation]
    Observe --> Outcome[Journal and acknowledge exact outcome]
    Outcome --> Release[Clear native pending and release global permit]
    Pending --> Uncertain[Failure retains pending and suspends writes]
    Applying --> Uncertain
    Ready --> Uncertain
    Effect --> Uncertain
    Reap --> Uncertain
    Observe --> Uncertain
    Outcome --> Uncertain
```

## Commissioning, restart and restoration

| Observed condition | Proposed behavior |
|---|---|
| Explicit fresh OS-root commissioning, valid empty unbound ledger, no prior journal or restore provenance | Exclusively create/sync the new binding; bind live clearance to the original leases only after the complete native/system checks |
| Missing journal with existing ledger, missing ledger with existing journal, or inconsistent partial bootstrap | Observation-only; no reset, automatic initialization or reconstructed authority |
| Fully closed prior incarnation, confirmed census, no pending transition/launch or restore barrier | Eligible for fresh startup review under both exact leases and native/system/policy checks; a closed marker alone is insufficient |
| Unclean active prior incarnation on the same boot, including apparently idle state | Observation-only; no PID-based exception or automatic restart takeover; require an actually changed qualified boot ID |
| Unclean prior incarnation with changed qualified boot ID | Prior userspace cannot retain this original boot identity; inspect all retained work and provenance before any new clearance; keep holds and unresolved jobs |
| Pending metadata transition with confirmed before or expected-after bytes | Expose the exact interrupted boundary for explicit root recovery review; do not automatically clear, replay, delete or resume a job |
| Pending transition with any third census, or ledger rollback/deletion | Deny; preserve both domains and observed discrepancies for restore reconciliation |
| Pending native launch, even with matching properties or a terminal job | Require qualified execution exclusion and explicit recovery decision; never silently erase pending state or pool holds |
| Unknown journal provenance, restore barrier, both domains restored or foreign binding | Observation-only; no automatic clearance from reboot, equal hashes or operator-supplied boolean |

Before granting a new live incarnation, durably publish its fresh identity and
active lifecycle while still holding both original leases. An orderly shutdown
first retires all admission/launch authority, drains accepted workers, waits every
original supervisor, confirms no pending state and the complete census, then
durably closes that incarnation. Only afterward close leases/exit. A failed close
acknowledgement leaves an unclean incarnation; do not report a clean restart.

The restore protocol first stops admissions, drains qualified work or preserves
uncertainty, disarms the independent journal and syncs its restore barrier before
replacing ledger files. The target receives observation-only restored state.
Reconcile fresh native identities, complete record history, lost submission
knowledge and holds explicitly; do not promote an old succeeded record into a
new launch credential. Restoring an older journal too destroys the independent
comparison and needs separately reviewed whole-system recovery. Root operators
must not roll back the journal through ordinary ledger backup tooling.

The first runtime implementation does not automatically erase unknown history,
rebind an old ledger or offer full-host restore acceptance. When provenance cannot
be established, preserve observation-only mode. These limitations must be visible
in operator documentation before installation is qualified.

## Required failing-first tests and native evidence

These are planned tests, not executed cases. They refine M2-RUNTIME-001/002/004,
M2-STATE-001, M2-RECOVERY-001, M2-JOB-001 and M2-PRIV-001.

| Gate | Required portable/negative coverage | Required actual disposable FreeBSD observations |
|---|---|---|
| Boot identity | Exact length, trailing zero, unsupported/error, repeated read change, foreign/copied owner denial | Raw sixteen bytes stable across processes/repeated reads; different after real reboot; native clock changes do not alter it; both targets |
| Supervisor | One-time original handshake, pre-ready/peer-loss denial, copied channel/owner denial, bounded output/deadline | Acquire before children; actual guard/control, escaped sessions and nested-reaper limits; own status, wait/reaping, guard-first/helper-first/supervisor-first death and hanging descendants |
| Journal | Strict bounds/version/duplicate fields, generations, exact predecessor, before/after/third census, no bypass | Both root leases/ACL models, original objects, read-only/full filesystem, file/directory sync failures and every acknowledgement cut; independent preserved sentinel |
| Bootstrap | Empty alone/missing halves/foreign identity/copied lease cannot commission | Actual OS-root provisioning with verified system backing; non-root/inherited-descriptor denial; incomplete creation and same-inode replacement cases |
| Global launch | One shared permit across backends/connections; metadata-pending and native-pending distinct; completion never releases holds | Competing actual root jobs; failed ready, completed quota before outcome, helper/supervisor death with actual surviving original descendants; no second launch |
| Restart | Unclean same-boot always denies, closed marker alone denies, missing boot ID fails; no job replay | Orderly shutdown/restart, changed-boot recovery and exact bytes/holds; active property-command/kernel cut or explicit retained unqualified gap |
| Restore | Old ledger/omitted pending job/rollback digest mismatch, invalidated barrier, overflow/full store and paired missing state | Ledger-only rollback against preserved journal; disarm-before-restore, interrupted restore, deleted pending state and joint-restore denial; no fabricated anti-rollback proof |
| Assembled acceptance | Original admission/independent worker lifetime and runtime gate integration | Both releases, retained affected safety cases, independent file-client continuity, measured census/supervisor resources and complete teardown |

For the timing amendment, require failing-first authorization-boundary coverage
for earlier caller deadlines, plan expiry, cancellation at ready, revocation and
missing or lost acknowledgement. Require that completion cannot replace the
original wait. The affected disposable FreeBSD run must observe actual quota,
the exact durable outcome and quota restoration, then establish guest inventory
and independent host teardown. A phase timeout or failed cleanup is not a pass.

Use only newly owned fixtures, serial existing QEMU guests and supervised cleanup.
Nested reapers, fork races and blocked syscalls need actual kernel observations;
a killed process count is not a pass. No experiment on operator datasets or reboot
of a real NAS is authorized by this proposal. No host service is enabled for
testing. Focus portable reviews on affected code; use milestone full review only
at the accepted assembled boundary. A documentation-only review runs baseline
checks without rerunning unchanged native suites or race/fuzz targets.

## Primary source receipts and implementation order

Primary files were fetched from the pinned official FreeBSD source commits on
2026-10-08. Receipt hashes preserve provenance; none is a native execution result.

| Release | File | SHA-256 |
|---|---|---|
| 14.5 | `sys/kern/kern_mib.c` | `bb6e32b78b85c6ba30659e5a82339889bb700dd9ec8cb4ce03a9ace23f9a35c0` |
| 15.1 | `sys/kern/kern_mib.c` | `4f18697f683e5bc54817e9f0dfdd003a0c4d115cd27f9cf5b91614c8cd8fc2ae` |
| 14.5 | `sys/kern/kern_procctl.c` | `cec327bd2d5b0cd1dca5c356cbb4ca7dae8a373b20d553c56ca4156f9723abde` |
| 15.1 | `sys/kern/kern_procctl.c` | `599405e3d3d22decf1f0feb71e6a45345e54b33b7ada11d6ace71ebeec8ffcd9` |

Implement and qualify native boot identity and the dedicated
supervisor together with their original channel consumers; then implement the
journal, root provisioning and original startup/global launch owner together with
the real backend/publishers. Integrate root dispatch/independent workers and
explicit recovery/hold resolution before shared HTML/CLI exposure. Keep every
existing denial until its consumer and native gates pass. The accepted six
runtime delivery gates still govern the assembled property workflow; other M2
operations, M1 manual accessibility and the NAS release remain separate.


## First implemented prerequisite

The [original boot/reaper property supervisor](../../testing/M2/property-supervisor.md)
implements the first private consumer. Its source-bound amd64 gates passed on both
pinned disposable targets, including native header layouts, raw boot/clock checks,
original channels, escaped/nested descendants, death ordering, retained actual
controls and reboot/readback. Independent journal/provisioning/startup/global and
active kernel-interruption gates above remain open. This partial qualification
neither enables the root listener nor satisfies M2-RUNTIME-001 acceptance.


## Portable journal foundation

The [journal record/census core](../../testing/M2/execution-journal.md) implements
an internal version 1 encoding, damage checksum, exact-byte streaming census and
single-step metadata successor validator. No installation path or native identity
producer is selected. Data validation does not prove publication acknowledgement,
executor completion or write clearance; the original dual-lease owner must enforce
all native ordering above. Its portable consumer/test results do not satisfy any
journal/bootstrap/global/restore native gate. Native owner, provisioning and real
publisher/backend integration remain required together before enabling runtime use.


The [native census reader](../../testing/M2/native-execution-census.md) supplies a
private exact-byte digest through the original ledger lease, retaining all existing
final object/namespace checks and publication uncertainty. Its supplied binding is
metadata only. Persistent identity production, dual-domain journal persistence and
original startup/global ownership still need implementation and native gates with
the real backend/publishers before runtime use.


The [private binding representation/object observer](../../testing/M2/execution-bindings.md)
defines role-framed persistent identity metadata and original descriptor
observations. Its supplied UFS/ZFS backing identities still require a guarded
native producer and original descriptor correspondence; there is no commissioning,
independent restore proof, registered dual-lease owner or startup/global clearance.


The [private persistent backing collector](../../testing/M2/persistent-backing.md)
adds fixed guarded native identity projections and repeated descriptor/mount
correspondence. Original dual-lease integration, complete system/owned-pool
exclusion, independent restore proof and commissioning/startup/global ownership
remain required before using those observations to establish a writer.


The [original-lease backing bridge](../../testing/M2/original-backing.md) borrows
the original descriptor under its protected lease mutex and combines actual
backing and object observations. It does not register the two-domain owner or
establish complete system/owned-pool exclusion, independent restore scope,
commissioning or startup/global launch clearance.


The [joint execution-domain owner](../../testing/M2/joint-execution-leases.md)
acquires existing journal then ledger leases and retains both original mutexes
across repeated native and complete namespace observations. It neither initializes
a journal nor registers a runtime writer. Complete system/owned-pool exclusion,
independent restore proof, commissioning, acknowledged transitions and
startup/global execution ownership remain required.

The [strict execution-domain system observer](../../testing/M2/execution-system-backing.md)
adds two complete system collections within the original joint owner. Both domains
must have resolved system backing disjoint from every owned imported pool; any
unresolved owned pool denies. This conservative observation neither proves
independent restoration nor registers or commissions a writer.


## Independent restore fixtures

The [independent ledger restore tests](../../testing/M2/independent-ledger-restore.md)
exercise the accepted UFS file-level and distinct ZFS dataset procedures against
an unchanged journal and its acknowledged disarmed barrier. Both pinned native
targets passed the fixture gates with complete teardown; PR 118 accepted the
prerequisite. The joint-rollback control deliberately shows that matching historical
bytes can hide lost pending state; observation cannot reconstruct authority.
These private fixtures do not implement or commission a runtime restore consumer.


## Original metadata transaction prerequisite

The [private journaled publisher](../../testing/M2/journaled-publication.md) connects
an original volatile journal acknowledgement to the ledger's typed successor under
both original leases. It requires durable pending intent, exact complete after-census
and durable confirmation, retiring both stores on uncertainty. Native pending
launch records and recovery holds are preserved. The public opener cannot recover
that receipt. This component remains unregistered and cannot commission an
installation or supply startup/restore/global clearance. Original provisioning,
complete native system/policy/restore proofs and supervisor/backend assembly still
precede any runtime writer.


The [exclusive fresh-domain provisioning component](../../testing/M2/fresh-execution-domains.md)
implements the native namespace-creation portion of bootstrap. It retains the
original protected parent and fresh lease objects, refuses existing names and
preserves incomplete creation without repair. This private receipt is not journal
activation, complete system/restore/boot provenance or registered startup/global
clearance. Its future original consumer must establish those gates before use.


The [original fresh journal activation component](../../testing/M2/fresh-journal-activation.md)
consumes that exclusive receipt once, creates fresh installation/helper identities
and obtains the initial active journal acknowledgement under both original leases.
It repeats trusted native/system/boot transfers and original receipt/object checks,
refuses ZFS ancestor scopes and preserves uncertain history. The storage fixtures
use synthetic physical-use/boot transfers; PR 122 accepted this component. The
subsequent [fixed native activation composition](../../testing/M2/native-journal-activation.md)
qualifies actual kernel boot identity and complete native backing/system facts
through an opaque original lifetime. Both pinned host gates and affected state
corpora passed with teardown. Registered startup/global ownership, orderly
shutdown and actual supervisor/backend assembly still precede runtime use.
Releasing this private receipt alone leaves active, unclean metadata and cannot
supply a new incarnation or launch credential.


## Original unused activation close prerequisite

The [original unused activation close](../../testing/M2/initial-activation-retirement.md)
implements the durable close transition for an original generation-one activation
that has never admitted or launched work and retains a confirmed empty census.
It repeats the original native/system/boot, exact receipt and namespace checks
under both leases, publishes only the generation-two closed successor and
permanently retires both stores on every entered outcome. Explicit release
remains required. Copies, reopened closed metadata and an advanced/pending or
disarmed journal cannot reconstruct this lifetime. Native publication cuts,
nonroot inherited descriptors and fixed host composition passed on both pinned
releases with verified teardown. This is a prerequisite for the broader orderly
shutdown described above: it does not assemble a registered startup/global owner,
drain workers, qualify active kernel work or grant restart/native launch clearance.


## Registered fresh commissioning owner prerequisite

The [registered fresh commissioning owner](../../testing/M2/commissioned-execution-owner.md)
connects the fixed original native activation/unused close producer to one
process-wide root helper registration. Reserve that original registration before
any provisioning attempt; competing directory pairs fail before creation, and
failed construction, uncertain observation or a completed unused close cannot
reset it. Serialize original observation, unused finish and explicit release;
reject copies and reconstructed values before touching copied mutexes. Original
release occurs once even after lost root, while lost credentials still report denial.

Actual UFS/ZFS children use the production process registry without fixture resets
and cover clean close, drift, failed construction and inherited root descriptors
after a real credential drop. Both pinned host gates passed with teardown. This
component closes fresh commissioning registration only: configured existing-state
startup/restart, journaled publication consumption, the global native launch permit,
worker drain and backend/supervisor assembly remain open. The process registry
cannot fence another trusted root process or establish persisted restart provenance.
Runtime writes remain denied.


## Original closed-incarnation startup review prerequisite

The [original startup review](../../testing/M2/execution-startup-review.md) acquires
both existing original leases journal-first and reserves the same single-use root
helper registration before opening either namespace. Review requires a valid
closed journal without pending metadata/native work or a restore barrier, exact
native binding and complete ledger census, bounded generation, independent
restore scope, repeated current boot identity and complete actual system/backing
facts. Retain the original journal file receipt and full directory/lock/mount
snapshots across every observation; copied or reconstructed values cannot supply
this review. Any entered error retires observation, with explicit original release.

This component creates or changes no persistent metadata. Prior closed owner boot
is historical; current kernel boot must remain consistent. Active history always
denies, even with a different boot. Both pinned native targets passed read-only
review, same-inode drift, credential loss and injected native transfer failures
with complete teardown. No old publication acknowledgement is reconstructed and
no new active incarnation is published. Configured startup assembly, nonempty
history, explicit unclean/changed-boot/restore recovery and global native launch
still require their own qualified consumers. The current runtime remains denied.


## Original empty closed-startup active publication prerequisite

The [original active-publication consumer](../../testing/M2/closed-startup-activation.md)
consumes the closed review once under the same root helper registration. Keep both
original journal-first leases through fresh native/system/boot checks, random
owner generation, exact predecessor verification, actual file/rename/directory
sync, new acknowledgement and repeated post-publication inspection. Preserve
installation binding and census; reserve generation capacity for an eventual
closed successor. Historical closed bytes never become an old acknowledgement.
The acknowledged directory snapshot is captured inside the real sync callback,
so later touches cannot be absorbed as an expected namespace change.

Transfer the original leases into the new active lifetime only on full success;
the consumed review cannot close them. Every entered failure retires both stores,
retains visible old/new history and denies retry. Explicit release leaves active
metadata; no clean shutdown or execution exclusion is inferred. Native UFS/ZFS
pipeline/error tests, actual sync/ack/UID process cuts and fixed-root registration
passed on both pinned targets, retaining all original startup controls and cleanup.

This consumer requires the confirmed empty census. Nonempty ownership/job history,
policy review, configured startup and explicit unclean/changed-boot/restore
decisions remain required. No runtime
metadata publisher, global native permit, supervisor/backend, worker or operator
route/service is connected; runtime writes remain denied.


## Original unused restarted-lifetime close prerequisite

The [original unused restarted-lifetime close](../../testing/M2/restart-activation-retirement.md)
consumes only the new active acknowledgement from the exact original empty
startup activation. Under the original pair/journal/ledger locks, repeat the
complete receipt, census, native/system/raw boot and object facts, publish only
generation+1 and active-to-closed through the existing successor pipeline, then
repeat all facts against that exact closed successor. Capture the namespace
inside the real directory-sync operation before outer callbacks can mutate it.
Do not reconstruct historical acknowledgement or absorb later object drift.

Every entered outcome retires both stores and further observation/finish; both
leases remain held until explicit original release. Context/copy/serialization
pre-entry denials have no effect. Preserve uncertain visible history and the
single-use root registration. The final reserved generation may close but cannot
restart. Real UFS/ZFS durability/failure/cut tests and fixed native root composition
passed on both pinned targets with complete teardown. No nonempty recovery,
worker drain, configured startup or runtime launch/publication is connected.
