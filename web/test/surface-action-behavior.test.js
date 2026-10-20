import { test } from 'node:test';
import assert from 'node:assert/strict';

import { ActionDispatcher, ActionState } from '../js/surface-actions.js';
import { cards, UUID, UUID2 } from './surface-test-support.js';

const HOST = 'AAAAAAAAAAAAAAAAAAAAAAAAAA';
const PROFILE = 'corral_common_v1_1';

function target(card) {
  return { host_id: HOST, session_id: card.session_id, stream_id: UUID2, card_id: card.card_id, instance_id: UUID2, revision: card.revision };
}

function authority(writer = true) {
  return { host_id: HOST, session_id: UUID, stream_id: UUID2, instance_id: UUID2, profile: PROFILE, epoch: 'epoch-1', writer, scopes: ['approve', 'input'], capabilities: ['rich_surface_v1', 'questionnaire_v1', 'questionnaire', 'approve'], serverNow: 0 };
}

function harness(card, replyFactory = () => ({ host_id: HOST, epoch: 'epoch-1', status: 200, card })) {
  const records = [];
  let calls = 0;
  const host = {
    authority,
    currentCard: () => card,
    acceptCard: value => value,
    decide: request => { calls += 1; return Promise.resolve(replyFactory(request)); },
    operation: () => Promise.resolve(null),
  };
  const ledger = { load: () => records.at(-1) ? records.at(-1) : [], commit: value => { records.push(value); } };
  const dispatcher = new ActionDispatcher({
    host,
    ledger,
    newId: () => '33333333-3333-4333-8333-333333333333',
    digest: () => 'a'.repeat(64),
    wait: promise => promise,
  });
  return { dispatcher, host, records, get calls() { return calls; } };
}

test('CUI-13/CUI-14 Questionnaire answer validates advertised single choice and sends one operation', async () => {
  const card = cards().QuestionnaireCard;
  const h = harness(card, request => {
    assert.equal(request.path, `/v1/questionnaires/${card.body.questionnaire_id}/decision`);
    assert.equal(request.payload.decision, 'answer');
    assert.deepEqual(request.payload.answers, [{ question_id: 'mode', option_ids: ['safe'] }]);
    return { host_id: HOST, epoch: 'epoch-1', status: 200, card: { ...structuredClone(card), body: { ...card.body, state: 'answered', native_delivery: 'confirmed', resolved_at: '2026-10-20T12:00:01.000Z', resolution: 'user_answer', answers: request.payload.answers } } };
  });
  const record = await h.dispatcher.decide(target(card), 'answer', [{ question_id: 'mode', option_ids: ['safe'] }]);
  assert.equal(record.state, ActionState.Resolved);
  assert.equal(h.records.length >= 2, true);
});

test('CUI-13/CUI-18 skip/cancel omit answers and cannot reuse an operation', async () => {
  for (const decision of ['skip', 'cancel']) {
    const card = cards().QuestionnaireCard;
    const h = harness(card, request => {
      assert.equal(Object.hasOwn(request.payload, 'answers'), false);
      const state = decision === 'skip' ? 'skipped' : 'cancelled';
      const resolution = decision === 'skip' ? 'user_skip' : 'user_cancel';
      return { host_id: HOST, epoch: 'epoch-1', status: 200, card: { ...structuredClone(card), body: { ...card.body, state, native_delivery: 'confirmed', resolved_at: '2026-10-20T12:00:01.000Z', resolution, answers: [] } } };
    });
    const operation = h.dispatcher.decide(target(card), decision);
    const duplicate = h.dispatcher.decide(target(card), decision);
    assert.strictEqual(operation, duplicate);
    assert.equal((await operation).state, ActionState.Resolved);
  }
});

test('CUI-19 Approval sends only allow-once/deny payload and locks terminal card', async () => {
  for (const decision of ['allow_once', 'deny']) {
    const card = cards().ApprovalDialog;
    const h = harness(card, request => {
      assert.equal(request.path, `/v1/approvals/${card.body.approval_id}/decisions`);
      assert.deepEqual(Object.keys(request.payload).sort(), ['decision', 'expected_revision', 'operation_id']);
      const state = decision === 'allow_once' ? 'allow_once' : 'denied';
      return { host_id: HOST, epoch: 'epoch-1', status: 200, card: { ...structuredClone(card), body: { ...card.body, state } } };
    });
    const record = await h.dispatcher.decide(target(card), decision);
    assert.equal(record.state, ActionState.Resolved);
    assert.equal(h.dispatcher.record(target(card)).state, ActionState.Resolved);
    assert.equal(h.calls, 1);
  }
});

test('CUI-15/CUI-16 revision conflict and unknown reply reconcile without replay', async () => {
  const card = cards().ApprovalDialog;
  let refreshes = 0;
  const h = harness(card, () => ({ host_id: HOST, epoch: 'epoch-1', status: 409, error: { code: 'REVISION_CONFLICT', message: 'stale', request_id: null, retryable: false, retry_after_ms: 0, outcome: 'not_applied' } }));
  h.host.refreshCard = () => { refreshes += 1; };
  const first = await h.dispatcher.decide(target(card), 'deny');
  assert.equal(first.state, ActionState.Conflict);
  assert.equal(refreshes, 1);
  const second = await h.dispatcher.decide(target(card), 'deny');
  assert.strictEqual(second, first);
  assert.equal(h.calls, 1);
});

test('CUI-13/CUI-19 provider capability union gates questionnaire/approval writes', async () => {
  for (const [type, missing] of [['QuestionnaireCard', 'questionnaire'], ['ApprovalDialog', 'approve']]) {
    const card = cards()[type]; const h = harness(card);
    h.host.authority = () => ({ ...authority(), capabilities: authority().capabilities.filter(capability => capability !== missing) });
    await assert.rejects(() => h.dispatcher.decide(target(card), type === 'QuestionnaireCard' ? 'skip' : 'deny'));
    assert.equal(h.calls, 0);
  }
});

test('CUI-16 response HTTP status and exactly-one payload are enforced', async () => {
  const card = cards().ApprovalDialog;
  for (const reply of [
    { host_id: HOST, epoch: 'epoch-1', status: 202, card },
    { host_id: HOST, epoch: 'epoch-1', status: 200, card, operation: { operation_id: '33333333-3333-4333-8333-333333333333', state: 'unknown', result_resource: null, error: null, expires_at: '2026-10-20T12:00:00.000Z' } },
  ]) {
    const h = harness(card, () => reply);
    const record = await h.dispatcher.decide(target(card), 'deny');
    assert.ok([ActionState.Unknown, ActionState.Reconciling].includes(record.state));
  }
});

test('CUI-17 read-only/epoch-changed authority rejects before host mutation', async () => {
  const card = cards().ApprovalDialog;
  const h = harness(card);
  h.host.authority = () => authority(false);
  await assert.rejects(() => h.dispatcher.decide(target(card), 'deny'));
  assert.equal(h.calls, 0);
});
