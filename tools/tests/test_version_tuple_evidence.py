# SPDX-License-Identifier: BSD-3-Clause
"""Synthetic tuple records, never native runtime evidence."""
import unittest

from test_closed_startup_evidence import module


def transcript():
    lines = ['VERSION_TUPLE_PREBUILT_SHA256 ' + 'a' * 64,
             'VERSION_TUPLE_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
             '=== RUN   TestNativeVersionTuple',
             'WHAT_SHA256 378505e2de3a1583f73b67b6764486d92c39e04892d7a1aba7d905fd7c12e8e7',
             'IMAGE_SHA256 cd5788e11ceb1c36a7150a3d5300b39c24db6e32f4e05167602fb391f537c2de',
             'SCRIPT_SHA256 99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571',
             'CANDIDATE_SHA256 01a765e9f1f2bb1210b459bdd640b3e05c197d72ed9ecdc5e71162d3f4cbf33e',
             'LOADERS ' + 'b' * 64 + ' absent ' + 'c' * 64,
             'NEGATIVE masked=true strict=true path=true',
             'TRIPLET ABC exact=true']
    for index, order in enumerate(('ABC', 'ACB', 'BAC', 'BCA', 'CAB', 'CBA'), 1):
        for position, arm in enumerate(order, 1):
            lines.append(f'TUPLE round={index} arm={arm} us={position * 123},{position},{position + 1}')
    return '\n'.join(lines + ['TUPLE_END reverified=true removed=true',
                              '--- PASS: TestNativeVersionTuple (12.35s)', 'PASS', ''])


class VersionTupleEvidence(unittest.TestCase):
    def test_exact_ordered_samples_and_pins(self):
        reader = module('check-version-tuple')
        self.assertIs(reader.validate(transcript()), True)
        self.assertEqual(reader.samples(transcript()), [
            dict(round=index, arm=arm, elapsed_us=position * 123, user_us=position, system_us=position + 1)
            for index, order in enumerate(('ABC', 'ACB', 'BAC', 'BCA', 'CAB', 'CBA'), 1)
            for position, arm in enumerate(order, 1)])
        for line in transcript().splitlines(keepends=True):
            for replacement in ('', line * 2):
                with self.subTest(line=line[:30]), self.assertRaises(ValueError):
                    reader.validate(transcript().replace(line, replacement, 1))

    def test_invalid_metadata_controls_and_loader_hashes_are_refused(self):
        reader = module('check-version-tuple')
        for before, after in [('15.1', '14.5'), ('cpu_count=1', 'cpu_count=2'),
                              ('native_acceptance=false', 'native_acceptance=true'),
                              ('a' * 64, 'A' * 64), ('378505', '378506'), ('cd5788', 'cd5789'),
                              ('99e61', '99e62'), ('01a765', '01a766'), ('b' * 64, '0' * 64),
                              ('c' * 64, '0' * 64), ('b' * 64, 'absent'), ('b' * 64, 'b' * 63),
                              ('masked=true', 'masked=false'), ('strict=true', 'strict=false'),
                              ('path=true', 'path=false'), ('exact=true', 'exact=false'),
                              ('reverified=true', 'reverified=false'), ('removed=true', 'removed=false')]:
            with self.subTest(after=after), self.assertRaises(ValueError):
                reader.samples(transcript().replace(before, after))
        self.assertIs(reader.validate(transcript().replace(' absent ', ' ' + 'd' * 64 + ' ')), True)
        self.assertIs(reader.validate(transcript().replace('c' * 64, 'absent')), True)

    def test_values_and_order_are_checked_by_both_entrypoints(self):
        reader = module('check-version-tuple')
        original = 'TUPLE round=1 arm=A us=123,1,2'
        for before, after in [('round=1', 'round=0'), ('arm=A', 'arm=B'), ('123', '0'),
                              ('123', '-1'), ('123', '1.5'), (',1,2', ',-1,2'),
                              (',1,2', ',1,' + str(2**63)), (',1,2', ',true,2')]:
            data = transcript().replace(original, original.replace(before, after), 1)
            for check in (reader.validate, reader.samples):
                with self.subTest(after=after, check=check.__name__), self.assertRaises(ValueError):
                    check(data)
        maximum = str(2**63 - 1)
        data = transcript().replace(original, 'TUPLE round=1 arm=A us=123,' + maximum + ',' + maximum)
        self.assertEqual(reader.samples(data)[0]['system_us'], 2**63 - 1)

    def test_all_eighteen_command_intervals_share_ninety_seconds(self):
        reader = module('check-version-tuple')
        remaining = 6 * (123 + 246 + 369) - 123
        boundary = transcript().replace('us=123,1,2', 'us=' + str(90_000_000 - remaining) + ',1,2', 1)
        self.assertIs(reader.validate(boundary), True)
        with self.assertRaises(ValueError):
            reader.samples(boundary.replace(str(90_000_000 - remaining), str(90_000_001 - remaining), 1))

    def test_log_capture_remains_bounded(self):
        with self.assertRaises(ValueError):
            module('check-version-tuple').validate(transcript().replace('(12.35s)', '(' + '1' * 4096 + '.35s)'))
