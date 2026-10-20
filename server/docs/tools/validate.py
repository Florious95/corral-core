#!/usr/bin/env python3
# coding: utf-8
"""Offline document/schema checks; NOT a product implementation acceptance test.

@contract
@pre the self-contained documentation bundle and declared Python dependencies exist
@post all schemas, fixtures, mappings and the documented offline subset are checked
@err any failed assertion or missing dependency exits nonzero without a PASS report
@inv no network, credentials, product daemon or tmux operations are performed
"""
import argparse
import base64
import copy
import hashlib
import hmac
import json
import re
import sys
from collections import Counter
from datetime import datetime, timezone
from pathlib import Path
from urllib.parse import urlsplit, parse_qs, unquote

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import hashes
from cryptography.hazmat.primitives.asymmetric import ec, utils
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey
from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

ROOT = Path(__file__).resolve().parents[1]
BASE = 'https://corral.dev/contracts/v1/'
STATS = Counter()


def require(ok, message):
    if not ok:
        raise ValueError(message)


def strict_json(text):
    def pairs(items):
        result = {}
        for key, value in items:
            require(key not in result, 'duplicate JSON key: ' + key)
            result[key] = value
        return result
    def invalid(value):
        raise ValueError('non-finite JSON number: ' + value)
    return json.loads(text, object_pairs_hook=pairs, parse_constant=invalid)


def encoded(value):
    return json.dumps(value, ensure_ascii=False, separators=(',', ':')).encode('utf-8')


def b64url(data):
    return base64.urlsafe_b64encode(data).rstrip(b'=').decode('ascii')


def unb64url(value):
    require(bool(re.fullmatch(r'[A-Za-z0-9_-]+', value)), 'noncanonical Base64URL alphabet')
    raw = base64.urlsafe_b64decode(value + '=' * (-len(value) % 4))
    require(b64url(raw) == value, 'noncanonical Base64URL padding bits')
    return raw


def timestamp(value):
    return datetime.fromisoformat(value.replace('Z', '+00:00'))


def thumbprint(jwk):
    text = json.dumps(jwk, sort_keys=True, separators=(',', ':')).encode('utf-8')
    return b64url(hashlib.sha256(text).digest())


def verify_jws(value, jwk, expected_type):
    header = strict_json(unb64url(value['protected']).decode('utf-8'))
    require(set(header) == {'alg', 'kid', 'typ'}, 'JWS protected header fields')
    require(header['kid'] == thumbprint(jwk), 'JWS kid mismatch')
    require(header['typ'] == expected_type, 'JWS typ mismatch')
    signing_input = (value['protected'] + '.' + value['payload']).encode('ascii')
    signature = unb64url(value['signature'])
    require(len(signature) == 64, 'JWS signature length')
    if jwk['kty'] == 'OKP' and jwk['crv'] == 'Ed25519':
        require(header['alg'] == 'EdDSA', 'JWS algorithm confusion')
        Ed25519PublicKey.from_public_bytes(unb64url(jwk['x'])).verify(signature, signing_input)
    elif jwk['kty'] == 'EC' and jwk['crv'] == 'P-256':
        require(header['alg'] == 'ES256', 'JWS algorithm confusion')
        public = ec.EllipticCurvePublicNumbers(int.from_bytes(unb64url(jwk['x']), 'big'),
                                              int.from_bytes(unb64url(jwk['y']), 'big'),
                                              ec.SECP256R1()).public_key()
        r, s = int.from_bytes(signature[:32], 'big'), int.from_bytes(signature[32:], 'big')
        order = int('ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551', 16)
        require(0 < r < order and 0 < s < order, 'ES256 scalar range')
        public.verify(utils.encode_dss_signature(r, s), signing_input, ec.ECDSA(hashes.SHA256()))
    else:
        raise ValueError('unsupported JWK')
    return strict_json(unb64url(value['payload']).decode('utf-8'))


def relative_path(value):
    require(bool(value) and not value.startswith('/') and not re.match(r'^[A-Za-z]:', value), 'absolute path')
    require('\\' not in value and not any(ord(c) < 32 for c in value), 'unsafe path character')
    require(not any(c in ('', '.', '..') for c in value.split('/')), 'unsafe path component')


