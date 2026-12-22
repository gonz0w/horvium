# SPDX-License-Identifier: BSD-3-Clause
"""Synthetic acceptance and rejection cases for retained history evidence."""
import re
import unittest
from pathlib import Path
from test_closed_startup_evidence import module
from test_policy_facts_evidence import CHILD, PARENT

CONTROLS = 'seed_closed metadata_review child_waited child_inventory both_leases native_reads policy_denied no_policy_calls registration_consumed exact_history catalog holds restart leases_released domain_teardown mounts_restored'.split()
CASES = [('Same', 'A', 'A:all', 'A:all'), ('Other', 'B', 'A:all', 'A:all'), ('Mixed', 'AB', 'B:all', 'A:all'), ('Completed', 'A', 'none', 'A:succeeded'), ('Cancelled', 'B', 'A:cancelled', 'none')]


def fixture():
    text = 'POLICY_ROOT_HISTORY_PHASE history begin timeout=100m\n'
    for kind in ('UFS', 'ZFS'):
        for case, owners, legacy, prop in CASES:
            name = 'TestNativePolicyHistory' + kind + case
            text += '=== RUN   ' + name + '\n'
            for marker, names in [('POLICY_FACTS_CHILD_RESULT', CHILD), ('POLICY_FACTS_PARENT_RESULT', PARENT)]:
                text += marker + ' ' + ' '.join(n + '=pass' for n in sorted(names)) + '\n'
            text += f'POLICY_ROOT_HISTORY_RESULT {kind} {case} owners={owners} legacy={legacy} property={prop} ' + ' '.join(n + '=pass' for n in CONTROLS) + '\n'
            text += '--- PASS: ' + name + ' (1.0s)\n'
    return text + 'PASS\nPOLICY_ROOT_HISTORY_PHASE history done\n'


