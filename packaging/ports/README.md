# Private FreeBSD Ports source overlay

The concrete overlay is [horvium](horvium/Makefile), following the reviewed
[#159](https://github.com/gonz0w/horvium/issues/159) stock Ports/pkg/rc.d design.
[Source status and input bindings](../../docs/milestones/M5/source-profile.md)
distinguish implementation from native package/lifecycle acceptance. This is a
private experimental lab profile, not an official port or production release.
No package build/install, account, credential or service change is authorized by
these instructions. #160/#161 retain their real native acceptance requirements.

## Offline source and layout

Use the signed application source and explicit lab version in `horvium/source.mk`.
The source bundle is private and operator supplied; no public GitHub/proxy fetch
or upstream Ports submission is implied. The actual current archive is checked
by `horvium/distinfo`. Keep it outside Git, under operator custody.

`tools/prepare-port-source.py` prepares a fresh private output directory from a
full signed Git commit and an existing checksum-pinned Go SDK/module cache. Its
required flags are `--ref`, `--version`, `--go`, `--go-sha256`, `--module-cache`,
`--allowed-signers` and `--out`; run `--help` for the argument descriptions.
It verifies the source signature, runs offline `go mod verify`/`go mod vendor`,
preserves module inputs, normalizes the archive and writes `bundle.json`,
`source.mk` and `distinfo`. Failures retain their private preparation directory.
It builds or executes no Horvium binary, and installs no package or SDK.

For a future explicitly approved native build, place that archive at
`DISTDIR/horvium/<DISTNAME>.tar.gz` and copy this overlay into the bound private
Ports tree. Fetching is disabled: a missing archive fails. `GO_MODULE` is unset
deliberately so the framework consumes the bundle's vendor tree without its
private module-proxy/tidy path. `USES=go:1.27,modules` selects the compatible
framework family; acceptance additionally checks the exact Go1.27.1 compiler,
Ports/jail/OS identities and resulting package/staged manifest on both targets.
This profile fixes `PREFIX=/usr/local` and FreeBSD/amd6415.1/14.5; actual native
compatibility is unqualified until those checks run.

## Verify the package guards

Run the following from the repository root on the approved build host after
verifying the private archive digest. Set `package` to its absolute path.
Extract only the full manifest into the checker. Stop on any error.

```sh
tar -xOf "$package" +MANIFEST | python3 tools/check-port-guards.py
```

The checker requires both pre-scripts and rejects extra scripts. The only
allowed difference is the final newline that pkg 2.8.4 omits.
The October revision 2 archive lacks both scripts. Keep that archive for
evidence only. A matching manifest does not establish that pkg enforces a
refusal. Use disposable guests to check actual behavior and compare the
payload and operator state before and after a refused operation.

## Audit the staged package

Use Python 3.14 with `compression.zstd` on a permitted development host.
From the repository root, set `package` to the private package archive,
`sha256` to its independently recorded SHA-256, `manifest` to the guest's
full `+MANIFEST` bytes and `staged` to the guest's
`staged-modes-and-hashes.txt`. Supply all four options together.

```sh
.tools/venv/bin/python3 tools/check-port-guards.py \
  --package "$package" --sha256 "$sha256" --release 15.1 \
  --staged "$staged" < "$manifest"
```

Use `--release 14.5` for a 14.5 package. The release selects the expected
ABI major. The staged file contains pairs of lines sorted by pathname. For
example, `0:0:555 ./usr/local/sbin/horvium` is followed by
`SHA256 (./usr/local/sbin/horvium) = <64 lowercase hex digits>`.
Data files use mode `644`. Each line ends with a newline.

The audit checks the current port's pinned version and source revision, both
archive manifests, package guards and absence of runtime dependencies. It
compares all 15 regular files, their names, root/wheel ownership and modes,
and their SHA-256 values with the guest's staged observations. It reads the
archive without extracting files to disk or executing package content. A
successful audit depends on the separately trusted digest and guest records.
The checker limits input to 32 MiB compressed, 64 MiB decompressed and
1 MiB each for the guest manifest and staging record. Stop on any mismatch
and retain the inputs for review. Native package checksums, build provenance
and lifecycle acceptance still require the original FreeBSD checks.

## Explicit operator lifecycle

Payload includes the binary, both disabled rc.d front ends, shared service logic,
an intentionally invalid-until-configured sample, licenses and an operator guide.
The active config is deliberately not an `@sample` plist entry: removal must
preserve it even if its bytes equal the sample. The hooks report existing
PID files and sockets without signalling, unlinking, provisioning or restarting.
**Do not rely on ordinary pkg deletion to stop on a hook error.** The
[December test](../../docs/testing/M5/december-package.md) observed a successful
exit with an unknown management PID file present. Only the
[strict deletion experiment](../../docs/testing/M5/december-package.md#strict-deletion-in-an-inert-guest-december-15)
with pkg 2.8.4 refused that condition. It used command-local settings on
an inert installation. Never clear unknown PID files to force deletion.
Discard the guest after service tests. Removal after use remains unverified.

The [installed operator guide](horvium/files/package-lifecycle.md) describes the
existing explicit identity/config/token setup and ordered helper/management
launch, authenticated use, stop/restart and preservation. A launch acknowledgement
is not readiness. Ordinary trusted-administrator PID control has a disclosed
check/signal race; qualification separately requires original fixture waits and
retirement. The December application includes the #415 correction.

Appliance images later consume the tested package, with separate boot/install,
hardening, monitoring and OS-update evidence. The read-only package does not
activate storage commands or replace the M1-M6 NAS release gates.
