# December retained-policy startup campaign

The December 23 campaign stopped after a FreeBSD 15.1 ownership test failed.
The storage publication suite passed on the same source. Complete startup
qualification remains open for [#305](https://github.com/gonz0w/horvium/issues/305)
and its parent [#139](https://github.com/gonz0w/horvium/issues/139). The
[sanitized manifest](retained-policy-december-manifest.json) records the
candidate and run receipts.

The [authorized campaign](https://github.com/gonz0w/horvium/issues/305#issuecomment-8004767606)
used merged source `27565dc997adacfe6e6f5700690b644b85b18882`, disposable
FreeBSD 15.1-RELEASE-p3/amd64 QEMU guests, and host-cross-built test binaries.
The guests used two virtual CPUs, 6 GiB of memory and TCG. The first suite
exercised UFS and ZFS publication and retirement using supplied policy facts.
All eight selected tests passed, including their recorded fixture teardown.
That result does not establish the fixed-root owner lifecycle.

The second suite failed in `TestNativePolicyStartupLifecycleOwnerUFS` after
194.45 seconds. Its clean child reported successful startup in 99.65 seconds
and observation in 22.22 seconds. Copied and decoded authority checks were
denied. The child then timed out at its existing 150-second test limit while
the stack showed the original `FinishIdle` path. The log does not show a
successful finish or complete lifecycle, nor does it establish why the timeout
occurred. The failed parent reported `clean_child_waited`; the remaining owner
cases were not completed.

Both owned supervisor groups stopped and their teardown records passed. The
runner recorded preservation of the base image and runtime for both guests,
and preservation and removal of the failed owner's disposable device backings.
The failed guest's final internal inventory and fixture cleanup are unverified.
An unrelated QEMU process was observed after the run. Its effect on the test,
if any, is unknown.

The campaign stopped at the first failure. The separate multi-policy lifecycle
suite and all 14.5 suites were not run. No retry or deadline change was made.
These observations do not replace the earlier candidate-specific failures or
the two-release controls, retained-job recovery, restore, global ownership and
used-owner retirement requirements. Configured storage-control remains
unregistered and operator writes remain disabled.

## Corrected owner fixture result

A later authorized FreeBSD 15.1-RELEASE-p3/amd64 run used the corrected
candidate `229916c4fa241fa35efa2e1f1282dc09b355ff82`. All six policy-phase
parents passed on UFS and ZFS, covering 186 controls. In the retained phase, the ZFS `close-post`
child failed `uncertain_closed_preserved`, and its parent failed the child
wait assertion. The suite is unqualified. The [sanitized receipt](retained-policy-owner-correction-manifest.json)
records the candidate and run.

The guest's final internal inventory and fixture cleanup are unverified. The
runner recorded preservation of the base image, runtime and disposable device
backings, removal of the device fixtures and supervisor group cleanup. The
campaign stopped after this failure. FreeBSD 14.5 was not run on this candidate.
The failed assertion alone does not identify its cause or establish the final
journal state.

## December 24 owner suite result

The corrected diagnostic candidate
`e1042e7631a7ca515a393de1946390b62e1c05f2` passed the complete
`policy-startup-owner` suite on disposable FreeBSD 15.1-RELEASE-p3/amd64.
All ten parents and 580 controls passed, including the retained UFS and ZFS
`close-post` cases. The [manifest](retained-close-diagnostic-manifest.json)
records the source, observations and verified guest and host teardown.
This later result does not explain the earlier ZFS failure or establish its
final journal state. Other #305 suites and the broader recovery and operator
workflow gates remain open.

## December 24 startup qualification after merge

Three disposable FreeBSD 15.1-RELEASE-p3/amd64 suites ran against merged
source `bd3883aaea93e372be5b7ebb79a0dc76d5101021`. The
[manifest](retained-policy-qualification-15-1-manifest.json) binds the runs
and teardown results to that source.

The two-policy lifecycle suite passed its native facts, UFS/ZFS reviews and
UFS lifecycle, including 20 UFS stage observations. The first ZFS startup
returned a deadline error after 120.211508144 seconds while its 180-second
caller context remained live. No owner was returned. The ZFS lifecycle failed
and its final journal state and in-guest cleanup remain unverified. Host
cleanup, device teardown and base/runtime preservation passed. The lifecycle
was not retried. Four parents completed 214 of the 293 required controls.
The first ZFS child failed the registration check before the second cycle
could run. The failed transcript was rejected by the full evidence reader.

After replanning, the independent fixed-root history suite passed ten parents
and 370 controls, and the storage publication suite passed eight parents and
990 controls, including the 544 retained controls. History used synthetic
job outcomes on real filesystems. Publication used supplied policy facts.
Both completed their guest and host teardown. The earlier
580-control owner suite passed with the same tagged binary, on its separately
recorded source `e1042e7631a7ca515a393de1946390b62e1c05f2`. These results do
not qualify the failed lifecycle or close #305 and #139.

<a id="proposed-diagnostic-for-the-two-policy-startup-deadline"></a>

### Adopted diagnostic for the two-policy startup deadline

Cam (@gonz0w) approved the diagnostic and continued investigation under
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8036738539)
when [PR 485](https://github.com/gonz0w/horvium/pull/485) merged at
`13cbb7e6ce3dfc391523c55e21037d4aee1b20a2`. The failed lifecycle and
its unverified guest state remain recorded above.

The [original factory](../../../internal/host/freebsd/execution_restart_freebsd.go)
performs review and then activation. The [review inspection](../../../internal/storage/execution_startup_freebsd.go#L94)
and [activation](../../../internal/storage/execution_restart_freebsd.go#L24)
each have a 90-second bound. The elapsed time spans both possible operations
and setup. It cannot identify which inner deadline expired or establish
whether the active successor was published. Do not infer that the closed seed
is reusable. The earlier [standalone UFS diagnostic](../../research/M2/policy-startup-return-path.md)
returned successfully and did not capture this ZFS failure.

For #305 and M2-RECOVERY-001, the diagnostic uses the existing
[tagged deadline annotations](../../../internal/storage/deadline_return_fixture.go)
in the [actual two-policy lifecycle child](../../../internal/host/freebsd/execution_policy_lifecycle_fixture_test.go#L111).
It enables them only on the original startup caller for the first and restart
cycles, preserving the monotonic origin, absolute deadline and cancellation.
On a deadline return, the `POLICY_ROOT_LIFECYCLE_DEADLINE` failure line records
the filesystem, cycle, caller error and bounded trace before cancellation,
alongside the original scalar. Trace frames identify the return phase and
context status. The trace distinguishes complete, unattributed, ambiguous,
invalid and overflow results. It contains no raw errors or journal contents.
Successful startup retains the existing scalar output without a deadline line.

First test the successful path with unchanged scalar output and the failure
path with a live caller, expired caller, missing annotation, ambiguous join
and oversized trace. Keep the twelve-frame, 8 KiB trace and 16 KiB child
output ceilings. Require the existing reader to reject every failed run
even when the trace is complete. Keep all five parents, 293 controls,
thirteen normally waited children and forty ordered observations for a pass.
No new collector, sample, timer, retry, CPU change or production behavior is
part of this diagnostic. A complete trace does not establish successful
startup, journal state, teardown or broader recovery acceptance.

#### December 24 ZFS deadline result

**Activation exhausted its own 90 seconds during final inspection.** The
[disposable FreeBSD 15.1/amd64 run](retained-policy-lifecycle-deadline-manifest.json)
on `4ce434f` failed first ZFS startup at 118.949899963 seconds. The original
180-second caller remained live and returned no owner. This finding applies
to this attempt. The earlier failure on `bd3883a` lacks these frames.

All times below are relative to the original startup call. The three frames
share one effective deadline at 118.933329337 seconds.

| Return site | Local limit | Context at return |
| --- | ---: | --- |
| System command capture | 10 s | Command and collector expired |
| System-use collection | 45 s | Collector and activation expired |
| Activation final inspection | 90 s | Activation expired, caller live |

The [activation timer](../../../internal/storage/execution_restart_freebsd.go#L24)
therefore started about 28.933 seconds into startup. Its first two inspections,
publication and final inspection share that timer. The nested limits had no
later time available. Increasing only the outer caller allowance would leave
this deadline unchanged.

The [publisher acknowledged the active successor](../../../internal/storage/execution_restart_freebsd.go#L163)
before [final inspection](../../../internal/storage/execution_restart_freebsd.go#L101).
That source ordering does not establish the final on-disk state, released
leases or guest cleanup after failure. Do not replay publication or reuse the
closed seed.

A complete [two-policy inspection](../../../internal/storage/execution_startup_freebsd.go#L202)
makes six system-use collections. Each of the two
[domain observations](../../../internal/storage/execution_domains_freebsd.go#L220)
collects twice, and each [policy](../../../internal/host/freebsd/execution_policy.go#L37)
collects once. Each [collection](../../../internal/host/freebsd/system_use.go#L93)
requires two matching passes. These are source counts for a complete path.
The failed capture does not identify the collection, pass, probe or largest
cost. The adopted timing diagnostic below addresses that uncertainty for a
new attempt. Keep the drift checks, fresh reads and absolute deadlines intact.

Facts, both reviews and both UFS cycles passed. Four parents completed 214
of 293 controls with 20 ordered UFS observations. The full reader rejected
the transcript. ZFS restart did not run. Host, device and supervisor cleanup
and base and runtime preservation passed. No retry was made.

#### Adopted system-use timing diagnostic

Cam (@gonz0w) approved a bounded timing investigation in
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8038303720)
after [PR 487](https://github.com/gonz0w/horvium/pull/487) merged at
`a4111ce1bbb64190b3798c8f391a5d5ced1d2088`. The diagnostic measures the
existing system-use collection, pass and read boundaries during the original
first and restart startup calls. It also records successful comparison cycles.

The tagged fixture emits a separate `POLICY_ROOT_LIFECYCLE_TIMING` line on
successful startup and on deadline returns. Existing lifecycle scalars and
deadline traces retain their original output. The line uses monotonic
microseconds from the startup caller and records up to 24 ordered collections,
with six each for review and the three activation inspections. It records each
collection's start and elapsed time, both pass durations, and count, total and
maximum duration for fixed probe classes. Collection, pass and read positions
are one-based, and the last read is identified. The timing output is limited
to 4 KiB within the existing 16 KiB child output ceiling. It contains no
provider captures, device or argument names, or raw errors.

Each collection row lists the offset from startup, elapsed time through the
last pass return, first pass duration and second pass duration. A missing
second pass is marked `-1`. Read durations cover the original reader call,
including its return on error. The totals exclude parsing between reads.
A successful child must retain all 24 rows with both passes. An overflow
or unknown probe makes the timing unusable.

These observations can help distinguish repeated collection cost from a slow
read in the recorded attempt. They cannot recover timing from the earlier
failed runs or establish the journal state, teardown, native recovery or
successful startup on their own. The diagnostic adds no new probes and keeps
the original fresh reads, drift checks, deadlines and acceptance controls.

#### December 24 system-use timing result

**Repeated system-use reads accounted for substantial startup time.** In the
[disposable FreeBSD 15.1/amd64 run](retained-policy-system-timing-manifest.json)
on `8be17ce`, no single measured system-use read exceeded 0.503 seconds.
The first ZFS startup failed in a **backing command** during activation's
post-publication final inspection. The previous run reached its deadline in
a system-use command in the same inspection. Neither trace measures the cost
of the other attempt.

| Startup | Elapsed | System-use collections | Reader calls | Sum of reader times | Longest read |
| --- | ---: | ---: | ---: | ---: | ---: |
| UFS first | 95.945 s | 24 in 38.292 s | 672 | 37.201 s | 0.469 s |
| UFS restart | 105.209 s | 24 in 42.267 s | 672 | 41.039 s | 0.455 s |
| ZFS first, failed | 121.567 s | 23 in 48.612 s | 782 | 47.343 s | 0.503 s |

The table covers each whole startup, including review. The reader times
are part of the collection times. On ZFS, 46 version reads took 20.148 seconds
in total. The longest was in review, at collection 6, pass 1, read 1.
The [per-pool loop](../../../internal/host/freebsd/system_use.go#L147) made
four sets of three reads per ZFS pass and three sets per UFS pass. That
accounts for 17 versus 14 calls per pass. The fixtures differ in work as
well as filesystem, so the comparison cannot isolate filesystem speed.

**Activation budget.** The 90-second clock began about 31.555 seconds into
ZFS startup. Collections 7–23 used 35.652 seconds of that budget. About
54.348 seconds fell outside these intervals, including backing, provider,
policy and publication work. The diagnostic does not apportion that time.

Collection 23 ended at 120.035 seconds, leaving 1.520 seconds before the
121.555-second deadline. In the seven preceding pairs of domain collections
(1–2, 5–6, 7–8, 11–12, 13–14, 17–18 and 19–20), the intervening work took
1.970–2.442 seconds per pair. Even the shortest observed interval exceeded
the remaining time, before allowing for collection 24. These observations
are specific to this guest.

The [domain observation](../../../internal/storage/execution_domains_freebsd.go#L239)
rechecks journal and ledger backing between the paired collections. The
trace shows the backing command and collector shared activation's deadline.
The 180-second caller remained live. The [backing reader](../../../internal/host/freebsd/persistent_backing.go#L74)
has separate version, dataset and pool probes. Their individual times and
the failing probe remain unknown. Measuring those calls separately would
test how much of the remaining time repeated backing checks consume.
Keep both passes and the original drift checks intact.

Facts, both reviews and both UFS cycles passed. Four parents completed 214
of 293 controls. The full reader rejected the failure. No owner returned,
ZFS restart did not run and there was no retry. Final journal contents,
lease release and guest cleanup remain unverified. Host, device and supervisor
teardown passed with base, runtime and backing preservation.

#### Adopted backing-probe timing diagnostic

Cam (@gonz0w) approved the backing-probe investigation in
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8039429524)
after [PR 488](https://github.com/gonz0w/horvium/pull/488) merged at
`a9dd51cbf6be4cb2e2794669e7f82f6bf8a33aae`. The tagged fixture records the
existing backing reads during the original first and restart startup calls.
The `backing_us` field in the existing timing JSON contains up to 48 ordered
rows, including durations for reads that return an error. Durations are in
microseconds and identify fixed probe classes without names, arguments, raw
output or errors.

Each backing call retains its two original passes. Each UFS pass reads
`versions`, then `ufs-id`. Each ZFS pass reads `versions`, then `zfs-id`,
then `pool-id`. A complete inspection makes 12 backing calls, alternating
journal and ledger. Four inspections account for the 48-row limit. A missing
suffix is unobserved. The timing field remains within the existing 4 KiB
timing and 16 KiB child output limits. Invalid or overflowing timing fails
closed. The original deadline frames, fresh reads, guards and controls remain
required.

The measurements can compare backing reader costs with system-use collection
times in the same cycle. They cannot establish the costs of earlier attempts,
the final journal state or native recovery acceptance.

#### December 24 backing-probe timing result

**The same activation deadline can expire on UFS.** In the
[disposable FreeBSD 15.1/amd64 run](retained-policy-backing-timing-manifest.json)
on `9ddffbd`, the first UFS cycle completed. Restart failed during final
inspection after publication acknowledgement. The original 180-second
caller remained live and no owner returned. The suite stopped before the
ZFS lifecycle. The ZFS review parent had passed.

| UFS startup | Elapsed | Backing reads | Version reads | UFS identity reads | System-use collections |
| --- | ---: | ---: | ---: | ---: | ---: |
| First | 103.592 s | 192 in 40.885 s | 96 in 39.173 s | 96 in 1.712 s | 24 in 41.613 s |
| Restart | 119.638 s | 189 in 46.712 s | 95 in 44.650 s | 94 in 2.062 s | 23 in 47.739 s |

Version and UFS identity reads make up the backing total. The longest restart
backing read was a 0.574-second version check. The system-use collector
separately spent 22.061 seconds on 46 version checks. Together the
[backing](../../../internal/host/freebsd/persistent_backing_freebsd.go#L73)
and [system-use](../../../internal/host/freebsd/system_use_freebsd.go#L8)
paths spent 66.711 seconds, or 55.8% of the restart call, running
`freebsd-version -kru`. This includes [process handling](../../../internal/host/freebsd/guard_freebsd.go#L16). It does not isolate
time inside the utility.

**Where the deadline expired.** For activation alone, sum backing rows
13 onward and system-use collections 7 onward. The first 12 backing rows
and six collections belong to review. On restart the two activation sums
were 34.980 and 35.755 seconds, leaving about 19.265 of the 90 seconds
outside those measurements.

System-use collection 23 finished at 118.705 seconds. Only 0.922 seconds
remained before the 119.627-second activation deadline. The
[journal recheck](../../../internal/storage/execution_domains_freebsd.go#L239)
used 0.910 seconds in four backing reads. Row 48, the ledger recheck,
recorded just the first pass's version read at 16,218 microseconds.
The backing command and collector shared activation's deadline. The trace
cannot distinguish a reader error from expiry at the [subsequent context
check](../../../internal/host/freebsd/persistent_backing.go#L69).

**Implications for ZFS.** The [earlier ZFS run](#december-24-system-use-timing-result)
had 1.520 seconds left after collection 23. Its individual backing probe
remains unknown. A complete ZFS inspection calls the backing reader 72
times versus 48 for UFS. Both make 24 version reads, while ZFS checks
dataset and pool identities on each pass. These counts follow from the
[fixed probe order](../../../internal/host/freebsd/persistent_backing.go#L75).
The UFS timings cannot establish ZFS costs. The adopted ZFS-only diagnostic
below retains the original facts and reviews, both ZFS cycles, guards and
deadlines without depending on UFS lifecycle completion. These results do not
justify skipping or caching version checks.

Three parents completed 135 of 293 controls. The full reader rejected the
transcript. No retry was made. Final journal contents, lease release and
guest cleanup remain unverified. Host, device and supervisor teardown
passed with base, runtime and backing preservation.

#### Adopted ZFS lifecycle diagnostic

Cam (@gonz0w) approved the separate diagnostic in
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8040128407)
after [PR 489](https://github.com/gonz0w/horvium/pull/489) merged at
`ee4faac735215d5e2bcca02f54457dd096de3c3c`. The `policy-startup-zfs`
diagnostic uses the same tagged, checksummed artifact and seven-device,
one-CPU profile. It runs the facts parent and both review parents, followed
by the original ZFS first and restart lifecycle children. The UFS lifecycle
is excluded from this diagnostic. Existing clocks, guards and teardown apply,
and the run stops at the first failure.

Diagnostic completion requires four parents, 214 controls, ten normally
waited children, twenty ordered stages, two complete ZFS timing records and
independent teardown. Even a complete diagnostic cannot qualify the full
lifecycle gate, which still requires both filesystems, five parents, 293
controls, thirteen normally waited children and forty ordered stages.

#### December 24 isolated ZFS result

The [sanitized receipt](retained-policy-zfs-diagnostic-manifest.json) binds
one disposable FreeBSD 15.1-RELEASE-p3 amd64 run to signed source
`c3a0535b7a3a89eb35db9d20eac2b4e58a11d556`. The executable digest matches
the [previous run](retained-policy-backing-timing-manifest.json). Facts
and both reviews passed (135 controls). With no UFS lifecycle ahead of it,
first ZFS startup still failed after 115.486 seconds during the final
activation inspection after publication acknowledgement. The 180-second
caller remained live. No owner returned and restart was unattempted.

| First ZFS startup | Reads | Total | Longest read |
| --- | ---: | ---: | ---: |
| Backing version | 95 | 39.841 s | 0.534 s |
| Dataset identity | 94 | 3.265 s | 0.047 s |
| Pool identity | 94 | 4.133 s | 0.061 s |
| System-use version | 46 | 19.242 s | 0.574 s |

The 283 backing reads took 47.239 seconds. The 23 system-use collections
took 46.276 seconds including all 782 system-use reads. Across both paths
141 guarded `freebsd-version -kru` calls consumed 59.083 seconds (51.2% of
startup). The timing includes process handling. No individual measured
reader exceeded 0.575 seconds.

**Activation alone.** Backing rows 13–48 took 36.718 seconds and system-use
collections 7–23 took 36.012 seconds. That leaves 17.270 seconds of the
90-second budget outside those totals. Backing version checks alone took
30.911 seconds during activation. The system-use version total covers the
whole startup, so adding all of it to activation would overstate the cost.

**Where time ran out.** Collection 23 ended at 114.004 seconds, about
1.464 seconds before activation's 115.468-second deadline. The
[journal recheck](../../../internal/storage/execution_domains_freebsd.go#L239)
took 1.078 seconds in six reads. That left at most 0.387 seconds for the
ledger and subsequent work. The only read recorded in ledger row 48 was
the first version check (393,381 microseconds). Both the command and
collector inherited the activation deadline. A [reader error and the
following context check](../../../internal/host/freebsd/persistent_backing.go#L65)
share the capture marker. The trace cannot distinguish them. The five
remaining ledger reads and final system-use collection were unobserved.

The evidence supports cumulative cost on this emulated profile. It cannot
identify the missing probe in the earlier ZFS run or establish hardware
performance. The adopted diagnostic below splits the original guarded version
reads into launch, wait and cleanup timings in the tagged fixture. No caching,
probe removal or budget change is approved here.

The diagnostic and full readers both rejected the transcript. The run
stopped without retry. Final journal contents, lease release and guest
cleanup remain unverified. Host, device and supervisor teardown passed,
with base, runtime and backing preservation. Full qualification remains open.

#### Adopted version-command timing diagnostic

Cam (@gonz0w) approved this diagnostic in
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8041312453)
after [PR 490](https://github.com/gonz0w/horvium/pull/490) merged at
`0be087fecea622df2d6a3f773031733be381e9e4`. The tagged fixture measures
the original guarded version calls during review and activation in the backing
and system-use readers.

The timing JSON field `version_us` groups the calls by review and then
activation, with backing before system-use in each pair. A complete
startup records 24, 12, 72 and 36 commands respectively. Each
array contains `[count, launch_us, wait_us, cleanup_us, last_launch_us,
last_wait_us, last_cleanup_us]`. Durations are monotonic microseconds. Launch
starts after slot acquisition and runs through the owner's start callback,
including pipe setup, guarded `Start` and reader setup. Wait runs until the
owner observes completion or decides to cancel. Cleanup runs from that decision
until the caller receives the owner's result, including the sole `Wait`, pipe
retirement and cleanup proof.

Only commands that started and were joined are recorded. A failure may leave
a prefix of observations, which does not qualify the lifecycle. The timing
record retains its 4,096-byte cap and the original guards, cancellation,
deadlines and checks. Timing does not establish earlier attempts or native
recovery acceptance.

#### December 24 version-command result

The [sanitized receipt](retained-policy-version-command-manifest.json)
covers one disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG VM on signed
`9bcf775bd1f546394f9585b2aed838fa4d17e55c`. Facts and both reviews
passed (135 of 214 diagnostic controls). First ZFS startup failed after
122.469 seconds in the final activation inspection. The 90-second activation
deadline expired while the 180-second caller remained live. No owner returned.

| Guarded version commands | Count | Launch | Wait for exit or cancellation | Cleanup |
| --- | ---: | ---: | ---: | ---: |
| Review backing | 24 | 0.143 s | 10.923 s | 0.018 s |
| Review system-use | 12 | 0.075 s | 5.526 s | 0.008 s |
| Activation backing | 67 | 0.407 s | 30.070 s | 0.052 s |
| Activation system-use | 32 | 0.208 s | 14.651 s | 0.023 s |
| Whole startup | 135 | 0.833 s | 61.170 s | 0.100 s |

Waiting accounted for 98.5% of the 62.103 seconds measured inside command
ownership. The enclosing version reads took 62.129 seconds (50.7% of startup).
The 25,243 microsecond difference includes work outside the measured phases
and rounding. Version times are already included in the 49.545 seconds of
backing reads and 48.843 seconds of system-use collections.

**Activation.** The 99 version commands spent 44.721 seconds waiting, almost
half the budget. Their combined launch and cleanup took 0.689 seconds.
System-use collection 22 ended at 118.974 seconds with 3.478 seconds left.
The [final domain window](../../../internal/storage/execution_startup_freebsd.go#L223)
reached its [initial ledger read](../../../internal/storage/execution_domains_freebsd.go#L195)
in backing row 46. The first version read took 332.910 milliseconds, including
5.936 ms launch, 321.354 ms waiting and 5.223 ms cleanup. The capture
marker cannot distinguish a reader error from the following context check.

Neither system-use collection 23 nor 24 ran. The corresponding intervals
from the start of collection 5 through the end of 6, 11 through 12 and
17 through 18 took 6.883, 6.828 and 6.612 seconds. Even the shortest
observed interval exceeded the remaining budget by over three seconds.
These are comparisons within this VM, not predictions of hardware latency.

**What remains unknown.** The [exit observer](../../../internal/host/freebsd/process_observe_bsd.go#L18)
watches the [guard](../../../internal/host/freebsd/guard_freebsd.go#L16).
The wait interval includes scheduling, guarded execution and observation.
It cannot isolate time inside `freebsd-version`. The adopted follow-up below
timestamps the existing stdout reader's first data and EOF relative to the
exit decision in the tagged fixture. These timestamps help distinguish time
before output from time between output and observed exit without adding
commands, retaining output or changing deadlines.

Both evidence readers rejected the failed transcript. No restart or retry
ran. Host, device and supervisor teardown passed with base, runtime and
backing preservation. Final journal contents, lease release and guest
cleanup remain unverified. Native qualification remains open.

#### Adopted version stdout timing diagnostic

Cam (@gonz0w) approved this diagnostic in
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8042864918)
after [PR 491](https://github.com/gonz0w/horvium/pull/491) merged at
`d3dc1730469d95fbb5bf93214200f338a9055137`. The tagged fixture observes the
first nonempty stdout sink `Write` and clean `io.Copy` completion for the
existing guarded version commands. It does not observe stderr.

The `stdout_us` timing field has four arrays in the same order as `version_us`.
Each array is `[paired_count, sum_first_us, sum_eof_us, positive_eof_count,
last_paired_first_us, last_paired_eof_us]`. Each offset is the signed
monotonic event time minus the owner's decision on successful exit observation,
truncated toward zero to microseconds before aggregation. A positive EOF count
includes offsets greater than zero microseconds. Only joined commands with
all three events contribute paired observations. Cancellation or a missing
event provides no inferred timestamp. Diagnostic completion requires paired
counts to match the corresponding version-command counts.

To keep the full timing line within 4,096 bytes, each system-use probe
class uses `count`, `sum` and `max` (times in microseconds) and `pos`
(the maximum's collection, pass and read). Earlier receipts retain their
original field names.

The original output caps, guard, sole `Wait`, cleanup proof, cancellation and
deadlines remain in force. This timing does not qualify the full lifecycle or
establish native recovery.

#### December 24 version stdout result

The [sanitized receipt](retained-policy-version-stdout-manifest.json)
covers one disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG VM on signed
`83e8609c9d80bdbb09933423a97fe2720b286b09`. First ZFS startup returned
an owner after 96.551 seconds and completed all ten first-cycle stages.
Restart failed after 113.851 seconds in the final activation inspection.
The 90-second activation deadline expired with the 180-second caller still
live. No restart owner returned.

**Where the version commands spent time.** All 281 measured commands had
paired observations. Negative offsets mean the reader saw the event before
the owner decided that the guard had exited. EOF can arrive later because
the reader and observer run independently.

| Startup | Pairs | Mean wait | Mean first data offset | Mean EOF offset | Positive EOF offsets |
| --- | ---: | ---: | ---: | ---: | ---: |
| First | 144 | 353.746 ms | −6.514 ms | −0.120 ms | 17 |
| Restart | 137 | 421.581 ms | −8.552 ms | −0.159 ms | 22 |

Adding the signed first-data offset sum to the wait total estimates the
interval from the end of launch to first stdout data across the commands.
That accounts for 50.001 of 50.939 seconds on first startup (98.2%) and
56.585 of 57.757 seconds on restart (98.0%). During restart activation
alone it accounts for 44.025 of 44.973 seconds across 101 commands. These
are aggregate intervals with microsecond truncation. They include execution
and scheduling up to the first sink write. They cannot isolate utility CPU
time or the instant the guest wrote the bytes.

**Where the deadline expired.** Restart activation spent 36.822 seconds on
backing reads and 35.204 seconds in system-use collections. The version
commands are included in those totals. System-use collection 23 began at
112.757 seconds with 1.078 seconds left. The last recorded read was
[pool GUID](../../../internal/host/freebsd/system_use.go#L155), pass 1,
read 12, lasting 27.242 ms. The [capture marker](../../../internal/host/freebsd/system_use.go#L69)
covers either a reader error or the subsequent context check. This read
was shorter than the restart mean of 43.84 ms for its class. Pass 2 and
collection 24 were unobserved.

**Other reads slowed too.** Group the restart backing rows by inspection,
twelve rows each except for ten in the incomplete final inspection. Each
observed row has two passes. Mean milliseconds per read rose across all
three backing probe classes.

| Restart inspection | Version | Dataset identity | Pool identity |
| --- | ---: | ---: | ---: |
| Review | 358.75 | 26.36 | 33.03 |
| Activation 1 | 370.02 | 28.87 | 36.26 |
| Activation 2 | 474.85 | 39.78 | 50.18 |
| Final activation prefix | 530.47 | 48.28 | 62.39 |

First-cycle version means stayed between 355 and 361 ms across inspections.
The slowdown on restart spans several commands. Its cause remains open.
The adopted diagnostic below compares elapsed time with user and system CPU
time from the original guarded processes' existing wait results by inspection.

Facts and both reviews passed (135 of 214 diagnostic controls). Both
readers rejected the incomplete lifecycle. The run stopped without retry.
Host, supervisor and device teardown passed with base, runtime and backing
preservation. Final journal contents, lease release and guest cleanup
remain unverified. Full qualification stays open.

#### Adopted guarded-command CPU diagnostic

Cam (@gonz0w) approved this diagnostic in
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8043793120)
after [PR 492](https://github.com/gonz0w/horvium/pull/492) merged at
`cd7df368128e3a1918ebd562347ead9aef6c0f65`. The tagged fixture adds a
`POLICY_ROOT_LIFECYCLE_CPU` line after the existing timing line. It includes
the filesystem and mode, with `cpu_us` for the four inspections in order.
Each inspection has five arrays, ordered as backing versions, filesystem
identity, pool identity, system-use versions and other system-use commands.
Each array is `[paired_count, elapsed_us, user_us, system_us]`. The separate
line is limited to 2,048 bytes within the existing 16 KiB child output cap.

Elapsed time uses a monotonic clock from after slot acquisition until the
caller receives the owner's result. CPU time comes from `ProcessState` after
the original sole `cmd.Wait` and owner join. Go 1.27.1 obtains that state
through `wait4` in `os/exec_unix.go`. FreeBSD 15.1
[accumulates reaped child usage](https://github.com/freebsd/freebsd-src/blob/releng/15.1/sys/kern/kern_exit.c#L974)
and [includes it in exit usage](https://github.com/freebsd/freebsd-src/blob/releng/15.1/sys/kern/kern_exit.c#L677-L681)
[returned by wait4](https://github.com/freebsd/freebsd-src/blob/releng/15.1/sys/kern/kern_exit.c#L1211-L1213).
The [timeout guard reaps its children](https://github.com/freebsd/freebsd-src/blob/releng/15.1/bin/timeout/timeout.c#L399-L425).
The result therefore covers the guard and accounted reaped children. It does
not isolate utility CPU or establish scheduler time or host load.

Missing samples are excluded and incomplete paired records fail diagnostic
completion. The diagnostic adds no command and keeps the existing guards,
cancellation, cleanup proof and deadlines. It does not qualify the lifecycle
or establish native recovery.

#### December 24 guarded-command CPU result

The [sanitized wait receipt](retained-policy-wait-cpu-manifest.json)
covers one disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG guest on signed
`d42e0fe78d9214ccbd3e86915a4c964931e1595f`. **Both ZFS cycles completed.**
First startup took 112.716 seconds and restart took 100.691 seconds.
Both returned owners within the original caller and activation deadlines.
The intermittent timeout did not reproduce on this attempt.

All 2,208 measured commands had paired wait results. The elapsed column
sums command intervals within startup. Version checks are included in
the all-command rows. Accounted CPU is the sum of user and system times.

| Startup and scope | Commands | Elapsed | User CPU | System CPU | Accounted CPU / elapsed |
| --- | ---: | ---: | ---: | ---: | ---: |
| First, all | 1,104 | 90.317 s | 56.346 s | 26.581 s | 91.8% |
| First, versions | 144 | 57.611 s | 45.885 s | 9.252 s | 95.7% |
| Restart, all | 1,104 | 80.901 s | 51.972 s | 23.574 s | 93.4% |
| Restart, versions | 144 | 52.788 s | 43.145 s | 7.932 s | 96.8% |

**Activation alone.** Across the last three inspections, the 828 guarded
commands used 67.589 seconds elapsed and 62.051 seconds of accounted CPU
on first startup. On restart they used 60.603 and 56.574 seconds. The
108 version commands alone accounted for 41.285 and 38.234 CPU seconds
respectively. This is a substantial recurring CPU cost on the emulated
guest. The command totals exclude the rest of activation. Subtracting
them from the 90-second deadline would overstate available time.

**Comparison with the [failed restart](#december-24-version-stdout-result).**
Compare only work completed in both attempts before system-use collection
23. During activation, backing rows 13–46 took 36.822 seconds in the failed
run and 29.379 seconds here. System-use collections 7–22 took 34.114 and
26.927 seconds. Together those same reads and collections took 14.630
seconds longer on the failed restart. Of that difference, 6.011 seconds
came from backing version reads alone.

The failed restart had 1.078 seconds left at collection 23. Here, the
interval from the beginning of collection 23 through the end of 24 took
5.151 seconds. This supports cumulative cost as a contributor to expiry.
The runs used separate guests and differently instrumented builds. The
failed attempt has no CPU record, so these data cannot attribute its
slowdown to CPU consumption or scheduling. A useful next step is to review
which version observations must remain independent at each freshness
boundary before considering any optimization. No caching, skipped checks
or budget changes are approved by this evidence.
The [version freshness source review](../../research/M2/policy-version-freshness.md)
examines those boundaries. It approves no optimization or acceptance change.

**Scope and teardown.** Facts, both reviews and the ZFS lifecycle passed
all 214 diagnostic controls with ten waited children and twenty stages.
Both cycles verified closed successors, ledger preservation and lease
release. Guest filesystem and directory teardown, host and device cleanup,
supervisor group cleanup and base, runtime and backing preservation passed.
The full reader rejected this scoped transcript as required. The UFS
lifecycle was excluded. Full qualification still requires both lifecycles
and all 293 controls. No retry was made.

#### Adopted property and provider timing extension

Cam (@gonz0w) approved this diagnostic in
[#305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8045180918)
after [PR 494](https://github.com/gonz0w/horvium/pull/494) merged at
`2c2e076100b8c744ec8d9b8a12860210e1848c1c`. For each of the four inspections,
the tagged CPU record appends four arrays to the five described above. They
cover property versions, other property commands, provider versions and
other provider commands, in that order. Each uses the same paired count,
elapsed, user and system CPU tuple. A complete inspection expects 4, 28, 4
and 28 paired commands in those groups respectively.

The sum of their elapsed times for each inspection is bounded by its policy
gaps (allowing 2 µs for rounding) in the [freshness source review](../../research/M2/policy-version-freshness.md).
This diagnostic uses the existing waits and preserves earlier timing,
observations, guards and deadlines. It grants no optimization or full lifecycle
qualification. Historical receipts keep their original record format.

#### December 24 property and provider timing result

The [sanitized receipt](retained-policy-collector-cpu-manifest.json) covers
one disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG guest on signed
`643164698629c241eb517668ddcbd4fbe3f91c51`. **First ZFS startup timed out**
after 122.497 seconds. Activation exhausted its 90 seconds. The 180-second
caller remained live and no owner returned. The last system-use read was
pool GUID at collection 24, pass 2, read 15. It took 14.932 ms. The command
and collector shared the expired activation deadline. The two remaining
topology reads were absent. Restart was never reached.

All 256 property and provider commands paired with wait results. The
startup prefix contains 1,358 paired commands including all 176 version
reads. The table isolates the three activation inspections. CPU includes
user and system time under the [existing accounting limits](#adopted-guarded-command-cpu-diagnostic).
The final two rows partition all measured commands, including those above.

| Activation work | Paired | Elapsed (s) | User (s) | System (s) |
| --- | ---: | ---: | ---: | ---: |
| Property versions | 12 | 5.232 | 4.231 | 0.823 |
| Other property | 84 | 3.476 | 1.113 | 1.927 |
| Provider versions | 12 | 5.229 | 4.147 | 0.856 |
| Other provider | 84 | 1.986 | 0.422 | 1.120 |
| All version reads | 132 | 56.591 | 45.256 | 8.987 |
| All other commands | 886 | 31.350 | 9.668 | 17.196 |

Using the [common interval](../../research/M2/policy-version-freshness.md#what-changed-before-the-restart-timeout)
on **first startup** in both runs, the time from the end of collection 6
to the start of 23 rose from 79.063 seconds in the
[completed run](retained-policy-wait-cpu-manifest.json) to 84.712 here.
Of the 5.649 additional seconds, backing reads contributed 2.262,
system-use collections 2.048, adjusted policy gaps 1.301 and remaining
work 0.038. Here the new commands explain 15.922 of the 16.705 seconds
in those gaps. Version reads took 10.461 seconds and other commands
5.462 seconds, leaving 0.783 seconds for surrounding work. Totals use
unrounded microseconds. The prior run cannot split those gaps.

Across activation, the same 108 backing and system-use version commands
rose from 43.140 to 46.130 seconds elapsed and from 41.285 to 44.187
seconds of accounted CPU. Including the 24 newly measured version calls,
version reads consumed 54.243 CPU seconds. The evidence points to
cumulative cost across readers. It cannot attribute the variation to a
specific utility, scheduling or host load across separately instrumented
guests. The next step is to review the pinned FreeBSD 15.1
`/bin/freebsd-version -kru` implementation and map the work required
for each component of the tuple. The existing wait on `/usr/bin/timeout`
cannot separate that work from guard overhead. No optimization, shared observations or deadline changes are approved.

Facts and both reviews passed 135 controls. The ZFS parent failed at
the first child. Both readers rejected the transcript. Guest cleanup,
lease release and final journal state remain unverified. Host, supervisor
and device teardown passed with base, runtime and device backings
preserved. No retry was made. The UFS lifecycle was excluded. Full
qualification and native acceptance remain open.

The [FreeBSD version component source review](../../research/M2/freebsd-version-components.md)
identifies installed-kernel work for measurement. It provides no per-component
times, optimization approval or qualification change.

<a id="proposed-retained-close-diagnostic"></a>

### Adopted retained close diagnostic

Cam (@gonz0w) adopted this diagnostic in
[PR 478](https://github.com/gonz0w/horvium/pull/478), merged at
`0d407f643d3e6b4d58e9da7e3040b6ef43f08aab`. It addresses #305 and
M2-RECOVERY-001. The earlier failure and its unverified guest state remain
recorded above.

The [retained test](../../../internal/host/freebsd/execution_restart_freebsd_test.go#L137)
requires a non-nil finish error, rejected observation and successful release
before checking the journal. Its intended fault returns an unavailable error
only after the system collector succeeds and sees a closed owner during finish.
An earlier failure can also return a non-nil error. The 69.76-second child
and 398.42-second parent reported an assertion failure. Neither reported
expiry of its outer test limit. The log cannot distinguish the paths.

The test-only `close-post` fixture records whether its existing callback
injected the intended fault. A pass requires that witness and the unavailable
error category. Deadline and cancellation take precedence over unavailable.
On failure the child reports the witness, error category and, if reached,
nine boolean comparisons from the existing readback. The comparisons cover closed state, generation, owner
change, binding, census, metadata pending, native pending, disarm state and
changed bytes. Raw records and identifiers remain private. The original
assertion, ordering, wait, deadlines, output cap, lock, sentinel and
independent cleanup checks remain required. The diagnostic adds no collector
call, journal write, retry or reconstructed receipt.

The [portable regression](../../../internal/host/freebsd/execution_close_post_test.go)
first reproduced acceptance of an earlier unavailable error with matching
history but no injection. It now rejects that case, a joined deadline and
each individual mismatch. The intended fault with matching history passes. The existing retained controls remain
required. The December 24 result covers the owner suite on the current pinned
target. Other candidate-specific suites and broader recovery acceptance remain
pending. A diagnostic alone cannot qualify recovery or justify a product change.

<a id="proposed-single-policy-fixture-decision"></a>

## Adopted single-policy fixture decision

Cam (@gonz0w) adopted this amendment in [PR 477](https://github.com/gonz0w/horvium/pull/477)
at `c0b2aebaeb667800b50b157729859736eaab6eb8`. It amends the
[fixed-root Test Design](../../milestones/M2/retained-policy-startup.md#native-fixture-contract)
under M2-RUNTIME-002 and M2-RECOVERY-001. Implementation and new native
qualification remain separate from the December 23 observations above.

Startup and observation left at most 28.13 seconds for all other child work.
The stack reached the [final inspection](../../../internal/storage/execution_restart_retirement_freebsd.go#L105)
after the successor publisher returned. The [parent](../../../internal/host/freebsd/execution_policy_fixture_test.go#L393)
could not verify history or released leases after the unsuccessful child exit.
Do not infer the final journal contents, resume the job or repeat publication.
The [October failure](retained-policy-child-budget.md#regression-qualification-and-limits)
also interrupted finish. The [two-policy amendment](../../milestones/M2/retained-policy-fixture-budgets.md)
excludes this single-policy fixture.

### Fixture limits

| Fixture boundary | Earlier | Adopted | Accounting |
| --- | ---: | ---: | --- |
| Single-policy clean and clean-again child | 150 s | 330 s | Startup caller 120 s, observe 90 s, finish 90 s and 30 s shared by setup, immediate denials and assertions |
| Single-policy lifecycle parent on each filesystem | 480 s | 900 s | Two original children share one parent deadline with 240 s left for fixture work |
| Owner suite policy phase | 34 min | 76 min | Two 900 s and four 480 s parents total 3,720 s. Reserve up to four existing 30 s cleanup calls per parent and 120 s for process overhead |

The retained phase stays at 34 minutes. Together the phases use at most
6,600 seconds of the 7,200-second remote command. Keep the 9,000-second
supervisor, two-vCPU guest, single Go execution thread per policy child,
16 KiB output cap and existing independent cleanup limits. These are outer
bounds, not promises that every operation can finish. No new cleanup attempt
is allowed. Expiry at any level fails qualification.

Keep every product operation at its existing limit. Never renew a caller
context inside an operation, omit the final inspection, reuse native facts
or divide a lifecycle across unrelated owners. Revocation, denial, retained
and multiple-policy cases keep their child and parent limits.

### Acceptance before another qualification claim

1. **M2-OWNER-TIME-001** — First demonstrate that the current child cannot
   contain the three positive caller budgets. Test the exact child and parent
   selections, including both filesystems, all unrelated modes and rejection
   of unknown combinations. Require the original parent deadline through both
   children. Do not give a fresh parent allowance to the second child.
2. **M2-OWNER-TIME-002** — Bind the guest launcher and evidence reader to
   the same ordered 76/34 minute phases. Reject missing, changed, duplicated
   or reordered markers, skips, abnormal child exits and incomplete teardown.
   Keep earlier receipts bound to their original profile. Run the affected
   tooling regressions and full applicable portable review.
3. **M2-OWNER-TIME-003** — Under the [FreeBSD 15-only decision](../../project/charter.md#freebsd-15-only),
   run the complete owner suite on disposable 15.1/amd64. The previous 14.5
   target and its receipts remain historical. Require
   ten passing parents and all 580 controls including 394 retained controls,
   two clean cycles per filesystem, independently verified journal generations,
   ledger bytes, sentinels, lease release, guest restoration and host teardown.
   Stop on first failure. Reconcile publication, multiple-policy and history
   evidence separately before accepting #305.
