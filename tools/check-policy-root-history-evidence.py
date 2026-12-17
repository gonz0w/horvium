#!/usr/bin/env python3
# SPDX-License-Identifier: BSD-3-Clause
"""Require every retained-history refusal and independent native fact control."""
import importlib.util
from pathlib import Path
import re
import sys

CONTROLS = 'seed_closed metadata_review child_waited child_inventory both_leases native_reads policy_denied no_policy_calls registration_consumed exact_history catalog holds restart leases_released domain_teardown mounts_restored'.split()
CASES = [('Same', 'A', 'A:all', 'A:all'), ('Other', 'B', 'A:all', 'A:all'), ('Mixed', 'AB', 'B:all', 'A:all'), ('Completed', 'A', 'none', 'A:succeeded'), ('Cancelled', 'B', 'A:cancelled', 'none')]


def load(name):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(name + '.py'))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def validate(text):
    closed, facts = load('check-closed-startup-evidence'), load('check-policy-facts-evidence')
    found = closed.chunks(text)
    if re.findall(r'(?m)^POLICY_ROOT_HISTORY_PHASE ([^\n]+)$', text) != ['history begin timeout=100m', 'history done']:
        raise ValueError('normally completed bounded history phase required')
    _, start, tail = text.partition('POLICY_ROOT_HISTORY_PHASE history begin timeout=100m\n')
    body, end, _ = tail.partition('POLICY_ROOT_HISTORY_PHASE history done\n')
    if not start or not end or not body.endswith('\nPASS\n'):
        raise ValueError('incomplete history phase')
    parents = closed.chunks(body)
    wanted = [('TestNativePolicyHistory' + kind + case, kind, case, owners, legacy, prop)
              for kind in ('UFS', 'ZFS') for case, owners, legacy, prop in CASES]
    names = [row[0] for row in wanted]
    if ([n for n, _, _, _ in found] != names or [n for n, _, _, _ in parents] != names or
            re.findall(r'(?m)^=== RUN   (\S+)$', text) != names or
            re.findall(r'(?m)^PASS$', text) != ['PASS']):
        raise ValueError('ten original ordered completed parents required')
    for (_, row, _, _), (_, kind, case, owners, legacy, prop) in zip(parents, wanted):
        expected = f'{kind} {case} owners={owners} legacy={legacy} property={prop} ' + ' '.join(n + '=pass' for n in CONTROLS)
        if re.findall(r'(?m)^POLICY_ROOT_HISTORY_RESULT ([^\n]+)$', row) != [expected]:
            raise ValueError('exact case, history relation and successful controls required')
        closed.controls(row, 'POLICY_FACTS_CHILD_RESULT', facts.CHILD)
        closed.controls(row, 'POLICY_FACTS_PARENT_RESULT', facts.PARENT)
    for marker in ('POLICY_ROOT_HISTORY_RESULT ', 'POLICY_FACTS_CHILD_RESULT ', 'POLICY_FACTS_PARENT_RESULT '):
        if text.count(marker) != 10:
            raise ValueError('extra or misplaced history/fact results')


if __name__ == '__main__':
    validate(Path(sys.argv[1]).read_text())
