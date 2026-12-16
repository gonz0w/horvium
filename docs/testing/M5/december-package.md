# December read-only package on FreeBSD 15.1

2026-12-14 and 2026-12-15 · [Build and staging](https://github.com/gonz0w/horvium/issues/160#issuecomment-7714866622)
· [Removal failure](https://github.com/gonz0w/horvium/issues/161#issuecomment-7714910145)
· [Test Design](../../milestones/M5/TDD.md)

The build and staged payload passed. **Ordinary package removal failed the
refusal test.** The installation guest returned success for deletion while
a fixture PID file was still present. A separate [strict deletion
experiment](#strict-deletion-in-an-inert-guest-december-15) and a fresh
installed login and restart passed. Do not use this package on a live NAS.

## Reproduce the candidate

Use the [private application bundle](../../milestones/M5/source-profile.md#application-and-overlay-are-two-bound-inputs)
and the exact port below. Keep the archive under operator custody. Build in
a disposable snapshot and copy the archive out before auditing it.

| Input | Identity |
| --- | --- |
| Application | `31ed0102a4f75bcb2ef07cd126491bee59a6d937` |
| Port | `dcdca20b46f1c1d450261e04f55ee344cb64a886` |
| Ports tree | `2e67f384802ff04abd34e706fb098e4cd999e7e6` |
| Compiler and builder | Go 1.27.1, Poudriere 3.4.8, FreeBSD 15.1-RELEASE amd64 jail |
| Guests | FreeBSD 15.1-RELEASE-p3 amd64, QEMU on macOS, two vCPUs, 6144 MiB |
| Base image SHA-256 | `1009c8d1a644e661a8858bf8151bc141de930c5302f861d76377be0cb8e0f788` |
| Package | `sysutils/horvium` version `0.0.0.20261213`, ABI `FreeBSD:15:amd64` |
| Archive SHA-256 | `c28453d418962a1900117380842611187994f91642b232d2e068d4dd50d9ad83` |
| Executable SHA-256 | `e7e4dd59b1e08e03d3069989c3433c48325dfe55775f628399dbebe6e8214821` |

## M5-BUILD-001 and M5-STAGE-001

All 29 ports built with zero failures or skips. Horvium remained uninstalled
in the staging guest. The archive, exported copy and retained file had the
same digest. The payload contained 15 regular files owned by root and wheel.
The executable and service scripts had mode 0555 and the rest had mode 0644.
Application provenance, sample, service script and guide matched the inputs.
Both licenses were present. The manifest declared no runtime dependencies.

The first host check failed. The two script strings in `+MANIFEST` were each
one byte shorter than their source. Comparing the archived bytes showed that
only the final line feed was absent in each case. A regression reproduced the
failure. The [corrected checker](../../../tools/check-port-guards.py) at
`0f87f104dce89556862dd984f957ec006ac76c81` accepts that difference only.
It rejects missing, changed or additional scripts, including the
[revision 2 archive](revision-2.md) with no scripts.

A separate audit of the saved package passed. It compared the extracted
manifest with the guest copy and every archived file digest with the staged
observations. The port, application and package were unchanged. The original
failed receipt remains separate.

## M5-UPGRADE-001 refusal and preservation

On a fresh guest with automatic rc handling disabled, a dangling link at
the inventory socket path caused installation to fail. The link remained
unchanged. No package registration or payload files appeared. After removing
only the fixture link and its directory, inert installation passed. All 15
paths, ownership, permissions and package checksums matched. The listener
list and rc.conf stayed unchanged. No Horvium process started.

The fixture copied the sample to the active configuration at mode 0640 and
placed an unknown entry at the management PID path. The expected outcome was
a nonzero exit with the package and original state intact. Instead,
`pkg -o HANDLE_RC_SCRIPTS=false delete -y horvium` exited zero. The fixture
stopped before inspecting the remaining files or registration. It did not
capture the installed pkg version or the command's diagnostic output.

The [pkg 2.8.4 deletion path](https://github.com/freebsd/pkg/blob/2.8.4/libpkg/pkg_delete.c#L91-L109)
can continue after a shell pre-deinstall error under default settings. This
is consistent with the observation. The package hook alone cannot establish
refusal. That initial run skipped clean removal, login, restart, upgrade and rollback.
The October service evidence does not transfer to this executable.

## December 14 retirement and retained evidence

Poudriere removed its jail. The staging guest had an empty jail census and
unmounted the serial-checked 24 GiB scratch filesystem. The install guest
had no remaining jails or Horvium processes. Both acknowledged poweroff and
their original QEMU processes exited 0. Independent host checks found no
owned processes, listeners or temporary fixtures, and unchanged inputs.

| Private evidence | SHA-256 |
| --- | --- |
| Initial failed staging receipt | `88bf34cc613de1804be8f7a01339077efb9fb1eef6b82de73dd2560ac68e7c8b` |
| Separate archive audit | `a2b043782a4348fe0b1ab449625a9ab1ff539bbd3878ca9c67dac07a05fa1b67` |
| Package manifest | `394f07d42bbb728b12329cca8503e5d712b5b17de4867d8bbe9f393e84a3fa98` |
| Failed removal receipt | `2ab5070980de317f29b7d5666503a38eeb91cedd2572c89d5dcfb4cabc861395` |
| Installation log | `a50ff3ce46733b9cc5313e3aaee4108709a8bc0767e2bc5f3db066235174d7d5` |

## Strict deletion in an inert guest, December 15

A busy Mac stopped one preflight before QEMU started. The launcher retired
and the private image, key and firmware copy were gone before proceeding.
A new FreeBSD 15.1-RELEASE-p3 guest used the same archive and pkg 2.8.4.
It refused installation over the dangling socket and preserved the link.
Clean installation passed the same inert checks and all 15 file checks.

For this disposable experiment only, both deletion attempts used the following
command. Neither option changed host or guest defaults.

```sh
pkg -o HANDLE_RC_SCRIPTS=false -o DEVELOPER_MODE=true delete -y horvium
```

With the unknown management PID marker present, the hook reported refusal
and pkg exited 3. Registration, package checksums and all 15 files' owners,
groups and modes matched. The marker and active configuration kept their
contents, inode, ownership, mode and link count. Only the test harness knew
it had created the marker. Never remove an unexplained PID file to proceed.

After the harness removed its fixture, the same command succeeded. Package
registration and the 15 paths were gone. The sample-identical active
configuration remained root-owned at mode 0640 with its original digest.
This covers part of M5-UPGRADE-001. Ordinary deletion remains unsafe.

## Installed inventory and restart, December 15

After verifying retirement of the inert guest, a separate fresh snapshot
ran the [installed walkthrough](../../operations/M5-installed-inventory.md)
with the unchanged package. The packaged service script matched SHA-256
`2fc9ec6aedc360446c490e7167e5277fcd090a2f381a03c47703c43c159541af`.
The executable matched the staging digest. Both services were disabled by
default. A dedicated non-login identity, protected configuration and token
verifier were created explicitly. Only the helper ran as root. Management
ran as the dedicated user and listened on guest loopback.

In a private headless Brave session over an SSH forward, anonymous access
was denied. After form login, browser and CLI inventory matched for the
same generation, counts and section states. Host, GEOM, pools and datasets
reported success. Management stopped before the helper. On restart, the
old session was rejected and the same token established a fresh session.
The second complete observation used a new generation and again matched
the CLI. Both stops per cycle had original supervisor waits, drained
descendants and retired endpoints. Package checksums still passed. The
configuration, verifier, account and independently retrieved SFTP file
remained unchanged at the sampled boundaries.

This covers the normal paths of M5-SETUP-001 and M5-LIFE-001/002 only.
SFTP checks do not establish SMB or NFS continuity. No post-service deletion,
signed upgrade or rollback pair, fault matrix, logging stress, hardware
qualification or release acceptance was attempted.

## December 15 retirement and retained evidence

Both guests had empty jail and Horvium process checks, acknowledged poweroff
and exited QEMU with status 0. Both launcher groups retired without escalation.
Independent checks found no owned processes, listeners, guest images, firmware
copies or keys. The service run also retired its browser profile and SSH forward.
The package and base inputs were unchanged. The test checkout was
`5d6fcd045aa6fca9fba97ecfe3ff6a7868cbe101`.

| Private evidence | SHA-256 |
| --- | --- |
| Preflight stopped before launch | `a030fbb840ca845258b2a1f8946b3d123d08d2bf016ae5e80c39ac3050402be5` |
| Strict removal receipt | `5dc745aeaba28d235ab00f58d40324e6b4bfd32e635ebde8b510e9d3ce7a0ba9` |
| Strict removal log | `2bd1e0840902e7777b65dec05bdeb36ce15b08a85eebd0941f93e0754eae2481` |
| Removal guest teardown | `d9523f8bf4188312dd3f1f06360058738ae4de228f67a2698bec0ffd95718483` |
| Installed service receipt | `f9645c3f3194588b943cbf4ac5625f38041f59642a72c4e7531f720241c98c99` |
| Installed service log | `9e6abbef7567acf4fc9f61e9a533d0321eb1a8b69d02183477ef8457ada040a1` |
| Service guest teardown | `81ff4030bd0e70c2ed42522779b2de3a3738ed503f219db458e7f95ce6e33a2e` |
