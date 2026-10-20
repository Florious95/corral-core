import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

export const TEST_DIR = dirname(fileURLToPath(import.meta.url));
export const REPO_ROOT = join(TEST_DIR, '..', '..');
export const UUID = '11111111-1111-4111-8111-111111111111';
export const UUID2 = '22222222-2222-4222-8222-222222222222';
export const HEX = '0000000000000001';
export const TS = '2026-10-20T12:00:00.000Z';

export function publicFixtures() {
  return JSON.parse(readFileSync(join(REPO_ROOT, 'server/docs/schemas/1.1/fixtures.json'), 'utf8')).fixtures;
}

export function isUUID(value) {
  return typeof value === 'string' && /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(value);
}

export function isHex64(value) {
  return typeof value === 'string' && /^[0-9a-f]{16}$/.test(value);
}

export function cardBase(type) {
  return {
    schema_version: 1,
    card_id: UUID,
    session_id: UUID,
    locator: HEX,
    revision: HEX,
    summary: `${type} fixture`,
    raw_resource: null,
    type,
  };
}

export function cards() {
  const tool = {
    ...cardBase('ToolExecutionCard'),
    body: {
      tool_name: 'shell', execution_id: 'exec-1', status: 'running',
      input_preview: 'printf fixture', output_preview: '', resources: [],
      exit_code: null, started_at: TS, finished_at: null,
    },
  };
  const diff = {
    ...cardBase('FileDiffCard'),
    body: {
      files: [{ path: 'src/main.kt', old_path: null, status: 'modified', language: 'kotlin',
        hunks: [{ old_start: 1, old_lines: 1, new_start: 1, new_lines: 2,
          lines: [{ kind: 'remove', text: 'old' }, { kind: 'add', text: 'new' }, { kind: 'add', text: 'line' }] }] }],
      truncated: false, diff_resource: null,
    },
  };
  const questionnaire = {
    ...cardBase('QuestionnaireCard'),
    body: {
      questionnaire_id: UUID, instance_id: UUID2, turn_id: UUID,
      intro: 'Choose a mode', questions: [{ question_id: 'mode', prompt: 'Mode?',
        options: [{ option_id: 'safe', label: 'Safe' }, { option_id: 'fast', label: 'Fast' }],
        allow_multiple: false, required: true }],
      state: 'pending', native_delivery: 'not_sent', expires_at: TS,
      resolved_at: null, answers: [], resolution: null,
    },
  };
  const approval = {
    ...cardBase('ApprovalDialog'),
    body: { approval_id: UUID, scope_text: 'Run fixture command', choices: ['allow_once', 'deny'], expires_at: TS, state: 'pending' },
  };
  const fallback = {
    ...cardBase('FallbackRawCard'),
    body: { provider_type: 'cursor', reason: 'unsupported', text_preview: '{"unknown":true}' },
  };
  const thinking = {
    ...cardBase('ThinkingCard'),
    body: {
      segment_id: UUID, instance_id: UUID2, turn_id: UUID, source: 'provider_public',
      state: 'streaming', text_preview: 'planning fixture', preview_complete: true,
      content_resource: null, started_at: TS, ended_at: null, end_reason: null,
    },
  };
  return { ThinkingCard: thinking, ToolExecutionCard: tool, FileDiffCard: diff, QuestionnaireCard: questionnaire, ApprovalDialog: approval, FallbackRawCard: fallback };
}

const REQUIRED = {
  ToolExecutionCard: ['tool_name', 'execution_id', 'status', 'input_preview', 'output_preview', 'resources', 'exit_code', 'started_at', 'finished_at'],
  FileDiffCard: ['files', 'truncated', 'diff_resource'],
  QuestionnaireCard: ['questionnaire_id', 'instance_id', 'turn_id', 'intro', 'questions', 'state', 'native_delivery', 'expires_at', 'resolved_at', 'answers', 'resolution'],
  ApprovalDialog: ['approval_id', 'scope_text', 'choices', 'expires_at', 'state'],
  FallbackRawCard: ['provider_type', 'reason', 'text_preview'],
  ThinkingCard: ['segment_id', 'instance_id', 'turn_id', 'source', 'state', 'text_preview', 'preview_complete', 'content_resource', 'started_at', 'ended_at', 'end_reason'],
};

