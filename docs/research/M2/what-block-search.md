# Can a block search preserve FreeBSD version observations?

**Yes for a stable, successfully read file within the output budget.**
A bounded block scanner can
return the same first identification line as single-file `what -qs` and
start each search afresh. **Production equivalence remains unproven.**
Read errors, concurrent updates and the guarded command boundary need
separate treatment. Keep the existing startup path. The [fixture comparison](#fixture-comparison)
checks this narrow claim separately.

This [December 26 review for #305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8094631790)
covers Horvium at [#500](https://github.com/gonz0w/horvium/pull/500),
`eea32fe7a1ec5c3edd61db68bb8ebc38817d8631`. It uses source and existing disposable
FreeBSD 15.1-RELEASE-p3 amd64 evidence. The original review ran no candidate scanner.

## Why investigate the search

In the [six matched rounds](../../testing/M2/retained-policy-synthetic-scan-manifest.json),
moving the marker from byte zero to byte 20,624,128 added 385.2 ms elapsed
and 372.3 ms of accounted CPU on average. The two equal increments added
184.6 and 187.7 ms of CPU. Every round showed a CPU increase at both
steps. The [midpoint outlier and measurement limits](freebsd-version-components.md#december-26-synthetic-scan-results)
matter. These were warmed uniform files. FreeBSD already uses buffered
stdio. The hypothesis is that searching many bytes at once saves CPU
over examining each byte with `getc`. The measurements give no speedup
estimate for an alternative or for the failed ZFS activation.

## Observable behavior to match

The reference is the [15.1-p3 option and file handling](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/usr.bin/what/what.c#L41-L88)
and [search loop](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/usr.bin/what/what.c#L97-L125).
Limit the comparison to a single selected regular file, both flags and
working output streams. Compare exact bytes before applying any release
validation. The receipt binds the guest utility digest.
The [release source and script check](freebsd-version-components.md#match-the-source-to-the-two-guests)
establishes the script bytes separately.

- Quiet mode suppresses the file heading, leading tab and open warning.
  An open failure or no complete marker gives status 1 and no line.
- Find the earliest exact four bytes `@(#)` anywhere, including after
  binary zeroes. A mismatching byte can itself start a marker.
- After the marker, copy bytes verbatim until NUL, double quote, greater-than,
  backslash, LF or EOF. Exclude the terminator, append one LF and return
  status 0, even for an empty payload. CR, tabs, high bytes and another
  marker inside the payload are ordinary data. Stop after this first result.
- The [version script](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/freebsd-version.sh.in#L33-L76)
  applies its release filter **after** that selection. A nonmatching first
  string can yield no installed release even if a later one would match.
  Searching for a release prefix or accepting the last match changes behavior.
  Check the emitted tuple as well as command status. The pipeline ends
  with sed and does not independently establish the search's success.

## Why block boundaries need not change the result

Before a match, retain the last up to three bytes of the accumulated
input. Search that suffix followed by the next block in byte order.
Every four-byte candidate ending in the new block is present. No complete
candidate fits in the retained suffix alone. Taking the earliest match
therefore preserves the first match, even across repeated short reads.
On a miss retain the suffix of the **combined** input. At EOF discard
any incomplete prefix.

On a hit, switch permanently to payload handling, starting immediately
after the marker in that same block. Find the first terminator in each
remaining slice. Only copy preceding bytes. Finish exactly once, including
when the marker or terminator lands at a block edge. Consume returned
bytes before interpreting a simultaneous clean EOF. Never scan a stale
buffer tail or require another read after a complete result.

### Proposed differential cases

Here `·` marks an input split, escapes denote bytes and the expected
line includes the final LF. These are source-derived expectations.

| Input | Expected stdout | Status |
| --- | --- | ---: |
| Empty, no marker, or partial `@(#` at EOF | Empty | 1 |
| `@@·(#)A` or `@(#@·(#)A` | `A\n` | 0 |
| `@\x00@·(·#·)B\x00tail` | `B\n` | 0 |
| `@(#)` at EOF or followed immediately by a terminator | `\n` | 0 |
| `@(#)A·B\r\n` | `AB\r\n` | 0 |
| `@(#)A@(#)B` | `A@(#)B\n` | 0 |
| `@(#)other\x00@(#)FreeBSD 15.1-RELEASE-p3 test\n` | `other\n` | 0 |

Repeat with every marker split, one-byte reads, a payload longer than a
block, each terminator on both sides of a boundary, arbitrary binary bytes
and several markers in one block. Compare exact stdout, stderr and exit
classification against the pinned utility. Include output just below,
at and above the harness limit. The command's trailing LF counts.

## Where equivalence ends

The C loop tests EOF without checking `ferror`. A read failure inside a
payload can therefore produce a successful truncated line. A candidate
that rejects the I/O error is stricter. Record that discrepancy and
withhold acceptance rather than manufacturing a clean EOF. Also test
errors before a marker, bytes returned with an error, cancelled or
stalled reads, and output or close failures. An extra block may read
beyond a terminator. Avoid claiming identical I/O patterns or identical
results under racing writes. Neither implementation provides a snapshot.

Bound memory and output. On any unresolved error, overflow, cancellation
or uncertain drain, grant no partial observation. A direct `what` output
cap is a fixture limit. In production the [combined capture budget](../../../internal/host/freebsd/execute.go#L62-L95)
applies to the guarded script's stdout and stderr. Its internal pipeline
may discard a long string. Imposing a new limit there can change outcomes.
The diagnostic's 128 MiB image cap and fixed path also have no production
authority.

## Freshness and execution requirements

1. Keep every [independent observation](policy-version-freshness.md#where-a-new-read-is-needed).
   Resolve loader settings anew, open the selected image anew and search
   from byte zero every time. No cached descriptor, offset, digest,
   release or earlier failure can stand in for a read. Test a replaced
   image, changed loader selection, earlier inserted marker and a failure
   restricted to the second pass or a later policy.
2. Preserve installed, running and userland observations in order and
   the exact two-pass tuple comparison in backing, properties, providers
   and system use. Keep the established per-collector failure results.
   No new cross-collector equality rule follows. The two-policy path
   retains 44 calls per inspection, 132 in activation and 176 per complete
   startup. Revalidate through publication, observation, unused close
   and restart under the [retained-policy contract](../../milestones/M2/retained-policy-startup.md#original-lifecycle-and-policy-validation).
3. Keep the [native guard](../../../internal/host/freebsd/guard_freebsd.go#L16-L53),
   [sole wait and cleanup ownership](../../../internal/host/freebsd/command_owner.go#L150-L245),
   shared 90-second activation deadline, capture limits, cancellation,
   leases and conservative post-publication failure. An in-process file read can block past a context deadline.
   Replacing the script, changing its search path or inserting a helper
   alters the execution and trust boundary. Each requires design review.

**Original proposal.** Start with failing-first byte and fault cases
and a separately guarded, test-only differential on a disposable 15.1
guest. Use bounded synthetic files and the verified installed image.
Keep the original utility as the reference. Stop on a discrepancy and
preserve it. Only after correctness review compare paired elapsed and
CPU costs with balanced ordering, identical guards and fresh opens.
A later production decision still needs the full UFS and ZFS lifecycle
and recovery evidence. This review grants no optimization or acceptance.

## Fixture comparison

The [authorized comparison](https://github.com/gonz0w/horvium/issues/305#issuecomment-8095443602)
uses a [separate guest suite](../../testing/local-qualification.md#fixture-only-what-differential).
Only tagged test files contain the candidate. Each pair runs the pinned
utility and a fresh test process through the same native command guard.
A fixed shell wrapper runs literal arguments and appends one status byte
for success or a quiet miss. Other statuses fail the comparison. This keeps
a utility miss distinguishable from [ambiguous guard exit 1](../../../internal/host/freebsd/guard_status.go).
Any stderr, guard error or uncertain cleanup invalidates the result.

The [guest test](../../../internal/host/freebsd/what_differential_native_freebsd_test.go)
checks synthetic output against explicit expected bytes before comparing
the candidate. It compares the installed line in full after checking the
pinned marker and image. Reads use 1,024-byte blocks except for a one-byte
case. The 4,096-byte line budget includes LF. Capture reserves one extra
byte to compare a 4,097-byte line and one for status. An oversized line
is withheld. No raw payload enters the receipt.

A sequence at the same private path checks an initial hit, a missing
file, a replacement and a new earlier marker. This tests fresh opens
between calls. Loader selection stays fixed. Concurrent changes, the
script pipeline, policy-level faults and full startup remain outside this
comparison. Portable fault tests require withholding a result on read or
close error even where the reference could treat a read failure as EOF.

### December 26 results

The [signed candidate's receipt](../../testing/M2/retained-policy-what-differential-manifest.json)
records one supervised disposable FreeBSD 15.1-RELEASE-p3 amd64 guest
with one CPU and no attached test disks. All 31 comparisons passed.
There were 26 in-budget matches, including the verified installed kernel,
four quiet misses with status 1, and one identical 4,097-byte line
withheld by the fixture. No command emitted stderr. The replacement
sequence returned `old`, a quiet miss, `new` and then `a` as expected.
The utility, loader inputs and image were rechecked. Scratch removal,
base preservation and supervisor teardown passed.

This supports first-line matching for the sampled stable inputs. It
leaves the M2 ZFS timeout open. The next useful experiment is a paired
elapsed and CPU comparison on the same verified image with balanced
order and fresh opens. Include an early-marker control to estimate
process startup costs, since the candidate starts a Go test binary.
Report the full command costs separately from the extra cost of scanning
to a later marker. No production replacement or deadline change follows
from this run.

## Paired search costs

The [follow-up experiment](https://github.com/gonz0w/horvium/issues/305#issuecomment-8095738892)
keeps the 31 checks and adds 32 timed commands to the same disposable
guest. Each command must reproduce the exact installed line and status
without stderr. The original order `ABDC BCAD CDBA DACB DACB CDBA BCAD ABDC`
balanced position and immediate predecessor within rounds. A and B were
the early utility and block searches, C and D their installed counterparts. The block
search uses the same 1,024-byte reads as the installed differential.

The early control is a full private copy of the verified image with the
marker and identical line written over the first bytes. Its contents are
checked before and after the eight rounds. The original remains read-only.
Both files are warm. Each observation includes guard, shell and search
process startup, a fresh open, search, output and joined cleanup. Elapsed
time comes from the command owner and user and system CPU from its sole
wait result. No separate probe or additional wait collects timings.

For elapsed and for user plus system CPU, subtract each search's early
control from its installed cost in the same round. Compare these differences
alongside the full installed commands. The control includes opening and
reading a small prefix, so subtraction approximates the added work of
reaching byte 20,624,128. It cannot isolate process launch exactly. The
files have different paths and cache histories. The candidate also starts
a Go test binary, so the full cost matters even if its scan is cheaper.

### Paired results on December 26

**The block search finished sooner and used less CPU on the installed
image in all eight rounds.** The [32 observations](../../testing/M2/retained-policy-what-costs-manifest.json)
come from one supervised disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG
guest with one CPU and no attached test disks. All 31 correctness
comparisons passed again. Both inputs were 29,370,112 bytes. The
control, utility, image and loader checks passed, as did scratch removal,
base preservation and supervisor teardown.

Each row is a mean in milliseconds per guarded command. Accounted CPU
is user plus system time, summed before rounding.

| Search and input | Elapsed | User | System | Accounted CPU |
| --- | ---: | ---: | ---: | ---: |
| `what -qs`, early | 28.215 | 4.829 | 18.353 | 23.182 |
| Block, early | 47.290 | 11.239 | 18.730 | 29.968 |
| `what -qs`, installed | 358.220 | 288.957 | 54.384 | 343.342 |
| Block, installed | 309.739 | 46.867 | 248.318 | 295.185 |

Compute each difference within its round in microseconds, then summarize
the eight differences in milliseconds. Positive values in the last two
rows favor the block search.

| Difference | Mean elapsed | Median elapsed | Mean CPU | Median CPU |
| --- | ---: | ---: | ---: | ---: |
| `what` installed minus early | 330.005 | 329.847 | 320.160 | 319.471 |
| Block installed minus early | 262.450 | 271.299 | 265.217 | 264.174 |
| Installed `what` minus installed block | 48.480 | 49.982 | 48.157 | 45.682 |
| First row minus second row, paired | 67.555 | 55.438 | 54.943 | 51.568 |

The block process cost more on the early control in every round. Its
first early call took 136.791 ms elapsed with 30.578 ms CPU. The other
seven took 33.212–35.547 ms elapsed. The cause is unknown. Keeping this
sample raises the mean adjusted advantage, so the **55.438 ms paired
median** better describes the typical elapsed difference after adjustment.
The full installed advantage ranged from 19.923 to 68.898 ms elapsed
and 40.266 to 67.011 ms CPU.

The most useful lead is the shift in CPU time. On the installed image
the block process saved 242.091 ms of user CPU on average but spent
193.934 ms more in the system. At 1,024 bytes per read, reaching the
marker requires at least 20,141 reads from byte zero. Small reads may
explain some of that system cost. These measurements cannot attribute
it to a particular syscall.

The [failed activation](freebsd-version-components.md#work-per-successful-tuple)
made 132 independent version observations. These standalone measurements
do not show whether changing the search would fit the 90-second deadline.
The next proposed experiment compares 1 KiB, 16 KiB and 64 KiB reads
in the same fixture, keeping the original utility, early controls,
balanced order, exact output and fresh opens. Compare system CPU and
whole-command elapsed time before considering any production design.

## Read size comparison

The [next experiment](https://github.com/gonz0w/horvium/issues/305#issuecomment-8096035461)
keeps the 31 differential cases and uses 64 timed commands. In every
[round](../../testing/local-qualification.md#fixture-only-what-differential),
run the pinned utility and the same block scanner requesting 1, 16 and
64 KiB on both the early control and the installed image. Each combination
appears once at every position and follows every other combination once
within rounds. Require the same line, status, empty stderr, fresh opens,
identity checks, 90-second fixture bound and teardown as before.

Compare full system CPU and elapsed time first, then subtract each
command's own early control within the same round. The theoretical
minimum reads through the marker are 20,141, 1,259 and 315 respectively.
These are bounds from the marker offset and requested widths. The
fixture measures neither syscall counts nor physical storage activity.

### Read size results on December 26

**64 KiB had the lowest elapsed time and total CPU in every installed
round.** Most of the improvement came from moving beyond 1 KiB. The
[receipt](../../testing/M2/retained-policy-what-read-sizes-manifest.json)
retains all 64 observations from a single disposable FreeBSD
15.1-RELEASE-p3 amd64 TCG guest with one CPU and no attached test disks.
All 31 differential checks passed again. Every timed result matched the
installed line and status with empty stderr. Identity checks, private
file removal, base preservation and supervisor teardown passed.

These are means in milliseconds per installed command. Sum user and
system CPU before rounding. Compare within this guest because separate
runs can have different baseline costs.

| Search | Elapsed | User CPU | System CPU | Total CPU |
| --- | ---: | ---: | ---: | ---: |
| Pinned `what -qs` | 335.960 | 284.256 | 39.698 | 323.954 |
| 1 KiB | 285.111 | 47.028 | 216.851 | 263.879 |
| 16 KiB | 95.019 | 26.020 | 62.239 | 88.259 |
| 64 KiB | 84.905 | 40.858 | 37.552 | 78.410 |

Subtract the early command from its installed counterpart in each round
before averaging. These differences include any effects of the different
file paths and cache histories. The early command also reads a prefix,
so it approximates the fixed cost.

| Search | Early elapsed | Added elapsed | Added system CPU | Added total CPU |
| --- | ---: | ---: | ---: | ---: |
| Pinned `what -qs` | 24.802 | 311.158 | 27.707 | 303.374 |
| 1 KiB | 30.391 | 254.720 | 200.451 | 237.309 |
| 16 KiB | 31.459 | 63.560 | 44.033 | 61.018 |
| 64 KiB | 32.540 | 52.365 | 11.976 | 50.092 |

System CPU, total CPU and elapsed time decreased at both size steps in
all eight pairs, before and after the control adjustment. Moving from
1 to 16 KiB saved 154.612 ms of system CPU on average. Moving from 16
to 64 KiB saved another 24.687 ms of system CPU but used 14.838 ms more
user CPU. The latter step still reduced elapsed time by 4.147–15.420 ms
per installed command. The fifth 1 KiB call took 360.510 ms elapsed.
Keeping it gives a mean elapsed reduction of 200.206 ms from 1 to 64 KiB
and a paired median of 186.508 ms.

The high system cost is sensitive to read size. At 64 KiB the mean
system CPU was close to the utility's, with lower values in six of
eight pairs. Fewer read requests are a plausible explanation. The
experiment cannot establish the cost of individual system calls or
predict the result on hardware.

The next useful check is a fixture-only comparison of the complete
`freebsd-version -kru` tuple with a guarded 64 KiB alternative. First
review how to preserve loader selection, release filtering, failure
handling and the [independent reads](policy-version-freshness.md) without
modifying the installed script. These search measurements alone cannot
establish that activation fits 90 seconds. No production change or
lifecycle acceptance follows.

The [tuple comparison source review](version-tuple-comparison.md) examines
the guarded 64 KiB fixture against `freebsd-version -kru`. It adds no
execution or native acceptance.
