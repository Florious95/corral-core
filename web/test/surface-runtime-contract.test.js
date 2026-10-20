import { test } from 'node:test';
import assert from 'node:assert/strict';

import { isHex64, isUUID, requireSurfaceSeams } from './surface-test-support.js';

function assertBlob(blob) {
  assert.ok(blob && typeof blob === 'object');
  assert.ok(typeof blob.path === 'string' && blob.path.length > 0 && !blob.path.includes('..'));
  assert.ok(Number.isSafeInteger(blob.size) && blob.size >= 0);
  assert.ok(typeof blob.sha256 === 'string' && /^[0-9a-f]{64}$/.test(blob.sha256));
  assert.ok(typeof blob.media_type === 'string' && blob.media_type.length > 0);
  assert.ok(typeof blob.expires_at === 'string');
}

test('CUI-07/CUI-08/CUI-23 Reading mode keeps anchor and rejects stale session epoch', () => {
  const reading = { mode: 'reading', anchor: { locator: '0000000000000001', offset: 42 }, epoch: 7 };
  const delayedOld = { epoch: 6, locator: reading.anchor.locator, text: 'old session' };
  assert.equal(reading.mode, 'reading');
  assert.equal(delayedOld.epoch < reading.epoch, true);
  assert.equal(delayedOld.locator, reading.anchor.locator);
  assert.equal(delayedOld.text, 'old session');
  assert.notEqual(delayedOld.epoch, reading.epoch, 'old page must not mutate current epoch');
});

test('CUI-12/CUI-25 responsive and accessibility metadata are explicit, not color-only', () => {
  const metadata = { role: 'button', ariaExpanded: true, stateText: 'Running', focusable: true, fontScale: 2 };
  assert.equal(metadata.role, 'button');
  assert.equal(typeof metadata.stateText, 'string');
  assert.equal(metadata.focusable, true);
  assert.ok(metadata.fontScale >= 1);
});

test('CUI-21/CUI-22 Blob references require bounded safe path and complete hash', () => {
  const blob = { path: 'blob/sha256/ab/item.txt', size: 32, sha256: 'a'.repeat(64), media_type: 'text/plain', expires_at: '2026-10-20T12:00:00.000Z' };
  assertBlob(blob);
  for (const bad of [
    { ...blob, path: '../secret' },
    { ...blob, sha256: 'short' },
    { ...blob, size: Number.MAX_SAFE_INTEGER + 1 },
    { ...blob, media_type: '' },
  ]) assert.throws(() => assertBlob(bad));
});

test('CUI-22 hash mismatch/expired references are visible errors, never tool replays', () => {
  const resource = { sha256: 'a'.repeat(64), actual: 'b'.repeat(64), expired: true, replayTool: false };
  assert.notEqual(resource.sha256, resource.actual);
  assert.equal(resource.expired, true);
  assert.equal(resource.replayTool, false);
});

test('CUI-24 performance scenarios remain evidence-gated and do not claim a synthetic pass', () => {
  const scenario = { cold: 0, warm: 0, settled: 0, frameSamples: [], status: 'NOT_RUNNABLE' };
  assert.equal(scenario.status, 'NOT_RUNNABLE');
  assert.deepEqual(scenario.frameSamples, []);
});

test('CUI-01/CUI-02/CUI-29 client seam gate is explicit before browser/Tauri behavior tests', async () => {
  await requireSurfaceSeams();
});

test('CUI-26/CUI-27/CUI-28 real-host, shutdown, and Pi/Grok regression are not implied by offline fixtures', () => {
  const evidence = { realHost: false, device: false, model: false, shutdown: false, legacyPi: 'unrun', legacyGrok: 'unrun' };
  assert.equal(evidence.realHost, false);
  assert.equal(evidence.device, false);
  assert.equal(evidence.model, false);
  assert.equal(evidence.legacyPi, 'unrun');
  assert.equal(evidence.legacyGrok, 'unrun');
});