def deeplink(value, host=None, session=None, instance=None, notice=None):
    uri = urlsplit(value)
    require(uri.scheme == 'corral' and uri.netloc == 'hosts' and not uri.fragment, 'unsafe DeepLink')
    require('%' not in value and uri.username is None and uri.port is None, 'noncanonical DeepLink')
    parts = uri.path.split('/')
    require(len(parts) == 4 and parts[2] in ('sessions', 'notifications'), 'DeepLink path')
    if host is not None:
        require(parts[1] == host, 'DeepLink host mismatch')
    if parts[2] == 'sessions':
        query = parse_qs(uri.query, strict_parsing=True)
        require(list(query) == ['notification_id', 'instance_id'] and all(len(v) == 1 for v in query.values()), 'DeepLink query')
        if session is not None:
            require(parts[3] == session and query['instance_id'][0] == instance, 'DeepLink session mismatch')
        if notice is not None:
            require(query['notification_id'][0] == notice, 'DeepLink notification mismatch')
    else:
        require(not uri.query and session is None and instance is None, 'inbox DeepLink with session')
        if notice is not None:
            require(parts[3] == notice, 'inbox notification mismatch')


def semantic(value):
    """Finite offline subset only: lengths, relationships, paths, counts and links."""
    if isinstance(value, list):
        for child in value:
            semantic(child)
        return
    if not isinstance(value, dict):
        return
    if {'v', 'type', 'connection_epoch', 'payload', 'id', 'reply_to'} <= value.keys():
        require(len(encoded(value)) <= 16384, 'WS byte budget')
    if {'path', 'sha256', 'size', 'media_type', 'expires_at'} <= value.keys():
        require(value['path'] == '/v1/blobs/' + value['sha256'], 'Blob path/hash mismatch')
    if {'pair_secret', 'host_key', 'issued_at', 'expires_at'} <= value.keys():
        require(len(encoded(value)) <= 2331, 'QR byte budget')
        ttl = (timestamp(value['expires_at']) - timestamp(value['issued_at'])).total_seconds()
        require(0 < ttl <= 300, 'QR TTL')
        require(all(c['host_id'] == value['host_id'] for c in value['candidates']), 'QR candidate host')
    if {'purpose', 'client_id', 'client_nonce', 'pair_id'} <= value.keys():
        require((value['purpose'] == 'pair') == (value['pair_id'] is not None), 'challenge purpose/pair mismatch')
        if 'issued_at' in value:
            ttl = (timestamp(value['expires_at']) - timestamp(value['issued_at'])).total_seconds()
            require(0 < ttl <= 30, 'challenge TTL')
    if {'candidate_id', 'origin', 'kind', 'relay'} <= value.keys():
        u = urlsplit(value['origin'])
        require(u.scheme == 'https' and u.hostname and not u.username and not u.password, 'candidate authority')
        require(not u.query and not u.fragment and u.path in ('', '/'), 'candidate origin path')
        require(u.port is None or 1 <= u.port <= 65535, 'candidate port')
        require((value['kind'] == 'relay') == (value['relay'] is not None), 'relay metadata mismatch')
    if {'before', 'after', 'items', 'tail_locator', 'snapshot_seq'} <= value.keys():
        locs = [i['locator'] for i in value['items']]
        require(locs == sorted(set(locs)), 'window locator ordering')
        require(value['before'] == (locs[0] if locs else None) and value['after'] == (locs[-1] if locs else None), 'window edge metadata')
    if {'seq', 'kind', 'locator', 'revision', 'item'} <= value.keys():
        require(value['item']['locator'] == value['locator'] and value['item']['revision'] == value['revision'], 'event/item coordinates')
    if {'provider', 'complete', 'warnings', 'commands'} <= value.keys():
        require(value['complete'] or value['warnings'], 'partial catalog without reason')
        ids = [c['id'] for c in value['commands']]
        require(len(ids) == len(set(ids)), 'duplicate command id')
    if {'total_tokens', 'cost', 'currency', 'input_includes_cache'} <= value.keys():
        require((value['cost'] is None) == (value['currency'] is None), 'usage currency pair')
        token_keys = ('input_tokens', 'output_tokens', 'cache_read_tokens', 'cache_write_tokens', 'total_tokens')
        for key in token_keys:
            require(value[key] is None or int(value[key]) <= 2**64 - 1, 'token uint64 overflow')
        if value['source'] == 'unavailable':
            require(all(value[k] is None for k in token_keys + ('cost', 'currency', 'context_used', 'context_limit', 'quota')), 'unavailable usage invented data')
    if {'parent_session_id', 'parent_locator', 'workspace_id', 'archived'} <= value.keys():
        require((value['parent_session_id'] is None) == (value['parent_locator'] is None), 'session parent pair')
        require(value['parent_session_id'] != value['session_id'], 'self-parent session')
    if value.get('type') == 'ToolExecutionCard':
        b = value['body']
        if b['status'] in ('queued', 'running'):
            require(b['exit_code'] is None, 'unfinished tool exit status')
        if b['started_at'] is not None and b['finished_at'] is not None:
            require(timestamp(b['finished_at']) >= timestamp(b['started_at']), 'tool time order')
    if value.get('type') == 'FileDiffCard':
        b = value['body']
        require(not b['truncated'] or b['diff_resource'] is not None, 'truncated diff missing resource')
        for f in b['files']:
            relative_path(f['path'])
            require((f['status'] == 'renamed') == (f['old_path'] is not None), 'diff old path')
            if f['old_path'] is not None:
                relative_path(f['old_path'])
            for h in f['hunks']:
                counts = Counter(line['kind'] for line in h['lines'])
                require(counts['context'] + counts['remove'] == h['old_lines'], 'diff old line count')
                require(counts['context'] + counts['add'] == h['new_lines'], 'diff new line count')
    if value.get('type') == 'ArtifactCard':
        require(value['body']['filename'] not in ('.', '..'), 'artifact dot name')
    if {'android_count', 'ios_count', 'desktop_count', 'mobile_count', 'has_mobile'} <= value.keys():
        require(value['mobile_count'] == value['android_count'] + value['ios_count'], 'presence count')
        require(value['has_mobile'] == (value['mobile_count'] > 0), 'presence flag')
    if 'data_b64' in value:
        raw = base64.b64decode(value['data_b64'], validate=True)
        require(base64.b64encode(raw).decode() == value['data_b64'] and len(raw) <= 8192, 'terminal bytes')
    if {'device_id', 'platform', 'push_provider', 'push_token'} <= value.keys():
        expected = {'android': 'fcm', 'ios': 'apns', 'desktop': 'desktop_local'}
        require(value['push_provider'] == expected[value['platform']], 'push provider/platform')
        require((value['push_token'] is None) == (value['platform'] == 'desktop'), 'push token/platform')
    if {'mode', 'cursor', 'resource', 'reason'} <= value.keys():
        if value['mode'] == 'replay':
            require(value['cursor'] is not None and value['resource'] is None and value['reason'] == 'none', 'replay checkpoint')
        elif value['mode'] == 'reset':
            require(value['cursor'] is not None and value['resource'] is not None and value['reason'] in ('epoch_changed', 'compacted'), 'reset checkpoint')
        else:
            require(value['cursor'] is None and value['resource'] is None and value['reason'] in ('not_found', 'capability_unavailable'), 'unavailable checkpoint')
    if {'notification_id', 'host_id', 'session_id', 'instance_id', 'deeplink'} <= value.keys():
        session = value['session_id'] or None
        instance = value['instance_id'] or None
        require((session is None) == (instance is None), 'notification target pair')
        deeplink(value['deeplink'], value['host_id'], session, instance, value['notification_id'])
        require(('/sessions/' in value['deeplink']) == (session is not None), 'notification target URI type')
    if 'aps' in value or ('message' in value and isinstance(value['message'], dict) and 'android' in value['message']):
        require(len(encoded(value)) <= 4096, 'push byte budget')
    if 'message' in value and isinstance(value['message'], dict) and 'android' in value['message']:
        ttl = int(value['message']['android']['ttl'][:-1])
        require(0 <= ttl <= 3600, 'FCM TTL')
    if 'activation_uri' in value:
        deeplink(value['activation_uri'], notice=value['tag'])
    for child in value.values():
        semantic(child)


