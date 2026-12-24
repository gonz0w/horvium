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
CPU_USAGE = 'POLICY_ROOT_LIFECYCLE_CPU '


def timing(mode):
    positions = {'versions': 1, 'geom': 2, 'mounts': 3, 'swap': 4,
                 'pools': 5, 'pool-guid': 6, 'topology-guid': 7,
                 'topology-path': 8}
    return dict(filesystem='zfs', mode=mode, status='recorded',
                backing_us=[[0] * 6 for _ in range(48)],
                version_us=[[count, 0, 0, 0, 0, 0, 0] for count in (24, 12, 72, 36)],
                stdout_us=[[count, 0, 0, 0, 0, 0] for count in (24, 12, 72, 36)],
                collections=[[i * 10, 2, 1, 1] for i in range(24)],
                probes={name: dict(count=192 if name in ('pool-guid', 'topology-guid', 'topology-path') else 48,
                                   sum=0, max=0, pos=[1, 1, pos])
                        for name, pos in positions.items()},
                last=dict(probe='topology-path', position=[24, 2, 17], us=0))


def cpu(mode, pool_count=4):
    counts = (24, 24, 24, 12, 12 * (4 + 3 * pool_count), 4, 28, 4, 28)
    return dict(filesystem='zfs', mode=mode,
                cpu_us=[[[count, 0, 0, 0] for count in counts] for _ in range(4)])


def encode(row):
    return json.dumps(row, separators=(',', ':'))


def fixture():
    text = full_fixture()
    ufs = re.search(r'(?ms)^=== RUN   TestNativeMultiplePolicyLifecycleUFS\n.*?^--- PASS: TestNativeMultiplePolicyLifecycleUFS \(1.0s\)\n', text)[0]
    text = text.replace(ufs, '').replace(CPU, CPU + MARKER, 1)
    for mode in ('first', 'restart'):
        stage = 'POLICY_ROOT_LIFECYCLE_STAGE ' + encode(stages(mode)[0])
        text = text.replace(stage, TIMING + encode(timing(mode)) + '\n' + CPU_USAGE + encode(cpu(mode)) + '\n' + stage, 1)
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
        row['collections'] = [[i * 50, 34, 17, 17] for i in range(24)]
        for value in row['probes'].values():
            value['max'] = 1
            value['sum'] = value['count']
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
                    text.replace(first + CPU_USAGE + encode(cpu('first')) + '\n' + first_stage, first_stage + first + CPU_USAGE + encode(cpu('first')) + '\n'),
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
        for key, value in (('count', 47), ('count', True), ('sum', -1),
                           ('max', 2), ('pos', [25, 1, 1]),
                           ('pos', [1, 3, 1]), ('pos', [1, 1, 2]),
                           ('pos', [1, 1, True])):
            bad = copy.deepcopy(source); bad['probes']['versions'][key] = value; bad_rows.append(bad)
        for key, value in (('count', 191), ('sum', 1001), ('pos', [1, 1, 7])):
            bad = copy.deepcopy(source); bad['probes']['pool-guid'][key] = value; bad_rows.append(bad)
        bad = copy.deepcopy(source); del bad['probes']['versions']; bad_rows.append(bad)
        bad = copy.deepcopy(source); bad['probes']['private'] = bad['probes']['versions']; bad_rows.append(bad)
        bad = copy.deepcopy(source)
        for values in bad['probes'].values():
            values['total_us'] = values.pop('sum')
            values['max_us'] = values.pop('max')
            values['position'] = values.pop('pos')
        bad_rows.append(bad)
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
        self.row['probes']['versions'].update(sum=96, max=2)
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


