#!/usr/bin/env python3
# SPDX-License-Identifier: BSD-3-Clause
"""Both original lifecycles and every retained parent must complete normally."""
from pathlib import Path
import re
import json
import sys
import importlib.util

CHILD = set('cpu_affinity registered active_successor active_private_record current_boot leases_held nonjournal_unchanged original_observation observation_preserves_history copied_denied decoded_denied cancelled_no_effect closed_successor ledger_unchanged close_retains_leases retired_observation retired_finish release_once locks_released registration_consumed budget_profile startup_caller_budget'.split())
ROOT = {'seed_closed', 'domain_teardown', 'mounts_restored', 'parent_budget'}
for mode in ('first', 'restart'):
    ROOT.update(mode + '_' + name for name in CHILD | {'child_waited', 'child_inventory', 'exact_closed', 'ledger_preserved', 'leases_released'})


def load(name):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(name + '.py'))
    m = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(m)
    return m



STAGES = ('startup', 'observe', 'copied', 'copied-finish', 'decoded', 'decoded-finish', 'finish', 'retired-observe', 'retired-finish', 'registration-consumed')

def stage_observations(text):
    raw = re.findall(r'(?m)^POLICY_ROOT_LIFECYCLE_STAGE ([^\n]+)$', text)
    if len(raw) != 20 or text.count('POLICY_ROOT_LIFECYCLE_STAGE ') != 20:
        raise ValueError('twenty ordered original lifecycle scalars required')
    def unique(items):
        result = {}
        for k, v in items:
            if k in result:
                raise ValueError('duplicate scalar key')
            result[k] = v
        return result
    observations = []
    for data, (mode, stage) in zip(raw, ((mode, stage) for mode in ('first', 'restart') for stage in STAGES)):
        try:
            row = json.loads(data, object_pairs_hook=unique)
        except (json.JSONDecodeError, TypeError) as e:
            raise ValueError('invalid scalar JSON') from e
        names = {'mode', 'stage', 'elapsed_ns', 'budget_ns', 'deadline_ns', 'deadline_unchanged', 'operation_error', 'caller_error'}
        if stage == 'startup':
            names.add('owner_present')
        budget = (180 if stage == 'startup' else 90) * 1000000000
        operation = 'none' if stage in ('startup', 'observe', 'finish') else 'denied'
        if type(row) is not dict or set(row) != names or row['mode'] != mode or row['stage'] != stage:
            raise ValueError('exact ordered mode/stage scalar shape required')
        if any(type(row[k]) is not int for k in ('elapsed_ns', 'budget_ns', 'deadline_ns')) or not 0 < row['elapsed_ns'] <= budget or row['budget_ns'] != budget or row['deadline_ns'] != budget:
            raise ValueError('bounded original scalar deadline/time required')
        if row['deadline_unchanged'] is not True or row['caller_error'] != 'none' or row['operation_error'] != operation or (stage == 'startup' and row['owner_present'] is not True):
            raise ValueError('original successful/denied pre-cancel scalar results required')
        observations.append(row)
    return observations

ZFS_DIAGNOSTIC = 'POLICY_ROOT_LIFECYCLE_ZFS_DIAGNOSTIC'
TIMING = 'POLICY_ROOT_LIFECYCLE_TIMING '
CPU_USAGE = 'POLICY_ROOT_LIFECYCLE_CPU '


def unique_fields(items):
    result = {}
    for key, value in items:
        if key in result:
            raise ValueError('duplicate timing key')
        result[key] = value
    return result


def nonnegative_integer(value):
    return type(value) is int and value >= 0


