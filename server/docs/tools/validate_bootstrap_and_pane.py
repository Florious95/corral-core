#!/usr/bin/env python3
"""Offline BS-01 reference crypto/schema checks and PG-01 recorded probe scope.
@contract
@pre local schemas, cryptography/jsonschema/referencing and isolated probe receipt exist
@post two synthetic algorithm examples, rejection receipts and file hashes are recorded
@err signature/schema/binding/coverage mismatch exits nonzero
@inv no production credentials, network, model, daemon, device or private test access
"""
import base64
import copy
from datetime import datetime
import hashlib
import json
from pathlib import Path
import re

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec, ed25519, utils
from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

ROOT = Path(__file__).resolve().parents[1]
SCHEMA = ROOT / 'schemas/m4/bootstrap.schema.json'
PG = ROOT / 'contracts/ADR-M4-NATIVE-PANE-RESERVATION.md'
BS = ROOT / 'contracts/ADR-M4-IDENTITY-BOOTSTRAP.md'
PROBE = ROOT / 'blueprints/evidence/cursor/m4-native-pane-gate-probe.json'
OUT = ROOT / 'blueprints/evidence/cursor/m4-bootstrap-reference.json'
N = int('ffffffff00000000ffffffffffffffffbce6faada7179e84f3b9cac2fc632551', 16)


def require(ok, why):
    if not ok:
        raise ValueError(why)


def raw(value):
    return json.dumps(value, separators=(',', ':'), sort_keys=True, allow_nan=False).encode()


def b64(value):
    return base64.urlsafe_b64encode(value).rstrip(b'=').decode()


def un64(value):
    require(re.fullmatch(r'[A-Za-z0-9_-]+', value) is not None, 'base64 alphabet')
    result = base64.urlsafe_b64decode(value + '=' * (-len(value) % 4))
    require(b64(result) == value, 'noncanonical base64')
    return result


def unique(pairs):
    result = {}
    for k, v in pairs:
        require(k not in result, 'duplicate JSON key')
        result[k] = v
    return result


schema_paths = sorted((ROOT / 'contracts/schemas').glob('*.json')) + [SCHEMA]
schemas = [json.loads(p.read_text()) for p in schema_paths]
registry = Registry().with_resources((s['$id'], Resource.from_contents(s)) for s in schemas)
for schema in schemas:
    Draft202012Validator.check_schema(schema)


def validate(value, name, namespace='https://corral.dev/contracts/m4/bootstrap.schema.json'):
    Draft202012Validator({'$ref': namespace + '#/$defs/' + name}, registry=registry, format_checker=FormatChecker()).validate(value)


def key_info(key):
    public = key.public_key()
    if isinstance(public, ed25519.Ed25519PublicKey):
        jwk = {'kty': 'OKP', 'crv': 'Ed25519', 'x': b64(public.public_bytes(serialization.Encoding.Raw, serialization.PublicFormat.Raw))}
        alg = 'EdDSA'
    else:
        point = public.public_numbers()
        jwk = {'kty': 'EC', 'crv': 'P-256', 'x': b64(point.x.to_bytes(32, 'big')), 'y': b64(point.y.to_bytes(32, 'big'))}
        alg = 'ES256'
    return alg, jwk, b64(hashlib.sha256(raw(jwk)).digest())


def sign(key, payload, typ, extra_header=None):
    alg, _, kid = key_info(key)
    header = {'alg': alg, 'kid': kid, 'typ': typ, **(extra_header or {})}
    protected, body = b64(raw(header)), b64(raw(payload))
    message = (protected + '.' + body).encode('ascii')
    if alg == 'EdDSA':
        signature = key.sign(message)
    else:
        r, s = utils.decode_dss_signature(key.sign(message, ec.ECDSA(hashes.SHA256())))
        signature = r.to_bytes(32, 'big') + s.to_bytes(32, 'big')
    return {'protected': protected, 'payload': body, 'signature': b64(signature)}


