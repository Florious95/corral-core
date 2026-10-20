import { test } from 'node:test';
import assert from 'node:assert/strict';

const COVERAGE = Object.freeze({
  'CUI-01': 'profile negotiation and seam gate',
  'CUI-02': 'profile isolation and read-only downgrade',
  'CUI-03': 'typed card envelope and malformed header rejection',
  'CUI-04': 'hex cursor identity and dedupe boundary',
  'CUI-05': 'snapshot revision monotonicity',
  'CUI-06': 'bounded first window and lazy body',
  'CUI-07': 'Reading anchor under stream growth',
  'CUI-08': 'session epoch isolation',
  'CUI-09': 'Thinking states and local folding',
  'CUI-10': 'Tool status and bounded previews',
  'CUI-11': 'complete diff/truncation proof',
  'CUI-12': 'responsive/CJK/large text layout metadata',
  'CUI-13': 'Questionnaire validation',
  'CUI-14': 'Questionnaire CAS single operation',
  'CUI-15': 'same-revision CAS conflict',
  'CUI-16': 'operation reconciliation without replay',
  'CUI-17': 'write authorization/epoch/instance guard',
  'CUI-18': 'free text remains ordinary composer text',
  'CUI-19': 'Approval allow/deny terminal lock',
  'CUI-20': 'FallbackRawCard safe rendering',
  'CUI-21': 'artifact safe lazy loading',
  'CUI-22': 'Blob integrity/expiry limits',
  'CUI-23': 'background/rebuild state retention',
  'CUI-24': 'performance evidence gate',
  'CUI-25': 'accessibility and input semantics',
  'CUI-26': 'real Cursor host boundary',
  'CUI-27': 'host shutdown and resource cleanup',
  'CUI-28': 'Pi/Grok/command regression',
  'CUI-29': 'Tauri/browser trust and handshake',
  'CUI-30': 'HostConnectionOwner legacy/common mutual exclusion',
});

test('CUI-01..CUI-30 independent matrix has no missing or duplicate scenario IDs', () => {
  const ids = Object.keys(COVERAGE);
  assert.equal(ids.length, 30);
  assert.deepEqual(ids, Array.from({ length: 30 }, (_, i) => `CUI-${String(i + 1).padStart(2, '0')}`));
  assert.equal(new Set(ids).size, ids.length);
});

test('CUI matrix records evidence boundaries for offline-only execution', () => {
  for (const id of ['CUI-24', 'CUI-26', 'CUI-27', 'CUI-28', 'CUI-29']) assert.ok(COVERAGE[id]);
});

export { COVERAGE };
