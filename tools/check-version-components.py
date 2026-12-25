# SPDX-License-Identifier: BSD-3-Clause
"""Read a single standalone component diagnostic, never a startup pass."""
import re

SCRIPT = '99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571'
ORDER = ('-kru', '-u -ru -kru -ku', '-ru -ku -u -kru', '-ku -kru -ru -u', '-kru -u -ku -ru')


def validate(log):
    lines = log.split('\n')
    if (len(log) > 4096 or len(lines) != 24
            or not re.fullmatch(r'VERSION_COMPONENTS_PREBUILT_SHA256 [0-9a-f]{64}', lines[0])
            or lines[1:4] != ['VERSION_COMPONENTS_SCRIPT_SHA256 ' + SCRIPT,
                              'VERSION_COMPONENTS_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
                              '=== RUN   TestNativeVersionComponents']
            or not re.fullmatch(r'--- PASS: TestNativeVersionComponents \([0-9]+\.[0-9]{2}s\)', lines[-3])
            or lines[-2:] != ['PASS', '']):
        raise ValueError('expected one bounded 15.1 component test with the pinned script')
    rows = []
    for index, group in enumerate(ORDER):
        for flags in group.split():
            match = re.fullmatch(
                rf'VERSION_COMPONENT round={index} flags={flags} '
                r'elapsed_us=([1-9][0-9]{0,7}) user_us=([0-9]{1,19}) system_us=([0-9]{1,19})',
                lines[4 + len(rows)])
            if not match:
                raise ValueError('missing or invalid ordered component timing')
            elapsed, user, system = map(int, match.groups())
            if max(user, system) >= 2**63:
                raise ValueError('CPU value exceeds int64')
            rows.append(dict(round=index, flags=flags, elapsed_us=elapsed, user_us=user, system_us=system))
    if sum(row['elapsed_us'] for row in rows) > 90_000_000:
        raise ValueError('component timings exceed the fixture budget')
    return rows
