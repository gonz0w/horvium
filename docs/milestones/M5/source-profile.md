# Private read-only package source profile

FreeBSD 15.1/amd64 revision 2 passed staging, inert install/removal and normal installed restart.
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
found a PID file group mismatch in revision 1. The port now selects revision 2
and validates the group inherited from the protected runtime directory.
The initial trial used the original binary with a replacement service script.

[Revision 2](../../testing/M5/revision-2.md) built all 29 ports and passed the
15-file audit, inert install/removal and normal installed restart on 15.1/amd64.
The [lab procedure](../../operations/M5-installed-inventory.md) uses the intact
archive `b18dd8d9e9cfb1bf5bb7b085f84ab2795aced82a9e23eff30fced1e3ccf0a6d8`.
The application pin is unchanged. Recovery, upgrade and rollback remain open.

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
restart after uncertain stop. Package guards refuse active/unknown profile state
without signals or cleanup. Active config, credential state, identities and data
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

The signed application source is
`d392a97a79da9c5374a1a7f1c5e8cee2f479f380`, tree
`6952bc5cd1fa79cdb7a04e4a41398566e9fbb1ab`. Its product Go code is unchanged
from assessment baseline `a3a3bb405045e3470d27aad786fb1e3767df1e87`.
The overlay is the separately reviewed source candidate containing this document;
future package receipts must bind both. No release tag is invented.

The private lab version is `0.0.0.20261023`. Prepared distfile:
`horvium-0.0.0.20261023-d392a97a79da9c5374a1a7f1c5e8cee2f479f380.tar.gz`,
4,284,683 bytes, SHA256
`a6106e05e5e0c450579fbd74b2e8a89fd042ee33bb9c2eb80d7268176b4518d6`.
`source.mk` and `distinfo` contain these actual bindings. Preparation verified the
source SSH signature, unchanged go.mod/go.sum, the cached module contents and
325 vendored files. `PORT-SOURCE.json` in the bundle records the signed tree,
original Git-archive hash, SDK binary/version and vendor manifest hash. The Go
SDK was the already cached Go1.27.1; no new SDK/module was downloaded. Module
downloads were disabled with GOPROXY=off, cleared GONOPROXY/GOPRIVATE and
GOVCS=*:off under a fixed environment allowlist; ambient GOFLAGS/modfile/overlay,
SDK, proxy and VCS settings are not inherited. This is not an OS-level network
isolation claim. The regenerated provenance also binds the preparation script.
The earlier archive is retained after independent review found ambient environment
control insufficient; its replacement changes provenance, not product/vendor bytes.
No native package or installed runtime was produced.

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
