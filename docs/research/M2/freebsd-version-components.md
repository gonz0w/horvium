# Where FreeBSD version checks spend time during ZFS startup

**Measure the installed-kernel path first.** Each successful `-kru` invocation
parses loader settings and searches a kernel image before reporting the
running kernel and userland. In the failed first startup in
[#495](https://github.com/gonz0w/horvium/pull/495), almost all of the
observed version wait preceded first stdout data. That interval includes
shared costs. The receipts cannot assign a duration to any one flag.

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
