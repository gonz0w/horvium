# Installed inventory and restart on FreeBSD 15.1

2026-12-13 · [Issue #458](https://github.com/gonz0w/horvium/issues/458) ·
[Original operator procedure](https://github.com/gonz0w/horvium/blob/98909a42963dc7c1be7f3a7a1e61c62ed9ffefb5/docs/operations/M5-installed-inventory.md) ·
[M5 Test Design](../../milestones/M5/TDD.md)

## Tested inputs

Both disposable guests used the same [private archive](../../milestones/M5/source-profile.md#freebsd-151-package-staging).
The port revision in this change identifies the next build. No revision 2 package
was built in this exercise.

| Input | Identity |
| --- | --- |
| Lab tooling base | `942ca18bdf177684f91f5187f129628098e1e79b` |
| Application source | `d392a97a79da9c5374a1a7f1c5e8cee2f479f380` |
| Revision 1 overlay | `4ca53dfe1e9b524902d5c2f5b3dad4b884c757aa` |
| Package | `horvium-0.0.0.20261023_1`, FreeBSD:15:amd64 |
| Archive SHA-256 | `cd1487d76ac455dc86a5dd9059c931ae0047b05fc25cc039caabe0582afa0f3e` |
| Installed executable SHA-256 | `bfbe3fe636c8c60d87eb1e386a4a55a970d6b222ab857a8787d9039ec029c0eb` |
| Guest | FreeBSD 15.1-RELEASE-p3 installed kernel, running kernel and userland, amd64 |
| Base disk SHA-256 | `1009c8d1a644e661a8858bf8151bc141de930c5302f861d76377be0cb8e0f788` |
| Host | macOS, QEMU x86-64 TCG, two vCPUs, 6144 MiB, snapshot mode |
| Guest daemon SHA-256 | `f197a294c50f5e839264dea6904c2bdfdaa21483d0296d3afea49c114ba9d00b` |
| Guest /etc/rc.subr SHA-256 | `f934e89957223f4816821a3ccf2e8f476d28d906358cdf06cfd6db65ab44cbb1` |

## First guest — failed before management startup

The unmodified package passed checksum validation, disabled-service checks,
identity setup and verifier checks. The helper supervisor file was a single-link
file owned by root with mode `0600` and the service group inherited from
`/var/run/horvium`. Both the original script and the fixture expected group 0.
The fixture also supplied multiple column headings as one FreeBSD `ps` argument.
It stopped before invoking service status or stop. The original wait timed out
and the guest census still found Horvium. Graceful guest teardown **failed**.

The controller stopped the disposable VM. A separate Mac check found no owned
processes, listeners or remaining disposable files. Original inputs were
unchanged. Failed receipt SHA-256
`cf1f12b0281a496c582a28d44008bd9286bba07777f9f212b478f2f940a11ed5`.

The portable shell tests reproduced the group mismatch. The fix checks the
protected directory's nonzero group without depending on the service account
or active config at stop time. The file must still be root-owned, single-link
and mode `0600`. The script also checks the supervisor command before signalling.
The [administrator control limits](../../milestones/M5/EDD.md) still apply.

## Second guest — passed with corrected service control

After `pkg check -s` passed, the fixture replaced only the installed
`/usr/local/libexec/horvium/rc.subr` with the port template expanded for
`/usr/local`. The file matched the candidate byte for byte, with owner
`root:wheel`, mode `0555`, SHA-256
`2fc9ec6aedc360446c490e7167e5277fcd090a2f381a03c47703c43c159541af`.
This result applies to that combination only.

| Scenario | Observations |
| --- | --- |
| M5-SETUP-001, normal path | Boot enablement stayed off. A dedicated non-login account and group owned the 0700 state directory. Root owned the 0640 configuration and 0750 runtime directory with that group. The only credential state was the single-link 0600 verifier. Its 32 bytes matched the digest of the one-time input. |
| M5-LIFE-001, both starts | The helper ran with real and effective UID 0. Management ran with both UIDs equal to the non-login account. The root-owned 0660 Unix socket had the service group. Management listened only on 127.0.0.1:8088. Both service status checks passed. |
| M5-LIFE-001, both logins | A private headless Brave profile on the Mac used an SSH loopback forward. Anonymous navigation led to sign-in and the overview API returned 401. Submitting the form gave authenticated access and HTTP 200. The installed CLI queried the displayed generation using protected stdin. The generation, counts and section statuses matched for pools, datasets and GEOM providers. Both snapshots were complete. |
| M5-LIFE-002, restart | After both processes stopped and started again, the browser still held the original HttpOnly session cookie. The overview API returned 401 and a protected page required login. The retained token established a different session and a fresh observation namespace. |
| M5-LIFE-002, both stops | Management stopped before the helper. Both stop commands returned success, their PID files disappeared and the respective listener and socket retired. Configuration and verifier bytes and metadata, identity and a separate test file stayed unchanged. Independent SFTP reads succeeded before setup, during service use, between stops and after each full stop. |

The disposable observer acquired FreeBSD reaper ownership before launching each
stock service command. Separate `ps -o` columns bound each root supervisor to
that observer and its Horvium child to the supervisor. All four original supervisor
waits completed without signals and each reaper reached no remaining children.
The detached [FreeBSD daemon](https://github.com/freebsd/freebsd-src/blob/e38a7085f3a8ecd317c947591fe42b5ca9ab317b/usr.sbin/daemon/daemon.c#L829-L857)
exited with status 1 as its termination routine specifies even on clean exit.
The fixture checked stop results, waits and endpoint removal independently.

The final census found no Horvium processes or jails. The guest requested
poweroff and QEMU exited 0. The supervisor retired its group without escalation.
A separate host check found no owned processes, SSH or management listeners,
browser profile, disposable disk, firmware copy or fixture key. The base disk,
QEMU, firmware and original package hashes were unchanged.

| Retained private evidence | SHA-256 |
| --- | --- |
| Second guest receipt | `e50e91720ac2893e3a6f5f69769f69636f6395de33668434ce17e4c8f7d062b0` |
| Ordered checks | `0c67d111374f71edd6d1ae341b4c8018128e032850122497777424a78c9e8c1c` |
| Guest shutdown | `53747d12d74b97f98a76367e5e877d3aa8ece523972ae6e9bc864f5132a726dd` |

## Limits

Revision 1 alone failed. See the separate [revision 2 record](revision-2.md)
for the subsequent build, staging and installed checks. The
[lifecycle gate](https://github.com/gonz0w/horvium/issues/161) retains native
failure cases, interruption, upgrade, supported rollback and removal. SFTP reads
cover the independent fixture file only. This run did not exercise SMB/NFS,
Safari, accessibility, other FreeBSD releases, physical hardware or production data.
