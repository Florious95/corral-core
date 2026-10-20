import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SurfaceCodec, SurfaceProtocolError, nextHex, parseSurface } from '../js/surface-protocol.js';
import { SurfaceStore } from '../js/surface-store.js';
import { ViewportReducer } from '../js/surface-viewport.js';
import { cards, HEX, UUID, UUID2 } from './surface-test-support.js';

const HOST = 'AAAAAAAAAAAAAAAAAAAAAAAAA A'.replace(' ', '');
const STREAM = UUID2;
const CARD_LOCATOR = '0000000000000002';
const CARD_REVISION = '0000000000000001';

function item(card = cards().FallbackRawCard, locator = CARD_LOCATOR, revision = CARD_REVISION) {
  const value = structuredClone(card);
  value.locator = locator;
  value.revision = revision;
  if (value.content?.kind === 'card') {
    value.content.card.locator = locator;
    value.content.card.revision = revision;
  }
  return { locator, revision, role: 'assistant', created_at: '2026-10-20T12:00:00.000Z', content: { kind: 'card', card: value } };
}

function windowPage(items = [item()]) {
  return {
    session_id: UUID, stream_id: STREAM, snapshot_seq: HEX, snapshot_token: 'snapshot-1', items,
    before: items[0]?.locator ?? null, after: items.at(-1)?.locator ?? null,
    has_before: false, has_after: false, retained_from_locator: null,
    history_complete: true, tail_locator: items.at(-1)?.locator ?? null,
  };
}

function event(kind, seq, locator = CARD_LOCATOR, revision = CARD_REVISION, value = item()) {
  const result = { session_id: UUID, stream_id: STREAM, seq, kind, locator, revision };
  if (kind !== 'delete') result.item = { ...value, locator, revision };
  return result;
}

function assertDeepFrozen(value) {
  assert.ok(Object.isFrozen(value));
  if (value && typeof value === 'object') for (const child of Object.values(value)) assertDeepFrozen(child);
}

test('CUI-03/CUI-04/CUI-09..13 SurfaceCodec accepts six cards and deeply freezes decoded facts', () => {
  for (const [type, card] of Object.entries(cards())) {
    const decoded = SurfaceCodec.decodeCard(JSON.stringify(card), { session_id: UUID, locator: card.locator, revision: card.revision });
    assert.equal(decoded.type, type);
    assertDeepFrozen(decoded);
  }
  assert.equal(SurfaceCodec.provider('cursor'), 'cursor');
  assert.equal(SurfaceCodec.profile, 'corral_common_v1_1');
});

test('CUI-03/CUI-20 invalid/unknown/duplicate wire is rejected without fallback ack', () => {
  assert.throws(() => SurfaceCodec.decodeCard(JSON.stringify({ ...cards().FallbackRawCard, type: 'FutureCard' })), (error) => error instanceof SurfaceProtocolError);
  assert.throws(() => parseSurface('{"x":1,"x":2}'), (error) => error instanceof SurfaceProtocolError);
  assert.throws(() => SurfaceCodec.decodeCard(`${JSON.stringify(cards().FallbackRawCard)} trailing`), (error) => error instanceof SurfaceProtocolError);
});

test('CUI-13 Questionnaire validateAnswers enforces required single/multiple choice', () => {
  const questions = cards().QuestionnaireCard.body.questions;
  assert.deepEqual(SurfaceCodec.validateAnswers(questions, [{ question_id: 'mode', option_ids: ['safe'] }]), undefined);
  const multiple = structuredClone(questions);
  multiple[0].allow_multiple = true;
  assert.equal(SurfaceCodec.validateAnswers(multiple, [{ question_id: 'mode', option_ids: ['safe', 'fast'] }]), undefined);
  for (const answers of [
    [],
    [{ question_id: 'mode', option_ids: ['safe', 'safe'] }],
    [{ question_id: 'mode', option_ids: ['other'] }],
    [{ question_id: 'other', option_ids: ['safe'] }],
    [{ question_id: 'mode', option_ids: ['safe', 'fast'] }],
  ]) assert.throws(() => SurfaceCodec.validateAnswers(questions, answers));
});

