# SPDX-License-Identifier: BSD-3-Clause
"""Only accept the complete pinned differential, never a startup result."""
import re

WHAT = '378505e2de3a1583f73b67b6764486d92c39e04892d7a1aba7d905fd7c12e8e7'
IMAGE = 'cd5788e11ceb1c36a7150a3d5300b39c24db6e32f4e05167602fb391f537c2de'
CASES = ['empty', 'absent', 'partial', 'overlap', 'restart', 'split1', 'split2', 'split3',
         'eof', 'single', 'binary', 'embedded', 'first']
CASES += [f'{term}-{side}' for term in ('nul', 'quote', 'greater', 'slash', 'lf') for side in ('before', 'after')]
CASES += ['below', 'exact', 'above', 'initial', 'missing', 'replaced', 'earlier', 'installed']


def validate(log):
    expected = ['WHAT_DIFFERENTIAL_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
                '=== RUN   TestNativeWhatDifferential', 'WHAT_SHA256 ' + WHAT, 'IMAGE_SHA256 ' + IMAGE]
    for name in CASES:
        result = 'match'
        if name in ('empty', 'absent', 'partial', 'missing'):
            result = 'miss'
        elif name == 'above':
            result = 'withheld'
        expected.append(f'WHAT_CASE {name} {result}')
    expected.append('WHAT_END reverified=true removed=true')
    lines = log.split('\n')
    if (len(log) > 4096 or lines[1:-3] != expected
            or not re.fullmatch(r'WHAT_DIFFERENTIAL_PREBUILT_SHA256 [0-9a-f]{64}', lines[0])
            or not re.fullmatch(r'--- PASS: TestNativeWhatDifferential \([0-9]+\.[0-9]{2}s\)', lines[-3])
            or lines[-2:] != ['PASS', '']):
        raise ValueError('expected one complete pinned FreeBSD what differential')
    return True
