import test from 'node:test';
import assert from 'node:assert/strict';
import { HostSessionFacade, SurfaceBulkQueue } from '../js/structured-session.js';

const host_id = 'AAAQEAYEAUDAOCAJBIFQYDIOB4', session_id = '11111111-1111-4111-8111-111111111111', stream_id = '22222222-2222-4222-8222-222222222222', epoch = '33333333-3333-4333-8333-333333333333';
const hex = n => n.toString(16).padStart(16, '0');
const gate = () => { let resolve; const promise = new Promise(r => { resolve = r; }); return { promise, resolve }; };
const page = { session_id, stream_id, snapshot_seq: hex(0), snapshot_token: 'snapshot', items: [], before: null, after: null, has_before: false, has_after: false, retained_from_locator: null, history_complete: true, tail_locator: null };
const event = seq => ({ session_id, stream_id, seq: hex(seq), kind: 'append', locator: hex(seq), revision: hex(1), item: { locator: hex(seq), revision: hex(1), role: 'assistant', created_at: '2026-01-01T00:00:00.000Z', content: { kind: 'text', text: 'offline fixture' } } });
function fixture() {
  const authority = { host_id, epoch, profile: 'corral_common_v1_1', readable: true, serverNow: Date.parse('2026-01-01T00:00:00.000Z') };
  const checkpoints = [], snapshots = [], acks = [], windows = [], subscriptions = []; let closed = 0, failStorage = false;
  const port = {
    authority: () => authority,
    window: async request => { windows.push(request); return JSON.stringify(page); },
    subscribe: async (payload, receive) => { subscriptions.push({ payload, receive }); return () => { closed++; }; },
    ack: receipt => { acks.push(receipt); },
    blob: async () => { throw new Error('fixture resource not installed'); },
  };
  const persistence = { read: () => null, commit: checkpoint => { if (failStorage) throw new Error('fixture disk full'); checkpoints.push(checkpoint); } };
  const facade = new HostSessionFacade({ host_id, port, persistence });
  return { facade, port, authority, checkpoints, snapshots, acks, windows, subscriptions, closed: () => closed, failStorage: () => { failStorage = true; } };
}
test('shared bulk admission permits only two actual requests and releases ownership on completion', async () => {
  const queue = new SurfaceBulkQueue(), gates = [gate(), gate(), gate()], started = [gate(), gate(), gate()];
  const tasks = gates.map((g, i) => queue.run(() => { started[i].resolve(); return g.promise; }));
  await Promise.all([started[0].promise, started[1].promise]); assert.equal(queue.active, 2); assert.equal(queue.waiters.length, 1);
  gates[0].resolve(); await started[2].promise; assert.equal(queue.active, 2);
  gates[1].resolve(); gates[2].resolve(); await Promise.all(tasks); assert.equal(queue.active, 0); assert.equal(queue.waiters.length, 0);
});
test('real checkpoint port precedes contiguous receipt; local close never emits native cancellation', async () => {
  const f = fixture(), session = f.facade.session(session_id, { onSnapshot: s => f.snapshots.push(s) }); await session.open();
  assert.equal(f.windows[0].request.limit, 32); assert.equal(f.windows[0].request.max_bytes, 65536);
  assert.equal(f.subscriptions[0].payload.after_seq, hex(0));
  await session.receive({ kind: 'window_event', raw: JSON.stringify(event(2)), wireBytes: 300 }); assert.equal(f.acks.length, 0);
  await session.receive({ kind: 'window_event', raw: JSON.stringify(event(1)), wireBytes: 300 });
  assert.equal(f.checkpoints.at(-1).cursor, hex(2)); assert.deepEqual(f.acks.at(-1), { session_id, stream_id, seq: hex(2), bytes: 600 });
  session.close(); assert.equal(f.closed(), 1); assert.equal(f.facade.bulk.active, 0);
});
test('failed checkpoint and stale open generation cannot acknowledge or replace readable cache', async () => {
  const f = fixture(), session = f.facade.session(session_id); await session.open(); f.failStorage();
  await assert.rejects(session.receive({ kind: 'window_event', raw: JSON.stringify(event(1)), wireBytes: 300 }));
  assert.equal(f.acks.length, 0); assert.equal(session.store.snapshot.cursor, hex(0));
  const pending = gate(), g = fixture(); g.port.window = () => pending.promise;
  const delayed = g.facade.session(session_id), opened = delayed.open(); delayed.close(); pending.resolve(JSON.stringify(page));
  assert.equal(await opened, null); assert.equal(g.subscriptions.length, 0);
});
test('authorized Blob stream verifies actual size/MIME/hash and never accepts arbitrary URLs', async () => {
  const f = fixture(), data = new TextEncoder().encode('fixture public text');
  const hash = [...new Uint8Array(await crypto.subtle.digest('SHA-256', data))].map(n => n.toString(16).padStart(2, '0')).join('');
  const blob = { path: `/v1/blobs/${hash}`, size: data.length, sha256: hash, media_type: 'text/plain', expires_at: '2026-01-01T00:00:05.000Z' };
  let reads = 0;
  f.port.blob = async request => { reads++; assert.equal(request.path, blob.path); return { status: 200, media_type: 'text/plain', body: (async function* () { yield data; })() }; };
  const result = await f.facade.readBlob(blob); assert.equal(result.verified, 'full'); assert.deepEqual(result.bytes, data);
  await assert.rejects(f.facade.readBlob({ ...blob, path: 'https://untrusted.invalid/resource' })); assert.equal(reads, 1);
  f.port.blob = async () => ({ status: 200, media_type: 'text/plain', body: (async function* () { yield data.slice(1); })() });
  await assert.rejects(f.facade.readBlob(blob)); assert.equal(f.facade.bulk.active, 0);
});
