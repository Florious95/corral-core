import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { SurfaceCodec } from '../js/surface-protocol.js';
import { ActionDispatcher } from '../js/surface-actions.js';
const fixtures = JSON.parse(readFileSync(new URL('../../server/docs/schemas/1.1/fixtures.json', import.meta.url))).fixtures;
const template = fixtures.find(f => f.expect === 'accept' && f.value?.type === 'QuestionnaireCard' && f.value.body.state === 'pending').value;
const host_id = 'AAAQEAYEAUDAOCAJBIFQYDIOB4', epoch = '33333333-3333-4333-8333-333333333333', opId = '44444444-4444-4444-8444-444444444444';
const gate = () => { let resolve; const promise = new Promise(r => { resolve = r; }); return { promise, resolve }; };
function fixture({ wait } = {}) {
  let card = SurfaceCodec.decodeCard(JSON.stringify(template)), records = [], calls = 0, queries = 0;
  const target = { host_id, session_id: card.session_id, stream_id: '22222222-2222-4222-8222-222222222222', card_id: card.card_id, revision: card.revision, instance_id: card.body.instance_id };
  const authority = { ...target, profile: 'corral_common_v1_1', writer: true, epoch, serverNow: Date.parse(card.body.expires_at) - 1000, scopes: ['read', 'input'], capabilities: ['rich_surface_v1', 'questionnaire_v1', 'questionnaire'] };
  const called = gate(), reply = gate();
  const operation = state => ({ operation_id: opId, state, result_resource: null, error: null, expires_at: card.body.expires_at });
  const response = operation => ({ host_id, epoch: authority.epoch, status: 202, operation });
  const host = {
    authority: () => authority, currentCard: () => card,
    decide: request => { calls++; called.resolve(request); return reply.promise; },
    acceptCard: incoming => { if (incoming.revision > card.revision) card = incoming; return card; },
    operation: async id => { queries++; assert.equal(id, opId); return response(operation('unknown')); },
  };
  const ledger = { load: () => records, commit: next => { records = structuredClone(next); } };
  const options = { host, ledger, newId: () => opId, digest: async () => 'a'.repeat(64), ...(wait ? { wait } : {}) };
  return { dispatcher: new ActionDispatcher(options), options, target, authority, host, ledger, called, reply, operation, response, calls: () => calls, queries: () => queries, records: () => records, card: () => card };
}
const answers = card => card.body.questions.map(q => ({ question_id: q.question_id, option_ids: q.required ? [q.options[0].option_id] : [] }));
test('one UUID and one external intent for concurrent submit, payload uses advertised IDs', async () => {
  const f = fixture(), picks = answers(f.card());
  const a = f.dispatcher.decide(f.target, 'answer', picks), b = f.dispatcher.decide(f.target, 'answer', picks);
  assert.equal(a, b); const request = await f.called.promise;
  assert.deepEqual(request.payload.answers, picks); assert.equal(request.payload.operation_id, opId); assert.equal(f.calls(), 1);
  assert.equal(f.records()[0].fingerprint, 'a'.repeat(64));
  f.reply.resolve(f.response(f.operation('pending'))); assert.equal((await a).state, 'Reconciling');
  await f.dispatcher.decide(f.target, 'cancel'); assert.equal(f.calls(), 1);
});
test('explicit cancellation omits answers; invalid option/free text/expiry never sends', async () => {
  const invalid = fixture();
  await assert.rejects(invalid.dispatcher.decide(invalid.target, 'answer', [{ question_id: invalid.card().body.questions[0].question_id, option_ids: ['not-advertised'] }]));
  await assert.rejects(invalid.dispatcher.decide(invalid.target, 'cancel', [])); assert.equal(invalid.calls(), 0);
  invalid.authority.serverNow = Date.parse(invalid.card().body.expires_at);
  await assert.rejects(invalid.dispatcher.decide(invalid.target, 'cancel')); assert.equal(invalid.calls(), 0);
  const valid = fixture(); const task = valid.dispatcher.decide(valid.target, 'cancel'); const request = await valid.called.promise;
  assert.equal(Object.hasOwn(request.payload, 'answers'), false);
  valid.reply.resolve(valid.response(valid.operation('pending'))); await task;
});
test('timeout and restart reconcile original operation under new epoch, never resend', async () => {
  const f = fixture({ wait: async () => { throw new Error('fixture timeout'); } });
  const task = f.dispatcher.decide(f.target, 'cancel'); await f.called.promise; assert.equal((await task).state, 'Reconciling');
  f.authority.epoch = '55555555-5555-4555-8555-555555555555';
  const restored = new ActionDispatcher({ ...f.options, wait: promise => promise });
  assert.equal((await restored.reconcile(f.target)).state, 'Unknown'); assert.equal(f.queries(), 1);
  await restored.decide(f.target, 'cancel'); assert.equal(f.calls(), 1);
});
test('send-time epoch guard rejects after durable admission without a native write', async () => {
  const f = fixture(); const commit = f.ledger.commit;
  f.ledger.commit = records => { commit(records); f.authority.epoch = '55555555-5555-4555-8555-555555555555'; };
  const result = await f.dispatcher.decide(f.target, 'cancel');
  assert.equal(result.state, 'Unavailable'); assert.equal(f.calls(), 0);
});
test('committed stream terminal beats late pending HTTP and not_applied cannot undo it', async () => {
  const f = fixture(), task = f.dispatcher.decide(f.target, 'cancel'); await f.called.promise;
  const terminal = structuredClone(f.card()); terminal.revision = '000000000000ffff'; terminal.body.state = 'cancelled'; terminal.body.resolved_at = terminal.body.expires_at; terminal.body.resolution = 'user_cancel'; terminal.body.native_delivery = 'confirmed';
  f.host.acceptCard(terminal); f.dispatcher.observeCard(terminal, f.target);
  f.reply.resolve(f.response(f.operation('pending'))); assert.equal((await task).state, 'Resolved');
  f.dispatcher.acceptReply(f.dispatcher.record(f.target), f.response(f.operation('not_applied')));
  assert.equal(f.dispatcher.record(f.target).state, 'Resolved');
});
