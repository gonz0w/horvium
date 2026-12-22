#!/usr/bin/env python3
# SPDX-License-Identifier: BSD-3-Clause
"""Require every retained-history refusal and independent native fact control."""
import importlib.util
from pathlib import Path
import re
import sys

BEGIN = 'POLICY_ROOT_HISTORY_PHASE history begin timeout=100m'
DONE = 'POLICY_ROOT_HISTORY_PHASE history done'
CLEANUP = 'DEVICE_FIXTURE_CLEANUP pass'

CONTROLS = 'seed_closed metadata_review child_waited child_inventory both_leases native_reads policy_denied no_policy_calls registration_consumed exact_history catalog holds restart leases_released domain_teardown mounts_restored'.split()
CASES = [('Same', 'A', 'A:all', 'A:all'), ('Other', 'B', 'A:all', 'A:all'), ('Mixed', 'AB', 'B:all', 'A:all'), ('Completed', 'A', 'none', 'A:succeeded'), ('Cancelled', 'B', 'A:cancelled', 'none')]


def load(name):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(name + '.py'))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def validate(text, *, complete=None):
    """The runner checks guest and completed logs separately. Standalone reads accept either."""
    if len(text) > 2 << 20:
        raise ValueError('oversized history evidence')
    lines = text.split('\n')
    try:
        start = lines.index(BEGIN)
    except ValueError:
        raise ValueError('missing bounded history phase') from None
    # The guest prints version and checksum metadata before starting the tests.
    for line in lines[:start]:
        if re.search(r'POLICY_ROOT_HISTORY_(?:PHASE|RESULT)|POLICY_FACTS_|DEVICE_FIXTURE_CLEANUP|'
                     r'^\s*(?:===|---|PASS|FAIL)', line):
            raise ValueError('unexpected test or cleanup evidence before history phase')

    # A complete log has exactly one extra line, appended by the host after
    # independent device teardown. Require the final newline in both forms.
    if complete is None:
        complete = text.endswith(CLEANUP + '\n')
    ending = ['PASS', DONE] + ([CLEANUP] if complete else []) + ['']
    if lines[-len(ending):] != ending:
        raise ValueError('invalid history phase completion or device cleanup')
    body = lines[start + 1:-len(ending)]
    closed, facts = load('check-closed-startup-evidence'), load('check-policy-facts-evidence')
    wanted = [('TestNativePolicyHistory' + kind + case, kind, case, owners, legacy, prop)
              for kind in ('UFS', 'ZFS') for case, owners, legacy, prop in CASES]
    if len(body) != 5 * len(wanted):
        raise ValueError('ten original ordered completed parents required')
    for index, (name, kind, case, owners, legacy, prop) in enumerate(wanted):
        run, child, parent, history, passed = body[index * 5:index * 5 + 5]
        if run != '=== RUN   ' + name or not re.fullmatch(rf'--- PASS: {name} \([0-9]+(?:\.[0-9]+)?s\)', passed):
            raise ValueError('invalid history parent or completion for ' + name)
        for line, marker, controls in ((child, 'POLICY_FACTS_CHILD_RESULT', facts.CHILD),
                                       (parent, 'POLICY_FACTS_PARENT_RESULT', facts.PARENT)):
            # testing.T logs include the caller's file and line number.
            line = re.sub(r'^    execution_policy_history_fixture_test\.go:[1-9][0-9]*: ', '', line)
            if not line.startswith(marker + ' '):
                raise ValueError('missing or misplaced ' + marker + ' for ' + name)
            closed.controls(line, marker, controls)
        expected = f'{kind} {case} owners={owners} legacy={legacy} property={prop} ' + ' '.join(n + '=pass' for n in CONTROLS)
        if history != 'POLICY_ROOT_HISTORY_RESULT ' + expected:
            raise ValueError('exact case, history relation and successful controls required')


if __name__ == '__main__':
    validate(Path(sys.argv[1]).read_text())
