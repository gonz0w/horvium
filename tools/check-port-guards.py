#!/usr/bin/env python3
# SPDX-License-Identifier: BSD-3-Clause
"""Check reviewed pkg hooks, optionally reconciling the entire staged archive."""
import argparse
import hashlib
import io
import json
from pathlib import Path
import re
import sys
import tarfile

PORT = Path(__file__).resolve().parents[1] / 'packaging/ports/horvium'
PREFIX = '/usr/local'
DOC = PREFIX + '/share/doc/horvium/'
MIB = 1 << 20


def bounded(stream, limit):
    data = stream.read(limit + 1)
    if len(data) > limit:
        raise ValueError('package or evidence exceeds the private profile size limit')
    return data


def document(data):
    def unique(pairs):
        result = dict(pairs)
        if len(result) != len(pairs):
            raise ValueError('duplicate JSON key')
        return result

    value = json.loads(data.decode('utf-8'), object_pairs_hook=unique)
    if not isinstance(value, dict):
        raise ValueError('expected a JSON object')
    return value


def check_guards(manifest):
    expected = {key: (PORT / ('pkg-' + key)).read_text()
                for key in ('pre-install', 'pre-deinstall')}
    # pkg 2.8.4 drops the final LF in +MANIFEST. Preserve every other byte.
    scripts = manifest.get('scripts')
    if (not isinstance(scripts, dict) or scripts.keys() != expected.keys()
            or any(scripts[k] not in (v, v.removesuffix('\n')) for k, v in expected.items())):
        raise ValueError('Package scripts differ from the reviewed install and removal guards')


def profile(version):
    # Independent of the candidate plist. The Ports framework adds four license files.
    modes = {PREFIX + '/' + path: 0o555 for path in (
        'sbin/horvium', 'etc/rc.d/horvium', 'etc/rc.d/horvium_helper', 'libexec/horvium/rc.subr')}
    modes[PREFIX + '/etc/horvium.json.sample'] = 0o644
    for name in ('LICENSE', 'NOTICE.md', 'PORT-SOURCE.json', 'package-lifecycle.md',
                 'xsys-LICENSE.txt', 'htmx-LICENSE.txt'):
        modes[DOC + name] = 0o644
    for name in ('BSD0CLAUSE', 'BSD3CLAUSE', 'LICENSE', 'catalog.mk'):
        modes[f'{PREFIX}/share/licenses/horvium-{version}/{name}'] = 0o644
    return modes


def archive_files(package, digest, modes):
    from compression import zstd

    with package.open('rb') as stream:
        data = bounded(stream, 32 * MIB)
    if hashlib.sha256(data).hexdigest() != digest:
        raise ValueError('archive SHA-256 mismatch')
    try:
        with zstd.open(io.BytesIO(data), 'rb') as compressed:
            raw = bounded(compressed, 64 * MIB)
    except zstd.ZstdError as error:
        raise ValueError('invalid Zstandard package') from error
    expected = {'+COMPACT_MANIFEST': 0o644, '+MANIFEST': 0o644, **modes}
    files = {}
    with tarfile.open(fileobj=io.BytesIO(raw), mode='r:') as archive:
        for entry in archive:
            if entry.name not in expected or entry.name in files:
                raise ValueError('duplicate or unexpected archive entry')
            if (entry.type != tarfile.REGTYPE or entry.linkname or entry.issparse()
                    or (entry.uname, entry.gname) != ('root', 'wheel')
                    or entry.mode != expected[entry.name] or entry.size <= 0):
                raise ValueError('invalid archive file or metadata for ' + entry.name)
            files[entry.name] = archive.extractfile(entry).read()
        if len(raw) - archive.offset < 1024 or any(raw[archive.offset:]):
            raise ValueError('missing end blocks or additional archive data')
    if files.keys() != expected.keys():
        raise ValueError('missing package files or manifests')
    return files


