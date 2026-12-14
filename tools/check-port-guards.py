#!/usr/bin/env python3
# SPDX-License-Identifier: BSD-3-Clause
"""Compare the scripts in a FreeBSD package's +MANIFEST with the port."""
import json
from pathlib import Path
import sys


def main():
    port = Path(__file__).resolve().parents[1] / 'packaging/ports/horvium'
    expected = {key: (port / ('pkg-' + key)).read_text()
                for key in ('pre-install', 'pre-deinstall')}
    manifest = json.load(sys.stdin)
    # pkg 2.8.4 drops the final LF in +MANIFEST. Preserve every other byte.
    scripts = manifest.get('scripts')
    if (not isinstance(scripts, dict) or scripts.keys() != expected.keys()
            or any(scripts[k] not in (v, v.removesuffix('\n')) for k, v in expected.items())):
        sys.exit('Package scripts differ from the reviewed install and removal guards')


if __name__ == '__main__':
    main()
