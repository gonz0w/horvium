# SPDX-License-Identifier: BSD-3-Clause
"""Synthetic component records, never runtime evidence."""
import unittest

from test_closed_startup_evidence import module


def transcript(size=123, marker_offset=40):
    lines = ['VERSION_COMPONENTS_PREBUILT_SHA256 ' + 'a' * 64,
             'VERSION_COMPONENTS_SCRIPT_SHA256 99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571',
             'VERSION_COMPONENTS_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
             '=== RUN   TestNativeVersionComponents']
    for index, group in enumerate(['kru', 'u ru kru ku', 'ru ku u kru', 'ku kru ru u', 'kru u ku ru']):
        for flags in group.split():
            lines.append(f'VERSION_COMPONENT round={index} flags=-{flags} elapsed_us=123 user_us=145 system_us=0')
    lines.append(f'KERNEL_IMAGE bytes={size} marker_offset={marker_offset} sha256=' + 'b' * 64 + ' what_sha256=' + 'c' * 64)
    for index in range(1, 5):
        for probe in ('what', 'installed') if index % 2 else ('installed', 'what'):
            lines.append(f'KERNEL_PROBE round={index} probe={probe} elapsed_us=123 user_us=145 system_us=0')
    lines.append('KERNEL_IMAGE reverified=true')
    lines.append(f'SCAN_FILES bytes={size} offsets=0,{marker_offset // 2},{marker_offset}')
    for index, order in enumerate(('EML', 'ELM', 'MEL', 'MLE', 'LEM', 'LME'), 1):
        lines.append(f'SCAN round={index} order={order} us=123,145,0 123,145,0 123,145,0')
    lines.append('SCAN_FILES verified=true removed=true')
    return '\n'.join(lines + ['--- PASS: TestNativeVersionComponents (3.23s)', 'PASS', ''])


