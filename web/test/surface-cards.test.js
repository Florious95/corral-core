import { test } from 'node:test';
import assert from 'node:assert/strict';

import { assertCard, cards, assertRejectedMutation } from './surface-test-support.js';

test('CUI-03/CUI-09/CUI-10/CUI-11/CUI-13/CUI-19/CUI-20 all six card envelopes hydrate with legal fields', () => {
  for (const [type, card] of Object.entries(cards())) assertCard(card, type);
});

test('CUI-09 Thinking folds only locally and preserves streaming/terminal semantics', () => {
  const streaming = structuredClone(cards().ThinkingCard);
  assertCard(streaming);
  const completed = structuredClone(streaming);
  completed.body.state = 'completed';
  completed.body.ended_at = '2026-10-20T12:00:01.000Z';
  completed.body.end_reason = 'text_boundary';
  assertCard(completed);
  assertRejectedMutation(() => {
    const bad = structuredClone(streaming);
    bad.body.state = 'streaming';
    bad.body.ended_at = '2026-10-20T12:00:01.000Z';
    assertCard(bad);
  }, 'streaming ended thinking');
});

test('CUI-10 ToolExecution folds without inventing success or exit status', () => {
  const running = structuredClone(cards().ToolExecutionCard);
  assertCard(running);
  const failed = structuredClone(running);
  failed.body.status = 'failed';
  failed.body.exit_code = 2;
  failed.body.finished_at = '2026-10-20T12:00:01.000Z';
  failed.body.output_preview = 'nonzero fixture';
  assertCard(failed);
  assertRejectedMutation(() => {
    const bad = structuredClone(running);
    bad.body.status = 'running';
    bad.body.exit_code = 0;
    assertCard(bad);
  }, 'running tool with exit code');
});

test('CUI-11 FileDiff requires visible truncation and complete resource proof', () => {
  const complete = structuredClone(cards().FileDiffCard);
  assertCard(complete);
  const truncated = structuredClone(complete);
  truncated.body.truncated = true;
  assertRejectedMutation(() => assertCard(truncated), 'truncated diff without Blob');
});

test('CUI-13 Questionnaire renders required single-choice and preserves pending state', () => {
  const pending = structuredClone(cards().QuestionnaireCard);
  assertCard(pending);
  assert.equal(pending.body.questions[0].allow_multiple, false);
  assert.equal(pending.body.questions[0].required, true);
  assert.deepEqual(pending.body.answers, []);
  const answered = structuredClone(pending);
  answered.body.state = 'answered';
  answered.body.native_delivery = 'confirmed';
  answered.body.resolved_at = '2026-10-20T12:00:01.000Z';
  answered.body.resolution = 'user_answer';
  answered.body.answers = [{ question_id: 'mode', option_ids: ['safe'] }];
  assertCard(answered);
});

test('CUI-19 Approval exposes exactly Allow once/Deny and locks terminal state', () => {
  const pending = structuredClone(cards().ApprovalDialog);
  assertCard(pending);
  for (const state of ['allow_once', 'denied', 'expired', 'cancelled']) {
    const terminal = structuredClone(pending);
    terminal.body.state = state;
    assertCard(terminal);
  }
  assertRejectedMutation(() => {
    const bad = structuredClone(pending);
    bad.body.choices = ['allow_once'];
    assertCard(bad);
  }, 'approval missing deny choice');
});

test('CUI-20 unknown/invalid/oversized content is a readable FallbackRawCard', () => {
  const fallback = structuredClone(cards().FallbackRawCard);
  assertCard(fallback);
  for (const reason of ['unsupported', 'invalid', 'oversized', 'capability_unavailable']) {
    const candidate = structuredClone(fallback);
    candidate.body.reason = reason;
    assertCard(candidate);
  }
  assertRejectedMutation(() => {
    const bad = structuredClone(fallback);
    bad.body.text_preview = '';
    assertCard(bad);
  }, 'silent empty fallback');
});
