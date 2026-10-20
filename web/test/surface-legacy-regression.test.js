import { test } from 'node:test';
import assert from 'node:assert/strict';

import { decodeControl, encodeControl } from '../js/protocol.js';

test('CUI-28 Pi/Grok legacy session control frames remain unchanged', () => {
  for (const provider of ['pi', 'grok']) {
    const subscribe = JSON.parse(encodeControl('subscribe', { ref: `${provider}-fixture`, rows: 24, cols: 80 }));
    assert.equal(subscribe.type, 'subscribe');
    assert.equal(decodeControl(JSON.stringify(subscribe)).payload.ref, `${provider}-fixture`);
    const input = JSON.parse(encodeControl('input', { req_id: 1, ref: `${provider}-fixture`, text: '/model stable' }));
    assert.deepEqual(decodeControl(JSON.stringify(input)).payload, input.payload);
  }
});

test('CUI-28 legacy session state does not depend on rich-surface capabilities', () => {
  const legacy = JSON.parse(encodeControl('listing', { req_id: 1, seq: 1, workspaces: [] }));
  assert.equal(legacy.payload.workspaces.length, 0);
  assert.equal(decodeControl(JSON.stringify(legacy)).type, 'listing');
});
