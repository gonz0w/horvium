# SPDX-License-Identifier: BSD-3-Clause
"""Synthetic ZFS diagnostic reader coverage, never native proof."""
import copy
import json
import re
import unittest

from test_closed_startup_evidence import module
from test_policy_root_lifecycle_evidence import fixture as full_fixture, stages

MARKER = 'POLICY_ROOT_LIFECYCLE_ZFS_DIAGNOSTIC native_acceptance=false\n'
CPU = 'POLICY_ROOT_LIFECYCLE_CPU_PROFILE cpu_count=1\n'
TIMING = 'POLICY_ROOT_LIFECYCLE_TIMING '


def timing(mode):
    positions = {'versions': 1, 'geom': 2, 'mounts': 3, 'swap': 4,
                 'pools': 5, 'pool-guid': 6, 'topology-guid': 7,
                 'topology-path': 8}
    return dict(filesystem='zfs', mode=mode, status='recorded',
                backing_us=[[0] * 6 for _ in range(48)],
                version_us=[[count, 0, 0, 0, 0, 0, 0] for count in (24, 12, 72, 36)],
                collections=[[i * 10, 2, 1, 1] for i in range(24)],
                probes={name: dict(count=192 if name in ('pool-guid', 'topology-guid', 'topology-path') else 48,
                                   total_us=0, max_us=0, position=[1, 1, pos])
                        for name, pos in positions.items()},
                last=dict(probe='topology-path', position=[24, 2, 17], us=0))


def encode(row):
    return json.dumps(row, separators=(',', ':'))


def fixture():
    text = full_fixture()
    ufs = re.search(r'(?ms)^=== RUN   TestNativeMultiplePolicyLifecycleUFS\n.*?^--- PASS: TestNativeMultiplePolicyLifecycleUFS \(1.0s\)\n', text)[0]
    text = text.replace(ufs, '').replace(CPU, CPU + MARKER, 1)
    for mode in ('first', 'restart'):
        stage = 'POLICY_ROOT_LIFECYCLE_STAGE ' + encode(stages(mode)[0])
        text = text.replace(stage, TIMING + encode(timing(mode)) + '\n' + stage, 1)
    return text


