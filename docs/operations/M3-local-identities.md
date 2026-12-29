# Inspect local users and groups

Use an authenticated Horvium session to inspect local identity observations before
reviewing a share. The Users and Groups pages show the current inventory generation.
Open a user to inspect the UID, primary GID and group, no-login status, supplementary
groups, candidate groups, blockers and pending checks. Open a group to inspect its
GID, primary and supplementary members, and blockers. Sort by name or numeric ID,
filter results and use pagination to find an entry.

A candidate group has the selected user as its sole local member. A candidate is
an observation for review, not approval to share. The public local files do not
establish NSS authority, enabled or non-administrator status, Samba or SID mapping,
ACLs or an export.

The existing authenticated CLI can read the same generation. For a protected token
file, use the endpoint appropriate to your setup.

```sh
horvium inventory -endpoint http://127.0.0.1:8088 -resource users < /protected/operator/token
horvium inventory -endpoint http://127.0.0.1:8088 -resource groups < /protected/operator/token
```

Use `-generation` to select the same observation, and the existing `-sort`,
`-filter`, `-offset` and `-limit` options to navigate it. See the
[development inventory guide](M1-development.md) for token and refresh handling.
Sort users by `name` or `uid` and groups by `name` or `gid`. The name filter is
case-sensitive. Follow the link between Users and Groups to keep the same observation.

When data is stale, candidates are withheld. Refresh and reload the inventory
before relying on it. An unavailable observation is reported separately from an
empty result. If the directory remains unavailable, check that both public files
are stable, root-owned, world-readable regular files without additional hard links
or group or other write access. Each must fit within 1 MiB and 4,096 records.
Malformed or unsupported records, duplicate names and excessive membership
expansion can also prevent collection. This read-only workflow does not change accounts or shares. Native
and browser qualification remain pending.