def walk_refs(node, resolver):
    if isinstance(node, dict):
        if '$ref' in node:
            resolver.lookup(node['$ref'])
            STATS['resolved_refs'] += 1
        for child in node.values():
            walk_refs(child, resolver)
    elif isinstance(node, list):
        for child in node:
            walk_refs(child, resolver)


def check_documents(schemas):
    inlined = set()
    for path in sorted(ROOT.rglob('*.md')):
        text = path.read_text(encoding='utf-8')
        require('TODO' not in text and 'TBD' not in text, 'unfinished placeholder: ' + str(path))
        require(not any(line.startswith('|') and r'\n' in line for line in text.splitlines()), 'escaped newline in table: ' + str(path))
        for match in re.finditer(r'```json\n(.*?)\n```', text, re.S):
            obj = strict_json(match.group(1))
            if '$id' in obj:
                require(obj['$id'] in schemas and obj == schemas[obj['$id']], 'inline schema drift: ' + str(path))
                inlined.add(obj['$id'])
                STATS['inline_schemas'] += 1
        for match in re.finditer(r'(?<!!)\[[^\]]*\]\(([^)]+)\)', text):
            link = match.group(1)
            if re.match(r'^[a-zA-Z][a-zA-Z0-9+.-]*:', link) or link.startswith('#'):
                continue
            target = (path.parent / unquote(link.split('#')[0])).resolve()
            require(target.exists() or target == ROOT / 'validation-report.json', 'broken link: ' + str(path) + ' -> ' + link)
            STATS['local_links'] += 1
    require(inlined == set(schemas), 'some schemas not inlined')
    reqs = {}
    for path in (ROOT / 'requirements').glob('REQ-*.md'):
        for rid in re.findall(r'^### (REQ-\d{2}\.[1-5]) ', path.read_text(), re.M):
            require(rid not in reqs, 'duplicate requirement clause')
            reqs[rid] = path
    ctrs = {}
    for path in (ROOT / 'contracts').glob('CTR-*.md'):
        for cid in re.findall(r'^## (CTR-\d{2}\.[1-5]) ', path.read_text(), re.M):
            require(cid not in ctrs, 'duplicate contract clause')
            ctrs[cid] = path
    require(len(reqs) == 35 and len(ctrs) == 40, 'expected 35 requirements and 40 contract clauses')
    matrix = (ROOT / 'TRACEABILITY-MATRIX.md').read_text()
    forward = {}; reverse = {}
    for line in matrix.splitlines():
        if re.match(r'^\| \[REQ-\d{2}\.[1-5]\]', line):
            rid = re.search(r'REQ-\d{2}\.[1-5]', line).group()
            forward[rid] = set(re.findall(r'CTR-\d{2}\.[1-5]', line))
        if re.match(r'^\| \[CTR-\d{2}\.[1-5]\]', line):
            cid = re.search(r'CTR-\d{2}\.[1-5]', line).group()
            reverse[cid] = set(re.findall(r'REQ-\d{2}\.[1-5]', line))
    require(set(forward) == set(reqs) and set(reverse) == set(ctrs), 'mapping clause coverage')
    for rid, targets in forward.items():
        require(bool(targets) and targets <= ctrs.keys(), 'orphan requirement: ' + rid)
        for cid in targets:
            require(rid in reverse[cid], 'missing reverse mapping')
        req_text = reqs[rid].read_text().split('### ' + rid + ' ', 1)[1].split('\n### ', 1)[0].split('\n## ', 1)[0]
        require(set(re.findall(r'CTR-\d{2}\.[1-5]', req_text)) == targets, 'requirement/matrix drift: ' + rid)
    for cid, targets in reverse.items():
        require(bool(targets) and targets <= reqs.keys(), 'orphan contract: ' + cid)
        require(all(cid in forward[rid] for rid in targets), 'missing forward mapping')
    STATS['requirements'] = len(reqs)
    STATS['contract_clauses'] = len(ctrs)
    STATS['traceability_edges'] = sum(map(len, forward.values()))


