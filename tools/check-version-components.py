# SPDX-License-Identifier: BSD-3-Clause
"""Read a single standalone component diagnostic, never a startup pass."""
import re

SCRIPT = '99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571'
ORDER = ('-kru', '-u -ru -kru -ku', '-ru -ku -u -kru', '-ku -kru -ru -u', '-kru -u -ku -ru')


def _evidence(log):
    lines = log.split('\n')
    if (len(log) > 4096 or len(lines) != 42
            or not re.fullmatch(r'VERSION_COMPONENTS_PREBUILT_SHA256 [0-9a-f]{64}', lines[0])
            or lines[1:4] != ['VERSION_COMPONENTS_SCRIPT_SHA256 ' + SCRIPT,
                              'VERSION_COMPONENTS_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
                              '=== RUN   TestNativeVersionComponents']
            or not re.fullmatch(r'--- PASS: TestNativeVersionComponents \([0-9]+\.[0-9]{2}s\)', lines[-3])
            or lines[30] != 'KERNEL_IMAGE reverified=true'
            or lines[-4] != 'SCAN_FILES verified=true removed=true'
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
    image = re.fullmatch(r'KERNEL_IMAGE bytes=([1-9][0-9]{0,8}) marker_offset=(0|[1-9][0-9]{0,8}) '
                         r'sha256=([0-9a-f]{64}) what_sha256=([0-9a-f]{64})', lines[21])
    if not image:
        raise ValueError('bounded kernel image identity and marker offset required')
    size, offset = map(int, image.groups()[:2])
    if size > 128 << 20 or offset > size - len(b'@(#)FreeBSD 15.1-RELEASE-p3 '):
        raise ValueError('first kernel identification marker must fit inside the bounded image')
    samples = []
    for index in range(1, 5):
        for probe in ('what', 'installed') if index % 2 else ('installed', 'what'):
            match = re.fullmatch(
                rf'KERNEL_PROBE round={index} probe={probe} '
                r'elapsed_us=([1-9][0-9]{0,7}) user_us=([0-9]{1,19}) system_us=([0-9]{1,19})',
                lines[22 + len(samples)])
            if not match:
                raise ValueError('missing or invalid alternating kernel probe timing')
            elapsed, user, system = map(int, match.groups())
            if max(user, system) >= 2**63:
                raise ValueError('CPU value exceeds int64')
            samples.append(dict(round=index, probe=probe, elapsed_us=elapsed, user_us=user, system_us=system))
    scan_files = re.fullmatch(r'SCAN_FILES bytes=([1-9][0-9]{0,8}) '
                             r'offsets=(0|[1-9][0-9]{0,8}),(0|[1-9][0-9]{0,8}),(0|[1-9][0-9]{0,8})', lines[31])
    if not scan_files:
        raise ValueError('bounded synthetic scan file size and offsets required')
    scan_size, *offsets = map(int, scan_files.groups())
    if (scan_size != size or offsets != [0, offset // 2, offset] or len(set(offsets)) != 3
            or any(position > size - len(b'@(#)Horvium scan fixture\n') for position in offsets)):
        raise ValueError('distinct synthetic scan positions must match and fit inside the image size')
    scans = []
    usage_pattern = r'([1-9][0-9]{0,7}),([0-9]{1,19}),([0-9]{1,19})'
    for index, order in enumerate(('EML', 'ELM', 'MEL', 'MLE', 'LEM', 'LME'), 1):
        match = re.fullmatch(rf'SCAN round={index} order={order} us=' + ' '.join([usage_pattern] * 3),
                             lines[31 + index])
        if not match:
            raise ValueError('missing or invalid balanced synthetic scan timing')
        values = list(map(int, match.groups()))
        for position, start in zip(order, range(0, 9, 3)):
            elapsed, user, system = values[start:start + 3]
            if max(user, system) >= 2**63:
                raise ValueError('CPU value exceeds int64')
            scans.append(dict(round=index, position=position, elapsed_us=elapsed, user_us=user, system_us=system))
    if sum(row['elapsed_us'] for row in rows + samples + scans) > 90_000_000:
        raise ValueError('component timings exceed the fixture budget')
    return (rows, dict(bytes=size, marker_offset=offset, sha256=image[3], what_sha256=image[4], samples=samples),
            dict(bytes=size, offsets=offsets, samples=scans))


def validate(log):
    return _evidence(log)[0]


def kernel_evidence(log):
    return _evidence(log)[1]


def scan_evidence(log):
    return _evidence(log)[2]