def timing_observation(data, mode, startup):
    if len((TIMING + data).encode('utf-8')) > 4096:
        raise ValueError('bounded timing record required')
    try:
        row = json.loads(data, object_pairs_hook=unique_fields)
    except (json.JSONDecodeError, TypeError, RecursionError) as error:
        raise ValueError('invalid timing JSON') from error
    fields = {'filesystem', 'mode', 'status', 'backing_us', 'collections', 'probes', 'last', 'version_us', 'stdout_us'}
    if type(row) is not dict or set(row) != fields or row['filesystem'] != 'zfs' or row['mode'] != mode or row['status'] != 'recorded':
        raise ValueError('complete original ZFS timing shape required')
    elapsed = startup['elapsed_ns'] // 1000
    backing = row['backing_us']
    if type(backing) is not list or len(backing) != 48 or any(type(values) is not list or len(values) != 6 or any(not nonnegative_integer(value) for value in values) for values in backing):
        raise ValueError('both backing passes for all 48 collections required')
    collections = row['collections']
    if type(collections) is not list or len(collections) != 24:
        raise ValueError('all 24 system-use collections required')
    previous_end = 0
    for values in collections:
        if type(values) is not list or len(values) != 4 or any(not nonnegative_integer(value) for value in values):
            raise ValueError('complete bounded collection and pass times required')
        offset, duration, first, second = values
        if offset < previous_end or duration - first - second not in (0, 1):
            raise ValueError('ordered collection times with both passes required')
        previous_end = offset + duration
    collection_total = sum(values[1] for values in collections)
    if previous_end > elapsed or collection_total + sum(map(sum, backing)) > elapsed:
        raise ValueError('timings exceed original startup elapsed time')
    probes = row['probes']
    base = ('versions', 'geom', 'mounts', 'swap', 'pools')
    per_pool = ('pool-guid', 'topology-guid', 'topology-path')
    if type(probes) is not dict or set(probes) != set(base + per_pool):
        raise ValueError('fixed system-use probe classes required')
    pool_reads = probes['pool-guid']
    if type(pool_reads) is not dict or not nonnegative_integer(pool_reads.get('count')) or pool_reads['count'] < 96 or pool_reads['count'] % 48:
        raise ValueError('complete per-pool probe counts required')
    pool_count = pool_reads['count'] // 48
    reader_total = 0
    for name, values in probes.items():
        if type(values) is not dict or set(values) != {'count', 'sum', 'max', 'pos'} or any(not nonnegative_integer(values[key]) for key in ('count', 'sum', 'max')):
            raise ValueError('bounded probe count, total and maximum required')
        count = 48 if name in base else 48 * pool_count
        position = values['pos']
        if values['count'] != count or type(position) is not list or len(position) != 3 or any(type(value) is not int for value in position):
            raise ValueError('complete probe counts and original read positions required')
        collection, pass_number, read = position
        if not 1 <= collection <= 24 or not 1 <= pass_number <= 2:
            raise ValueError('original collection and pass position required')
        if name in base:
            valid_read = read == base.index(name) + 1
        else:
            valid_read = 6 <= read <= 5 + 3 * pool_count and (read - 6) % 3 == per_pool.index(name)
        maximum = values['max']
        if not valid_read or maximum > collections[collection - 1][pass_number + 1] or not maximum <= values['sum'] <= count * maximum:
            raise ValueError('probe maximum and cumulative times must agree')
        reader_total += values['sum']
    if reader_total > collection_total:
        raise ValueError('reader times exceed system-use collection time')
    last = row['last']
    if type(last) is not dict or set(last) != {'probe', 'position', 'us'} or last['probe'] != 'topology-path' or type(last['position']) is not list or any(type(value) is not int for value in last['position']) or last['position'] != [24, 2, 5 + 3 * pool_count] or not nonnegative_integer(last['us']) or last['us'] > min(probes['topology-path']['max'], collections[-1][3]):
        raise ValueError('last original successful read required')
    version_observations(row['version_us'], backing, probes['versions'])
    stdout_observations(row['stdout_us'], row['version_us'])
    return row