class ZFSStdoutTimingEvidence(unittest.TestCase):
    validate = ZFSVersionTimingEvidence.validate

    def setUp(self):
        ZFSVersionTimingEvidence.setUp(self)
        self.row['stdout_us'] = [[24, -120, -24, 0, -4, -1],
                                 [12, -12, 12, 12, 0, 1],
                                 [72, -360, 72, 72, -2, 1],
                                 [36, -36, 0, 0, -1, 0]]

    def test_signed_stdout_offsets_and_complete_pairs_are_required(self):
        self.assertEqual(len(self.validate(self.row)), 20)
        missing = dict(self.row); del missing['stdout_us']
        with self.assertRaises(ValueError):
            self.validate(missing)

    def test_stdout_shape_counts_and_integer_types_are_exact(self):
        for value in (None, {}, [], self.row['stdout_us'][:3], self.row['stdout_us'] + [[0] * 6]):
            row = copy.deepcopy(self.row); row['stdout_us'] = value
            with self.subTest(value=value), self.assertRaises(ValueError):
                self.validate(row)
        for index in range(4):
            for value in ([], [0] * 5, [0] * 7, {}):
                row = copy.deepcopy(self.row); row['stdout_us'][index] = value
                with self.subTest(index=index, value=value), self.assertRaises(ValueError):
                    self.validate(row)
            for column in range(6):
                for value in (True, '1', 1.5, None):
                    row = copy.deepcopy(self.row); row['stdout_us'][index][column] = value
                    with self.subTest(index=index, column=column, value=value), self.assertRaises(ValueError):
                        self.validate(row)
            for delta in (-1, 1):
                row = copy.deepcopy(self.row); row['stdout_us'][index][0] += delta
                with self.assertRaises(ValueError):
                    self.validate(row)
        row = copy.deepcopy(self.row); row['stdout_us'][0], row['stdout_us'][1] = row['stdout_us'][1], row['stdout_us'][0]
        with self.assertRaises(ValueError):
            self.validate(row)

    def test_first_data_precedes_eof_for_sums_and_last_call(self):
        for index in range(4):
            for first, eof in ((1, 2), (4, 5)):
                row = copy.deepcopy(self.row)
                row['stdout_us'][index][first] = row['stdout_us'][index][eof] + 1
                with self.subTest(index=index, first=first), self.assertRaises(ValueError):
                    self.validate(row)

    def test_signed_offsets_accept_exact_phase_bounds(self):
        for positive in (False, True):
            row = copy.deepcopy(self.row)
            for index, phases in enumerate(row['version_us']):
                count, launch, wait, cleanup, last_launch, last_wait, last_cleanup = phases
                total = cleanup + count if positive else -(launch + wait + 2 * count)
                last = last_cleanup + 1 if positive else -(last_launch + last_wait + 2)
                row['stdout_us'][index] = [count, total, total, count if positive else 0, last, last]
            with self.subTest(positive=positive):
                self.assertEqual(len(self.validate(row)), 20)

    def test_offsets_outside_phase_bounds_are_rejected(self):
        for index, phases in enumerate(self.row['version_us']):
            count, launch, wait, cleanup, last_launch, last_wait, last_cleanup = phases
            for total in (-(launch + wait + 2 * count) - 1, cleanup + count + 1):
                row = copy.deepcopy(self.row)
                row['stdout_us'][index] = [count, total, total, count if total > 0 else 0, 0, 1 if total > 0 else 0]
                with self.subTest(index=index, total=total), self.assertRaises(ValueError):
                    self.validate(row)
            for last in (-(last_launch + last_wait + 2) - 1, last_cleanup + 2):
                row = copy.deepcopy(self.row)
                row['stdout_us'][index][4:] = [last, last]
                with self.subTest(index=index, last=last), self.assertRaises(ValueError):
                    self.validate(row)

    def test_positive_eof_counts_agree_with_sums_and_last_call(self):
        for index, phases in enumerate(self.row['version_us']):
            count = phases[0]
            for value in (-1, count + 1):
                row = copy.deepcopy(self.row); row['stdout_us'][index][3] = value
                with self.assertRaises(ValueError):
                    self.validate(row)
            for values in ([count, 0, 1, 0, 0, 0], [count, 0, 0, count, 0, 1],
                           [count, 0, 0, 0, 0, 1], [count, 0, count, count, 0, 0]):
                row = copy.deepcopy(self.row); row['stdout_us'][index] = values
                with self.subTest(index=index, values=values), self.assertRaises(ValueError):
                    self.validate(row)


