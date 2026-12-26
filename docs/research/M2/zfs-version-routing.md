# Version selection for the ZFS startup fixture

Cam [adopted this design](https://github.com/gonz0w/horvium/pull/509#issuecomment-8098329925)
in [PR #509](https://github.com/gonz0w/horvium/pull/509) at
`0cb17189fde745a69d8a9cc224f3b57bda475888`. The
[ZFS comparison](../../testing/local-qualification.md#fixture-only-zfs-startup-version-comparison)
tests the installed version command and the guarded 64 KiB candidate during
startup. Native execution requires separate authorization. The production
command and retained-policy qualification requirements stay unchanged.

The [tuple comparison](version-tuple-comparison.md#three-way-results) found
matching successful output and lower elapsed and CPU time for the candidate in
one FreeBSD 15.1 guest. The [earlier ZFS run](../../testing/M2/retained-policy-december.md#december-24-property-and-provider-timing-result)
expired during first activation. It did not reach restart. A faster isolated
command does not establish that the lifecycle will complete.

This source review covers [#305](https://github.com/gonz0w/horvium/issues/305)
on merged source `0890cc4189da1dc1feb49c0ee3542964e11519a1`. The
[work decision](https://github.com/gonz0w/horvium/issues/305#issuecomment-8098206415)
scopes this review to routing, proof and custody. No fixture was executed for
this proposal.

## Select each command within startup

Keep the installed `/bin/freebsd-version -kru` as the reference. For the
candidate, use the existing pinned private script with `/bin/sh -o pipefail`
and `-kru`, as in the [tuple comparison](version-tuple-comparison.md#three-guarded-commands).
The script retains loader selection and calls the fixed 64 KiB helper. Its
stricter pipeline and intermediate output limits remain explicit differences
from the installed command.

Bind the selection to the [startup context](../../../internal/host/freebsd/execution_policy_lifecycle_deadline_test.go)
of each first and restart child in the explicit ZFS diagnostic only. Compile
the selector only for the tagged fixture. It accepts only the
fixed installed invocation or the verified candidate invocation. It must not
accept a caller-supplied executable, arbitrary arguments or shell text. Other
stages, setup, ordinary fixtures and ordinary builds continue to use the
installed command. Both selections pass through the existing
[native guard](../../../internal/host/freebsd/guard_freebsd.go), command owner,
capture limits and cleanup protocol. Selection must reach all four collectors
without caching any observation or changing their two-pass comparisons.

Mark each version request at the collector before native dispatch. The
[provider pass](../../../internal/host/freebsd/pool_providers.go) and
[system-use pass](../../../internal/host/freebsd/system_use.go) share a
reader, so the command path alone cannot distinguish them. At dispatch,
reject an unmarked version request during a selected startup. A missing
candidate must fail the run without falling back to the installed command.

The selector must preserve the original caller and nested deadlines, sole wait,
drain proof, leases, publication behavior and conservative failure handling.
Do not alter the [freshness boundaries](policy-version-freshness.md#where-a-new-read-is-needed).
The startup context ends with that call. Observation and retirement use the
installed command and keep their existing checks.

## Prove the selected command

The existing [version timing](../../../internal/host/freebsd/version_timing_fixture.go)
covers backing and system use, while the [CPU groups](../../../internal/host/freebsd/wait_cpu_fixture.go)
also include properties and providers. Counts of timings do not prove which
executable ran. Add bounded fixture evidence that associates collector,
inspection and arm with the exact selected path and arguments. Record selection,
launch and completed guarded wait separately. Reject unexpected routing,
arguments, duplicate events, missing completion or an unrecognized arm. Keep
failure prefixes as incomplete evidence and never report them as a full pass.
Check the expected inspection, collector, pass and call position as each
event arrives. Compare the actual guard arguments at launch with the selected
invocation. Count completion only after wait and drain proof. Report compact
counts and the first mismatch within the [16 KiB child output limit](../../../internal/host/freebsd/execution_policy_lifecycle_fixture_test.go).

For each completed inspection of the two-policy fixture, expect 24 backing,
12 system-use, four property and four provider version calls. Four complete
startup inspections therefore have 96, 48, 16 and 16 calls respectively.
These counts apply to this fixture and do not predict a failed prefix. Preserve
all independent reads, output bounds and the existing bounded child transcript.
The evidence reader must reject missing, reordered or inconsistent records.

## Keep the private files available

The [helper](../../../internal/host/freebsd/what_differential_native_freebsd_test.go)
requires `/root/work/.tools/what-differential-native.test`. The
[lifecycle binary](../../../tools/bsd-policy-startup-lifecycle-prebuilt.sh)
has a different name. Both are [compiled](../../../tools/local-qualification.py) from
the same package with the fixture tag. The lifecycle parent can exclusively
create a regular copy of its admitted binary at that path, verify its digest,
ownership and permissions, and refuse a pre-existing destination. It owns the
copy and the two exclusively created scripts throughout both children and their
waits. Verify the installed script, candidate, helper, loader inputs and kernel
image before each child enters and before a successful exit. Recheck ownership,
identity and bytes before removing only files the parent created. Report cleanup
failure even if the child failed. The existing [script custody](../../../internal/host/freebsd/version_tuple_scripts_fixture_test.go)
also applies to this comparison.

The command owner supplies a [clean environment](../../../internal/host/freebsd/execute.go).
The helper therefore must not rely on inherited diagnostic variables. Keep its
fixed path and argument checks, image and line bounds, and fresh open on every
invocation. A changed or missing helper, script, loader or image stops the run.

## Required evidence before a decision

Before any authorized native comparison, require failing-first tests for exact
selection at each collector, both startup children and the absence of selection
outside the diagnostic startup. Cover changed paths or arguments, incomplete
launch and wait records, missing or replaced private files, cleanup failure,
cancellation and preserved guard deadlines. Cover patch-only drift, a failure
on the second pass and a later or post-publication failure for each affected
collector. Check that failed observations return no partial result and preserve
the existing uncertainty and lease rules.

Use the same signed build in separate disposable FreeBSD 15.1 amd64 guests
with the [original ZFS profile](../../testing/local-qualification.md#zfs-lifecycle-timing-diagnostic).
Keep the 90-second activation and 180-second startup limits, 390-second
child, 1,200-second parent work budget and 44-minute lifecycle phase.
Run the installed-command reference first. If it times out or another required check
fails, retain the prefix and cleanup evidence, stop the comparison and leave
the candidate and unreached restart unattempted. A later candidate-only run needs
a new decision and cannot establish a completed paired lifecycle comparison.
If the reference completes, the authorized candidate run can compare
its first startup and restart using the same checks. Record source, identities,
command selection, results and teardown for each run. Do not infer lifecycle
savings by multiplying the isolated tuple timing.

Any successful diagnostic remains limited to its fixture and host. The UFS and
ZFS qualification, restart and recovery gates for #305 and #139 remain open.
Remove the fixture by reviewed revert. Keep prior receipts with their original
source and preserve any failed run.
