#!/bin/sh
# SPDX-License-Identifier: BSD-3-Clause
set -eu
[ "$#" -eq 0 ] && [ "${HORVIUM_NATIVE_VM:-}" = 1 ] && [ "${HORVIUM_VERSION_COMPONENTS_VM:-}" = 1 ] || exit 1
[ "$(uname -s)" = FreeBSD ] && [ "$(id -u)" = 0 ] || exit 1
[ "$(uname -r)" = 15.1-RELEASE-p3 ] && [ "$(uname -m)" = amd64 ] || exit 1
[ "$(/sbin/sysctl -n hw.ncpu)" = 1 ] || exit 1
cd "$(dirname "$0")/.."
expected=${HORVIUM_TEST_BINARY_SHA256:-}
case "$expected" in ''|*[!a-f0-9]*) exit 1;; esac
[ "${#expected}" = 64 ] || exit 1
binary=.tools/version-components-native.test
[ -f "$binary" ] && [ ! -L "$binary" ] && [ -x "$binary" ] || exit 1
[ "$(/sbin/sha256 -q "$binary")" = "$expected" ] || exit 1
# Resolve what under the same search path as the guarded script.
[ "$(PATH=/sbin:/bin:/usr/sbin:/usr/bin command -v what)" = /usr/bin/what ] || exit 1
script=$(/sbin/sha256 -q /bin/freebsd-version)
[ "$script" = 99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571 ] || exit 1
printf 'VERSION_COMPONENTS_PREBUILT_SHA256 %s\n' "$expected"
printf 'VERSION_COMPONENTS_SCRIPT_SHA256 %s\n' "$script"
printf 'VERSION_COMPONENTS_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false\n'
exec /usr/bin/cpuset -l 0 "$binary" -test.v -test.count=1 -test.timeout=2m -test.failfast -test.run='^TestNativeVersionComponents$'
