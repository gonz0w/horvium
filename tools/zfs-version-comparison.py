#!/usr/bin/env python3
# SPDX-License-Identifier: BSD-3-Clause
"""Compare installed and private version commands in two disposable ZFS guests."""
import argparse
import importlib.util
import json
import os
from pathlib import Path
import re
import signal
import stat
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
TOOLS = ROOT / 'tools'


def load(name):
    spec = importlib.util.spec_from_file_location(name.replace('-', '_'), TOOLS / (name + '.py'))
    result = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(result)
    return result


def compare(run_arm):
    """Never start a candidate after an incomplete or failed reference."""
    records = []
    local = load('local-qualification')
    for arm in ('reference', 'candidate'):
        record = run_arm(arm)
        if (not local.zfs_diagnostic_complete(record)
                or record.get('arm') != arm or record.get('diagnostic_complete') is not True
                or not re.fullmatch('[a-f0-9]{40}', record.get('source_commit', ''))
                or not re.fullmatch('[a-f0-9]{64}', record.get('prebuilt', {}).get('sha256', ''))
                or not isinstance(record.get('directory'), str)):
            raise ValueError('complete source-bound comparison arm required')
        if records and (record['source_commit'] != records[0]['source_commit']
                        or record['prebuilt'] != records[0]['prebuilt']
                        or record['directory'] == records[0]['directory']):
            raise ValueError('same source and executable in separate guests required')
        if records:
            for key in ('qemu_sha256', 'qemu_version', 'firmware_code_sha256', 'firmware_vars_sha256',
                        'image', 'cpu_model', 'cpu_count', 'memory_mib', 'accelerator', 'execution_mode'):
                if key not in record or record[key] != records[0].get(key):
                    raise ValueError('comparison runtime or guest profile changed')
            if record.get('started_at', '') <= records[0].get('completed_at', ''):
                raise ValueError('candidate guest must start after reference teardown')
        records.append(record)
    return records


def read_pair(directory):
    owned = load('owned-process')
    directory = owned.private_directory(directory)
    if directory.parent != ROOT / '.tools/lab-runs' or not directory.name.startswith('zfs-version-pair-'):
        raise ValueError('owned comparison directory required')
    path = directory / 'pair.json'
    info = path.lstat()
    if not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid() or info.st_mode & 0o077 or info.st_size > 65536:
        raise ValueError('private bounded comparison record required')
    record = json.loads(path.read_text())
    if (set(record) != {'schema', 'source_commit', 'prebuilt', 'reference', 'candidate'}
            or type(record['schema']) is not int or record['schema'] != 1
            or not re.fullmatch('[a-f0-9]{40}', record['source_commit'])):
        raise ValueError('invalid comparison record')
    for arm in ('reference', 'candidate'):
        expected = directory.parent / (directory.name + '-' + arm)
        if record[arm] != str(expected):
            raise ValueError('comparison child path changed')
    return record


def complete_arm(directory, pair, arm):
    local = load('local-qualification')
    result = json.loads((directory / 'result.json').read_text())
    if (not local.zfs_diagnostic_complete(result)
            or result.get('source_commit') != pair['source_commit']
            or result.get('prebuilt') != pair['prebuilt']
            or result.get('zfs_version_arm') != arm):
        raise ValueError(arm + ' comparison incomplete; inspect preserved private records')
    text = (directory / 'qualification.log').read_text()
    local.validate_result(local.ZFS_DIAGNOSTIC, text, complete=True, zfs_version_arm=arm)
    local.validate_prebuilt(text, pair['prebuilt']['sha256'], local.ZFS_DIAGNOSTIC)
    return result


def worker(pair_directory, directory):
    pair = read_pair(pair_directory)
    owned = load('owned-process')
    directory = owned.private_directory(directory)
    arms = [arm for arm in ('reference', 'candidate') if pair[arm] == str(directory)]
    if len(arms) != 1:
        raise ValueError('worker is outside the recorded comparison')
    arm = arms[0]
    if any(directory.iterdir()):
        raise ValueError('fresh empty comparison worker directory required')
    local = load('local-qualification')
    local.source_identity(pair['source_commit'])
    if arm == 'candidate':
        reference = complete_arm(Path(pair['reference']), pair, 'reference')
        if reference.get('diagnostic_complete') is not True:
            raise ValueError('completed reference required before candidate')
    artifact = pair_directory / local.PREBUILT[local.ZFS_DIAGNOSTIC][0]
    info = artifact.lstat()
    if (not stat.S_ISREG(info.st_mode) or info.st_uid != os.getuid() or info.st_mode & 0o022
            or load('review-plan').digest(artifact) != pair['prebuilt']['sha256']):
        raise ValueError('shared comparison executable changed')
    local.main([local.ZFS_DIAGNOSTIC, '15.1', '--run', '--owned-directory', str(directory)],
               zfs_version_arm=arm, zfs_version_prebuilt=(artifact, pair['prebuilt']))


