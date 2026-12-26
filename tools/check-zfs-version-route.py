#!/usr/bin/env python3
# SPDX-License-Identifier: BSD-3-Clause
"""Require both startup routes and private-file cleanup in a ZFS diagnostic."""
import importlib.util
from pathlib import Path
import re


def validate(text, arm):
    if arm not in ('reference', 'candidate') or not isinstance(text, str) or len(text) > 4 << 20:
        raise ValueError('bounded ZFS route and fixed arm required')
    route = ';complete=1;counts=96,48,16,16;selected=176;launched=176;completed=176;error=none'
    expected = ['ZFS_VERSION_ROUTE ' + mode + ' arm=' + arm + route for mode in ('first', 'restart')]
    expected.append('ZFS_VERSION_FILES arm=' + arm + ' verified=true removed=true')
    lines = re.findall(r'(?m)^ZFS_VERSION_[^\n]*$', text)
    if lines != expected or text.count('ZFS_VERSION_') != 3:
        raise ValueError('two ordered complete routes and verified private cleanup required')
    parent = text.find('=== RUN   TestNativeMultiplePolicyLifecycleZFS\n')
    done = text.find('POLICY_ROOT_LIFECYCLE_DOMAIN_TEARDOWN zfs')
    if parent < 0 or done < 0:
        raise ValueError('ZFS lifecycle parent and teardown required')
    positions = [text.index(line + '\n') for line in expected]
    last_stage = text.rfind('POLICY_ROOT_LIFECYCLE_STAGE ')
    if not parent < positions[0] < positions[1] < last_stage < positions[2] < done:
        raise ValueError('route and file proof must remain inside the lifecycle parent')
    for index, mode in enumerate(('first', 'restart')):
        following = text[positions[index] + len(expected[index]) + 1:]
        if not following.startswith('POLICY_ROOT_LIFECYCLE_TIMING {"filesystem":"zfs","mode":"' + mode + '"'):
            raise ValueError('route must immediately precede its startup timing')
    spec = importlib.util.spec_from_file_location('zfs_lifecycle', Path(__file__).with_name('check-policy-root-lifecycle-evidence.py'))
    reader = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(reader)
    reader.validate_zfs(text)
    return ['first', 'restart']