def version_observations(rows, backing, system_versions):
    # Review backing, review system, activation backing, activation system.
    # Each phase is floored per call before summation, so the phase sums
    # cannot exceed the enclosing rounded reader times.
    counts = (24, 12, 72, 36)
    if type(rows) is not list or len(rows) != len(counts):
        raise ValueError('all four version timing partitions required')
    for index, (values, count) in enumerate(zip(rows, counts)):
        if type(values) is not list or len(values) != 7 or any(not nonnegative_integer(value) for value in values) or values[0] != count:
            raise ValueError('complete version counts and phase times required')
        if any(last > total for last, total in zip(values[4:], values[1:4])):
            raise ValueError('last version phases exceed their cumulative totals')
        last_reader = backing[11 if index == 0 else 47][3] if index in (0, 2) else system_versions['max']
        if sum(values[4:]) > last_reader:
            raise ValueError('last version phases exceed the original reader')
    for index, values in ((0, backing[:12]), (2, backing[12:])):
        if sum(rows[index][1:4]) > sum(sum(value[::3]) for value in values):
            raise ValueError('version phases exceed their backing partition')
    if sum(rows[1][1:4]) + sum(rows[3][1:4]) > system_versions['sum']:
        raise ValueError('version phases exceed combined system version reads')


def stdout_observations(rows, phases):
    if type(rows) is not list or len(rows) != len(phases):
        raise ValueError('all four stdout timing partitions required')
    for values, phase in zip(rows, phases):
        if type(values) is not list or len(values) != 6 or any(type(value) is not int for value in values):
            raise ValueError('signed integer stdout offsets and paired counts required')
        count, first, eof, positive, last_first, last_eof = values
        if count != phase[0] or not 0 <= positive <= count:
            raise ValueError('every successful version call needs paired stdout events')
        if first > eof or last_first > last_eof:
            raise ValueError('first stdout data must precede clean EOF')
        # Event offsets truncate toward zero independently. Allow one
        # microsecond at each earlier phase boundary and at cleanup.
        lower = -(phase[1] + phase[2] + 2 * count)
        upper = phase[3] + count
        last_lower = -(phase[4] + phase[5] + 2)
        last_upper = phase[6] + 1
        if any(not lower <= offset <= upper for offset in (first, eof)) or any(not last_lower <= offset <= last_upper for offset in (last_first, last_eof)):
            raise ValueError('stdout offsets exceed their original command phases')
        # A positive EOF contributes at least one microsecond. Remaining
        # nonpositive events can contribute only to the negative side.
        if eof < positive - phase[1] - phase[2] - 2 * (count - positive) or eof > phase[3] + positive:
            raise ValueError('positive EOF count disagrees with cumulative offsets')
        if positive == 0 and eof > 0 or positive == count and eof < count or last_eof > 0 and positive == 0 or last_eof <= 0 and positive == count:
            raise ValueError('positive EOF count disagrees with observed events')


def cpu_observation(data, mode, timing):
    if len((CPU_USAGE + data).encode('utf-8')) > 2048:
        raise ValueError('bounded CPU record required')
    try:
        row = json.loads(data, object_pairs_hook=unique_fields)
    except (json.JSONDecodeError, TypeError, RecursionError) as error:
        raise ValueError('invalid CPU JSON') from error
    if type(row) is not dict or set(row) != {'filesystem', 'mode', 'cpu_us'} or row['filesystem'] != 'zfs' or row['mode'] != mode:
        raise ValueError('original ZFS cycle CPU shape required')
    inspections = row['cpu_us']
    if type(inspections) is not list or len(inspections) != 4:
        raise ValueError('CPU samples for all four inspections required')
    pool_count = timing['probes']['pool-guid']['count'] // 48
    counts = (24, 24, 24, 12, 12 * (4 + 3 * pool_count), 4, 28, 4, 28)
    for index, samples in enumerate(inspections):
        if type(samples) is not list or len(samples) != len(counts):
            raise ValueError('all nine command CPU categories required')
        for values, count in zip(samples, counts):
            if type(values) is not list or len(values) != 4 or any(not nonnegative_integer(value) for value in values) or values[0] != count or any(value > (1 << 63) - 1 for value in values[2:]):
                raise ValueError('complete paired CPU counts and int64 usage required')
        backing = timing['backing_us'][index * 12:(index + 1) * 12]
        for category in range(3):
            if samples[category][1] > sum(values[category] + values[category + 3] for values in backing):
                raise ValueError('CPU elapsed exceeds its backing reader category')
        collections = timing['collections'][index * 6:(index + 1) * 6]
        if samples[3][1] + samples[4][1] > sum(values[1] for values in collections):
            raise ValueError('CPU elapsed exceeds its system-use collections')
        # The first policy collects between system-use rows 2 and 3.
        # The next gap also contains that policy's two backing reads.
        policy_gap = (collections[2][0] - sum(collections[1][:2])
                      + collections[3][0] - sum(collections[2][:2])
                      - sum(map(sum, backing[4:6])))
        # Each gap can round down by less than one microsecond. The
        # subtracted backing durations are already floored individually.
        if sum(values[1] for values in samples[5:]) > policy_gap + 2:
            raise ValueError('CPU elapsed exceeds its property and provider gaps')
    if sum(samples[3][1] for samples in inspections) > timing['probes']['versions']['sum']:
        raise ValueError('CPU elapsed exceeds system version reader time')
    other = sum(values['sum'] for name, values in timing['probes'].items() if name != 'versions')
    if sum(samples[4][1] for samples in inspections) > other:
        raise ValueError('CPU elapsed exceeds other system-use reader time')
    return row


