# SPDX-License-Identifier: BSD-3-Clause
"""Synthetic route and orchestration checks, never native evidence."""
import json
import hashlib
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

from test_closed_startup_evidence import module
from test_policy_zfs_lifecycle_evidence import fixture, TIMING


def routed(arm='reference'):
    text = fixture()
    for mode in ('first', 'restart'):
        start = text.index(TIMING + '{"filesystem":"zfs","mode":"' + mode + '"')
        line = ('ZFS_VERSION_ROUTE ' + mode + ' arm=' + arm + ';complete=1;counts=96,48,16,16;'
                'selected=176;launched=176;completed=176;error=none\n')
        text = text[:start] + line + text[start:]
    return text.replace('POLICY_ROOT_LIFECYCLE_DOMAIN_TEARDOWN zfs',
                        'ZFS_VERSION_FILES arm=' + arm + ' verified=true removed=true\n'
                        'POLICY_ROOT_LIFECYCLE_DOMAIN_TEARDOWN zfs')


def receipt(arm):
    return dict(suite='policy-startup-zfs', release='15.1', qualified=False, native_acceptance=False,
                guest_assertions=True, host_teardown=True, runtime_preserved=True, base_preserved=True,
                device_backings_preserved=True, device_fixture_teardown=True, supervisor_group_cleaned=True,
                supervisor_fixture_cleanup=True, zfs_version_arm=arm, arm=arm, directory=arm,
                source_commit='a' * 40, prebuilt={'sha256': 'b' * 64}, diagnostic_complete=True,
                qemu_sha256='c' * 64, qemu_version='synthetic qemu', firmware_code_sha256='d' * 64,
                firmware_vars_sha256='e' * 64, image={'synthetic': 'image'}, cpu_model='qemu64',
                cpu_count=1, memory_mib=6144, accelerator='tcg', execution_mode='host-cross-built',
                started_at='2026-12-26T01:00:00+00:00' if arm == 'reference' else '2026-12-26T03:00:00+00:00',
                completed_at='2026-12-26T02:00:00+00:00' if arm == 'reference' else '2026-12-26T04:00:00+00:00')


