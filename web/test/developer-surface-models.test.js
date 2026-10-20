import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { SurfaceCodec, parseSurface, nextHex } from '../js/surface-protocol.js';
import { SurfaceStore } from '../js/surface-store.js';
import { ViewportReducer } from '../js/surface-viewport.js';

// Published synthetic contract examples only. This is Developer-owned, not blind acceptance.
const docs = new URL('../../server/docs/', import.meta.url);
const base = JSON.parse(readFileSync(new URL('examples/fixtures.json', docs))).fixtures;
const incremental = JSON.parse(readFileSync(new URL('schemas/1.1/fixtures.json', docs))).fixtures.filter(f => f.schema?.includes('/v1.1/'));
test('surface codec admits/rejects published card examples in the correct profile', () => {
  let accepted = 0, rejected = 0;
  for (const f of [...base, ...incremental]) {
    if (!f.schema?.includes('surface.schema.json') || !f.schema.endsWith('Card')) continue;
    if (f.valid === true || f.expect === 'accept') { SurfaceCodec.decodeCard(JSON.stringify(f.value)); accepted++; }
    else { assert.throws(() => SurfaceCodec.decodeCard(JSON.stringify(f.value)), f.name); rejected++; }
  }
  assert.ok(accepted >= 7); assert.ok(rejected > 0);
});
test('canonical unsigned hex and strict lexical/resource admission', () => {
  assert.equal(nextHex('7fffffffffffffff'), '8000000000000000');
  assert.throws(() => nextHex('ffffffffffffffff'));
  assert.throws(() => parseSurface('{"a":1,"\\u0061":2}'));
  assert.throws(() => parseSurface('["\\ud800"]'));
  assert.throws(() => parseSurface('['.repeat(66) + '0' + ']'.repeat(66)));
  assert.throws(() => parseSurface(' '.repeat(16385), 16384));
  assert.throws(() => SurfaceCodec.assertProfile('conversation_v1'));
  assert.equal(SurfaceCodec.provider('cursor'), 'cursor');
  assert.throws(() => SurfaceCodec.provider('claude'));
});
const session = '11111111-1111-4111-8111-111111111111';
const stream = '22222222-2222-4222-8222-222222222222';
const key = { host_id: 'AAAQEAYEAUDAOCAJBIFQYDIOB4', session_id: session, stream_id: stream };
const hex = n => n.toString(16).padStart(16, '0');
const row = (loc, rev, text = 'fixture') => ({ locator: hex(loc), revision: hex(rev), role: 'assistant', created_at: '2026-01-01T00:00:00.000Z', content: { kind: 'text', text } });
const page = (items = [], seq = hex(0)) => ({ session_id: session, stream_id: stream, snapshot_seq: seq, snapshot_token: 'snapshot', items, before: items[0]?.locator ?? null, after: items.at(-1)?.locator ?? null, has_before: false, has_after: false, retained_from_locator: null, history_complete: true, tail_locator: items.at(-1)?.locator ?? null });
const event = (seq, kind, loc, rev, text) => ({ session_id: session, stream_id: stream, seq: hex(seq), kind, locator: hex(loc), revision: hex(rev), ...(kind === 'delete' ? {} : { item: row(loc, rev, text) }) });
test('atomic checkpoint, gap closure, delayed snapshot, tombstones and conflict', () => {
  const durable = []; const store = new SurfaceStore({ key, commit: checkpoint => durable.push(checkpoint) });
  store.applyWindow(page([row(1, 1)]));
  assert.equal(store.applyEvent(event(2, 'delete', 1, 3)).ackSeq, hex(0));
  assert.equal(store.applyEvent(event(1, 'replace', 1, 2, 'new')).ackSeq, hex(2));
  assert.equal(store.snapshot.items.length, 0);
  store.applyWindow(page([row(1, 1)])); assert.equal(store.snapshot.items.length, 0);
  assert.equal(store.snapshot.cursor, hex(2)); assert.equal(durable.at(-1).cursor, hex(2));
  store.applyEvent(event(3, 'append', 2, 1));
  assert.throws(() => store.applyEvent(event(4, 'replace', 2, 1, 'conflicting')));
  assert.equal(store.snapshot.cursor, hex(3));
});
test('storage failure cannot return an ack or mutate the durable projection', () => {
  let fail = false;
  const store = new SurfaceStore({ key, commit: () => { if (fail) throw new Error('fixture full disk'); } });
  store.applyWindow(page()); fail = true;
  assert.throws(() => store.applyEvent(event(1, 'append', 1, 1)));
  assert.equal(store.snapshot.cursor, hex(0)); assert.equal(store.snapshot.items.length, 0);
  fail = false; assert.equal(store.applyEvent(event(1, 'append', 1, 1)).ackSeq, hex(1));
});
test('bounded live cache preserves its semantic anchor', () => {
  const store = new SurfaceStore({ key, commit: () => {}, maxItems: 3 });
  store.applyWindow(page()); store.anchor = hex(2);
  for (let i = 1; i <= 100; i++) store.applyEvent(event(i, 'append', i, 1));
  assert.equal(store.snapshot.items.length, 3); assert.ok(store.snapshot.items.some(i => i.locator === hex(2)));
  assert.equal(store.snapshot.cursor, hex(100));
});
test('Reading survives streaming/height changes and duplicate replace does not add unread', () => {
  let { state } = ViewportReducer.reduce(ViewportReducer.initial(), { type: 'opened', follow: true });
  ({ state } = ViewportReducer.reduce(state, { type: 'read', anchor: { locator: hex(2), offset_dp: 12 } }));
  const effect = ViewportReducer.reduce(state, { type: 'items', appended: [hex(3), hex(4)] }); state = effect.state;
  assert.equal(effect.scrollToTail, false); assert.deepEqual(effect.restoreAnchor, { locator: hex(2), offset_dp: 12 });
  ({ state } = ViewportReducer.reduce(state, { type: 'layout', appended: [hex(4)] })); assert.equal(state.unreadCount, 2);
  ({ state } = ViewportReducer.reduce(state, { type: 'bottom', distanceRows: 0, gestureEnded: false, explicit: false })); assert.equal(state.mode, 'Reading');
  ({ state } = ViewportReducer.reduce(state, { type: 'suspend' }));
  ({ state } = ViewportReducer.reduce(state, { type: 'resume' })); assert.equal(state.mode, 'Reading');
  ({ state } = ViewportReducer.reduce(state, { type: 'bottom', distanceRows: 0, gestureEnded: true, explicit: true }));
  assert.equal(state.mode, 'Follow'); assert.equal(state.unreadCount, 0);
});