class ComponentEvidence(unittest.TestCase):
    def setUp(self):
        self.reader = module('check-version-components')
        self.validate = self.reader.validate

    def test_reference_and_balanced_samples(self):
        rows = self.validate(transcript())
        self.assertEqual(len(rows), 17)
        self.assertEqual(rows[0], dict(round=0, flags='-kru', elapsed_us=123, user_us=145, system_us=0))
        for index in range(4):
            self.assertEqual({row['flags'] for row in rows[1 + index::4]}, {'-u', '-ru', '-ku', '-kru'})

    def test_incomplete_reordered_or_extra_records(self):
        lines = transcript().splitlines(keepends=True)
        for index in range(len(lines)):
            for data in (lines[:index] + lines[index+1:], lines[:index+1] + lines[index:]):
                with self.subTest(index=index), self.assertRaises(ValueError):
                    self.validate(''.join(data))
        lines[9], lines[10] = lines[10], lines[9]
        with self.assertRaises(ValueError):
            self.validate(''.join(lines))

    def test_wrong_profile_drift_or_unbounded_values(self):
        for before, after in [('cpu_count=1', 'cpu_count=2'), ('15.1', '14.5'), ('99e61', '99e62'),
                              ('false', 'true'), ('a' * 64, 'A' * 64), ('round=3', 'round=4'),
                              ('flags=-kru', 'flags=-ku'), ('elapsed_us=123', 'elapsed_us=0'),
                              ('user_us=145', 'user_us=-1'), ('system_us=0', 'system_us=1.5'),
                              ('123', '90000001'), ('145', str(2**63)), ('123', '6000000'),
                              ('123', '1' * 5000), ('PASS', 'SKIP')]:
            with self.subTest(after=after[:24]), self.assertRaises(ValueError):
                self.validate(transcript().replace(before, after))

    def test_image_and_alternating_search_samples_are_retained(self):
        evidence = self.reader.kernel_evidence(transcript())
        self.assertEqual(evidence['bytes'], 123)
        self.assertEqual(evidence['marker_offset'], 40)
        self.assertEqual(evidence['sha256'], 'b' * 64)
        self.assertEqual(evidence['what_sha256'], 'c' * 64)
        self.assertEqual(evidence['samples'], [
            dict(round=index, probe=probe, elapsed_us=123, user_us=145, system_us=0)
            for index in range(1, 5)
            for probe in (('what', 'installed') if index % 2 else ('installed', 'what'))])
        self.assertEqual(self.reader.kernel_evidence(transcript(size=128 << 20))['bytes'], 128 << 20)

    def test_kernel_image_identity_and_reverification_are_required(self):
        for before, after in [('bytes=123', 'bytes=0'), ('bytes=123', 'bytes=0123'),
                              ('bytes=123', 'bytes=134217729'), ('bytes=123', 'bytes=-1'),
                              ('b' * 64, 'b' * 63), ('c' * 64, 'C' * 64),
                              ('reverified=true', 'reverified=false')]:
            with self.subTest(after=after), self.assertRaises(ValueError):
                self.validate(transcript().replace(before, after))

    def test_first_marker_offset_is_inside_the_image(self):
        limit = 123 - len(b'@(#)FreeBSD 15.1-RELEASE-p3 ')
        for offset in (2, limit):
            with self.subTest(offset=offset):
                self.assertEqual(self.reader.kernel_evidence(transcript(marker_offset=offset))['marker_offset'], offset)
        for offset in ('-1', '01', str(limit + 1), '123', 'true', '1.5'):
            with self.subTest(offset=offset), self.assertRaises(ValueError):
                self.validate(transcript().replace('marker_offset=40', f'marker_offset={offset}'))

    def test_kernel_rounds_and_timing_bounds_are_checked_by_both_readers(self):
        original = 'KERNEL_PROBE round=1 probe=what elapsed_us=123 user_us=145 system_us=0'
        for before, after in [('probe=what', 'probe=installed'),
                              ('KERNEL_PROBE round=1', 'KERNEL_PROBE round=0'),
                              ('elapsed_us=123', 'elapsed_us=0'),
                              ('user_us=145', 'user_us=' + str(2**63)),
                              ('system_us=0', 'system_us=-1')]:
            for reader in (self.validate, self.reader.kernel_evidence):
                with self.subTest(after=after, reader=reader.__name__), self.assertRaises(ValueError):
                    reader(transcript().replace(original, original.replace(before, after)))

    def test_original_and_new_timings_share_one_ninety_second_budget(self):
        # The other 42 commands cost 123 us each. The first search fills the rest.
        original = 'KERNEL_PROBE round=1 probe=what elapsed_us=123'
        boundary = transcript().replace(original, original.replace('123', str(90_000_000 - 42 * 123)))
        self.assertEqual(len(self.validate(boundary)), 17)
        over = boundary.replace(str(90_000_000 - 42 * 123), str(90_000_001 - 42 * 123))
        with self.assertRaises(ValueError):
            self.validate(over)

    def test_scan_samples_preserve_execution_order_and_image_offsets(self):
        evidence = self.reader.scan_evidence(transcript())
        self.assertEqual(evidence['bytes'], 123)
        self.assertEqual(evidence['offsets'], [0, 20, 40])
        self.assertEqual(evidence['samples'], [
            dict(round=index, position=position, elapsed_us=123, user_us=145, system_us=0)
            for index, order in enumerate(('EML', 'ELM', 'MEL', 'MLE', 'LEM', 'LME'), 1)
            for position in order])
        odd = self.reader.scan_evidence(transcript(marker_offset=41))
        self.assertEqual(odd['offsets'], [0, 20, 41])
        self.assertEqual(self.reader.scan_evidence(transcript(size=128 << 20))['bytes'], 128 << 20)

    def test_scan_files_must_match_the_image_and_have_distinct_fitting_markers(self):
        for before, after in [('SCAN_FILES bytes=123', 'SCAN_FILES bytes=124'),
                              ('offsets=0,20,40', 'offsets=0,21,40'),
                              ('offsets=0,20,40', 'offsets=0,20,41'),
                              ('offsets=0,20,40', 'offsets=00,20,40'),
                              ('offsets=0,20,40', 'offsets=0,20,-40'),
                              ('verified=true removed=true', 'verified=false removed=true'),
                              ('verified=true removed=true', 'verified=true removed=false')]:
            with self.subTest(after=after), self.assertRaises(ValueError):
                self.validate(transcript().replace(before, after))
        for offset in (0, 1):
            with self.subTest(offset=offset), self.assertRaises(ValueError):
                self.validate(transcript(marker_offset=offset))

    def test_every_scan_round_requires_ordered_integer_cpu_and_elapsed_values(self):
        original = 'SCAN round=1 order=EML us=123,145,0 123,145,0 123,145,0'
        mutations = ['SCAN round=2 order=EML us=123,145,0 123,145,0 123,145,0',
                     'SCAN round=1 order=ELM us=123,145,0 123,145,0 123,145,0',
                     'SCAN round=1 order=EML us=0,145,0 123,145,0 123,145,0',
                     'SCAN round=1 order=EML us=123,145,-1 123,145,0 123,145,0',
                     'SCAN round=1 order=EML us=123,145,0 123,145,0',
                     'SCAN round=1 order=EML us=123,145,0 123,145,0 123,145,0 123,145,0',
                     original.replace('145', str(2**63)), original.replace('123', '1.5')]
        for replacement in mutations:
            for reader in (self.validate, self.reader.kernel_evidence, self.reader.scan_evidence):
                with self.subTest(replacement=replacement, reader=reader.__name__), self.assertRaises(ValueError):
                    reader(transcript().replace(original, replacement))

    def test_scan_timings_share_the_original_ninety_second_budget(self):
        original = 'SCAN round=1 order=EML us=123,145,0 123,145,0 123,145,0'
        boundary = transcript().replace(original, original.replace('us=123', 'us=' + str(90_000_000 - 42 * 123)))
        self.assertEqual(len(self.reader.scan_evidence(boundary)['samples']), 18)
        over = boundary.replace(str(90_000_000 - 42 * 123), str(90_000_001 - 42 * 123))
        with self.assertRaises(ValueError):
            self.reader.scan_evidence(over)

    def test_scan_cpu_triples_follow_each_rounds_execution_order(self):
        data = transcript().replace('us=123,145,0 123,145,0 123,145,0', 'us=1,2,3 4,5,6 7,8,9')
        samples = self.reader.scan_evidence(data)['samples']
        for index, order in enumerate(('EML', 'ELM', 'MEL', 'MLE', 'LEM', 'LME'), 1):
            self.assertEqual(samples[3 * (index - 1):3 * index], [
                dict(round=index, position=position, elapsed_us=start, user_us=start + 1, system_us=start + 2)
                for position, start in zip(order, (1, 4, 7))])