class ZFSLifecycleEvidence(unittest.TestCase):
    def setUp(self):
        self.reader = module('check-policy-root-lifecycle-evidence')

    def test_complete_diagnostic_and_full_qualification_have_separate_scope(self):
        self.assertEqual(len(self.reader.validate_zfs(fixture())), 20)
        self.assertEqual(len(self.reader.validate(full_fixture())), 40)
        for text in (fixture(), full_fixture().replace(CPU, CPU + MARKER, 1),
                     full_fixture() + MARKER,
                     full_fixture() + 'POLICY_ZFS_DIAGNOSTIC_PREBUILT_SHA256 ' + 'a' * 64 + '\n'):
            with self.assertRaises(ValueError):
                self.reader.validate(text)
        with self.assertRaises(ValueError):
            self.reader.validate_zfs(full_fixture())

    def test_nonzero_timing_totals_are_retained(self):
        text = fixture()
        row = timing('first')
        row['backing_us'] = [[1] * 6 for _ in range(48)]
        row['collections'] = [[i * 36, 34, 17, 17] for i in range(24)]
        for value in row['probes'].values():
            value['max_us'] = 1
            value['total_us'] = value['count']
        row['last']['us'] = 1
        scalar = stages('first')[0]
        longer = dict(scalar, elapsed_ns=2000000)
        text = text.replace(encode(timing('first')), encode(row), 1)
        text = text.replace(encode(scalar), encode(longer), 1)
        self.assertEqual(len(self.reader.validate_zfs(text)), 20)
        encoded = encode(row)
        row['backing_us'][0][0] = 1000
        with self.assertRaises(ValueError):
            self.reader.validate_zfs(text.replace(encoded, encode(row), 1))

    def test_scope_marker_is_exact_unique_and_before_facts(self):
        text = fixture()
        for bad in (text.replace(MARKER, ''), text + MARKER,
                    text.replace(MARKER, '').replace('POLICY_ROOT_REVIEW_PHASE facts done', MARKER + 'POLICY_ROOT_REVIEW_PHASE facts done'),
                    text.replace('native_acceptance=false', 'native_acceptance=true'),
                    text.replace('native_acceptance=false', 'native_acceptance=false extra=true'),
                    text.replace(CPU + MARKER, MARKER + CPU),
                    text.replace(CPU + MARKER, CPU + '\n' + MARKER),
                    text.replace(CPU + MARKER, CPU + 'prefix' + CPU + MARKER),
                    text + 'POLICY_ROOT_LIFECYCLE_PREBUILT_SHA256 ' + 'a' * 64 + '\n'):
            with self.subTest(bad=bad[-100:]), self.assertRaises(ValueError):
                self.reader.validate_zfs(bad)

    def test_all_retained_parents_controls_phases_and_teardown_are_required(self):
        text = fixture()
        for name in ('TestNativeMultiplePolicyFacts', 'TestNativeMultiplePolicyReviewUFS',
                     'TestNativeMultiplePolicyReviewZFS', 'TestNativeMultiplePolicyLifecycleZFS'):
            block = re.search(r'(?ms)^=== RUN   ' + name + r'\n.*?^--- PASS: ' + name + r' \(1.0s\)\n', text)[0]
            for bad in (text.replace(block, ''), text + block,
                        text.replace('--- PASS: ' + name, '--- SKIP: ' + name),
                        text.replace('--- PASS: ' + name, '--- FAIL: ' + name)):
                with self.subTest(name=name), self.assertRaises(ValueError):
                    self.reader.validate_zfs(bad)
        controls = re.findall(r'(\S+=pass)', text)
        for control in set(controls):
            with self.subTest(control=control), self.assertRaises(ValueError):
                self.reader.validate_zfs(text.replace(control, control.replace('=pass', '=fail'), 1))
        for bad in (text.replace('review done', 'review failed'),
                    text.replace('lifecycle done', 'lifecycle failed'),
                    text.replace('timeout=44m', 'timeout=40m'),
                    text.replace('cpus=0', 'cpus=0,1'),
                    text.replace('domain_teardown=pass', ''),
                    text.replace('filesystems=pass directories=pass', 'filesystems=fail directories=pass'),
                    text.replace('parent_work_seconds=1200', 'parent_work_seconds=1080')):
            with self.assertRaises(ValueError):
                self.reader.validate_zfs(bad)

    def test_scalar_and_deadline_failures_are_rejected(self):
        text = fixture()
        row = encode(stages('restart')[0])
        for field, value in (('operation_error', 'deadline'), ('owner_present', False),
                             ('caller_error', 'cancelled'), ('deadline_unchanged', False),
                             ('elapsed_ns', 180000000001)):
            bad = dict(stages('restart')[0]); bad[field] = value
            with self.assertRaises(ValueError):
                self.reader.validate_zfs(text.replace(row, encode(bad), 1))
        with self.assertRaises(ValueError):
            self.reader.validate_zfs(text + 'POLICY_ROOT_LIFECYCLE_DEADLINE {"status":"complete"}\n')

    def test_timing_records_are_exact_ordered_and_bounded(self):
        text = fixture()
        first = TIMING + encode(timing('first')) + '\n'
        second = TIMING + encode(timing('restart')) + '\n'
        first_stage = 'POLICY_ROOT_LIFECYCLE_STAGE ' + encode(stages('first')[0]) + '\n'
        for bad in (text.replace(first, ''), text + first, text.replace(first, second),
                    text.replace(first + first_stage, first_stage + first),
                    text.replace(first, '').replace(CPU, CPU + first),
                    text.replace(first, first.rstrip() + ' ' * 4096 + '\n'),
                    text.replace(first, first.replace('{', '{"filesystem":"zfs",', 1)),
                    text.replace(first, first.replace('"recorded"', '"overflow"'))):
            with self.assertRaises(ValueError):
                self.reader.validate_zfs(bad)

    def test_backing_rows_and_system_collections_reject_partial_or_invalid_data(self):
        source = timing('first')
        bad_rows = []
        for key, value in (('filesystem', 'ufs'), ('mode', 'restart'), ('status', 'invalid'),
                           ('backing_us', [[0] * 6] * 47), ('backing_us', [[0] * 6] * 49),
                           ('collections', source['collections'][:-1])):
            bad = copy.deepcopy(source); bad[key] = value; bad_rows.append(bad)
        for value in (-1, True, '1', 1001):
            bad = copy.deepcopy(source); bad['backing_us'][0][0] = value; bad_rows.append(bad)
        for value in ([], [0] * 5, [0] * 7):
            bad = copy.deepcopy(source); bad['backing_us'][0] = value; bad_rows.append(bad)
        for value in ([0, -1, 0, 0], [0, 2, 1, -1], [0, 1, 1, 1], [True, 2, 1, 1],
                      [1001, 2, 1, 1], [0, 2, 1, 1, 0]):
            bad = copy.deepcopy(source); bad['collections'][1] = value; bad_rows.append(bad)
        bad = copy.deepcopy(source); bad['private'] = 'path'; bad_rows.append(bad)
        for bad in bad_rows:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                self.reader.validate_zfs(fixture().replace(encode(source), encode(bad), 1))

    def test_probe_counts_totals_maxima_and_positions_are_consistent(self):
        source = timing('first')
        bad_rows = []
        for key, value in (('count', 47), ('count', True), ('total_us', -1),
                           ('max_us', 2), ('position', [25, 1, 1]),
                           ('position', [1, 3, 1]), ('position', [1, 1, 2]),
                           ('position', [1, 1, True])):
            bad = copy.deepcopy(source); bad['probes']['versions'][key] = value; bad_rows.append(bad)
        for key, value in (('count', 191), ('total_us', 1001), ('position', [1, 1, 7])):
            bad = copy.deepcopy(source); bad['probes']['pool-guid'][key] = value; bad_rows.append(bad)
        bad = copy.deepcopy(source); del bad['probes']['versions']; bad_rows.append(bad)
        bad = copy.deepcopy(source); bad['probes']['private'] = bad['probes']['versions']; bad_rows.append(bad)
        for key, value in (('probe', 'versions'), ('position', [24, 2, 16]), ('us', 2), ('us', True)):
            bad = copy.deepcopy(source); bad['last'][key] = value; bad_rows.append(bad)
        for bad in bad_rows:
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                self.reader.validate_zfs(fixture().replace(encode(source), encode(bad), 1))


