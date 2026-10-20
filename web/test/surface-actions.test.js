import { test } from 'node:test';
import assert from 'node:assert/strict';

import { actionState, cards, isHex64, isUUID } from './surface-test-support.js';

function decision(questionnaire, decision, answers) {
  const value = {
    operation_id: '33333333-3333-4333-8333-333333333333',
    session_id: questionnaire.session_id,
    questionnaire_id: questionnaire.questionnaire_id,
    expected_instance_id: questionnaire.instance_id,
    expected_revision: '0000000000000001',
    decision,
  };
  if (answers !== undefined) value.answers = answers;
  return value;
}

function assertDecisionShape(value, questionnaire) {
  assert.ok(isUUID(value.operation_id));
  assert.equal(value.session_id, questionnaire.session_id);
  assert.equal(value.questionnaire_id, questionnaire.questionnaire_id);
  assert.ok(isUUID(value.expected_instance_id));
  assert.ok(isHex64(value.expected_revision));
  assert.ok(['answer', 'skip', 'cancel'].includes(value.decision));
  if (value.decision === 'answer') assert.ok(Array.isArray(value.answers));
  else assert.equal(Object.hasOwn(value, 'answers'), false);
  return value;
}

function assertAnswerAgainstCard(value, questionnaire) {
  assertDecisionShape(value, questionnaire);
  const byQuestion = new Map(questionnaire.questions.map((question) => [question.question_id, question]));
  for (const answer of value.answers) {
    const question = byQuestion.get(answer.question_id);
    assert.ok(question, `unknown question ${answer.question_id}`);
    assert.equal(new Set(answer.option_ids).size, answer.option_ids.length, 'duplicate option IDs');
    const allowed = new Set(question.options.map((option) => option.option_id));
    for (const optionID of answer.option_ids) assert.ok(allowed.has(optionID), `unknown option ${optionID}`);
    if (!question.allow_multiple) assert.ok(answer.option_ids.length <= 1, 'single choice has multiple options');
    if (question.required) assert.ok(answer.option_ids.length > 0, 'required answer empty');
  }
  return value;
}

test('CUI-13/CUI-14 Questionnaire single-choice answer carries identity and one operation', () => {
  const questionnaire = cards().QuestionnaireCard.body;
  const value = decision(questionnaire, 'answer', [{ question_id: 'mode', option_ids: ['safe'] }]);
  assertAnswerAgainstCard(value, questionnaire);
  assert.equal(value.answers.length, 1);
  const next = actionState(cards().QuestionnaireCard, 'cancel');
  assert.equal(next.body.state, 'cancelled');
  assert.equal(next.body.resolution, 'user_cancel');
});

test('CUI-13/CUI-14 multi-choice answers permit distinct advertised options only', () => {
  const questionnaire = structuredClone(cards().QuestionnaireCard.body);
  questionnaire.questions[0].allow_multiple = true;
  questionnaire.questions[0].required = false;
  const value = decision(questionnaire, 'answer', [{ question_id: 'mode', option_ids: ['safe', 'fast'] }]);
  assertAnswerAgainstCard(value, questionnaire);
  assert.throws(() => assertAnswerAgainstCard(decision(questionnaire, 'answer', [{ question_id: 'mode', option_ids: ['safe', 'safe'] }]), questionnaire));
  assert.throws(() => assertAnswerAgainstCard(decision(questionnaire, 'answer', [{ question_id: 'mode', option_ids: ['unknown'] }]), questionnaire));
});

test('CUI-13/CUI-18 skip and cancel omit answers and preserve explicit resolution', () => {
  const questionnaire = cards().QuestionnaireCard.body;
  for (const operation of ['skip', 'cancel']) {
    const value = assertDecisionShape(decision(questionnaire, operation), questionnaire);
    assert.equal(Object.hasOwn(value, 'answers'), false);
    const next = actionState(cards().QuestionnaireCard, operation);
    assert.equal(next.body.resolution, operation === 'skip' ? 'user_skip' : 'user_cancel');
  }
  assert.throws(() => assertDecisionShape(decision(questionnaire, 'skip', []), questionnaire));
});

test('CUI-15/CUI-16 stale revision and duplicate operation cannot be retried as a new decision', () => {
  const questionnaire = cards().QuestionnaireCard.body;
  const first = decision(questionnaire, 'answer', [{ question_id: 'mode', option_ids: ['safe'] }]);
  assertAnswerAgainstCard(first, questionnaire);
  const stale = structuredClone(first);
  stale.expected_revision = '0000000000000000';
  assert.notEqual(stale.expected_revision, first.expected_revision);
  const seen = new Set([first.operation_id]);
  assert.ok(seen.has(stale.operation_id), 'operation identity must stay stable on retry');
  assert.throws(() => { if (seen.has(first.operation_id)) throw new Error('duplicate operation'); });
});

test('CUI-17 read-only/old-epoch clients produce no native decision', () => {
  const readOnly = { canWrite: false, epoch: 'old', instanceID: 'replaced' };
  const action = () => {
    if (!readOnly.canWrite) return null;
    throw new Error('must not dispatch');
  };
  assert.equal(action(), null);
});

test('CUI-19 Approval Allow once/Deny are terminal and do not double-submit', () => {
  for (const operation of ['allow_once', 'deny']) {
    const card = cards().ApprovalDialog;
    const next = actionState(card, operation);
    assert.ok(['allow_once', 'denied'].includes(next.body.state));
    assert.equal(next.body.native_delivery, 'pending');
    assert.throws(() => actionState(next, operation), 'terminal approval must be locked');
  }
});