class ZFSCPUTimingEvidence(unittest.TestCase):
    def setUp(self):
        ZFSVersionTimingEvidence.setUp(self)
        self.row['backing_us'] = [[10, 4, 6, 10, 4, 6] for _ in range(48)]
        for name, values in self.row['probes'].items():
            if name != 'versions':
                values.update(sum=values['count'], max=1)
        self.scalar['elapsed_ns'] = 5000000
        self.cpu = cpu('first')
        for samples in self.cpu['cpu_us']:
            for sample, elapsed in zip(samples, (240, 96, 144, 24, 192, 4, 6, 4, 8)):
                sample[1:] = [elapsed, 7, 11]

    def text(self, row):
        text = fixture().replace(encode(timing('first')), encode(self.row), 1)
        text = text.replace(encode(stages('first')[0]), encode(self.scalar), 1)
        return text.replace(CPU_USAGE + encode(cpu('first')), CPU_USAGE + encode(row), 1)

    def validate(self, row):
        return self.reader.validate_zfs(self.text(row))

    def test_complete_cpu_samples_and_large_cpu_values_are_retained(self):
        self.assertEqual(len(self.validate(self.cpu)), 20)
        row = copy.deepcopy(self.cpu)
        row['cpu_us'][0][0][2:] = [(1 << 63) - 1, (1 << 63) - 1]
        self.assertEqual(len(self.validate(row)), 20)

    def test_cpu_other_system_count_tracks_the_observed_pool_count(self):
        row = timing('first')
        for name in ('pool-guid', 'topology-guid', 'topology-path'):
            row['probes'][name]['count'] = 96
        row['last']['position'] = [24, 2, 11]
        text = fixture().replace(encode(timing('first')), encode(row), 1)
        text = text.replace(CPU_USAGE + encode(cpu('first')), CPU_USAGE + encode(cpu('first', pool_count=2)), 1)
        self.assertEqual(len(self.reader.validate_zfs(text)), 20)
        with self.assertRaises(ValueError):
            self.reader.validate_zfs(text.replace(CPU_USAGE + encode(cpu('first', pool_count=2)), CPU_USAGE + encode(cpu('first')), 1))

    def test_cpu_lines_are_required_unique_ordered_and_bounded(self):
        text = self.text(self.cpu)
        line = CPU_USAGE + encode(self.cpu) + '\n'
        timing_line = TIMING + encode(self.row) + '\n'
        stage = 'POLICY_ROOT_LIFECYCLE_STAGE ' + encode(self.scalar) + '\n'
        for bad in (text.replace(line, ''), text + line,
                    text.replace(timing_line + line, line + timing_line),
                    text.replace(line + stage, stage + line),
                    text.replace(line, '').replace(CPU, CPU + line),
                    text.replace(line, line.rstrip() + ' ' * 2048 + '\n'),
                    text.replace(line, line.replace('{', '{"filesystem":"zfs",', 1)),
                    text.replace(CPU_USAGE + encode(cpu('restart')), line.rstrip())):
            with self.subTest(bad=bad[-80:]), self.assertRaises(ValueError):
                self.reader.validate_zfs(bad)

    def test_cpu_shape_and_original_cycle_are_exact(self):
        for key, value in (('filesystem', 'ufs'), ('mode', 'restart'), ('cpu_us', None),
                           ('cpu_us', []), ('cpu_us', self.cpu['cpu_us'][:3]),
                           ('cpu_us', self.cpu['cpu_us'] + [self.cpu['cpu_us'][0]])):
            row = copy.deepcopy(self.cpu); row[key] = value
            with self.subTest(key=key, value=value), self.assertRaises(ValueError):
                self.validate(row)
        row = copy.deepcopy(self.cpu); row['private'] = 'path'
        with self.assertRaises(ValueError):
            self.validate(row)
        for inspection in range(4):
            for value in (None, [], self.cpu['cpu_us'][inspection][:4], self.cpu['cpu_us'][inspection] + [[0] * 4]):
                row = copy.deepcopy(self.cpu); row['cpu_us'][inspection] = value
                with self.subTest(inspection=inspection, value=value), self.assertRaises(ValueError):
                    self.validate(row)

    def test_cpu_samples_require_counts_and_nonnegative_integer_fields(self):
        for inspection in range(4):
            for category in range(9):
                for value in (None, [], [0] * 3, [0] * 5, {}):
                    row = copy.deepcopy(self.cpu); row['cpu_us'][inspection][category] = value
                    with self.subTest(inspection=inspection, category=category), self.assertRaises(ValueError):
                        self.validate(row)
                for column in range(4):
                    for value in (-1, True, '1', 1.5, None):
                        row = copy.deepcopy(self.cpu); row['cpu_us'][inspection][category][column] = value
                        with self.subTest(inspection=inspection, category=category, column=column, value=value), self.assertRaises(ValueError):
                            self.validate(row)
                row = copy.deepcopy(self.cpu); row['cpu_us'][inspection][category][0] -= 1
                with self.assertRaises(ValueError):
                    self.validate(row)
                for column in (2, 3):
                    row = copy.deepcopy(self.cpu); row['cpu_us'][inspection][category][column] = 1 << 63
                    with self.assertRaises(ValueError):
                        self.validate(row)

    def test_cpu_elapsed_cannot_exceed_reader_or_collection_bounds(self):
        for inspection in range(4):
            for category in range(5):
                row = copy.deepcopy(self.cpu); row['cpu_us'][inspection][category][1] += 1
                with self.subTest(inspection=inspection, category=category), self.assertRaises(ValueError):
                    self.validate(row)
        row = copy.deepcopy(self.cpu)
        row['cpu_us'][0][4][1] = 277
        row['cpu_us'][1][4][1] = 107
        with self.assertRaises(ValueError):
            self.validate(row)

    def test_all_nine_categories_and_policy_gap_boundary_are_required(self):
        self.assertEqual(len(self.validate(self.cpu)), 20)
        for inspection in range(4):
            row = copy.deepcopy(self.cpu); row['cpu_us'][inspection] = row['cpu_us'][inspection][:5]
            with self.subTest(inspection=inspection), self.assertRaises(ValueError):
                self.validate(row)
            for category in range(5, 9):
                row = copy.deepcopy(self.cpu); row['cpu_us'][inspection][category][1] += 1
                with self.subTest(inspection=inspection, category=category), self.assertRaises(ValueError):
                    self.validate(row)

    def test_policy_gap_subtracts_first_policy_backing_reads(self):
        # Both raw gaps are 50 us. The two first-policy backing rows cost
        # 80 us, leaving 20 us plus the two endpoint rounding allowances.
        row = copy.deepcopy(self.cpu)
        for samples in row['cpu_us']:
            for sample in samples[5:]:
                sample[1] = 0
            samples[5][1] = 22
        self.assertEqual(len(self.validate(row)), 20)
        row['cpu_us'][0][5][1] = 23
        with self.assertRaises(ValueError):
            self.validate(row)

    def test_each_inspection_keeps_its_own_policy_gap(self):
        row = copy.deepcopy(self.cpu)
        row['cpu_us'][0][5][1] += 1
        row['cpu_us'][1][5][1] -= 1
        with self.assertRaises(ValueError):
            self.validate(row)

    def test_new_categories_allow_cpu_above_elapsed(self):
        row = copy.deepcopy(self.cpu)
        for samples in row['cpu_us']:
            for sample in samples[5:]:
                sample[2:] = [(1 << 63) - 1, (1 << 63) - 1]
        self.assertEqual(len(self.validate(row)), 20)
