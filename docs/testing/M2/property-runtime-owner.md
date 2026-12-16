# Original execution owner and property backend composition

This private source composition addresses part of
[M2-RUNTIME-002](../../milestones/M2/property-runtime.md) for
[issue #139](https://github.com/gonz0w/horvium/issues/139). It connects the
policy-reviewed original restart owner to journaled property metadata, a shared
launch permit and the supervisor's original completion and wait. It does not
register a command or enable operator writes. The
[accepted recovery mechanism](../../milestones/M2/property-recovery-mechanism.md)
and [M2 Test Design](../../milestones/M2/TDD.md) remain authoritative.

## Ownership and publication

The private backend uses the registered original active restart owner and its
retained journal and ledger leases. Queued, applying, observing and outcome
metadata pass through the original journaled publication path. A transaction
publishes journal pending, the exact ledger successor and journal confirmation.
Original submission and claim acknowledgements remain tied to their existing
publication paths. Metadata confirmation preserves native pending.

Startup still refuses every retained job, including terminal jobs. Only a
review with at least one validated policy can supply the backend. Once the
original activation acknowledges its first job, later observations require
exactly that job and its matching terminal or nonterminal count. The original
journal binds the complete census. No second admission is available.

Original locked retry inspection can return existing metadata for an exact
retry, including an equivalent retry with a new job ID. This performs no new
publication and grants no new claim, admission receipt or launch authority.
Mismatched retries deny. Callback-only construction remains limited to isolated
test fixtures.

One permit is shared across backends belonging to the same owner. It is acquired
before applying metadata. Contention refuses the attempt and preserves the
queued job. The original ledger claim remains single-use. Before applying, the
backend persists the original supervisor token as native pending and uses that
same token for the private handshake. After ready, the original coordinator,
root identity, clock, native baseline, applying acknowledgement and activation
are checked again before authorization.

A completion receipt requires the matching completion frame, successful
original supervisor wait, boot checks and exact EOF. A copied receipt or token
cannot replace those observations. Independent post-effect observation and a
durable succeeded acknowledgement precede native-pending clearance and permit
release. Failed or lost acknowledgements, missing completion, failed wait and
reconciliation suspend later launches for the owner.

The lock order is backend, registered owner, original activation, original pair,
journal lease and ledger lease. The original activation serializes snapshots and
captures expected namespace changes at their sync callbacks. Retained directory,
lock and backing snapshots are compared between journal pending, ledger mutation
and journal confirmation. This prevents later journal confirmation from accepting
same-inode, same-mode directory change as an expected snapshot.

Admission marks both host and activation lifetimes used. Neither can use the
unused finish operation afterward. Close refuses to release an owner with an
active or suspended permit. Once native and outcome obligations finish, a used
owner may release its original leases while retaining the active journal and
job, policy and pool holds. This is not a used-lifetime clean close, retained-job
recovery or hold-resolution transition.

## Evidence and remaining gates

The preserved November 4 checkpoint compiled FreeBSD test binaries and the CLI
without executing them. That result belongs to its recorded source and does not
qualify this integrated candidate. Candidate-specific portable results and review
belong to the current work record.

### December 15 portable checks

On macOS 27.3 arm64 with Go 1.27.1 the restored host tests first failed to
compile on the base without the owner API. Two behavioral regressions then
failed against the recovered logic. The isolated catalog check accepted five
inconsistent histories after startup. An owner without a policy runtime could
reserve the shared slot. Neither observation established that a live system
could launch a change. Both checks now reject those inputs. The portable
contention test exercises reservation only, without a native activation.

Focused storage startup, policy and retirement tests and host owner, backend
and outer-drain tests passed. The CLI and the storage and host test binaries
compiled for FreeBSD/amd64. Each test binary compiled both with and without
the `horvium_native_fixture` tag. The outputs were hashed and removed without
execution. The private compile log has SHA-256
`e26481f215ddfeda46c38aed99b505ccc353ce62237d2bf0554c5138641d7248`.

### December 15 native results

The [candidate manifest](property-runtime-owner-manifest.json) binds the four
disposable FreeBSD 15.1-RELEASE-p3/amd64 QEMU guests to signed source
`3303b7c45bf905b405d682c6918aac5dabfd724c` after PR 465. Focused portable review
passed on that source. **The real quota path failed before submission.**
No timeouts, policy checks or launch requirements changed.

| Issue | Native check | Observed result |
| --- | --- | --- |
| [#305](https://github.com/gonz0w/horvium/issues/305) | Publication, retirement and interruption on UFS and ZFS | 8 parents and 990 controls passed with supplied policy facts |
| #305 | Two-policy native facts, review, first startup and restart on both filesystems | 5 parents, 293 controls, 13 waited children and 40 ordered observations passed |
| #305 | Fixed-root single-policy lifecycle, revocation, denials and retained startup | 10 parents and 580 controls passed |
| [#139](https://github.com/gonz0w/horvium/issues/139) | Journal ordering, retries, directory drift and lost acknowledgements | 9 cases passed on each filesystem |
| #139 | Supervisor authorization and original wait | Both parents passed, including revocation at ready and completion without a successful wait |
| #139 | Original backend, actual quota and independent postcondition | Review timed out at 135.04 seconds. No plan, admission, mutation or postcondition resulted |

A local driver used the repository's [prebuilt suites and result validators](../../../tools/local-qualification.py)
for the three #305 runs. The publication guest also ran the two journal tests.
A separate backend guest ran both supervisor tests and the quota test in order.
The driver checked the binary digest in each guest and required the expected
test names without skips. All three host-package guests used the same tagged
binary. The single-CPU lifecycle guest used seven disposable disks and the
[adopted caller limits](retained-policy-lifecycle-caller.md). The two-CPU owner
and backend guests each used five disks. One unrelated QEMU guest was present
at backend launch. These observations do not identify its effect on timing.

### Failure and teardown

At source `3303b7c`, the [backend fixture](../../../internal/host/freebsd/property_runtime_freebsd_test.go)
shared one 135-second allowance across setup, seeding, activation, review and
execution. It reported an expired context and uncertain native probe retirement
during review. The log does not identify which inner check exhausted the time.
The five-minute plan lifetime had not started. Cleanup could not verify the
owned datasets and pools. Two extra pools and four ZFS mounts remained at the
final guest census. That guest failed teardown. There was no retry.

The other three guests matched their starting pool, mount, memory disk, swap,
jail and test-process inventories. All four powered off and QEMU exited with
status zero. Independent checks found no owned process groups, listeners or
temporary fixtures on the Mac. The base image, firmware, emulator and attached
disk backings retained their expected hashes before disposal of the temporary
copies. Host cleanup and `make lab-status` passed.

### Original supervisor timing

A longer fixture allowance alone would leave a second timing question. At source
`3303b7c`, the supervisor started its ten-second exchange before ready. The
[backend](../../../internal/host/freebsd/property_backend.go)
then rechecked the runtime on both sides of a fresh claim collection before
authorizing the effect. This run never reached that exchange with the real
backend. The isolated supervisor passes cannot establish that timing.

### Approved timing correction

The [timing amendment](../../milestones/M2/property-recovery-mechanism.md#authorization-timing-amendment--2026-12-15)
separates bounded ready, fresh authorization and native effect phases. The
caller deadline, cancellation, five-minute plan expiry, original 145-second
control limit, complete fresh checks, original wait and reaper drain fence
remain binding. The disposable fixture records elapsed times for finite phases
and uses a separate cleanup context. This correction preserves the failed
observation above.

### Backend-only rerun on December 15

The [timing receipt](property-runtime-timing-manifest.json) covers signed
`77974d739f12a7102e3a2a6bb223619ebd209ac4`. **The original review timeout is
resolved. The full quota path remains unqualified.** The earlier #305 and
journal suites were outside this rerun.

Portable tests first exercised a characterization of the former shared
ten-second deadline. It cut the full authorization allowance short and did
not cap the callback at the earlier plan expiry. The integrated timing helper
passed the deadline, cancellation, missing callback and revocation tests.
Focused backend, acknowledgement and control tests passed. FreeBSD/amd64
compilation, signed focused portable review and supervised cleanup passed.

One disposable FreeBSD 15.1-RELEASE-p3/amd64 guest ran the three affected
tests with a single checksummed binary. No other QEMU guest was present at
launch. The backend test used `GOMAXPROCS=1` on the two-vCPU guest. The two
supervisor tests passed, including authorization delayed for eleven seconds,
cancellation and revocation at ready, start and ready failures, completion
without successful wait and a withheld original wait.

| Original backend phase | Elapsed seconds | Result |
| --- | ---: | --- |
| Seed | 39.42 | Passed |
| Activation | 87.65 | Passed |
| Review | 49.23 | Plan created |
| Submit | 183.15 | Queued acknowledgement |
| Claim | 0.02 | Original worker obtained |
| Execution | 138.84 | Plan expired before applying acknowledgement |

Submission, claim and execution to failure took about 322 seconds together.
The five-minute plan starts after review, before submission. Nine successful
clearance calls across review, submission and execution took 21.86 to 23.88
seconds each. These nested times are already included in the phase times.
They do not measure production performance.

The worker returned its last acknowledged queued record with plan expiry,
reconciliation and invalid-record errors. The [handoff](../../../internal/storage/property_handoff.go)
also encodes the returned acknowledgement on error. The invalid-record error
alone does not establish on-disk corruption. No quota launch occurred. The
real supervisor authorization, exact postcondition, restoration and terminal
hold checks were not reached. The observed expiry does not establish the
final journal contents or permit a retry of the job.

The original owner refused close with a pending permit. Guest teardown failed
with one extra metadata pool and three ZFS mounts. No guard or hold was reset.
The guest powered off, QEMU exited with status zero and independent Mac
teardown passed. The base image, runtime and disk backing hashes matched.
No owned processes, listener or temporary fixture remained. The host result
does not clear the guest failure.

### Approved active-runtime inspection change

The [inspection amendment](../../milestones/M2/property-recovery-mechanism.md#active-runtime-inspection-amendment--2026-12-16)
keeps full fresh checks for publication, permit and both ready-time boundaries.
Full inspections enclose native policy reads within joint-domain backing,
system-use, census and journal observations. For a single matching selected
policy, repeated liveness checks around independent collections can omit a
duplicate native policy read while still verifying both original domains,
system exclusions, boot, journal acknowledgement, policy census, jobs and
holds. Independent collections still validate the selected pool and its native
facts. Multiple or mismatched policies use full checks. No observation is cached.

The plan expiry, caller deadlines, full fresh authority checks, durable ordering,
original wait and #415 drain fence remain binding. During the refactor, the new
regressions failed when ready used ordinary binding checks and when the
inspection compared only the binding and census. They now require full checks
on each side of the claim and rejection of changed generation, boot, native
pending or unconfirmed metadata. The corrected candidate passed the focused
host and storage tests. Earlier failures remain recorded above.

### December 16 backend result

The [inspection manifest](property-runtime-inspection-manifest.json) records the
single disposable FreeBSD 15.1-RELEASE-p3/amd64 backend run on signed candidate
`a28dc38c327307a2e30d8a883f0d9b4115322fbc`. The original backend test passed in
463.57 seconds. Review took 14.70 seconds, submission 76.50 seconds and
execution 245.17 seconds. The second full ready-time inspection finished with
74.46 seconds remaining in the five-minute launch window. The worker finished
after expiry, as permitted for recording an already authorized effect.
These timings describe this fixture and do not establish production performance.

The run observed the 2 MiB local quota, exact durable succeeded outcome,
original supervisor wait, native-pending clearance, permit release and retained
pool hold. Used-owner idle retirement remained denied. Cleanup restored the
original zero/default quota and guest inventory matched. The guest powered off
and QEMU exited successfully. Independent host checks found no owned process,
listener or temporary fixture, and input and disk backing hashes remained intact.

### Remaining limits

The 15.1 results preserve earlier failed attempts. Supplied mixed-history cases
do not qualify fixed-root mixed history. The existing both-target startup gate,
retained-job recovery, restore and rebinding, used-owner retirement and full
#139 acceptance remain open. This campaign did not run FreeBSD 14.5.

Configured storage-control remains empty-only, foreground and unregistered. Its
unused shutdown path has no backend attached. No CLI, helper or service command
is registered, and no runtime write or operational support is enabled.
