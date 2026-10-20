import { test } from 'node:test';
import assert from 'node:assert/strict';

import { HostSessionFacade, SurfaceBulkQueue } from '../js/structured-session.js';
import { cards, HEX, UUID, UUID2 } from './surface-test-support.js';

const HOST = 'AAAAAAAAAAAAAAAAAAAAAAAAAA';
const HASH_HELLO = '2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824';

function sessionPage() {
  const card = structuredClone(cards().FallbackRawCard);
  card.locator = '0000000000000002'; card.revision = HEX;
  return {
    session_id: UUID, stream_id: UUID2, snapshot_seq: HEX, snapshot_token: 'snapshot-1',
    items: [{ locator: card.locator, revision: card.revision, role: 'assistant', created_at: '2026-10-20T12:00:00.000Z', content: { kind: 'card', card } }],
    before: card.locator, after: card.locator, has_before: false, has_after: false,
    retained_from_locator: null, history_complete: true, tail_locator: card.locator,
  };
}

function portHarness(page = sessionPage()) {
  const state = { callbacks: [], requests: [], acks: [], cleanup: 0, epoch: '44444444-4444-4444-8444-444444444444' };
  const port = {
    authority: () => ({ host_id: HOST, profile: 'corral_common_v1_1', readable: true, epoch: state.epoch, serverNow: 0 }),
    window: async request => { state.requests.push(request); return JSON.stringify(page); },
    subscribe: async (_request, callback) => { state.callbacks.push(callback); return () => { state.cleanup += 1; }; },
    ack: receipt => state.acks.push(receipt),
    blob: async () => ({ status: 200, media_type: 'text/plain', body: (async function* () { yield new TextEncoder().encode('hello'); })() }),
  };
  const saved = new Map();
  const persistence = { read: () => null, commit: checkpoint => saved.set(checkpoint.key.session_id, checkpoint) };
  const facade = new HostSessionFacade({ host_id: HOST, port, persistence });
  return { state, port, facade, persistence, saved };
}

test('CUI-06/CUI-07/CUI-08/CUI-23 StructuredSession opens bounded window, subscribes, and ACKs only committed events', async () => {
  const h = portHarness(); const snapshots = []; const diagnostics = [];
  const session = h.facade.session(UUID, { onSnapshot: (snapshot, meta) => snapshots.push({ snapshot, meta }), onDiagnostic: diagnostic => diagnostics.push(diagnostic) });
  const opened = await session.open();
  assert.equal(opened.items.length, 1);
  assert.deepEqual(h.state.requests[0].request.anchor, { mode: 'tail' });
  assert.equal(h.state.requests[0].request.limit, 32);
  assert.equal(h.state.callbacks.length, 1);
  const updated = structuredClone(sessionPage());
  updated.items[0].locator = '0000000000000003'; updated.items[0].revision = '0000000000000002';
  updated.items[0].content.card.locator = updated.items[0].locator;
  updated.items[0].content.card.revision = updated.items[0].revision;
  const rawEvent = JSON.stringify({ session_id: UUID, stream_id: UUID2, seq: '0000000000000002', kind: 'append', locator: updated.items[0].locator, revision: updated.items[0].revision, item: updated.items[0] });
  await h.state.callbacks[0]({ kind: 'window_event', raw: rawEvent, wireBytes: rawEvent.length });
  assert.equal(h.state.acks.length, 1);
  assert.equal(h.state.acks[0].seq, '0000000000000002');
  assert.equal(snapshots.at(-1).snapshot.items.length, 2);
  assert.equal(diagnostics.length, 0);
  session.close();
  assert.equal(h.state.cleanup, 1);
});

test('CUI-21/CUI-22 readBlob verifies bounded full bytes, MIME, hash, expiry, and no redirects', async () => {
  const h = portHarness();
  const blob = { path: `/v1/blobs/${HASH_HELLO}`, size: 5, sha256: HASH_HELLO, media_type: 'text/plain', expires_at: '2026-10-20T12:00:00.000Z' };
  const result = await h.facade.readBlob(blob);
  assert.equal(result.verified, 'full');
  assert.equal(new TextDecoder().decode(result.bytes), 'hello');
  h.port.blob = async () => ({ status: 200, media_type: 'text/plain', redirected: true, body: (async function* () { yield new TextEncoder().encode('hello'); })() });
  await assert.rejects(() => h.facade.readBlob(blob));
  h.port.blob = async () => ({ status: 200, media_type: 'text/plain', body: (async function* () { yield new TextEncoder().encode('nope'); })() });
  await assert.rejects(() => h.facade.readBlob(blob));
});

test('CUI-06/CUI-21 SurfaceBulkQueue has two active requests and aborts queued work', async () => {
  const queue = new SurfaceBulkQueue(); let active = 0; let peak = 0; let started = 0; let startThird;
  const thirdStarted = new Promise(resolve => { startThird = resolve; });
  const release = [];
  const run = () => queue.run(() => new Promise(resolve => { active += 1; started += 1; peak = Math.max(peak, active); if (started === 3) startThird(); release.push(() => { active -= 1; resolve('ok'); }); }));
  const first = run(); const second = run(); const third = run();
  await Promise.resolve();
  assert.equal(queue.active, 2);
  assert.equal(peak, 2);
  const abort = new AbortController(); const fourth = queue.run(() => Promise.resolve('never'), abort.signal); abort.abort();
  await assert.rejects(fourth);
  release.shift()(); release.shift()();
  await thirdStarted;
  release.shift()();
  assert.deepEqual(await Promise.all([first, second, third]), ['ok', 'ok', 'ok']);
});
