# Comparing complete FreeBSD version tuples

**The 64 KiB fixture returned the same tuple in about one third of the time.**
See the [three-way results](#three-way-results) for the comparison and its limits.
Keep the installed command as the reference. Compare two private copies
under stricter pipeline checking to isolate the search change. The match
establishes agreement on successful tuples in this guest only.
The proposed candidate deliberately rejects some failures that the
installed script can hide.

This [December 26 review for #305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8096318094)
covers [#504](https://github.com/gonz0w/horvium/pull/504) at
`175e7811de691346e4cf2f3d3084829d8895c9f3`. It uses pinned source and
existing disposable FreeBSD 15.1 evidence. The original review included no new execution. The [implementation](#fixture-implementation) follows below.

## Why measure the tuple

In the [failed ZFS activation](../../testing/M2/retained-policy-december.md#december-24-property-and-provider-timing-result),
132 version calls took 56.591 seconds of the shared 90 seconds.
Activation expired in the final inspection. In a different guest the
[64 KiB search](what-block-search.md#read-size-results-on-december-26)
averaged 84.905 ms elapsed and 78.410 ms CPU against 335.960 and
323.954 ms for the pinned utility. Those were direct searches under a
status wrapper. They exclude loader processing, release filtering and
the other two values. Multiplying that difference by 132 cannot predict
the outcome of startup.

## One change to the search

I repeated the [release substitutions](freebsd-version-components.md#match-the-source-to-the-two-guests)
on the [pinned template](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/freebsd-version.sh.in#L29-L84)
in memory. The result is 3,664 bytes with SHA-256
`99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571`.
The literal `what -qs` occurs exactly once. For a reproducible design
check I replaced just those eight bytes with the following ASCII text,
excluding the final newline of the example.

```text
/root/work/.tools/what-differential-native.test "-test.run=^TestWhatScannerChild$" -- tuple 65536
```

The resulting 3,753 bytes have SHA-256
`01a765e9f1f2bb1210b459bdd640b3e05c197d72ed9ecdc5e71162d3f4cbf33e`.
This is a proposed fixture transformation. Neither script was executed during the review.
The [test child at review time](https://github.com/gonz0w/horvium/blob/175e7811de691346e4cf2f3d3084829d8895c9f3/internal/host/freebsd/what_differential_native_freebsd_test.go)
did not support these arguments. Its installed mode always chooses
a fixed file and would ignore a change of loader selection if used alone.

Preserve the script's quoted kernel pathname argument after the
replacement. A new private child mode must require exactly the mode,
the literal size and the resolved path `/boot/kernel/kernel`. Reject
any other argument vector before opening anything. Open that approved
regular file afresh from offset zero on each invocation. Keep the
128 MiB image bound, first-marker semantics, close-before-output check
and bounded [scanner](../../../internal/host/freebsd/what_block_fixture_test.go).
Reject a line over 4,096 bytes including LF before writing. The
[differential's extra byte](../../../internal/host/freebsd/what_stream_test.go)
exists only to observe an oversized line. Never pass that lookahead
through to the filter. This intermediate limit is stricter than the
original script's final capture budget.

Keep the original loader-file order, selection and access checks,
first-line release filter, live running-kernel query and embedded
userland value. Leave option processing and output order intact.
Do not edit guest base files, redirect PATH, inject loader variables,
evaluate configuration in the harness or assemble shell text from
paths or observations. The [loader precheck](../../../internal/host/freebsd/kernel_image_helpers_test.go)
only admits the pinned default case. It is no substitute for the
script's own selection on each call. Reject drift even if the new
image would report the same release.

## Three guarded commands

| Arm | Fixed invocation | Question |
| --- | --- | --- |
| A | Installed `/bin/freebsd-version -kru` directly | What does the actual caller pay? |
| B | `/bin/sh -o pipefail` on a byte-identical private copy with `-kru` | What changes with private script execution and stricter pipeline checking? |
| C | Same as B on the single-substitution copy | What changes when the 64 KiB child replaces the utility? |

Use distinct exclusive root-only directories with the same script
basename. Preserve the upstream notice and all other bytes. Verify
regular files, ownership, permissions, no symlinks and digests before
execution and again before cleanup. Bind the signed source, uploaded
binary digest, installed script, utility, loader inputs and image to
the [existing guest checks](../../testing/local-qualification.md#fixture-only-what-differential).
Create the copies inside disposable scratch only. Record hashes and
presence of optional files without retaining raw configuration.

The [base shell](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/sh/sh.1#L882-L894)
normally reports the final pipeline stage's status. With the script's
`set -e`, a successful sed can still mask a failed producer. B and C
enable `pipefail` so producer failure must also reject the observation.
Even then, a successful filter can emit nothing. Require the complete
tuple independently of exit status. The utility may treat an I/O error
as EOF, while the scanner withholds output. A comparison cannot prove
identical behavior on read failures or concurrent updates.

Use [executeNative](../../../internal/host/freebsd/guard_freebsd.go)
once per arm with fixed arguments and the existing C locale and PATH.
The shell, pipeline and helper stay inside the same guarded subtree.
No nested guard, second wait, shell status trailer or unguarded fallback.
Retain the ten-second command ceiling, remaining shared budget,
cancellation, sole wait and proof of drain. An [ambiguous guard exit](../../../internal/host/freebsd/guard_status.go)
still fences admission. A failed invocation ends the attempt.

## Proposed checks before any timing claim

1. Start with failing portable tests for wrong source digest, missing
   or duplicate edit site, altered suffix, stale copy, unsafe paths,
   wrong width and a changed loader-selected filename. Exercise split
   markers, non-release first hits, missing files, read and close faults,
   overflow, cancellation and incomplete cleanup. Verify rejection of a
   two-line success, extra output, stderr, reordered distinct patch levels,
   a failed producer after valid output and a missing wait sample.
2. After signed portable and separate source review, use one supervised
   disposable FreeBSD 15.1-RELEASE-p3 amd64 guest, one CPU, no attached
   test disks. Use trusted fixed synthetic inputs to check the shell's
   masked-failure case and stricter pipeline behavior before measurements.
   Keep expected negative statuses inside a bounded test assertion so
   they cannot be mistaken for successful tuples or bypass guard proof.
   Verify actual helper selection with a deliberately rejected path.
   Do not change real loader files to simulate drift.
3. Run one untimed correctness triplet, then all six permutations
   `ABC ACB BAC BCA CAB CBA`. Bound the suite to 90 seconds. Each
   invocation must independently produce exactly three LF-terminated
   `15.1-RELEASE-p3` lines, no stderr, successful exit and proven
   cleanup within the 4,096-byte combined capture limit. Use distinct
   synthetic values to test ordering because the pinned values coincide.
   This fixture expectation does not narrow the product release grammar.
4. Keep all 18 timed records in order. Require one joined elapsed,
   user and system sample per call. Compare A minus C for total effect,
   B minus C for the search change including helper startup, and A minus
   B for control overhead. Report paired means, medians and ranges for
   elapsed and summed CPU. Never add child CPU again or subtract another
   guest's startup estimate. Stop on mismatch, drift or uncertain cleanup.
   Remove private files and verify supervisor teardown and base preservation.
   Retain sanitized evidence and any failure without retry.

## Decision boundary

A favorable result would justify reviewing integration risks. Keep
[all freshness boundaries](policy-version-freshness.md), including
independent two-pass reads and collector-specific failures. No cached
tuple, path, descriptor, marker offset or earlier error can replace a
later observation. Preserve the [retained-policy contract](../../milestones/M2/retained-policy-startup.md)
and [test design](../../milestones/M2/TDD.md#adopted-retained-policy-startup-test-design),
including lease ownership, post-publication uncertainty and the shared
activation deadline. Production adoption would still require an accepted
design and UFS and ZFS lifecycle, restart and recovery evidence.

## Fixture implementation

The [authorized diagnostic](https://github.com/gonz0w/horvium/issues/305#issuecomment-8096704078)
has a [separate runner](../../testing/local-qualification.md#fixture-only-version-tuple-comparison).
It reuses the tagged binary name bound into the reviewed digest, with a
distinct opt-in, test selector and transcript. The [private scripts](../../../internal/host/freebsd/version_tuple_scripts_fixture_test.go)
are created exclusively and rechecked before removal. Only the new
tuple child accepts the three arguments above. It compares the selected
pathname byte for byte before opening the fixed kernel and limits
the intermediate line to 4,096 bytes.

The [guest controls](../../../internal/host/freebsd/version_tuple_native_freebsd_test.go)
send a synthetic line through sed after a producer exits with status 7.
The ordinary pipeline must return zero and the strict pipeline must
return 7 with identical output. A different kernel path must yield
child status 3 without output. Each assertion must itself complete
under the original guard. Only then can the correctness triplet and
six timed rounds proceed. The [reader](../../../tools/check-version-tuple.py)
requires the full ordered record, file identities, revalidation and
removal. Diagnostic completion also requires verified host and
supervisor cleanup.

## Three-way results

The [December 26 receipt](../../testing/M2/retained-policy-version-tuple-manifest.json)
records a single supervised disposable FreeBSD 15.1-RELEASE-p3 amd64
TCG guest with one CPU and no attached test disks. The controls confirmed
that ordinary pipeline handling masked a synthetic failure and that
`pipefail` exposed it. The helper rejected the changed kernel path.
All three untimed calls and all 18 timed calls returned the exact tuple
with empty stderr. The installed files, loader inputs and binary passed
revalidation. Private copies were removed, the base and runtime were
preserved and supervisor teardown passed.

Mean milliseconds per complete guarded call follow. Each arm has six
measurements. Total CPU sums user and system time before rounding.

| Arm | Elapsed | User CPU | System CPU | Total CPU |
| --- | ---: | ---: | ---: | ---: |
| A · installed | 351.056 | 299.619 | 41.680 | 341.300 |
| B · unchanged copy with pipefail | 349.773 | 277.098 | 63.864 | 340.962 |
| C · 64 KiB copy with pipefail | 118.773 | 53.117 | 56.743 | 109.859 |

Subtract the second arm from the first within each round, then summarize
the six differences in milliseconds. Positive values favor the second arm.

| Pair | Measure | Mean | Median | Range |
| --- | --- | ---: | ---: | ---: |
| A − C | Elapsed | 232.283 | 229.181 | 221.676 to 247.530 |
| A − C | CPU | 231.441 | 227.785 | 225.775 to 241.544 |
| B − C | Elapsed | 231.000 | 231.353 | 206.344 to 248.852 |
| B − C | CPU | 231.103 | 227.569 | 224.602 to 244.506 |
| A − B | Elapsed | 1.283 | 0.044 | −11.144 to 15.332 |
| A − B | CPU | 0.338 | −0.936 | −9.684 to 14.370 |

C reduced elapsed and total CPU against both controls in every round.
A and B traded places. The small mean difference between them makes
the switch to a private script with stricter pipeline checking an
unlikely explanation for the large B-to-C change in this guest.
The fifth C call took 136.773 ms with 111.126 ms CPU. All samples are
included. This warm comparison covers only one default loader selection
and one release tuple. It cannot establish failure equivalence or predict
the outcome of the timed-out ZFS activation.

**Next proposed review.** Trace how a fixture-only ZFS run could use
the same guarded candidate for each independent version call across
backing, properties, providers and system use. Require a reference run,
proof of the selected command at every boundary, unchanged deadlines,
publication and cleanup rules, and no production routing change. Resolve
how the private helper and scripts remain available to each process before
authorizing a lifecycle experiment. The timeout, restart and recovery
gates remain open.
