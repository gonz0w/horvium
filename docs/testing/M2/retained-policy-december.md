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
3. **M2-OWNER-TIME-003** — With approval, run the complete owner suite on
   disposable 15.1 then 14.5 using the same checksum-bound binary. Require
   ten passing parents and all 580 controls including 394 retained controls,
   two clean cycles per filesystem, independently verified journal generations,
   ledger bytes, sentinels, lease release, guest restoration and host teardown.
   Stop on first failure. Reconcile publication, multiple-policy and history
   evidence separately before accepting #305.
