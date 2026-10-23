#!/usr/bin/env python3
"""M4 document/additive-schema checks; NOT runtime, deployment or APK acceptance.

@contract
@pre versioned public schemas, M4 specification and isolated probe receipt exist
@post additive workspace examples and public taskbook coverage are checked offline
@err invalid schema, example, scope or coverage exits nonzero
@inv no socket, model, production daemon, credential, build or cloud operation runs
"""
import hashlib
import json
from pathlib import Path
import re

from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

ROOT = Path(__file__).resolve().parents[1]
SPEC = ROOT / 'blueprints/CURSOR-GUI-M4-WIRING-SPEC.md'
SCHEMA = ROOT / 'schemas/m4/workspaces.schema.json'
FIXTURES = ROOT / 'examples/cursor-m4-workspaces.json'
PROBE = ROOT / 'blueprints/evidence/cursor/m4-preflight-boundaries.json'
DEPLOY_POLICY = ROOT / 'blueprints/evidence/cursor/m4-deploy-policy-ruling.json'
CRYPTO_POLICY = ROOT / 'blueprints/evidence/cursor/android-ed25519-dependency-ruling.json'
CRYPTO_ADR = ROOT / 'contracts/ADR-M4-ANDROID-ED25519.md'
CRYPTO_LICENSE = ROOT / 'licenses/bcprov-jdk15to18-1.86-LICENSE.txt'
INGRESS_POLICY = ROOT / 'blueprints/evidence/cursor/m4-ingress-journal-ruling.json'
INGRESS_ADR = ROOT / 'contracts/ADR-M4-INGRESS-JOURNAL.md'
DISCLOSURE_ADR = ROOT / 'contracts/ADR-M4-CURSOR-DISCLOSURE.md'
DISCLOSURE_POLICY = ROOT / 'blueprints/evidence/cursor/m4-cursor-disclosure-ruling.json'
DISCLOSURE_EXAMPLES = ROOT / 'examples/cursor-disclosure-policy.json'
SAFE_FALLBACK_SCHEMA = ROOT / 'schemas/m4/safe-fallback.schema.json'
DRIVER_ADR = ROOT / 'contracts/ADR-M4-DRIVER-COMPAT-ROUTING.md'
DRIVER_POLICY = ROOT / 'blueprints/evidence/cursor/m4-driver-compat-ruling.json'
DRIVER_EXAMPLES = ROOT / 'examples/driver-compat-routing.json'
REPORT = ROOT / 'blueprints/CURSOR-GUI-M4-VALIDATION.json'


def require(condition, message):
    if not condition:
        raise ValueError(message)


