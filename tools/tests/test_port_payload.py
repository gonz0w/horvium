# SPDX-License-Identifier: BSD-3-Clause
"""Synthetic pkg and guest observations only. Never install or execute payloads."""
import hashlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tarfile
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]
PORT = ROOT / 'packaging/ports/horvium'
CHECK = ROOT / 'tools/check-port-guards.py'
BIN = '/usr/local/sbin/horvium'
DOC = '/usr/local/share/doc/horvium/'


def sha(data):
    return hashlib.sha256(data).hexdigest()


class PackagePayloadTests(unittest.TestCase):
    def audit(self, change='', release='15.1'):
        pins = dict(line.split('=\t') for line in (PORT / 'source.mk').read_text().splitlines())
        version = pins['DISTVERSION']
        source = {'source_commit': pins['HORVIUM_SOURCE_REV'], 'lab_version': version}
        if change == 'source':
            source['source_commit'] = '0' * 40
        payload = {BIN: b'fixture', DOC + 'PORT-SOURCE.json': json.dumps(source).encode()}
        for name in ('LICENSE', 'NOTICE.md', 'htmx-LICENSE.txt', 'xsys-LICENSE.txt'):
            payload[DOC + name] = name.encode()
        for name in ('BSD0CLAUSE', 'BSD3CLAUSE', 'LICENSE', 'catalog.mk'):
            payload[f'/usr/local/share/licenses/horvium-{version}/' + name] = name.encode()
        for path, name in [('etc/horvium.json.sample', 'horvium.json.sample'),
                           ('etc/rc.d/horvium', 'horvium.in'), ('etc/rc.d/horvium_helper', 'horvium_helper.in'),
                           ('libexec/horvium/rc.subr', 'horvium_rc.subr.in'),
                           ('share/doc/horvium/package-lifecycle.md', 'package-lifecycle.md')]:
            payload['/usr/local/' + path] = (PORT / 'files' / name).read_bytes().replace(b'%%PREFIX%%', b'/usr/local')
        if change == 'extra':
            payload['/usr/local/etc/horvium.json'] = b'unexpected'
        if change == 'missing':
            del payload[DOC + 'NOTICE.md']
        if change == 'modified script':
            payload['/usr/local/etc/rc.d/horvium'] += b'# changed'
        major = release.split('.')[0]
        compact = dict(name='horvium', origin='sysutils/horvium', version=version, prefix='/usr/local',
                       abi=f'FreeBSD:{major}:amd64', arch=f'freebsd:{major}:x86:64',
                       licenses=['BSD0CLAUSE', 'BSD3CLAUSE'], licenselogic='and',
                       flatsize=sum(map(len, payload.values())))
        if change == 'dependency':
            compact['deps'] = {'go': {}}
        if change == 'unexpected hooks':
            compact['lua_scripts'] = {'post-install': ['unexpected']}
        if change == 'abi':
            compact['abi'] = 'FreeBSD:15:arm64'
        if change == 'version':
            compact['version'] = '0'
        hooks = {k: (PORT / ('pkg-' + k)).read_text().removesuffix('\n') for k in ('pre-install', 'pre-deinstall')}
        if change == 'guard':
            hooks['pre-deinstall'] = 'exit 0'
        files, stage = {}, []
        for path, data in sorted(payload.items()):
            mode = '0555' if path == BIN or '/rc.d/' in path or path.endswith('/rc.subr') else '0644'
            files[path] = dict(uname='root', gname='wheel', perm=mode, sum='2$' + 'a' * 103, mtime=0)
            stage.append(f'0:0:{mode[1:]} .{path}\nSHA256 (.{path}) = {sha(data)}\n')
        if change == 'manifest mode':
            files[BIN]['perm'] = '0755'
        if change == 'manifest owner':
            files[BIN]['uname'] = 'nobody'
        if change == 'stage duplicate':
            stage[-1] = stage[0]
        if change == 'stage mode':
            stage[0] = stage[0].replace('0:0:644', '0:0:666')
        if change == 'payload':
            payload[BIN] = b'changed'
        manifest = json.dumps(dict(compact, files=files, scripts=hooks)).encode()
        if change == 'duplicate key':
            manifest = b'{"scripts": {},' + manifest[1:]
        if change == 'compact':
            compact['version'] = 'unexpected'
        entries = [('+COMPACT_MANIFEST', json.dumps(compact).encode()), ('+MANIFEST', manifest), *payload.items()]
        if change == 'duplicate member':
            entries.append((BIN, payload[BIN]))
        with tempfile.TemporaryDirectory() as temp:
            package = Path(temp) / 'fixture.pkg'
            staged = Path(temp) / 'observations'
            staged.write_text(''.join(stage))
            with tarfile.open(package, 'w:zst') as archive:
                for path, data in entries:
                    member = tarfile.TarInfo(path)
                    member.uname, member.gname = 'root', 'wheel'
                    member.mode = int(files[path]['perm'], 8) if path in files else 0o644
                    member.size = len(data)
                    if path == BIN:
                        if change == 'symlink':
                            member.type, member.linkname, member.size = tarfile.SYMTYPE, '/other', 0
                        if change == 'archive mode':
                            member.mode = 0o755
                        if change == 'archive group':
                            member.gname = 'other'
                    archive.addfile(member, io.BytesIO(data))
            if change == 'bad compression':
                package.write_bytes(b'not a zstd stream')
            digest = '0' * 64 if change == 'digest' else sha(package.read_bytes())
            if change == 'guest manifest':
                manifest += b'\n'
            args = ['--package', str(package), '--sha256', digest, '--staged', str(staged), '--release', release]
            return subprocess.run([sys.executable, str(CHECK), *args], input=manifest, capture_output=True, timeout=8)

    def test_supported_profiles(self):
        for release in ('15.1', '14.5'):
            result = self.audit(release=release)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertIn(b'15 files', result.stdout)

    def test_mismatched_inputs_are_refused(self):
        for change in ('digest', 'guest manifest', 'source', 'abi', 'version', 'dependency', 'compact',
                       'extra', 'missing', 'duplicate key', 'duplicate member', 'payload', 'symlink',
                       'manifest mode', 'manifest owner', 'archive mode', 'archive group', 'modified script',
                       'stage duplicate', 'stage mode', 'guard'):
            with self.subTest(change=change):
                result = self.audit(change)
                self.assertEqual(result.returncode, 1, result.stderr)
                self.assertNotIn(b'Traceback', result.stderr)
                self.assertFalse(result.stdout)

    def test_unsupported_archive_is_a_clean_refusal(self):
        for change in ('bad compression', 'unexpected hooks'):
            with self.subTest(change=change):
                result = self.audit(change)
                self.assertEqual(result.returncode, 1)
                self.assertNotIn(b'Traceback', result.stderr)

    def test_partial_options_do_not_fall_back_to_scripts_only(self):
        hooks = {key: (PORT / ('pkg-' + key)).read_text() for key in ('pre-install', 'pre-deinstall')}
        result = subprocess.run([sys.executable, str(CHECK), '--release', '15.1'],
                                input=json.dumps({'scripts': hooks}), text=True, capture_output=True, timeout=5)
        self.assertEqual(result.returncode, 2)
