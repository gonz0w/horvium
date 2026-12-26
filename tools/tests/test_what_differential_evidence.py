# SPDX-License-Identifier: BSD-3-Clause
import unittest

from test_closed_startup_evidence import module


def transcript():
    lines = ['WHAT_DIFFERENTIAL_PREBUILT_SHA256 ' + 'a' * 64,
             'WHAT_DIFFERENTIAL_PROFILE 15.1-RELEASE-p3 amd64 cpu_count=1 native_acceptance=false',
             '=== RUN   TestNativeWhatDifferential',
             'WHAT_SHA256 378505e2de3a1583f73b67b6764486d92c39e04892d7a1aba7d905fd7c12e8e7',
             'IMAGE_SHA256 cd5788e11ceb1c36a7150a3d5300b39c24db6e32f4e05167602fb391f537c2de']
    for name in ('empty absent partial overlap restart split1 split2 split3 eof single binary embedded first '
                 'nul-before nul-after quote-before quote-after greater-before greater-after '
                 'slash-before slash-after lf-before lf-after below exact above initial missing replaced earlier installed').split():
        result = 'miss' if name in ('empty', 'absent', 'partial', 'missing') else 'match'
        lines.append('WHAT_CASE ' + name + ' ' + ('withheld' if name == 'above' else result))
    lines.append('WHAT_CONTROL bytes=29370112 offsets=0,20624128 block_bytes=1024,16384,65536')
    for index, order in enumerate(('ABHCGDFE', 'BCADHEGF', 'CDBEAFHG', 'DECFBGAH', 'EFDGCHBA', 'FGEHDACB', 'GHFAEBDC', 'HAGBFCED'), 1):
        lines.append(f'WHAT_COST round={index} order={order} us=123,1,2 234,2,3 345,3,4 456,4,5 567,5,6 678,6,7 789,7,8 900,8,9')
    return '\n'.join(lines + ['WHAT_END reverified=true removed=true',
                              '--- PASS: TestNativeWhatDifferential (4.23s)', 'PASS', ''])


class DifferentialEvidence(unittest.TestCase):
    def test_only_complete_ordered_run(self):
        validate = module('check-what-differential').validate
        log = transcript()
        self.assertIs(validate(log), True)
        for line in log.splitlines(keepends=True):
            for bad in ('', line * 2):
                with self.assertRaises(ValueError):
                    validate(log.replace(line, bad, 1))
        for token in ('378505', 'cd5788', 'amd64', '15.1', 'false', 'removed=true',
                      'missing miss', 'above withheld', 'installed match', 'split1 match'):
            with self.assertRaises(ValueError):
                validate(log.replace(token, 'invalid'))

    def test_cost_samples_preserve_execution_order_and_guarded_command_totals(self):
        reader = module('check-what-differential')
        samples = reader.cost_evidence(transcript())
        self.assertEqual(len(samples), 64)
        positions = {'A': ('what', 'early', 0), 'B': ('block', 'early', 1024),
                     'C': ('block', 'early', 16384), 'D': ('block', 'early', 65536),
                     'E': ('what', 'installed', 0), 'F': ('block', 'installed', 1024),
                     'G': ('block', 'installed', 16384), 'H': ('block', 'installed', 65536)}
        for index, order in enumerate(('ABHCGDFE', 'BCADHEGF', 'CDBEAFHG', 'DECFBGAH', 'EFDGCHBA', 'FGEHDACB', 'GHFAEBDC', 'HAGBFCED'), 1):
            self.assertEqual(samples[8 * (index - 1):8 * index], [
                dict(round=index, probe=positions[letter][0], input=positions[letter][1], block_bytes=positions[letter][2],
                     elapsed_us=elapsed, user_us=user, system_us=user + 1)
                for letter, elapsed, user in zip(order, (123, 234, 345, 456, 567, 678, 789, 900), range(1, 9))])

    def test_cost_control_order_values_and_cleanup_are_required(self):
        reader = module('check-what-differential')
        original = 'WHAT_COST round=1 order=ABHCGDFE us=123,1,2 234,2,3 345,3,4 456,4,5 567,5,6 678,6,7 789,7,8 900,8,9'
        malformed = [original.replace('round=1', 'round=0'), original.replace('ABHCGDFE', 'ABHCGDEF'),
                     original.replace('123,1,2', '0,1,2'), original.replace('123,1,2', '-1,1,2'),
                     original.replace('123,1,2', '1.5,1,2'), original.replace('123,1,2', '123,-1,2'),
                     original.replace('123,1,2', '123,1,' + str(2**63)), original + ' 999,9,10',
                     original.removesuffix(' 900,8,9')]
        for mutation in malformed:
            for check in (reader.validate, reader.cost_evidence):
                with self.subTest(mutation=mutation, check=check.__name__), self.assertRaises(ValueError):
                    check(transcript().replace(original, mutation))
        for before, after in [('bytes=29370112', 'bytes=29370111'), ('offsets=0,20624128', 'offsets=1,20624128'),
                              ('offsets=0,20624128', 'offsets=0,20624127'), ('removed=true', 'removed=false'),
                              ('WHAT_CASE installed match', 'WHAT_CASE installed miss'),
                              ('block_bytes=1024,16384,65536', 'block_bytes=1024,65536,16384'),
                              ('block_bytes=1024,16384,65536', 'block_bytes=1024,16384,65535')]:
            with self.subTest(after=after), self.assertRaises(ValueError):
                reader.cost_evidence(transcript().replace(before, after))

    def test_cost_samples_allow_cpu_above_elapsed_but_require_int64(self):
        reader = module('check-what-differential')
        maximum = str(2**63 - 1)
        data = transcript().replace('us=123,1,2', 'us=123,' + maximum + ',' + maximum, 1)
        self.assertEqual(reader.cost_evidence(data)[0]['system_us'], 2**63 - 1)
        for before, after in [('us=123,1,2', 'us=123,true,2'), ('us=123,1,2', 'us=123,1,2.5')]:
            with self.assertRaises(ValueError):
                reader.cost_evidence(transcript().replace(before, after, 1))

    def test_all_sixty_four_command_intervals_share_the_ninety_second_budget(self):
        reader = module('check-what-differential')
        remaining = 8 * (123 + 234 + 345 + 456 + 567 + 678 + 789 + 900) - 123
        boundary = transcript().replace('us=123,1,2', 'us=' + str(90_000_000 - remaining) + ',1,2', 1)
        self.assertIs(reader.validate(boundary), True)
        self.assertEqual(len(reader.cost_evidence(boundary)), 64)
        with self.assertRaises(ValueError):
            reader.cost_evidence(boundary.replace(str(90_000_000 - remaining), str(90_000_001 - remaining), 1))
