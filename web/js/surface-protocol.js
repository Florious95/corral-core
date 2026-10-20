/* Versioned 1.1 admission only; deliberately independent of the legacy validator.
 * @contract complete bounded JSON -> immutable typed facts, or a content-free protocol error.
 * @inv invalid/unknown wire is never fabricated into an ack-able fallback; no network or native action.
 */
export class SurfaceProtocolError extends Error {
  constructor(code) { super(code); this.name = 'SurfaceProtocolError'; this.code = code; }
}
const fail = code => { throw new SurfaceProtocolError(code); };
export const requireSurface = (ok, code) => { if (!ok) fail(code); };
export const PROFILE = 'corral_common_v1_1';
export const bytes = text => new TextEncoder().encode(text).length;
const scalar = text => {
  for (let i = 0; i < text.length; i++) {
    const ch = text.charCodeAt(i);
    if (ch >= 0xd800 && ch <= 0xdbff) {
      const next = text.charCodeAt(++i); requireSurface(next >= 0xdc00 && next <= 0xdfff, 'INVALID_UNICODE');
    } else requireSurface(ch < 0xdc00 || ch > 0xdfff, 'INVALID_UNICODE');
  }
};
const text = (max, min = 0, pattern = null) => v => {
  requireSurface(typeof v === 'string', 'STRING_REQUIRED'); scalar(v);
  requireSurface([...v].length >= min && [...v].length <= max && (!pattern || pattern.test(v)), 'STRING_CONSTRAINT');
};
export const hex64 = text(16, 16, /^[0-9a-f]{16}$/);
export const uuid = text(36, 36, /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
export const hostId = text(26, 26, /^[A-Z2-7]{25}[AEIMQUY4]$/);
const opaque = text(255, 1, /^[A-Za-z0-9._~-]+$/);
const int = (min, max) => v => requireSurface(Number.isSafeInteger(v) && v >= min && v <= max, 'INTEGER_CONSTRAINT');
const bool = v => requireSurface(typeof v === 'boolean', 'BOOLEAN_REQUIRED');
const one = (...values) => v => requireSurface(values.includes(v), 'ENUM_CONSTRAINT');
const nullable = validator => v => { if (v !== null) validator(v); };
const list = (validator, min, max) => v => {
  requireSurface(Array.isArray(v) && v.length >= min && v.length <= max, 'ARRAY_CONSTRAINT'); v.forEach(validator);
};
const unique = v => requireSurface(new Set(v).size === v.length, 'DUPLICATE_ID');
export const shape = (v, fields) => {
  requireSurface(v !== null && typeof v === 'object' && !Array.isArray(v), 'OBJECT_REQUIRED');
  requireSurface(Object.keys(v).length === Object.keys(fields).length && Object.keys(fields).every(k => Object.hasOwn(v, k)), 'EXACT_FIELDS');
  for (const [key, validator] of Object.entries(fields)) validator(v[key]);
};
const time = v => {
  text(24, 24, /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$/)(v);
  requireSurface(Number.isFinite(Date.parse(v)) && new Date(v).toISOString() === v, 'TIMESTAMP_CONSTRAINT');
};
const path = v => {
  text(1024, 1)(v);
  requireSurface(!v.startsWith('/') && !/^[A-Za-z]:/.test(v) && !/[\\\x00-\x1f]/.test(v) && !v.split('/').includes('..'), 'RELATIVE_PATH');
};
export const validateBlob = v => {
  shape(v, { path: text(74, 74, /^\/v1\/blobs\/[0-9a-f]{64}$/), size: int(0, 67108864), sha256: text(64, 64, /^[0-9a-f]{64}$/), media_type: text(127, 1, /^[a-z0-9!#$&^_.+-]+\/[a-z0-9!#$&^_.+-]+$/), expires_at: time });
  requireSurface(v.path === `/v1/blobs/${v.sha256}`, 'BLOB_HASH_PATH');
};
export const validateError = v => shape(v, {
  code: one('BAD_REQUEST', 'UNSUPPORTED_VERSION', 'UNSUPPORTED_CAPABILITY', 'UNAUTHORIZED', 'FORBIDDEN', 'HOST_MISMATCH', 'KEY_MISMATCH', 'INVALID_SIGNATURE', 'CHALLENGE_EXPIRED', 'CHALLENGE_REPLAY', 'PAIR_USED', 'PAIR_EXPIRED', 'RATE_LIMITED', 'PATH_UNAVAILABLE', 'MIGRATION_CONFLICT', 'STALE_EPOCH', 'FRAME_TOO_LARGE', 'BACKPRESSURE', 'CURSOR_INVALID', 'STREAM_RESET', 'HISTORY_GONE', 'NOT_FOUND', 'REVISION_CONFLICT', 'PROVIDER_UNAVAILABLE', 'PROVIDER_TIMEOUT', 'UNSUPPORTED_OPERATION', 'DISCOVERY_BUDGET', 'APPROVAL_EXPIRED', 'APPROVAL_RESOLVED', 'INPUT_UNKNOWN', 'STORAGE_FULL', 'RESOURCE_TOO_LARGE', 'HASH_MISMATCH', 'INTERNAL', 'INTERACTION_EXPIRED', 'INTERACTION_RESOLVED', 'INVALID_ANSWER', 'CONFIG_CONFLICT', 'MODEL_NOT_AUTHORIZED'),
  message: text(512), request_id: nullable(uuid), retryable: bool, retry_after_ms: int(0, 60000), outcome: one('not_applied', 'applied', 'unknown', 'not_applicable'),
});
export const validateOperation = v => shape(v, { operation_id: uuid, state: one('pending', 'applied', 'not_applied', 'unknown'), result_resource: nullable(validateBlob), error: nullable(validateError), expires_at: time });
const line = v => shape(v, { kind: one('context', 'add', 'remove'), text: text(2048) });
const hunk = v => {
  shape(v, { old_start: int(0, 2147483647), old_lines: int(0, 2147483647), new_start: int(0, 2147483647), new_lines: int(0, 2147483647), lines: list(line, 0, 200) });
  requireSurface(v.lines.filter(l => l.kind !== 'add').length === v.old_lines && v.lines.filter(l => l.kind !== 'remove').length === v.new_lines, 'HUNK_COUNTS');
};
const diffFile = v => {
  shape(v, { path, old_path: nullable(path), status: one('added', 'modified', 'deleted', 'renamed'), language: nullable(text(64)), hunks: list(hunk, 0, 20) });
  requireSurface((v.status === 'renamed') === (v.old_path !== null), 'RENAME_PATH');
};
const option = v => shape(v, { option_id: opaque, label: text(512, 1) });
const question = v => {
  shape(v, { question_id: opaque, prompt: text(2048, 1), options: list(option, 1, 32), allow_multiple: bool, required: bool }); unique(v.options.map(o => o.option_id));
};
const answer = v => { shape(v, { question_id: opaque, option_ids: list(opaque, 0, 32) }); unique(v.option_ids); };
export function validateAnswers(questions, answers) {
  list(answer, 0, 16)(answers); unique(answers.map(a => a.question_id));
  for (const a of answers) {
    const q = questions.find(q => q.question_id === a.question_id); requireSurface(!!q, 'UNKNOWN_QUESTION');
    requireSurface(a.option_ids.every(id => q.options.some(o => o.option_id === id)), 'UNADVERTISED_OPTION');
    requireSurface((q.allow_multiple || a.option_ids.length <= 1) && (!q.required || a.option_ids.length > 0), 'ANSWER_CARDINALITY');
  }
  requireSurface(questions.every(q => !q.required || answers.some(a => a.question_id === q.question_id && a.option_ids.length)), 'REQUIRED_ANSWER');
}
const bodies = {
  ToolExecutionCard: v => {
    shape(v, { tool_name: text(128), execution_id: opaque, status: one('queued', 'running', 'succeeded', 'failed', 'cancelled', 'unknown'), input_preview: text(2048), output_preview: text(2048), resources: list(validateBlob, 0, 8), exit_code: nullable(int(-2147483648, 2147483647)), started_at: nullable(time), finished_at: nullable(time) });
    requireSurface(!['queued', 'running'].includes(v.status) || v.exit_code === null, 'UNFINISHED_EXIT');
    requireSurface(v.started_at === null || v.finished_at === null || v.finished_at >= v.started_at, 'TOOL_TIME_ORDER');
  },
  FileDiffCard: v => { shape(v, { files: list(diffFile, 0, 64), truncated: bool, diff_resource: nullable(validateBlob) }); requireSurface(!v.truncated || v.diff_resource !== null, 'TRUNCATED_DIFF_RESOURCE'); },
  ArtifactCard: v => {
    shape(v, { filename: text(255, 1, /^[^/\\\x00-\x1f]+$/), resource: validateBlob, preview_kind: one('text', 'image', 'none'), description: text(1024) });
    requireSurface(!['.', '..'].includes(v.filename), 'ARTIFACT_NAME');
  },
  ApprovalDialog: v => {
    shape(v, { approval_id: uuid, scope_text: text(2048), choices: list(one('allow_once', 'deny'), 2, 2), expires_at: time, state: one('pending', 'allow_once', 'denied', 'expired', 'cancelled') }); unique(v.choices);
  },
  FallbackRawCard: v => shape(v, { provider_type: text(128), reason: one('unsupported', 'invalid', 'oversized', 'capability_unavailable'), text_preview: text(4096) }),
  ThinkingCard: v => {
    shape(v, { segment_id: uuid, instance_id: uuid, turn_id: uuid, source: one('provider_public'), state: one('streaming', 'completed', 'cancelled', 'interrupted', 'failed'), text_preview: text(4096, 1), preview_complete: bool, content_resource: nullable(validateBlob), started_at: time, ended_at: nullable(time), end_reason: nullable(one('text_boundary', 'tool_boundary', 'turn_finished', 'user_cancel', 'transport_lost', 'instance_replaced', 'timeout', 'native_error')) });
    const reasons = { streaming: [null], completed: ['text_boundary', 'tool_boundary', 'turn_finished'], cancelled: ['user_cancel'], interrupted: ['transport_lost', 'instance_replaced', 'timeout'], failed: ['native_error'] };
    requireSurface((v.state === 'streaming') === (v.ended_at === null) && reasons[v.state].includes(v.end_reason), 'THINKING_TERMINAL_EVIDENCE');
    requireSurface(v.ended_at === null || v.ended_at >= v.started_at, 'THINKING_TIME_ORDER');
    requireSurface((v.preview_complete || v.content_resource !== null) && (v.content_resource === null || v.content_resource.media_type === 'text/plain'), 'THINKING_RESOURCE');
  },
  QuestionnaireCard: v => {
    shape(v, { questionnaire_id: uuid, instance_id: uuid, turn_id: uuid, intro: text(4096), questions: list(question, 1, 16), state: one('pending', 'answered', 'skipped', 'cancelled', 'expired'), native_delivery: one('not_sent', 'pending', 'confirmed', 'unknown'), expires_at: time, resolved_at: nullable(time), answers: list(answer, 0, 16), resolution: nullable(one('user_answer', 'user_skip', 'user_cancel', 'timeout', 'native_cancel', 'turn_cancel', 'stream_lost', 'unavailable_client')) });
    unique(v.questions.map(q => q.question_id));
    if (v.state === 'pending') requireSurface(v.resolved_at === null && v.resolution === null && v.native_delivery === 'not_sent' && !v.answers.length, 'QUESTION_PENDING_DATA');
    else {
      const reasons = { answered: ['user_answer'], skipped: ['user_skip'], expired: ['timeout'], cancelled: ['user_cancel', 'native_cancel', 'turn_cancel', 'stream_lost', 'unavailable_client'] };
      requireSurface(v.resolved_at !== null && reasons[v.state].includes(v.resolution), 'QUESTION_TERMINAL_EVIDENCE');
      if (v.state === 'answered') validateAnswers(v.questions, v.answers);
      else requireSurface(v.answers.length === 0, 'QUESTION_NONANSWER_DATA');
    }
  },
};
export function validateCard(v, expected = {}) {
  shape(v, { schema_version: one(1), card_id: uuid, session_id: uuid, locator: hex64, revision: hex64, summary: text(256), raw_resource: nullable(validateBlob), type: one(...Object.keys(bodies)), body: () => {} });
  requireSurface(bytes(JSON.stringify(v)) <= 1048576, 'CARD_BYTE_BUDGET'); bodies[v.type](v.body);
  for (const k of ['session_id', 'locator', 'revision']) requireSurface(expected[k] === undefined || expected[k] === v[k], `CARD_${k.toUpperCase()}_MISMATCH`);
}
const item = (v, session) => {
  shape(v, { locator: hex64, revision: hex64, role: one('user', 'assistant', 'system', 'tool'), created_at: time, content: () => {} });
  const c = v.content;
  requireSurface(c && typeof c.kind === 'string', 'CONTENT_KIND');
  if (c.kind === 'text') shape(c, { kind: one('text'), text: text(4096) });
  else if (c.kind === 'resource') shape(c, { kind: one('resource'), resource: validateBlob, preview_text: text(2048, 1), preview_complete: bool });
  else if (c.kind === 'card') shape(c, { kind: one('card'), card: () => {} });
  else fail('CONTENT_DISCRIMINATOR');
  if (c.kind === 'card') validateCard(c.card, { session_id: session, locator: v.locator, revision: v.revision });
};
export function validateWindow(v) {
  shape(v, { session_id: uuid, stream_id: uuid, snapshot_seq: hex64, snapshot_token: opaque, items: list(x => item(x, v.session_id), 0, 100), before: nullable(hex64), after: nullable(hex64), has_before: bool, has_after: bool, retained_from_locator: nullable(hex64), history_complete: bool, tail_locator: nullable(hex64) });
  const locs = v.items.map(i => i.locator); requireSurface(locs.every((x, i) => !i || x > locs[i - 1]), 'WINDOW_ORDER');
  requireSurface(v.before === (locs[0] ?? null) && v.after === (locs.at(-1) ?? null), 'WINDOW_EDGES');
}
export function validateEvent(v) {
  const fields = { session_id: uuid, stream_id: uuid, seq: hex64, kind: one('append', 'replace', 'delete'), locator: hex64, revision: hex64 };
  if (v?.kind !== 'delete') fields.item = x => item(x, v.session_id);
  shape(v, fields);
  if (v.kind !== 'delete') requireSurface(v.item.locator === v.locator && v.item.revision === v.revision, 'EVENT_COORDINATES');
}
export const freezeSurface = value => {
  if (value && typeof value === 'object' && !Object.isFrozen(value)) { Object.values(value).forEach(freezeSurface); Object.freeze(value); } return value;
};
export const nextHex = value => {
  hex64(value); requireSurface(value !== 'ffffffffffffffff', 'SEQUENCE_EXHAUSTED');
  return (BigInt(`0x${value}`) + 1n).toString(16).padStart(16, '0');
};

/** Duplicate-key and resource guard before JSON.parse (including escaped duplicate names). */
export function parseSurface(source, maxBytes = 1048576) {
  requireSurface(typeof source === 'string' && source.length <= maxBytes && bytes(source) <= maxBytes, 'JSON_BYTE_BUDGET');
  let at = 0, values = 0;
  const space = () => { while (at < source.length && /[ \t\r\n]/.test(source[at])) at++; };
  const take = c => { space(); requireSurface(source[at++] === c, 'JSON_DELIMITER'); };
  const str = () => {
    space(); const start = at; take('"');
    while (at < source.length) {
      const c = source[at++]; if (c === '\\') { requireSurface(at < source.length, 'JSON_ESCAPE'); at++; continue; }
      if (c === '"') { const s = JSON.parse(source.slice(start, at)); scalar(s); return s; }
    }
    fail('JSON_STRING');
  };
  const value = depth => {
    space(); requireSurface(depth <= 64 && ++values <= 65536, 'JSON_CONTAINER_BUDGET');
    if (source[at] === '{') {
      at++; space(); if (source[at] === '}') { at++; return; }
      const keys = new Set();
      while (true) {
        const key = str(); requireSurface(!keys.has(key), 'DUPLICATE_JSON_KEY'); keys.add(key); take(':'); value(depth + 1); space();
        if (source[at] === '}') { at++; return; } take(',');
      }
    } else if (source[at] === '[') {
      at++; space(); if (source[at] === ']') { at++; return; }
      while (true) { value(depth + 1); space(); if (source[at] === ']') { at++; return; } take(','); }
    } else if (source[at] === '"') str();
    else { const start = at; while (at < source.length && !/[,\]} \t\r\n]/.test(source[at])) at++; requireSurface(at > start, 'JSON_VALUE'); }
  };
  try { value(0); space(); requireSurface(at === source.length, 'JSON_TRAILING'); return JSON.parse(source); }
  catch (e) { if (e instanceof SurfaceProtocolError) throw e; fail('INVALID_JSON'); }
}
const decode = (source, validator, max) => { const value = parseSurface(source, max); validator(value); return freezeSurface(value); };
export const SurfaceCodec = Object.freeze({
  profile: PROFILE,
  decodeCard: (source, expected) => decode(source, v => validateCard(v, expected), 1048576),
  decodeWindow: source => decode(source, validateWindow, 1048576),
  decodeEvent: source => decode(source, validateEvent, 1048576),
  validateAnswers,
  decodeOperation: source => decode(source, validateOperation, 16384),
  assertProfile: profile => requireSurface(profile === PROFILE, 'UNSUPPORTED_PROFILE'),
  provider: provider => { one('pi', 'claude_code', 'codex', 'grok', 'cursor', 'unknown')(provider); return provider; },
});