def run_arm(pair_directory, arm):
    pair = read_pair(pair_directory)
    owned = load('owned-process')
    directory = owned.private_directory(Path(pair[arm]))
    process = owned.OwnedProcess(
        [sys.executable, str(Path(__file__).resolve()), '--run', '--owned-pair', str(pair_directory),
         '--owned-directory', str(directory)], native_fixture=directory)
    try:
        status = process.wait()
    finally:
        process.stop()
    if status or process.record().get('group_cleaned') is not True:
        raise ValueError(arm + ' worker or teardown failed; comparison stopped')
    result = complete_arm(directory, pair, arm)
    result.update(diagnostic_complete=True, arm=arm, directory=str(directory))
    owned.write_record(directory / 'result.json', result)
    return result


def controller(pair_directory):
    local, owned = load('local-qualification'), load('owned-process')
    pair_directory = owned.private_directory(pair_directory)
    runs = ROOT / '.tools/lab-runs'
    if pair_directory.parent != runs or not pair_directory.name.startswith('zfs-version-pair-') or any(pair_directory.iterdir()):
        raise ValueError('fresh private comparison directory required')
    source = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
    local.source_identity(source)
    result = dict(source_commit=source, diagnostic_complete=False, qualified=False, native_acceptance=False)
    def interrupted(_signum, _frame):
        raise InterruptedError('comparison interrupted')
    handlers = {signum: signal.signal(signum, interrupted) for signum in (signal.SIGTERM, signal.SIGINT)}
    try:
        build = local.build_native_binary(pair_directory, source, local.ZFS_DIAGNOSTIC)
        pair = dict(schema=1, source_commit=source, prebuilt=build)
        for arm in ('reference', 'candidate'):
            directory = runs / (pair_directory.name + '-' + arm)
            directory.mkdir(mode=0o700)
            pair[arm] = str(directory)
        owned.write_record(pair_directory / 'pair.json', pair)
        result['runs'] = compare(lambda arm: run_arm(pair_directory, arm))
        result['comparison_assertions'] = True
    except BaseException as error:
        result['failure'] = type(error).__name__ + ': ' + str(error)
        raise
    finally:
        local.cleanup_prebuilt(pair_directory)
        result['shared_artifact_removed'] = True
        owned.write_record(pair_directory / 'result.json', result)
        print('Comparison record: ' + str(pair_directory / 'result.json'), flush=True)
        for signum, handler in handlers.items():
            signal.signal(signum, handler)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--run', action='store_true')
    parser.add_argument('--owned-comparison', type=Path, help=argparse.SUPPRESS)
    parser.add_argument('--owned-pair', type=Path, help=argparse.SUPPRESS)
    parser.add_argument('--owned-directory', type=Path, help=argparse.SUPPRESS)
    args = parser.parse_args(argv)
    if any(key in os.environ for key in ('HORVIUM_ZFS_VERSION_ARM', 'HORVIUM_ZFS_VERSION_IDENTITY')):
        raise ValueError('inherited version selection refused')
    if args.owned_comparison is not None:
        if not args.run or args.owned_pair is not None or args.owned_directory is not None:
            raise ValueError('one private comparison controller required')
        return controller(args.owned_comparison)
    if args.owned_pair is not None or args.owned_directory is not None:
        if args.owned_pair is None or args.owned_directory is None or not args.run:
            raise ValueError('both private worker records required')
        return worker(args.owned_pair, args.owned_directory)
    if not args.run:
        print('ZFS version comparison: FreeBSD 15.1 amd64, one CPU, fresh reference then candidate guests. Add --run for an authorized attempt.')
        return
    subprocess.run([sys.executable, str(TOOLS / 'storage-preflight.py')], check=True)
    owned = load('owned-process')
    runs = ROOT / '.tools/lab-runs'
    runs.mkdir(parents=True, exist_ok=True)
    directory = Path(tempfile.mkdtemp(prefix='zfs-version-pair-', dir=runs))
    directory.chmod(0o700)
    process = owned.OwnedProcess([sys.executable, str(Path(__file__).resolve()),
                                  '--run', '--owned-comparison', str(directory)], native_fixture=directory,
                                  timeout=18600)
    try:
        status = process.wait()
    finally:
        process.stop()
    result = json.loads((directory / 'result.json').read_text())
    if (status or process.record().get('group_cleaned') is not True
            or result.get('supervisor_group_cleaned') is not True
            or result.get('supervisor_fixture_cleanup') is not True
            or result.get('comparison_assertions') is not True
            or result.get('shared_artifact_removed') is not True):
        raise ValueError('ZFS version comparison incomplete; inspect ' + str(directory / 'result.json'))
    pair = read_pair(directory)
    local = load('local-qualification')
    local.source_identity(pair['source_commit'])
    if (directory / local.PREBUILT[local.ZFS_DIAGNOSTIC][0]).exists():
        raise ValueError('shared comparison executable cleanup incomplete')
    result['runs'] = compare(lambda arm: complete_arm(Path(pair[arm]), pair, arm))
    result['diagnostic_complete'] = True
    owned.write_record(directory / 'result.json', result)
    print('ZFS version comparison complete with verified teardown; native acceptance false', flush=True)


if __name__ == '__main__':
    main()