export function assertCard(card, expectedType = card?.type) {
  assert.equal(card?.schema_version, 1);
  assert.ok(isUUID(card?.card_id), 'card_id must be UUID');
  assert.ok(isUUID(card?.session_id), 'session_id must be UUID');
  assert.ok(isHex64(card?.locator), 'locator must be fixed hex cursor');
  assert.ok(isHex64(card?.revision), 'revision must be fixed hex revision');
  assert.equal(typeof card?.summary, 'string');
  assert.ok(card?.raw_resource === null || typeof card?.raw_resource === 'object');
  assert.equal(card?.type, expectedType);
  for (const field of REQUIRED[expectedType] ?? []) assert.ok(Object.hasOwn(card.body ?? {}, field), `${expectedType}.${field} required`);
  switch (expectedType) {
    case 'ToolExecutionCard':
      assert.ok(['queued', 'running', 'succeeded', 'failed', 'cancelled', 'unknown'].includes(card.body.status));
      if (['queued', 'running'].includes(card.body.status)) assert.equal(card.body.exit_code, null);
      break;
    case 'FileDiffCard':
      assert.ok(Array.isArray(card.body.files));
      assert.equal(typeof card.body.truncated, 'boolean');
      if (card.body.truncated) assert.ok(card.body.diff_resource, 'truncated diff needs complete resource');
      break;
    case 'ApprovalDialog':
      assert.deepEqual([...card.body.choices].sort(), ['allow_once', 'deny']);
      assert.ok(['pending', 'allow_once', 'denied', 'expired', 'cancelled'].includes(card.body.state));
      break;
    case 'QuestionnaireCard':
      assert.ok(Array.isArray(card.body.questions) && card.body.questions.length > 0);
      assert.ok(['pending', 'answered', 'skipped', 'cancelled', 'expired'].includes(card.body.state));
      assert.ok(['not_sent', 'pending', 'confirmed', 'unknown'].includes(card.body.native_delivery));
      if (card.body.state === 'pending') {
        assert.equal(card.body.resolved_at, null);
        assert.equal(card.body.resolution, null);
        assert.equal(card.body.answers.length, 0);
        assert.equal(card.body.native_delivery, 'not_sent');
      }
      break;
    case 'ThinkingCard':
      assert.equal(card.body.source, 'provider_public');
      if (card.body.state === 'streaming') {
        assert.equal(card.body.ended_at, null);
        assert.equal(card.body.end_reason, null);
      }
      break;
    case 'FallbackRawCard':
      assert.ok(['unsupported', 'invalid', 'oversized', 'capability_unavailable'].includes(card.body.reason));
      assert.ok(card.body.text_preview.length > 0, 'fallback must remain readable');
      break;
    default:
      assert.fail(`unexpected card type ${expectedType}`);
  }
  return card;
}

export function assertRejectedMutation(fn, label) {
  assert.throws(fn, undefined, `${label} must be rejected`);
}

export function actionState(card, action) {
  const next = structuredClone(card);
  if (card.type === 'ApprovalDialog') {
    if (card.body.state !== 'pending') throw new Error('approval is terminal');
    if (action === 'allow_once') next.body.state = 'allow_once';
    else if (action === 'deny') next.body.state = 'denied';
    else throw new Error('unknown approval action');
  } else if (card.type === 'QuestionnaireCard') {
    if (card.body.state !== 'pending') throw new Error('questionnaire is terminal');
    if (action === 'skip') { next.body.state = 'skipped'; next.body.resolution = 'user_skip'; }
    else if (action === 'cancel') { next.body.state = 'cancelled'; next.body.resolution = 'user_cancel'; }
    else throw new Error('answers require dispatcher/CAS');
  }
  next.body.native_delivery = 'pending';
  return next;
}

export async function requireSurfaceSeams() {
  const paths = [
    '../js/surface-protocol.js', '../js/surface-store.js', '../js/surface-viewport.js',
    '../js/surface-cards.js', '../js/surface-actions.js', '../js/structured-session.js',
  ];
  const missing = [];
  const modules = {};
  for (const path of paths) {
    try { modules[path] = await import(path); }
    catch (error) { missing.push(`${path}: ${error.code ?? error.message}`); }
  }
  assert.equal(missing.length, 0, `CUI baseline missing documented client seams:\n${missing.join('\n')}`);
  return modules;
}
