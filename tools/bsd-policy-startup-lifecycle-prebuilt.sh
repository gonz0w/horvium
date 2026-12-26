#!/bin/sh
# SPDX-License-Identifier: BSD-3-Clause
set -eu
if [ "${HORVIUM_ZFS_VERSION_ARM+x}" = x ] || [ "${HORVIUM_ZFS_VERSION_IDENTITY+x}" = x ]; then
    echo 'Inherited version selection refused' >&2
    exit 1
fi
if [ "${HORVIUM_POLICY_ROOT_LIFECYCLE_VM:-}" != 1 ] || [ "${HORVIUM_NATIVE_VM:-}" != 1 ] || [ "${HORVIUM_POLICY_FACTS_VM:-}" != 1 ] || [ "${HORVIUM_POLICY_ROOT_REVIEW_VM:-}" != 1 ] || [ "${HORVIUM_CLOSED_STARTUP_OWNER_VM:-}" != 1 ] || [ "$(uname -s)" != FreeBSD ] || [ "$(id -u)" != 0 ]; then
    echo 'Requires disposable QEMU root-review opt-ins, FreeBSD and root' >&2
    exit 1
fi
case "$#:${1-}" in
    0:) lifecycle='^TestNativeMultiplePolicyLifecycle(UFS|ZFS)$'
        marker=POLICY_ROOT_LIFECYCLE_PREBUILT_SHA256 ;;
    1:zfs-only) lifecycle='^TestNativeMultiplePolicyLifecycleZFS$'
        marker=POLICY_ZFS_DIAGNOSTIC_PREBUILT_SHA256 ;;
    1:zfs-version-reference|1:zfs-version-candidate)
        lifecycle='^TestNativeMultiplePolicyLifecycleZFS$'
        marker=POLICY_ZFS_DIAGNOSTIC_PREBUILT_SHA256 ;;
    *) exit 1 ;;
esac
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"
expected=${HORVIUM_TEST_BINARY_SHA256:-}
case "$expected" in ''|*[!a-f0-9]*) echo 'Invalid executable checksum' >&2; exit 1;; esac
[ "${#expected}" = 64 ] || exit 1
binary=.tools/policy-startup-lifecycle-native.test
[ -f "$binary" ] && [ ! -L "$binary" ] && [ -x "$binary" ] || exit 1
[ "$(/sbin/sha256 -q "$binary")" = "$expected" ] || exit 1
printf '%s %s\n' "$marker" "$expected"
versions=$(freebsd-version -kru)
printf '%s\n' "$versions"
if [ "$#" -eq 1 ]; then
    printf '%s\n' "$versions" | awk '/^15[.]1-RELEASE(-p[0-9]+)?$/ { n++ } END { exit !(NR == 3 && n == 3) }'
fi
zfs version
/sbin/sha256 /sbin/mount /sbin/umount /sbin/newfs /sbin/zfs /sbin/zpool /sbin/sysctl /usr/sbin/swapinfo /usr/sbin/diskinfo /bin/freebsd-version /usr/bin/cpuset
[ "$(/sbin/sysctl -n hw.ncpu)" = 1 ] || { echo 'Requires declared serial emulated guest' >&2; exit 1; }
printf 'POLICY_ROOT_LIFECYCLE_CPU_PROFILE cpu_count=1\n'
if [ "$#" -eq 1 ]; then
    printf 'POLICY_ROOT_LIFECYCLE_ZFS_DIAGNOSTIC native_acceptance=false\n'
fi
log=.tools/policy-startup-lifecycle-native.log
printf 'POLICY_ROOT_REVIEW_PHASE facts begin timeout=18m\n' > "$log"
if ! "$binary" -test.v -test.count=1 -test.timeout=18m -test.failfast -test.run='^TestNativeMultiplePolicyFacts$' >> "$log" 2>&1; then
    cat "$log"
    exit 1
fi
printf 'POLICY_ROOT_REVIEW_PHASE facts done\nPOLICY_ROOT_REVIEW_PHASE review begin timeout=18m\n' >> "$log"
if ! "$binary" -test.v -test.count=1 -test.timeout=18m -test.failfast -test.run='^TestNativeMultiplePolicyReview(UFS|ZFS)$' >> "$log" 2>&1; then
    cat "$log"
    exit 1
fi
printf 'POLICY_ROOT_REVIEW_PHASE review done\n' >> "$log"
printf 'POLICY_ROOT_LIFECYCLE_PHASE lifecycle begin timeout=44m\nPOLICY_ROOT_LIFECYCLE_BUDGET_PROFILE caller_seconds=180 child_seconds=390 parent_work_seconds=1200 phase_minutes=44\nPOLICY_ROOT_LIFECYCLE_AFFINITY phase=lifecycle cpus=0\n' >> "$log"
case "${1-}" in
    zfs-version-reference) HORVIUM_ZFS_VERSION_ARM=reference; export HORVIUM_ZFS_VERSION_ARM ;;
    zfs-version-candidate) HORVIUM_ZFS_VERSION_ARM=candidate; export HORVIUM_ZFS_VERSION_ARM ;;
esac
if ! /usr/bin/cpuset -l 0 "$binary" -test.v -test.count=1 -test.timeout=44m -test.failfast -test.run="$lifecycle" >> "$log" 2>&1; then
    cat "$log"
    exit 1
fi
printf 'POLICY_ROOT_LIFECYCLE_PHASE lifecycle done\n' >> "$log"
cat "$log"
# The pinned host requires all retained/root controls and independent teardown.
