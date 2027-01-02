# Compatibility matrix

Local identity discovery uses public FreeBSD passwd and group files through the
read-only inventory generation. Native and browser qualification remain pending.
Users and Groups support candidate sorting. The group inventory adds optional
`CandidateUser` for navigation to the permission preview. Use matching CLI and
service builds because older strict decoders reject that field. Stale lists
hide candidates and use name order for candidate sorting.
The Console can filter Users and Groups to entries with sharing candidates.
Stale or unavailable checks withhold filtered rows and counts. The inventory
API and CLI retain their existing filters.
Console membership and preview links open exact local names in the same
observation. Exact name search is case-sensitive and grants no access.
The Console filters Users by UID and Groups by GID in the cached observation.
Duplicate numeric IDs remain visible. An ID-only filter does not select a record.
Identity details, permission preview context and narrowed ID lists link to all
matching Users or Groups in the same observation, including blocked records.
The primary GID link remains available when its name is unresolved. A different
dedicated GID has its own link. ID-only results may be empty and do not select
a record automatically.
The inventory API and CLI do not accept this Console filter.
The authenticated permission preview uses that same generation and reports intended
rights only for unblocked selections. It grants no access and adds no native claim.
The Console also opens this preview from dataset details. Operators can
search candidate users and groups by partial or exact case-sensitive name and
compare another account on the same dataset. Returning from a candidate preview
preserves the name and membership filters, matching mode and page. The Console
can narrow candidates to primary or supplementary memberships before paging.
It can also filter pairs by exact UID, primary GID and candidate-group GID
together with the name and membership filters. Page links and return from a
preview retain these filters. An ID-only Groups link covers equal primary and
candidate GIDs once. ID-only links open all matching Users or Groups in the same
observation, including blocked records and empty results, without selecting a record. API and
CLI inputs remain unchanged.
Candidate rows and preview context show whether the local group membership is
primary or supplementary. Candidate rows and the preview distinguish the user's
primary group and GID from the candidate group and link a resolved primary group
within the same observation. An unresolved primary group still shows the primary
GID. Effective membership and access remain unverified.
Before account selection, the candidate picker shows cached pool name, GUID,
state, mount observation and dataset blockers, including on later pages and
empty searches.
Confirmed mounts show read-only status and nested mount count there and in the
dataset picker. Unconfirmed mounts do not imply either value.
Blocked datasets remain inspectable. Independent checks still need verification.
Candidate names open exact local identity details. Search links carry the
applied name and matching mode to all users or groups in the same observation,
including blocked records. An empty candidate result does not establish that
an identity is missing.
Direct, identity-first and rechecked previews open the first unfiltered candidate
page. The API and CLI still require the complete selection.
When a selected user has multiple candidate groups, the preview and unchanged
recheck can open the same dataset's first candidate page filtered by that UID.
No pair is selected. Changed rechecks do not offer this comparison.
Read-only selection recheck compares the current observation with a retained prior
baseline and reports changes without granting rights. After a change, Console
shows the original UID, primary GID, dedicated GID, dataset GUID and pool GUID
together for comparison before reselection. Console links look up the original
user and group names and search the dataset name in the comparison's current
observation. Changed numeric UID, primary GID and
dedicated GID values link to exact ID searches in that same
observation. Results can be empty or include reused IDs, duplicates and blocked
records. When a selected user or dedicated group disappears, the comparison
retains its former IDs and marks the missing bindings as no longer observed.
For a missing dataset or pool, it retains the former name and GUID. The original
pool is compared independently when the dataset is missing, including GUID and
health changes when present. Mount comparisons require both records. A changed
result withholds the preview, pool search and first-use inspection.
Only numeric values link to current-observation searches. The operator checks
identifiers and selects again. API and CLI recheck inputs and result shape remain
unchanged. Native, browser and end-to-end
qualification remain pending.
When a selected preview's collection request finds a newer retained observation,
HTMX immediately shows the comparison and replaces the address with the recheck
GET. Changed selections withhold rights and unchanged selections use the newer
baseline. No additional collection starts. When the baseline is still current,
the status retains its recheck link. Standard submissions continue to redirect.
Expired or unavailable Console GETs for a permission preview, dataset-first
candidate picker or recheck offer fresh Users and Datasets entry points without
the old selection, generation or filters. Collection may be requested before
reselection. A selected preview's collection submission also offers these
fresh entry points when its baseline expires or inventory is unavailable.
The rejected request does not start collection. Other errors, ordinary refresh
submissions and API and CLI behavior retain their existing contracts.
The Console dataset picker compares cached used, available and referenced bytes,
pool name, GUID, health, mount observations and blockers before selection. Both
pickers and selected and unchanged recheck previews can search the pool name in
the same observation without preselection. Similar pool names require GUID
comparison. A missing pool record offers no pool search or dataset selection.
The candidate picker, selected preview and unchanged recheck preview show the
same three observed byte values. The values do
not establish first-use emptiness, eligibility, actual permissions or native support.
Console picker links retain the filtered page when returning from a preview.
Clearing a filter keeps the sort order and page size. Direct preview links
without page settings still open and return to the default list.
Selected Console previews with mount evidence that fit the form limit retain
their comparison inputs when requesting collection. Ordinary forms redirect to
recheck and HTMX provides a link. API and CLI contracts are unchanged.
The preview includes a bounded unprivileged `getfsstat` mount observation and
withholds proposed rights for specified mount blockers. It flags an observed
non-ZFS/non-UFS ancestor mount or an exact `.zfs` component in the dataset or
mount path. Both pickers and the preview retain mounted facts and other blockers,
and changed blockers appear on recheck. Blocked selections withhold the first-use
reference. The checks use existing observations. Native behavior and browser
qualification remain pending, as do independent mount identity and safety checks.
Local read-only first-use inspection reports visible emptiness, root ownership and
NFSv4 ACL capability. It does not prove GUID, enrollment or effective ACL rights.
Successful output is a newline-terminated JSON report, even with blockers.
Inspection failures return no report. Output errors and short writes return
`output unavailable` and can leave partial output that must be discarded.
Check [report delivery](../testing/M3/first-use.md#check-report-delivery)
before comparing identities.
The [mount and root cases](../testing/M3/first-use.md#compare-mount-and-root-identity-cases)
distinguish inspection refusal from a completed ownership blocker.
Portable tests cover changes outside the selected mount and failed samples.
They also check that the service discards partial results after cancellation
at selected read boundaries or a root or ACL read failure.
Native mount behavior and process signal handling remain unverified by these tests.
The [FreeBSD first-use procedure](../testing/M3/first-use.md) describes the
pending native checks, including [indexed ACL cases and controls](../testing/M3/first-use.md#compare-indexed-acl-findings).
Its [ACL sampling outcomes](../testing/M3/first-use.md#compare-acl-sampling-outcomes)
distinguish synthetic test coverage from pending native qualification.
It also describes [local identity match and candidate cases](../testing/M3/first-use.md#compare-local-identity-matches-and-candidates).
The [identity and access record](../testing/M3/identity-access.md)
describes the separate evidence needed for effective rights, client exchange,
SMB denial, inheritance, isolation, rotation and retirement.
The [blank worksheet](../testing/M3/identity-worksheet.md) organizes those
observations for an authorized run.
Real client qualification remains pending.
An unblocked mounted preview and an unchanged recheck show candidate membership,
the selection including primary GID, and a fixed host command example for comparison
with the independent local report.
Compare membership only when the report identifies the same group name and GID.
The Console does not run the command or receive its report. Blocked and changed
selections do not show this reference.
When supported it also reports ordered ACL entries and conservative entry-indexed
blockers. Local JSON adds owner and named ACL identity matches from public records.
Changed or unavailable records leave numeric IDs visible and block first use.
Allow entries can identify a candidate account for comparison with the preview.
Each candidate includes its name, UID and numeric `PrimaryGID`. Compare these
with the preview even when the dedicated supplementary group is unchanged.
Group-based candidates add optional `Membership` as `primary` or `supplementary`.
Compare this value with the preview only for the same group. Direct-user
candidates omit the field. Strict JSON consumers must accept the added
`PrimaryGID` field and optional `Membership`.
Conflicting candidates, groups without a single eligible account and owning
group inheritance can add blockers. Qualifying `group@` inheritance warnings
remain when local directory records change or are unavailable. They now appear
before local identity findings. Match blockers by ACL entry index, regardless
of their position in the list. Inspection also flags non-owner `delete` allows
that apply to the root and `execute` allows with `file_inherit`. These warnings
remain if local directory records change or are unavailable. Inherited entries,
deny order and effective rights require further review.
Native, browser and end-to-end qualification remain pending.
Use matching CLI and service versions for permission previews. The CLI rejects
older previews without mount evidence. Older strict clients reject the new field.

The [FreeBSD 15-only decision](../project/charter.md#freebsd-15-only) selects
FreeBSD 15 for current runtime, package and image work, with 15.1/amd64 as the
current pinned qualification target. Earlier 14.x receipts below are historical.
Image compatibility requires evidence from the exact pinned image and target
hardware. Each package and source result retains its recorded scope.

The private FreeBSD 15.1/amd64 package revision 1 passed build, staging,
inert install and removal on disposable guests. Both rc.d scripts installed
as `root:wheel 0555`. The earlier archive failed its mode audit. The
[package receipts](../milestones/M5/source-profile.md#freebsd-151-package-staging)
identify the tested source and archive. Revision 1 expected the wrong group on
the supervisor PID files. The [installed inventory run](../testing/M5/installed-inventory.md)
passed login, matching browser/CLI observations and ordered restart with the
corrected rc script on 15.1-RELEASE-p3.

[Revision 2](../testing/M5/revision-2.md) passed build, staging, inert
install/removal and the same login and restart checks with all packaged
files intact. Coverage is limited to the private read-only 15.1/amd64
candidate. Its manifest omitted both package guards. The [December source
profile](../milestones/M5/source-profile.md#application-and-overlay-are-two-bound-inputs)
includes #415, the newer x/sys and both package hooks. The [December
build](../testing/M5/december-package.md) passed staging and inert installation.
Ordinary removal returned success with a fixture PID file present. With
command-local strict handling, pkg 2.8.4 refused the same condition and
later removed the inert package while preserving the configuration. A separate
guest passed login, matching browser and CLI inventory, restart and session
invalidation. Neither test covered removal after service use. Installation
on live systems, upgrade, rollback and failure recovery remain unqualified.

The [offline package audit](../../packaging/ports/README.md#audit-the-staged-package)
checks the pinned archive and its staged guest records on a development host.
This check does not add native package or lifecycle qualification.

The [storage-control contract](../milestones/M2/storage-control-contract.md) has a
[complete unregistered source consumer](../testing/M2/storage-control.md) for
retained selection, original inspection and finite/foreground cleanup/output.
Its commands remain unavailable. Portable source tests and unexecuted FreeBSD
compilation do not qualify native custody, restore scope, lifecycle or runtime
activation. M1 v1/read-only behavior, #305 and full #139 remain unchanged.

The [property runtime owner composition](../testing/M2/property-runtime-owner.md)
connects the private policy-reviewed startup owner to journaled backend metadata,
a shared launch permit and the original supervisor wait. On disposable FreeBSD
15.1/amd64, all three selected startup suites, the UFS/ZFS journal cases and
the isolated supervisor tests passed on their recorded candidates. The first
real backend timed out during review. The [backend-only rerun](../testing/M2/property-runtime-owner.md#backend-only-rerun-on-december-15)
passed review, submission and claim, then the five-minute plan expired before
the quota change. Both backend guests failed internal cleanup. Mac teardown
passed for all five guests. After the [active inspection change](../testing/M2/property-runtime-owner.md#approved-active-runtime-inspection-change),
the [December 16 backend run](../testing/M2/property-runtime-owner.md#december-16-backend-result)
passed one actual quota change, durable outcome, restoration and guest/host
teardown on disposable FreeBSD 15.1/amd64. The five-minute launch limit remains.
The [retained-history storage gate](../testing/M2/retained-policy-native-history.md)
passed on FreeBSD/amd64 15.1 and 14.5 using native storage facilities and
supplied policy, physical-use and boot facts. The fixed-root history refusal
fixture passed on both releases with synthetic job histories, as recorded in
its [manifest](../testing/M2/retained-policy-root-history-manifest.json).
The broader #305 startup gate remains open.
The [December 23 campaign](../testing/M2/retained-policy-december.md) passed
the 15.1 storage publication suite on source `27565dc`, then stopped when the
15.1 fixed-root owner lifecycle child timed out. The failed guest's internal
cleanup is unverified. The remaining lifecycle suite and 14.5 were not run.
The [adopted fixture limits](../testing/M2/retained-policy-december.md#adopted-single-policy-fixture-decision)
allow the single-policy clean lifecycle a longer overall test envelope while
retaining the existing operation limits and controls. Its earlier [15.1 run](../testing/M2/retained-policy-december.md#corrected-owner-fixture-result)
passed all six policy parents, then failed the retained ZFS case. Guest cleanup
is unverified and 14.5 was not run. These results do not change the historical
failure or enable storage writes.
The [retained close diagnostic](../testing/M2/retained-policy-december.md#adopted-retained-close-diagnostic)
records whether the intended fault occurred and reports bounded comparisons
if the journal check fails. It is test-only. Portable checks do not establish
native recovery. The [December 24 owner suite](../testing/M2/retained-policy-december.md#december-24-owner-suite-result)
passed all ten parents and 580 controls on the current 15.1/amd64 target.
Other startup suites and broader recovery acceptance remain open.
The [later 15.1 qualification campaign](../testing/M2/retained-policy-december.md#december-24-startup-qualification-after-merge)
passed the fixed-root history and storage publication suites on merged source
`bd3883a`. The two-policy UFS lifecycle passed, but ZFS startup returned a
deadline error before producing an owner. Its guest's final state and cleanup
remain unverified. The failed lifecycle and broader recovery gate remain open.
The [adopted two-policy deadline diagnostic](../testing/M2/retained-policy-december.md#proposed-diagnostic-for-the-two-policy-startup-deadline)
captures bounded return attribution in the original test child when startup
returns a deadline error. On [FreeBSD 15.1](../testing/M2/retained-policy-december.md#december-24-zfs-deadline-result),
activation reached its own 90-second limit during final inspection after
publication. The two-policy ZFS lifecycle remains unqualified.
The [adopted system-use timing diagnostic](../testing/M2/retained-policy-december.md#adopted-system-use-timing-diagnostic)
records bounded timings from existing collection, pass and read boundaries in
the test fixture. The [15.1 timing run](../testing/M2/retained-policy-december.md#december-24-system-use-timing-result)
measured 782 system-use reads before activation expired during a backing
recheck. The ZFS lifecycle and recovery gate remain open.
The [adopted backing-probe timing diagnostic](../testing/M2/retained-policy-december.md#adopted-backing-probe-timing-diagnostic)
records bounded durations for the existing backing reads in the test fixture.
The [15.1 backing run](../testing/M2/retained-policy-december.md#december-24-backing-probe-timing-result)
reached the same activation deadline on UFS restart during a ledger version
check. The suite stopped before the ZFS lifecycle. Neither lifecycle is
qualified on this candidate.
The [adopted ZFS lifecycle diagnostic](../testing/M2/retained-policy-december.md#adopted-zfs-lifecycle-diagnostic)
retains the facts and both review parents and observes the ZFS lifecycle.
The [isolated 15.1 run](../testing/M2/retained-policy-december.md#december-24-isolated-zfs-result)
exhausted activation during the first ZFS startup's final ledger version
check. Restart was unattempted. Full lifecycle qualification remains open.
The [adopted version-command timing diagnostic](../testing/M2/retained-policy-december.md#adopted-version-command-timing-diagnostic)
measures guarded version calls in the tagged fixture. The
[15.1 result](../testing/M2/retained-policy-december.md#december-24-version-command-result)
attributes 44.721 seconds of activation to waiting on 99 version commands.
First ZFS startup timed out again. Restart and native recovery remain unverified.
The [adopted version stdout timing diagnostic](../testing/M2/retained-policy-december.md#adopted-version-stdout-timing-diagnostic)
records bounded stdout timing relative to observed exit in the tagged fixture.
In the [15.1 stdout run](../testing/M2/retained-policy-december.md#december-24-version-stdout-result)
the first ZFS cycle completed. Restart exhausted activation during a pool
GUID read. Full lifecycle and recovery qualification remain open.
The [adopted guarded-command CPU diagnostic](../testing/M2/retained-policy-december.md#adopted-guarded-command-cpu-diagnostic)
compares elapsed and accounted CPU times in the tagged fixture.
The [15.1 CPU run](../testing/M2/retained-policy-december.md#december-24-guarded-command-cpu-result)
completed both ZFS cycles and all 214 diagnostic controls. The intermittent
timeout remains unexplained. The UFS lifecycle was excluded and full
qualification remains open.
The [version freshness source review](../research/M2/policy-version-freshness.md)
approves no optimization or acceptance change.
The [adopted property and provider timing extension](../testing/M2/retained-policy-december.md#adopted-property-and-provider-timing-extension)
adds bounded test-fixture observations. The
[15.1 run](../testing/M2/retained-policy-december.md#december-24-property-and-provider-timing-result)
exhausted activation on first ZFS startup. The 132 activation version reads
took 56.591 seconds. Restart and full lifecycle qualification remain open.
The [FreeBSD version component source review](../research/M2/freebsd-version-components.md)
identifies installed-kernel work for measurement. It provides no per-component
times, optimization approval or qualification change.
The standalone [`version-components` diagnostic](../testing/local-qualification.md#freebsd-version-component-diagnostic)
uses one pinned FreeBSD 15.1-p3 amd64 guest with one CPU and no attached test
disks. It records a guarded reference and four balanced rounds of version
projections. The [December 25 result](../research/M2/freebsd-version-components.md#december-25-results)
measured a mean 375.6 ms increase when adding `-k` to `-ru`. The guest
and supervisor checks passed. The extended diagnostic verifies the loader
selection, release and file hashes around four pairs of guarded image
searches and installed-kernel version checks within the existing 90 seconds.
The [December 26 search result](../research/M2/freebsd-version-components.md#december-26-kernel-search-results)
shows that guarded `what -qs` took 86.9% as long as `freebsd-version -k`.
The approved extension adds 18 guarded searches over three fully written,
equal-sized synthetic guest files with the marker at three offsets. It checks
their contents and removal, and retains the 90-second bound for all 43 calls.
The [synthetic comparison](../research/M2/freebsd-version-components.md#december-26-synthetic-scan-results)
measured 372.3 ms more CPU per call on average at the kernel marker
offset than at byte zero. All 43 calls and cleanup passed.
The [block-search source review](../research/M2/what-block-search.md) finds
stable byte-stream matching feasible. Production equivalence remains unproven.
The standalone [`what-differential` fixture](../testing/local-qualification.md#fixture-only-what-differential)
compares guarded raw bytes and quiet misses against pinned `what -qs` on
synthetic files and the installed image in a disposable one-CPU FreeBSD
15.1-p3 amd64 guest. [All 31 comparisons passed](../testing/M2/retained-policy-what-differential-manifest.json),
including four quiet misses and one oversized line withheld.
A [separate paired comparison](../research/M2/what-block-search.md#paired-results-on-december-26)
repeated those checks and timed 32 commands. The block fixture averaged
48.5 ms less elapsed time and 48.2 ms less CPU on the installed image.
The early-marker control indicated higher startup costs for the block
fixture. A [read size comparison](../research/M2/what-block-search.md#read-size-results-on-december-26)
repeated the 31 checks and timed 64 commands. Mean installed system CPU
fell from 216.9 ms at 1 KiB to 62.2 ms at 16 KiB and 37.6 ms at 64 KiB.
These results establish no lifecycle savings.
The [tuple comparison source review](../research/M2/version-tuple-comparison.md)
led to a [separate guest comparison](../research/M2/version-tuple-comparison.md#three-way-results).
The installed `freebsd-version -kru` averaged 351.1 ms elapsed, the
unchanged private control 349.8 ms and the guarded 64 KiB candidate
118.8 ms. All 21 tuples matched in the disposable 15.1-p3 guest.
The candidate checks producer failures more strictly and accepts only
the pinned default kernel path.
The diagnostic does not change the startup deadline, freshness requirements
or native acceptance.
The [fixture-only ZFS startup comparison](../testing/local-qualification.md#fixture-only-zfs-startup-version-comparison)
is designed to run the installed command first and the guarded candidate only
after a complete reference in a separate disposable FreeBSD 15.1/amd64 guest.
It checks independent collector routing and private-file custody during first
startup and restart. Native execution requires separate authorization. No ZFS
comparison result or lifecycle qualification is claimed from the fixture source.
The [history evidence reader](../testing/local-qualification.md) checks each
parent's results in order and requires the host cleanup marker after guest
success. A portable fixture checks that [supervisor cleanup](../testing/local-qualification.md#teardown)
removes registered test binaries after interruption. These host checks add no
native qualification and leave prior receipts unchanged.
The [portable cancellation tests](../testing/M2/retained-policy-cancellation.md)
cover six cancellation boundaries without adding native qualification.
The [startup action-sequence test](../testing/M2/retained-policy-cancellation.md#action-sequences)
checks transfer and retirement with synthetic callbacks. It covers sequential calls only.
Retained-state recovery and used-owner
retirement remain open. Configured storage-control
remains empty-only and unregistered. Operator writes remain disabled.

The [original-owner root-identity correction](../testing/M2/execution-root-identity.md)
requires real and effective UID 0 at existing fixed commissioning/startup owner
boundaries and the fresh-activation guard. Portable supplied-identity regressions
cover refusal, retirement and release; they do not qualify actual kernel identity
changes, retained descriptors or any storage-control command.

## Agent Temper review scope

The [local review contract](../engineering/local-review.md#scope-reconciliation-for-424)
defines finite metadata and externally reviewed exact-source validation-tooling
routes. Source preparation does not establish their required transition checks,
actual client model routing, kernel custody or full product qualification. Actual
source-bound results and unresolved gates belong to
[the adoption issue](https://github.com/gonz0w/horvium/issues/424). Portable checks
may use a permitted unprivileged POSIX development host after exact effects
inspection under the lasting October 31 policy; Horvium runtime and target-specific
native acceptance remain FreeBSD with existing both-release gates. The
[#433 repair](https://github.com/gonz0w/horvium/issues/433) binds the reviewed
#434 policy/bundle/role bytes with one explicit aggregate admission. Policy edits
remain conservative without an exact external tooling binding; every covered
byte change requires reviewed readmission. Direct source regressions do not
establish the exact candidate-venv gate or actual OwnedProcess behavior.

## Advisory standards reference — 2026-10-18

[Shared development guidance](../standards/README.md) is pinned to `7a99fb2e6855d9f73752b182118637d9e79dc03c`
with exact adopted prose hashes. This documentation-only reference changes no
runtime, dependency, UI asset, CI execution, review/merge policy or support
claim. Existing native/manual/stability/security gates remain separate.

**No production support is claimed.** Architecture targets and observed
validation are separate. Refresh exact versions in each active research manifest.

The [dashboard runner integration](../testing/dashboards/runner-integration.md)
connects clean signed candidate preparation, owned transfer/launch, independent
original fixture/control files and full guest/host teardown. The performance main
entry now requires that complete original context; generic shell/transcript paths
remain denied. Portable/synthetic tests and cross-builds are implementation evidence
only. [Assembled native qualification](../testing/dashboards/native-resource-qualification.md)
executed a signed reviewed candidate on pinned FreeBSD 15.1. The actual resource
suite failed large-mode latency and native/projection pool/Overview predicates;
14.5 is explicitly skipped for that failed candidate. Original host teardown and
pinned artifact preservation passed; complete guest/strict/both-release resource
acceptance did not. The portable fallback correction preserves original failure
reasons without upgrading historical receipts. Browser, recovery and broader
acceptance remain open. Runtime writes stay disabled; all historical manifests
retain their source boundaries.

The [second release security proposal](../roadmap/v2-security.md) and
[deployment security guide](../security/deployment-security.md) are planning only.
No hardened image, host firewall profile, encrypted replication, additional
authentication/confinement control or compromise/recovery guarantee is qualified
by these documents. Existing package-first distribution and M1-M6 gates remain;
M7 image boot/install/update/recovery and each new security boundary need their
own source-bound evidence before support claims.

The [uPlot dashboard roadmap](../roadmap/dashboards.md) is planned direction only.
No uPlot asset is introduced or qualified by this documentation. Native metrics,
history, browser accessibility, chart performance and drill-down evidence remain
required before those views gain compatibility claims; current evidence is unchanged.
The [Overview/Capacity packet](../design/dashboards/PRD.md) and
[public fact inventory](../design/dashboards/inventory.md) were adopted via PR 349; adoption is not qualification.
The first [pool-page comparison slice](../testing/dashboards/pool-capacity.md)
adds bounded current-observation SVG presentation. The [dataset Used slice](../testing/dashboards/dataset-capacity.md)
adds page-local comparisons without summing overlapping accounting or implying
quota headroom; its exact table and JSON remain unchanged. The [Overview slice](../testing/dashboards/overview-capacity.md)
composes one same-generation bounded pool page, with explicit intervening eviction
and exact-value fallback. This additional cached read needs fresh resource evidence
before qualified Overview acceptance. The [resource Test Design supplement](../design/dashboards/resource-qualification.md)
was adopted in PR 357. The [portable request-driver slice](../testing/dashboards/resource-request-driver.md)
implements scheduling, bounded response reads and per-case timing accounting in
test-only code. Its original receipt is portable only; the [HTML-predicate slice](../testing/dashboards/resource-html-predicates.md)
validates actual portable console pages against declared inventory. The [offline receipt validator](../testing/dashboards/resource-receipt-validator.md)
adds strict candidate/release/workload accounting with synthetic transcript tests.
The [prepared workload/receipt adapter](../testing/dashboards/workload-receipt-adapter.md)
binds those portable components and retains actual body sizes and strict phase JSON.
The [native fixture bindings](../testing/dashboards/native-fixture-bindings.md) now use
the prepared five-case workload in all four test-only modes. The existing performance
generic entry points remain denied; the integrated host path requires complete
independent receipts and maintainer review before native qualification. The
[per-mode measurement record slice](../testing/dashboards/resource-measurement-records.md)
binds actual warm-up, separate displayed CPU counters, individual RSS peaks and
complete phase observations in test-only fixtures. No native execution or fresh
resource measurements are claimed. Historical receipts and support claims are unchanged. Dashboard browser/accessibility,
fresh native service/performance, uPlot behavior and identity-bound history remain
unqualified. Inspected upstream hashes
and compressed input sizes in [ADR 0010](../adr/0010-progressive-dashboard-charts.md)
are provenance only; no runtime asset, new native result or support claim follows.

The accepted [property runtime recovery/launch contract](../milestones/M2/property-runtime.md)
defines the remaining path to an assembled writer on the two pinned disposable
FreeBSD targets. No mechanism, runtime behavior, support target or new native
result is qualified by design acceptance in PR 105. The
[executor recovery spike](../research/M2/executor-recovery.md) passed seventeen
actual cases and reboot/readback on both disposable targets, using the same
prebuilt executable. Its [manifest](../testing/M2/executor-recovery-manifest.json)
records research observations and teardown only: guard-first death left original
descendants alive after singleton reacquisition. Active property-command/kernel
interruption and a runtime recovery mechanism remain unqualified. All historical
evidence remains bound to its actual source; startup clearance, shared global launch, root dispatch,
independent workers and explicit hold resolution still need implementation and
their listed gates. The accepted
[recovery mechanism](../milestones/M2/property-recovery-mechanism.md) uses native
boot identity, reaper supervision and an independent journal. Journal/provisioning
and startup/restore behavior remain unqualified. The [private supervisor prerequisite](../testing/M2/property-supervisor.md)
passed 42 focused cases across five parents on each disposable FreeBSD/amd64 target
(15.1-RELEASE-p3 and 14.5-RELEASE), using the same signed-source executable. Raw boot
identity, clock independence, original pipe exchange, nested/escaped containment,
death ordering, retained controls and actual reboot/preservation passed with verified
teardown. Its [manifest](../testing/M2/property-supervisor-manifest.json) retains four
unqualified attempts. The runtime remains denied; other architectures and production
resource/client/recovery behavior are not qualified by these fixtures.

The [journal record/census core](../testing/M2/execution-journal.md) adds portable
fixed-depth JSON, separate pending domains, strict successor checks and bounded
exact-byte census framing. It uses the standard library and existing catalog
rules. No native journal file, filesystem binding, startup clearance or executor
is qualified by these portable checks. Existing native manifests retain their
original source; journal durability/restore/owner gates remain open.

The [native census consumer](../testing/M2/native-execution-census.md) joins the
portable digest to the original leased ledger reader. All 38 census/fifteen new
ACL controls and the affected state safety corpus passed on disposable
FreeBSD/amd64 15.1 (ZFS) and 14.5 (UFS without softupdates), using the same
prebuilt executable. See its [manifest](../testing/M2/native-execution-census-manifest.json)
for actual executed sources, the unqualified stub/baseline and verified teardown.
Supplied binding digests are metadata, never proof of persistent native identity or
independent restore scope. No journal file, restart or launch authority is added.

The [private native journal persistence prerequisite](../testing/M2/execution-journal-persistence.md)
requires a pre-existing journal lock and preserves original file publication
receipts. All 67 store/74 process-death assertions and the affected state corpus
passed on both disposable FreeBSD/amd64 targets using the same final binary, with
verified UFS/ZFS backing and teardown. The [manifest](../testing/M2/execution-journal-persistence-manifest.json)
retains unqualified attempts, original sources and final portable checks
(148 tooling tests, eleven race packages and 52 bounded fuzz targets).
Reopening grants observation only;
synthetic bindings and durable bytes cannot establish startup or launch authority.
Existing file formats and public ledger opening behavior remain unchanged.

The [binding/object prerequisite](../testing/M2/execution-bindings.md) defines private
UFS on-disk ID/ZFS GUID framing and a FreeBSD protected-object observer. Native
object and UFS remount gates passed on both disposable FreeBSD/amd64 targets,
using the same signed-source binary. All 76 selected parents and verified teardown
passed; fresh portable review passed 150 tooling tests, eleven race packages and
52 bounded fuzz targets. Its [manifest](../testing/M2/execution-bindings-manifest.json)
retains failed attempts and original source. Supplied backing facts are metadata: native persistent
backing discovery, system/owned-pool exclusion, independent restore scope and
commissioning/startup/global ownership remain unimplemented. No runtime writer,
new platform support or restore clearance follows from these private hashes.

The [persistent backing collector](../testing/M2/persistent-backing.md) adds private
fixed guarded UFS/ZFS projections with repeated native descriptor/mount
correspondence. Both disposable FreeBSD/amd64 targets passed 30 identity/safety
and six filesystem/device/directory teardown controls. The final runner removed
all owned executables, keys, images and processes. Fresh local review passed 153
tooling tests, eleven race packages and 53 bounded fuzz targets; see the
[manifest](../testing/M2/persistent-backing-manifest.json). It grants no original lease,
commissioning, system/owned-pool exclusion, independent restore or runtime
authority; existing historical observations retain their original sources.

M2 [configured property client](../testing/M2/property-dial.md) adds trusted socket
policy and one original dial/operation deadline. Three portable parents/seventeen
children, all 104 transport cases on disposable FreeBSD 15.1 and 14.5, baseline/136
tooling tests, eleven race packages and all 49 bounded fuzz targets passed with
verified teardown; see the [manifest](../testing/M2/property-dial-manifest.json).
Runtime consumers, root session/backend authority and writes remain disabled.

M2 [private root property listener](../testing/M2/property-listener.md) joins
safe root socket ownership, original admission and separate worker accounting.
Six portable parents/four children, all 92 transport cases on disposable FreeBSD
15.1 and 14.5, baseline/135 tooling tests, eleven race packages and 49 bounded fuzz
targets passed with verified teardown; see the
[manifest](../testing/M2/property-listener-manifest.json). All typed operations remain
denied; no backend, runtime consumer or native storage write is registered.

M2 [session-bound property client](../testing/M2/property-client.md) adds private
original-session phase checks around a kernel-authenticated one-operation client.
Five portable parents/nineteen children, all 74 transport cases on disposable
FreeBSD 15.1 and 14.5, baseline/134 tooling tests, eleven race packages and 49
bounded fuzz targets passed with verified teardown; see the
[manifest](../testing/M2/property-client-manifest.json). Native authenticated runtime/
backend acceptance remains separate; fixture callbacks qualify client phase cuts.

M2 [admitted property exchange](../testing/M2/property-admitted.md) composes the
original admission lease and typed peer. Both disposable FreeBSD 15.1 and 14.5
passed all 60 transport cases. Four portable behavioral parents, baseline/133
tooling tests, 11 race packages and 49 bounded fuzz targets passed with verified
teardown; see the [manifest](../testing/M2/property-admitted-manifest.json).
No runtime worker, session/backend authority or native write is registered.

M2 [bounded property connection admission](../testing/M2/property-connections.md)
passed eight portable behavioral parents/twelve children, baseline/132 tooling
tests, eight affected race packages and fourteen bounded fuzz targets with verified
teardown. Helper tests compiled for FreeBSD without execution; actual FreeBSD
admission/assembly remains unqualified. It grants no kernel/session/storage
authority or worker/native quiescence. See the
[manifest](../testing/M2/property-connections-manifest.json); existing peer/exchange
evidence retains its source.

M2 [owned property exchange](../testing/M2/property-exchange.md) passed actual
kernel UID, single-operation phase, cancellation/deadline and terminal EOF checks
on disposable FreeBSD 15.1 and 14.5. All 44 peer/exchange cases, baseline/132
tooling tests, 11 race packages and 49 bounded fuzz targets passed with verified
teardown; see the [manifest](../testing/M2/property-exchange-manifest.json).
Synthetic reply fixtures prove transport behavior, without durable admission or
native storage.

M2 [bounded property replies](../testing/M2/property-replies.md) define strict
version-2 review/admission/refusal views without private intent/session metadata.
Existing durable schemas remain unchanged; no runtime/native exchange or job
admission is enabled. Twelve behavioral parents/36 children, baseline/131 tooling
tests, focused race/fuzz and unexecuted FreeBSD compilation passed. Golden fixture
regressions preserve existing durable bytes; see the
[manifest](../testing/M2/property-replies-manifest.json).

M2 [typed property requests](../testing/M2/property-requests.md) add bounded,
strict version-2 review/submission codecs and shared literal intent validation.
These portable prerequisites do not enable the inventory runtime, prove native
exchange, enroll a pool or authorize a job. Five behavioral parents/61 children,
baseline/131 tooling tests, focused race/fuzz and unexecuted FreeBSD compilation
passed. See the [manifest](../testing/M2/property-requests-manifest.json).

M2 [native action-peer binding](../testing/M2/action-peer.md) requires actual
kernel UID negotiation/lifetime evidence on both disposable targets. Private
factories remain unregistered; runtime operations and full recovery/global launch
are unavailable. No hardware or deployment support follows from this boundary.
Signed source `4222e8f098114df8942fb4843f7e683ae9068ee7` passed all eighteen native
cases on both pinned releases using one checksummed executable, four portable
parents/nine children, baseline/131 tooling tests, all 11 race packages and
46 fuzz targets. Actual kernel UID, lifetime, EOF/extra-data and owned teardown
were verified; see the [manifest](../testing/M2/action-peer-manifest.json).

M2 [application-context negotiation](../testing/M2/action-negotiation.md) is an
unregistered portable codec/application prerequisite. Separate version-2 hello/ready
frames enforce 512-byte bounds, strict schemas and original session correlation;
negotiation grants no mutation permission. Existing helper server/client remain
version-1 inventory only. Native peer/socket facilities, metadata, collectors,
controls and fixtures stay unchanged. Actual negotiated kernel peer binding,
recovery/global launch and typed operations remain open; no hardware or runtime
support is added. Signed source `e449b8c005f2f4635f471305a6e2cf8ab11a1100` passed twelve parents/57
children, baseline/125 tooling tests, eight race packages and twelve bounded fuzz
targets in 67.911 seconds. Both changed packages compiled for FreeBSD without
execution; artifacts were removed. All 68 historical manifests and existing
Go/tooling inputs are unchanged; all owned sessions stopped with verified teardown.
See the [manifest](../testing/M2/action-negotiation-manifest.json).

M2 [live session authority](../testing/M2/session-authority.md) is a portable
application prerequisite: original authenticated POST/CSRF binding, opaque context,
logout/expiry/civil-clock retirement and no idle renewal. Existing read wrappers
keep their return behavior and mint no action authority. No runtime route or
root/kernel-peer/recovery/global clearance is added. Signed source
`3ddd368e747ae36813c009cdd10f6aa097cf41d7` passed nine new parents/51 children,
baseline/125 tooling tests, eight affected race packages and all eleven selected
fuzz targets in 72.839 seconds. FreeBSD/amd64 compilation passed without
execution; its artifact was removed. Review supervisors and every lab session
stopped with verified teardown. Native facilities, shared tools, all 67 historical
M2 manifests and 448 protected existing inputs retain actual bytes/sources; see
the [manifest](../testing/M2/session-authority-manifest.json). Runtime storage
writes remain disabled.

M2 [private native property backend](../testing/M2/property-native-backend.md)
connects the original coordinator/state lease to one fixed native property step
and independently witnessed exact durable outcomes. Public observers retain false
eligibility; private worker eligibility requires external trusted clearance,
currently supplied only by fixtures. Signed source `649a60b1b6a28f5c791f1d1332e44362d05a98ab` passed
focused portable review (125 tooling tests, nine race packages, all 38 selected
fuzz targets) and both complete disposable native pool suites. Each retained every
prior executed PASS name and passed all twelve new backend cases plus their
backing/preservation/teardown groups. Exact native quota/source, durable applying
before effect, honest lost-acknowledgement states and no replay were verified.
Owned artifacts/guests/supervisors stopped with base/runtime preservation; see the
[manifest](../testing/M2/property-native-backend-manifest.json). The first 15.1
attempt remains unqualified after exceeding the original claim context; new
scenarios now use separate serial 135-second fixtures, preserving old deadlines.
Actual authentication/recovery/global clearance, runtime
writes, hold release, hardware support and M2 acceptance remain open. Metadata
transactions, backing rules, shared tools and historical manifests are unchanged.

M2 [original coordinator authority](../testing/M2/property-execution-authority.md)
adds mandatory original-backend binding, exact retained plan/admission checks and
shared launch-authority retirement. This changes portable orchestration only;
FreeBSD adapters, metadata transactions, fixtures, shared tools and historical
native manifests retain their actual sources. Signed source
`68a6cf6e1794d258be31c42a7b7913574fec7311` passed nine new parents/41 children,
ten retained handoff parents, baseline/125 tooling tests, nine race packages and
all 38 selected fuzz targets in 212.450 seconds. FreeBSD compilation passed
without execution; its artifact was removed. Both supervisors and lab status
verified teardown; see the
[manifest](../testing/M2/property-execution-authority-manifest.json).
Session context is not authentication, and no native eligibility, full backend,
recovery/global launch clearance, runtime writer or support claim is added.

M2 [original-claim control binding](../testing/M2/property-claim-control.md) adds
root-only exact applying acknowledgement verification and a private fixed-control
binding to the same claim's independent native source. Both pinned releases passed
all nineteen new state and six nested native control cases, retaining every old
state/pool/claim/control gate and exact quota-source/sentinel/metadata preservation.
State evidence retains signed source `277afb1ef7e139d61ae930a720f064e92dc5ed86`;
the fixture-only restoration correction and fresh pool evidence use
`d5ca26c6a814b63eb88057623a33fb70cbc901d3`, with unchanged state inputs. The
initial pool failure remains unqualified/source-bound. Focused portable review
passed 125 tooling tests, nine race packages and 38 bounded fuzz targets, with
complete guest/supervisor teardown. See the
[manifest](../testing/M2/property-claim-control-manifest.json). Observers retain
false eligibility; complete backend live session/recovery/global clearance remains
open and runtime writes stay disabled. No hardware or production support follows.

M2 [original-claim successor metadata](../testing/M2/property-claim-successor.md)
permits exact observing/reconciliation/success appends only after an acknowledgement
by the original root claim. Stored/raw-published bytes cannot reconstruct that
lineage. It changes no backing rules or native eligibility and releases no holds.
Both portable and native state qualification passed at signed source
`7af2f1cda24179f4e9f8ceebc4a20503dc6c9c25`: 18 lineage cases, 125 tooling tests,
9 affected race packages, 38 bounded fuzz targets and all 38 new native children
on both pinned targets, retaining every old state gate and complete teardown. See the
[manifest](../testing/M2/property-claim-successor-manifest.json). Existing native
pool sources, claim readiness/readers and shared tools remain unchanged; prior
evidence keeps its actual sources. Runtime storage writes remain disabled.

M2 worker publication uncertainty propagates to the original property coordinator.
Failed, lost or mismatched applying/observing/outcome acknowledgements deny later
admissions and issued-worker launches; read-only review remains available.
The storage change affects portable orchestration only. Native implementations,
fixtures and historical manifests are unchanged, so their evidence retains
its actual sources. An accompanying shared Git-fixture test fix disables detached
automatic maintenance only in disposable repositories and requires full portable
review; it changes no operator Git settings. No native suite rerun or support claim follows. See the
[handoff contract](../testing/M2/property-handoff.md#worker-publication-uncertainty)
and [qualification record](../testing/M2/property-handoff-uncertainty-manifest.json).
Signed source `3bb8e871fb3324d894d04c56e0ea95600f325703` passed 20 new cases,
the previous handoff tests, 124 tooling tests, 9 affected race packages and all
38 selected fuzz targets. FreeBSD/amd64 compilation passed without execution;
the artifact was removed and lab status verified no active/unverified sessions.
The combined fixture repair passed fresh full portable review at signed source
`cdc6fd34bbf41a3a4885abd44e04047a14b01d9e`: 125 tooling tests, all 11 race
packages, all 44 bounded fuzz targets and verified supervisor/lab teardown.
Storage code remains identical to the earlier focused/cross-compiled source.

M2 [original claim applying acknowledgement](../testing/M2/property-claim-applying.md)
adds metadata publication only on the original root lease. The existing supported
ZFS/UFS-without-softupdates metadata rules stay unchanged; no native eligibility,
root backend, runtime storage write or support claim follows. Both disposable
state releases, all 23 new children, actual UID denial and complete teardown are
passed at signed source `80f3588a89abcf8484f45da06f37eca18bcfa6dd`, retaining every historical state
assertion. Focused portable review passed 124 tooling tests, 9 race packages and
38 bounded fuzz targets. Identical native artifacts and complete teardown were
verified; all 61 prior manifests and shared selectors/checkers/publishers remain
byte-identical. Pool evidence retains its original source. See the
[manifest](../testing/M2/property-claim-applying-manifest.json).

M2 [native claim fixture isolation](../testing/M2/property-claim-fixtures.md)
retains every historical collector case while allocating an eight-minute aggregate
lab-fixture budget and an independent 135-second claim fixture. Individual production
observer/command limits remain unchanged. Both parents and all eight claim children
are mandatory in the shared checker. Both pinned releases passed every old gate,
all eight children and complete teardown at signed source `03b7dce3f70ea13d972febba8702536785c78fb0`.
Fresh full portable review passed 124 tooling tests, 11 race packages and 44 bounded
fuzz targets; identical native artifacts ran serially. Product code and all 60 prior
manifests remain byte-identical. See the [manifest](../testing/M2/property-claim-fixtures-manifest.json).
Runtime eligibility and production support remain unchanged.

M2 [claim-bound native observation](../testing/M2/property-claim-source.md)
connects the original root claim to fresh native property/provider/system/backing
checks. Signed source `aa0794996733706c47cce45ad6e0aad3f4155d28` passed baseline/122 tooling
tests, nine affected race packages and all 38 selected fuzz targets. Both state
releases passed all 819 historical controls and 19 claim children with actual
metadata readers and synthetic physical inputs. Eight actual native claim cases
passed in both 15.1 pool attempts, but the enclosing five-minute parents timed
out during old cases. That original manifest remains partial; the separate
fixture qualification above completes both pool gates without relabeling it. All owned teardown
passed; unrelated VM workloads remain untouched. The 59 historical manifests and
shared tools remain unchanged. See the [manifest](../testing/M2/property-claim-source-manifest.json).
No eligibility, runtime writer, recovery clearance or production support follows.

M2 [fresh root submission state claim](../testing/M2/property-live-state.md)
adds bounded original-lease post-sync provenance and a read-only own-job exception.
Signed source `fe56955fcc2b1803bfa6bf61685b336f8716b420` passed baseline/122 tooling tests,
nine affected race packages and all 37 selected fuzz targets. Both pinned native
releases passed all 19 new cases and every historical 819 state/backing,
67-parent/1,876-codec gate, using identical checksum-bound artifacts with full
teardown. Positive readiness uses synthetic policy/physical system-use inputs;
actual kernel metadata proof does not qualify full native eligibility, recovery
clearance, operator writes or a support claim. Superseded attempts remain
unqualified, all shared tools and 58 prior manifests remain unchanged and Actions
remain disabled. See the [manifest](../testing/M2/property-live-state-manifest.json).

M2 [original admission execution handoff](../testing/M2/property-handoff.md)
transfers one freshly acknowledged volatile admission through its original
coordinator/backend and checks the exact fresh queued record before applying.
Signed source `01af1c83f2deb4e1c492aaee1098344b3def8dcc` passed the mandatory baseline,
122 tooling tests, eight new behavioral parents, 9 affected race packages and
all 36 selected fuzz targets, including handoff action fuzzing. FreeBSD tests
cross-compiled without execution; the artifact was removed. All 57 historical
M2 manifests and 418 retained implementation/tool/fixture paths were byte-identical,
and complete owned-process teardown passed. See the
[manifest](../testing/M2/property-handoff-manifest.json). No native adapter,
eligibility promotion, operator writer, scheduling/recovery authority or support
claim is added.

M2 [private native property control](../testing/M2/property-control.md) adds a
fixed typed property-set prerequisite with fresh applying/GUID binding and
conservative guard acknowledgement. Signed source `6ef01cb5fbd3f3015a6fc8c9a5a8ccc4302031aa`
passed focused portable review (122 tooling tests, eight affected race packages,
all nine selected fuzz targets) and both native releases. Each retained all 88
assertions and old subgroups and passed eleven control children plus both guard
children. Actual quota/refquota/no-limit/compression effects retained applying
metadata; drift/expiry/kernel UID denials and same-group/escaped descendant
waiting passed. Both use an owned mounted ZFS child for metadata, independent
of the guest root filesystem; UFS softupdates publication remains refused.
All property/source/GUID/metadata/mountpoint/pool/provider/sentinel/process/base/
runtime teardown passed; see the [manifest](../testing/M2/property-control-manifest.json).
The operator-stopped initial attempt remains unqualified with separate cleanup
evidence. No root backend, runtime eligibility, operator writes or recovery
authority is added.

M2 [property execution sequence](../testing/M2/property-execution.md) adds a
one-attempt trusted-worker contract with exact durability acknowledgements and
conservative reconciliation holds. Signed source `cceb615b82aedc98d4e93fb1cdb90545b05916ea`
passed baseline/122 tooling tests, ten new behavioral groups, nine affected race
packages and all 34 selected fuzz targets. FreeBSD tests cross-compiled, were not
executed and the artifact was removed; all owned processes stopped. See the
[manifest](../testing/M2/property-execution-manifest.json). No native backend,
global scheduler, restored authority or operator writes are supplied.

M2 [repaired-checksum findings](../testing/M2/checksum-findings.md) add a
GUID-targeted disposable mirror read-corruption fixture with actual member
counters, distinct scan completion/error facts, content checks and exact handler/
storage teardown. Signed source `8078e1d0c694a0384b5183ae33ea95fddc6a45fb` passed
focused baseline/122 tooling tests and command-package race checks; both releases
passed all eight new cases plus original status/assessment/health/scan checks,
with identical independently rebuilt binaries and verified handler/storage/VM/
process/base/runtime teardown. See the
[manifest](../testing/M2/checksum-findings-manifest.json). Unrecoverable errors, native
executor/recovery, protocol continuity and hardware/client support remain open.

M2 [native scrub-state observations](../testing/M2/scan-lifecycle-observations.md)
add an eight-case fixture for real running/pause/resume/cancel/completion facts
with restored disposable-guest kernel control and unchanged product code/gates.
Signed source `728e980a8b21755c9b87f33e48405f096bb03b24` passed focused review
(baseline/122 tooling tests and command-package race checks) and all eight new
scan cases on both releases, retaining six health/fifteen assessment cases and 21
original assertions. Independently rebuilt binaries matched and all control/storage/
process/base/runtime teardown passed; see the
[manifest](../testing/M2/scan-lifecycle-observations-manifest.json). Advancing
progress, faults, attributed lifecycle
and hardware/client/scale acceptance remain open.

M2 [pool health and scan observation](../testing/M2/pool-health.md) adds bounded
read-only pool/import/release binding, paired topology/error facts and typed
legacy scrub/resilver status. Signed source `ab2685cdffcb6aa06d14b356b1df6f2787143300` passed
122 tooling tests, 9 affected race packages and 33 bounded fuzz targets. Both
pinned releases passed six health children, fifteen assessment cases and all 21
original status assertions with identical binaries and verified teardown; see the
[manifest](../testing/M2/pool-health-manifest.json). Full scan formats, actual
progress/pause/cancellation/error injection,
attributed jobs and commercial/hardware support remain unqualified.

M2 [foreground property-job assessment](../testing/M2/property-assessment-diagnostic.md)
connects the accepted source to OS-root command selection and bounded output with
explicit retained holds and false executor/recovery verification. Focused portable
review passed at signed source `b8d078d0097ae47f2e9d5f9b035fccbd2f144e9c`:
baseline checks, 122 tooling tests and command-package race checks. Both FreeBSD
releases passed all 21 old status assertions and fifteen new command cases, with
identical independently rebuilt binaries, verified preservation and complete
teardown. See the
[manifest](../testing/M2/property-assessment-diagnostic-manifest.json), which
retains the first unqualified fixture-timestamp attempt. No runtime writer,
recovery resolution, authenticated management transport or new hardware/client
support is added.

M2 [root-leased native assessment](../testing/M2/native-property-assessment.md) joins
complete protected ledger reads to independently collected current root policy and
native property facts. Focused portable review passed at signed source
`b3e5007efbf0c134f149a21538c0b186c8c9d1e6`. Both FreeBSD 15.1 and 14.5 passed
all seventeen source cases, eleven postcondition cases, eight
retained-assessment cases and 88 existing assertions with complete preservation
and teardown; independently rebuilt test binaries matched exactly.
See the [manifest](../testing/M2/native-property-assessment-manifest.json), which
retains the two earlier unqualified deadline attempts and fixture correction. No
schema, runtime command, write eligibility, executor attribution, recovery
resolution, reservation release, durable outcome or hardware support is added.

M2 [retained property-job assessment](../testing/M2/property-assessment.md) joins
fresh baseline/expected-effect comparisons to unchanged durable history and restart
status. Focused portable review passed at signed source
`2ddc0bb971af47ac6d21f0898deb374cf94ef0d5`; both releases passed all eight mandatory
assessment cases, eleven postcondition subtests and 88 existing assertions with
complete teardown. Original 15.1 source `81517c35a7ad68125ebd2241c6ec89e932d6e7e8`
and corrected 14.5 source ran the exact same independently rebuilt binary; the
portable-only naming/fixture correction leaves product/native fixture bytes intact.
See the [manifest](../testing/M2/property-assessment-manifest.json). Encoded histories
are test metadata, not native execution/persistence/recovery qualification. It adds
no schema, command, executor attribution, recovery clearance, durable outcome,
hardware/scale support or runtime write authority.

M2 [reviewed enrollment publication](../testing/M2/enrollment-publication.md) adds
one-attempt root metadata publication through the original lease and unchanged
sync/rename engine. Both releases passed
all 819 state/backing assertions at source `656e4220a4040669c09bce29311e2fdd74d62992`.
Corrected source `0a1f4041fc4cf18ae0919428e303dd2140e63d48` passed both 88-case
actual native pool suites and complete portable review; its rebuilt state binary
exactly matches the executed state binary. Root ZFS real-input first/successor
publication and owned non-softupdates UFS synthetic-input metadata controls passed;
actual softupdates UFS refused and preserved absent-first/explicit-previous records.
See the [manifest](../testing/M2/enrollment-publication-manifest.json). All teardown
passed. No native executor, runtime enrollment command, restored-state clearance,
hardware/scale support or write eligibility follows.

M2 [native enrollment source](../testing/M2/native-enrollment-source.md) composes
explicit root selections, fixed pool/provider/system collectors and sealed root
state checks. Signed source
`d13f4ba489cd659b87f81f2746830aaa3a94bfef` passed all 84 focused assertions on
FreeBSD 15.1 and 14.5, complete portable review and teardown. Root ZFS permitted
successor review/independent fresh revalidation; softupdates UFS refused with zero
review and preserved records. Zero-binding refresh is a denial control, not a
successful native refresh. See the
[manifest](../testing/M2/native-enrollment-source-manifest.json). First enrollment
through this source, separate system mounts/non-softupdates UFS success, runtime
publication and hardware/scale remain unqualified; success stays ineligible.

M2 [root enrollment state binding](../testing/M2/property-enrollment-state.md)
requires the held root lease, explicit first/exact predecessor, complete metadata/
backing baseline, projected capacity and retained job holds. Fresh validation is
read-only. Actual ZFS/non-softupdates UFS backing is required. Signed source
`9329f795185df1a823247d8cba917357d7e614fe` passed all 76 focused assertions on both targets,
complete portable review and teardown. Actual root-backed ZFS permitted first/
successor binding and unrelated-record drift checks; softupdates UFS returned zero
binding and preserved-record denial. Separate system mounts/non-softupdates UFS
success remain unqualified here; see the
[manifest](../testing/M2/property-enrollment-state-manifest.json). No runtime publication,
restored-state/executor or hardware/scale support follows.

M2 [explicit enrollment review](../testing/M2/property-enrollment-review.md)
requires individually selected root scopes/members and complete fresh native/system
correspondence in a bounded immutable five-minute review. No schema migration,
provisioner or write eligibility is added. Signed source `8f6f0cef7f4321b56f37ae99f05c50696c8cc319`
passed all 64 focused assertions on both native targets, complete portable review
and full owned teardown; see the
[manifest](../testing/M2/property-enrollment-review-manifest.json). Hardware/populated
scale support and full runtime enrollment/recovery remain unclaimed.

M2 [property store readiness](../testing/M2/property-store-readiness.md) requires
complete private policy/job records, actual qualified system backing and retained
recovery holds in a separate composed observer. ZFS or non-softupdates UFS system
mounts are the initial capability policy; arbitrary separate data mounts refuse.
Signed source `231b8f0f2c250fcbfc900d95d17ed94de6a24cbb` passed all 56 focused
assertions on both declared native targets, complete portable review and teardown.
Actual root-backed ZFS success and softupdates UFS denial passed; separate
system mounts/non-softupdates UFS success were not exercised here. See the
[manifest](../testing/M2/property-store-readiness-manifest.json). No restored-state,
executor or write eligibility claim follows.

M2 [explicit member enrollment](../testing/M2/property-member-enrollment.md) adds
version 2 ownership member baselines and requires exact native correspondence.
Version 1 bytes and reads remain compatible, but legacy records fail complete
property safety enrollment; older code refuses version 2. Native reader/catalog
and backing-gated publication passed all 46 assertions on both declared targets
at signed source `b95f60c873020f632674a2302acb1a4a3a6ca646`, with full portable
review and teardown. Actual ZFS publication and softupdates UFS unchanged-record
denial passed; see the
[manifest](../testing/M2/property-member-enrollment-manifest.json). No runtime enrollment
provisioner, eligibility, production or hardware support follows.

M2 [native provider binding](../testing/M2/property-provider-binding.md) adds
independent direct-DISK serial/geometry and existing-pool attachment checks for every pool leaf.
The unused-device classifier still refuses ZFS consumers.
The composed safety path requires them and keeps eligibility false. Signed source
`1b6fef0cc54f304a88badffabeb5929ce7edd6d6` passed all 37 assertions on both
native targets, the baseline/112 tooling tests, all 11 race packages and 35 fuzz
targets with full teardown. See the
[execution manifest](../testing/M2/property-provider-binding-manifest.json).
No root enrollment, runtime writes or hardware support follows.

M2 [native system exclusions](../testing/M2/property-system-exclusions.md) collect
fixed all-pool/mount/swap/GEOM projections and reject system backing or conflicts
in the property safety path. Eligibility stays false. Signed source
`c0f26eeef6e09e955f1edeb8d6fe15c59481b3cb` passed all 32 direct-disk/md assertions
on both targets (ZFS/UFS system backing), the baseline/111 tooling tests,
all 11 race packages and 33 fuzz targets with full teardown and unchanged snapshot
disks; see the [execution manifest](../testing/M2/property-system-exclusions-manifest.json).
No full provider enrollment, runtime mutation or production/hardware support follows.

M2 [root policy/native binding](../testing/M2/property-policy-binding.md) connects
the held private ownership reader to the bounded native collector, refusing
policy/native scope drift while keeping eligibility false. Signed source
`cd1991c6a1cb36375f0fca7e7dd90228338390cc` passed all 22 assertions on both native
targets, the baseline/109 tooling tests, all 11 race packages and 31 fuzz targets
with full teardown; see the [execution manifest](../testing/M2/property-policy-binding-manifest.json).
No runtime write, system/device clearance, atomic admission or production support follows.

M2 [native property observation collection](../testing/M2/native-property-collection.md)
joins fixed guarded FreeBSD projections and rejects ordinary drift across two
complete passes. All 16 assertions passed on both pinned FreeBSD targets at signed
source `57ac9dde8c87db90d6cda26c28e0f3ee55ea408e`, with baseline/109 tooling tests,
all 11 portable race packages/30 fuzz targets and full teardown; see the
[execution manifest](../testing/M2/native-property-collection-manifest.json).
Successful observation retains zero
write eligibility; hardware/root/system/device/policy and runtime mutation gates
remain open. The focused lab fixture uses owned md mirror devices only.

M2 [property review/submission integration](../testing/M2/property-coordinator.md)
adds portable bounded plan ownership and one metadata publication attempt through
a trusted backend interface. Portable baseline/storage race/all 21 fuzz targets
and an unexecuted FreeBSD cross-build passed at signed source
`a8868fa61bb60b80d3b83378a4f0e964e13e8028`; see the
[execution manifest](../testing/M2/property-coordinator-manifest.json). No implemented native
policy/eligibility backend, kernel-authorized mutation transport or runtime writer
consumes it; prior native manifests remain bound to their actual sources.

| Area | Target | Evidence/status |
|---|---|---|
| Runtime | FreeBSD 15 only; current pinned target 15.1/amd64 | Native reader/helper/cache/admin fixture tests passed; foreground runtime/console/CLI owned-fixture tests passed on both releases under the earlier target policy; full NAS runtime pending |
| Architecture | amd64 first candidate; other FreeBSD architectures as validated | Hardware-neutral design, no universal support claim |
| Storage | ZFS pools/datasets on supported direct-access devices | Observed by M1; M2 ownership/creation/property/maintenance contracts approved in PR 20; no M2 product mutation evidence |
| File clients | macOS and Linux/BSD first; SMB/NFS/SFTP as designed in M3 | [SMB client matrix](../milestones/M3/TDD.md#fixture-and-client-matrix) covers Finder and Linux first. BSD remains required for broader acceptance. Versions and actual tests pending. |
| M3 identity preflight | Portable synthetic SMB-T02/T09 subset | [Grant review](../milestones/M3/EDD.md#portable-identity-comparison) checks credential and ACL bindings, bidirectional membership and retirement history for UID, SID and every GID. After provider callbacks it revalidates borrowed roster and history rows, rejecting membership, retirement and reference drift even without revision changes while accepting equivalent row reordering. The reviewed history revision and normalized file, ACL and restorable reference states bind ACL samples, withdrawal and permanent removal. Synthetic limits are 64 groups, 256 bytes per name and 66 history rows. These supplied observations cannot detect change-and-restore or replacement of the caller's slice headers. Trusted acquisition, freshness, native collection, durable history, revocation and real client qualification remain pending. |
| M3 identifier quarantine inventory | Private portable synthetic SMB-T02/T03/T07/T08/T09 subset | [Inventory](../milestones/M3/EDD.md#portable-identity-comparison) checks scoped assignments and file, ACL and restorable references for the grantee and authenticated nonmember through applicable access, withdrawal and admission, including consistent shared-GID object tokens within each observation. Each inventory permits 66 assignments and 4096 rows per source at one revision. The journal retains grantee reference presence without object tokens. Live acquisition, durable registry, ID release and native qualification remain pending. |
| M3 permission planner | Private portable synthetic SMB-T02 subset | [Planner](../milestones/M3/EDD.md#portable-identity-comparison) previews a grant or unchanged root ACL for one explicitly matched user, group and enrolled empty filesystem. It rejects partial or unexpected rights and requires a matching fresh plan before use. Independent supplied postconditions must match the reviewed scope and the expected ACL generation change. It performs no ACL write or native/client operation. Trusted acquisition and real native and client access and denial remain pending under #150. |
| M3 effective ACL comparison | Private portable synthetic SMB-T02/T03/T04/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) rebuilds rights from 108 supplied normalized decisions across four principals for the root and projected directories and files. Assignment, membership, profile, location and ACL generation remain bound through preparation, confirmation, rotation, recovery and removal. Ordinary and successor access also bind the run. Existing objects carry separate dedicated-group decisions. Native ACE translation, real probes and native/client qualification remain pending. |
| M3 permission workflow | Private portable synthetic SMB-T02 subset | [Workflow](../milestones/M3/EDD.md#portable-identity-comparison) binds one expiring review to intent, actor and authorization revision, rechecks before a conditional supplied rights change, and requires independent confirmation and completion acknowledgement. Uncertain outcomes block work and permit read-only inspection without replay. Production authorization, durable records, reservations, trusted collection, ACL writes and native/client qualification remain pending under #150. |
| M3 permission journal | Private portable synthetic SMB-T02 subset | [Journal](../milestones/M3/EDD.md#portable-identity-comparison) records a bounded operation sequence and supports restart inspection using a supplied byte store and independently pinned head. It requires explicit commissioning and refuses missing, stale, malformed or foreign records. Production persistence, fencing, retained history, trusted acquisition, authorization, ACL writes and native/client qualification remain pending under #150. |
| M3 journal publication | Private portable synthetic SMB-T02/T08/T09 subset | [Publication contract](../milestones/M3/EDD.md#portable-identity-comparison) validates bounded canonical transitions using a supplied exclusive fenced directory and independently pinned installation and head. It stages and conditionally installs a record with sync, readback and head acknowledgement. Failures retire the owner, and ambiguous installations remain for reconciliation. In-memory fixtures do not establish real files, production persistence or fencing, service effects or native/client qualification. |
| M3 local account selection | Private portable synthetic SMB-T02/T09 subset | [Selection integration](../milestones/M3/EDD.md#portable-identity-comparison) matches exact names and an enrolled target to a qualified binding. Preparation, populated access, recovery and catalog audit bind complete membership, mappings and active bindings through final admission. Restart does not recover approval or volatile inventory. Native acquisition and qualification remain pending under #150. |
| M3 established access verification | Private portable synthetic SMB-T02/T03/T04/T07/T08/T09 subset | [Verification](../milestones/M3/EDD.md#portable-identity-comparison) binds the completed operation and selected target to fresh supplied grant and access checks. Populated checks require an independently pinned complete tree inventory. An empty filesystem permits a grant-only recheck. Trusted acquisition and native/client behavior remain unqualified. |
| M3 SMB3 session evidence | Private portable synthetic SMB-T02/T03/T04/T06/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) corroborates supplied client and server sessions and authentication refusals across access, cutover and optional outage checks with independently pinned profiles and clean credential contexts. It performs no real probes and does not qualify native or client behavior. |
| M3 effective SMB session identity | Private portable synthetic SMB-T02/T03/T06/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) matches supplied server identity and canonical effective groups for authorized file-user sessions and authenticated nonmember denial to reviewed local bindings. Actual acquisition and native/client behavior remain unqualified. |
| M3 access denial comparison | Private portable synthetic SMB-T02/T03/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks the existing 24 supplied attempts plus supplementary paired administrator and cutover retired-credential denials, alongside unchanged supplied fingerprints. Real client access and denial remain unqualified. |
| M3 authorized exchange comparison | Private portable synthetic SMB-T02/T03/T04/T07/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied ordered file exchanges in both directions between two synthetic client contexts, including exact client and server lengths and digests. It performs no actual probes or writes and does not qualify clients. |
| M3 nested-directory comparison | Private portable synthetic SMB-T02/T03/T04/T07/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied two-level directory creation, peer rename, file exchange and bottom-up removal for each client. It performs no actual file operations and does not qualify clients. |
| M3 synthetic SMB names | Private portable synthetic comparison | [Checks](../milestones/M3/EDD.md#portable-identity-comparison) use `strings.EqualFold` for scoped sibling uniqueness and test fixture names against the pinned inventory. They do not establish Samba normalization or native behavior. |
| M3 peer visibility | Private portable synthetic SMB-T03/T04/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks fresh supplied peer observations for 32 file and 12 directory steps across ordinary and nested exchanges. It performs no real probes and does not qualify clients. |
| M3 contention comparison | Private portable synthetic SMB-T02/T03/T04/T06/T07/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks eight supplied trials across both authorized roles, byte ranges, deny-write opens and release paths, including fresh client and complete server ownership and request state at each step. Trusted acquisition and freshness remain required, and native/client behavior remains unqualified. |
| M3 write visibility comparison | Private portable synthetic SMB-T02/T03/T04/T06/T07/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied server size and modification time against client reads at independently measured precision, including stability and advances across spaced writes. Native and #151 behavior remain unqualified. |
| M3 grantee isolation comparison | Private portable synthetic SMB-T02/T04/T07/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks paired client and server observations for 64 refusal attempts across both verified file-user sessions and requires unchanged synthetic controls. It performs no actual probes or writes and does not qualify clients. |
| M3 permanent withdrawal workflow | Private portable synthetic SMB-T04/T08/T09 subset | [Workflow](../milestones/M3/EDD.md#portable-identity-comparison) binds a completed named grant, fresh specific authorization, original handle and six-object baseline to conditional removal intent and ordered supplied withdrawal observations. Version 2 `removing` and `removed` records block replay and regrant after reopening, while version 1 remains unchanged. Retain records for compatible recovery on rollback. Production persistence, actual service effects, native behavior and real client denial remain pending under #150. |
| M3 removal access comparison | Private portable synthetic SMB-T02/T03/T04/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks paired client and server observations for each denial and corroborated SMB3 login outcomes after retirement, restart and ACL removal, alongside preservation and unrelated-service evidence. Historical records do not prove these checks, and real service and client behavior remain unqualified. |
| M3 removal recovery comparison | Private portable synthetic SMB-T02/T03/T04/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks independently supplied fresh denial, ACL and six-object permission evidence against original controls during recovery, separately from the blocked historical disposition. Missing or invalid proof reports possible exposure. Native and client behavior remain unqualified. |
| M3 removal identity comparison | Private portable synthetic SMB-T02/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied complete membership and mappings, fresh quarantine and privilege evidence through final removal and recovery, including after rotation. Uncertainty blocks completion or warns of possible exposure. Native and client behavior remain unqualified. |
| M3 credential rotation workflow | Private portable synthetic SMB-T02/T08/T09 subset | [Workflow](../milestones/M3/EDD.md#portable-identity-comparison) binds fresh authority and an original handle to ordered withdrawal through restart, followed by newer same-account SMB metadata and a fresh grant with unchanged ACL. Terminal publication rechecks withdrawal and final borrowed evidence and lifecycle before reporting success. Drift after an acknowledged write retains the historical record and holds for reconciliation without replay. Version 3 `rotating` blocks replay and regrant. `rotated` requires current checks under the new operation and permits later rotation or removal. Prior formats remain unchanged. Retain records for compatible recovery on rollback. Secrets, real service and ACL effects, production persistence, native behavior and real client denial remain outside this synthetic scope. |
| M3 rotation cutover comparison | Private portable synthetic SMB-T02/T03/T04/T06/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) requires an independently approved tree digest, old-handle corroboration and complete successor access evidence before recording rotation. Borrowed baseline trees are checked across preview callbacks and separate pre-intent and post-intent trees through final publication. Failure after intent remains uncertain. Historical records do not prove these checks, and actual service and client behavior remain unqualified. |
| M3 identity operator review | Private portable synthetic SMB-T01/T02/T08/T09 subset | [Review](../milestones/M3/EDD.md#portable-identity-comparison) provides a bounded before-and-after summary and session disruption for preparation, rotation and removal, with owner-bound confirmation tied to a supplied live administrative session and action authority. First-use preview reserves the journal before confirmation. Public interfaces, M1 write authority, #151 configuration, service effects, durable storage and native/client qualification remain pending. |
| M3 shared identity reservations | Private portable synthetic SMB-T01/T02/T08 subset | [Reservation owner](../milestones/M3/EDD.md#portable-identity-comparison) atomically reserves the commissioned installation, service, filesystem and identity keys before directory opening, and holds them for the operator lifetime. Reviewed groups are checked against other active dedicated-group claims, and ordinary shared groups require exact name, GID and generation. Explicit release refuses pending, uncertain, suspended or unresolved work and stale heads. External complete inventory and fencing remain required. |
| M3 ACL target isolation | Private portable synthetic SMB-T02/T07/T08 subset | [Reservation](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied mount IDs and canonical root paths across active installations, rejecting reused mount IDs and overlapping paths across distinct filesystems. External alias resolution, complete mount and export inventory, and process fencing remain required. |
| M3 identity startup admission | Private portable synthetic SMB-T01/T02/T07/T08 subset | [Startup](../milestones/M3/EDD.md#portable-identity-comparison) reserves a supplied complete catalog before reading, validates all journals before reconciliation and requires fresh heads and catalog confirmation before admission. Failure admits no partial set and retains published suspensions. Actual catalog completeness, restart fencing, production and native/client qualification remain pending. |
| M3 live owner recheck | Private portable synthetic SMB-T02/T04/T07/T08 subset | [Recheck](../milestones/M3/EDD.md#portable-identity-comparison) reconciles the complete active set against a supplied pinned catalog while excluding opens and locking operators. Reports are all-or-nothing, and protective holds survive late failures. External fencing, freshness and trusted acquisition remain required. |
| M3 identity restart reconciliation | Private portable synthetic SMB-T02/T07/T08/T09 subset | [Reconciliation](../milestones/M3/EDD.md#portable-identity-comparison) separates historical operation status from fresh identity and ACL observations. If the completed grant has changed or cannot be verified, the workflow cancels pending review and conditionally records a version 5 `suspended` hold without automatic clearance. Versions 1–4 remain readable without migration. Retain newer holds on rollback with a compatible reader. Actual containment, #151 behavior, production persistence, authorization and native/client qualification remain pending. |
| M3 interrupted-change inspection | Private portable synthetic SMB-T02/T03/T04/T07/T08/T09 subset | [Inspection](../milestones/M3/EDD.md#portable-identity-comparison) compares supplied grantee and independent nonmember identity, mapping, history, privilege, ACL, six-object permissions and complete tree evidence for interrupted rotation or removal. Containment and terminal removal also recheck original and fresh identity inventories through final admission. Findings remain blocked with possible exposure and do not authorize replay. Native/client behavior remains unqualified. |
| M3 suspension diagnostics | Private portable synthetic SMB-T02/T03/T04/T07/T08 subset | [Diagnostics](../milestones/M3/EDD.md#portable-identity-comparison) record a closed first-failed-check code for new holds and distinguish historical failure from live findings and verified access runs. Legacy suspended reasons are unavailable. No extra probes, real effects or public interface are added. |
| M3 containment inspection | Private portable synthetic SMB-T01/T02/T03/T04/T07/T08/T09 subset | [Inspection](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied two-account identity, ACL, six-object permissions, target, tree, session, handle and paired client/isolation-boundary evidence under recovery authority. A successful run retains the suspended diagnosis, blocked status and possible exposure. Actual containment and native/client behavior remain unqualified. |
| M3 interrupted containment inspection | Private portable synthetic SMB-T02/T03/T04/T07/T08/T09 subset | [Inspection](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied original and fresh six-object permissions against a preserved tree through interrupted rotation and removal. Findings remain blocked with possible exposure. Actual containment and native/client behavior remain unqualified. |
| M3 catalog containment inspection | Private portable synthetic SMB-T02/T07/T08/T09 subset | [Inspection](../milestones/M3/EDD.md#portable-identity-comparison) checks eligible active and released holds without reopening under complete pinned history admission. Reports are all-or-nothing, and consumed runs survive late failure. Possible exposure remains even on a match. Native and client behavior remain unqualified. |
| M3 catalog access audit | Private portable synthetic SMB-T02/T07/T08/T09 subset | [Audit](../milestones/M3/EDD.md#portable-identity-comparison) reports supplied access and hold evidence across active and released installations without routine reconciliation. It warns on unverified grants without publishing suspension and withholds all reports and history advances on drift. Native and client behavior remain unqualified. |
| M3 recovery access verification | Private portable synthetic SMB-T02/T04/T07/T08 subset | [Reconciliation](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied fresh access evidence for populated grants during recovery and startup, including rotated grants, then rechecks the grant and head. Unverifiable grants suspend without automatic clearance. Run numbers increase within one live operator, while freshness across restart remains trusted. Real logins, probes, native acquisition and client qualification remain pending. |
| M3 continuity comparison | Private portable synthetic SMB-T02/T03/T04/T06/T07/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks independently requested supplied access, identity, ACL, isolation, exchange and lock observations across management and helper outages and restarts. Ordinary access checks alone make no outage claim. No actual outage or service action is performed, and native/client behavior remains unqualified. |
| M3 permission history | Private portable synthetic SMB-T02/T08/T09 subset | [History](../milestones/M3/EDD.md#portable-identity-comparison) projects authorized records from initial state through the current pinned head under a live reserved operator, with independent ordered digest pins and bounded input. Incomplete, stale or unauthorized reads disclose no partial result. Actual retention, custody, freshness and fencing remain trusted. |
| M3 history admission | Private portable synthetic SMB-T02/T07/T08 subset | [Admission](../milestones/M3/EDD.md#portable-identity-comparison) verifies supplied retained histories at startup, release, later opens and live reconciliation for an owner commissioned for that check. It retains scope, prefix and consumed numbers within the live owner across release, refusing rollback and reuse. Held and released installations share a 256 limit without eviction. Completeness, freshness, fencing, custody and process-loss recovery remain external. |
| M3 catalog history view | Private portable synthetic SMB-T02/T07/T08 subset | [View](../milestones/M3/EDD.md#portable-identity-comparison) returns detached histories for all active and released installations under a history-commissioned owner. Successful reads retain verified prefixes without reactivation, and failures disclose no partial result or checkpoint advance. Native, process-loss and #151 behavior remain unqualified. |
| M3 restoration conflict assessment | Private portable synthetic SMB-T02/T07/T08 subset | [Assessment](../milestones/M3/EDD.md#portable-identity-comparison) compares supplied active and released catalog scopes and reports bounded conflict categories without peer identities or paths. It does not reactivate installations or guarantee restart success. Native and #151 behavior remain unqualified. |
| M3 catalog readiness assessment | Private portable synthetic SMB-T02/T07/T08 subset | [Assessment](../milestones/M3/EDD.md#portable-identity-comparison) compares supplied identity and ACL observations for the complete active catalog before reserving operations. Unverified results identify a bounded first-failed comparison without asserting a root cause. Differing failed checks disclose no result. It grants no action authority or access proof, and native/client behavior remains unqualified. |
| M3 full-catalog readiness | Private portable synthetic SMB-T02/T07/T08 subset | [Assessment](../milestones/M3/EDD.md#portable-identity-comparison) extends readiness to active and released installations, refusing conflicting stored catalogs before identity collection and withholding rows and prefix advances on drift. It does not reactivate installations or guarantee restart success. Native and #151 behavior remain unqualified. |
| M3 restoration preflight | Private portable synthetic SMB-T02/T07/T08 subset | [Preflight](../milestones/M3/EDD.md#portable-identity-comparison) combines supplied history, conflict, capacity and readiness findings across active and released installations. Any stored conflict leaves readiness unassessed catalog-wide. It grants no action authority or restart guarantee, and native and #151 behavior remain unqualified. |
| M3 atomic catalog reopening | Private portable synthetic SMB-T02/T07/T08 subset | [Reopening](../milestones/M3/EDD.md#portable-identity-comparison) admits all released installations in process under a history-commissioned owner, preserving existing reviews, counters, reservations and holds. Failure causes no partial admission or prefix advance. Native and #151 behavior remain unqualified. |
| M3 selective catalog restoration | Private portable synthetic SMB-T02/T07/T08 subset | [Restoration](../milestones/M3/EDD.md#portable-identity-comparison) validates a selected nonempty set of released installations against the complete catalog and returns newly opened operators with detached readiness. Failure causes no partial openings or prefix advance. Native and #151 behavior remain unqualified. |
| M3 atomic catalog release | Private portable synthetic SMB-T02/T07/T08 subset | [Release](../milestones/M3/EDD.md#portable-identity-comparison) retires a selected nonempty set of exact active operators in process after catalog and history checks. It preserves unselected reviews and existing releases, with no partial retirement or prefix advance on failure. Native and #151 behavior remain unqualified. |
| M3 action history guard | Private portable synthetic SMB-T02/T07/T08/T09 subset | [Guard](../milestones/M3/EDD.md#portable-identity-comparison) verifies retained history, count and cumulative byte capacity, and each acknowledged append around preparation, rotation and removal for history-commissioned owners. Insufficient capacity refuses without publication or a broken-history hold. External capacity, custody, freshness and fencing remain required. |
| M3 catalog history capacity | Private portable synthetic SMB-T02/T07/T08 subset | [View](../milestones/M3/EDD.md#portable-identity-comparison) reports remaining records, bytes and conservative whole-record capacity for active and released installations. It grants no authority and makes no free-disk claim. Native and #151 behavior remain unqualified. |
| M3 public identity records | Portable synthetic SMB-T02/T03/T07/T08/T09 subset | [Public-record comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied FreeBSD 15.1 passwd and group identity across preparation, readiness, access, outage, rotation and removal alongside independent grantee and nonmember lookups. Preview digests are transient. Native acquisition, freshness and real client access and denial remain unqualified. |
| M3 effective identity lookup | Private in-memory synthetic SMB-T02/T08 subset | [Lookup comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks bidirectional mappings, enabled file-only eligibility, account and active SMB-only credential generations, and the complete effective group set at grant review and rechecks including replacement. Active credential eligibility, reviewed credential and service epoch remain bound across preparation, access, recovery admission and rotation and removal callbacks until deliberate withdrawal. Both group lookup directions match each reviewed assignment generation. An order-independent SHA-256 digest binds the primary GID and the complete GID-sorted set of group names, GIDs and assignment generations to ACL, withdrawal and removal evidence. Stale evidence fails even with an unchanged membership revision. A refreshed service epoch cannot validate an old credential. Production lookup, trusted acquisition and freshness, credential separation in practice, native behavior and real client access and denial remain pending under #150. |
| M3 Samba mapping inventory | Private portable synthetic SMB-T02/T08/T09 subset | [Inventory](../milestones/M3/EDD.md#portable-identity-comparison) compares complete supplied local mappings with separate active credential metadata, each bounded to 256 rows, and rechecks the ordered snapshot around callbacks. Nonsecret synthetic labels are unique within a snapshot and establish no continuity across observations. Actual credential policy, queries, enforcement and native qualification remain pending. |
| M3 mapping retirement | Private portable synthetic SMB-T02/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied mappings and active metadata through withdrawal and restart, then final removal or an approved successor. Unrelated mappings and metadata remain unchanged. Failure after intent remains uncertain. Real queries, service effects and native qualification remain pending. |
| M3 privilege projection | Private synthetic SMB-T02 subset | [Privilege comparison](../milestones/M3/EDD.md#portable-identity-comparison) requires complete revisioned decisions for the UID, SID and all reviewed GIDs around identity lookup and binds them to rechecks and samples. Trusted role acquisition, enforcement, credentials, host and runtime behavior, native and real client access and denial remain pending under #150. |
| M3 role resolution | Private portable synthetic SMB-T02/T03/T07/T08/T09 subset | [Resolution](../milestones/M3/EDD.md#portable-identity-comparison) combines supplied complete direct decisions with versioned nested roles, rejecting administrative privilege and ambiguous graphs. Grantee and independent nonmember graphs must also agree on shared authorization at one revision. Each inventory permits up to 66 principals, 256 roles and 4096 assignments. Actual role policy, acquisition, enforcement, credentials and native qualification remain pending. |
| M3 credential separation | Portable synthetic SMB-T02 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) is separate from grant eligibility. It compares four unordered supplied server-side results, requiring correct own-service principals with distinct synthetic sessions and explicit cross-service authentication refusals in both directions without session or principal. Results bind one run, current file identity and credential generation, service epoch, privilege revision, and independent management instance and credential generation. The four results bind the same reviewed sample scope used for ACL evidence. Actor and credential labels are distinct. Missing, duplicate, mixed-run or stale results, guest access, transport errors and reused sessions fail. The full grant is rechecked once and observations must remain stable during callbacks, while equivalent reordering is accepted. No secrets, authentication implementation, host, client or service operations are involved. Real separation, trusted acquisition, freshness and native and real client access and denial remain pending under #150. |
| M3 paired management separation | Private portable synthetic comparison | [Evidence](../milestones/M3/EDD.md#portable-identity-comparison) pairs supplied management client/server results with reciprocal SMB refusals through access, cutover, removal and recovery. It performs no real logins and does not qualify native or client behavior. |
| M3 identity snapshot reader | Portable synthetic SMB-T02/T08 subset | [Snapshot reader](../milestones/M3/EDD.md#portable-identity-comparison) compares bounded supplied memory-backed reader pairs around effective resolution and binds revisions across review and rechecks. Host reads, path authority, production acquisition, freshness, native behavior and real client access and denial remain pending. Paired reads cannot guarantee detection of change-and-restore or stale providers. |
| M3 credential lifecycle | Private in-memory synthetic SMB-T02/T08/T09 subset | [Lifecycle contract](../milestones/M3/EDD.md#portable-identity-comparison) blocks eligibility on withdrawal and binds the supplied handle, sessions, account credential, service epoch, supplied sample scope and reviewed file digest to ordered explicit denial with zero returned and committed bytes and unchanged digest before and after restart and after removal. Another fixture or filesystem is rejected even with matching file ID and bytes. Removal requires the exact original handle scope. Ambiguity blocks replacement. Trusted first assignment, persistence, actual withdrawal and denial, ACL retirement, real credentials, native and client qualification remain pending. |
| M3 withdrawal activity | Private portable synthetic SMB-T02/T03/T04/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) checks supplied old-credential activity, both-account identity and filesystem preservation across withdrawal stages. Missing or inconsistent evidence leaves the outcome uncertain. Complete inventory, freshness and fencing remain external, and native behavior remains unqualified. |
| M3 inheritance comparison | Portable synthetic SMB-T01/T02/T04/T09 subset | [Six-object comparison](../milestones/M3/TDD.md#cases-and-observable-results) binds six ACL samples to the reviewed public identity revision and the supplied mount identity and generation, held root ID and generation, and canonical absolute non-root UTF-8 path and generation. The synthetic path excludes controls and is bounded to 4096 bytes. Missing bindings, same-ID root replacement, parent-generation mismatch and drift across grant, inheritance, stricter-file and removal rechecks are rejected. Bounded value copies of the six supplied samples are compared across grant callbacks, rejecting changes including substitution with another valid object. Equivalent sample and denial reordering is accepted. Change-and-restore and replacement of caller slice headers cannot be detected. It checks parent links, ownership, inherited group rights and explicit allowed and denied operation masks for grantees, guest and outsider. The normalized `renameChild` decision covers renaming within a directory independently of create and remove. Root and inherited directories require grantee allowance and guest and outsider denials. Missing, conflicting or misplaced decisions, including on files, fail. Generations track object identity independently of content changes. These in-memory observations map no native ACL bit and perform no real rename, client or service operation. Trusted acquisition, path resolution, symlink and mount safety, native ACL interpretation, collection and real client access and denial remain pending. |
| M3 ACL profile comparison | Portable synthetic SMB-T02/T04 subset | [Profile contract](../milestones/M3/EDD.md#portable-identity-comparison) compares observed and independent expected profiles with exact `nfsv4` type, nonzero revision and opaque labels for mode handling and inheritance. Each label contains 1–64 lowercase ASCII letters, digits, hyphens or underscores. Absent, malformed or mismatched evidence fails. The profile binds grant rechecks, ACL observations, withdrawal and permanent removal. Independent qualification and effective rights remain mandatory. This selects or maps no native values and does not qualify a native profile. Trusted acquisition and real native and client access and denial remain pending under #150. |
| M3 ACL target eligibility | Portable synthetic SMB-T01/T02 subset | [Target contract](../milestones/M3/EDD.md#portable-identity-comparison) compares a separate nonzero revisioned enrollment with complete supplied first-use and current observations of the same pool, filesystem and ACL location including generations. It requires a dedicated writable ZFS data child, an inaccessible underlying mountpoint and an empty first-use observation. Initial preparation stays empty. Established use can contain data only with the same reviewed identity. Stage changes require a fresh grant. Enrollment revision and stage bind grant, ACL, withdrawal and removal evidence. These inputs do not establish real enrollment, mount or path safety, prior-use authority, native behavior or client access and denial. Trusted acquisition and real qualification remain pending under #150. |
| M3 overlap comparison | Portable synthetic SMB-T01/T02/T07/T08/T09 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) uses complete supplied mount and other-export inventories, bounded to 256 rows each, and binds their revision and order-independent digest across access, outage, withdrawal and recovery stages. It rejects conflicting mounts, overlapping exports and contradictory backing. Real collection, alias resolution, mount safety and native/client behavior remain pending. |
| M3 stricter-file comparison | Private in-memory synthetic SMB-T02/T03/T04/T07/T08 subset | [Comparison](../milestones/M3/EDD.md#portable-identity-comparison) requires a valid inheritance fixture, a matching control read and explicit filesystem denials for a restricted sibling. Each denial matches an independently reviewed sibling name, which also binds the preserved inventory at access and rotation. Fresh paired client/server evidence covers both file-user sessions and held and fresh sessions during optional outage steps. Trusted acquisition, freshness, native ACL interpretation and real client access and denial remain pending. |
| M3 permanent removal comparison | Private synthetic SMB-T04/T08/T09 subset | [Removal contract](../milestones/M3/EDD.md#portable-identity-comparison) checks denial after restart and removal, full root denial including `renameChild` bound to the reviewed public identity revision, unchanged descendant object ACL decisions and all six object generations, with exact original handle scope at removal. Terminal publication rechecks withdrawal and final borrowed evidence and lifecycle before reporting success. Drift after an acknowledged write retains the historical record and holds for reconciliation without replay. An altered baseline across grant callbacks is rejected and existing withdrawal reconciliation remains. Descendant reachability remains unverified. No ACL mutation, credential replacement or ID release. Native and client acceptance remain pending under #150. |
| M3 removal preservation inventory | Private portable synthetic SMB-T02/T08/T09 subset | [Inventory](../milestones/M3/EDD.md#portable-identity-comparison) compares a complete supplied rooted tree of up to 4096 objects across removal, pinned by an order-independent digest and cross-checked against samples and withdrawn handles. Borrowed baseline trees are checked across preview callbacks and separate pre-intent and post-intent trees through final publication. Descendants remain unchanged and the root ACL is checked separately. Native traversal, acquisition, service effects and qualification remain pending. |
| Backup peer | Compatible ZFS receiver over authenticated SSH | Planned; feature negotiation and restoration pending |
| Management | Go 1.27.1 / HTMX 2.0.11; Safari/macOS and Firefox/Linux first | Read-only semantic console and authenticated CLI implemented in accepted slice 5; Firefox fixture evidence below; Safari/manual acceptance pending |
| Distribution | FreeBSD port/package, then image | Packaging plan only; not in official Ports |
| Small hardware | 16 GB MicroServer Gen8 / four 3 TB SATA disks | Reference profile supplied by maintainer, unmeasured |
| Larger hardware | Representative commercial FreeBSD deployments | Synthetic management budgets passed; physical/commercial lab evidence pending |
| Foundation smoke | FreeBSD 15.1 amd64 | Shell/hooks passed; not native NAS evidence |
| Native research | FreeBSD 15.1-RELEASE-p3 / 14.5-RELEASE amd64; Go 1.27.1 | Narrow TSV/GEOM/credential fixture assertions passed; see spike |
| Product discovery reader | Same two observed release/patch levels, Go 1.27.1 amd64 | Actual Go reader/parser and isolated pool fixture passed; see product evidence |
| Product helper | Same two observed release/patch levels, Go 1.27.1 + x/sys v0.48.0 amd64 | Actual kernel UID, socket ownership/lifecycle, admission/timeout and reader-over-transport tests passed |
| Collector/cache | Hardware-neutral Go library; FreeBSD helper integration | Local generation/ownership/concurrency/boundary tests and actual unprivileged native helper outage/recovery passed |
| Administration security | Hardware-neutral auth/config parser; FreeBSD descriptor ownership and loopback HTTP | Local denial/expiry/capacity tests and native credential ownership/atomicity/dropped-UID real HTTP fixtures passed on both releases; UI/CLI and deployable auth pending |
| Console/CLI | Go 1.27.1 with locally embedded HTMX 2.0.11 | Local auth/parity/escaping/strict-query/expiry tests pass; limited in-app browser login/filter/keyboard/refresh/logout and 390-pixel layout verified; actual root-helper/unprivileged foreground runtime/CLI/HTML with owned GUID/property/teardown assertions passed on both releases |
| Runtime lifecycle / budgets | FreeBSD foreground processes; hardware-neutral response admission/logging | Local admission/logging/lifecycle tests pass; actual built-process kill/restart/outage/recovery and independent fixture-only SFTP reads passed on both FreeBSD targets; 100/10,000-row handler diagnostics recorded; synthetic combined RSS/CPU/latency thresholds passed on both targets; later native-reader resource and SMB/NFS continuity fixtures passed as recorded below; full M1 acceptance pending |
| Performance qualification | Checksum-pinned FreeBSD 15.1/14.5 QEMU images; qemu64, two vCPUs, 6144 MiB | Actual suite and evidence validation passed on both targets (run 37218753397); small idle CPU 0.020–0.023%, large p95 66–90 ms and combined RSS 43–44 MiB; later native-reader resource results are recorded separately below; hardware/commercial support remains unqualified |
| Helper denial events | FreeBSD kernel authorization and fixed-schema bounded logging | Local denial/redaction/blocked-sink/cancellation tests and actual dropped-UID, admission recovery and built-helper stderr assertions passed on both targets (run 37221158595); sampled logs and full abuse review remain open |
| Native probe cleanup | FreeBSD 15.1-RELEASE-p3 / 14.5-RELEASE amd64, Go 1.27.1 | Local synchronized regressions and all eight actual executor/collection cases passed on both native targets (run 37225094799); unrelated fixture group survived; abrupt helper SIGKILL and escaped groups remain outside this result |
| Helper crash containment | FreeBSD 15.1-RELEASE-p3 / 14.5-RELEASE, Go 1.27.1, base timeout reaper | Actual executor owner-death and guarded bounds cases passed on both targets (37227688891), including separate-session descendant; PR 13 accepted by maintainer merge; utility hashes recorded; built-helper captured-command death/recovery and native resources additionally passed in 37233391796 and were accepted with PR 14 |
| Native reader resource procedure | Pinned FreeBSD 15.1/14.5 QEMU guests; actual small native collection and test-only 10,000-row TSV projection | Both targets passed native-small/10,000-row projection budgets and integrated captured-command death/recovery (37233391796); small RSS 32.8–36.5 MiB, idle CPU 0.057–0.087%; projection p95 44–82 ms; no hardware/commercial qualification |
| Assembled HTTP abuse | Built FreeBSD root helper/unprivileged runtime over real loopback TCP | Actual denial/flood/slow deadline/admission/recovery/redaction/unchanged-state tests passed on both targets (37230688573); portable connection overflow/recovery/shutdown race checks pass; accepted with PR 14 |
| Independent SMB/NFS continuity | Fresh FreeBSD 15.1/14.5 disposable guests; fixture-only Samba and base NFSv3 TCP | Both protocols passed seven fresh reads through helper/management outages, session restart and full teardown on both targets (37233530125); accepted with PR 16; no external client/ACL/throughput claim |
| Tooling | Python 3.14.7 + checksum-pinned tools on Linux/macOS | See bootstrap status for checks actually run |
| Local qualification tooling | Mac arm64 / QEMU 11.1.1 TCG; disposable FreeBSD 15.1-RELEASE-p3 and 14.5-RELEASE amd64 guests | [Local runner](../testing/local-qualification.md) executed all 51 property assertions on both targets and foundation shell/DCO smoke on 15.1, with base/runtime preservation and owned process/key/image cleanup; see [execution manifest](../testing/local-qualification-manifest.json); [device fixtures](../testing/M2/devices-local-manifest.json) passed all eight assertions and full teardown on both releases; other suites/Linux host through this runner, macOS Firefox and performance equivalence remain unqualified; no new runtime support claim |
| Development teardown | Local macOS foreground process groups | Real descendant/owner-SIGKILL/TERM-escalation/timeout/operator-stop regressions pass; unrelated sentinel survives; leased supervisor used by local guests, review, preview and browser fixture/driver; [executed teardown manifest](../testing/local-teardown-manifest.json) records actual foundation/15.1 success, live QEMU controller SIGKILL cleanup and real preview operator-stop/listener closure; Linux host, detached external applications, supervisor death and host power loss remain outside this result |
| M2 ownership/planning model | Internal Go GUID scopes and immutable property reviews; runtime stays read-only | D1 model accepted in PR 21; scope/impact/expiry/drift/bounds and received-value context; D2 bounded property parser/source/GUID/received-value assertions and teardown passed on both pinned FreeBSD guests (37242881791); see [native projection](../testing/M2/properties.md); D2 identity/type coverage, snapshot/bookmark owner/GUID, replicated GUID, rename/name-reuse, volume refusal and stable enumeration assertions passed on both guests (37244653409); see [identity binding](../testing/M2/identities.md); D2 [filesystem mount/readonly/crypto constraints](../testing/M2/dataset-state.md), identity/source binding, loaded/unloaded refusal, drift and preservation assertions passed on both guests (37246040343); D2 [pool identity/import/policy observations](../testing/M2/pool-state.md), value/source correlation, bootfs/readonly refusal, import-incarnation/review drift, preservation and pool name-reuse assertions passed on both guests (37247751495); accepted in PR 25; D2 [feature observations and exact common profile checks](../testing/M2/features.md), complete 39/47-feature GUID/source binding, read preservation, installed profile/hash, resulting common feature set and feature/version drift passed on both guests (37249224834); accepted in PR 26; [vdev topology/review drift](../testing/M2/topology.md), paired GUID/path binding, mirror/RAIDZ2 recognition, independent membership, degraded/stripe refusal, read preservation and vdev GUID reuse passed with all 51 assertions and teardown on both guests (37252047398); accepted in PR 27; full scan/JSON status and provider/system/device-use proofs remain open; cross-release transfer/import remains open; no runtime native adapter, persisted enrollment or submitted jobs. ADRs 0006/0007 and designs approved in PR 20; complete slice 1 and native/state/mutation gates pending; see [planning evidence](../testing/M2/planning.md) |

Evidence levels: D0 designed; D1 unit/component verified; D2 native/client verified;
D3 workflow/restore verified; D4 release-qualified with failure, upgrade, security,
and performance gates. Mark unavailable/skipped/failed separately from passed.
Commercial deployment size alone is not a D4 claim.

See [M1 native spike](../research/M1/native-spike.md) for source/run IDs, bundled
ZFS version strings and fixture limits, and [M1 Test Design](../milestones/M1/TDD.md)
for product tests still required and [product reader evidence](../testing/M1/discovery.md)
for the completed reader slice and [helper evidence](../testing/M1/helper.md)
for actual Go transport tests; [collector evidence](../testing/M1/collector.md)
records the unprivileged cache/outage/recovery path;
[security evidence](../testing/M1/security.md) tracks configuration, credentials
and the administration boundary; [console evidence](../testing/M1/console.md)
records native foreground/CLI/HTML and limited synthetic browser execution;
[runtime evidence](../testing/M1/runtime.md) records built-process restart,
independent SFTP continuity and bounded response/logging behavior; [performance qualification](../testing/M1/performance.md)
tracks the combined-process synthetic workload separately. The earlier C spike is ABI
evidence only. No
physical identity, file-client, scale or throughput claim follows.

Actual Firefox 157.0/geckodriver 0.37.1 passed the synthetic console's four
JavaScript enabled/disabled, light/dark and verified 1280/390/320 CSS-pixel flows
on Ubuntu 24.04.5 (37233600130); automated qualification was accepted with PR 16.
Safari 27.0 automation was unavailable; manual
accessibility/native zoom remains pending by maintainer choice. See
[browser evidence](../testing/M1/browser-checklist.md). These fixtures do not
establish FreeBSD runtime or SMB/NFS client compatibility.


The final combined assembled-source run 37234167265 passed all eight jobs,
including both pinned resource guests, both native suites/HTTP/SMB/NFS fixtures
and actual Firefox. Native-small combined Go RSS 33.65–35.45 MiB and idle CPU
0.080–0.083%; projection RSS 40.20–40.79 MiB, p95 57.877–58.634ms. All exclusion,
manual-browser and hardware/client/release limits above still apply; M1 remains
unaccepted and Validating. See [consolidated qualification](../testing/M1/qualification-status.md)
and the separate approved [M2 Test Design](../milestones/M2/TDD.md).

M2 virtual device fixture: [identity/geometry procedure](../testing/M2/devices.md)
and [local execution manifest](../testing/M2/devices-local-manifest.json) record all
eight actual assertions on both pinned releases through the Mac supervisor, with
backing/base/runtime preservation and disk/image/key/variable/group teardown.
Actual controller SIGKILL cleanup also passed, leaving the interrupted run
unqualified. Original failed/unstarted hosted jobs and both repaired Mac
failures remain separate historical evidence. PR 28 accepted this fixture; complete
provider/use/physical safety and product write eligibility remain unqualified.

M2 disk correlation: [bounded parser/contract](../testing/M2/disk-correlation.md)
all twelve fixture/correlation assertions and complete preservation/teardown passed
on both targets through the Mac supervisor; see the [native manifest](../testing/M2/disk-correlation-manifest.json).
PR 31 accepted this subset at merged source `ef60c33489a2ddd30c99e2a8e865a76272473f2b`.
It is not wired into collection or storage planning
and grants no device-use/write eligibility.

M2 disk attachments: [contract and procedure](../testing/M2/disk-attachments.md)
recognizes exact DEV/disk-ident correspondence and refuses PART/unsupported
attachments. Actual empty/populated GPT denial, foreign preservation and full
teardown passed with all seventeen assertions and both native tests on both
targets through the Mac supervisor; see the [native manifest](../testing/M2/disk-attachments-manifest.json).
PR 32 accepted this subset at merged source `f53688f29d6ba85e47b7062bbada73a857f02378`;
local behavioral/cross-build coverage is separate.
No complete device-use, physical/locality or write eligibility follows.

M2 system device use: [contract and procedure](../testing/M2/system-device-use.md)
correlates positive root/mount/swap backing through complete GEOM and mounted
ZFS pool GUID/status captures. Actual UFS/swap/root preservation and full teardown
passed with all twenty-three assertions and three tests on both targets through
the Mac supervisor; see the [native manifest](../testing/M2/system-device-use-manifest.json).
PR 33 accepted this subset. No absent-signature/pool-use, physical/locality,
complete device clearance or product mutation claim follows.

M2 imported-pool use: [contract and procedure](../testing/M2/imported-pool-use.md)
binds the all-imported-pool catalogue, independent GUID/status and GEOM captures
to positive disk membership, including pools with no mounts. Portable behavioral
tests and a FreeBSD cross-build pass; actual unmounted-pool/root/foreign
preservation and full teardown passed all twenty-nine assertions and four tests
on both targets; see the [native manifest](../testing/M2/imported-pool-use-manifest.json).
PR 34 accepted this subset. No exported-pool or
signature absence, complete device clearance, collector/planner integration or
product mutation authority follows.

M2 filesystem signatures: [contract and procedure](../testing/M2/filesystem-signatures.md)
binds successful base `fstyp -u` UFS/ZFS scalar captures to independently
correlated direct disks. Portable tests and a FreeBSD cross-build pass; actual
UFS/ZFS/removed-pool metadata recognition, probe preservation and full teardown
passed all thirty-six assertions, four executed tests and complete host cleanup
on both targets; see the [native manifest](../testing/M2/filesystem-signatures-manifest.json).
PR 35 accepted this subset. First-label ZFS recognition is not checksum-verified
pool identity, all-label coverage, exported-pool membership or blank-disk clearance.
No collector/planner integration or product mutation authority follows.

M2 combined device use: [contract and procedure](../testing/M2/device-use-review.md)
retains selected disk correspondence, positive mount/swap/imported-pool backing and
optional signature recognition in an immutable baseline. Portable tests and a
FreeBSD cross-build pass; actual joined facts, fresh unchanged pool comparison,
new/removed-use drift and complete teardown passed all fifty-one assertions and
four tests on both targets; see the [native manifest](../testing/M2/device-use-review-manifest.json).
PR 36 accepted the combined device-use subset. No collector/planner integration, complete signature absence, unused flag, locality,
reservation, enrollment or mutation authority follows.

M2 positive pool labels: [contract and procedure](../testing/M2/pool-labels.md)
binds complete default zdb -l configurations to independently correlated disks,
retaining native pool state and requiring review on export/label drift. Portable
tests/cross-build pass; all fifty-nine assertions, four tests, actual export/reimport
and full preservation/teardown passed on both targets; see the
[native manifest](../testing/M2/pool-labels-manifest.json). Accepted in PR 37.
No all-label checksum integrity, signature absence, collector or write authority follows.

M2 aggregate disk access: [contract and procedure](../testing/M2/disk-access.md)
binds native GEOM access counts to independently correlated direct disks and
requires fresh review on count changes. Provider/consumer consistency and missing
mode refusal have portable coverage; all sixty-eight assertions, four native tests
and complete preservation/teardown passed on both targets. Actual direct/alias
read/write opens and close/restoration qualified on the owned virtual disk; see
the [native manifest](../testing/M2/disk-access-manifest.json). Accepted in PR 38. Zero counters
are not complete device clearance. No runtime collector or product writes follow.

M2 state directory: [contract and procedure](../testing/M2/state-directory.md)
implements a root-owned, descriptor-anchored UFS/ZFS directory lease and stable
single-writer advisory lock. Native ownership/permission/symlink/hardlink/FIFO
refusal, competing writers, successful sync, process-death release, foreign
preservation and teardown passed all thirty-five assertions on both declared
releases (15.1 ZFS root, 14.5 UFS root); see the
[source-bound manifest](../testing/M2/state-directory-manifest.json). Maintainer
review accepted in PR 39. Only default-ACL disposable fixtures are qualified. This is a
partial M2-STATE-001 prerequisite, not a record store or durable job admission.
M1 collection and the management runtime remain read-only.

M2 ownership records: [strict codec](../testing/M2/ownership-records.md) implements
version 1 ownership metadata using the existing policy model, required exact JSON
fields, duplicate/null/version refusal, canonical checksums and 64 KiB bounds.
Five behavioral tests and fifty-seven subtests passed without skips; complete
portable review passed with twenty-one bounded fuzz targets. Maintainer review
accepted in PR 40; see the [source-bound manifest](../testing/M2/ownership-records-manifest.json).
FreeBSD/amd64 compilation alone is not native file
qualification. No file operations, enrollment, durable jobs or runtime wiring exist.

M2 native ownership reader: [contract/procedure](../testing/M2/ownership-read.md)
adds bounded record reads through the held root directory, exact owner/mode/link/
type checks, file/name metadata comparisons and pool-GUID binding to the accepted
codec. Sixty-three assertions, two native tests, six unit tests and fifty-seven
codec subtests passed on FreeBSD 15.1-RELEASE-p3/ZFS root and 14.5-RELEASE/UFS root
at signed source `94cf66e9c3a34184c76b84858cb7ef998e4bd2dc`; see the
[source-bound manifest](../testing/M2/ownership-read-manifest.json). Complete
preservation/teardown passed; accepted in PR 41.
Default-ACL fixtures only; no enrollment, publisher or runtime write authority.

M2 state ACL validation: [contract/procedure](../testing/M2/state-acl.md) adds
actual-descriptor capability/ACL queries to ancestors, private directories, locks
and ownership records. The conservative policy rejects named principals,
inheritance and nonowner grants beyond its allowlist. The expanded state suite
requires 108 named assertions, ten parent tests and 57 codec subtests on both
releases; all passed at signed source `33f4d91bc57adb71f27ce80bbe0552fb1e7685d2`
with complete teardown. See the [manifest](../testing/M2/state-acl-manifest.json)
for 15.1-RELEASE-p3/ZFS-root and 14.5-RELEASE/UFS-root observations, including
owned UFS POSIX/NFSv4 controls and retained initial failure/repair. Maintainer
review accepted in PR 42. That accepted source provides no publisher, runtime
state provisioning or storage writes. The later publisher has separate evidence below.

M2 ownership publication: [contract/procedure](../testing/M2/ownership-publication.md)
adds descriptor-anchored bounded ownership metadata publication only. The expanded
state suite requires 161 assertions, fourteen parent tests and 57 codec subtests.
All passed on both targets at signed source `eabf4691fc55b825db74ba73501d758126fda4e7`,
with complete teardown; see the [manifest](../testing/M2/ownership-publication-manifest.json).
The 15.1 ZFS root and 14.5 UFS root passed actual publication; new owned UFS
fixtures passed zero-free-space ENOSPC/read-only/ACL controls. Review is pending.
Failure seams establish error accounting/order, not actual device EIO or power-loss recovery. No runtime enrollment, full store,
storage admission or hardware/commercial support follows.

Focused developer review: [policy and runner](../engineering/local-review.md)
select package consumers from host/FreeBSD/test imports and retain cheap baseline
checks on every PR. Fresh complete portable mode remains a milestone/release gate.
The prebuilt state path passed all 161 current assertions, 14 parent tests and
57 codec subtests on both declared native targets, with identical artifact hashes
and verified teardown; see [workflow qualification](../testing/focused-review.md). This tooling change
adds no OS/architecture, client, hardware or runtime feature support claim.


M2 ownership catalog: [contract/procedure](../testing/M2/ownership-catalog.md)
adds bounded ownership-only record inspection, complete namespace refusal and
ordinary drift checks. The expanded state gate requires 202 assertions,
seventeen parent tests and 57 codec subtests on both releases. Both targets passed all 202 at signed source `5ea125fdc815fd7c6c54aba36824e50ea876b9f6`,
with full teardown; see the [manifest](../testing/M2/ownership-catalog-manifest.json).
Accepted in PR 46. Inspection alone grants no write-admission, recovery,
scale, hardware or client support claim.


M2 ownership capacity: [contract/procedure](../testing/M2/ownership-capacity.md)
connects complete catalog validation and old-plus-new logical-byte/count reservation
to private publication. The expanded state gate requires 234 assertions, nineteen
parents and 57 codec subtests on both existing targets. Both passed at signed source
`bf80cb9f2e1c196eae330ae0d681d86e0c466033` with full teardown; see the
[manifest](../testing/M2/ownership-capacity-manifest.json). Accepted in PR 47. Reduced fixture limits add no populated scale, commercial hardware,
client, mixed-store admission or recovery support claim.


M2 job lifecycle codec: [contract/procedure](../testing/M2/job-records.md) adds
bounded in-memory property-intent lifecycle metadata and strict checksums/schema,
with no native/file/runtime wiring. Signed source `a3791513f6423fe5860064e93f89399c21dc1445`
passed seven tests/119 schema subtests and focused storage race/all 15 fuzz checks;
see the [manifest](../testing/M2/job-records-manifest.json). Accepted in PR 48. Existing
FreeBSD support candidates and their immutable native sources are unchanged;
compilation alone grants no native durable job/admission/recovery or scale claim.


M2 native job reader: [contract/procedure](../testing/M2/job-read.md) adds private
ID-selected native metadata reads and immutable successor validation. Require all
275 state assertions, twenty-eight parents and 176 codec/schema subtests on both
existing targets. Both passed at signed source `5241ae7f0bccde0423613af1dfcde9aed951ac34` with
full teardown; see the [manifest](../testing/M2/job-read-manifest.json). Accepted in
PR 49. No runtime job publication/admission,
actual recovery, commercial scale or new hardware/client support follows.


M2 mixed state catalog: [contract/procedure](../testing/M2/state-catalog.md) requires
336 assertions, thirty-two parents and 176 codec/schema subtests on both existing
targets. Complete private ownership/job census and shared byte/class ceilings;
both passed at signed source `b79ff0f03a85c719882b93e8080f562704cc6bac` with full teardown; see the
[manifest](../testing/M2/state-catalog-manifest.json). Accepted in PR 50. Actual record counts do not qualify commercial
resources/scale, mixed publication, admission or recovery; runtime remains read-only.


M2 durable job metadata: [contract/procedure](../testing/M2/job-publication.md)
requires 432 assertions, thirty-five parents and 176 schema subtests on both
existing release/root candidates. Shared publication capacity and immutable
predecessor/history; both passed at signed source `dc789c4e3672f61e670e6c4352e1eae89b3fb13a` with full
teardown; see the [manifest](../testing/M2/job-publication-manifest.json). Accepted in PR 51. No new hardware/client,
commercial resource/scale, admission/recovery or controller durability claim.


M2 reviewed property intent: [capture/codec contract](../testing/M2/property-intent.md)
is pure bounded metadata for the existing property planner. It retains the current
reviewed baseline and plan-scoped session/policy binding; no raw session token,
restored plan, job embedding or execution authority. Existing job v1/native
publication remains unchanged. Seven parents/769 subtests, storage race/all 17 fuzz
targets passed at signed source `e66d59eec2e05137a11d8533b327206c3682e423`; see the
[manifest](../testing/M2/property-intent-manifest.json). Accepted in PR 52.
Cross-compilation is not native proof. Prior native sources/manifests and runtime read-only scope
remain; no new hardware/client/resource/recovery support claim follows.


M2 property job binding: [metadata contract](../testing/M2/property-jobs.md)
combines the current reviewed baseline with immutable lifecycle metadata under a
single 64 KiB bound. Portable qualification passed at signed source
 `ddec32450bfc533eca98c2e39d6a68ce09951404`:
six parents/859 subtests, storage race/all 18 fuzz targets and FreeBSD cross-compilation;
see the [manifest](../testing/M2/property-jobs-manifest.json). Accepted in PR 53.
At the portable binding prerequisite, job/ownership
wire versions, native readers/publishers and runtime remained unchanged and rejected
the distinct new kind. No native persistence, execution, migration, resource,
hardware/client, recovery or commercial support claim follows.


M2 native property-job store: [contract](../testing/M2/property-job-storage.md)
extends root-only metadata access and the complete mixed census to the bound
property-job format. Require 555 state assertions, fifty parents and 1,804 codec
subtests on both targets with complete teardown; both passed at signed source
 `5a0e67cd7f469cf398b1cd831284d8a44a3b67ce`
with full teardown; see the [manifest](../testing/M2/property-job-storage-manifest.json).
Accepted in PR 54. Existing
job/ownership versions remain supported, with no cross-format overwrite or guessed
baseline. No product admission, native storage effect, migration/deployment,
resource/commercial scale, hardware/client, recovery or acceptance claim follows.


M2 job reservation metadata: [contract](../testing/M2/job-reservations.md) adds
pure complete-record-set validation, exact property retry binding and conservative
whole-pool holds for both accepted job formats. Every retained lifecycle state
continues to hold; no terminal label releases reservations. New work can pass on
an unrelated pool, but checks claim/admit nothing and ownership/transient capacity
needs the existing native boundary. Portable qualification passed. No native reader,
publisher, file schema, runtime/transport or deployment changes; native admission/
recovery/release and M2 acceptance remain unqualified.

Reservation qualification: signed source `eec1ad7c34485bc2b548f8a1c88f68cdaaaae647`, six parents/thirty
subtests, required baseline, storage race/all nineteen fuzz targets and FreeBSD
cross-compilation; see the [manifest](../testing/M2/job-reservations-manifest.json). Accepted in PR 55; no native admission/release claim follows.


M2 native job reservation inspection:
[contract](../testing/M2/native-job-reservations.md) adds complete root-leased
mixed namespace validation before a full immutable job view escapes. Native
candidate capacity includes ownership bytes; both accepted job formats hold their
pools, and terminal labels/inspection clear no uncertainty or grant
admission/release. Non-FreeBSD returns unavailable without filesystem work.
Require 622 assertions, 58 parents and 1,837 codec/model children on both pinned
native targets with full teardown. Both targets passed at signed source
`cca3a07eed591ed3bab757fc530eada0a40686be` with full teardown. Metadata
formats/publishers and runtime read-only scope remain; no resource/performance,
hardware/client/commercial, recovery/cut or M2 acceptance claim follows.

Native reservation qualification: `cca3a07eed591ed3bab757fc530eada0a40686be`; see
the [manifest](../testing/M2/native-job-reservations-manifest.json). Accepted
in PR 56; no runtime admission/release follows.


## M2 reserved property-submission publication

The [contract/procedure](../testing/M2/property-submission.md) combines strict complete retained
plan/submission/pool checks and initial queued property publication under one
root lease/mutex. Repeat full baseline/capacity checks before staging and rename;
new success follows final directory sync, while retries return existing current
metadata without rewriting or a fresh durability acknowledgement. Uncertain
publication denies even duplicate returns. Terminal holds remain; runtime native
admission, caller/policy/eligibility/session/clock, executor/recovery/release and
M2 acceptance stay open. Require 710 state assertions, 60 parents and 1,837
codec/model children on both releases with full owned teardown. Both native
targets passed at signed source
`1dc80019f5d68430ad49845ecdb666192922806f` with full teardown; accepted in PR 57 at merged source
`d79a55779f713e1209a930343fdb482d403c85ef`. Shared pipeline/evidence/supervisor changes required one
complete portable review; startup failure before worker creation must remain a
failure and clean prepared owned fixtures without inventing/signalling a PID.

Publication validates its exact renamed inode/bytes before final directory
sync. Native concurrency uses 32 callers per scenario. UFS softupdates publication
and retry calls are refused; supported metadata backing is ZFS or UFS without
soft updates. Twelve exact native backing/teardown controls and ten actual
softupdates refusal/read/preservation controls are required. Root filesystem and
metadata fixture backing are recorded separately. Strict census timestamps remain;
no product mount/tunefs change or root-fencing claim is added.

See the [execution manifest](../testing/M2/property-submission-manifest.json); no runtime admission/release follows.


## Bounded job restart projection prerequisite

The [restart projection contract](../testing/M2/job-restart.md) provides ID-sorted pages of 1..64
summaries from the complete immutable mixed-job view. Queued work projects
review-expired; applying/observing work projects executor-unverified, separately
from the unchanged last durable event. Both record formats, all terminal/uncertain
holds and full retry history remain retained. Unavailable/malformed cursors and
invalid page bounds expose no partial page; cursors require the same retained
view. No native observation, publication, startup consumer, replay or release is
added. Portable behavioral/race/fuzz and FreeBSD cross-compilation passed at signed
source `60db363d5b0f615dbdb7fd2f247b01e8ab12b788`; accepted in PR 58 at merged source
`caf21958b3d89dc0cde3f2ca0ad05787d63d5247`.
Native executor attribution/recovery and complete M2 gates remain open.

See the [execution manifest](../testing/M2/job-restart-manifest.json); no native recovery/admission follows.


## Property metadata process-death qualification

The [process-cut contract](../testing/M2/property-publication-cuts.md) kills/reaps the actual built metadata writer
at eight synchronized transaction boundaries, then reacquires the same lock and
independently verifies unchanged objects. Orphan temporaries remain preserved and
block publication; visible queued jobs project reconciliation and retain pool
holds. Matching retries are metadata readback without fresh sync/durability claims.
No native storage command, startup consumer or product behavior/schema changes.
Require all 777 state/backing assertions, 66 parents and 1,876 codec/model children
on both targets, including native restart-page execution and complete backing/
child/host teardown. Both targets passed at signed source
`a3a33d5929f7fba32fd9ab6364320984b49d9162` with full teardown; maintainer
review was accepted in PR 59. Shared evidence/selector changes required one complete portable
review. Reboot/power-cut and actual native
executor/reconciliation/restoration/release gates remain open.

See the [execution manifest](../testing/M2/property-publication-cuts-manifest.json); no native executor/recovery authority follows.


## Independently collected enrollment publication

The [native source confirmation contract](../testing/M2/native-enrollment-publication.md)
uses independent bounded native inputs and the original sealed root lease. No
metadata schema/engine, unsupported-host behavior, native write eligibility or
runtime command changes. Both disposable release candidates and complete teardown
remain required; root ZFS success and softupdates UFS denial are distinct outcomes.
Both targets passed all 88 native assertions at signed source
`d6fc9eb9dfee6cda75de7ed727db11bcaf00cb8d`, with focused portable review and verified
teardown. Root ZFS also passed all six refusal/absence subtests; actual softupdates
UFS remained denied. See the [manifest](../testing/M2/native-enrollment-publication-manifest.json).
Historical 819-case metadata evidence stays at its actual PR 70 sources; physical
hardware/commercial/client/recovery claims remain open.


## Foreground retained job-status diagnostic

The [root diagnostic](../operations/M2-job-status.md) requires FreeBSD and the
existing protected storage ledger; other OSes refuse native access. It opens no
listener/service and reads no management token. Complete retained summaries are
bounded to 1,064 jobs/1 MiB with unverified recovery and unchanged pool holds. The
first-use private writer lock may be initialized; policy/job records remain
unchanged. Native reading on ZFS/UFS is distinct from publication capability;
softupdates UFS publication stays denied. Both disposable releases, actual UID
denial and artifact/child/host teardown passed all 21 assertions at signed source
`03d4ab5948dc56a41333acb0e4dd20d3191e1bc7`. Full portable review passed 122 tooling tests,
11 race packages and 35 bounded fuzz targets; see the
[manifest](../testing/M2/storage-job-status-manifest.json).
No native metadata/schema/codec behavior, M1 transport or historical manifest is
changed; hardware/resource/client/recovery and milestone claims remain open.


## Reviewed property postconditions

The [comparison contract](../testing/M2/property-postconditions.md) requires a
complete collected graph and unchanged trusted policy, exact local target values,
received-column preservation, expected inherited compression and protected
overrides. It preserves native false eligibility and the existing precondition
checks. Both targets passed all 88 existing pool-source assertions and eleven
mandatory postcondition subtests at signed source
`0b828eb38be56708abca17dbfc200fb49d1ddd62`. Focused portable review passed 122 tooling
tests, nine affected race packages and 30 selected bounded fuzz targets; full
owned teardown passed. See the [manifest](../testing/M2/property-postconditions-manifest.json).
The two superseded fixture failures retain their actual unqualified sources. No
runtime write, recovery, attribution or durable-success claim is added.

## Native application property client integration

Partial qualification passed on disposable FreeBSD 15.1/14.5 amd64 guests: all
115 actual transport/application cases and verified teardown on each release. The
[native application contract](../testing/M2/property-application.md) exercises
actual original Auth/action authority and configured client integration, including
logout/Close during exchange. It adds no runtime route, root authentication,
write eligibility, storage effects or hardware/performance support claim.

Signed source `ea63b809858c2edd9561197ad33d473879fa09ca` passed baseline/137 tooling tests and fresh full
portable race/fuzz review. All 78 historical manifests preserve their evidence;
see the [source-bound record](../testing/M2/property-application-manifest.json).
GitHub Actions remain disabled. M1 Safari/VoiceOver remains pending.

## Original root property request binding

Partial qualification passed on disposable FreeBSD 15.1/14.5 amd64 guests: all
131 actual transport/application/binding cases and verified teardown on each. The
[request binding](../testing/M2/property-binding.md) joins original admitted
root peer, typed request and repeated actual kernel/quiet-socket checks. The
default listener still denies operations. This adds no policy/session/backend,
recovery/global launch, storage effects or hardware/performance support claim.

Signed source `ee4a997fd17eba420e6231b02c506fe90a304dde` passed baseline/138 tooling tests and fresh full
portable race/fuzz review. The initial native and stopped deep records remain
unqualified; the repaired fixture observes actual child readiness before shutdown.
All 79 historical manifests preserve their sources/bytes; see the
[source-bound record](../testing/M2/property-binding-manifest.json). Actions stay
disabled; M1 Safari/VoiceOver remains pending.

The private [original-lease backing bridge](../testing/M2/original-backing.md) passed
all 66 focused UFS/ZFS assertions and six teardown controls on disposable FreeBSD
15.1/14.5 amd64. Both affected state suites retained and passed all 76 parents,
1,054 native assertions and 1,930 codec children. It borrows the original descriptor
under its mutex and returns zero observations on failure; off-target calls deny
without invoking the callback. There is no registered dual-lease owner,
commissioning, restore independence, complete system exclusion or runtime writer.

Signed source `a8d74d38a1a78e5ec74a15c2e71aedafcff6a753` passed baseline,
155 tooling tests and fresh full portable race/fuzz review. All owned processes,
storage fixtures, keys, images and prebuilt executables were removed. All 87
historical manifests and 340 other original source inputs preserve their bytes;
see the [source-bound record](../testing/M2/original-backing-manifest.json).
These observations do not add hardware/performance support claims. GitHub Actions
remain disabled; M1 manual Safari/VoiceOver acceptance remains pending.

The private [joint execution-domain owner](../testing/M2/joint-execution-leases.md)
passed the focused UFS/ZFS gates on both pinned FreeBSD/amd64 guests: four parents,
147 identity/ownership assertions and twelve fixture teardown controls per target.
The affected state corpus passed all 77 parents, 1,075 required native assertions
and 1,930 codec children. Full portable review passed baseline checks, 158 tooling
tests, eleven race packages and 53 bounded fuzz targets. PR 115 accepted this prerequisite;
see the [source-bound record](../testing/M2/joint-execution-leases-manifest.json).
It owns pre-existing locks in journal-before-ledger order and keeps both original
mutexes during observation. No journal initialization, metadata publisher, complete
system/owned-pool exclusion, independent restore proof or startup/global/runtime
authority is added. Off-target opening and observation deny. These disposable
fixtures add no hardware/performance support claim. All owned sessions and compiled
artifacts were removed; GitHub Actions remain disabled.

The private [execution-domain system backing path](../testing/M2/execution-system-backing.md)
passed native UFS/ZFS system checks on both pinned FreeBSD/amd64 targets, retaining
all original/joint cases: six parents and 200 identity/system assertions per guest,
plus complete fixture and host device teardown. Both affected state corpora passed
all 77 parents, 1,075 required assertions and 1,930 codec children. Portable review
passed baseline checks, 160 tooling tests, eleven race packages and all 53 bounded
fuzz targets. PR 116 accepted this prerequisite; see the
[source-bound record](../testing/M2/execution-system-backing-manifest.json).
It checks both original domains
against complete repeated system facts and all validated ownership GUIDs.
Unresolved/offline owned pools deny this path; ordinary joint observation remains
available. Restore independence, commissioning, publication and startup/global
clearance remain unqualified. Off-target strict observation denies.


Execution-domain system backing validation also encountered intermittent failures
in historical publication-cut preservation checks on FreeBSD 15.1. Assertions
remain strict, and sanitized diagnostics now cover both comparisons. Later full
suites and 300 focused repetitions passed without identifying the changed field.
The subsequent allocation-only reproduction and correction are recorded below;
earlier failed records retain their unknown individual differences. See the
[preservation investigation](../testing/M2/property-publication-cuts.md#preservation-investigation-2026-10-10).


The [publication snapshot correction](../testing/M2/publication-preservation.md)
addresses a reproduced FreeBSD 15.1 allocation-count-only preservation failure.
Only test comparison excludes physical `Blocks` accounting alongside access time;
all other native metadata and exact bytes remain required. The additional snapshot
regression passed on both pinned disposable FreeBSD/amd64 targets, including
mutations of all 17 remaining stat fields. Both full state suites passed 77 parents,
1,076 controls and 1,930 codec children each, with verified teardown. Portable review
passed 161 tooling tests, eleven race packages and all 53 fuzz targets; PR 117 accepted the correction. See its
[manifest](../testing/M2/publication-preservation-manifest.json).
Production behavior is unchanged; earlier uninstrumented failures remain
unattributed rather than being rewritten or counted as passing evidence.


The [independent ledger restore fixtures](../testing/M2/independent-ledger-restore.md)
add actual UFS file-level and separate ZFS dataset rollback procedures, with a
preserved journal, durably disarmed barrier, process-death interruption and omitted
pending-job checks. Both pinned FreeBSD/amd64 targets passed all 79 selected
parents, 1,170 native controls and 1,930 codec children, with the same verified
executable and complete teardown. This retains all prior state controls and adds
47 per filesystem. Portable review passed baseline checks, 163 tooling tests,
eleven race packages and all 53 bounded fuzz targets. The fixture prerequisite
awaits maintainer review; see its
[source-bound record](../testing/M2/independent-ledger-restore-manifest.json).
They also exercise deliberately restored older journal bytes: equal historical
hashes cannot reconstruct an original writer. No whole-host anti-rollback,
commissioning, operator restore workflow or runtime write support is claimed.


The [original journaled metadata publisher](../testing/M2/journaled-publication.md)
is a private FreeBSD-only prerequisite qualified on both pinned releases. It joins pending intent,
ledger durability and actual-census confirmation through the original acknowledged
journal and both protected leases. Public reopened handles remain observation-only.
Native UFS/ZFS, process-cut, kernel-UID and complete state gates passed: 84 parents,
1,404 native controls, 1,945 codec children and 25 backing/teardown markers per
target. Full portable review passed all 165 tooling tests, eleven race packages
and 54 fuzz targets. Exact source, executable/image/compiler/native utility hashes,
test-first failures and teardown are recorded in the
[source-bound manifest](../testing/M2/journaled-publication-manifest.json).
This does not qualify commissioning, registered startup/global ownership, an
operator restore command, hardware power loss, commercial scale or runtime writes.


The [exclusive fresh-domain provisioning component](../testing/M2/fresh-execution-domains.md)
creates two new root-private directories and lock objects below protected existing
local UFS/ZFS parents. Both leaf names must be absent; failures preserve partial
creation and deny resumption. Original protected parent/path, directory and lock
observations guard its private freshness receipt. Both pinned FreeBSD/amd64
state corpora passed: 87 parents, 1,597 native controls, 1,945 codec children and
28 actual backing/teardown markers each. Local review passed 168 tooling tests,
eleven race packages and 54 bounded fuzz targets, with complete teardown.
See the [source-bound manifest](../testing/M2/fresh-execution-domains-manifest.json);
all 419 original Go inputs and 98 historical manifests retained their bytes.
This does not activate a journal, establish independent restore/system backing,
register a writer or enable startup/global/native execution. Existing observation
openers and runtime write denial remain unchanged; no new support claim is made.


The [original fresh journal activation component](../testing/M2/fresh-journal-activation.md)
consumes the original exclusive namespace receipt once, creates fresh identities
and confirms the initial active record under both original leases. Repeated
native/system/boot transfers and exact receipt/object checks deny drift, partial
history and reconstructed initializers. Actual distinct ZFS datasets with an
ancestor relationship are refused. Both pinned FreeBSD/amd64 storage corpora
passed 90 parents, 1,806 native controls, 1,945 codec children and 31 backing/teardown
markers each; local review passed 170 tooling tests, eleven race packages and
54 bounded fuzz targets. See its
[source-bound manifest](../testing/M2/fresh-journal-activation-manifest.json).
The storage fixtures use synthetic boot/physical-use transfers; the subsequent
[fixed native composition](../testing/M2/native-journal-activation.md) has its own
host evidence. The component remains unregistered:
close leaves active metadata, and startup/global ownership, restore workflow,
actual native execution, hardware power loss and commercial scale remain unqualified.
No runtime writer or service is enabled. All 419 unaffected original Go inputs
and 99 historical manifests retain their bytes; teardown is verified.


The [fixed native journal activation](../testing/M2/native-journal-activation.md)
connects the accepted original initial receipt to the actual exact kernel boot ID,
guarded descriptor persistent backing and complete native system-use collectors.
Both pinned FreeBSD/amd64 releases passed six host parents and 274 controls each,
including 37 new controls per filesystem, plus the affected 90-parent state
corpus (1,806 native controls, 1,945 codec children, 31 backing/teardown markers).
Actual disposable UFS/ZFS fixtures verify dual held locks, post-ack error/history
preservation, copied/serialized refusal, metadata drift retirement and credential
drop denial despite inherited root descriptors. The opaque original lifetime
exposes observation/release only; release leaves an active unclean journal.
All 172 local tooling tests, eleven race packages and 54 bounded fuzz targets
passed; source-bound hashes and teardown are in the
[manifest](../testing/M2/native-journal-activation-manifest.json).
All 422 unaffected original Go inputs and 100 historical manifests preserve bytes.
This supersedes the fixed host-composition gap in PR 122's storage-only evidence;
that historical manifest is unchanged. The component is unregistered: startup/
global ownership, orderly shutdown, backend/supervisor integration, operator
restore and runtime workflows remain pending. Equal observations are not a kernel
fence; bounded collection may refuse large or busy environments. Hardware power
loss, full-filesystem UFS restore, throughput and commercial scale are unqualified.
Runtime writes, services and GitHub Actions remain disabled; teardown is verified.


The [original unused activation close](../testing/M2/initial-activation-retirement.md)
adds a one-time FinishIdle operation for the original generation-one active
receipt and an independently confirmed empty census. It writes only the exact
generation-two closed successor, retires both stores/observation on every entered
outcome, and retains both locks until explicit release. Repeat attempts preserve
visible history; reopening supplies metadata only, with no restart receipt.
This extends PR 123's opaque observation/release boundary; release alone still
leaves active metadata and the historical manifests remain unchanged.
Both pinned FreeBSD/amd64 releases passed six fixed-host parents and 296 controls
each, plus 90 affected state parents, 1,992 native controls, 1,945 codec children
and 31 backing/teardown markers. The added storage UFS/ZFS cases use synthetic
boot/physical-use transfers; the host cases use actual fixed producers. Actual
file-sync, directory-sync, acknowledged and nonroot inherited-descriptor children
were killed and waited, preserving every visible history and released lease.
All 174 local tooling tests, eleven race packages and 54 bounded fuzz targets
passed; see the [source-bound manifest](../testing/M2/initial-activation-retirement-manifest.json).
All 426 unaffected original Go inputs and 101 historical manifests preserve
bytes. Registered startup/global ownership, worker draining/general orderly
shutdown, backend/supervisor assembly, operator restore and shared runtime
workflows remain pending. Warm disposable observations do not qualify hardware
power loss, active kernel exclusion, throughput or commercial scale. Runtime
writes, services and GitHub Actions remain disabled; teardown is verified.


The [registered fresh commissioning owner](../testing/M2/commissioned-execution-owner.md)
reserves a single original attempt in the root helper process before the fixed
native activation producer can provision namespaces. Another directory pair,
failed construction or a completed unused close cannot reset registration.
Original observation/finish/release exclude each other; copied or decoded owners
are denied, uncertain observation and every entered finish are terminal, and
original release occurs once even after credential loss while reporting denial.

Both pinned disposable FreeBSD/amd64 releases passed six host parents and 388
controls each: all 296 previous controls plus 46 commissioning controls per UFS/ZFS
profile. Eight new exact-binary children per target independently use the production
registry and are waited normally; they cover clean commissioning/close, ledger
drift, failed construction/no retry and real UID loss with inherited root descriptors.
Parents independently verify released locks and retained active/closed history.
The eight-minute parent deadline is unchanged. Five portable behavioral parents,
nine failure cases, 32 competing attempts, 32 cancellation waiters and 31 focused
evidence-consumer tests passed. Local baseline review passed all 176 tooling
tests, eleven race packages and 54 bounded fuzz targets. See the
[source-bound manifest](../testing/M2/commissioned-execution-owner-manifest.json).

All 434 unaffected original Go inputs and 102 historical manifests retain exact
bytes. Storage source, state checker/selector and fixtures are unchanged; their
accepted PR 124 state evidence remains bound to its original source, without
a redundant state rerun or a claim of new state execution. This gate is private,
process-local fresh commissioning registration. Configured startup/restart,
journaled publication consumers, cross-process execution fencing, global native
launch, workers/backend/supervisor assembly and operator workflows remain pending.
Warm disposable UFS/ZFS observations do not qualify hardware power loss, active
kernel interruption, throughput, commercial scale or other hardware. Runtime
writes, services and GitHub Actions remain disabled; owned VM/supervisor/fixture
teardown is verified and compiled fixture artifacts were removed.


The [original closed-incarnation startup review](../testing/M2/execution-startup-review.md)
reviews existing closed journal/ledger history under both original leases and the
same single-use root helper registration as commissioning. It retains exact
journal bytes/metadata and full directory/lock/mount snapshots across the lifetime,
using actual fixed native boot/backing/system producers. Active, pending, disarmed,
missing, inconsistent or drifted history denies without repair or publication.
Failure/release cannot reset registration or reconstruct an old acknowledgement.

Signed source `c824a96eb58e5244fc2d61548900ab62aa89f935` passed the separate new
suite on pinned disposable FreeBSD/amd64 15.1 and 14.5: two native UFS/ZFS parents,
93 controls per filesystem and 186 per target. Nine exact-binary children per
filesystem use separate production registries without resets and are waited
normally. Parent checks independently preserve exact history/data, probe released
locks and verify domain/data/backing teardown. Actual UID loss uses inherited root
descriptors; boot/system/late-directory cases are injected transfers around actual
native reads, not actual reboot evidence. One compiled artifact ran on both
releases. Eight-minute parent and eighteen-minute two-parent deadlines apply.

Four portable parents, fourteen candidate denials, three review failure variants
and four evidence-consumer tests passed. Local baseline review passed 180 tooling
tests, eleven race packages and all 54 bounded fuzz targets. The native denial-stub
run and a second reproduced same-inode touch regression both failed as expected on
UFS/ZFS before the fixes; both records remain unqualified with complete host cleanup.
See the [source-bound manifest](../testing/M2/execution-startup-review-manifest.json).

All 440 original Go inputs and 103 historical manifests (98 M2) retain exact bytes.
The shared runner adds only this separate suite/fixture selection/validation; old
suite values, validation branches and other helpers preserve semantics. Existing
state/system checkers, scripts, fixtures and product implementations are unchanged;
their prior evidence stays bound to its actual executed source, without a claim
of a redundant rerun. This qualifies empty warm closed startup review only.
Durable new active publication, configured startup, retained nonempty histories,
unclean/changed-boot/restore recovery, journaled mutation consumption, global native
launch and worker/supervisor/backend assembly remain pending. Actual reboot,
active kernel interruption, hardware power loss, throughput and commercial scale
are not qualified. Runtime writes, services and GitHub Actions remain disabled;
owned fixture/VM/supervisor teardown is verified and compiled artifacts removed.


The [original closed-startup active publisher](../testing/M2/closed-startup-activation.md)
consumes one exact original closed review for a confirmed empty ledger, reserves
generation capacity, publishes a new random owner/current boot/active lifecycle
and transfers both original leases once. Binding and census stay exact. Only the
new acknowledged file can become a volatile receipt; old closed metadata is never
promoted into an acknowledgement. The old review cannot revoke the transferred
lifetime. Entered failures retire both stores, preserve visible history and deny
retry; release alone leaves active unclean metadata.

The qualified source `bb17b9505e7b05b6708d001336a93e39a50ab798` and implementation
`ae2562ea0955c7130abfad35ca7b0a8df9fdacf5` passed two separate focused gates on
pinned disposable FreeBSD/amd64 15.1 and 14.5. Each target passed seven parents and
630 controls: three storage parents/268 controls (122 per UFS/ZFS profile plus
24 actual UFS cut controls) and four fixed-root parents/362 controls (88 new per
profile plus all 186 retained startup controls). The earlier 15.1 storage proof is
bound to its actual implementation source. Later changes format the !freebsd
host fallback and optimize only the new host fixture seeding/documentation;
all are excluded from the storage executable/dependencies. Each suite used one
compiled artifact on both releases.

Twenty-three native publisher failures cover entropy, original preconditions,
file pipeline stages, lost acknowledgement and post-sync/boot/system/object/context
drift. Controlled nonempty and exhausted-close-capacity records are denied without
changing history. Storage filesystem identities and durability are actual;
physical-use/boot transfers are synthetic fixture facts. Four exact-binary UFS
children are killed and waited after actual file sync, directory sync,
acknowledgement or UID loss with inherited root descriptors. These are warm
userspace boundaries, not hardware power loss or active-kernel-effect proof.

Nine new exact-binary children per filesystem qualify fixed-root production
registration/composition, copy/context/drift, actual UID loss, active/missing denial
and injected pre/post-publication faults around actual native reads. Independent
parents verify exact history, released locks, data/backing preservation and complete
domain teardown. The native storage process bound is eighteen minutes; original
host parent deadlines remain eight minutes with a 34-minute four-parent bound.

Five new portable parents and four retained review parents, eleven negative
successor candidates, seven transfer/lifecycle failures and four evidence-consumer
tests passed. Fresh local review passed all 184 tooling tests, eleven race packages
and all 54 bounded fuzz targets. See the
[source-bound manifest](../testing/M2/closed-startup-activation-manifest.json).
Initial signed denial-stub runs remain unqualified. The first failed assertion
exposed a missing deferred review release and UFS unmount failure; the corrected
signed stub reports all three native backing teardowns despite intended assertion
failures. The outer guest/host supervisor cleanup passed for both attempts. An
initial portable review rejected fallback formatting before deep tests, then
passed on corrected signed source. An implemented fixed-root run then exhausted
its unchanged eight-minute parent deadline and was stopped; its outer cleanup
passed but native completion remains unqualified. The new fixture removed three
duplicate seeding steps while retaining every case, child, assertion and deadline;
product code did not change. Both complete optimized gates passed independently.
No failed record counts as qualification.

All 445 unaffected original Go inputs and 104 historical manifests (99 M2)
preserve bytes. Only the original review's transfer capability and extracted native
inspection path change; both original native parents rerun on both targets.
Existing publisher/format/fixture implementations and state/system/startup
scripts/checkers are unchanged. Old runner suite values/validation branches/helpers
are preserved; two new suites and owner device selection are added. Unrelated
full state/system corpora retain their prior actual source-bound evidence.
Nonempty history/policy review, configured startup, unclean/changed-boot/restore
recovery, journaled mutations,
global native launch and worker/supervisor/backend assembly remain pending.
Reboot, kernel interruption, whole-host rollback, throughput and commercial scale
remain unqualified. Runtime writes/services/Actions stay disabled; owned VM,
fixture/device and process teardown is verified and compiled artifacts removed.


The [original unused restarted-lifetime close](../testing/M2/restart-activation-retirement.md)
adds an exact generation+1 closed successor to that original unused active
lifetime. It requires the original new acknowledgement, confirmed empty census,
both retained leases and full repeated native/system/raw boot/object facts.
Observation/finish authority ends on every entered outcome, including success;
explicit original release remains available and never resets the root registry.
Copies, serialization and nil/cancelled pre-entry calls cannot consume it.
No historical acknowledgement, native permit, worker drain or configured runtime
is inferred. The final reserved generation closes once and cannot restart.

Signed implementation `8245a35986d90c2e4e7750bbfe04c0292777c970` passed the storage
gate; fixture-optimized source `f83050fe4d16a432f147a84853def74f42468aa4` passed
the fixed-root gate. Only that host fixture and its Test Design differ; all product
and storage executable inputs stay exact. Together they passed ten parents/938
controls per pinned disposable FreeBSD/amd64 target (15.1 and 14.5): six storage
parents/544 controls, including all 268 original activation controls, 126 new
retirement controls per UFS/ZFS profile and 24 retirement cut controls; four
fixed-root parents/394 controls, including 104 per profile and all 186 original
startup controls. Eight actual UFS cut children per target cover the retained
activation and new retirement file-sync/directory-sync/acknowledgement/UID
boundaries. Ten normally waited owner children per profile use original process
registries and actual fixed native boot/backing/system collectors. A final fault
child consumes only the earlier successful clean child's exact closed successor,
then preserves uncertain closed history after a native post-close collector
failure. Parent history/locks/data/domain/device gates remain mandatory.

The clean root finish-denial/active-preservation expectations intentionally become
exact closed-receipt expectations. Activation-only or incomplete evidence cannot
qualify the extended gates. Existing eighteen-minute storage, eight-minute root
parent and 34-minute root process deadlines remain unchanged. Filesystem and
actual fixed-root native facts are qualified; storage physical-use/boot transfers
remain synthetic and capacity/pending/disarmed mutations are controlled fixtures.
These warm userspace cuts do not establish reboot/power-loss/kernel-effect proof.
An initial implemented ZFS owner parent reached its unchanged eight-minute
deadline in the final child; the stopped failed run retains outer cleanup and
remains unqualified for native completion. The bounded fixture correction uses
established original closed history, verifies its legitimate successors before
retaining each, proves cancellation survival by the later real close, and checks
disjointness inside fresh actual paired system collection. All controls/children/
deadlines remain; both corrected complete root gates passed.

Behavioral portable and signed storage-native red runs precede implementation;
the fixed-root cases compile first and run fully afterward. The failed native
record retains all six backing teardowns and outer cleanup, with old activation
controls passing, but remains unqualified. Fresh local review passed all 186
tooling tests, eleven race packages and 54 bounded fuzz targets. All 449
unaffected original Go files and 105 historical manifests preserve bytes.
The original journal publisher/initial close and state/system/startup fixtures,
scripts/checkers/runner are unchanged. The related original activation/startup
controls rerun fully; unrelated storage corpora retain their historical source
proof. See the [execution manifest](../testing/M2/restart-activation-retirement-manifest.json).

All owned resources are stopped and compiled artifacts removed; base/runtime
preservation and independent backing/domain/data/device/guest/host/supervisor
cleanup pass. Retained nonempty history/policy, configured startup, explicit
unclean/changed-boot/restore decisions, journaled mutations, native launch and
worker/supervisor/backend assembly remain pending. Runtime services/writes and
GitHub Actions stay disabled. Performance, commercial scale, whole-host rollback
and M1 manual accessibility remain unqualified.

## Retained-policy startup design boundary

The [policy-only clean restart design](../milestones/M2/retained-policy-startup.md)
was adopted in PR 306 and implemented privately in PR 307. The ordinary
metadata-only activation remains empty-ledger-only. The separate policy consumer
has storage and existing single-policy fixed-root receipts on both pinned FreeBSD
targets; complete multi-policy/history/concurrency/census/bounds acceptance still
needs candidate-specific evidence under issue 305.
Merged components do not qualify configured startup or add hardware support.

## Retained ownership policy startup candidate

The [adopted design](../milestones/M2/retained-policy-startup.md) has a private
implementation candidate with complete policy/member/system validation, all-job
refusal and original unused retirement. Ordinary metadata review remains empty-only.
[Storage qualification](../testing/M2/retained-policy-startup.md) passed on disposable
FreeBSD/amd64 15.1 and 14.5; its policy/physical-use/boot transfers remain synthetic.
Corrected source `35d32e5667cfec4416884f24164c26f864714513` also passed the
complete existing single-policy fixed-root suite on both releases, with actual
fixed positive producers, ten parents/580 controls per release, identical artifacts
and verified teardown; see the
[root receipt](../testing/M2/retained-policy-root-qualification-manifest.json).

The [child budget contract](../testing/M2/retained-policy-child-budget.md) records
independent contexts, the explicitly changed effective cumulative caller allowance
from 120 to the existing 150-second whole-child limit, and checked `GOMAXPROCS=1`
only in policy children. Each 90-second product operation and parent/process bound
is unchanged. Failed/partial sources stay unqualified in their original records.
Expanded multi-policy/mixed-history/concurrency/census/bounds acceptance, real
worker shutdown and configured runtime remain pending. These fixtures establish
no additional release, parallel execution, performance, hardware or commercial
support. Runtime writes remain disabled.

The [portable admission coverage](../testing/M2/retained-policy-admission.md)
checks supplied policy/member/system drift and both job formats in same-pool,
other-pool and mixed catalogs, preserving metadata and projected holders.
It changes no runtime behavior or native evidence. Expanded native mixed-history,
multiple-policy, concurrency, census and bounds acceptance remains pending.

The [native retained-history slice](../testing/M2/retained-policy-native-history.md)
extends disposable UFS/ZFS storage refusal fixtures to complete same/other-pool
and mixed ownership/job namespaces. Signed source `c883997fac4e49c52dcda888caec913c0be96112`
passed the expanded eight-parent/870-control gate on both pinned FreeBSD/amd64
15.1 and 14.5 releases, including ordinary-metadata positive controls and verified
teardown; the linked receipt preserves earlier superseded passes. It changes no
product code and preserves the distinction between
actual native metadata/leases and synthetic policy/physical-use/boot transfers.
Fixed-root mixed-history/multiple-policy, sparse-history combinations and the
remaining adopted acceptance families are separate.

The [native multiple-policy storage slice](../testing/M2/retained-policy-native-multiple.md)
declares two-policy lifecycle and last-policy failure checks on actual UFS/ZFS
metadata and leases, with synthetic policy/physical-use/boot transfers. Expanded
eight-parent/990-control gate passed on both pinned FreeBSD/amd64 15.1 and 14.5
targets at signed source `12a1326b8b55d4810663e1a9a48f703520c82488`, with
verified teardown. Its receipt preserves the failed initial fixture candidate and
signed canonical-comparison regression. It changes no product runtime
code and does not qualify fixed-root multiple data-pool composition or worker
shutdown. Remaining adopted acceptance families stay separate.


The [native two-pool fact fixture](../testing/M2/retained-policy-native-facts.md)
uses a scoped seven-disk disposable profile for two independent two-leaf mirrors,
preserving the existing five-disk default and conservative production topology
restriction. It checks fixed pool/provider/system collectors and validators with
actual GUID/member/scope baselines, plus copied last-policy mismatch denials.
Signed source `f199a0a7c9b5df0b5ceeb07adc9a10f235f5a574` passed both
pinned FreeBSD/amd64 15.1 and 14.5 gates with the identical checksum-bound
artifact, one parent/one normally waited child and 21 controls per release.
Complete fixture and host/supervisor teardown passed. Its
[receipt](../testing/M2/retained-policy-native-facts-manifest.json) preserves both
failed initial candidates and skipped second-release attempts. This changes no production
code; copied codec inputs outside product state confer no enrollment/startup
authority. Multiple-policy original leases, publication/retirement, concurrency,
workers, hardware/capacity/performance and broader release acceptance remain open.


The [original two-policy root review fixture](../testing/M2/retained-policy-native-review.md)
declares read-only original registration, review/observation and last-member
refusal on disposable UFS/ZFS metadata with two actual independent mirrors.
Signed source `88b837f026332e369fd983cd5c35dc98960d99eb` passed both pinned
FreeBSD/amd64 15.1 and 14.5 releases with the same checksum-bound artifact:
three parents, 135 controls and seven normally waited children per release,
retaining all previous fact/data controls. Complete metadata/data/device/guest/
host/supervisor teardown passed; the
[receipt](../testing/M2/retained-policy-native-review-manifest.json) binds the
executed source and original evidence. All seven earlier receipts remain unchanged. No production root API or activation authority is introduced;
original multi-policy activation/retirement and broader acceptance remain open.


The [original two-policy lifecycle fixture](../testing/M2/retained-policy-native-lifecycle.md)
declares valid fixed-factory activation, observation and unused retirement on UFS/
ZFS metadata, then a second process cycle from the same published closed history.
All three FreeBSD 15.1 candidates failed; native qualification remains blocked
for draft review. Its focused gate retains all three fact/review parents
and adds two lifecycle parents: five parents, 283 controls and thirteen normally
waited children per pinned release. The failed initial 279-control candidate
and the second affinity candidate remain unqualified. The final serial lab
experiment boots this suite alone with one emulated CPU and restricts lifecycle
processes to CPU 0, with actual kernel CPU-count/affinity checks. Other suites
retain the default two-CPU profile. Product code, time bounds and runtime write
denial are unchanged. This adds no configured startup, worker or launch authority;
remaining failure families and broader acceptance stay open.

The final one-CPU candidate also failed construction after 118.72 seconds, before
returning an owner; no lifecycle parent or 14.5 candidate qualifies. All three
failed runs had verified independent host teardown. The
[unqualified receipt](../testing/M2/retained-policy-native-lifecycle-manifest.json)
records source-bound failures/skips and passing portable checks separately.
A suitable disposable native timing investigation and complete passes on both
pinned releases remain required. Earlier accepted receipts are unchanged.

The [retained-policy cost diagnostic](../research/M2/policy-startup-costs.md) is
a declared read-only experiment for cumulative native launch/collector costs on
the disposable amd64/TCG lab. Both pinned releases completed the diagnostic; it cannot qualify the blocked
fixed-root lifecycle, product performance or another architecture. All nine
earlier receipts remain unchanged.

The [source-bound diagnostic receipt](../research/M2/policy-startup-costs-manifest.json)
preserves both rejected attempts, the previous single-release observation and the
final same-artifact release pair with complete teardown. Actual original-system
root/pool facts bind the release-specific read counts (22 or 28); metadata stages
run ZFS then UFS. Normal builds exclude the tagged diagnostic fixture. This is
not fixed-factory acceptance or a product performance result; all nine historical
retained-policy receipts and their failures/limits remain unchanged.

The [preserved lifecycle timeout analysis](../research/M2/policy-lifecycle-timeout.md)
locates the historical two-CPU 15.1 whole-child timeout in post-closed-publication
revalidation, waiting on the original guarded version probe. Its
[sanitized witness](../research/M2/policy-lifecycle-timeout-manifest.json) matches
the original failed log/record and executed source. This single snapshot verifies
no command duration, final journal bytes, completed close, released leases or
native acceptance; the other startup failures remain unlocated. No new VM run,
fixture/product change, deadline increase or architecture support claim. All ten
preceding receipts remain byte-identical. Complete original lifecycle gates on
both releases remain pending; any accelerated lab profile or fixture-budget
amendment needs separate declared review before use.

The [cumulative lifecycle fixture budget amendment](../milestones/M2/retained-policy-fixture-budgets.md)
was separately adopted through PR 319, merge
`aebfb2c8b85040154f6e70ffb3296bba543a9db9`. The
[implementation candidate](../testing/M2/retained-policy-lifecycle-budget.md) uses
330-second lifecycle children, an 18-minute lifecycle parent work context and a
40-minute lifecycle process phase. Existing caller/product/native limits, cleanup
contexts, lab profile and all 283 controls remain; six actual budget assertions
require 289 controls on each release. Other suites retain their limits. Both
complete native lifecycle gates remain pending; portable checks/design approval
are not native behavior or production latency/capacity evidence. Runtime writes
stay disabled, and all eleven earlier receipts retain their original bytes/limits.

The [implementation receipt](../testing/M2/retained-policy-lifecycle-budget-manifest.json)
records signed source `6c64143132bae6fdbde33c71c646ababb8987633`: mandatory full
portable review passed (209 tooling tests, eleven race packages, 54 fuzz targets),
but the FreeBSD/amd64 15.1 one-CPU TCG native run failed. Facts and both review
parents completed; the first UFS lifecycle child's unchanged startup caller
expired at 120.01s before the 330-second whole-child limit. FreeBSD 14.5 was not
attempted under the adopted stop rule. No complete lifecycle vector or broader
acceptance is claimed. Independent host teardown and preservation checks passed;
the incomplete in-guest parent teardown remains unverified. Startup investigation
on the actual original path remains necessary; caller/product limits stay fixed.

The [original startup deadline analysis](../research/M2/policy-startup-deadline.md)
verifies that exact failed source/log/result and 26 source assertions across eight
files, with all twelve earlier policy receipts unchanged. No stack or internal
review/activation timing was captured. A shared 120-second caller clamps nested
90-second operations; the reported error cannot locate a probe, select an internal
stage or prove no publication. The [sanitized witness](../research/M2/policy-startup-deadline-manifest.json)
preserves those limits. A proposed diagnostic samples bounded private stacks
around one original startup call, with unchanged product/caller/native limits
and separate completeness/cleanup checks. It requires explicit adoption through
issue 321 before implementation/execution. No new native run, runtime or fixture
change is made; both release lifecycle gates and broader acceptance stay pending.

PR 322 adopted that sampling method at merge
`c481cbbb7b17c592f61bb7cff506f475c071cbd4`. The
[diagnostic implementation](../research/M2/policy-startup-stack.md) adds tagged
test-only snapshots around one original startup call on the disposable 15.1 UFS
profile. It retains the 120-second caller, 90-second product operations, original
native producers/guards, default 150-second child/480-second parent/18-minute
phase and independent cleanup. One parent/two children/all 42 controls are
required for diagnostic completeness, never native acceptance. The first source
`ec92537b281c0d4465c3a3cfda2b56979e4f93b7` failed original 15.1 UFS seed setup at
14.95s: the runner omitted the original closed-startup fixture opt-in. Startup and
sampling were not reached; no final byte/control/guest cleanup vector qualifies.
[Sanitized failed receipt](../research/M2/policy-startup-stack-manifest.json)
preserves that failure, complete independent host/device/supervisor teardown and
all thirteen earlier unchanged receipts. The registration/preflight correction
passes a portable regression but has **not executed natively**. The candidate is
a draft; diagnostic completeness and native acceptance remain false. No raw
stacks were captured or copied. Neither sampler nor setup correction enables
runtime writes or completes issue 323/305/139; 14.5 remains unattempted.


The corrected merged source `2d78311dbf7c71678b02f48f2a3488a4c8a737fa` completed
the focused 15.1 UFS startup diagnostic: one parent at 216.09s, two normally waited
children and all 42 controls, with original metadata/fact and independent host/
device/supervisor teardown and preservation. The
[qualification receipt](../research/M2/policy-startup-stack-qualification-manifest.json)
source-maps all three guest-only snapshots and retains all fourteen preceding
receipts, including the unqualified original setup failure. Earlier pending/draft
statements retain that historical candidate boundary.

Actual startup still failed at 120.010624s with deadline errors and no returned
owner. Snapshots locate review at 30s, activation's pre-publication inspection at
75s and its post-publication inspection at 110s; final journal bytes changed from
closed generation6 to active generation7, with original ledger/nonjournal bytes
preserved and child leases released. No command duration, exact failing probe or
causal performance/emulation conclusion is established. Diagnostic completeness
is true, **native lifecycle acceptance remains false**. Only research issue323
can complete on acceptance of its receipt; owner305/parent139, both full lifecycle
release gates and broader acceptance remain open. No 14.5 comparison, production
behavior/limit/guard change, retry, service or runtime writer was introduced.

## Original startup inspection and proposed caller envelope

The [offline review](../research/M2/policy-startup-inspection.md) and
[source-bound manifest](../research/M2/policy-startup-inspection-manifest.json)
replay completed PR 325 diagnostic evidence without a new native run. All fifteen
prior receipts are byte-identical. Source ordering and point capture intervals
prove that the existing 120s caller clipped activation's own 90s allowance in that
observed call. Four full inspections on a complete-success policy path protect
different drift intervals; static callback counts are not actual failed-run
command counts or durations. Final active journal/no returned owner remains
post-publication failure with explicit lease release, not clean retirement or
retry clearance. No exact failing probe, causal emulation or performance claim.

Issue 326 proposes a separate test-only 180s caller/210s child on the unchanged
pinned 15.1 one-CPU QEMU/TCG UFS fixture, with all 42 diagnostic controls and
unchanged product 90 / 90/native/cleanup limits. It requires explicit maintainer
adoption before implementation/execution and a separate strict profile/consumer.
Original trace and full lifecycle profiles remain unchanged. No new support,
hardware, client, full lifecycle or release acceptance is established; native
lifecycle acceptance is false and runtime writes remain disabled.

## Separate adopted startup caller-envelope candidate

PR 327 adopted the [fixture-only 180/210 experiment](../research/M2/policy-startup-inspection.md).
The [implementation contract](../research/M2/policy-startup-envelope.md) preserves
product 90/90/native bounds, all 42 controls, one fresh 15.1 UFS seed and original
fixed factory/producer/registry semantics. Separate strict profile/consumer and
portable tests reject old/new evidence interchange, renewal, checksum/source
mismatch and incomplete teardown. Original trace 120/150 and full lifecycle
profiles and all 16 preceding receipts remain unchanged. Native completeness
requires its own candidate receipt; no support or lifecycle acceptance follows
from implementation/compilation. Runtime writes remain disabled.

The separate [candidate receipt](../research/M2/policy-startup-envelope-manifest.json)
records one 15.1 parent at 138.50s, two normal children/all 42 controls and verified
original/independent cleanup. Actual startup succeeded at 84.436750s with owner
returned, followed only by original Close: final closed 6→active 7 journal, preserved
ledger/nonjournal bytes and released locks. Two source-mapped point captures
(68 frames) and one honest early-return skip complete the diagnostic. The return
precedes the old 120s deadline, so this does not establish that a wider caller
caused success or qualify performance. Diagnostic completeness is true; native
lifecycle acceptance remains false. Both original full release lifecycle gates/
retirement/second cycle remain pending; all 16 prior receipts stay immutable and
14.5 was not attempted. No runtime writer or retry authority follows.

## Original lifecycle qualification after diagnostic acceptance

The [unchanged-profile follow-up](../testing/M2/retained-policy-lifecycle-qualification.md)
and [source-bound receipt](../testing/M2/retained-policy-lifecycle-qualification-manifest.json)
record merged source `c9b01533a8c3e343c2cc9dd176ce35f12ad9aed4` on disposable
15.1. Facts/UFS review/ZFS review passed at 13.57/157.82/180.70 seconds: only the
three-parent/135-control/seven-child retained prefix is strict-complete.
The UFS lifecycle parent failed at 372.68 seconds when its second (`restart`)
child's startup caller expired at 120.02 seconds. Source ordering establishes
that the first child's exact control vector, closed generation+2 successor,
unchanged ledger and released leases were checked before entering restart;
its successful output and stage times are not independently retained. That
partial inference does not qualify the parent or whole release vector.

All original 120-second startup, 90-second product and 330/1080/40-minute fixture
limits and native checks remain unchanged. No independent final metadata readback
establishes the failed second cycle's publication state or causal failing probe.
ZFS lifecycle and 14.5 were not attempted under the stop rule. Independent host/
device/image/key/binary/supervisor teardown and base/runtime preservation passed;
the incomplete lifecycle guest cleanup vectors remain unverified. All seventeen
prior policy receipts remain byte-identical. Both full five-parent/289-control/
thirteen-child release gates and issues 305/139 remain open; no hardware,
performance, support or runtime write claim is added.

## Original lifecycle caller composition historical proposal

[Issue 331's offline review](../research/M2/policy-lifecycle-caller.md) and
[source-bound replay](../research/M2/policy-lifecycle-caller-manifest.json) preserve
the original second-cycle failure and both earlier diagnostic candidates without
a new native run. Same source/factory in both cycles does not prove equal duration.
The current helper lacks a separate pre-cancellation caller-error observation and
retained successful stage output; the earliest expired context and failed second
cycle's publication state remain unresolved. The earlier sampled call proves
clamping only in that call, and the separate 180/210 success before 120 seconds
does not establish a causal wider-caller fix.

The unadopted fixture-only proposal is one absolute startup caller 180s, lifecycle
child 390s, parent work 1200s and process phase 44m, retaining product/native limits,
guards and existing profiles elsewhere. Four actual new caller assertions would
raise the complete inventory from 289 to 293, with the same five parents/thirteen
children and forty ordered sanitized scalar stage observations per release.
No new profile or observation is implemented or qualified. All eighteen historical
receipts remain exact; failed/skipped/unverified boundaries and issues 305/139
stay open. Explicit decision through issue 331's reviewed PR is required before
implementation/execution. No runtime/support/performance or infrastructure change.

## Adopted original lifecycle caller fixture implementation

PR 332 adopted the fixture-only 180/390/1200/44 profile. The
[implementation and candidate evidence](../testing/M2/retained-policy-lifecycle-caller.md)
add original caller budget assertions, ordered sanitized scalar observations
before cancellation, successful child extraction and interrupted executable
cleanup. Strict acceptance requires both pinned FreeBSD/amd64 releases, five
parents/293 controls/thirteen normal children and forty stage observations each.
The [candidate receipt](../testing/M2/retained-policy-lifecycle-caller-manifest.json)
records a 15.1 first UFS startup failure at 126.708 seconds: operation deadline
error, original caller still unexpired, no returned owner. Facts/UFS/ZFS reviews
passed their strict 135-control prefix; only one actual partial stage row is
retained. No lifecycle vector or 293-control gate passed, and ZFS lifecycle/14.5
were not attempted. Independent host/device/supervisor cleanup passed; incomplete
lifecycle guest vectors remain unverified. The failing nested boundary and final
publication state are not established. Product
90-second operations, collector/cleanup limits, other diagnostic profiles and
normal runtime builds remain unchanged. All nineteen preceding policy receipts
retain their failed/skipped/unverified boundaries. Issues 305/139, fault families,
worker provenance, runtime writes and release/hardware/performance gates remain
separate. No support claim follows from the fixture amendment.

## Focused original startup operation timeout investigation

The [investigation](../research/M2/policy-startup-operation-timeout.md) reuses the
already adopted separate 180/210 caller-envelope diagnostic once on fresh 15.1
fixtures, under issue 305. PR 333's actual operation deadline with its original
caller still live does not identify a nested timer or final publication state.
Product, fixture, native producer and lab profiles remain unchanged. The existing
42-control diagnostic consumer, sanitized source samples, independent final
journal readback and complete teardown are required; see the candidate observations below.
This cannot qualify either complete 293-control lifecycle release gate, infer
causal performance or accept runtime writes, hardware or production support.

The [executed candidate receipt](../research/M2/policy-startup-operation-timeout-manifest.json)
records one completed 15.1 UFS diagnostic parent (200.29s), two normal children and
all 42 controls. Startup failed at 121.635881999s with operation deadline, original
180-second caller still live and no owner. Samples at 30/75/110s locate original
review, second pre-publication activation inspection and post-publication
inspection. Source/point bounds show the caller did not clip activation's own
90-second context in this call; the earliest nested timeout remains unknown.
Independent final journal readback is active generation 7 from closed 6, with
ledger/nonjournal preservation, released leases and complete guest/host cleanup.
Diagnostic completeness true is separate from operation success false and native
lifecycle acceptance false. This is a fresh standalone fixture with the identical
PR 333 binary; it cannot reconstruct that earlier failure's final journal or
substitute for either full lifecycle gate. Forty-three source assertions and
compiler-bound frames, all twenty immutable prior receipts and scoped local
baseline review are recorded. No repeat/14.5/full lifecycle or support claim.

## Proposed startup deadline return-path diagnostic

[Research issue 335's proposal](../research/M2/policy-startup-timeout-provenance.md)
adds no implementation or native execution. Its [offline replay](../research/M2/policy-startup-timeout-provenance-manifest.json)
rebinds PR 334's unsuccessful post-publication startup and complete 42-control
diagnostic, preserving all twenty-one preceding policy receipts. The proposed
fixture-enabled/tagged error annotations would retain exact normal-build and
disabled error identity, original 90/45/10-second contexts and pre-cancel return
snapshots; no budget, native producer or safety-check change. Its separate
50-control one-parent/two-child diagnostic would keep the adopted 180/210/480/18
profile and require independent final journal/cleanup, never native lifecycle
acceptance. Instrumentation overhead and ambiguous/inherited deadline observations
preclude exact production timing or earliest-timer causal claims. Explicit
adoption is required before implementation/execution. Both complete lifecycle
release gates, runtime writes and hardware/performance/release support remain
pending. This proposal needs no new home-lab infrastructure.


## Portable deadline provenance adapter

PR 336 adopted the [fixture-only method](../research/M2/policy-startup-timeout-provenance.md).
[Issue 337's portable prerequisite](../testing/M2/deadline-provenance-core.md)
adds an ordinary-build identity adapter and tag-only enablement, immutable
pre-cancel scalar frames and bounded extraction. Portable tests exercise original
error semantics, local/inherited/overlapping observations, real cancellation and
malformed/ambiguous/cyclic/overflow handling. Disabled calls collect no context
errors/deadlines or clocks and allocate no records. Normal builds exclude the
annotation/enablement/serialization types. FreeBSD cross-compilation verifies
build selection; it is not native execution.

In issue 337's prerequisite, no original product return sites called the adapter. Existing native factory,
registration, producers, timers, fixtures, consumers and 22 prior policy receipts
are preserved. Native instrumentation and the separate strict 50-control fixture
still need implementation, review and the one adopted fresh 15.1 diagnostic.
Both full lifecycle release gates, runtime writes, client/browser, hardware,
performance and release acceptance remain pending. No lab VM or service is started
for this portable prerequisite; existing failed/skipped/unverified evidence remains.

## Original deadline return-site integration

[Issue 339's bounded component](../testing/M2/deadline-return-sites.md) connects the
merged adapter to the nine original review/activation/collector/command scopes.
Ordinary and tagged-disabled errors retain identity. Explicit enabled return
snapshots precede cancellation; guard frames invent no child, and provider reads
retain their original system-command scope. Existing timers, producers, budgets,
leases, publication, registry and release remain unchanged. Portable placement
tests and normal/tagged FreeBSD host/storage cross-builds are separate from native
execution. All 23 preceding policy receipts and native fixture/consumer sources
remain intact. Strict 50-control fixture/consumer and one fresh 15.1 diagnostic
remain pending, along with both complete lifecycle gates and all broader runtime,
client/browser, recovery, hardware/performance and release acceptance. No VM or
service is started for this bounded component; runtime writes stay disabled.

## Strict deadline provenance consumer

[Issue 341's offline component](../testing/M2/deadline-provenance-consumer.md)
requires the adopted 50 controls and externally supplied source/compiler/artifact
checksums for one canonical sanitized transcript. It independently checks scalar
trace semantics and original scope/deadline ordering, then reuses the unchanged
envelope consumer for original samples, journal and teardown. Incomplete states
are retained with diagnostic completeness false; native acceptance is always
false. Synthetic parser and CLI tests establish no native observation or support.
All 24 preceding receipts, original product/fixture/runner/consumer sources and
timers remain unchanged. Native fixture/runner, one fresh 15.1 diagnostic, both
complete lifecycle gates and all broader runtime/client/browser/recovery/hardware/
performance/release acceptance remain pending. No VM or service is started.

## Deadline provenance runner input binding

[Issue 343's offline helper](../testing/M2/deadline-provenance-candidate.md)
checks clean signed/DCO source before and after validation, hashes actual opened
compiler/artifact/transcript files and uses the unchanged strict 50-control
consumer. Incomplete required traces retain sanitized evidence and fail the
runner boundary; native acceptance remains false. Portable tests use disposable
synthetic files only. Source/file identity is not build or native execution
attestation. All 25 prior policy receipts and existing product/fixture/consumer/
qualification-runner sources are unchanged. Tagged fixture, independent build,
source isolation and full runner wiring precede the one adopted fresh 15.1
diagnostic. No new native suite, VM, service or runtime interface is added; both
full lifecycle gates and all broader acceptance remain pending, with runtime
writes disabled.

## Separate tagged deadline provenance fixture and runner

[Issue 345's implementation](../testing/M2/deadline-provenance-fixture.md)
adds a separate FreeBSD/native-tag-only parent and diagnostic child around the
one original factory call. The original facts child, all 42 prior controls and
adopted bounds remain; five checked child and three parent controls make the
declared 50-control inventory. Original contexts and immutable pre-cancel frames
are retained. A bounded tag-only Error/Is/As verifier and exact child/scalar
codecs do not enable a runtime interface.

The local runner independently cross-builds ordinary/tagged FreeBSD binaries with
compiler file-selection proof, binds actual files/source to the strict consumer,
retains the entire framed parent and refuses incomplete attribution. Normal and
interruption cleanup include both new owned executable names. Diagnostic
completeness never accepts native lifecycle behavior. Portable helper/runner,
race/fuzz and cross-build evidence remain separate from actual native execution.
All 26 preceding receipts, original product/fixture/consumer/caller/sampler sources
and timers are preserved. No VM or service is started by this offline slice.
The one fresh reviewed 15.1 diagnostic, both full lifecycle gates and every wider
native/client/browser/recovery/hardware/performance/release gate remain pending;
runtime writes remain disabled.

## One fresh startup return-path diagnostic

[Issue 347's candidate](../research/M2/policy-startup-return-path.md) records the
adopted one fresh prebuilt FreeBSD 15.1 return-path observation after merged
fixture/runner PR 346. Preserve the one-CPU/6GiB/seven-device 180/210/480/18
profile, original operation and exact 50-control contract. Source/build binding,
diagnostic completeness and independent teardown remain separate from original
startup success and native lifecycle acceptance. Failed or incomplete evidence
remains unqualified. No other release, retry, runtime behavior or support claim
is introduced; both complete lifecycle and broader release gates remain open.

The recorded single candidate passed the full 50-control diagnostic and all
independent preservation/teardown gates. Startup returned an owner without error
at 105.111880999s; parent elapsed 173.35s. The immutable trace is explicit success
with no error frames; 30/75s samples were located and the 110s sample was honestly
skipped. Final original journal is active generation 7. This does not reproduce
or explain the earlier deadline failure, exercise native expired return contexts
or establish durable idle retirement or full lifecycle acceptance. No second
attempt or release followed; see the candidate's source-bound receipt.

## Reviewed dashboard host candidate preparation

The [host candidate builder](../testing/dashboards/host-candidate-build.md) binds
clean signed/DCO source, actual local review and the existing pinned compiler to
archive-isolated FreeBSD/amd64/v1 management, projection-helper and command-fixture
artifacts. Portable contract tests and unexecuted cross-builds establish this
development prerequisite only. Shared hashes for 15.1/14.5 do not establish either
release compatibility. Native execution, original fixture/control/guest/host
teardown and candidate-to-executed-artifact binding remain gated; historical
receipts retain their original scope. No runtime, workflow, service or operator
storage changes; broader acceptance and runtime writes remain unchanged.

## Dashboard guest artifact preflight prerequisite

The [test-only observer](../testing/dashboards/guest-artifact-observations.md)
reads the three fixed original executables and build metadata through stable
bounded descriptors, binds the controller file identity, and refuses target/compiler
or byte mutation. A separate inactive FreeBSD preflight collects running
kernel/installed userland, ZFS and physical memory facts using bounded fixed base commands.
Portable file/parser tests and an unexecuted cross-build do not qualify native
behavior, executed process identity, trusted host provenance or performance.
The host's trusted candidate comparison, actual launches, original fixture/control
and complete guest/host teardown binding remain required before both-release execution.
No runtime, source limit, performance guard, resource validator, workload budget,
service or dependency changes. Historical receipts and unresolved lifecycle,
manual browser, hardware/commercial and release gates remain authoritative;
runtime writes stay disabled.

## Host dashboard preflight binding prerequisite

The [inactive host module](../testing/dashboards/host-preflight-binding.md) compares
original guest artifact/compiler/release observations with actual independently
reverified source/review/compiler/archive/build files and the original owned
loopback-command supervisor. Full signed-tree archive/blob/mode coverage, strict
standalone output, exact command identity and original completion ordering are
required; altered or incomplete records fail closed. Synthetic guest records
exercise portable refusal behavior only. Actual host candidate revalidation and
an unexecuted FreeBSD cross-build do not establish transferred/executed identity,
native controls, performance or guest/host teardown. Those bindings and trusted
runner assembly remain required before fresh both-release execution. No runtime,
resource guard, native fixture, validator, service, dependency or workflow changes;
historical receipts, lifecycle uncertainty and manual/browser/hardware/commercial/
release gates remain authoritative. Runtime writes stay disabled.

## Disposable native storage cleanup prerequisite (2026-10-12)

The [test-only fixture](../testing/dashboards/native-storage-cleanup.md) now
rechecks its original file-backed md association and pool GUID before destructive
cleanup, then requires bounded successful full listings to prove absence. Failed
inspection is uncertainty, never absence; no force, alternate storage action or
operator storage is used. The final cleanup callback may emit a sanitized scoped
storage observation after actual removal and preserved property checks. It cannot
establish process descendants/socket, whole guest or host teardown, resource or
release acceptance. Portable synthetic command tests and unexecuted cross-builds
qualify test-controller implementation only. Native both-release behavior and
complete independently bound execution/cleanup receipts remain pending. Runtime,
legacy/strict validators, performance execution guards and historical receipts
remain unchanged; writes remain disabled.

## Original dashboard fixture/control prerequisite (2026-10-12)

The [test-only ledger](../testing/dashboards/control-observations.md) captures
detached original fixture counts/digests before timed requests and records only
complete raw-validated phases and ordered completed boundary/native controls.
Native owned GUID comparisons are counted at their original assertion loop.
A sanitized parent observation is emitted after successful subtests/cleanup;
invalid/changed/duplicate input cannot be retried into a pass. This is partial
controller evidence, not the strict full control record, native execution or
whole guest/pair descendants/socket/host cleanup acceptance. Portable synthetic
behavioral checks and unexecuted FreeBSD cross-build qualify implementation only.
Existing resource budgets, native recovery controls, legacy/strict validators,
performance execution guards and historical receipts remain unchanged. Both-release
native resources and full independent runner/cleanup binding remain pending;
runtime writes remain disabled and broader gates remain open.

## Focused dashboard failure diagnosis (2026-10-13)

The [bounded research probe](../research/dashboards/native-focused-diagnostics.md)
adds fixed non-sensitive failure classifications and a reduced test-only native
JSON/HTML comparison. Original predicates and resource budgets remain unchanged.
Portable regressions and affected-package race review passed. A source-bound
15.1 short probe completed three modes with 150 HTML predicates; a separate
original-timing native-small case reproduced 600 first table failures / 400 dataset
successes. Exact mismatch cause remains unknown. Reduced sequential responses and
a failed partial parent do not qualify resources; 14.5 was not executed. No runtime behavior, support
claim, dependency or historical receipt changes. Issue 382 remains open.

The [original table-check diagnosis](../research/dashboards/table-location-diagnosis.md) preserves the existing oracle while separating fixed failure checks; portable maximum-page profiles remain research, with no new native qualification claim.

Pool/dataset HTML pages now materialize detail facts only for a matching selected
row. Exact selected detail, default/500-row tables, comparisons and full/HTMX
query semantics retain portable regression coverage. The native diagnostic's
initial 1,000 predicates passed but replacements failed on exact Allocated,
Used/Available cells; no later optimization, resource-budget or both-release
acceptance follows. See the [source boundaries](../research/dashboards/table-location-diagnosis.md).

The [native value-invariance probe](../research/dashboards/native-value-invariance.md)
separates original fixture ownership from other disposable-guest storage and retains
fixed expectations. It is test-only research, including a bounded disposable scratch
write; no product protocol, privilege, hardware scope or resource acceptance changes.


The native invariance diagnostic completed on disposable FreeBSD 15.1 with
independently verified bounded guest/host cleanup. Receipt/sync/refresh changed
other guest accounting while all 100 owned datasets and their pool stayed unchanged;
current cached values matched independent native observations. The frozen oracle
still rejected 147 of 200 complete responses. Full resources/14.5 remain unqualified.
The [proposed generation-bound oracle requirement](../design/dashboards/native-invariance-correction.md)
is Draft, with no adopted mechanism or runtime behavior change.


The [native witness binding review packet](../design/dashboards/native-witness-binding-EDD.md)
proposes a disposable root-owned original-wire broker using the existing helper
request/generation ID. Product artifacts, APIs and privilege policy remain unchanged;
no broker/native ABI/handoff/performance support is claimed. Independent decoding,
publication confirmation, actual/front socket recovery, bounded custody and augmented
instrumentation resource gates require the accompanying Test Design after adoption.
Existing runtime writes and broader native/browser/release acceptance remain pending.

The [inactive original-witness fixture](../testing/dashboards/native-witness-fixture.md)
adds independent portable provenance checks and a FreeBSD-only disposable broker.
Candidate a352448 completed reduced peer/descriptor/publication and recovery observations
on both pinned disposable amd64 releases, with original cleanup readback. Earlier
recovery failure remains unexplained; complete fault/custody/calibration, augmented
resources and both-release resource acceptance remain unqualified. The implementation
is a draft and the resource runner remains on its existing path.
No new runtime or hardware support claim follows.

The [witness rejection custody correction](../testing/dashboards/witness-rejection-custody.md)
retains interrupted/over-budget prefixes, denies cancelled publication and preserves
fixed rejection stages in private test receipts. Four injected tmpfs custody cases
passed in the reduced suite on disposable FreeBSD 15.1 and 14.5, with all 21
archived originals independently decoded and guest/host teardown verified. Product
protocol/runtime compatibility is unchanged, and complete cancellation/calibration,
augmented resources, unexplained recovery and release gates stay open.

The [batched witness support](../testing/dashboards/witness-qualification-batch.md)
adds test-only augmented resource arithmetic, source-bound response coverage,
additional native descriptor/custody/physical-ENOSPC controls and a direct/broker
cadence diagnostic. Six reduced native attempts produced two passes and four failures;
the passes are different source candidates. Forty transferred original responses
passed independent verification for those individual runs. Connector accounting and
projection sampler command rejections remain unresolved; complete native 005/006,
sampling and resources are unqualified. The canonical resource runner stays inactive
and runtime/client/hardware support claims are unchanged.


The PR 390 diagnostic continuation bounds native sampler output during capture
and distinguishes original command exit, deadline, cancellation, overflow, start
and I/O failure; connector rejections retain their wait/context stage. Portable
subprocess regressions and both reduced native suites pass at `7a5490e`, with
40 independently reopened responses, original teardown and pinned preservation.
The [continuation record](../testing/dashboards/witness-qualification-batch.md)
retains 83/46 unobserved nominal projection intervals on 15.1/14.5; complete
sampling/native/resource acceptance remains open. Earlier rejection causes are
unresolved. These diagnostics retain existing deadline/cadence/budgets and add
no runtime or hardware support claim.


The [focused projection profile](../testing/dashboards/witness-qualification-batch.md)
adds a separately retained failed 15.1 diagnostic: deadline-envelope rejection
with zero child exit and a 2.42-second complete command step. Startup-inclusive
CPU-profile totals do not establish the cause of missing sampling intervals.
No broader native/resource acceptance or runtime support is claimed.


The direct-kernel sampler candidate uses actual base-header kinfo offsets/widths
and observed page size, with portable malformed-record/overflow regressions and
a prepared native ps comparison on a stopped disposable idle fixture. No product
process is paused; native execution and sampling completeness remain pending.
The canonical resource runner and runtime support claims remain unchanged.

The initial direct collector's f567543 native attempt failed at an incorrectly
assumed child-query name. The correction uses observed process-table MIB values
and fixed-buffer decoding, rejects oversized/partial/duplicate tables, and retains
only fixture-role inputs privately. Corrected native execution is pending.

The [corrected kernel sampler](../testing/dashboards/witness-qualification-batch.md)
passed both reduced native suites at 893cb60, actual header/unit comparisons and
40 independently reopened responses. It uses observed numeric query identifiers
and a fixed 64 KiB buffer, with original guest/host teardown and preserved pins.
Projection timing retains 16/26 unobserved nominal intervals on 15.1/14.5; complete
sampling/native/resource acceptance remains open. It adds no runtime support claim.

The inactive dashboard witness fixture's independent sampler child requires the
same actual-header FreeBSD/amd64 ABI probe. It records controller and sampler
costs separately, preserves closing-window cadence gaps, and binds its private
original file and all-started wait usage to the original fixture artifact.
Native EOF/SIGKILL controls and both pinned releases must supply source-bound
receipts before claiming this candidate; full resource acceptance remains open.

Connector qualification now verifies the original child artifact and kernel
lifetime on both sides of its inherited bootstrap channel before descriptor
handoff. A real dropped-credential wrong-artifact control must deny before connect.
That verification's actual CPU/RSS and collection overhead remain included; zero
wait high-water remains a rejection rather than a measurement substitute.

The [final independent-owner manifest](../testing/dashboards/witness-independent-owner-manifest.json)
records same-source reduced fixture passes on pinned disposable FreeBSD 15.1 and
14.5, all-started sampler/connector accounting and 40 independently reopened
responses. All 15.1 schedule windows had no missing/duplicate/late intervals;
14.5 retains two small-mode and four projection gaps with one late read each.
This supports review of inactive instrumentation, not complete cadence, resource,
latency, interruption, hardware or release acceptance. The canonical runner stays
inactive; runtime writes remain disabled.

The [original observer interruption controls](../testing/dashboards/witness-observer-interruption.md)
are inactive FreeBSD/amd64 fixtures using actual base-header credentials/process
observations. Twelve capture/sealed/forward/metadata cases require actual observer
SIGTERM/SIGKILL/fault-channel loss, original-prefix custody, wait accounting and
complete teardown on both pinned disposable releases. These controls do not claim
controller/connector death, complete native 005, cadence or resource acceptance.
Normal/timed runs have no fault barriers; product behavior stays read-only.

The [observer-interruption manifest](../testing/dashboards/witness-observer-interruption-manifest.json)
records the same reviewed source passing an ordinary broker control and twelve
actual observer capture/sealed/forward/metadata adverse cases on FreeBSD 15.1
and 14.5, with independent original custody/usage readback and verified teardown.
Signal loss is distinct from a retained failed EOF receipt. Full native 005,
controller/connector death, cadence and resource acceptance remain open.

The [original connector interruption controls](../testing/dashboards/witness-connector-interruption.md)
cover the actual credential-dropped connector before helper connection and after
validated descriptor handoff. SIGTERM, SIGKILL, actual IPC EOF and successful
release require distinct original waits, all-started accounting and full owned
teardown on both pinned disposable FreeBSD releases. An uninjected broker control
checks ordinary publication. No connector lifetime is invented after its exit;
controller interruption, full native 005, cadence and resource acceptance remain
open. The canonical resource runner remains inactive and runtime writes denied.

The [connector-interruption manifest](../testing/dashboards/witness-connector-interruption-manifest.json)
retains two failed 15.1 predecessors plus a corrected reviewed source passing all
eight boundary cases and an uninjected broker control on both 15.1 and 14.5.
Independent readback verified sixteen passing original waits and six complete
producer responses, with original guest/host teardown and pinned preservation.
The earlier negative receipt sentinel and ordinary post-handoff failure exits stay
failed; later passes do not reconstruct missing original inputs. This establishes
inactive connector-control evidence only, with the broader gates still open.

The [ancillary rejection fixture](../testing/dashboards/witness-ancillary-rejection.md)
requires exact private-channel EOF after the original connector wait, before any
producer request. Fixed native fault cases cover replayed/extra rights or bytes,
truncation, wrong tags/types/endpoints and EOF, with an uninjected publication
control. A separate bounded descriptor census restores original limits before
product startup. Both pinned releases and complete owned teardown remain required;
this inactive test support does not enable resource qualification or runtime writes.

The [ancillary-rejection manifest](../testing/dashboards/witness-ancillary-rejection-manifest.json)
records the same reviewed source passing ten native connector rejection cases,
an uninjected publication control and four descriptor-control groups on both
15.1 and 14.5. Independent readback verified original rejection/custody/accounting,
exact descriptor-limit restoration and full owned guest/host teardown. Twenty
adverse cases produced no producer originals; both normal controls confirmed
actual publication. Historical limits and broader acceptance gates remain open.

The [full-scale custody capacity fixture](../testing/dashboards/witness-custody-capacity.md)
uses original FreeBSD tmpfs/file objects for 32 complete attempts, actual single-active
rejection, unchanged raw/archive limits and full 320 MiB physical exhaustion. It
fills real bytes/counts and preserves prefixes; no seeded counters or reduced mount.
Synthetic data remains custody evidence, with broker/controller/resource integration
and broader gates open. No ZFS/md or operator storage is used by this fixture.

The full-size custody fixture preserves both failed 15.1 physical-fill predecessors;
failed-write progress is distinct from observed original file size. Neither
predecessor establishes physical-exhaustion acceptance. See the capacity runbook.

The [capacity manifest](../testing/dashboards/witness-custody-capacity-manifest.json)
records all five full-size synthetic custody controls passing at one reviewed
source on both pinned releases, with full original-byte readback and exact
guest/host teardown. Both failed 15.1 predecessors remain failed; wider native
broker/controller/resource, browser, hardware and release acceptance remains open.

The [native control-channel fixture](../testing/dashboards/witness-control-channel.md)
requires malformed/closed private controls to invalidate candidate qualification
and cached originals while preserving actual producer files. Exact normal bounds
and original helper/configuration remain required; controller process death and
full broker/resource acceptance are separate pending gates.

The control-channel batch distinguishes full containment matrices from focused
typed-control receipt validation. Earlier unsupported-operation injection hashes
refer to the compact template; recorded actual typed bytes have separate
source-bound evidence. No historical observation is upgraded.

The [control-channel manifest](../testing/dashboards/witness-control-channel-manifest.json)
records nine adverse cases and an exact-cap valid control passing on both pinned
releases, followed by both-release focused validation of actual typed-control
receipts at a later source. Sources/scopes stay separate; earlier template hashes
and the failed EOF predecessor are not upgraded. Producer-byte readback and
guest/host teardown passed. Full controller-death/resource acceptance stays open.

The [actual controller-interruption fixture](../testing/dashboards/witness-controller-interruption.md)
uses a separately surviving original FreeBSD owner for controller SIGTERM/SIGKILL
at capture, sealed, forward and metadata boundaries. It preserves adopted observer
waits and terminal/original custody before exact teardown. This test-only lifetime
boundary adds no product interface or service; broader resource and release gates
remain open, and normal runtime write denial stays unchanged.

The controller fixture retains its failed first 15.1 matrix with unverified guest
cleanup and missing adverse byte/wait exports; complete host teardown does not
upgrade that result. Raw controller waits and validated index-sidecar custody
have separate corrections; the connector wait representation stays unchanged.

The [controller-interruption manifest](../testing/dashboards/witness-controller-interruption-manifest.json)
records eight actual controller signals plus a normal publication/stop control
passing on both pinned releases at one reviewed source. Adopted observer waits,
failed terminal custody, original-byte readback and guest/host teardown passed.
Loss of the surviving owner, full broker/resource and broader acceptance stay open.

[Broker admission controls](../testing/dashboards/witness-broker-admission.md)
exercise real caller attempt capacity and permanent denial after observer failure.
The [source-bound manifest](../testing/dashboards/witness-broker-admission-manifest.json)
retains six historical failed 15.1 predecessors and mixed current-source results.
Admission denial, native-small attempt capacity and affected transport matrices
pass on both pinned releases. Full projection capacity passes on 15.1; 14.5 fails
`producer-forward` after five captures, with four delivered and one complete but
undelivered original. All current guest/host teardown passed. The 14.5 gate remains
unqualified; broader resource/support acceptance and activation stay open.

[Forwarding diagnostics](../testing/dashboards/witness-forward-diagnostics.md)
retain accepted-prefix byte/hash, bounded OS error and original observer deadline/actor
observations without granting publication authority. Focused native controls and
source-bound readback remain separate from the failed 14.5 full-capacity gate.
The canonical resource runner stays inactive and runtime writes remain denied.

The [forwarding diagnostic manifest](../testing/dashboards/witness-forward-diagnostics-manifest.json)
records focused normal native-small/projection publications, actual manager-loss
broken-pipe receipts and isolated expired-socket classification passing on both
pinned releases. Original-byte readback and guest/host teardown passed. These
results leave the prior 14.5 full-capacity failure unexplained and unqualified;
actual collection expiry/cancellation, full resource/support and activation gates
remain open. All 168 historical manifests remain unchanged.

[Projection attempt-capacity qualification](../testing/dashboards/witness-projection-capacity.md)
selects the existing full 32-attempt projection gate with retained forwarding
diagnostics. Candidate-specific native results remain separate from the original
failed 14.5 gate, resource activation and general hardware/support acceptance.

The [projection capacity manifest](../testing/dashboards/witness-projection-capacity-manifest.json)
passed on both pinned releases at its exact reviewed source. Original records/forwarding/publication,
bounded control snapshots and teardown are independently checked per run. The
historical 14.5 failure remains unchanged and unexplained; broader native/resource/
hardware/release acceptance and runtime writes remain pending/denied.

[Broker overlap/drain controls](../testing/dashboards/witness-overlap-drain.md)
exercise unrelated same-UID rejection while a real call is sealed, then separately
normal in-flight owner drain. This is test-only source-bound evidence; delivery
without metadata confirmation does not establish publication or resource acceptance.

The [overlap/drain manifest](../testing/dashboards/witness-overlap-drain-manifest.json)
records four passing controls per pinned release: eight reopened original/index
pairs, sixteen rejected unrelated same-UID peers and four publication-confirmed
overlap originals. Separate drain delivery does not confirm publication. Guest/host
teardown passed; runtime, full resources and support claims are unchanged.

[Broker physical-exhaustion controls](../testing/dashboards/witness-broker-enospc.md)
retain actual bounded capture I/O diagnostics and separately test normal capture/
publication and an exhausted full-size witness mount with the original manager/
helper. Qualification remains source-specific; runtime writes and resource runner
activation remain denied/inactive, with broader acceptance gates open.

The [broker ENOSPC manifest](../testing/dashboards/witness-broker-enospc-manifest.json)
records normal native-small/projection capture/publication and full-size physical
exhaustion passing on both pinned releases. Actual capture errno and permanent
denial after space reclamation are preserved separately from normal originals.
Guest/host teardown passed; no runtime/resource or hardware support gate closes.

[Native expiry/shutdown controls](../testing/dashboards/witness-expiry-shutdown.md)
use the actual original connection window and separately observe orderly manager
exit and collection deadline failure. They are inactive test-only qualification;
complete capture still grants no delivery/publication authority. Broader native,
resource, browser, hardware and release gates remain open.

The helper reply completion path enforces its original absolute collection
deadline even when context cancellation has not yet become visible. Late replies
cannot publish; on-time protocol errors remain distinct. See the
[expiry investigation and correction](../testing/dashboards/witness-expiry-shutdown.md).
Fresh both-release native evidence remains required; older failures are preserved.

The [expiry/shutdown manifest](../testing/dashboards/witness-expiry-shutdown-manifest.json)
records six passing native controls per pinned release, retaining actual orderly
manager waits, original 45-second expiry, complete but undelivered adverse originals,
and original timeout/unavailable status bytes. Normal publications stay separate.
Guest/host teardown passed; no broader runtime/resource/support gate closes.

[Partial storage write controls](../testing/dashboards/witness-partial-storage.md)
correct the inactive capture hash when a writer acknowledges bytes with an error.
Both pinned FreeBSD releases passed normal custody, actual zero-byte tmpfs ENOSPC,
and child-only file-size-limit EFBIG with an actual 8,193-byte sealed prefix.
The [source-bound manifest](../testing/dashboards/witness-partial-storage-manifest.json)
retains original raw/hash/object readback, restored-resource permanent denial,
child wait/limit restoration and verified teardown. The initial 15.1 positive-
prefix tmpfs assumption failed; 14.5 was not started for that source. Both facts
remain preserved. Synthetic custody/portable partial-write results establish no
producer lineage, publication, broker byte-cap, full resource or hardware support.
The canonical resource runner stays inactive and runtime writes remain denied.

[Offline storage-custody readback](../testing/dashboards/witness-storage-readback.md)
adds a repository-owned read-only validator for retained partial-storage control
archives with separately verified source/release/artifact expectations. It checks
original bytes, receipt consistency and safe bounded archive input without a VM
or extraction. It does not establish native behavior at the validator commit or
replace original build/ABI/preflight/teardown evidence. Failed historical candidates
remain failed; wider native/resource/browser/hardware/release gates stay open.

[Aggregate archive exhaustion](../testing/dashboards/witness-archive-budget.md)
passed on both pinned FreeBSD releases at the source in its
[immutable manifest](../testing/dashboards/witness-archive-budget-manifest.json).
Actual normal producer files plus separately identified sealed synthetic pressure
left 80 bytes of the unchanged 256 MiB allowance; a real manager/helper collection
through the broker retained an 80-byte archive-limit prefix, no forward/publication,
and permanent followup denial. Independent readback recomputed exactly 256 MiB
from all actual originals on each release; guest/host teardown passed. Pressure is
not ordinary producer traffic, native accounting or publication. Projection-specific
byte exhaustion, the normal-caller raw cap, broader admission/resource/activation,
browser/manual/hardware/release gates remain open; runtime writes stay denied.

[Single-original broker raw-limit control](../testing/dashboards/witness-raw-budget.md)
passed both pinned releases at the source in its
[immutable manifest](../testing/dashboards/witness-raw-budget-manifest.json).
Normal product helper publication stays separate from the malformed oversized
test producer routed through the real authenticated manager and broker. Independent
readback verified exactly 67,508,865 acknowledged source bytes versus 67,508,864
sealed raw-limit bytes, actual connector peer/wait/request bindings, no forwarding
or publication, permanent denial and guest/host teardown. Archive space remained
available. This is no ordinary producer-scale, numerical accounting, projection,
resource/activation, browser/manual/hardware or release support claim. Original
bounds/deadlines remain unchanged; runtime writes stay denied and the canonical
resource runner stays inactive. Historical failed/skipped facts remain unchanged.

[Offline broker byte-budget evidence](../testing/dashboards/witness-budget-readback.md)
adds a read-only developer validator for retained raw-limit and aggregate
archive-limit originals with independent profile/release/source/build/product/
fixture/probe/archive expectations. It preserves synthetic versus producer roles,
checks byte/custody/denial receipts, and introduces no native behavior or support
claim at the validator source. Original native evidence, failed/interrupted
predecessors and broader native/resource/browser/hardware/release gates remain
separate. Runtime writes stay denied; canonical resource instrumentation inactive.

The [source-bound offline budget replay](../testing/dashboards/witness-budget-readback-manifest.json)
accepted both retained profiles on both original releases and rejected the earlier
failed 15.1 raw-source archive. All actual raw/pressure bytes were reopened under
independent expected hashes; no native workload ran at the validator commit.
The interrupted candidate had no archive and was not replayed; failed/skipped and
cleanup limitations remain unchanged. Full protocol, native/host and broader
acceptance gates remain separate; runtime writes denied, resource runner inactive.

An inactive [authenticated refresh overlap control](../testing/dashboards/witness-refresh-overlap.md)
holds the original real-manager collection, checks three concurrent authenticated
busy responses without new broker work, then requires initial and later distinct
publications with independently decoded retained originals. It preserves scheduling,
deadlines/caps, additional originals, all original evidence and owned teardown.
Both pinned FreeBSD candidates remain required; this fixture alone makes no broader
resource, browser, hardware or release support claim. Runtime writes remain denied.

The [source-bound refresh overlap manifest](../testing/dashboards/witness-refresh-overlap-manifest.json)
records passing native-small and projection-10,000 controls on both pinned releases,
twelve actual busy responses and eight publication-confirmed original/index pairs.
The earlier configuration-rejected 15.1 candidate remains failed, with no collection
or refresh and unstarted projection/14.5; both cleanups passed. This scoped native
coverage does not accept metadata coalescing, full resource/ordering/recovery or
browser/manual/hardware/release gates. Runner inactive; runtime writes denied.

An inactive [publication lifecycle and passive idle batch](../testing/dashboards/witness-metadata-lifecycle.md)
combines concurrent metadata coalescing, actual retained/evicted original handling,
permanent expiry/cancellation/idle rejection and native-small's complete 300-second
request-free idle with passive original source and nominal 100ms sampler evidence.
Portable partial/latest/last-complete retention remains separately declared.
Both pinned native releases, source-bound raw/index/HTTP/sampler readback and
verified teardown are required. This adds no runtime interface or broader support,
resource-budget, calibration, browser, hardware or release claim; writes stay denied.

The [source-bound publication/idle manifest](../testing/dashboards/witness-metadata-lifecycle-manifest.json)
records a passing 15.1 functional batch: seven confirmed IDs/21 concurrent callers,
actual expired/cancelled responses, permanent idle guards and the full 300-second
request-free window. All seventeen original/index pairs and 3,001 sampler records
were reopened; CPU counters are non-monotonic (cause unknown), so CPU/resource
accounting stays unqualified. 14.5 failed SSH preflight preparation before native
execution; host teardown passed, with no native archive or guest cleanup receipt.
A further preparation requires human approval after automatic review rejection.
Both-release and broader acceptance stay open; runner inactive, writes denied.

The [whole-system threat-model review](../security/threat-model-review.md) covers
all seven proposed V2-SEC outcomes, authority/assets/boundaries and fourteen
abuse/recovery scenarios. This documentation/source review supplies future design
handoffs only; it adds no FreeBSD/service/client/native/compromise or appliance
support evidence. Package-first delivery, existing evidence/failures, pending M1/M2
and broader release gates retain their scope. Runtime writes remain denied.

The issue #414 host lease-supervisor source correction independently attempts
termination, sole reap and failed terminal recording after bounded observer
errors. No-process injection and finite host fixtures are source qualification
only; launcher-group scope excludes detached sessions. The related fixed-command
executor source candidate retains an owner before birth and across uncertain
drain, fences subsequent probes and the outer property reaper, and performs its
last positive operation before the sole wait. Lost reservation and ambiguous
native guard status 1 retain debt; incomplete output never succeeds. Its original
ten-second work ceiling and single 250 ms cleanup reserve are not renewed.
Finite fakes/portable checks cannot establish native drain: both-release safety
fixtures remain required and this behavior change remains unqualified. No native/
platform acceptance or runtime-write eligibility is added.

The [successor native fixture correction](../testing/M2/property-supervisor.md#source-correction-and-blocked-fixture-cuts-2026-10-19)
removes metadata/PID-based positive operations. Unavailable original guard cuts
fail before launch and stop subsequent effect/reboot work, preserving all named
acceptance predicates. Two new real-guard ownership-fence cases are wired into
the research runner/checker but remain unexecuted. Portable checks and cross-builds
are source evidence only. Stable-capability fixture replacement and both-release
qualification remain required; historical receipts are unchanged and runtime
writes remain denied.

The [stable original-guard successor](../testing/M2/property-supervisor.md#stable-original-guard-fixture-successor-2026-10-19-not_run)
implements the four blocked cuts with original birth/retained unreaped ancestry,
pre-Wait gates and irreversible signal-phase sealing. Live arm, actual cuts,
non-consuming owner death, counterexample and own-guard drain remain required;
isolated self-reaper disposal supplies only fixture cleanup. Both-release native
qualification is NOT_RUN. Portable faults/cross-builds are source evidence only;
all historical manifests and runtime write denial remain unchanged.

The [first-release ownership-correction gate](../testing/M2/property-supervisor.md#first-release-acceptance-for-the-ownership-correction)
uses FreeBSD 15.1 for PR #415. The complete 44-case suite passed on the pinned
disposable 15.1/amd64 guest, including real reboot, retained-state checks and
verified guest/host teardown. The 14.5 run never started. Other compatibility
and release gates retain their declared scope.

## Development test logs

The [retention adapter](../../tools/temper/RETENTION.md) runs with Python 3.11+
on local POSIX storage. Both the direct review command and Make use the same
race and per-target fuzz logging path. Review evidence and native FreeBSD
qualification retain their existing controls. This changes no product support.