def must_reject(callback, name):
    try:
        callback()
    except (ValueError, InvalidSignature, KeyError, TypeError):
        STATS['semantic_or_crypto_negative_checks'] += 1
    else:
        raise ValueError('negative check unexpectedly accepted: ' + name)


def check_crypto(fixtures):
    values = {f['name']: f['value'] for f in fixtures if f['valid']}
    host_key = values['identity.PairQR']['host_key']
    client_key = values['identity.ChallengeRequest']['client_key']
    complete = values['identity.CompleteRequest']
    claims = verify_jws(complete['challenge'], host_key, 'corral-host+jws')
    proof = verify_jws(complete['client_proof'], client_key, 'corral-client+jws')
    require(claims == values['identity.ChallengeClaims'] == proof, 'pair proof claims')
    require(complete['challenge']['payload'] == complete['client_proof']['payload'], 'client proof payload bytes')
    require(claims['client_key_thumbprint'] == thumbprint(client_key), 'client key claim')
    parts = '.'.join(complete['challenge'][k] for k in ('protected', 'payload', 'signature'))
    expected = b64url(hmac.new(unb64url(values['identity.PairQR']['pair_secret']),
                               ('corral-pair-v2\n' + parts).encode('utf-8'), hashlib.sha256).digest())
    require(hmac.compare_digest(expected, complete['pair_hmac']), 'pair HMAC transcript')
    STATS['crypto_positive_checks'] += 3
    rotation = values['identity.RotationRecord']
    require(verify_jws(rotation['old_key_proof'], host_key, 'corral-host+jws') == rotation['claims'], 'rotation outer claims')
    candidates = values['router.CandidateSet']
    require(verify_jws(candidates['proof'], host_key, 'corral-host+jws') == {k: candidates[k] for k in ('host_id', 'generation', 'candidates')}, 'candidate set outer claims')
    STATS['crypto_positive_checks'] += 2
    mutated = copy.deepcopy(complete['challenge'])
    sig = bytearray(unb64url(mutated['signature'])); sig[0] ^= 1; mutated['signature'] = b64url(bytes(sig))
    must_reject(lambda: verify_jws(mutated, host_key, 'corral-host+jws'), 'tampered Ed25519')
    must_reject(lambda: verify_jws(complete['challenge'], client_key, 'corral-host+jws'), 'wrong pinned key')
    must_reject(lambda: unb64url('A' * 42 + 'B'), 'Base64URL padding bits')
    must_reject(lambda: strict_json('{"id":1,"id":2}'), 'duplicate JSON key')
    must_reject(lambda: strict_json('{"n":NaN}'), 'non-finite JSON')
    # ES256 is exercised with an ephemeral test key; JOSE uses raw r||s, not DER.
    private = ec.generate_private_key(ec.SECP256R1())
    point = private.public_key().public_numbers()
    jwk = {'kty': 'EC', 'crv': 'P-256', 'x': b64url(point.x.to_bytes(32, 'big')), 'y': b64url(point.y.to_bytes(32, 'big'))}
    header = {'alg': 'ES256', 'kid': thumbprint(jwk), 'typ': 'corral-host+jws'}
    protected = b64url(encoded(header)); payload = b64url(encoded(claims)); text = (protected + '.' + payload).encode('ascii')
    r, s = utils.decode_dss_signature(private.sign(text, ec.ECDSA(hashes.SHA256())))
    value = {'protected': protected, 'payload': payload, 'signature': b64url(r.to_bytes(32, 'big') + s.to_bytes(32, 'big'))}
    require(verify_jws(value, jwk, 'corral-host+jws') == claims, 'ES256 roundtrip')
    STATS['crypto_positive_checks'] += 1
    value['protected'] = b64url(encoded(dict(header, alg='EdDSA')))
    must_reject(lambda: verify_jws(value, jwk, 'corral-host+jws'), 'algorithm confusion')
    return values


