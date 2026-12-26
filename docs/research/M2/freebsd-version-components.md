# Where FreeBSD version checks spend time during ZFS startup

**The installed-kernel path dominates the guarded version check in this guest.** Each successful `-kru` invocation
parses loader settings and searches a kernel image before reporting the
running kernel and userland. In the failed first startup in
[#495](https://github.com/gonz0w/horvium/pull/495), almost all of the
observed version wait preceded first stdout data. That interval includes
shared costs. The lifecycle receipts alone cannot assign a duration to any one flag.
The [standalone measurements](#december-25-results) below isolate the
incremental cost of adding the installed-kernel check.

This [December 24 review for #305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8046094416)
uses Horvium `7ba5de58601c53df81236b7f7de3fb7f8509c7c2`.
The [retained-policy design](../../milestones/M2/retained-policy-startup.md)
and [freshness boundaries](policy-version-freshness.md) still apply.
The December 24 source review used existing receipts only. The separate
component experiment below changes no product behavior or qualification.

## Match the source to the two guests

The [completed run](../../testing/M2/retained-policy-wait-cpu-manifest.json)
and [failed run](../../testing/M2/retained-policy-collector-cpu-manifest.json)
used disposable FreeBSD 15.1-RELEASE-p3 amd64 guests. I checked each
retained serial and qualification log against its receipt's SHA-256.
Both boot banners identify `releng/15.1-n283611-88e7371d9dc2`.
Both qualification logs report the same SHA-256 for `/bin/freebsd-version`.

`99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571`

To reproduce the script digest, use the raw
[template](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/freebsd-version.sh.in)
at `88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da`.
Apply the [Makefile substitutions](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/Makefile#L7-L16)
with the [release values](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/sys/conf/newvers.sh#L52-L54).
Replace all occurrences of `@@TYPE@@`, `@@REVISION@@` and `@@BRANCH@@`
with `FreeBSD`, `15.1` and `RELEASE-p3` respectively. Preserve line endings
and hash the resulting bytes. This reproduced the digest above without
executing the script. The match covers the script alone. The helper
descriptions below use source from that revision.

## Work per successful tuple

The [native guard](../../../internal/host/freebsd/guard_freebsd.go#L16-L38)
runs the script through `/usr/bin/timeout`. The
[executor](../../../internal/host/freebsd/execute.go#L62-L91) sets only
the C locale and fixed search path in the child environment. Guard and shell
startup, pipes, waiting and cleanup are shared across all three values.
The [shell dispatch](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/freebsd-version.sh.in#L106-L155)
selects the following order regardless of option order.

| Component | Work that repeats | Cost to distinguish |
| --- | --- | --- |
| [Installed kernel, -k](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/freebsd-version.sh.in#L33-L70) | A first sed filters loader settings from `/boot/defaults/loader.conf`, `/boot/loader.conf` and `/boot/loader.conf.local`. The shell derives the kernel path (default `/boot/kernel/kernel`) and checks the file and read access. A pipeline runs `what -qs` and a second sed to extract the release. | Configuration reads, shell substitutions, three external utility invocations and a variable-length image search. |
| [Running kernel, -r](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/freebsd-version.sh.in#L72-L77) | The script invokes `sysctl -n kern.osrelease`. | One external utility invocation and a live kernel query. |
| [Userland, -u](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/freebsd-version/freebsd-version.sh.in#L79-L84) | The shell prints the build-time release using its [echo builtin](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/bin/sh/builtins.def#L57). | Shell expansion and output. There is no separate version lookup. |

The [kernel build](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/sys/conf/newvers.sh#L315-L319)
embeds an identification string. [what](https://github.com/freebsd/freebsd-src/blob/88e7371d9dc26f85dfc1b008cbe59ebc7e4a33da/usr.bin/what/what.c#L51-L124)
opens the selected file and examines bytes with buffered stdio. Its
`-s` option stops after the first identification string, before sed
checks whether that string matches the FreeBSD release pattern. The
position of the marker matters. Neither a full-image scan on success
nor a physical disk read per call follows from the source. Even cached
bytes require processing. The receipts contain no marker offset or cache
measurements.

For the 132 successful version tuples during the failed activation, the
source implies 264 sed invocations, 132 image searches and 132 sysctl
invocations. These are nested within the guarded calls. Adding their
CPU to the [existing wait totals](../../testing/M2/retained-policy-december.md#adopted-guarded-command-cpu-diagnostic)
would risk counting the same work twice.

## Where the extra wait accumulated

Compare first-startup activation in both receipts. Only backing and
system-use reads have [first-data timing](../../../internal/host/freebsd/version_stdout_fixture.go#L26-L54).
Each row covers the same 108 paired version calls. The 24 property and
provider calls in #495 have separate elapsed and CPU totals only.

| Activation version calls | Wait (s) | Launch completion to first data (s) | First data to observed exit (s) |
| --- | ---: | ---: | ---: |
| #493, completed | 42.497569 | 41.606121 | 0.891448 |
| #495, timed out | 45.503783 | 44.562864 | 0.940919 |
| Increase | 3.006214 | 2.956743 | 0.049471 |

Use the first entry in `runs[0].startup_timings`. Sum column 3 of the
last two `version_us` rows for wait. Add column 2 of the last two
`stdout_us` rows (signed first-data offsets) for the middle duration.
Negate that offset sum for the final column. Columns here are one-based.
The values sum microsecond-truncated observations.

About 98.4% of the additional wait preceded first observed data. On a
valid tuple the first line comes from the installed kernel. The sink can
receive several lines at once, and its reader can run late. This interval
therefore includes guard and shell work after launch, scheduling and
possibly later components. It cannot isolate the scan or prove why the
two guests differed. Across all 132 activation calls in #495 the
[measured totals](../../testing/M2/retained-policy-december.md#december-24-property-and-provider-timing-result)
were 56.591 seconds elapsed and 54.243 seconds accounted CPU. These
overlap the table and include launch and cleanup.

## Standalone component experiment

The [December 25 continuation](https://github.com/gonz0w/horvium/issues/305#issuecomment-8078377713)
uses the [standalone diagnostic](../../testing/local-qualification.md#freebsd-version-component-diagnostic)
in a separate disposable FreeBSD 15.1 guest. Compare fixed `-u`,
`-ru`, `-ku` and `-kru` invocations with the same guard, environment,
single CPU and joined wait accounting. Keep these probes outside the
timed lifecycle. Record one initial full
tuple separately. Each of four subsequent rounds uses every option set
once. Each set occupies every position once and follows each other set
once within rounds. Require exactly the corresponding lines of the pinned
15.1-RELEASE-p3 tuple. Stop on failure or drift. The overall collection
limit is 90 seconds, independent of the startup activation clock.

Compare elapsed and user/system CPU within matched rounds. Adding `-k`
to `-ru` and to `-u` estimates the incremental installed-kernel path
under two conditions. Adding `-r` to `-ku` and to `-u` does the same
for the running kernel. Differences between those estimates indicate
order, interaction or measurement variation. The `-u` baseline includes
shared overhead. Even a large installed-kernel increment would still
combine loader processing, utility startup, scanning and filtering.
Keep all original freshness checks, failure handling and deadlines intact.

## December 25 results

**Adding the installed-kernel check to `-ru` cost 375.6 ms per call
on average**, about 94% of the mean full command elapsed time. The
increment in accounted CPU was 365.1 ms. Both comparisons that add
`-k` show a large CPU cost in every round.

The [sanitized receipt](../../testing/M2/retained-policy-version-components-manifest.json)
records one disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG guest at signed
`f75fbd0ad83d65dbef3ee584cb747a453ce5e264`. The image metadata describes
a two-CPU default. The runner selected one CPU and the guest verified
one. No test disks were attached. The script digest matched the source
review. All 17 guarded samples passed. The initial `-kru` reference took
490.494 ms elapsed and 433.882 ms of CPU. It is excluded from the four
matched rounds. It was the first measured call, with no claim about
cache state.

| Flags | Mean elapsed (ms) | Mean user (ms) | Mean system (ms) | Mean accounted CPU (ms) |
| --- | ---: | ---: | ---: | ---: |
| `-u` | 18.026 | 3.552 | 10.333 | 13.885 |
| `-ru` | 23.088 | 8.009 | 10.902 | 18.911 |
| `-ku` | 429.150 | 307.728 | 70.901 | 378.628 |
| `-kru` | 398.652 | 297.205 | 86.846 | 384.051 |

For each pair below, subtract the second call from the first within
each round of `runs[0].samples`. Sum user and system microseconds before
subtraction for CPU. Average the four differences and convert to
milliseconds before rounding. The range covers all four differences.

| Pair | Mean elapsed difference (ms) | Elapsed range (ms) | Mean CPU difference (ms) |
| --- | ---: | ---: | ---: |
| `-kru` minus `-ru` | 375.564 | 366.951 to 384.196 | 365.140 |
| `-ku` minus `-u` | 411.124 | 369.137 to 523.472 | 364.743 |
| `-ru` minus `-u` | 5.062 | 2.220 to 6.345 | 5.026 |
| `-kru` minus `-ku` | −30.498 | −137.208 to 17.279 | 5.423 |

The negative mean in the last row reflects variation between separate
calls. In round 3, `-ku` took 540.163 ms against 402.955 ms for `-kru`,
yet their accounted CPU differed by just 2.207 ms. That round remains
in the results. The data do not establish that adding a running-kernel
query makes the command faster. The `-u` measurement includes shared
startup, guard and cleanup costs.

The 132 version observations in the failed activation make this repeated
work relevant to the timeout. This standalone guest cannot quantify
savings in that lifecycle or explain the variation between guests.
The next useful measurement is a separate guarded comparison of the
kernel image search (`what -qs` on the verified installed image) with
the complete installed-kernel path. Verify loader selection and the
expected release first. This would test how much work the search alone
accounts for before considering any change to the collector.

Host teardown, supervisor cleanup and base and runtime preservation
passed. No retry was made. The diagnostic grants no native acceptance.
The previous startup failure, unattempted restart on that candidate and
outstanding recovery checks remain open.

## Installed image comparison

The [next approved measurement](https://github.com/gonz0w/horvium/issues/305#issuecomment-8079507623)
extends the standalone guest test after the original 17 samples. It keeps
the same 90-second overall bound and uses no ZFS lifecycle operations.
The initial full tuple and subsequent projections must match the pinned
15.1-RELEASE-p3 guest. The earlier 17-sample receipt retains its original
scope.

The [fixture](../../../internal/host/freebsd/kernel_image_helpers_test.go)
accepts only the default loader selection. It checks the three loader
files used by the pinned script, allowing the two optional files to be
absent. It refuses alternate kernel or bootfile settings and changes to
the loader directory or search path. It never builds a command from file
contents. The first `@(#)` marker in `/boot/kernel/kernel` must identify
the expected FreeBSD release. The fixture records the zero-based marker
offset, image size and SHA-256 digests of the image and `/usr/bin/what`.
It repeats the checks and compares the digests, including those of the
loader files, after the last pair.

Each of four rounds compares `/usr/bin/what -qs /boot/kernel/kernel`
with `/bin/freebsd-version -k`. The direct search goes first in rounds
1 and 3. The installed version check goes first in rounds 2 and 4.
Both use the existing guard and joined command accounting. The fixture
rejects errors, unexpected output, drift and missing timing pairs.

The initial hash reads the whole image outside the measured intervals.
This comparison measures repeated searches after that read. The direct
command includes process startup, the guard, opening the image, scanning
through the first identification string, output and cleanup. Its elapsed
time cannot establish physical I/O or the cost of the byte loop alone.

## December 26 kernel search results

**The direct image search took 86.9% as long as the complete installed
version check** in this guest. The ratio for accounted CPU was 86.6%.
The search is the largest measured component to investigate next.

The [sanitized kernel search receipt](../../testing/M2/retained-policy-kernel-search-manifest.json)
covers one disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG guest at signed
`7d694e4c245fd1272761e1bde416d6b552a76032`. The runner and guest verified
one CPU despite the image metadata's two-CPU default. No test disks were
attached. All 17 version projections and eight paired commands passed.
The first marker started at byte offset 20,624,128 of 29,370,112
(70.2% through the image). Loader contents, kernel and utility digests
matched on recheck. The marker position describes where the search finds
the identification string. It does not measure storage traffic.

| Round | First command | Search elapsed (ms) | Installed elapsed (ms) | Search CPU (ms) | Installed CPU (ms) |
| --- | --- | ---: | ---: | ---: | ---: |
| 1 | `what` | 674.494 | 811.951 | 639.915 | 742.155 |
| 2 | `freebsd-version` | 641.018 | 806.059 | 601.555 | 765.221 |
| 3 | `what` | 671.325 | 736.262 | 619.900 | 685.365 |
| 4 | `freebsd-version` | 723.643 | 764.454 | 649.020 | 706.347 |
| Mean | Both orders | 677.620 | 779.682 | 627.598 | 724.772 |

Use `runs[0].kernel_image.samples`. Add user and system times for CPU.
For each ratio, divide the sum of the search times by the sum of the
installed times. Subtract the search from the installed
check within each round before averaging. The mean difference was
102.062 ms elapsed and 97.175 ms CPU. Elapsed differences ranged from
40.811 to 165.041 ms. These differences include variation between calls
and how the script invokes the search in a pipeline. They cannot isolate
the loader or filters separately.

**Implication for the timeout.** A search to this depth recurs in each
successful installed-kernel check on this image. The standalone results
help explain why repeated fresh observations can consume substantial CPU.
The four full `-kru` projections here averaged 862.859 ms excluding the
initial reference, compared with 398.652 ms in the preceding guest.
Applying these absolute times to the 132 calls from the failed activation
would mix different execution conditions. This experiment neither explains
the variation between guests nor demonstrates a startup fix.

A useful next step is to compare guarded `what -qs` calls on disposable
synthetic files of identical size with the same identification string
placed near the start and at the observed offset. That would distinguish
the cost of searching the prefix from fixed process overhead without
changing the real kernel, production probes or freshness boundaries.

Host and supervisor cleanup, base preservation and runtime checks passed.
No retry or lifecycle run was made. Full qualification, restart on the
failed candidate and native recovery remain open.

## Synthetic marker position comparison

The [approved follow-up](https://github.com/gonz0w/horvium/issues/305#issuecomment-8094066081)
holds the file length, marker text, utility and guard constant. The
[fixture](../../../internal/host/freebsd/synthetic_scan_helpers_test.go)
writes three private files the size of the verified kernel. Each byte is
ASCII `a` except for one `@(#)Horvium scan fixture` line terminated by a
newline. No kernel bytes are copied. The three positions are the start
(E), halfway to the observed marker rounded down (M), and the observed
kernel marker offset (L). File creation, full content checks and removal
are outside the command timings but inside the same 90-second test budget.

After verifying the files, the guest runs six rounds of three guarded
`what -qs` commands. Each round uses a different permutation. Each file
appears twice in each position in the order. All calls must return exactly
the same identification line with no stderr. The [evidence reader](../../../tools/check-version-components.py)
requires the original 25 samples, the observed image geometry, all 18
synthetic samples in order and successful verification and removal.

Within each round subtract E from L to estimate the extra cost of
searching the longer prefix. Compare M minus E with L minus M to check
whether the two equal increments have similar costs. The early sample
includes opening the file, buffered input, marker handling, output and
guard overhead. The difference includes any extra reads and processing.
This is a warmed, uniform input. Different file placement, scheduling
and the kernel's different byte distribution can affect comparisons.

## December 26 synthetic scan results

**Moving the marker 20,624,128 bytes from the start added 385.2 ms
elapsed and 372.3 ms of accounted CPU per call on average.** The late
marker cost more than the early one in all six rounds, regardless of
order. The timing difference accounts for 94.9% of mean late elapsed
time and 96.1% of mean late CPU. Searching the prefix explains most
of the synthetic command cost on this guest.

The [sanitized receipt](../../testing/M2/retained-policy-synthetic-scan-manifest.json)
covers one disposable FreeBSD 15.1-RELEASE-p3 amd64 TCG guest on signed
`03803f85bb7288a92d12af104b7dc732b3bd9348`. The guest confirmed one CPU.
All three files were 29,370,112 bytes. The original 25 calls and the 18
synthetic calls passed. The following times are milliseconds per call,
including the guard. Each position has six observations.

| Position | Byte offset | Mean elapsed | Median elapsed | Mean CPU | Median CPU |
| --- | ---: | ---: | ---: | ---: | ---: |
| E | 0 | 20.8 | 21.0 | 15.3 | 15.4 |
| M | 10,312,064 | 283.3 | 215.8 | 199.9 | 199.0 |
| L | 20,624,128 | 406.0 | 391.5 | 387.6 | 374.2 |

For each entry in `runs[0].synthetic_scan.samples`, add user and system
microseconds for accounted CPU. Group by round and subtract within each
round before computing differences. Divide the mean L minus E difference
by the corresponding L mean for each percentage. Round only at the end.

| Paired change | Mean elapsed (ms) | Median elapsed (ms) | Mean CPU (ms) | Median CPU (ms) |
| --- | ---: | ---: | ---: | ---: |
| M minus E | 262.5 | 195.0 | 184.6 | 183.7 |
| L minus M | 122.7 | 175.7 | 187.7 | 175.4 |
| L minus E | 385.2 | 370.7 | 372.3 | 359.1 |

**The equal increments had similar CPU costs.** CPU increased at both
steps in every round. In round 1 the midpoint took 633.839 ms elapsed
and 202.234 ms CPU, longer in elapsed time than the late marker.
The other five rounds increased in elapsed time at both steps. All
samples are retained. The wait result cannot explain the extra time
in that first midpoint observation.

In the same guest the verified kernel search averaged 438.9 ms elapsed
and 409.5 ms CPU across four calls. That is consistent with substantial
work at the observed search depth. These calls preceded the synthetic
rounds and used different data. This comparison cannot establish an
exact breakdown for the real image or predict savings across the 132
fresh version observations in the failed activation.

**Next decision.** Review whether a fixture-only block search could
preserve the pinned utility's first-marker and termination semantics
while reading the image afresh. Define equivalence and failure cases
before benchmarking an alternative. The result grants no production
change, caching, skipped observations or deadline extension.
The [block-search source review](what-block-search.md) finds that matching
the stable byte stream is feasible. It implements no alternative and does
not establish production equivalence or qualification.

The guest verified all three files before and after measurement and
removed its private directory. Host and supervisor cleanup and base
and runtime preservation passed. No test disks were attached and no
retry was made. The ZFS lifecycle was outside this diagnostic. The
startup timeout, restart and recovery gates remain open.
