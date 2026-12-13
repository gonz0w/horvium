# Sign in to the private package and check inventory after restart

Use a fresh disposable FreeBSD 15.1/amd64 guest. The goal is to read the same
observation in the browser and CLI, restart both processes, then sign in again
with the original token. This procedure creates a guest account and changes guest
configuration. Never run it on a live NAS.

## Prepare the guest

Use a snapshot with stock pkg, SSH, no Horvium state, and a free loopback port
8088. Keep an independent file available over SFTP so you can check it before,
during and after the restart. Use a private root session without tracing or
terminal recording. Stop on any unexpected output, link, existing account, file
or directory. Discard the snapshot on failure.

The [revision 1 archive](../milestones/M5/source-profile.md#freebsd-151-package-staging)
has a known service-control defect. Its script expects group 0 on the supervisor
PID files. FreeBSD gave them the runtime directory's service group. The following
lab procedure pairs the existing binary with the corrected rc script from this
change. It cannot establish that a new package builds or installs correctly.

Copy the private archive as `horvium.pkg` and the reviewed
[rc template](../../packaging/ports/horvium/files/horvium_rc.subr.in) into a
new root-only directory in the guest. Start `/bin/sh` there as root. Check the
guest and the original package before substituting the one script.

```sh
set -eu
umask 077
freebsd-version -kru
test "$(uname -m)" = amd64
test "$(sha256 -q horvium.pkg)" = cd1487d76ac455dc86a5dd9059c931ae0047b05fc25cc039caabe0582afa0f3e
pkg -o HANDLE_RC_SCRIPTS=false add ./horvium.pkg
pkg check -s horvium
sed 's|%%PREFIX%%|/usr/local|g' horvium_rc.subr.in > candidate
test "$(sha256 -q candidate)" = 2fc9ec6aedc360446c490e7167e5277fcd090a2f381a03c47703c43c159541af
install -o root -g wheel -m 0555 candidate /usr/local/libexec/horvium/rc.subr
cmp candidate /usr/local/libexec/horvium/rc.subr
```

The installed script now differs from the package manifest. Keep the archive
unchanged. Do not distribute this installation or use this procedure for upgrades.

## Set up a non-login identity

Leave both services disabled at boot. Use the actual IDs chosen by FreeBSD.
The zero values in the sample are intentionally invalid.

```sh
pw groupadd hvtest
pw useradd hvtest -g hvtest -s /usr/sbin/nologin -d /nonexistent -w no
u=$(id -u hvtest)
g=$(id -g hvtest)
test "$u" -gt 0
test "$g" -gt 0
cfg=/usr/local/etc/horvium.json
sed -e "s/\"management_uid\": 0/\"management_uid\": $u/" \
    -e "s/\"socket_gid\": 0/\"socket_gid\": $g/" "$cfg.sample" > prepared.json
install -o root -g hvtest -m 0640 prepared.json "$cfg"
install -d -o root -g hvtest -m 0750 /var/run/horvium
sysrc horvium_user=hvtest
```

Leave `/var/db/horvium` absent. Token setup creates it. In the same private
directory, save the one-time output in a new root-only file for protected input.
Avoid shell history, environment variables, command arguments and logs.

```sh
test ! -e token
test ! -L token
/usr/local/sbin/horvium token-setup -config "$cfg" >token
test "$(stat -f '%u:%Lp' token)" = 0:600
test "$(stat -f '%u:%g:%Lp' /var/db/horvium)" = "$u:$g:700"
test "$(stat -f '%u:%g:%Lp:%z' /var/db/horvium/token.sha256)" = "$u:$g:600:32"
sha256 -q "$cfg" /var/db/horvium/token.sha256 > before
```

## Start and compare

Start the helper first. Wait for the socket before starting management. Run
each check only after the preceding launch has settled. If the socket or
listener fails to appear, stop and inspect the guest. Never start a duplicate.

```sh
service horvium_helper onestart
for i in $(jot 30); do
    test -S /var/run/horvium/inventory.sock && break
    sleep 1
done
test -S /var/run/horvium/inventory.sock
test "$(stat -f '%u:%g:%Lp' /var/run/horvium/inventory.sock)" = "0:$g:660"
service horvium_helper onestatus
service horvium onestart
for i in $(jot 30); do
    sockstat -46 -l -p 8088 | grep -q '127[.]0[.]0[.]1:8088' && break
    sleep 1
done
sockstat -46 -l -p 8088 | grep -q '127[.]0[.]0[.]1:8088'
service horvium onestatus
sockstat -46 -l -p 8088
```

Expect Horvium to listen only on `127.0.0.1:8088`. Both supervisor PID files
must be regular, single-link files owned by root with group `hvtest` and mode
`0600`. Inspect the supervisor and its direct child for each role. Use the
supervisor IDs only to observe the processes. The helper child must run with
real and effective UID 0 and the management child with both UIDs equal to `$u`.

```sh
stat -f '%u:%g:%Lp:%l' /var/run/horvium/helper.pid /var/run/horvium/management.pid
ps -ax -o pid= -o ppid= -o ruid= -o uid= -o ucomm=
```

Use the existing SSH connection settings on the Mac to forward local
`127.0.0.1:8088` to guest `127.0.0.1:8088`. Use a new private browser profile
and open <http://127.0.0.1:8088/>. Expect the sign-in form. Submit the token
through the password field using protected input. Keep the session open.

Wait for **Overview** to display an **Observation**. Reload if collection is
still starting. Copy the displayed observation ID into `generation` in the
guest shell. Compare the generation and the counts for Pools, Datasets and
GEOM providers. A section marked unavailable must stay distinct from zero.

```sh
read -r generation
/usr/local/sbin/horvium inventory -endpoint http://127.0.0.1:8088 \
    -resource overview -generation "$generation" <token
```

Keep the CLI response private. If the generation expired, reload and compare a
fresh pair. A launch message or a supervisor status alone cannot prove readiness.

## Stop, restart and retire

Stop management first. If a stop fails, preserve the diagnostic and retire the
disposable VM. Never force a restart, remove a PID file or signal a saved PID.

```sh
service horvium onestop
service horvium_helper onestop
for file in management.pid helper.pid inventory.sock; do
    test ! -e "/var/run/horvium/$file"
    test ! -L "/var/run/horvium/$file"
done
sha256 -q "$cfg" /var/db/horvium/token.sha256 | cmp before -
```

Check that the management listener is gone and the SFTP file is unchanged.
Repeat the start sequence. In the same browser tab, reload the protected page
without signing out first. Expect a sign-in prompt. Sign in with the retained
token and compare the new observation with the CLI again. Do not run token
setup a second time.

Repeat the ordered stop and state checks. Dispose of the temporary token and
private browser profile, close the SSH forward, shut down the guest and verify
the original QEMU process exited. Confirm the listeners and temporary guest
files are gone. Keep only sanitized evidence and the original package.
See the [qualification record](../testing/M5/installed-inventory.md) for the
exact coverage and remaining limits.
