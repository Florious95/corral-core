#!/usr/bin/env python3
# coding: utf-8
"""Offline v1.1 schemas and immutable-v1 conformance, not product/Go acceptance.

@contract
@pre both schema families, the frozen manifest and public conformance cases exist
@post all references, structures, documented cross-field examples and v1 bytes are checked
@err any mismatch exits nonzero, never silently updates the frozen baseline
@inv no network, model, credentials, tmux, private Tester suite or product process is used
"""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path

from jsonschema import Draft202012Validator, FormatChecker
from referencing import Registry, Resource

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / 'schemas/1.1'
OLD_BASE = 'https://corral.dev/contracts/v1/'
NEW_BASE = 'https://corral.dev/contracts/v1.1/'
STATS = {}


def require(condition, message):
    if not condition:
        raise ValueError(message)


def load(path):
    return json.loads(path.read_text(encoding='utf-8'))


def unique(values, message):
    require(len(values) == len(set(values)), message)


def check_answers(questions, answers):
    by_id = {q['question_id']: q for q in questions}
    unique(list(by_id), 'question identity')
    ids = [a['question_id'] for a in answers]
    unique(ids, 'duplicate answer question')
    for answer in answers:
        require(answer['question_id'] in by_id, 'unknown question')
        question = by_id[answer['question_id']]
        allowed = {o['option_id'] for o in question['options']}
        picks = answer['option_ids']
        unique(picks, 'duplicate answer choice')
        require(set(picks) <= allowed, 'unknown option')
        require(question['allow_multiple'] or len(picks) <= 1, 'multiple choices on single-select question')
        require(not question['required'] or len(picks) >= 1, 'required question empty')
    require(all(not q['required'] or q['question_id'] in ids for q in questions), 'required question omitted')


def semantic(value, base_validator):
    base_validator.semantic(value)
    if isinstance(value, list):
        for item in value:
            semantic(item, base_validator)
        return
    if not isinstance(value, dict):
        return
    if {'schema_version', 'card_id', 'body', 'type'} <= value.keys():
        require(len(json.dumps(value, ensure_ascii=False, separators=(',', ':')).encode()) <= 1048576, 'card byte budget')
    if value.get('type') == 'QuestionnaireCard':
        body = value['body']
        questions = body['questions']
        unique([q['question_id'] for q in questions], 'duplicate question id')
        for q in questions:
            unique([o['option_id'] for o in q['options']], 'duplicate option id')
        if body['state'] == 'answered':
            check_answers(questions, body['answers'])
    if value.get('type') == 'ThinkingCard':
        body = value['body']
        if body['ended_at'] is not None:
            require(base_validator.timestamp(body['ended_at']) >= base_validator.timestamp(body['started_at']), 'thinking end before start')
    if {'modes', 'current_mode_id', 'config_options', 'instance_id'} <= value.keys():
        mode_ids = [m['mode_id'] for m in value['modes']]
        unique(mode_ids, 'duplicate mode id')
        require(value['current_mode_id'] is None or value['current_mode_id'] in mode_ids, 'current mode not advertised')
        unique([c['config_id'] for c in value['config_options']], 'duplicate config id')
        for config in value['config_options']:
            if config['kind'] == 'select':
                options = [o['value'] for o in config['options']]
                unique(options, 'duplicate config option')
                require(config['value'] in options, 'config value not advertised')
    for child in value.values():
        semantic(child, base_validator)


def refs(node, resolver):
    if isinstance(node, dict):
        if '$ref' in node:
            resolver.lookup(node['$ref'])
            STATS['resolved_refs'] += 1
        for child in node.values():
            refs(child, resolver)
    elif isinstance(node, list):
        for child in node:
            refs(child, resolver)


