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
    paths = [SPEC, SCHEMA, FIXTURES, PROBE, DEPLOY_POLICY, Path(__file__).resolve()]
    report = {
        'status': 'PASS',
        'scope': 'Offline document, additive HTTP schema/examples and recorded isolated helper-control-flow scope only. M4 server/client/runtime/native/deployment/signing/upload/performance are NOT accepted.',
        'statistics': {**counts, 'public_acceptance_obligations': len(ids), 'new_workspace_schemas': 1,
                       'deployment_health_reference_cases': len(health_cases), 'synthetic_argv_pipeline_cases': len(argv_cases)},
        'files': {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in paths},
    }
    REPORT.write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
    print(json.dumps({'status': 'PASS', 'statistics': report['statistics'], 'report': str(REPORT)}, ensure_ascii=False))


if __name__ == '__main__':
    main()
