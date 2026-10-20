import { test } from 'node:test';
import assert from 'node:assert/strict';

import { RichCard, numberedDiffLines, pairedDiffLines } from '../js/surface-cards.js';
import { cards } from './surface-test-support.js';

class FakeNode {
  constructor(tag) {
    this.tagName = tag.toUpperCase(); this.children = []; this.parentNode = null;
    this.dataset = {}; this.attributes = {}; this.className = ''; this.textContent = '';
    this.hidden = false; this.disabled = false; this.checked = false; this.listeners = new Map();
    this.classList = { toggle: (name, value) => { const names = new Set(this.className.split(/\s+/).filter(Boolean)); if (value) names.add(name); else names.delete(name); this.className = [...names].join(' '); } };
  }
  append(...nodes) { for (const child of nodes.flat()) { if (!child) continue; child.parentNode = this; this.children.push(child); } }
  replaceChildren(...nodes) { for (const child of this.children) child.parentNode = null; this.children = []; this.append(...nodes); }
  remove() { if (this.parentNode) this.parentNode.children = this.parentNode.children.filter(child => child !== this); this.parentNode = null; }
  contains(node) { return node === this || this.children.some(child => child.contains(node)); }
  setAttribute(name, value) { this.attributes[name] = String(value); }
  addEventListener(type, fn) { this.listeners.set(type, fn); }
  click() { if (!this.disabled) this.listeners.get('click')?.({ target: this }); }
  change() { if (!this.disabled) this.listeners.get('change')?.({ target: this }); }
  focus() { this.ownerDocument.activeElement = this; }
  get lastChild() { return this.children.at(-1) ?? null; }
}
class FakeDocument {
  constructor() { this.activeElement = null; }
  createElement(tag) { const node = new FakeNode(tag); node.ownerDocument = this; return node; }
}
function find(node, predicate) {
  if (predicate(node)) return node;
  for (const child of node.children) { const found = find(child, predicate); if (found) return found; }
  return null;
}
function presentation(extra = {}) {
  return { expanded: true, activeVisible: true, editable: true, calibratedHostTime: Date.parse('2026-10-20T11:59:00.000Z'), answers: { mode: ['safe'] }, ...extra };
}

test('CUI-03/CUI-09..13/CUI-19/CUI-20 RichCard renders all six cards with semantic test IDs and text-safe DOM', () => {
  for (const [type, card] of Object.entries(cards())) {
    const intents = []; const document = new FakeDocument();
    const rich = new RichCard({ card, presentation: presentation(), onIntent: intent => intents.push(intent), document });
    assert.equal(rich.element.dataset.testid, `surface-card-${card.card_id}`);
    assert.equal(rich.status.attributes.role, 'status');
    assert.ok(find(rich.element, node => node.dataset.testid === `surface-toggle-${card.card_id}`));
    assert.equal(typeof rich.element.innerHTML, 'undefined', `${type} must not use innerHTML`);
    rich.destroy();
    assert.equal(rich.destroyed, true);
    assert.equal(intents.length, 0, `${type} destroy emits no intent`);
  }
});

test('CUI-13 questionnaire radio/checkbox and ordinary revision preserve control identity', () => {
  const card = cards().QuestionnaireCard; const document = new FakeDocument(); const intents = [];
  const rich = new RichCard({ card, presentation: presentation(), onIntent: intent => intents.push(intent), document });
  const input = find(rich.element, node => node.dataset.testid === `surface-option-mode-safe`);
  assert.equal(input.type, 'radio');
  input.change();
  assert.deepEqual(intents.at(-1), { type: 'select', questionId: 'mode', optionId: 'safe' });
  const revision = structuredClone(card); revision.revision = '0000000000000002'; rich.update(revision, presentation());
  assert.strictEqual(find(rich.element, node => node.dataset.testid === `surface-option-mode-safe`), input);
  const multi = structuredClone(revision); multi.body.questions[0].allow_multiple = true; rich.update(multi, presentation({ answers: { mode: ['safe', 'fast'] } }));
  assert.equal(input.type, 'checkbox');
});

test('CUI-19 Approval only emits user intent and remains disabled in readonly mode', () => {
  const card = cards().ApprovalDialog; const document = new FakeDocument(); const intents = [];
  const rich = new RichCard({ card, presentation: presentation(), onIntent: intent => intents.push(intent), document });
  const allow = find(rich.element, node => node.dataset.testid === `surface-allow-${card.card_id}`);
  allow.click();
  assert.deepEqual(intents, [{ type: 'allow-once' }]);
  rich.update(card, presentation({ editable: false }));
  allow.click();
  assert.deepEqual(intents, [{ type: 'allow-once' }]);
});

test('CUI-20 Fallback copy and CUI-11 diff helpers never execute raw text', () => {
  const fallback = cards().FallbackRawCard; const document = new FakeDocument(); const intents = [];
  const rich = new RichCard({ card: fallback, presentation: presentation(), onIntent: intent => intents.push(intent), document });
  find(rich.element, node => node.dataset.testid === `surface-copy-raw-${fallback.card_id}`).click();
  assert.deepEqual(intents, [{ type: 'copy-preview' }]);
  const lines = numberedDiffLines(cards().FileDiffCard.body.files[0].hunks[0]);
  assert.deepEqual(lines.map(line => [line.oldLine, line.newLine]), [[1, null], [null, 1], [null, 2]]);
  assert.equal(pairedDiffLines(lines).length, 2);
});