def audit(args, original, manifest):
    pins = dict(line.split('=\t') for line in (PORT / 'source.mk').read_text().splitlines())
    version = pins['DISTVERSION']
    major = args.release.split('.')[0]
    identity = dict(name='horvium', origin='sysutils/horvium', version=version, prefix=PREFIX,
                    abi=f'FreeBSD:{major}:amd64', arch=f'freebsd:{major}:x86:64',
                    licenses=['BSD0CLAUSE', 'BSD3CLAUSE'], licenselogic='and')
    # Do not silently accept new hook or provisioning sections in both manifests.
    allowed = identity.keys() | {'comment', 'maintainer', 'www', 'flatsize', 'desc', 'categories',
                                 'annotations', 'files', 'scripts', 'messages', 'deps'}
    if manifest.keys() - allowed:
        raise ValueError('unsupported package manifest fields')
    if any(manifest.get(k) != v for k, v in identity.items()) or manifest.get('deps', {}) != {}:
        raise ValueError('unexpected package identity, licenses or runtime dependencies')
    modes = profile(version)
    payload = archive_files(args.package, args.sha256, modes)
    if payload.pop('+MANIFEST') != original:
        raise ValueError('archive manifest differs from the guest copy')
    compact = document(payload.pop('+COMPACT_MANIFEST'))
    if compact != {k: v for k, v in manifest.items() if k not in ('files', 'scripts')}:
        raise ValueError('compact manifest disagrees with full manifest')
    files = manifest.get('files')
    if not isinstance(files, dict) or files.keys() != modes.keys():
        raise ValueError('unexpected manifest inventory')
    if manifest.get('flatsize') != sum(map(len, payload.values())):
        raise ValueError('incorrect package payload size')
    observations = []
    for path, mode in sorted(modes.items()):
        info = files[path]
        if (not isinstance(info, dict) or info.get('uname') != 'root' or info.get('gname') != 'wheel'
                or info.get('perm') != f'{mode:04o}' or not isinstance(info.get('sum'), str)
                or not re.fullmatch(r'2\$[a-z0-9]{103}', info['sum'])):
            raise ValueError('invalid manifest metadata for ' + path)
        digest = hashlib.sha256(payload[path]).hexdigest()
        observations.append(f'0:0:{mode:o} .{path}\nSHA256 (.{path}) = {digest}\n')
    with args.staged.open('rb') as stream:
        if bounded(stream, MIB) != ''.join(observations).encode():
            raise ValueError('staged paths, ownership, modes or SHA-256 values differ')
    source = document(payload[DOC + 'PORT-SOURCE.json'])
    if source.get('source_commit') != pins['HORVIUM_SOURCE_REV'] or source.get('lab_version') != version:
        raise ValueError('wrong packaged application revision or version')
    for path, template in (('etc/rc.d/horvium', 'horvium.in'), ('etc/rc.d/horvium_helper', 'horvium_helper.in'),
                           ('libexec/horvium/rc.subr', 'horvium_rc.subr.in'),
                           ('etc/horvium.json.sample', 'horvium.json.sample'),
                           ('share/doc/horvium/package-lifecycle.md', 'package-lifecycle.md')):
        expected = (PORT / 'files' / template).read_bytes().replace(b'%%PREFIX%%', PREFIX.encode())
        if payload[PREFIX + '/' + path] != expected:
            raise ValueError('package differs from reviewed port file ' + template)
    print(f"Verified {len(payload)} files for {identity['abi']} package {version} SHA256 {args.sha256}")


def main():
    parser = argparse.ArgumentParser(description=__doc__, allow_abbrev=False)
    parser.add_argument('--package', type=Path)
    parser.add_argument('--sha256')
    parser.add_argument('--release', choices=('15.1', '14.5'))
    parser.add_argument('--staged', type=Path)
    args = parser.parse_args()
    if any(v is not None for v in vars(args).values()) and not all(vars(args).values()):
        parser.error('archive audit requires --package, --sha256, --release and --staged together')
    try:
        original = bounded(sys.stdin.buffer, MIB)
        manifest = document(original)
        check_guards(manifest)
        if args.package:
            audit(args, original, manifest)
    except (ValueError, OSError, EOFError, ImportError, tarfile.TarError, RecursionError) as error:
        sys.exit(f'Package check failed: {error}')


if __name__ == '__main__':
    main()
