import { test } from 'node:test';
import assert from 'node:assert/strict';

import { isUUID, publicFixtures, requireSurfaceSeams } from './surface-test-support.js';

function assertProfile(value, expectedProfile) {
  assert.equal(value.profile, expectedProfile);
  assert.ok(isUUID(value.client_id));
  assert.ok(['android', 'web', 'tauri'].includes(value.platform));
  assert.ok(Array.isArray(value.capabilities) && value.capabilities.length > 0);
  assert.equal(new Set(value.capabilities).size, value.capabilities.length);
}

test('CUI-01/CUI-02 profile fixtures negotiate 1.1 and preserve v1 compatibility', () => {
  const fixtures = new Map(publicFixtures().map((fixture) => [fixture.name, fixture]));
  assertProfile(fixtures.get('profile-1.1').value, 'corral_common_v1_1');
  assertProfile(fixtures.get('v1-still-accepted').value, 'corral_common_v1');
  assert.equal(fixtures.get('v1-rejects-new-profile').expect, 'schema_reject');
  assert.equal(fixtures.get('v11-rejects-unknown-cap').expect, 'schema_reject');
});

test('CUI-01/CUI-02 documented client seams exist before profile hydration can be accepted', async () => {
  await requireSurfaceSeams();
});

test('CUI-03/CUI-04/CUI-05/CUI-06/CUI-08/CUI-26/CUI-28 fixture matrix is complete', () => {
  const required = ['profile-1.1', 'v1-still-accepted', 'v1-rejects-new-profile', 'v11-rejects-unknown-cap', 'cursor-manifest'];
  const names = new Set(publicFixtures().map((fixture) => fixture.name));
  for (const name of required) assert.ok(names.has(name), `missing public fixture ${name}`);
});