class ZFSVersionComparison(unittest.TestCase):
    def setUp(self):
        self.reader = module('check-zfs-version-route')
        self.runner = module('zfs-version-comparison')
        self.local = module('local-qualification')

    def test_ordered_complete_route_and_original_evidence_are_required(self):
        self.assertEqual(self.reader.validate(routed(), 'reference'), ['first', 'restart'])
        for old, new in [('arm=reference', 'arm=candidate'), ('complete=1', 'complete=0'),
                         ('counts=96,48,16,16', 'counts=96,48,16,15'), ('launched=176', 'launched=175'),
                         ('completed=176', 'completed=175'), ('error=none', 'error=wait'),
                         ('verified=true', 'verified=false'), ('removed=true', 'removed=false'),
                         ('ZFS_VERSION_ROUTE first', 'ZFS_VERSION_ROUTE restart')]:
            with self.subTest(old=old), self.assertRaises(ValueError):
                self.reader.validate(routed().replace(old, new, 1), 'reference')
        for prefix in ('ZFS_VERSION_ROUTE first ', 'ZFS_VERSION_ROUTE restart ', 'ZFS_VERSION_FILES '):
            line = next(line + '\n' for line in routed().splitlines() if line.startswith(prefix))
            for text in (routed().replace(line, ''), routed() + line,
                         line + routed().replace(line, ''), routed() + 'ZFS_VERSION_UNKNOWN x\n'):
                with self.subTest(prefix=prefix), self.assertRaises(ValueError):
                    self.reader.validate(text, 'reference')
        with self.assertRaises(ValueError):
            self.reader.validate(routed().replace('registered=pass', 'registered=fail'), 'reference')
        text = routed()
        cleanup = 'ZFS_VERSION_FILES arm=reference verified=true removed=true\n'
        text = text.replace(cleanup, '')
        final_stage = text.rfind('POLICY_ROOT_LIFECYCLE_STAGE ')
        with self.assertRaises(ValueError):
            self.reader.validate(text[:final_stage] + cleanup + text[final_stage:], 'reference')

    def test_ordinary_runner_cannot_accept_route_records_or_inherited_selection(self):
        with self.assertRaises(ValueError):
            self.local.validate_result('policy-startup-zfs', routed())
        with patch.dict(self.local.os.environ, {'HORVIUM_ZFS_VERSION_ARM': 'candidate'}), \
                patch.object(self.local.shutil, 'which') as prerequisite:
            with self.assertRaises(ValueError):
                self.local.main(['policy-startup-zfs', '15.1', '--run'])
            prerequisite.assert_not_called()

    def test_comparison_stops_before_candidate_on_any_reference_failure(self):
        for failed in (True, False):
            arm = Mock(side_effect=ValueError('reference failed')) if failed else Mock(return_value={'diagnostic_complete': False})
            with self.assertRaises(ValueError):
                self.runner.compare(arm)
            self.assertEqual(arm.call_args_list[0].args, ('reference',))
            self.assertEqual(arm.call_count, 1)

    def test_complete_pair_requires_same_source_and_binary_and_separate_guests(self):
        arms = Mock(side_effect=[receipt('reference'), receipt('candidate')])
        self.assertEqual(len(self.runner.compare(arms)), 2)
        for field, value in [('arm', 'reference'), ('source_commit', 'c' * 40),
                             ('prebuilt', {'sha256': 'c' * 64}), ('directory', 'reference'),
                             ('diagnostic_complete', False), ('image', {'other': 'image'}),
                             ('qemu_sha256', 'f' * 64), ('started_at', '2026-12-26T01:00:00+00:00')]:
            bad = receipt('candidate'); bad[field] = value
            with self.subTest(field=field), self.assertRaises(ValueError):
                self.runner.compare(Mock(side_effect=[receipt('reference'), bad]))

    def test_fixed_commands_and_shell_selection_are_isolated(self):
        base = self.local.suite_command('policy-startup-zfs', artifact_digest='a' * 64)[1]
        for arm in ('reference', 'candidate'):
            command = self.local.suite_command('policy-startup-zfs', artifact_digest='a' * 64, zfs_version_arm=arm)[1]
            self.assertEqual(command, base.removesuffix(' zfs-only') + ' zfs-version-' + arm)
        for arm in ('', 'invalid', 'candidate;false'):
            with self.assertRaises(ValueError):
                self.local.suite_command('policy-startup-zfs', artifact_digest='a' * 64, zfs_version_arm=arm)
        with self.assertRaises(ValueError):
            self.local.suite_command('policy-startup-lifecycle', artifact_digest='a' * 64, zfs_version_arm='candidate')

    def test_worker_denies_candidate_before_reference_completion(self):
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            (directory / 'candidate').mkdir()
            pair = dict(source_commit='a' * 40, reference=str(directory / 'reference'), candidate=str(directory / 'candidate'))
            owned = Mock(); owned.private_directory.side_effect = lambda path: path
            local = Mock()
            with patch.object(self.runner, 'read_pair', return_value=pair), \
                    patch.object(self.runner, 'load', side_effect=lambda name: owned if name == 'owned-process' else local), \
                    patch.object(self.runner, 'complete_arm', return_value={'diagnostic_complete': False}):
                with self.assertRaisesRegex(ValueError, 'completed reference'):
                    self.runner.worker(directory, directory / 'candidate')
                local.main.assert_not_called()

    def test_worker_supervisor_failure_stops_before_reading_complete_evidence(self):
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            for status, cleaned in ((1, True), (0, False)):
                owned = Mock(); owned.private_directory.side_effect = lambda path: path
                process = owned.OwnedProcess.return_value
                process.wait.return_value = status
                process.record.return_value = {'group_cleaned': cleaned}
                with patch.object(self.runner, 'read_pair', return_value={'reference': str(directory)}), \
                        patch.object(self.runner, 'load', return_value=owned), \
                        patch.object(self.runner, 'complete_arm') as complete:
                    with self.assertRaisesRegex(ValueError, 'comparison stopped'):
                        self.runner.run_arm(directory, 'reference')
                    process.stop.assert_called_once()
                    complete.assert_not_called()

    def test_receipt_requires_preservation_and_exact_source_binary_and_arm(self):
        pair = dict(source_commit='a' * 40, prebuilt={'sha256': 'b' * 64})
        good = receipt('reference')
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            text = ('POLICY_ZFS_DIAGNOSTIC_PREBUILT_SHA256 ' + 'b' * 64 + '\n' +
                    routed() + '\nDEVICE_FIXTURE_CLEANUP pass\n')
            (directory / 'qualification.log').write_text(text)
            (directory / 'result.json').write_text(json.dumps(good))
            self.assertEqual(self.runner.complete_arm(directory, pair, 'reference'), good)
            changes = [('source_commit', 'c' * 40), ('prebuilt', {'sha256': 'c' * 64}),
                       ('zfs_version_arm', 'candidate'), ('qualified', True), ('native_acceptance', True),
                       ('failure', 'deadline'), ('supervisor_group_cleaned', False),
                       ('device_fixture_teardown', False), ('host_teardown', False)]
            for key, value in changes:
                bad = dict(good); bad[key] = value
                (directory / 'result.json').write_text(json.dumps(bad))
                with self.subTest(key=key), self.assertRaises(ValueError):
                    self.runner.complete_arm(directory, pair, 'reference')
            (directory / 'result.json').write_text(json.dumps(good))
            for bad in (text.replace('b' * 64, 'c' * 64), text.removesuffix('DEVICE_FIXTURE_CLEANUP pass\n')):
                (directory / 'qualification.log').write_text(bad)
                with self.assertRaises(ValueError):
                    self.runner.complete_arm(directory, pair, 'reference')

    def test_private_pair_denies_links_and_unregistered_worker_paths(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name).resolve()
            directory = root / '.tools/lab-runs/zfs-version-pair-synthetic'
            directory.mkdir(parents=True, mode=0o700)
            pair = dict(schema=1, source_commit='a' * 40, prebuilt={'sha256': 'b' * 64},
                        reference=str(directory.parent / (directory.name + '-reference')),
                        candidate=str(directory.parent / (directory.name + '-candidate')))
            record = directory / 'pair.json'
            record.write_text(json.dumps(pair)); record.chmod(0o600)
            with patch.object(self.runner, 'ROOT', root):
                self.assertEqual(self.runner.read_pair(directory), pair)
                bad = dict(pair, candidate=str(root / 'other'))
                record.write_text(json.dumps(bad))
                with self.assertRaises(ValueError):
                    self.runner.read_pair(directory)
                record.unlink(); record.symlink_to(root / 'missing')
                with self.assertRaises(ValueError):
                    self.runner.read_pair(directory)

    def test_successful_supervised_arm_consumes_real_receipt_and_transcript(self):
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            good = receipt('reference'); good['diagnostic_complete'] = False
            pair = dict(source_commit=good['source_commit'], prebuilt=good['prebuilt'], reference=str(directory))
            owned = Mock(); owned.private_directory.side_effect = lambda path: path
            process = owned.OwnedProcess.return_value
            process.wait.return_value = 0; process.record.return_value = {'group_cleaned': True}
            (directory / 'result.json').write_text(json.dumps(good))
            (directory / 'qualification.log').write_text('POLICY_ZFS_DIAGNOSTIC_PREBUILT_SHA256 ' +
                'b' * 64 + '\n' + routed() + '\nDEVICE_FIXTURE_CLEANUP pass\n')
            original = self.runner.load
            with patch.object(self.runner, 'read_pair', return_value=pair), \
                    patch.object(self.runner, 'load', side_effect=lambda name: owned if name == 'owned-process' else original(name)):
                result = self.runner.run_arm(directory, 'reference')
            self.assertTrue(result['diagnostic_complete'])
            self.assertFalse(result['native_acceptance'])
            self.assertEqual(result['directory'], str(directory))
            self.assertEqual(owned.OwnedProcess.call_args.kwargs, {'native_fixture': directory})
            process.stop.assert_called_once()

    def test_completed_worker_directory_cannot_be_replayed(self):
        with tempfile.TemporaryDirectory() as name:
            directory = Path(name)
            (directory / 'result.json').write_text('{}')
            owned = Mock(); owned.private_directory.side_effect = lambda path: path
            local = Mock()
            with patch.object(self.runner, 'read_pair', return_value={'reference': str(directory), 'candidate': 'other'}), \
                    patch.object(self.runner, 'load', side_effect=lambda name: owned if name == 'owned-process' else local):
                with self.assertRaisesRegex(ValueError, 'fresh empty'):
                    self.runner.worker(directory, directory)
                local.main.assert_not_called()

    def test_controller_removes_shared_artifact_when_build_is_interrupted(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name).resolve()
            directory = root / '.tools/lab-runs/zfs-version-pair-synthetic'
            directory.mkdir(parents=True, mode=0o700)
            local = Mock(); local.ZFS_DIAGNOSTIC = 'policy-startup-zfs'
            binary = directory / 'policy-startup-lifecycle-native.test'
            def build(*args):
                binary.write_bytes(b'partial synthetic build')
                raise InterruptedError('synthetic interruption')
            local.build_native_binary.side_effect = build
            local.cleanup_prebuilt.side_effect = lambda path: binary.unlink(missing_ok=True)
            original = self.runner.load
            with patch.object(self.runner, 'ROOT', root), \
                    patch.object(self.runner, 'load', side_effect=lambda name: local if name == 'local-qualification' else original(name)), \
                    patch.object(self.runner.subprocess, 'check_output', return_value='a' * 40), patch('builtins.print'):
                with self.assertRaises(InterruptedError):
                    self.runner.controller(directory)
            self.assertFalse(binary.exists())
            result = json.loads((directory / 'result.json').read_text())
            self.assertFalse(result['diagnostic_complete'])
            self.assertTrue(result['shared_artifact_removed'])
            self.assertIn('synthetic interruption', result['failure'])

    def test_worker_uses_fixed_shared_binary_and_candidate_revalidates_reference(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name).resolve()
            directory = root / '.tools/lab-runs/zfs-version-pair-synthetic'
            directory.mkdir(parents=True, mode=0o700)
            binary = directory / 'policy-startup-lifecycle-native.test'
            binary.write_bytes(b'synthetic executable'); binary.chmod(0o700)
            digest = hashlib.sha256(binary.read_bytes()).hexdigest()
            pair = dict(schema=1, source_commit='a' * 40, prebuilt={'sha256': digest},
                        reference=str(directory.parent / (directory.name + '-reference')),
                        candidate=str(directory.parent / (directory.name + '-candidate')))
            (directory / 'pair.json').write_text(json.dumps(pair)); (directory / 'pair.json').chmod(0o600)
            for arm in ('reference', 'candidate'):
                Path(pair[arm]).mkdir(mode=0o700)
            local = self.local
            original = self.runner.load
            with patch.object(self.runner, 'ROOT', root), \
                    patch.object(self.runner, 'load', side_effect=lambda name: local if name == 'local-qualification' else original(name)), \
                    patch.object(local, 'source_identity'), patch.object(local, 'main') as main:
                self.runner.worker(directory, Path(pair['reference']))
                main.assert_called_once_with(['policy-startup-zfs', '15.1', '--run', '--owned-directory', pair['reference']],
                    zfs_version_arm='reference', zfs_version_prebuilt=(binary, pair['prebuilt']))
                reference = receipt('reference'); reference['prebuilt'] = pair['prebuilt']
                Path(pair['reference'], 'result.json').write_text(json.dumps(reference))
                Path(pair['reference'], 'qualification.log').write_text('POLICY_ZFS_DIAGNOSTIC_PREBUILT_SHA256 ' +
                    digest + '\n' + routed() + '\nDEVICE_FIXTURE_CLEANUP pass\n')
                main.reset_mock()
                self.runner.worker(directory, Path(pair['candidate']))
                self.assertEqual(main.call_args.kwargs['zfs_version_arm'], 'candidate')
                self.assertEqual(main.call_args.kwargs['zfs_version_prebuilt'], (binary, pair['prebuilt']))

    def test_successful_controller_builds_once_and_preserves_pair_receipts(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name).resolve()
            directory = root / '.tools/lab-runs/zfs-version-pair-synthetic'
            directory.mkdir(parents=True, mode=0o700)
            binary = directory / 'policy-startup-lifecycle-native.test'
            build = dict(source_commit='a' * 40, sha256='b' * 64)
            def synthetic_build(*args):
                binary.write_bytes(b'synthetic compiled bytes')
                return build
            attempted = []
            def synthetic_arm(pair_directory, arm):
                self.assertTrue(binary.exists())
                attempted.append(arm)
                result = receipt(arm)
                result['prebuilt'] = build
                result['directory'] = str(directory.parent / (directory.name + '-' + arm))
                Path(result['directory'], 'result.json').write_text(json.dumps(result))
                return result
            local = self.local
            original = self.runner.load
            with patch.object(self.runner, 'ROOT', root), \
                    patch.object(self.runner, 'load', side_effect=lambda name: local if name == 'local-qualification' else original(name)), \
                    patch.object(local, 'source_identity'), \
                    patch.object(local, 'build_native_binary', side_effect=synthetic_build) as compile_once, \
                    patch.object(self.runner, 'run_arm', side_effect=synthetic_arm), \
                    patch.object(self.runner.subprocess, 'check_output', return_value='a' * 40), patch('builtins.print'):
                self.runner.controller(directory)
            self.assertEqual(attempted, ['reference', 'candidate'])
            compile_once.assert_called_once()
            self.assertFalse(binary.exists())
            result = json.loads((directory / 'result.json').read_text())
            self.assertFalse(result['diagnostic_complete'])
            self.assertTrue(result['comparison_assertions'])
            self.assertEqual([record['arm'] for record in result['runs']], attempted)

    def test_hidden_workers_require_explicit_run_opt_in(self):
        for args in (['--owned-comparison', '/private/tmp/example'],
                     ['--owned-pair', '/private/tmp/pair', '--owned-directory', '/private/tmp/child']):
            with patch.object(self.runner, 'worker') as worker, patch.object(self.runner, 'controller') as controller:
                with self.assertRaises(ValueError):
                    self.runner.main(args)
                worker.assert_not_called(); controller.assert_not_called()
        with patch.object(self.runner, 'controller') as controller:
            self.runner.main(['--run', '--owned-comparison', '/private/tmp/example'])
            controller.assert_called_once_with(Path('/private/tmp/example'))

    def test_outer_supervisor_alone_publishes_completed_pair(self):
        with tempfile.TemporaryDirectory() as name:
            root = Path(name).resolve()
            owned = Mock()
            process = owned.OwnedProcess.return_value
            process.wait.return_value = 0; process.record.return_value = {'group_cleaned': True}
            state = {}
            def spawn(command, **kwargs):
                directory = kwargs['native_fixture']; state['directory'] = directory
                self.assertIn('--run', command)
                self.assertEqual(kwargs['timeout'], 18600)
                result = dict(diagnostic_complete=False, comparison_assertions=True, shared_artifact_removed=True,
                              supervisor_group_cleaned=True, supervisor_fixture_cleanup=True)
                (directory / 'result.json').write_text(json.dumps(result))
                return process
            owned.OwnedProcess.side_effect = spawn
            def publish(path, record):
                process.stop.assert_called_once()
                self.assertTrue(record['diagnostic_complete'])
                state['published'] = record
            owned.write_record.side_effect = publish
            original = self.runner.load
            local = self.local
            with patch.object(self.runner, 'ROOT', root), \
                    patch.object(self.runner, 'load', side_effect=lambda name: owned if name == 'owned-process' else local if name == 'local-qualification' else original(name)), \
                    patch.object(self.runner, 'read_pair', return_value=dict(source_commit='a' * 40, reference='reference', candidate='candidate')), \
                    patch.object(self.runner, 'complete_arm', side_effect=lambda directory, pair, arm: receipt(arm)), \
                    patch.object(local, 'source_identity'), patch.object(self.runner.subprocess, 'run'), patch('builtins.print'):
                self.runner.main(['--run'])
            self.assertEqual([record['arm'] for record in state['published']['runs']], ['reference', 'candidate'])


if __name__ == '__main__':
    unittest.main()
