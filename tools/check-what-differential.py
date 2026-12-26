# SPDX-License-Identifier: BSD-3-Clause
"""Only accept the complete pinned differential, never a startup result."""
import re

WHAT = '378505e2de3a1583f73b67b6764486d92c39e04892d7a1aba7d905fd7c12e8e7'
IMAGE = 'cd5788e11ceb1c36a7150a3d5300b39c24db6e32f4e05167602fb391f537c2de'
CASES = ['empty', 'absent', 'partial', 'overlap', 'restart', 'split1', 'split2', 'split3',
         'eof', 'single', 'binary', 'embedded', 'first']
CASES += [f'{term}-{side}' for term in ('nul', 'quote', 'greater', 'slash', 'lf') for side in ('before', 'after')]
CASES += ['below', 'exact', 'above', 'initial', 'missing', 'replaced', 'earlier', 'installed']


def cost_evidence(log):
    expected = ['WHAT_DIFFERENTIAL_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
                '=== RUN   TestNativeWhatDifferential', 'WHAT_SHA256 ' + WHAT, 'IMAGE_SHA256 ' + IMAGE]
    for name in CASES:
        result = 'match'
        if name in ('empty', 'absent', 'partial', 'missing'):
            result = 'miss'
        elif name == 'above':
            result = 'withheld'
        expected.append(f'WHAT_CASE {name} {result}')
    start = len(expected) + 1
    lines = log.split('\n')
    if (len(log) > 4096 or len(lines) != start + 13 or lines[1:start] != expected
            or lines[start] != 'WHAT_CONTROL bytes=29370112 offsets=0,20624128 block_bytes=1024,16384,65536'
            or lines[-4] != 'WHAT_END reverified=true removed=true'
            or not re.fullmatch(r'WHAT_DIFFERENTIAL_PREBUILT_SHA256 [0-9a-f]{64}', lines[0])
            or not re.fullmatch(r'--- PASS: TestNativeWhatDifferential \([0-9]+\.[0-9]{2}s\)', lines[-3])
            or lines[-2:] != ['PASS', '']):
        raise ValueError('expected one complete pinned FreeBSD what differential')
    samples = []
    positions = {'A': ('what', 'early', 0), 'B': ('block', 'early', 1024),
                 'C': ('block', 'early', 16384), 'D': ('block', 'early', 65536),
                 'E': ('what', 'installed', 0), 'F': ('block', 'installed', 1024),
                 'G': ('block', 'installed', 16384), 'H': ('block', 'installed', 65536)}
    usage_pattern = r'([1-9][0-9]{0,7}),([0-9]{1,19}),([0-9]{1,19})'
    for index, order in enumerate(('ABHCGDFE', 'BCADHEGF', 'CDBEAFHG', 'DECFBGAH', 'EFDGCHBA', 'FGEHDACB', 'GHFAEBDC', 'HAGBFCED'), 1):
        match = re.fullmatch(rf'WHAT_COST round={index} order={order} us=' + ' '.join([usage_pattern] * 8),
                             lines[start + index])
        if not match:
            raise ValueError('complete balanced what cost observations required')
        values = list(map(int, match.groups()))
        for position, offset in zip(order, range(0, 24, 3)):
            elapsed, user, system = values[offset:offset + 3]
            if max(user, system) >= 2**63:
                raise ValueError('CPU value exceeds int64')
            probe, input_name, block_size = positions[position]
            samples.append(dict(round=index, probe=probe, input=input_name, block_bytes=block_size,
                                elapsed_us=elapsed, user_us=user, system_us=system))
    if sum(sample['elapsed_us'] for sample in samples) > 90_000_000:
        raise ValueError('what cost observations exceed the fixture budget')
    return samples


def validate(log):
    cost_evidence(log)
    return True