def check_semantic_negatives(values):
    cases = []
    def mutate(key, change):
        value = copy.deepcopy(values[key]); change(value); cases.append(value)
    mutate('router.Candidate', lambda v: v.update(kind='relay', relay=None))
    mutate('common.Blob', lambda v: v.update(path='/v1/blobs/' + '0' * 64))
    mutate('identity.ChallengeClaims', lambda v: v.update(pair_id=None))
    mutate('paging.WindowResponse', lambda v: v.update(before=None))
    mutate('provider.CommandCatalog', lambda v: v.update(warnings=[]))
    mutate('provider.Usage', lambda v: v.update(cost='1.000000', currency=None))
    mutate('provider.Usage', lambda v: v.update(input_tokens=str(2**64)))
    mutate('provider.Session', lambda v: v.update(parent_session_id=v['session_id'], parent_locator='0000000000000001'))
    mutate('surface.FileDiffCard', lambda v: v['body']['files'][0]['hunks'][0].update(old_lines=999))
    mutate('surface.ArtifactCard', lambda v: v['body'].update(filename='..'))
    mutate('terminal.Presence', lambda v: v.update(mobile_count=1, has_mobile=False))
    mutate('terminal.TerminalDelta', lambda v: v.update(data_b64=base64.b64encode(bytes(8193)).decode()))
    mutate('notification.Notification', lambda v: v.update(host_id='A' * 26))
    mutate('notification.DeviceRegistration', lambda v: v.update(platform='ios'))
    mutate('notification.FCMMessage', lambda v: v['message']['android'].update(ttl='3601s'))
    mutate('wire.provider_command', lambda v: v['payload']['arguments'].update(text='\U0001f600' * 4096))
    mutate('identity.PairQR', lambda v: v.update(candidates=v['candidates'] * 16))
    for value in cases:
        must_reject(lambda v=value: semantic(v), 'semantic relationship')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--report', default=str(ROOT / 'validation-report.json'))
    args = parser.parse_args()
    report_path = Path(args.report).resolve()
    project = next((p for p in ROOT.parents if (p / '.git').exists()), ROOT)
    require(report_path == project or project in report_path.parents, 'report must remain inside this project')
    schemas = {}; registry = Registry()
    for path in sorted((ROOT / 'contracts/schemas').glob('*.schema.json')):
        body = strict_json(path.read_text(encoding='utf-8'))
        Draft202012Validator.check_schema(body)
        require(body['$id'] not in schemas, 'duplicate schema id')
        schemas[body['$id']] = body
        registry = registry.with_resource(body['$id'], Resource.from_contents(body))
    require(len(schemas) == 10, 'expected exactly 10 schemas')
    STATS['schemas'] = len(schemas)
    for uri, body in schemas.items():
        walk_refs(body, registry.resolver(uri))
        STATS['schema_definitions'] += len(body.get('$defs', {}))
    fixtures = strict_json((ROOT / 'examples/fixtures.json').read_text(encoding='utf-8'))['fixtures']
    require(len({f['name'] for f in fixtures}) == len(fixtures), 'duplicate fixture name')
    for fixture in fixtures:
        validator = Draft202012Validator({'$ref': fixture['schema']}, registry=registry, format_checker=FormatChecker())
        errors = list(validator.iter_errors(fixture['value']))
        require(bool(errors) != fixture['valid'], 'fixture mismatch: ' + fixture['name'] + (' ' + errors[0].message if errors else ''))
        STATS['positive_schema_fixtures' if fixture['valid'] else 'negative_schema_fixtures'] += 1
        if fixture['valid']:
            semantic(fixture['value'])
            STATS['semantic_positive_fixtures'] += 1
    defined_types = set(schemas[BASE + 'wire.schema.json']['properties']['type']['enum'])
    example_types = {f['value']['type'] for f in fixtures if f['valid'] and f['name'].startswith('wire.')}
    require(example_types == defined_types, 'missing WS type examples')
    STATS['wire_message_types'] = len(defined_types)
    check_documents(schemas)
    values = check_crypto(fixtures)
    check_semantic_negatives(values)
    files = sorted(p for p in ROOT.rglob('*') if p.is_file() and p != report_path and '__pycache__' not in p.parts)
    report = {'status': 'PASS', 'scope': 'Offline documents, schema, synthetic fixtures and cryptographic transcript checks only. Not runtime/device/performance acceptance.',
              'statistics': dict(sorted(STATS.items())),
              'files': {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in files}}
    report_path.parent.mkdir(parents=True, exist_ok=True)
    report_path.write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
    print(json.dumps({'status': 'PASS', 'statistics': dict(sorted(STATS.items())), 'report': str(report_path.relative_to(project))}, ensure_ascii=False))


if __name__ == '__main__':
    try:
        main()
    except Exception as error:
        print('FAIL: ' + str(error), file=sys.stderr)
        sys.exit(1)
