# SPDX-License-Identifier: BSD-3-Clause
"""No guest, host process inspection or signals in these fixtures."""
import importlib.util
import io
from pathlib import Path
import subprocess
import unittest
from unittest.mock import Mock, patch


TOOLS = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location('teardown', TOOLS / 'm5_package_teardown.py')
teardown = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(teardown)


class PackageTeardownTests(unittest.TestCase):
    def exercise(self, stage=True, reply=None, guest_exit=0):
        self.commands = []
        self.log = io.StringIO()
        self.guest = Mock()
        self.guest.wait.return_value = guest_exit

        def run(argv, **kwargs):
            self.assertEqual(argv[:-1], ['mock-ssh', 'owned-guest'])
            cmd = argv[-1]
            self.commands.append(cmd)
            default = (1, '') if cmd == 'pgrep -x horvium' else (0, '')
            if 'shutdown' in cmd:
                default = (255, 'requesting-poweroff\n')
            rc, output = (reply or {}).get(cmd, default)
            return subprocess.CompletedProcess(argv, rc, output, '')

        with patch.object(teardown.subprocess, 'run', side_effect=run):
            teardown.retire(['mock-ssh', 'owned-guest'], self.guest, self.log, stage=stage)

    def test_stage_deletes_jail_then_checks_census_before_unmount(self):
        self.exercise()
        self.assertEqual(self.commands[:-1], ['poudriere jail -d -j m5151', 'jls -d jid',
                                               'umount /lab160'])
        self.guest.wait.assert_called_once_with(timeout=90)
        self.assertIn('qemu exit=0', self.log.getvalue())

    def test_failed_or_nonempty_census_stops_before_unmount(self):
        for rc, output in [(1, ''), (0, '27\n')]:
            with self.subTest(rc=rc), self.assertRaises(RuntimeError):
                self.exercise(reply={'jls -d jid': (rc, output)})
            self.assertEqual(self.commands[-1], 'jls -d jid')
            self.assertIn(f'census exit={rc}', self.log.getvalue())
            self.assertIn(output.strip(), self.log.getvalue())

    def test_failed_unmount_is_identified_and_stops_poweroff(self):
        with self.assertRaisesRegex(RuntimeError, 'unmount'):
            self.exercise(reply={'umount /lab160': (1, 'busy')})
        self.assertEqual(self.commands[-1], 'umount /lab160')
        self.guest.wait.assert_not_called()

    def test_install_requires_no_process_and_skips_stage_resources(self):
        self.exercise(stage=False)
        self.assertEqual(self.commands[:-1], ['jls -d jid', 'pgrep -x horvium'])
        for rc in [0, 2]:
            with self.subTest(rc=rc), self.assertRaises(RuntimeError):
                self.exercise(stage=False, reply={'pgrep -x horvium': (rc, '')})
            self.assertEqual(self.commands[-1], 'pgrep -x horvium')

    def test_ssh_disconnect_alone_cannot_qualify_poweroff(self):
        self.exercise()
        with self.assertRaisesRegex(RuntimeError, 'poweroff'):
            self.exercise(reply={self.commands[-1]: (255, '')})
        with self.assertRaisesRegex(RuntimeError, 'qemu'):
            self.exercise(guest_exit=-15)
