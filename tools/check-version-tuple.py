# SPDX-License-Identifier: BSD-3-Clause
"""Validate one pinned tuple comparison without granting startup acceptance."""
import re

WHAT = '378505e2de3a1583f73b67b6764486d92c39e04892d7a1aba7d905fd7c12e8e7'
IMAGE = 'cd5788e11ceb1c36a7150a3d5300b39c24db6e32f4e05167602fb391f537c2de'
SCRIPT = '99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571'
CANDIDATE = '01a765e9f1f2bb1210b459bdd640b3e05c197d72ed9ecdc5e71162d3f4cbf33e'


def samples(log):
    lines = log.split('\n')
    expected = ['VERSION_TUPLE_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
                '=== RUN   TestNativeVersionTuple', 'WHAT_SHA256 ' + WHAT, 'IMAGE_SHA256 ' + IMAGE,
                'SCRIPT_SHA256 ' + SCRIPT, 'CANDIDATE_SHA256 ' + CANDIDATE]
    if (len(log) > 4096 or len(lines) != 32 or lines[1:7] != expected
            or not re.fullmatch(r'VERSION_TUPLE_PREBUILT_SHA256 [0-9a-f]{64}', lines[0])
            or lines[8:10] != ['NEGATIVE masked=true strict=true path=true', 'TRIPLET ABC exact=true']
            or lines[-4] != 'TUPLE_END reverified=true removed=true'
            or not re.fullmatch(r'--- PASS: TestNativeVersionTuple \([0-9]+\.[0-9]{2}s\)', lines[-3])
            or lines[-2:] != ['PASS', '']):
        raise ValueError('expected one complete pinned FreeBSD version tuple comparison')
    loaders = re.fullmatch(r'LOADERS ([0-9a-f]{64}) ([0-9a-f]{64}|absent) ([0-9a-f]{64}|absent)', lines[7])
    if not loaders or any(value == '0' * 64 for value in loaders.groups()):
        raise ValueError('loader identities require nonzero hashes or optional absence')
    result = []
    for index, order in enumerate(('ABC', 'ACB', 'BAC', 'BCA', 'CAB', 'CBA'), 1):
        for arm in order:
            match = re.fullmatch(rf'TUPLE round={index} arm={arm} us=([1-9][0-9]{{0,7}}),([0-9]{{1,19}}),([0-9]{{1,19}})',
                                 lines[10 + len(result)])
            if not match:
                raise ValueError('complete balanced tuple wait observations required')
            elapsed, user, system = map(int, match.groups())
            if max(user, system) >= 2**63:
                raise ValueError('CPU value exceeds int64')
            result.append(dict(round=index, arm=arm, elapsed_us=elapsed, user_us=user, system_us=system))
    if sum(row['elapsed_us'] for row in result) > 90_000_000:
        raise ValueError('tuple wait observations exceed the fixture budget')
    return result


def validate(log):
    samples(log)
    return True
