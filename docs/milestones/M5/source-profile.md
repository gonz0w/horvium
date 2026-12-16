# Private read-only package source profile

The [December package](../../testing/M5/december-package.md) built with the
cleanup correction and both pkg scripts. Default removal failed the refusal test.
On December 15 the same archive passed strict, command-local deletion in an
inert guest and [installed inventory and restart](../../operations/M5-installed-inventory.md)
in a different guest. The older October package has separate [native results](#freebsd-151-package-staging).
Date: 2026-10-23. Refs [#159](https://github.com/gonz0w/horvium/issues/159),
[#160](https://github.com/gonz0w/horvium/issues/160),
[#161](https://github.com/gonz0w/horvium/issues/161).

## FreeBSD 15.1 package staging

The first retained 15.1 amd64 candidate built all 29 ports. Its package SHA-256
was `73d43f7c14b8759b61787ef40953a8abf6444fbd9bc7b7bb8b2a0a4fccabafcc`.
Both archived rc.d scripts had mode `0755`. The run stopped at the mode audit.
Poudriere reported deleting the named jail. The remaining guest cleanup steps
shared an exit status, so the failing step is unknown. The Mac supervisor
stopped the guest and host teardown was verified. [Native receipt](https://github.com/gonz0w/horvium/issues/160#issuecomment-7323405536).

Package revision 1 installs the substituted rc scripts into the stage and
assigns each a single `root:wheel` mode `0555` packing-list entry. The pinned
Ports framework's automatic rc-script packing-list entry specifies `0755`.
The private source distfile and service defaults are unchanged.

The [revision 1 build](https://github.com/gonz0w/horvium/issues/160#issuecomment-7362919389)
used application source `d392a97a79da9c5374a1a7f1c5e8cee2f479f380` and overlay
`4ca53dfe1e9b524902d5c2f5b3dad4b884c757aa`. All 29 ports built. The archive
`cd1487d76ac455dc86a5dd9059c931ae0047b05fc25cc039caabe0582afa0f3e`
passed the 15-file audit. A [second guest](https://github.com/gonz0w/horvium/issues/161#issuecomment-7362950415)
installed that digest with rc handling disabled, verified the files and removed
all 15 while preserving the fixture configuration at mode `0640`. Both guest
shutdowns and independent host cleanup checks passed. The receipts apply to
this private archive only.

The subsequent [installed inventory run](../../testing/M5/installed-inventory.md)
found a PID file group mismatch in revision 1. The revision 2 port uses the corrected script
and validates the group inherited from the protected runtime directory.
The initial trial used the original binary with a replacement service script.

[Revision 2](../../testing/M5/revision-2.md) built all 29 ports and passed the
15-file audit, inert install/removal and normal installed restart on 15.1/amd64.
That trial used the intact archive `b18dd8d9e9cfb1bf5bb7b085f84ab2795aced82a9e23eff30fced1e3ccf0a6d8`.
That application pin predates #415. Inspection of its retained `+MANIFEST`
found no scripts. The 15-file audit did not check package hooks. Never rely
on revision 2 for guarded replacement or removal.

The pinned [Ports framework](https://github.com/freebsd/freebsd-ports/blob/2e67f384802ff04abd34e706fb098e4cd999e7e6/Mk/bsd.port.mk#L4633-L4647)
expands the templates but does not register these two pre-scripts through
`SUB_FILES`. The current port puts both files in the standard package
directory. Check [the actual manifest](../../../packaging/ports/README.md#verify-the-package-guards)
before installation. Recovery, upgrade and rollback remain open.

For subsequent builds, export and checksum the archive before auditing the exact
payload. Pass the disposable guest's existing SSH argv and QEMU process to
[`retire`](../../../tools/m5_package_teardown.py) with an open text log and
`stage=True`. It records jail removal, an empty active/dying jail census,
scratch unmount, the guest's poweroff request and the original QEMU exit.
Verify supervisor group retirement, listener absence, fixture removal and
input hashes separately on the host. A forced stop remains a failed guest
teardown. #161 requires the qualified archive digest and successful guest and
host teardown before a fresh install guest may be used.

## What is implemented

The [overlay](../../../packaging/ports/horvium/Makefile) composes the existing
read-only helper and management commands through stock rc.subr and base daemon.
It contains fixed command/identity selection, separate protected supervisor
pidfiles, disabled service defaults, bounded TERM observation and refusal to
restart after uncertain stop. The package scripts report active or unknown
profile state without signals or cleanup. Ordinary pkg deletion can continue
after a script error. Only the [strict command in an inert guest](../../testing/M5/december-package.md#strict-deletion-in-an-inert-guest-december-15)
demonstrated refusal with pkg 2.8.4. Active config, credential state, identities and data
are not package-owned files. Setup/credential actions remain explicit existing
OS-administrator commands, never install hooks or logged service actions.

No new privileged controller, HTTP bootstrap, storage writer or restart loop is
introduced. The stock baseline follows the maintainer's continuation direction;
it needs no further architecture decision with these unchanged guarantees.
The [operator guide](../../../packaging/ports/horvium/files/package-lifecycle.md)
discloses the administrator/PID trust limit and readiness/cleanup distinctions.
Its protected `/var/run/horvium` directory is an explicit setup prerequisite;
after a boot that clears it, an administrator must prepare it again. Automatic
boot provisioning/enablement is outside this first lab profile.

## Application and overlay are two bound inputs

The private lab version `0.0.0.20261213` uses the SSH-signed [PR #464
head](https://github.com/gonz0w/horvium/commit/31ed0102a4f75bcb2ef07cd126491bee59a6d937).
Its tree `25c13deb8dadd440559aab9bd9d0c7c9bd715f2d` matches the signed
merge `0cf9c155a6640b7731d89673088e4a99eafb1d20`. It includes the cleanup
correction from #415 and `golang.org/x/sys v0.51.0` from #459. The port
overlay is reviewed separately. Each native receipt must identify both
commits. The new distversion starts without a port revision.

Two independent offline preparations on the Mac produced the same archive,
`source.mk`, `distinfo` and provenance. Each verified the source signature,
Go 1.27.1 binary, cached modules and unchanged go.mod and go.sum. The
[preparer](../../../tools/prepare-port-source.py) disables module downloads
and excludes ambient Go, proxy and VCS settings. It verified and vendored
325 files. This is a source check only.

| Input | Value |
| --- | --- |
| Private archive | `horvium-0.0.0.20261213-31ed0102a4f75bcb2ef07cd126491bee59a6d937.tar.gz` |
| Bytes | 4,424,220 |
| Archive SHA-256 | `e453e8e0d200b8883435c33b50084a1f16ee27f4db6f90643a0ca308b33d5c49` |
| Vendor manifest SHA-256 | `7a11170815d6d2fe60c7d3b5a6de1b65670f9a55cedd24742124f748536cc1d3` |
| Go binary SHA-256 | `132b69336a1f809932a8a20b0201dbbb980e86e3a323ae32e893639d83d71598` |

The [previous source profile](https://github.com/gonz0w/horvium/blob/0cf9c155a6640b7731d89673088e4a99eafb1d20/docs/milestones/M5/source-profile.md#application-and-overlay-are-two-bound-inputs)
retains the October inputs and original preparation limits.

The overlay uses the pinned M1 Ports framework commit
`2e67f384802ff04abd34e706fb098e4cd999e7e6`, including its
[Go USES source](https://github.com/freebsd/freebsd-ports/blob/2e67f384802ff04abd34e706fb098e4cd999e7e6/Mk/Uses/go.mk).
Its module mode supports a pre-vendored source tree and fixed staged Go targets.
The native build still needs the full actual Ports/jail/ABI/compiler binding;
source inspection cannot qualify framework execution or staging/plist correctness.

Service review inspected both existing pinned FreeBSD source revisions:
15.1 `e38a7085f3a8ecd317c947591fe42b5ca9ab317b`
([daemon](https://github.com/freebsd/freebsd-src/blob/e38a7085f3a8ecd317c947591fe42b5ca9ab317b/usr.sbin/daemon/daemon.c),
[rc.subr](https://github.com/freebsd/freebsd-src/blob/e38a7085f3a8ecd317c947591fe42b5ca9ab317b/libexec/rc/rc.subr))
and 14.5 `231eee334c098a8398bc959202415c48058f67f0`
([daemon](https://github.com/freebsd/freebsd-src/blob/231eee334c098a8398bc959202415c48058f67f0/usr.sbin/daemon/daemon.c),
[rc.subr](https://github.com/freebsd/freebsd-src/blob/231eee334c098a8398bc959202415c48058f67f0/libexec/rc/rc.subr)).
The selected supervisor flags create mode0600 parent pidfiles, select syslog and
drop identity in the management child; TERM is forwarded to that child. The
custom stop/restart methods retain uncertainty instead of using force/default
restart behavior. Actual child identity, signal/wait semantics and exit ordering
must still be qualified on both installed targets.

## Original October source review and remaining work

The following table records the original source review. See the [December results](../../testing/M5/december-package.md) for later native coverage.

| Owning story / criterion | Source result | Acceptance still required |
| --- | --- | --- |
| #159 operator design / Ready-DoD | Independently reviewed stock design, concrete setup/use/restart/preservation contracts and bounded source batch | Final source gate/review; native acceptance is not design closure evidence |
| #160 M5-BUILD-001 | Signed immutable private source and complete offline vendor closure; concrete port and license payload | Both-release clean poudriere build, exact native compiler/Ports/jail/ABI, package digest |
| #160 M5-STAGE-001 | Explicit payload/plist/sample, inert hooks, disabled rc defaults | Real staged manifest/modes, missing/extra payload and package script behavior |
| #161 M5-SETUP/LIFE/LOG/UPGRADE/ACCEPT | Implemented service composition and operator guide, portable control-flow cases | All named native install/start/authenticated-use/restart/upgrade/removal, interruption, resource and original-fixture cleanup cases |

Portable tests replace id/stat/daemon/signal commands with fixture stubs and
exercise actual shell branches. They establish fixed argv, root-helper/non-root
selection, refused unsafe ancestor/pidfile/command state, guarded package hooks,
TERM-only stop and no restart after uncertainty. Archive tests reject traversal,
links and special objects. They start no product daemon and signal no real PID.
ShellCheck is included in the normal lint target. Passing these checks does not
establish FreeBSD permissions, rc.subr/daemon compatibility or native containment.

Native #414 correction/qualification, package build and #161 installed acceptance
remain indispensable before usable-package claims. No image/VM, native install,
credential, service enablement, live host/security setting or deployment was run.
Historical failures, unknown cleanup evidence and consumed attempts are preserved.
This is the existing coherent #159/#160 batch under the dated WIP exception;
blocked GitHub updates are not reported as posted or as changed issue status.
