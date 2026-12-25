# SPDX-License-Identifier: BSD-3-Clause
"""Synthetic component records, never runtime evidence."""
import unittest

from test_closed_startup_evidence import module


def transcript():
    lines = ['VERSION_COMPONENTS_PREBUILT_SHA256 ' + 'a' * 64,
             'VERSION_COMPONENTS_SCRIPT_SHA256 99e61d407fd6d5d037c2334b0b6668e4a1bdb0ceda79d011777f5f60b864d571',
             'VERSION_COMPONENTS_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
             '=== RUN   TestNativeVersionComponents']
    for index, group in enumerate(['kru', 'u ru kru ku', 'ru ku u kru', 'ku kru ru u', 'kru u ku ru']):
        for flags in group.split():
            lines.append(f'VERSION_COMPONENT round={index} flags=-{flags} elapsed_us=123 user_us=145 system_us=0')
    return '\n'.join(lines + ['--- PASS: TestNativeVersionComponents (3.23s)', 'PASS', ''])


class ComponentEvidence(unittest.TestCase):
    def setUp(self):
        self.validate = module('check-version-components').validate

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