def verified(jws, key, header_name, claims_name, namespace=None, header_namespace=None):
    validate(jws, 'JWS', 'https://corral.dev/contracts/v1/identity.schema.json')
    header = json.loads(un64(jws['protected']), object_pairs_hook=unique)
    claims = json.loads(un64(jws['payload']), object_pairs_hook=unique)
    validate(header, header_name, header_namespace or namespace or SCHEMA_ID)
    validate(claims, claims_name, namespace or SCHEMA_ID)
    alg, _, kid = key_info(key)
    require(header['alg'] == alg and header['kid'] == kid, 'pinned key/algorithm mismatch')
    message = (jws['protected'] + '.' + jws['payload']).encode('ascii')
    signature = un64(jws['signature'])
    require(len(signature) == 64, 'signature width')
    if alg == 'EdDSA':
        key.public_key().verify(signature, message)
    else:
        r, s = int.from_bytes(signature[:32], 'big'), int.from_bytes(signature[32:], 'big')
        require(0 < r < N and 0 < s < N, 'scalar bounds')
        key.public_key().verify(utils.encode_dss_signature(r, s), message, ec.ECDSA(hashes.SHA256()))
    return claims


def digest(value):
    return b64(hashlib.sha256(value).digest())


def request_hash(request):
    return digest('.'.join(request['proof'][k] for k in ('protected', 'payload', 'signature')).encode('ascii'))


def seconds(value):
    return datetime.fromisoformat(value.replace('Z', '+00:00')).timestamp()


SCHEMA_ID = 'https://corral.dev/contracts/m4/bootstrap.schema.json'
NOW = '2030-01-01T00:00:00.000Z'
HOST = 'AAAAAAAAAAAAAAAAAAAAAAAAAA'
CLIENT = '11111111-1111-4111-8111-111111111111'
ORIGIN = 'https://192.0.2.20:9900'
PIN = b64(bytes([9]) * 32)


def check(request, response, client_key, host_key):
    validate(request, 'BootstrapRequest')
    validate(response, 'BootstrapResponse')
    require(len(raw(request)) <= 4096 and len(raw(response)) <= 32768, 'HTTP byte budget')
    q = verified(request['proof'], client_key, 'ClientHeader', 'ClientClaims')
    h = verified(response['bootstrap_proof'], host_key, 'HostHeader', 'HostClaims')
    candidate_set = response['candidate_set']
    claims = verified(candidate_set['proof'], host_key, 'ProtectedHeader', 'CandidateClaims',
                      'https://corral.dev/contracts/v1/router.schema.json',
                      'https://corral.dev/contracts/v1/identity.schema.json')
    require(json.loads(un64(candidate_set['proof']['protected']))['typ'] == 'corral-host+jws', 'candidate host typ')
    require(claims == {k: candidate_set[k] for k in ('host_id', 'generation', 'candidates')}, 'candidate claims mismatch')
    for k in ('host_id', 'client_id', 'client_nonce', 'request_origin', 'tls_spki_sha256'):
        require(h[k] == q[k], 'response binding ' + k)
    require(q['host_id'] == candidate_set['host_id'] == HOST and q['request_origin'] == ORIGIN and q['tls_spki_sha256'] == PIN, 'stored host/connection mismatch')
    require(h['request_sha256'] == request_hash(request), 'request hash')
    require(h['candidate_claims_sha256'] == digest(un64(candidate_set['proof']['payload'])), 'candidate payload hash')
    for claims in (q, h):
        require(0 < seconds(claims['expires_at']) - seconds(claims['issued_at']) <= 30, 'signed TTL')
        require(abs(seconds(claims['issued_at']) - seconds(NOW)) <= 60 and seconds(claims['expires_at']) > seconds(NOW), 'signed freshness')
    live = [c for c in candidate_set['candidates'] if seconds(c['expires_at']) > seconds(NOW) + 1 and c['origin'] == ORIGIN]
    require(bool(live), 'no current candidate for ingress')


