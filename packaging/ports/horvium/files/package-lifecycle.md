# Private read-only lab package

Full native build and lifecycle qualification remains open. Use this profile
only in a disposable lab guest.
The package contains no account provisioning, token, active config, writer
activation, service enablement or automatic crash restart. File daemons remain
independent.

An authorized OS administrator supplies a dedicated non-login service user/group,
protected config and runtime directory under the existing M1 contract. Copy the
sample to the root-owned active config explicitly and replace its deliberately
invalid zero UID/GID values with that identity. Use root ownership and the service group
for the config (0640) and runtime directory (0750). Protect all ancestors. Do not create or
prepopulate the state leaf: existing root-only token setup owns its creation and
digest publication. The state/verifier remains service-owned (0700/0600) on boot storage.

Set the same `horvium_user` in trusted rc.conf for the existing identity; no default
account/UID is invented. Both `horvium_enable` and `horvium_helper_enable` default
to NO. After explicit protected setup, the existing token-setup command is
interactive and displays the token once; never run it through daemon/syslog or
put a token in arguments/environment. No HTTP bootstrap is added.

After explicit setup, run `/usr/local/sbin/horvium token-setup -config
/usr/local/etc/horvium.json` interactively as root. The installed front ends use
stock `service horvium_helper onestart`. Confirm the expected protected helper
socket exists before `service horvium onestart`; rcorder orders invocations, not
application readiness. Launch success is not authenticated readiness. Log in at
`http://127.0.0.1:8088/login`, then compare inventory with
`/usr/local/sbin/horvium inventory -endpoint http://127.0.0.1:8088 -resource overview`
using an operator-owned mode-0600 token file as redirected stdin. Use the returned
generation for later resource queries. There is no health/readiness bypass route.
Management runs under the selected non-root account; the root helper remains
inventory-only. Shutdown order is management then helper; rcorder reverses the
startup dependency at system shutdown. One service does not kill the other or
independent file daemons. Restart invalidates volatile sessions/cache, preserving
active config/verifier. A helper outage retains existing unavailable/stale states.
Stop with `service horvium onestop` then `service horvium_helper onestop`;
an explicit management-only `onerestart` leaves the helper running. If an ordinary
stop is uncertain, inspect retained state; do not force restart or remove files.
The runtime directory is an explicit prerequisite after a boot that clears it;
this lab profile does not provision boot directories or qualify unattended boot.

This is ordinary trusted OS-administrator PID service control, not an immutable
process capability or root-compromise defense. Each supervisor PID file must have one
link, owner root, mode `0600` and the same nonzero group as the protected
runtime directory. FreeBSD creates these files with the directory's group.
If status or stop refuses a file, inspect its metadata and the original service
state. Do not change ownership or remove a file to bypass the refusal.
Start refuses existing entries. Stop checks the file and expected daemon,
sends TERM once, and polls for exit and PID file removal. The default
`horvium_stop_wait=60` allows 60 one-second polls. The range is 1 to 300.
Stalled OS commands can extend that time. There is no forced KILL, stale-PID adoption, retry loop,
automatic unlink, or restart after an uncertain stop. A PID check/signal race
remains disclosed. Independent original fixture custody is a separate native gate.

Before upgrade/removal, explicitly stop both services and inspect unexpected
PID file or socket state. Check the package manifest for both pre-install and
pre-deinstall scripts. The earlier 0.0.0.20261023_2 archive omitted both.
Do not use that archive for upgrades or rely on it to prevent removal.
The scripts return an error on existing entries without signalling processes
or deleting files. Verify quiescence independently, including any manually
started instances. If ownership or shutdown is uncertain, stop here.
Use the default pkg setting with automatic rc handling disabled; externally enabled
HANDLE_RC_SCRIPTS is not this profile's promise. No install hook restarts services.
Active config, verifier/state, identities, retained logs and all operator datasets
are absent from the plist and are preserved even if config equals the sample.
Only compatible explicitly reviewed package/config pairs may be rolled back;
never restore an old verifier automatically, because it can restore the old token.
