# SPDX-License-Identifier: BSD-3-Clause
"""Portable differential runner checks using synthetic process and build results."""
import copy
import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import Mock, patch

ROOT = Path(__file__).resolve().parents[2]
SPEC = importlib.util.spec_from_file_location('version_tuple_runner', ROOT / 'tools/local-qualification.py')
SUITE = 'version-tuple'
ARTIFACT = 'a' * 64
REQUIRED = ('guest_assertions', 'host_teardown', 'runtime_preserved', 'base_preserved',
            'supervisor_group_cleaned', 'supervisor_fixture_cleanup')


def completed():
    return dict(suite=SUITE, release='15.1', cpu_count=1, execution_mode='host-cross-built',
                qualified=False, native_acceptance=False, diagnostic_complete=False,
                **dict.fromkeys(REQUIRED, True))


class VersionTupleRunner(unittest.TestCase):
    def setUp(self):
        self.m = importlib.util.module_from_spec(SPEC)
        SPEC.loader.exec_module(self.m)

    def test_registered_single_cpu_prebuilt_has_no_device_or_lifecycle_work(self):
        self.assertEqual(self.m.VERSION_TUPLE, SUITE)
        self.assertEqual(self.m.PREBUILT[SUITE][0], self.m.PREBUILT['what-differential'][0])
        self.assertEqual(self.m.cpu_count_for_suite(SUITE), 1)
        self.assertFalse(self.m.uses_device_fixture(SUITE))
        self.assertIsNone(self.m.lifecycle_budget_for_suite(SUITE))
        self.assertEqual(self.m.PREBUILT[SUITE], (
            'what-differential-native.test', './internal/host/freebsd',
            'VERSION_TUPLE_PREBUILT_SHA256', 'HORVIUM_VERSION_TUPLE_VM=1',
            'bsd-version-tuple-prebuilt.sh'))
        packages, command = self.m.suite_command(SUITE, artifact_digest=ARTIFACT)
        self.assertEqual(packages, '')
        self.assertEqual(command, 'env HORVIUM_NATIVE_VM=1 HORVIUM_VERSION_TUPLE_VM=1 '
                         'HORVIUM_TEST_BINARY_SHA256=' + ARTIFACT + ' sh tools/bsd-version-tuple-prebuilt.sh')
        self.m.validate_prebuilt('VERSION_TUPLE_PREBUILT_SHA256 ' + ARTIFACT + '\n', ARTIFACT, SUITE)

    def test_source_build_or_missing_checksum_cannot_select_another_command(self):
        for arguments in (dict(source_build=True, artifact_digest=ARTIFACT),
                          dict(artifact_digest=None), dict(artifact_digest='a' * 63),
                          dict(artifact_digest=ARTIFACT + ';false')):
            with self.subTest(arguments=arguments), self.assertRaises(ValueError):
                self.m.suite_command(SUITE, **arguments)

    def test_cli_denies_other_release_and_source_build_before_any_prerequisite(self):
        for arguments in ([SUITE, '14.5', '--run'], [SUITE, '15.1', '--source-build', '--run']):
            with patch.object(self.m.sys, 'argv', ['local-qualification.py', *arguments]), \
                    patch.object(self.m.shutil, 'which') as prerequisite:
                with self.assertRaisesRegex(ValueError, 'prebuilt FreeBSD 15.1'):
                    self.m.main()
                prerequisite.assert_not_called()

    def test_result_is_checked_by_the_differential_reader(self):
        reader = Mock()
        reader.validate.return_value = True
        with patch.object(self.m, 'load_tool', return_value=reader) as load:
            self.assertIs(self.m.validate_result(SUITE, 'bounded tuple transcript', complete=True), True)
        load.assert_called_once_with('check-version-tuple')
        reader.validate.assert_called_once_with('bounded tuple transcript')
        with patch.object(self.m, 'load_tool') as load:
            with self.assertRaises(ValueError):
                self.m.validate_result(SUITE, '--- FAIL: TestNativeVersionTuple (1s)\n')
            load.assert_not_called()

    def test_cross_build_retains_fixture_tag_and_exact_registered_artifact(self):
        plan = Mock()
        plan.go_environment.return_value = {'GOOS': 'freebsd', 'GOARCH': 'amd64'}
        plan.digest.return_value = ARTIFACT
        version = json.loads((ROOT / 'tools/go-pins.json').read_text())['version']
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            binary = directory / 'what-differential-native.test'
            binary.write_bytes(b'synthetic artifact')
            with patch.object(self.m, 'load_tool', return_value=plan), \
                    patch.object(self.m, 'source_identity') as identity, \
                    patch.object(self.m.subprocess, 'run') as run, \
                    patch.object(self.m.subprocess, 'check_output', return_value='go version ' + version + ' darwin/arm64'):
                result = self.m.build_native_binary(directory, 'b' * 40, SUITE)
            self.assertEqual(run.call_args.args[0][1:], ['test', '-c', '-trimpath',
                             '-tags=horvium_native_fixture', '-o', str(binary), './internal/host/freebsd'])
            self.assertEqual(identity.call_count, 2)
            self.assertEqual(result['target'], 'freebsd/amd64')
            self.assertEqual(result['sha256'], ARTIFACT)
            self.assertFalse(result['cgo_enabled'])

    def test_completion_requires_every_teardown_preservation_and_fixed_profile(self):
        self.assertTrue(self.m.version_tuple_complete(completed()))
        for name in REQUIRED:
            for value in (False, None, 1):
                record = completed(); record[name] = value
                with self.subTest(name=name, value=value):
                    self.assertFalse(self.m.version_tuple_complete(record))
        for name, value in [('suite', 'policy-startup-zfs'), ('release', '14.5'),
                            ('cpu_count', 2), ('cpu_count', True), ('execution_mode', 'guest-source-build'),
                            ('qualified', True), ('native_acceptance', True),
                            ('failure', ''), ('cleanup_failure', '')]:
            record = completed(); record[name] = value
            with self.subTest(name=name, value=value):
                self.assertFalse(self.m.version_tuple_complete(record))

    def run_controller(self, record, status=0, group_cleaned=True):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name)
            supervisor = Mock()
            process = supervisor.OwnedProcess.return_value
            process.wait.return_value = status
            process.record.return_value = dict(group_cleaned=group_cleaned)
            process.directory = root / 'supervisor'
            captured = []
            def spawn(*_args, native_fixture):
                (native_fixture / 'result.json').write_text(json.dumps(record))
                return process
            supervisor.OwnedProcess.side_effect = spawn
            supervisor.write_record.side_effect = lambda _path, value: captured.append(copy.deepcopy(value))
            vm = Mock()
            def load(name):
                return {'prepare-performance-vm': vm, 'owned-process': supervisor}[name]
            with patch.object(self.m, 'ROOT', root), patch.object(self.m, 'load_tool', side_effect=load), \
                    patch.object(self.m, 'firmware', return_value=(root / 'code', root / 'vars')), \
                    patch.object(self.m.platform, 'system', return_value='Darwin'), \
                    patch.object(self.m.shutil, 'which', return_value='/fixture/program'), \
                    patch.object(self.m.subprocess, 'check_output', side_effect=[b'', 'a' * 40]), \
                    patch.object(self.m.sys, 'argv', ['local-qualification.py', SUITE, '15.1', '--run']), \
                    patch('builtins.print'):
                try:
                    self.m.main()
                finally:
                    process.stop.assert_called_once()
            return captured

    def test_controller_completes_only_after_clean_supervisor_without_qualifying(self):
        records = self.run_controller(completed())
        self.assertEqual(len(records), 1)
        self.assertTrue(records[0]['diagnostic_complete'])
        self.assertIs(records[0]['qualified'], False)
        self.assertIs(records[0]['native_acceptance'], False)

    def test_controller_failure_or_unclean_supervisor_cannot_complete(self):
        for arguments in (dict(status=1), dict(group_cleaned=False)):
            with self.subTest(arguments=arguments), self.assertRaisesRegex(ValueError, 'tuple diagnostic incomplete'):
                self.run_controller(completed(), **arguments)
        for key in REQUIRED:
            record = completed(); record[key] = False
            with self.subTest(key=key), self.assertRaisesRegex(ValueError, 'tuple diagnostic incomplete'):
                self.run_controller(record)

    def test_other_diagnostic_receipts_cannot_complete_this_suite(self):
        for suite in ('what-differential', 'version-components', 'policy-startup-zfs', 'policy-startup-provenance'):
            record = completed(); record['suite'] = suite
            with self.subTest(suite=suite):
                self.assertFalse(self.m.version_tuple_complete(record))
            with self.subTest(controller=suite), self.assertRaisesRegex(ValueError, 'tuple diagnostic incomplete'):
                self.run_controller(record)
        self.assertFalse(self.m.version_components_complete(completed()))
        self.assertFalse(self.m.what_differential_complete(completed()))
        wrong_marker = 'WHAT_DIFFERENTIAL_PREBUILT_SHA256 ' + ARTIFACT + '\n'
        with self.assertRaises(ValueError):
            self.m.validate_prebuilt(wrong_marker, ARTIFACT, SUITE)

    def test_registered_artifact_is_removed_by_worker_and_supervisor_fallback(self):
        spec = importlib.util.spec_from_file_location('what_owned_process', ROOT / 'tools/owned-process.py')
        supervisor = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(supervisor)
        self.assertIn('what-differential-native.test', supervisor.NATIVE_PREBUILTS)
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            artifact = directory / 'what-differential-native.test'
            retained = directory / 'qualification.log'
            artifact.write_bytes(b'synthetic artifact')
            retained.write_text('keep evidence')
            self.m.cleanup_prebuilt(directory)
            self.assertFalse(artifact.exists())
            self.assertEqual(retained.read_text(), 'keep evidence')
