# Version freshness in retained-policy startup

**Keep independent version reads in every collector pass.** No pair of
current calls can share a previous result while preserving the accepted
observations and their failure points. The timing data show where to investigate
without changing the freshness guarantee.

This 2026-12-24 [review for #305](https://github.com/gonz0w/horvium/issues/305#issuecomment-8044600684)
examines [#493](https://github.com/gonz0w/horvium/pull/493) at
`b735fb81a010a538359be13cb8580bcef94713b6`. The reviewed product and
fixture sources match the signed CPU run at
`d42e0fe78d9214ccbd3e86915a4c964931e1595f`.
The [retained-policy design](../../milestones/M2/retained-policy-startup.md#original-lifecycle-and-policy-validation)
and [test design](../../milestones/M2/TDD.md#adopted-retained-policy-startup-test-design) govern M2-RUNTIME-002,
M2-STATE-001 and M2-RECOVERY-001. This is a source review and reanalysis
of disposable FreeBSD 15.1/amd64 receipts. It changes no contract or code.

## What one version observation proves

One fixed `/bin/freebsd-version -kru` command supplies three ordered lines
for the installed kernel, running kernel and userland. Each collector uses the
[release grammar](../../../internal/host/freebsd/pool_properties.go#L77)
and requires all three to belong to the same recognized release family. Patch
suffixes may differ **within** a tuple. Each collector independently
requires the ordered tuple to match **between** its two passes, including
patch suffixes. The parser's historical formats do not expand the
[current target](../../project/charter.md#freebsd-15-only).

For example, if only the installed kernel moves from `15.1-RELEASE-p3`
to `15.1-RELEASE-p4` between passes, both tuples can parse and the pair
must still fail. A cached first response would hide that change. A shared
result could also hide an unavailable command or an expired second read
even if the machine never changed release.

| Independent collector | What the version pair accompanies | On valid pass-to-pass drift |
| --- | --- | --- |
| [Persistent backing](../../testing/M2/persistent-backing.md) | Mount checks around each pass and actual filesystem identity for one leased descriptor. ZFS also resolves its pool. | [Discard backing with `ErrUnavailable`](../../../internal/host/freebsd/persistent_backing.go#L135) |
| [Pool properties](../../testing/M2/native-property-collection.md) | Selected pool, descendants, properties, state, features and topology. The release family selects the feature parser. | [Return zero observation and `ErrDrift`](../../../internal/host/freebsd/pool_properties.go#L100) |
| [Providers](../../testing/M2/property-provider-binding.md) | Match the selected topology and resolve all leaves against the current device graph, serials, geometry and attachments. | [Return no disks and `ErrDrift`](../../../internal/host/freebsd/pool_providers.go#L78) |
| [System use](../../testing/M2/property-system-exclusions.md) | All imported pools, mounts, swap, devices and system exclusions. | [Return zero view and `ErrDrift`](../../../internal/host/freebsd/system_use.go#L97) |

The [domain comparison](../../../internal/storage/execution_domains_freebsd.go#L239)
checks backing identities and the two system views. It does not carry the
raw version lines into the next window. Similarly the
[policy source](../../../internal/host/freebsd/execution_policy.go#L25)
returns pool facts, disks and system use. If one collector sees a stable
patch level twice and another sees a different stable patch level twice,
no global tuple comparison follows from these local checks. Requiring
global equality would add a new rejection condition. A single cached
tuple would instead remove observations. Neither change is authorized.

## Where a new read is needed

The [original factory](../../../internal/host/freebsd/execution_restart_freebsd.go#L12)
keeps journal and ledger leases across review and activation. Those leases
protect state ownership. They do not freeze kernel files, userland, pool
imports or device use. The boot identity check also cannot establish the
installed kernel and userland tuple.

| Boundary | Why the next inspection must stand on its own |
| --- | --- |
| [Closed review](../../../internal/storage/execution_startup_freebsd.go#L48) | Bind the original journal, objects, boot, complete census and policies. Guest preflight, seeding and earlier test parents provide no substitute. |
| [Activation entry](../../../internal/storage/execution_restart_freebsd.go#L51) | Recheck the reviewed state before constructing the successor. |
| [After entropy, before publication](../../../internal/storage/execution_restart_freebsd.go#L76) | Detect changes during successor construction before the durable write. |
| [After acknowledgement](../../../internal/storage/execution_restart_freebsd.go#L86) | Validate the actual active successor and its current surroundings before returning an owner. Failure can leave a published journal. Preserve blocked authority and uncertainty. |
| [Observation](../../../internal/storage/execution_startup_freebsd.go#L72), [unused close](../../../internal/storage/execution_restart_retirement_freebsd.go#L40) and restart | Observe again, inspect before and after the closed successor, and start a new review on restart. No token survives as a freshness grant. |

The first four rows make up one successful startup. Review has its own
90-second bound. All three activation inspections share one 90-second
budget under the [180-second fixture caller](../../testing/M2/retained-policy-lifecycle-caller.md).
Later operations and fixture setup are outside the startup counts.

### Inside one two-policy inspection

The [inspection](../../../internal/storage/execution_startup_freebsd.go#L201)
surrounds the complete policy scan with two separate
[domain windows](../../../internal/storage/execution_domains_freebsd.go#L184).
Each window reads journal then ledger backing, collects system use,
rechecks both backings and collects system use again. The second window
also checks agreement with the first domain result. Retain each descriptor's
[own object checks](../../../internal/storage/execution_domain_freebsd.go#L27)
even on one pool.

Between windows, [each policy](../../../internal/storage/execution_policy_freebsd.go#L90)
gets its own pool, provider and system-use collections in that order,
then independent journal and ledger backing checks against that policy's
system view. The policy digest and census cannot replace those live facts.
Startup passes no runtime selection or shared window callback.

| Source of version calls | Per inspection | Activation only | Whole startup | Timed in #493 |
| --- | ---: | ---: | ---: | --- |
| Backing | 24 | 72 | 96 | Yes |
| System use | 12 | 36 | 48 | Yes |
| Pool properties | 4 | 12 | 16 | No |
| Providers | 4 | 12 | 16 | No |
| Total | 44 | 132 | 176 | 144 of 176 |

For a nonempty set of N policies, the [existing inspection model](policy-startup-inspection.md#original-inspection-composition)
gives 8 + 2N backing and 4 + N system-use collections. Add N property
and N provider collections, then multiply by two passes. That gives
24 + 10N version calls per completed inspection. The table uses N = 2.
Do not extrapolate to empty history, a failed prefix or a different
runtime path.

The additional 32 calls are source deductions. The
[provider pass](../../../internal/host/freebsd/pool_providers.go#L75)
uses a system cycle without opening a timed system-use collection.
The [pool reader](../../../internal/host/freebsd/pool_properties.go#L121)
uses a separate cycle. Neither contributes to the
[CPU groups](../../../internal/host/freebsd/wait_cpu_fixture.go#L19).
Counting those calls again as measured CPU, or multiplying by a mean
from another reader, would misstate the evidence.

## What changed before the restart timeout

Compare the [failed restart in #492](../../testing/M2/retained-policy-version-stdout-manifest.json)
with the [completed restart in #493](../../testing/M2/retained-policy-wait-cpu-manifest.json).
Use the same portion of each startup from the end of system-use collection
6 to the start of 23. This interval crosses the review-to-activation
transition. It is not an exact activation clock.

| Seconds in the common interval | #492 | #493 | Extra time in #492 |
| --- | ---: | ---: | ---: |
| Backing reads, rows 13–46 | 36.822 | 29.379 | 7.443 |
| System-use collections 7–22 | 34.114 | 26.927 | 7.187 |
| Gaps containing property and provider work | 17.663 | 13.653 | 4.010 |
| Remaining work | 0.341 | 0.241 | 0.099 |
| Total | 88.939 | 70.200 | 18.739 |

To reproduce, use the restart entry of `runs[0].startup_timings` in each
receipt. Indices below are one-based. For each group of six collections
beginning at 7, 13 and 19, take the gap from the end of the second to the
start of the third and the gap from the end of the third to the start of
the fourth. Subtract the fifth and sixth backing rows of that inspection
(the first policy's journal and ledger reads) from the latter gap. Sum
the six adjusted gaps. Each collection ends at its recorded offset plus
duration. Sum all durations within a backing row. Subtract the three
measured or derived categories from the common interval for the remainder.
Round only after subtraction.

These gaps include validation and surrounding work. They cannot isolate
the 24 additional activation version calls. Of the 18.739-second difference,
14.630 seconds were already visible in backing and system-use timings.
Backing version reads alone account for 6.011 seconds **within** that
14.630. The successful run's 108 measured activation version commands used
41.285 and 38.234 seconds of accounted CPU on first startup and restart.
The [CPU receipt limits](../../testing/M2/retained-policy-december.md#december-24-guarded-command-cpu-result)
apply. Separate guests and different instrumentation preclude a causal
comparison. No CPU record exists for the failed restart.

## Decision before optimization

Keep all observation points. A process-wide cache, a boot identifier,
a time-to-live or even one fresh pair per inspection would leave intervals
unchecked. A start/end pair could miss a temporary change seen by a policy
in the middle. Equal samples cannot prove that no intervening change occurred.

The next bounded measurement worth considering is to extend the existing
wait accounting to property and provider commands, separating their version
calls from other work by inspection. If a comparable slowdown
recurs, those timings could separate command costs from validation and
other work in these gaps. It requires a separate decision. A new run cannot recover
the missing measurements from #492.

The [backing regression](../../../internal/host/freebsd/persistent_backing_test.go#L140)
already changes a patch suffix. The [property test](../../../internal/host/freebsd/pool_properties_test.go#L90)
changes release families. The [system-use test](../../../internal/host/freebsd/system_use_test.go#L52)
injects an unsupported second response and the [provider cases](../../../internal/host/freebsd/pool_providers_test.go#L83)
exercise device drift. Neither case demonstrates rejection of two valid
tuples differing only in patch level. A later policy must actually read
again and fail on an invalid tuple even when the previous policy passed.

Before changing how any probe obtains a fresh answer, require a reviewed
design and failing-first tests for patch-only drift in each collector,
a failure on only the second pass, a transient failure confined to a
later policy or to the post-publication inspection, cancellation, capture
limits and cleanup debt. Preserve
zero partial results, the original guard and sole wait, unchanged deadlines,
the original leases and conservative post-publication failure. Recheck
the [full lifecycle gate](../../testing/M2/retained-policy-december.md#adopted-zfs-lifecycle-diagnostic)
on disposable FreeBSD 15.1 fixtures. The ZFS-only diagnostic cannot close
the UFS and ZFS qualification or recovery gates.