test('CUI-04 nextHex preserves fixed-width unsigned cursor at boundary', () => {
  assert.equal(nextHex('000000000000000f'), '0000000000000010');
  assert.equal(nextHex('fffffffffffffffe'), 'ffffffffffffffff');
  assert.throws(() => nextHex('ffffffffffffffff'));
});

test('CUI-05/CUI-06 SurfaceStore commits window, gap, contiguous events, replace, and tombstone delete', () => {
  const commits = [];
  const store = new SurfaceStore({ key: { host_id: HOST, session_id: UUID, stream_id: STREAM }, commit: checkpoint => commits.push(checkpoint) });
  const page = windowPage();
  const first = store.applyWindow(page);
  assert.equal(first.ackSeq, HEX);
  assert.equal(first.snapshot.items.length, 1);
  const later = item(undefined, '0000000000000003', CARD_REVISION);
  const gap = store.applyEvent(event('append', '0000000000000003', later.locator, later.revision, later));
  assert.equal(gap.ackSeq, HEX);
  assert.equal(gap.awaitingSeq, '0000000000000002');
  const contiguous = store.applyEvent(event('append', '0000000000000002', '0000000000000002', CARD_REVISION, item()));
  assert.equal(contiguous.ackSeq, '0000000000000003');
  assert.equal(contiguous.awaitingSeq, null);
  const replacement = item(undefined, CARD_LOCATOR, '0000000000000002');
  const replaced = store.applyEvent(event('replace', '0000000000000004', CARD_LOCATOR, replacement.revision, replacement));
  assert.equal(replaced.ackSeq, '0000000000000004');
  const deleted = store.applyEvent(event('delete', '0000000000000005', CARD_LOCATOR, '0000000000000003'));
  assert.equal(deleted.snapshot.items.some(row => row.locator === CARD_LOCATOR), false);
  assert.equal(commits.length >= 4, true);
});

test('CUI-05 SurfaceStore rejects foreign stream, conflicting sequence, and async commit acknowledgement', () => {
  const store = new SurfaceStore({ key: { host_id: HOST, session_id: UUID, stream_id: STREAM }, commit: () => {} });
  store.applyWindow(windowPage());
  assert.throws(() => store.applyEvent({ ...event('append', '0000000000000002'), stream_id: UUID }));
  const conflict = event('append', '0000000000000002', '0000000000000003', CARD_REVISION, item(undefined, '0000000000000003', CARD_REVISION));
  store.applyEvent(conflict);
  assert.throws(() => store.applyEvent({ ...conflict, item: { ...conflict.item, content: { kind: 'text', text: 'conflict' } } }));
  const bad = new SurfaceStore({ key: { host_id: HOST, session_id: UUID, stream_id: STREAM }, commit: () => Promise.resolve() });
  assert.throws(() => bad.applyWindow(windowPage()), /ASYNC_COMMIT/);
});

test('CUI-07/CUI-08/CUI-23 ViewportReducer preserves Reading anchor across stream growth', () => {
  let state = ViewportReducer.initial();
  let effect = ViewportReducer.reduce(state, { type: 'opened', follow: false, anchor: { locator: CARD_LOCATOR, offset_dp: 4 } });
  state = effect.state;
  assert.equal(state.mode, 'Reading');
  effect = ViewportReducer.reduce(state, { type: 'items', appended: ['0000000000000003'] });
  state = effect.state;
  assert.equal(state.mode, 'Reading');
  assert.equal(state.unreadCount, 1);
  assert.deepEqual(effect.restoreAnchor, { locator: CARD_LOCATOR, offset_dp: 4 });
  effect = ViewportReducer.reduce(state, { type: 'bottom', explicit: false, gestureEnded: false, distanceRows: 0 });
  assert.equal(effect.state.mode, 'Reading');
  effect = ViewportReducer.reduce(state, { type: 'bottom', explicit: true, gestureEnded: false, distanceRows: 8 });
  assert.equal(effect.state.mode, 'Follow');
  assert.equal(effect.scrollToTail, true);
});