def zfs_timing_observations(text, scalars):
    records = re.findall(r'(?m)^POLICY_ROOT_LIFECYCLE_(TIMING|CPU|STAGE) ([^\n]+)$', text)
    expected = ['TIMING', 'CPU'] + ['STAGE'] * 10
    if [kind for kind, _ in records] != expected * 2 or text.count(TIMING) != 2 or text.count(CPU_USAGE) != 2:
        raise ValueError('one timing and CPU record before each complete cycle required')
    timings = []
    for cycle, mode in enumerate(('first', 'restart')):
        timing = timing_observation(records[cycle * 12][1], mode, scalars[cycle * 10])
        cpu_observation(records[cycle * 12 + 1][1], mode, timing)
        timings.append(timing)
    return timings


def validate(text):
    """Full qualification always requires both lifecycle filesystems."""
    return validate_lifecycles(text, zfs_diagnostic=False)


def validate_zfs(text):
    """Diagnostic completion preserves the open full qualification gate."""
    return validate_lifecycles(text, zfs_diagnostic=True)


def validate_lifecycles(text, zfs_diagnostic):
    if zfs_diagnostic:
        marker = ZFS_DIAGNOSTIC + ' native_acceptance=false\n'
        if text.count(ZFS_DIAGNOSTIC) != 1 or not re.search(r'(?m)^POLICY_ROOT_LIFECYCLE_CPU_PROFILE cpu_count=1\n' + re.escape(marker) + r'POLICY_ROOT_REVIEW_PHASE facts begin', text) or 'POLICY_ROOT_LIFECYCLE_PREBUILT_SHA256' in text:
            raise ValueError('explicit scoped ZFS diagnostic required before facts')
    elif ZFS_DIAGNOSTIC in text or 'POLICY_ZFS_DIAGNOSTIC_PREBUILT_SHA256' in text:
        raise ValueError('ZFS-only diagnostic cannot qualify the full lifecycle')
    if 'POLICY_ROOT_LIFECYCLE_DEADLINE' in text:
        raise ValueError('startup deadline diagnostics cannot qualify a lifecycle')
    closed, facts, review = load('check-closed-startup-evidence'), load('check-policy-facts-evidence'), load('check-policy-root-review-evidence')
    found = closed.chunks(text)
    if re.findall(r'(?m)^POLICY_ROOT_LIFECYCLE_CPU_PROFILE ([^\n]+)$', text) != ['cpu_count=1'] or text.index('POLICY_ROOT_LIFECYCLE_CPU_PROFILE ') > text.index('POLICY_ROOT_REVIEW_PHASE facts begin'):
        raise ValueError('verified serial guest CPU profile required before phases')
    phases = [('REVIEW', 'facts begin timeout=18m'), ('REVIEW', 'facts done'), ('REVIEW', 'review begin timeout=18m'), ('REVIEW', 'review done'), ('LIFECYCLE', 'lifecycle begin timeout=44m'), ('LIFECYCLE', 'lifecycle done')]
    if re.findall(r'(?m)^POLICY_ROOT_(REVIEW|LIFECYCLE)_PHASE ([^\n]+)$', text) != phases:
        raise ValueError('three normally completed bounded phases required')
    prefix, body = text.split('POLICY_ROOT_LIFECYCLE_PHASE lifecycle begin timeout=44m\n', 1)
    review.validate(prefix)
    body = body.split('POLICY_ROOT_LIFECYCLE_PHASE lifecycle done\n', 1)[0]
    if re.findall(r'(?m)^POLICY_ROOT_LIFECYCLE_AFFINITY ([^\n]+)$', body) != ['phase=lifecycle cpus=0'] or text.count('POLICY_ROOT_LIFECYCLE_AFFINITY ') != 1:
        raise ValueError('exact lifecycle CPU-affinity profile required inside its phase')
    if re.findall(r'(?m)^POLICY_ROOT_LIFECYCLE_BUDGET_PROFILE ([^\n]+)$', body) != ['caller_seconds=180 child_seconds=390 parent_work_seconds=1200 phase_minutes=44'] or text.count('POLICY_ROOT_LIFECYCLE_BUDGET_PROFILE ') != 1:
        raise ValueError('exact adopted lifecycle budget profile required inside its phase')
    parents = closed.chunks(body)
    wanted = ['TestNativeMultiplePolicyLifecycleZFS'] if zfs_diagnostic else ['TestNativeMultiplePolicyLifecycleUFS', 'TestNativeMultiplePolicyLifecycleZFS']
    if [n for n, _, _, _ in parents] != wanted or re.findall(r'(?m)^=== RUN   (\S+)$', body) != wanted or re.findall(r'(?m)^PASS$', body) != ['PASS']:
        raise ValueError('all scoped original lifecycle parents must complete normally')
    all_wanted = ['TestNativeMultiplePolicyFacts', 'TestNativeMultiplePolicyReviewUFS', 'TestNativeMultiplePolicyReviewZFS'] + wanted
    if [n for n, _, _, _ in found] != all_wanted or re.findall(r'(?m)^=== RUN   (\S+)$', text) != all_wanted or text.count('\nPASS\n') != 3:
        raise ValueError('extra/missing/misplaced parents or incomplete processes')
    observations = []
    for name, row, _, _ in parents:
        kind = 'UFS' if name.endswith('UFS') else 'ZFS'
        scalars = stage_observations(row)
        observations.extend(scalars)
        if zfs_diagnostic:
            zfs_timing_observations(row, scalars)
        closed.controls(row, 'POLICY_ROOT_LIFECYCLE_' + kind + '_RESULT', ROOT)
        closed.controls(row, 'POLICY_FACTS_CHILD_RESULT', facts.CHILD)
        closed.controls(row, 'POLICY_FACTS_PARENT_RESULT', facts.PARENT)
        if re.findall(r'POLICY_ROOT_LIFECYCLE_DOMAIN_TEARDOWN ([^\n]+)', row) != [kind.lower() + ' filesystems=pass directories=pass']:
            raise ValueError('independent lifecycle metadata teardown required')
    if text.count('POLICY_ROOT_LIFECYCLE_STAGE ') != 20 * len(wanted):
        raise ValueError('extra/missing scalar records outside parents')
    if zfs_diagnostic and (text.count(TIMING) != 2 or text.count(CPU_USAGE) != 2):
        raise ValueError('extra or missing timing or CPU records outside ZFS lifecycle')
    for marker, count in [('POLICY_FACTS_CHILD_RESULT ', 3 + len(wanted)), ('POLICY_FACTS_PARENT_RESULT ', 3 + len(wanted)), ('POLICY_ROOT_REVIEW_UFS_RESULT ', 1), ('POLICY_ROOT_REVIEW_ZFS_RESULT ', 1), ('POLICY_ROOT_REVIEW_DOMAIN_TEARDOWN ', 2), ('POLICY_ROOT_LIFECYCLE_UFS_RESULT ', 0 if zfs_diagnostic else 1), ('POLICY_ROOT_LIFECYCLE_ZFS_RESULT ', 1), ('POLICY_ROOT_LIFECYCLE_DOMAIN_TEARDOWN ', len(wanted))]:
        if text.count(marker) != count:
            raise ValueError('extra/missing controls or cleanup outside parents')

    return observations


if __name__ == '__main__':
    validate(Path(sys.argv[1]).read_text())