class ZFSVersionTimingEvidence(unittest.TestCase):
    def setUp(self):
        self.reader = module('check-policy-root-lifecycle-evidence')
        self.row = timing('first')
        self.row['backing_us'] = [[10, 0, 0, 10, 0, 0] for _ in range(48)]
        self.row['collections'] = [[i * 100, 50, 25, 25] for i in range(24)]
        self.row['probes']['versions'].update(total_us=96, max_us=2)
        self.row['version_us'] = [[24, 60, 120, 60, 2, 5, 3],
                                  [12, 6, 12, 6, 0, 1, 1],
                                  [72, 180, 360, 180, 2, 5, 3],
                                  [36, 18, 36, 18, 0, 1, 1]]
        self.scalar = dict(stages('first')[0], elapsed_ns=3000000)

    def validate(self, row):
        text = fixture().replace(encode(timing('first')), encode(row), 1)
        text = text.replace(encode(stages('first')[0]), encode(self.scalar), 1)
        return self.reader.validate_zfs(text)

    def test_version_phase_totals_accept_exact_reader_bounds(self):
        self.assertEqual(len(self.validate(self.row)), 20)
        missing = dict(self.row); del missing['version_us']
        with self.assertRaises(ValueError):
            self.validate(missing)

    def test_version_shape_counts_and_integer_types_are_required(self):
        for value in (None, {}, [], self.row['version_us'][:3], self.row['version_us'] + [[0] * 7]):
            row = copy.deepcopy(self.row); row['version_us'] = value
            with self.subTest(value=value), self.assertRaises(ValueError):
                self.validate(row)
        for index in range(4):
            for value in ([], [0] * 6, [0] * 8, {}):
                row = copy.deepcopy(self.row); row['version_us'][index] = value
                with self.subTest(index=index, value=value), self.assertRaises(ValueError):
                    self.validate(row)
            for column in range(7):
                for value in (-1, True, '1', 1.5):
                    row = copy.deepcopy(self.row); row['version_us'][index][column] = value
                    with self.subTest(index=index, column=column, value=value), self.assertRaises(ValueError):
                        self.validate(row)
            row = copy.deepcopy(self.row); row['version_us'][index][0] += 1
            with self.assertRaises(ValueError):
                self.validate(row)
        row = copy.deepcopy(self.row); row['version_us'][0], row['version_us'][1] = row['version_us'][1], row['version_us'][0]
        with self.assertRaises(ValueError):
            self.validate(row)

    def test_phase_totals_cannot_exceed_backing_or_combined_system_readers(self):
        for index in range(4):
            row = copy.deepcopy(self.row); row['version_us'][index][2] += 1
            with self.subTest(index=index), self.assertRaises(ValueError):
                self.validate(row)

    def test_last_phase_components_fit_totals_and_original_reader_time(self):
        for index in range(4):
            for phase in range(3):
                row = copy.deepcopy(self.row)
                row['version_us'][index][phase + 4] = row['version_us'][index][phase + 1] + 1
                with self.subTest(index=index, phase=phase), self.assertRaises(ValueError):
                    self.validate(row)
            row = copy.deepcopy(self.row)
            row['version_us'][index][4] += 1
            with self.subTest(index=index), self.assertRaises(ValueError):
                self.validate(row)