def main():
    schema = json.loads(SCHEMA.read_text())
    Draft202012Validator.check_schema(schema)
    schemas = [json.loads(p.read_text()) for p in (ROOT / 'schemas/1.1').glob('*.schema.json')] + [schema]
    registry = Registry().with_resources((s['$id'], Resource.from_contents(s)) for s in schemas)
    validator = Draft202012Validator(schema, registry=registry, format_checker=FormatChecker())
    counts = {'valid_examples': 0, 'schema_rejections': 0, 'semantic_rejections': 0}
    for fixture in json.loads(FIXTURES.read_text())['fixtures']:
        errors = list(validator.iter_errors(fixture['value']))
        expectation = fixture['expect']
        if expectation == 'invalid':
            require(bool(errors), 'example unexpectedly schema-valid: ' + fixture['name'])
            counts['schema_rejections'] += 1
        else:
            require(not errors, 'example fails schema: ' + fixture['name'])
            ids = [entry['workspace_id'] for entry in fixture['value']['items']]
            unique = len(ids) == len(set(ids))
            if expectation == 'semantic-invalid':
                require(not unique, 'semantic rejection not exercised')
                counts['semantic_rejections'] += 1
            else:
                require(expectation == 'valid' and unique, 'invalid positive example')
                counts['valid_examples'] += 1
    oversized = {'schema_version': 1, 'items': [{'workspace_id': 'w-' + str(i), 'display_name': 'Synthetic', 'providers': []} for i in range(101)], 'next_page_token': None}
    require(not validator.is_valid(oversized), 'workspace page limit missing')
    counts['schema_rejections'] += 1
    spec = SPEC.read_text()
    ids = re.findall(r'^\| (M4-\d{2}) \|', spec, re.M)
    require(ids == [f'M4-{i:02}' for i in range(1, 24)], 'expected 23 public acceptance obligations')
    require('session_id}/provider' in spec and 'Options.EventSink' in spec, 'provider endpoint/startup sink boundary absent')
    probe = json.loads(PROBE.read_text())
    require(probe['exit_code'] == 1 and not probe['runtime_acceptance'], 'rollback probe must not claim production acceptance')
    require('PATH lsof stub' in probe['scope'] and ':9900' in probe['stdout'], 'isolated no-listener scope missing')
    policy = json.loads(DEPLOY_POLICY.read_text())
    require(policy['existing_guard_rejects_legacy_only_baseline'] and not policy['network_or_production_touched'], 'deployment policy probe scope')
    health_cases = policy['health_reference_cases']
    argv_cases = policy['synthetic_helper_pipeline_cases']
    require(len(health_cases) == 8 and all(c['reference_accept'] == c['expected_accept'] for c in health_cases), 'deployment health reference predicates')
    require(len(argv_cases) == 10 and all(c['actual_roundtrip'] == c['expected_roundtrip'] for c in argv_cases), 'synthetic helper pipeline predicates')
    require('DG-01' in spec and 'DG-02' in spec and 'baseline_required_protocols' in spec, 'deployment policy clauses missing')
    crypto = json.loads(CRYPTO_POLICY.read_text())
    selected = crypto['selected']
    observed = crypto['observed_jvm']
    require(selected['coordinate'] == 'org.bouncycastle:bcprov-jdk15to18:1.86' and not selected['non_test_pom_dependencies'], 'crypto artifact/dependency policy')
    require(selected['sha256'] == 'fc50334d4d87b4272e72fa95ca748ead05bdef02ef760a5b13f64ffee317cd81', 'crypto fixed artifact hash')
    require(observed['bc_wycheproof_valid'] == 88 and observed['bc_wycheproof_invalid_rejected'] == 63 and observed['bc_wycheproof_mismatches'] == 0, 'recorded crypto vectors')
    require(observed['jca_provider_registry_unchanged'] and crypto['license']['spdx'] == 'MIT', 'crypto provider/license boundary')
    require('CRYPTO-26' in spec and 'validatePublicKeyFull' in CRYPTO_ADR.read_text() and '2000-2026 The Legion' in CRYPTO_LICENSE.read_text(), 'crypto authority/notice missing')
    ingress = json.loads(INGRESS_POLICY.read_text())
    prefix_cases = ingress['prefix_reference_cases']
    require(not ingress['production_or_network_touched'] and not ingress['reported_red']['reexecuted_by_architect'], 'ingress evidence scope')
    require('outcome=unknown adapter_cause=context deadline exceeded' in ingress['reported_red']['stdout'], 'reported ingress red missing')
    require(len(prefix_cases) == 8, 'ingress reference case coverage')
    for c in prefix_cases:
        require(0 <= c['P'] <= c['D'] <= c['A'], 'invalid journal watermarks')
        predicate = c['native_terminal_proven'] and c['nf_flush_succeeded'] and not c['relevant_projection_failure'] and c['D'] >= c['F'] and c['P'] >= c['F']
        require(predicate == c['reference_public_terminal_gate'] == c['expected_public_terminal_gate'], 'ingress reference gate mismatch')
    require('durable-on-return' in ingress['selected_mode'] and 'IJ-01' in spec and 'Host.Operation' in INGRESS_ADR.read_text(), 'ingress signed boundaries missing')
    disclosure = json.loads(DISCLOSURE_EXAMPLES.read_text())
    disclosure_receipt = json.loads(DISCLOSURE_POLICY.read_text())
    kinds = disclosure['public_content_kinds'] + disclosure['derived_public_kinds'] + [disclosure['safe_summary_kind']]
    require(len(disclosure['public_content_kinds']) == 9 and len(disclosure['derived_public_kinds']) == 3 and len(set(kinds)) == 13, 'closed disclosure registry')
    require(not set(kinds).intersection(disclosure['never_raw_allow']), 'raw-private source admitted')
    require(all(k in DISCLOSURE_ADR.read_text() for k in kinds), 'disclosure registry/spec mismatch')
    require(not disclosure_receipt['production_or_network_touched'] and not disclosure_receipt['implementation_accepted'], 'disclosure evidence scope')
    require(len(disclosure_receipt['required_six_denied_by_old_policy']) == 6 and all(k not in disclosure_receipt['old_production_literal_set'] for k in disclosure_receipt['required_six_denied_by_old_policy']), 'reported normalized-kind rejection not reproduced')
    safe_schema = json.loads(SAFE_FALLBACK_SCHEMA.read_text())
    Draft202012Validator.check_schema(safe_schema)
    safe_validator = Draft202012Validator(safe_schema, format_checker=FormatChecker())
    safe_positive = safe_negative = 0
    for fixture in disclosure['safe_fallback_fixtures']:
        valid = safe_validator.is_valid(fixture['value'])
        require(valid == (fixture['expect'] == 'valid'), 'safe fallback example: ' + fixture['name'])
        if valid:
            require(len(json.dumps(fixture['value'], ensure_ascii=False, separators=(',', ':')).encode('utf-8')) <= 1024, 'safe fallback byte budget')
            safe_positive += 1
        else:
            safe_negative += 1
    require('DP-01' in spec and safe_positive == 3 and safe_negative == 10, 'disclosure coverage')
    driver = json.loads(DRIVER_EXAMPLES.read_text())
    driver_receipt = json.loads(DRIVER_POLICY.read_text())
    require(not driver_receipt['production_or_network_touched'] and not driver_receipt['implementation_accepted'] and not driver_receipt['frozen_wire_modified'], 'driver reference scope')
    require(len(driver['routing_cases']) == len(driver_receipt['routing_reference_cases']) == 10, 'driver routing reference coverage')
    for c, observed_route in zip(driver['routing_cases'], driver_receipt['routing_reference_cases']):
        accepted = False
        if c['backend'] == 'managed_cursor_acp':
            route = 'common' if c['common_authorized'] else 'common_pairing_required'
        elif c['backend'] in ('legacy_pi_rpc', 'legacy_terminal', 'legacy_cursor_tui'):
            accepted = c['common_only_requested'] and c['bridge_fully_covered'] and c['common_authorized']
            route = 'common_legacy_bridge' if accepted else ('legacy' if c['legacy_authorized'] else 'legacy_pairing_required')
        else:
            route = 'metadata_required'
        require(c['name'] == observed_route['name'] and route == c['expected_route'] == observed_route['reference_route'] and accepted == c['expected_common_only_accepted'] == observed_route['reference_common_only_accepted'], 'driver reference route')
    require(len(driver['steady_slot_cases']) == len(driver_receipt['steady_slot_reference_cases']) == 8, 'driver slot reference coverage')
    for c in driver['steady_slot_cases']:
        limits = {'LEGACY_ONLY': (1, 0), 'COMMON_ONLY': (0, 1), 'COMPAT_DUAL': (1, 1)}[c['mode']]
        require((0 <= c['legacy'] <= limits[0] and 0 <= c['common'] <= limits[1]) == c['expected'], 'steady driver slot bound')
    require('DR-01' in spec and 'COMPAT_DUAL' in DRIVER_ADR.read_text() and 'internal/api' in DRIVER_ADR.read_text(), 'driver authority/write scope missing')
    paths = [SPEC, SCHEMA, FIXTURES, PROBE, DEPLOY_POLICY, CRYPTO_POLICY, CRYPTO_ADR, CRYPTO_LICENSE, INGRESS_POLICY, INGRESS_ADR, DISCLOSURE_ADR, DISCLOSURE_POLICY, DISCLOSURE_EXAMPLES, SAFE_FALLBACK_SCHEMA, DRIVER_ADR, DRIVER_POLICY, DRIVER_EXAMPLES, Path(__file__).resolve()]
    report = {
        'status': 'PASS',
        'scope': 'Offline document/schema/examples, prefix/disclosure/driver reference predicates and recorded source/failure/deployment/JVM crypto receipts only. Revised compat routing, production Disclosure/Journal/Guard and M4 runtime/device/native/deployment/signing/upload/APK-size/performance are NOT accepted.',
        'statistics': {**counts, 'public_acceptance_obligations': len(ids), 'new_workspace_schemas': 1,
                       'deployment_health_reference_cases': len(health_cases), 'synthetic_argv_pipeline_cases': len(argv_cases),
                       'recorded_bc_wycheproof_cases': 151, 'ingress_prefix_reference_cases': len(prefix_cases),
                       'disclosure_kinds': len(kinds), 'safe_fallback_positive_examples': safe_positive, 'safe_fallback_rejection_examples': safe_negative,
                       'driver_routing_reference_cases': 10, 'driver_steady_slot_reference_cases': 8},
        'files': {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in paths},
    }
    REPORT.write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
    print(json.dumps({'status': 'PASS', 'statistics': report['statistics'], 'report': str(REPORT)}, ensure_ascii=False))


if __name__ == '__main__':
    main()
