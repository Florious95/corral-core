#!/usr/bin/env python3
# coding: utf-8
"""Check the Cursor blueprint and captured no-model protocol evidence.

@contract
@pre the blueprint and project-local evidence receipts exist
@post inventory coverage, probe assertions and evidence hashes are recorded
@err any failed assertion exits nonzero without claiming implementation acceptance
@inv no network, credentials, model calls, tmux or product code are executed
"""
import hashlib
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parent
EVIDENCE = ROOT / 'evidence/cursor'
REPORT = ROOT / 'CURSOR-GUI-ADAPTATION-VALIDATION.json'


def check(condition, message):
    if not condition:
        raise ValueError(message)


def load(name):
    return json.loads((EVIDENCE / name).read_text(encoding='utf-8'))


def main():
    spec = (ROOT / 'CURSOR-GUI-ADAPTATION-SPEC.md').read_text(encoding='utf-8')
    inventory = load('native-output-inventory.json')
    tools = next(m['native_tool_cases'] for m in inventory['modules'] if m['module'].endswith('/tool-call-presentation.ts'))
    check(len(tools) == 34 and len(set(tools)) == 34, 'native tool inventory changed')
    check(all(name in spec for name in tools), 'unmapped native tool branch')
    check(len(inventory['file_session_updates']) == 11, 'native update inventory changed')
    check(all(name in spec for name in inventory['file_session_updates']), 'unmapped native update')
    views = set(re.findall(r'^\| (V\d{2}) \|', spec, re.M))
    scenarios = set(re.findall(r'^\| (CUR-\d{2}) \|', spec, re.M))
    check(views == {'V%02d' % n for n in range(1, 41)}, 'expected exactly 40 traversal rows')
    check(scenarios == {'CUR-%02d' % n for n in range(1, 25)}, 'expected exactly 24 acceptance scenarios')
    direct = load('acp-live-probe.json')
    check(direct['initialized'] and not direct['model_prompt_sent'], 'direct ACP probe scope')
    check(direct['isolated_config_data_cache'] and direct['credential_environment_removed'], 'direct isolation')
    check([r['method'] for r in direct['stdin']] == ['initialize', 'session/new'], 'unexpected native request')
    frames = [json.loads(line) for line in direct['stdout'].splitlines() if line]
    check(len(frames) == 2 and frames[0]['id'] == 1 and frames[1]['id'] == 2, 'probe response association')
    result = frames[0]['result']
    check(result['protocolVersion'] == 1, 'unverified ACP version')
    caps = result['agentCapabilities']
    check(caps['loadSession'] and 'list' in caps['sessionCapabilities'], 'session capabilities')
    check(caps['promptCapabilities'] == {'audio': False, 'embeddedContext': False, 'image': True}, 'prompt capabilities')
    check(result['authMethods'][0]['id'] == 'cursor_login', 'auth method')
    check(frames[1]['error']['code'] == -32000, 'auth boundary not observed')
    raw = load('acp-tmux-raw-probe.json')
    check(raw['socket_verified'] and raw['initialize_succeeded'] and not raw['input_echo_present'], 'tmux raw ACP probe')
    check(raw['input_bytes'] > 4096 and raw['chunk_bytes'] == 256, 'large raw input was not exercised')
    check(raw['credentials_removed'] and raw['no_model_prompt'], 'tmux probe scope')
    check(raw['stderr_bytes'] == 0, 'unexpected stderr; inspect before accepting evidence')
    check(all(json.loads(line)['jsonrpc'] == '2.0' for line in raw['raw_stdout'].splitlines() if line), 'PTY output polluted')
    mechanism = load('mechanism-probes.json')
    by_name = {r['name']: r for r in mechanism}
    check(by_name['probe-mode-rpc']['exit_code'] == 1 and by_name['probe-mode-agent']['exit_code'] == 1, 'CLI mode distinction')
    check('Allowed choices are plan, ask' in (EVIDENCE / 'probe-mode-rpc.txt').read_text(), 'mode rejection receipt')
    check((EVIDENCE / 'agent-version.txt').read_text().strip() == inventory['version'] == direct['version'] == raw['version'], 'mixed CLI versions')
    details = load('cursor-acp-source-details.json')
    check(details['sha256'] == inventory['sha256'], 'mixed native source versions')
    permission = next(r['excerpt'] for r in details['matches'] if r['term'] == 'async requestPermission')
    check('if(!e.toolCallId)return{approved:!0}' in permission, 'permission limitation needs re-review')
    extensions = next(m['cursor_extension_literals'] for m in inventory['modules'] if m['module'].endswith('/types.ts'))
    check(len(extensions) == 6 and all(name in spec for name in extensions), 'unmapped Cursor extension')
    for filename in ('official-source-manifest.json', 'acp-source-manifest.json'):
        rows = load(filename)
        check(all(r.get('status') == 200 and len(r.get('sha256', '')) == 64 for r in rows), 'source retrieval receipt')
    load_ruling = load('session-load-identity-ruling.json')
    check(load_ruling['installed_cursor']['sha256'] == inventory['sha256'] and not load_ruling['installed_cursor']['echoes_session_id'], 'native load source version/echo rule')
    check(not load_ruling['native_authenticated_load_executed'] and load_ruling['model_prompts_executed'] == 0, 'load evidence must not claim authenticated runtime acceptance')
    identity_cases = load_ruling['cases']
    check(len(identity_cases) == 11 and all(r['ruled_guard_accept'] == r['case']['expected_accept'] for r in identity_cases), 'load identity reference predicate cases')
    omitted = [r for r in identity_cases if r['case']['name'] in ('load_empty_object', 'load_config_without_echo')]
    check(len(omitted) == 2 and all(not r['observed_old_guard_accept'] and r['ruled_guard_accept'] for r in omitted), 'standard load omission rejection not reproduced')
    files = sorted(p for p in ROOT.rglob('*') if p.is_file() and p != REPORT and '__pycache__' not in p.parts)
    report = {
        'status': 'PASS',
        'scope': 'Design/inventory/recorded no-model ACP initialization only. Authenticated turns, UI, native permissions, cards and performance are NOT accepted.',
        'statistics': {'traversal_rows': len(views), 'native_tool_branches': len(tools), 'native_update_kinds': 11,
                       'cursor_extension_methods': len(extensions), 'acceptance_scenarios': len(scenarios),
                       'recorded_transport_probes': 2, 'load_identity_reference_cases': len(identity_cases), 'model_prompts_executed': 0},
        'files': {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in files},
    }
    REPORT.write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
    print(json.dumps({'status': 'PASS', 'statistics': report['statistics'], 'report': str(REPORT)}, ensure_ascii=False))


if __name__ == '__main__':
    main()