class RootHistoryEvidence(unittest.TestCase):
    def test_complete_inventory(self):
        m = module('check-policy-root-history-evidence')
        m.validate(fixture())
        self.assertEqual(len(m.CONTROLS), 16)
        self.assertEqual(len(m.CASES), 5)

    def test_missing_wrong_duplicate_and_failed_evidence(self):
        m = module('check-policy-root-history-evidence')
        text = fixture()
        for token in CONTROLS:
            for replacement in ('', token + '=fail', token + '=pass ' + token + '=pass'):
                with self.subTest(token=token, replacement=replacement), self.assertRaises(ValueError):
                    m.validate(text.replace(token + '=pass', replacement, 1))
        for token in CHILD | PARENT:
            with self.subTest(token=token), self.assertRaises(ValueError):
                m.validate(text.replace(token + '=pass', '', 1))
        for bad in ('', text * 2, text.replace('legacy=B:all', 'legacy=A:all'), text.replace('property=A:succeeded', 'property=A:queued'), text.replace('owners=B', 'owners=A', 1), text.replace('PASS:', 'SKIP:', 1), text.replace('PASS:', 'FAIL:', 1), text.replace('\nPASS\n', '\n'), text.replace('history done', 'history failed'), text + '=== RUN   TestUnfinished\n', text + 'POLICY_ROOT_HISTORY_RESULT extra\n'):
            with self.subTest(bad=bad[:90]), self.assertRaises(ValueError):
                m.validate(bad)

    def test_each_parent_and_original_order_required(self):
        m = module('check-policy-root-history-evidence')
        text = fixture()
        blocks = re.findall(r'(?ms)^=== RUN   .*?^--- PASS: .*?\n', text)
        for block in blocks:
            for bad in (text.replace(block, ''), text.replace(block, '') + block):
                with self.assertRaises(ValueError):
                    m.validate(bad)
        with self.assertRaises(ValueError):
            m.validate(text.replace(blocks[0] + blocks[1], blocks[1] + blocks[0]))

    def test_parent_results_must_follow_the_fixture_sequence(self):
        reader = module('check-policy-root-history-evidence')
        text = fixture()
        child, parent, history = text.splitlines(keepends=True)[2:5]
        for label, changed in {
            'reversed facts': parent + child + history,
            'premature history': child + history + parent,
            'joined facts': child.rstrip() + ' ' + parent + history,
            'diagnostic quoting a result': 'ignored: ' + child + parent + history,
            'partial extra result': child + parent + history + 'POLICY_ROOT_HISTORY_RESULT\n',
            'unfinished test': child + parent + history + '=== RUN   TestExtra  \n',
        }.items():
            with self.subTest(label), self.assertRaises(ValueError):
                reader.validate(text.replace(child + parent + history, changed, 1))
        with self.assertRaises(ValueError):
            reader.validate(text.replace('(1.0s)', '(1..0s)', 1))

    def test_guest_and_host_have_distinct_endings(self):
        runner = module('local-qualification')
        suite = 'policy-startup-history'
        # Go prefixes t.Log lines with a source location. Line numbers can move.
        guest = re.sub(r'(?m)^POLICY_FACTS_', '    execution_policy_history_fixture_test.go:54: POLICY_FACTS_', fixture())
        guest = 'POLICY_ROOT_HISTORY_PREBUILT_SHA256 ' + 'a' * 64 + '\n15.1-RELEASE\n' + guest
        cleanup = 'DEVICE_FIXTURE_CLEANUP pass\n'
        runner.validate_result(suite, guest)
        runner.validate_result(suite, guest + cleanup, complete=True)
        module('check-policy-root-history-evidence').validate(guest + cleanup)
        for label, log in {
            'cleanup before guest': cleanup + guest,
            'cleanup within guest': guest.replace('\nPASS\n', '\n' + cleanup + 'PASS\n'),
            'partial extra phase': 'POLICY_ROOT_HISTORY_PHASE\n' + guest + cleanup,
            'truncated cleanup': guest + cleanup.rstrip(),
            'output after host cleanup': guest + cleanup + 'more output\n',
        }.items():
            with self.subTest(label), self.assertRaises(ValueError):
                runner.validate_result(suite, log, complete=True)
        for tail in (cleanup, 'DEVICE_FIXTURE_CLEANUP fail\n', 'unexpected output\n'):
            with self.subTest(tail=tail), self.assertRaises(ValueError):
                runner.validate_result(suite, guest + tail)

    def test_preamble_cannot_supply_test_evidence(self):
        reader = module('check-policy-root-history-evidence')
        for prefix in ('FAIL', '    --- SKIP: TestExtra (0.1s)', '=== RUN   TestExtra', 'PASS',
                       'POLICY_ROOT_HISTORY_PHASE history begin timeout=100m', 'POLICY_FACTS_CHILD_RESULT',
                       'POLICY_ROOT_HISTORY_RESULT', 'DEVICE_FIXTURE_CLEANUP pass', 'x' * (2 << 20)):
            with self.subTest(prefix=prefix[:60]), self.assertRaises(ValueError):
                reader.validate(prefix + '\n' + fixture())

    def test_registered_prebuilt_and_independent_device_cleanup(self):
        m = module('local-qualification')
        self.assertTrue(m.uses_device_fixture('policy-startup-history'))
        self.assertEqual(m.PREBUILT['policy-startup-history'][1], './internal/host/freebsd')
        m.validate_result('policy-startup-history', fixture())
        m.validate_result('policy-startup-history', fixture() + 'DEVICE_FIXTURE_CLEANUP pass\n', complete=True)
        for tail in ('', 'DEVICE_FIXTURE_CLEANUP fail\n', 'DEVICE_FIXTURE_CLEANUP pass\n' * 2):
            with self.assertRaises(ValueError):
                m.validate_result('policy-startup-history', fixture() + tail, complete=True)
        _, command = m.suite_command('policy-startup-history', artifact_digest='a' * 64)
        self.assertIn('HORVIUM_POLICY_ROOT_HISTORY_VM=1', command)
        self.assertIn('HORVIUM_CLOSED_STARTUP_OWNER_VM=1', command)
        for digest in (None, '', 'a' * 63):
            with self.assertRaises(ValueError):
                m.suite_command('policy-startup-history', artifact_digest=digest)

    def test_script_retains_bounds_and_guards(self):
        text = (Path(__file__).parents[1] / 'bsd-policy-startup-history-prebuilt.sh').read_text()
        for value in ('-test.timeout=100m', '-test.failfast', '-test.count=1', 'HORVIUM_POLICY_ROOT_HISTORY_VM', 'HORVIUM_CLOSED_STARTUP_OWNER_VM', 'HORVIUM_POLICY_FACTS_VM', 'HORVIUM_NATIVE_VM', '/sbin/sha256 -q', '[ ! -L "$binary" ]'):
            self.assertIn(value, text)
