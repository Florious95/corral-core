#!/usr/bin/env python3
# coding: utf-8
"""Explicit, isolated tmux -C output-scope probe. Never run by validate.py.

@contract
@pre tmux exists and the project-local short private socket path is writable
@post attached-session and cross-session output observations are recorded
@err scope mismatch, socket self-check failure or command failure aborts visibly
@inv only the newly created and verified private tmux server may be stopped
"""
import errno
import json
import os
import socket
from pathlib import Path
import select
import subprocess
import time

ROOT = Path(__file__).resolve().parents[1]
PROJECT = next((p for p in ROOT.parents if (p / '.git').exists()), ROOT.parent)
SOCKET = PROJECT / '.team/s' / ('ctr-scope-' + str(os.getpid()) + '.sock')
REPORT = ROOT / 'examples/tmux-control-scope.json'


def main():
    if len(str(SOCKET).encode('utf-8')) >= 100:
        raise RuntimeError('private socket path too long; refusing any tmux operation')
    SOCKET.parent.mkdir(parents=True, exist_ok=True)
    if SOCKET.exists():
        raise RuntimeError('refusing existing socket')
    env = os.environ.copy()
    env.pop('TMUX', None)
    def tmux(*args):
        return subprocess.run(['tmux', '-S', str(SOCKET), *args], env=env,
                              capture_output=True, text=True, check=True).stdout
    process = None
    verified = False
    try:
        tmux('new-session', '-d', '-s', 'sol-alpha', '/bin/cat')
        actual = tmux('list-sessions', '-F', '#{socket_path}|#{session_name}').strip().splitlines()
        if actual != [str(SOCKET) + '|sol-alpha']:
            raise RuntimeError('private socket self-check failed; no further tmux commands allowed')
        verified = True
        tmux('new-session', '-d', '-s', 'sol-beta', '/bin/cat')
        process = subprocess.Popen(['tmux', '-S', str(SOCKET), '-C', 'attach-session', '-f',
                                    'ignore-size', '-t', 'sol-alpha'], env=env,
                                   stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
        def read_for(seconds):
            data = bytearray()
            deadline = time.monotonic() + seconds
            while time.monotonic() < deadline:
                ready, _, _ = select.select([process.stdout], [], [], max(0, deadline - time.monotonic()))
                if not ready:
                    break
                chunk = os.read(process.stdout.fileno(), 65536)
                if not chunk:
                    break
                data.extend(chunk)
                if len(data) > 1048576:
                    raise RuntimeError('probe output bound exceeded')
            return bytes(data).decode('utf-8', errors='strict')
        initial = read_for(.2)
        tmux('send-keys', '-t', 'sol-beta:0.0', '-l', 'SOL_BETA_OUTPUT_912')
        tmux('send-keys', '-t', 'sol-beta:0.0', 'Enter')
        other = read_for(.5)
        tmux('send-keys', '-t', 'sol-alpha:0.0', '-l', 'SOL_ALPHA_OUTPUT_412')
        tmux('send-keys', '-t', 'sol-alpha:0.0', 'Enter')
        attached = read_for(.5)
        result = {'scope': 'Isolated protocol behavior probe, not product/performance acceptance',
                  'tmux': subprocess.run(['tmux', '-V'], capture_output=True, text=True, check=True).stdout.strip(),
                  'socket_verified': True, 'attached_session': 'sol-alpha', 'other_session': 'sol-beta',
                  'control_flags': 'ignore-size', 'saw_other_session_output': 'SOL_BETA_OUTPUT_912' in other,
                  'saw_attached_session_output': 'SOL_ALPHA_OUTPUT_412' in attached,
                  'initial': initial, 'other_session_wire': other, 'attached_session_wire': attached}
    finally:
        if process is not None:
            process.terminate()
            try:
                process.wait(timeout=3)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()
        if verified:
            subprocess.run(['tmux', '-S', str(SOCKET), 'kill-server'], env=env, capture_output=True, check=True)
            # tmux may leave its Unix socket inode after the server exits.
            for attempt in range(20):
                with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as client:
                    code = client.connect_ex(str(SOCKET))
                if code in (errno.ECONNREFUSED, errno.ENOENT):
                    SOCKET.unlink(missing_ok=True)
                    break
                time.sleep(.05)
            else:
                raise RuntimeError('private probe server still listening after cleanup')
    result['cleanup'] = 'Only the verified private test server was stopped; no production socket or daemon accessed'
    REPORT.write_text(json.dumps(result, indent=2) + '\n', encoding='utf-8')
    if not result['saw_attached_session_output'] or result['saw_other_session_output']:
        raise RuntimeError('observed tmux scope differs from the recorded design assumption; inspect receipt')
    print(json.dumps({'status': 'PASS', 'report': str(REPORT.relative_to(ROOT)),
                      'saw_other_session_output': False, 'saw_attached_session_output': True}))


if __name__ == '__main__':
    main()
