# FreeBSD 15.1 private package revision 2

2026-12-13 · [Build and staging](https://github.com/gonz0w/horvium/issues/160#issuecomment-7681565339)
· [Installed lifecycle](https://github.com/gonz0w/horvium/issues/161)
· [Test Design](../../milestones/M5/TDD.md)

## Candidate

The [merged port](https://github.com/gonz0w/horvium/pull/461) fixes supervisor
PID file group validation. The [revision 1 observations](installed-inventory.md)
include the original failure and a successful trial with a replacement script.
Revision 2 ships the correction in the package.

| Input | Identity |
| --- | --- |
| Private package | `sysutils/horvium` version `0.0.0.20261023_2`, ABI `FreeBSD:15:amd64` |
| Archive SHA-256 | `b18dd8d9e9cfb1bf5bb7b085f84ab2795aced82a9e23eff30fced1e3ccf0a6d8` |
| Build overlay and staging tools | `98909a42963dc7c1be7f3a7a1e61c62ed9ffefb5` |
| [Application](../../milestones/M5/source-profile.md#application-and-overlay-are-two-bound-inputs) | `d392a97a79da9c5374a1a7f1c5e8cee2f479f380` |
| Distfile SHA-256 | `a6106e05e5e0c450579fbd74b2e8a89fd042ee33bb9c2eb80d7268176b4518d6` |
| Ports | `2e67f384802ff04abd34e706fb098e4cd999e7e6`, Go 1.27.1 |
| Builder | Poudriere 3.4.8, 15.1-RELEASE amd64 jail in a 15.1-RELEASE-p3 guest |
| Host | macOS, QEMU x86-64 TCG, 2 vCPUs, 6144 MiB, snapshot mode |
| Guest base SHA-256 | `1009c8d1a644e661a8858bf8151bc141de930c5302f861d76377be0cb8e0f788` |
| Executable SHA-256 | `bfbe3fe636c8c60d87eb1e386a4a55a970d6b222ab857a8787d9039ec029c0eb` |
| Packaged rc.subr SHA-256 | `2fc9ec6aedc360446c490e7167e5277fcd090a2f381a03c47703c43c159541af` |

## Build and stage

M5-BUILD-001 and M5-STAGE-001 ran on a fresh guest with a separate 24 GiB
scratch disk identified by serial, capacity and absence of partitions or a
recognized filesystem. All 29 ports built with zero failures, skips, ignored
ports or prebuilt packages. The collector copied the private archive to the
Mac before auditing it. The guest, collector and post-shutdown digest matched.

The manifest and extracted tree agreed on all 15 expected regular files.
Both rc.d scripts, the control script and the executable were owned by
`root:wheel` with mode `0555`. The sample, documentation and license files
had the same owner and mode `0644`. The package declared BSD0CLAUSE and
BSD3CLAUSE and no runtime dependencies. The control script matched the merged
template expanded for `/usr/local`. The sample and operator guide matched their
source files. The executable was identical to revision 1.

Horvium stayed uninstalled. Poudriere removed the jail and the census found
no active or dying jails. The scratch filesystem unmounted before shutdown.

## Inert install and removal

The first install preflight stopped before guest creation when the checkout
advanced to `dfaa5318defc913258af4cfa5b50a1f648f3f592`. The only changes were
[workflow guidance and its verifier](https://github.com/gonz0w/horvium/pull/463).
A comparison confirmed the port, product and guest tooling were unchanged.
The install checks used that checkout and the original revision 2 digest.

In a fresh 15.1-RELEASE-p3 guest, pkg installed all 15 files with the expected
metadata and verified their checksums. With rc handling disabled, no Horvium
process, active configuration or runtime directory appeared. The listener list
and rc.conf remained unchanged. Removal deleted all 15 paths and preserved the
sample-identical active configuration as `root:wheel 0640`. This M5-UPGRADE-001
case covers removal before service setup only.

## Installed inventory and restart

A third disposable 15.1-RELEASE-p3 guest followed the
[operator procedure](../../operations/M5-installed-inventory.md) with the
unchanged archive. No package file was replaced. The checks used the same
[service observer and browser method](installed-inventory.md)
as the previous trial. The guest's daemon and base rc.subr hashes matched
that trial.

| Test | Observations |
| --- | --- |
| M5-SETUP-001 | Boot enablement stayed off. The non-login account and group owned the 0700 state directory. The 0600 verifier matched the one-time input digest. The configuration and runtime directory were root-owned with the service group and modes 0640 and 0750 respectively. |
| M5-LIFE-001 | Both times, the helper's real and effective UIDs were 0. Management ran under the non-login UID and listened only on 127.0.0.1:8088. The root-owned private socket had the service group and mode 0660. Anonymous access required login and the overview API returned 401. |
| M5-LIFE-001 | A private headless Brave profile on the Mac used a loopback SSH forward. After each login, the API returned 200. Browser and CLI agreed on the generation, counts and statuses for pools, datasets and GEOM providers. Both observations were complete. |
| M5-LIFE-002 | Management stopped before the helper. Both PID files, the listener and socket retired. The observer waited for all four original supervisors across two cycles and found no remaining children. After restart the original HttpOnly cookie was still present and the API rejected it with 401. Signing in with the same token established a different session and observation namespace. |
| M5-LIFE-002 | Identity, configuration and verifier contents and metadata stayed unchanged. Independent SFTP reads of a fixture file succeeded before setup, during use, between service stops and after shutdown of both services. Package checksums passed at install and after the final stop. |

## Teardown and evidence

Each guest acknowledged poweroff and its original QEMU process exited 0.
Both install guests had empty jail and Horvium process censuses. All three Mac
supervisors retired their process groups without escalation. Separate Mac
checks found no owned processes, listeners or temporary guest fixtures.
The browser profile, SSH forward and keys were gone. Original base disk,
firmware, QEMU and retained archive hashes matched.

| Private receipt | SHA-256 |
| --- | --- |
| Stage | `216f1aae4bed0f1616454a04e8d66fcbe6bc68227f96a7c6ff4ef4d444b837ab` |
| Payload audit | `ec9b4428189116ba77d4049a10eceb714ed2d7a037368d61074070fd7f47d12e` |
| Inert installation and removal | `51f948361f54eb149d80d1d4c06cb524071a846011b7a5763416171f42b32377` |
| Installed service run | `56370899821b9810889d9e128ba2ac02273d9d61501e303224bc27a5fc9847d9` |
| Ordered service checks | `9e6abbef7567acf4fc9f61e9a533d0321eb1a8b69d02183477ef8457ada040a1` |

## Limits

Later inspection of the retained `+MANIFEST` found no package scripts.
The inert removal used a stopped profile. It did not test refusal with
an existing PID file or socket. Do not rely on revision 2 for this guard.

The private application predates the [cleanup fix](https://github.com/gonz0w/horvium/pull/415)
and [dependency update](https://github.com/gonz0w/horvium/pull/459).
These results cover normal read-only operation on 15.1/amd64 only.
Other declared package targets, failure and recovery cases, logging, upgrades,
rollback and removal after use remain open. No SMB/NFS, Safari, physical NAS,
image or release qualification follows from this run.