def main():
    module_spec = importlib.util.spec_from_file_location('corral_docs_base_validation', ROOT / 'tools/validate.py')
    base_validation = importlib.util.module_from_spec(module_spec)
    module_spec.loader.exec_module(base_validation)
    frozen = load(OUT / 'v1-freeze-manifest.json')['files']
    require(len(frozen) == 18, 'expected 10 v1 schemas plus 8 v1 normative documents')
    for relative, expected in frozen.items():
        path = (ROOT / relative).resolve()
        require(ROOT in path.parents, 'freeze manifest path escapes docs')
        require(path.is_file() and hashlib.sha256(path.read_bytes()).hexdigest() == expected, 'immutable v1 changed: ' + relative)
    STATS['immutable_v1_files'] = len(frozen)
    registry = Registry()
    schemas = {}
    STATS['resolved_refs'] = 0
    paths = sorted((ROOT / 'contracts/schemas').glob('*.schema.json')) + sorted(OUT.glob('*.schema.json'))
    require(len(paths) == 21, 'expected 10 original and 11 new schemas')
    for path in paths:
        schema = base_validation.strict_json(path.read_text(encoding='utf-8'))
        Draft202012Validator.check_schema(schema)
        require(schema['$id'] not in schemas, 'duplicate schema identity')
        schemas[schema['$id']] = schema
        registry = registry.with_resource(schema['$id'], Resource.from_contents(schema))
    for uri, schema in schemas.items():
        refs(schema, registry.resolver(uri))
    STATS['schemas'] = len(schemas)
    for name in ('ToolExecutionCard', 'FileDiffCard', 'ArtifactCard', 'ApprovalDialog', 'FallbackRawCard'):
        old = schemas[OLD_BASE + 'surface.schema.json']['$defs'][name]
        new = schemas[NEW_BASE + 'surface.schema.json']['$defs'][name]
        require(json.loads(json.dumps(new).replace(NEW_BASE, OLD_BASE)) == old, 'original card structure changed: ' + name)
    require(schemas[OLD_BASE + 'transport.schema.json']['$defs']['ProfileHello']['properties']['profile']['const'] == 'corral_common_v1', 'v1 profile changed')
    require(schemas[NEW_BASE + 'transport.schema.json']['$defs']['ProfileHello']['properties']['profile']['const'] == 'corral_common_v1_1', 'new profile identity')
    fixture_collection = load(OUT / 'fixtures.json')
    fixture_data = fixture_collection['fixtures']
    unique([f['name'] for f in fixture_data], 'duplicate public fixture name')
    for item in fixture_data:
        validator = Draft202012Validator({'$ref': item['schema']}, registry=registry, format_checker=FormatChecker())
        errors = list(validator.iter_errors(item['value']))
        if item['expect'] == 'schema_reject':
            require(bool(errors), 'schema incorrectly accepts: ' + item['name'])
            STATS['schema_rejection_examples'] = STATS.get('schema_rejection_examples', 0) + 1
            continue
        require(not errors, 'schema incorrectly rejects: ' + item['name'] + (' ' + errors[0].message if errors else ''))
        failure = None
        try:
            semantic(item['value'], base_validation)
        except ValueError as error:
            failure = str(error)
        if item['expect'] == 'semantic_reject':
            require(failure is not None, 'semantic boundary missing: ' + item['name'])
            STATS['semantic_rejection_examples'] = STATS.get('semantic_rejection_examples', 0) + 1
        else:
            require(item['expect'] == 'accept' and failure is None, 'positive example failed: ' + item['name'] + ' ' + str(failure))
            STATS['positive_examples'] = STATS.get('positive_examples', 0) + 1
    values = {f['name']: f['value'] for f in fixture_data}
    for card_type, source in [('QuestionnaireCard', 'question-pending'), ('ThinkingCard', 'thinking-streaming')]:
        fallback = values['legacy-fallback-' + card_type]
        original = values[source]
        for key in ('card_id', 'session_id', 'locator', 'revision'):
            require(fallback[key] == original[key], 'fallback identity drift')
        require(fallback['type'] == 'FallbackRawCard' and fallback['body']['provider_type'] == card_type, 'fallback discriminator')
        blob = fallback['raw_resource']
        raw = json.dumps(original, ensure_ascii=False, separators=(',', ':')).encode()
        require(blob is not None and blob['sha256'] == hashlib.sha256(raw).hexdigest() and blob['size'] == len(raw), 'fallback lost full public content')
    STATS['legacy_fallback_integrity_checks'] = 2
    projections = fixture_collection['projection_cases']
    require(len(projections) == 3, 'missing cross-client downgrade policy cases')
    for case in projections:
        require(case['expected_card'] == 'FallbackRawCard', 'old viewer must receive legal fallback')
        expected = 'none' if case['capable_responders'] else 'cancel_unavailable'
        require(case['expected_native_action'] == expected, 'old viewer must not cancel another capable responder')
    STATS['public_projection_policy_examples'] = len(projections)
    # Normative fixtures are public; this check does not read Tester's private red suite.
    for filename in ('CTR-1.1-CURSOR-INTERACTIONS.md', 'CURSOR-ACP-GO-API-v1.md', 'CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md'):
        require((ROOT / 'contracts' / filename).is_file(), 'missing published handoff document')
    files = sorted(OUT.glob('*.json'))
    report_path = OUT / 'validation-report.json'
    files = [p for p in files if p != report_path]
    docs = [ROOT / 'contracts' / name for name in ('CTR-1.1-CURSOR-INTERACTIONS.md', 'CURSOR-ACP-GO-API-v1.md', 'CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md')]
    files += docs + [Path(__file__)]
    report = {'status': 'PASS', 'scope': 'Offline versioned schema, public cross-field examples, fallback integrity and immutable-v1 verification only. No private Go red suite or runtime/UI/performance acceptance was executed.',
              'statistics': STATS, 'files': {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in files}}
    report_path.write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
    print(json.dumps({'status': 'PASS', 'statistics': STATS, 'report': str(report_path)}, ensure_ascii=False))


if __name__ == '__main__':
    main()
