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