examples, rejected = [], []
for factory in (ed25519.Ed25519PrivateKey.generate, lambda: ec.generate_private_key(ec.SECP256R1())):
    client_key, host_key = factory(), factory()
    alg, client_jwk, _ = key_info(client_key)
    _, host_jwk, _ = key_info(host_key)
    q = {'schema_version': 1, 'purpose': 'candidate_bootstrap', 'host_id': HOST, 'client_id': CLIENT, 'client_nonce': b64(bytes([7]) * 32), 'request_origin': ORIGIN, 'tls_spki_sha256': PIN, 'issued_at': NOW, 'expires_at': '2030-01-01T00:00:30.000Z'}
    request = {'proof': sign(client_key, q, 'corral-bootstrap-client+jws')}
    candidates = [{'candidate_id': '22222222-2222-4222-8222-222222222222', 'host_id': HOST, 'kind': 'lan', 'origin': ORIGIN, 'source': 'authenticated', 'expires_at': '2030-01-01T00:01:00.000Z', 'scope_id': None, 'relay': None}]
    candidate_claims = {'host_id': HOST, 'generation': '0000000000000002', 'candidates': candidates}
    candidate_set = {**candidate_claims, 'proof': sign(host_key, candidate_claims, 'corral-host+jws')}
    h = {k: q[k] for k in ('schema_version', 'host_id', 'client_id', 'client_nonce', 'request_origin', 'tls_spki_sha256', 'issued_at', 'expires_at')}
    h.update(purpose='candidate_bootstrap_result', request_sha256=request_hash(request), candidate_claims_sha256=digest(un64(candidate_set['proof']['payload'])))
    response = {'candidate_set': candidate_set, 'bootstrap_proof': sign(host_key, h, 'corral-bootstrap-host+jws')}
    check(request, response, client_key, host_key)
    examples.append({'algorithm': alg, 'synthetic_client_public_key': client_jwk, 'synthetic_host_public_key': host_jwk, 'request': request, 'response': response})
    bad_cases = []
    for field, value in [('host_id', 'BBBBBBBBBBBBBBBBBBBBBBBBBA'), ('client_id', '33333333-3333-4333-8333-333333333333'), ('client_nonce', b64(bytes([8]) * 32)), ('tls_spki_sha256', b64(bytes([4]) * 32)), ('request_origin', 'https://192.0.2.21:9900'), ('request_sha256', b64(bytes(32))), ('candidate_claims_sha256', b64(bytes(32))), ('expires_at', '2030-01-01T00:00:31.000Z')]:
        changed = copy.deepcopy(response)
        changed['bootstrap_proof'] = sign(host_key, {**h, field: value}, 'corral-bootstrap-host+jws')
        bad_cases.append((field, request, changed))
    changed = copy.deepcopy(response)
    changed['candidate_set']['candidates'][0]['origin'] = 'https://192.0.2.21:9900'
    bad_cases.append(('outer_candidate_tamper', request, changed))
    changed = copy.deepcopy(response)
    changed['bootstrap_proof'] = sign(host_key, h, 'corral-bootstrap-host+jws', {'jku': 'https://192.0.2.2/key'})
    bad_cases.append(('remote_key_header', request, changed))
    changed = copy.deepcopy(response)
    sig = bytearray(un64(changed['bootstrap_proof']['signature']))
    sig[0] ^= 1
    changed['bootstrap_proof']['signature'] = b64(sig)
    bad_cases.append(('invalid_host_signature', request, changed))
    changed = copy.deepcopy(request)
    changed['candidate_id'] = candidates[0]['candidate_id']
    bad_cases.append(('request_extra_candidate_id', changed, response))
    for name, bad_request, bad_response in bad_cases:
        try:
            check(bad_request, bad_response, client_key, host_key)
        except (ValueError, InvalidSignature, __import__('jsonschema').ValidationError):
            rejected.append({'algorithm': alg, 'case': name, 'rejected': True})
        else:
            raise AssertionError('unexpectedly accepted ' + name)

probe = json.loads(PROBE.read_text())
require(probe['checks_passed'] == 9 and all(probe['checks'].values()) and probe['socket_utf8_bytes'] < 104, 'isolated probe receipt')
require(len(set(re.findall(r'\| (PG-\d\d) \|', PG.read_text()))) == 12, 'PG coverage')
require(len(set(re.findall(r'\| (BS-\d\d) \|', BS.read_text()))) == 12, 'BS coverage')
require('PG-01' in (ROOT / 'blueprints/CURSOR-GUI-M4-WIRING-SPEC.md').read_text() and 'BS-01' in (ROOT / 'blueprints/CURSOR-GUI-M4-WIRING-SPEC.md').read_text(), 'taskbook authority')
report = {'status': 'PASS', 'scope': 'Offline reference cryptography/schema/binding checks only; no product bootstrap, private guard, crash recovery, device, production or performance acceptance.', 'synthetic_keys_only': True, 'private_keys_persisted': False, 'signature_algorithms': ['EdDSA', 'ES256'], 'positive_examples': examples, 'rejection_cases': rejected, 'recorded_private_tmux_probe_checks': 9, 'public_obligations': {'PG': 12, 'BS': 12}, 'files': {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in [SCHEMA, PG, BS, PROBE, Path(__file__).resolve()]}}
OUT.write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
print(json.dumps({'status': 'PASS', 'positive_examples': len(examples), 'rejections': len(rejected), 'recorded_private_tmux_checks': 9, 'public_obligations': 24, 'report': str(OUT)}, ensure_ascii=False))
