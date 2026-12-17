# Refusing retained jobs at clean startup

Adopted Test Design, December 17, 2026, through [PR 467](https://github.com/gonz0w/horvium/pull/467).
The test-only fixture passed on both targets on December 17, 2026.
The [manifest](../../testing/M2/retained-policy-root-history-manifest.json)
records the execution and teardown.
Cam (@gonz0w) owns this decision. [Issue 305](https://github.com/gonz0w/horvium/issues/305)
blocks [M2-RUNTIME-002](https://github.com/gonz0w/horvium/issues/139).

Can the original root helper reject a valid closed ledger **because it contains
a job**, even if that job succeeded or belongs to another pool? A refusal caused
by a broken journal, missing pool or expired caller would hide a regression.
Require a successful read of the same metadata before testing refusal. After the
attempt, every job, submission and pool hold must still be present.

## Adopted fixture

Use a fixture for refusal tests only. Publish both formats of job history
**before** initializing a test journal, with the original leases held throughout.
Keep the [adopted commissioning sequence](retained-policy-startup.md#native-fixture-contract)
for every positive lifecycle test.

At [the reviewed baseline](https://github.com/gonz0w/horvium/commit/01a236f2a2368f07c1d95f9e46a46aede50802bb),
the [commissioned fixture](../../../internal/storage/execution_policy_fixture_freebsd.go)
publishes ownership. The [journaled publisher](../../../internal/storage/execution_publication_freebsd.go)
accepts ownership and property jobs. It cannot publish legacy jobs. Appending a
legacy record afterward would invalidate the confirmed census. Extending the
runtime publisher just to create test data would change the production contract.

The [storage history tests](../../testing/M2/retained-policy-native-history.md)
already use this order with real filesystem operations and supplied boot,
policy and physical-use facts. The [two-pool root tests](../../testing/M2/retained-policy-native-review.md)
exercise native producers with no jobs. The [December startup results](../../testing/M2/property-runtime-owner.md#december-15-native-results)
and the later successful backend run do not establish refusal in this combination.
The fixture exercises the startup reader. It cannot qualify
commissioning over existing data, shutdown after work or recovery of an executor.

## Cases and expected records

Use the [seven-device disposable profile](../../testing/M2/retained-policy-native-facts.md).
Call the two real mirrors A and B in ownership filename order. Keep both
imported even when only one has an ownership record. Use their observed pool
and filesystem GUIDs. Give each case new protected journal and ledger paths.

| Case | Ownership | Legacy jobs | Property jobs | Nonterminal / terminal |
| --- | --- | --- | --- | --- |
| Same pool | A | All seven on A | All seven on A | 8 / 6 |
| Other pool | B | All seven on A | All seven on A | 8 / 6 |
| Mixed pools | A and B | All seven on B | All seven on A | 8 / 6 |
| Completed alone | A | None | One succeeded on A | 0 / 1 |
| Cancelled elsewhere | B | One cancelled on A | None | 0 / 1 |

“All seven” means one each of queued, applying, observing, reconcile-required,
succeeded, failed and cancelled. Only the last three are terminal. The last two
rows isolate terminal records that an implementation checking only nonterminal
jobs could miss. They do not cover every possible single-record history.

Run each row on UFS without soft updates and on ZFS with separate journal and
ledger datasets, on both FreeBSD/amd64 15.1 and 14.5. That gives ten refusal
cases per release. The [M7 image choice](../../project/charter.md#first-appliance-image-target)
leaves these source targets unchanged.

## Prepare a controlled history

For M2-STATE-001 and M2-OWN-001, adapt the
[storage seed](../../../internal/storage/execution_policy_native_test.go)
inside the FreeBSD fixture build only. Require the existing disposable VM
guards, real and effective root, fresh exclusive paths and verified devices.
Do not expose the seed in a normal build or return a publication handle.

1. Collect native member, scope, provider, system and boot facts. Check the
   independent data sentinels and disjoint metadata backing. Construct the
   expected records with the existing codecs. Use distinct job, submission
   and plan IDs. Bind each property history to its matching intent. These are
   synthetic histories, including their recorded outcomes. Launch no worker.
2. Open the original private journal store first, then the ledger lease.
   Keep the store's one initialization opportunity. The public pair opener
   deliberately disables it and must stay observation-only. Publish the exact
   policies and each successive history prefix through the original ownership,
   legacy job and property job publishers. Require each acknowledgement.
   Compare the native catalog and reservations with the expected records.
3. Generate fresh, distinct installation and owner identities. With both leases
   still held, observe the complete binding and census for that installation
   using fixed native backing and system sources. Require an absent journal.
   Use the current kernel boot ID. Initialize generation 1 active through
   the strict journal store with the observed binding and census.
   Publish only its generation 2 closed successor.
4. Read back the exact acknowledged closed record, unchanged census and stable
   boot. Require clear metadata and native pending fields and a clear restore
   barrier. Release both leases. Any discrepancy fails setup. Never edit JSON,
   reconstruct an acknowledgement, reseed or count a setup failure as refusal.

## Prove the reason for refusal

For M2-RUNTIME-002, M2-PRIV-001, M2-DRIFT-001 and M2-RECOVERY-001, require
all of the following observations for **each** row.

| Observer | Required result |
| --- | --- |
| Parent before startup | Snapshot both namespaces, including locks, identities and exact bytes. Require ordinary `ReviewExecutionStartup` on these paths with fixed native producers to succeed and close cleanly. Verify both locks are free and the snapshot is unchanged. |
| Fresh root child | Reserve the real process registration through `commissionExecutionOwner` with `executionRoot`. Call `ReviewExecutionPolicyStartup` with the same paths and fixed native producers. Trace calls without changing their results. Prove current boot and backing/system reads succeeded under both locks with a live deadline. |
| Child at refusal | Require `ErrDenied` from policy review itself, no other error, nil review and owner, and zero policy producer calls. Unexpected review success fails even if the outer factory later denies. Never call Activate or FinishIdle. No backend, permit or native effect can follow. |
| Child after refusal | Verify both leases released. A second registration attempt with a live context must fail before entering its factory. Never reset the registry. Emit one complete result for the selected case and exit normally. |
| Parent after Wait | Require the original successful Wait and exact child result. Recheck every name, protected object, byte, generation and sentinel. Reopen for inspection, compare the full catalog, all submission identities, restart summaries and every pool holder against the expected set, then verify release of both locks. |

Keep the existing four-entry policy snapshot helper unchanged. A mixed ledger
has 17 entries including the lock. Use the exact expected names for each row
and enforce existing record and aggregate bounds before reading contents.
Missing, additional or replaced entries fail the case.

## Evidence and stopping rules

The seed was reviewed against [ADR 0009](../../adr/0009-property-executor-recovery-mechanism.md)
and the [adopted Test Design](TDD.md#adopted-retained-policy-startup-test-design).
First show that the evidence checks reject a missing row, wrong pool or state,
duplicate result, early denial, lost holder, skipped child and failed teardown.
Then require the complete positive evidence set. These checks test the evidence
reader. The product already rejects retained jobs.

Before native execution, pin the artifact hash and cumulative time and storage
budgets in the implementation review.
Keep the existing review limits of 90 seconds per operation, 150 seconds per
child and eight minutes per parent. Account for the retained facts child,
setup, readback and independent cleanup. Do not put five serial refusal
children in a single eight-minute parent or borrow the
[longer lifecycle allowances](retained-policy-fixture-budgets.md).

Use the same checksum-bound test binary on both releases. Retain the existing
positive and drift controls separately. Require independent guest inventories,
pool and mount cleanup, original process exit, host teardown and unchanged
backings. Stop on failure or uncertain cleanup and retain the failed evidence.
Native execution requires its existing authority. The remaining
lineage, concurrency, fault, capacity and recovery gates stay separate.

The test-only suite selects ten UFS and ZFS parents per release, one for each
case and filesystem. Each parent requires 16 history controls, 21 retained facts
controls and two normally waited children. It uses seven disposable devices.
The [prebuilt runner](../../../tools/bsd-policy-startup-history-prebuilt.sh)
selects the ten parents with a 100-minute suite limit. The
[evidence checker](../../../tools/check-policy-root-history-evidence.py) requires
the complete inventory. Each operation has a 90-second limit, each child 150
seconds and each parent work context 480 seconds. Cleanup uses its independent
context outside parent work. On FreeBSD/amd64 15.1-RELEASE-p3 and 14.5-RELEASE,
the same checksum-bound executable passed all ten parents, 370 controls and
20 normally waited children per release, with no skips or failures. Preservation
and teardown passed. Job outcomes remain synthetic test metadata.
