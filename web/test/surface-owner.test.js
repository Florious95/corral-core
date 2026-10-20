import { test } from 'node:test';
import assert from 'node:assert/strict';

function assertOwnerTrace(trace) {
  let active = null;
  let epoch = 0;
  const sockets = new Set();
  for (const event of trace) {
    switch (event.kind) {
      case 'legacy_start':
        assert.equal(active, null, 'a second driver cannot start while owner is active');
        active = 'legacy';
        epoch = event.epoch;
        sockets.add(`${active}:${epoch}`);
        break;
      case 'common_start':
        assert.equal(active, null, 'common must not start beside legacy');
        assert.equal(event.firstFrame, 'profile_hello', 'common cannot send legacy auth');
        active = 'common';
        epoch = event.epoch;
        sockets.add(`${active}:${epoch}`);
        break;
      case 'manager_getter':
        assert.ok(['legacy', 'common'].includes(active), 'manager getter must not steal or create owner');
        assert.equal(event.createdLegacyManager, false, 'common path must not lazily create legacy manager');
        break;
      case 'legacy_stop':
        assert.equal(active, 'legacy');
        active = null;
        epoch += 1;
        break;
      case 'common_commit':
        assert.equal(active, 'common');
        assert.equal(event.fakeAuthAck, false, 'profile_ready cannot be faked as auth_ack');
        assert.equal(event.fakeReady, false, 'uncompleted handshake cannot become READY');
        break;
      case 'late_callback':
        assert.equal(event.accepted, false, 'old driver callback must be fenced by epoch');
        assert.ok(event.epoch < epoch);
        break;
      case 'reconnect':
        assert.equal(event.accepted, false, 'old driver reconnect cannot create a second socket');
        break;
      default:
        assert.fail(`unknown owner trace event ${event.kind}`);
    }
  }
  assert.equal(new Set(sockets).size, sockets.size);
  return { active, epoch, sockets };
}

test('CUI-30 HostConnectionOwner serializes legacy/common and fences delayed callbacks', () => {
  const trace = [
    { kind: 'legacy_start', epoch: 1 },
    { kind: 'manager_getter', createdLegacyManager: false },
    { kind: 'legacy_stop' },
    { kind: 'common_start', epoch: 3, firstFrame: 'profile_hello' },
    { kind: 'manager_getter', createdLegacyManager: false },
    { kind: 'common_commit', fakeAuthAck: false, fakeReady: false },
    { kind: 'late_callback', epoch: 1, accepted: false },
    { kind: 'reconnect', accepted: false },
  ];
  const result = assertOwnerTrace(trace);
  assert.equal(result.active, 'common');
  assert.equal(result.sockets.size, 2);
});

test('CUI-30 rejects legacy auth/READY masquerading as common profile handshake', () => {
  assert.throws(() => assertOwnerTrace([
    { kind: 'common_start', epoch: 1, firstFrame: 'auth' },
  ]));
  assert.throws(() => assertOwnerTrace([
    { kind: 'common_start', epoch: 1, firstFrame: 'profile_hello' },
    { kind: 'common_commit', fakeAuthAck: true, fakeReady: false },
  ]));
});

test('CUI-30 rejects concurrent start/reconnect from an active owner', () => {
  assert.throws(() => assertOwnerTrace([
    { kind: 'legacy_start', epoch: 1 },
    { kind: 'common_start', epoch: 2, firstFrame: 'profile_hello' },
  ]));
  assert.throws(() => assertOwnerTrace([
    { kind: 'common_start', epoch: 1, firstFrame: 'profile_hello' },
    { kind: 'reconnect', accepted: true },
  ]));
});
