# SPDX-License-Identifier: BSD-3-Clause
"""Retire an already-owned M5 package guest using its existing SSH and QEMU handles."""
import subprocess


def retire(ssh, guest, log, *, stage):
    """Log each observation. The caller owns fallback cleanup on any exception."""
    def remote(label, command, *, timeout=20, accepted=(0,)):
        print(f'{label} begin', file=log, flush=True)
        try:
            result = subprocess.run([*ssh, command], stdin=subprocess.DEVNULL,
                                    capture_output=True, text=True, timeout=timeout)
        except subprocess.TimeoutExpired as error:
            raise RuntimeError(f'{label} timed out after {timeout}s') from error
        print(f'{label} exit={result.returncode}', result.stdout, result.stderr,
              sep='\n', file=log, flush=True)
        if result.returncode not in accepted:
            raise RuntimeError(f'{label} failed with exit {result.returncode}')
        return result.stdout

    if stage:
        remote('jail removal', 'poudriere jail -d -j m5151', timeout=180)
    if remote('jail census', 'jls -d jid').strip():
        raise RuntimeError('jail census found active or dying jails')
    if stage:
        remote('scratch unmount', 'umount /lab160', timeout=60)
    else:
        remote('process census', 'pgrep -x horvium', accepted=(1,))

    output = remote('poweroff', 'echo requesting-poweroff && exec /sbin/shutdown -p now',
                    timeout=35, accepted=(0, 255))
    if 'requesting-poweroff' not in output.splitlines():
        raise RuntimeError('poweroff request was not observed in the guest')
    print('qemu waiting for exit', file=log, flush=True)
    try:
        status = guest.wait(timeout=90)
    except subprocess.TimeoutExpired as error:
        raise RuntimeError('qemu failed to exit within 90s') from error
    print(f'qemu exit={status}', file=log, flush=True)
    if status != 0:
        raise RuntimeError(f'qemu exited with status {status}')
