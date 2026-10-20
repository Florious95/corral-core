import { validateWindow, validateEvent, hex64, hostId, uuid, nextHex, bytes, freezeSurface, requireSurface } from './surface-protocol.js';

export const stableSurface = value => JSON.stringify(canonical(value));
function canonical(value) {
  if (Array.isArray(value)) return value.map(canonical);
  if (value && typeof value === 'object') return Object.fromEntries(Object.keys(value).sort().map(k => [k, canonical(value[k])]));
  return value;
}
const same = (a, b) => stableSurface(a) === stableSurface(b);
const size = item => bytes(JSON.stringify(item));

/** Serial reducer, not a network owner. commit is mandatory and must atomically persist content + cursor.
 * @contract checkpoint commit completes synchronously or throws; no ack is returned on failure.
 * @inv <=1000 active items / 8MiB, <=64/1MiB gap buffer; tombstones prevent late-page resurrection.
 */
export class SurfaceStore {
  constructor({ key, commit, maxItems = 1000, maxBytes = 8 * 1024 * 1024 }) {
    hostId(key.host_id); uuid(key.session_id); uuid(key.stream_id);
    requireSurface(typeof commit === 'function' && Number.isInteger(maxItems) && maxItems >= 1 && maxItems <= 1000 && maxBytes >= 1 && maxBytes <= 8388608, 'STORE_CONFIGURATION');
    this.key = Object.freeze({ ...key }); this.commit = commit; this.maxItems = maxItems; this.maxBytes = maxBytes;
    this.snapshot = freezeSurface({ key: this.key, items: [], tombstones: {}, cursor: null, snapshot_seq: null, snapshot_token: null, retained_from_locator: null, history_complete: false, has_before: false, has_after: false, tail_locator: null });
    this.pending = new Map(); this.recent = new Map(); this.protectedLocators = new Set(); this.anchor = null;
  }
  identity(value) { requireSurface(value.session_id === this.key.session_id && value.stream_id === this.key.stream_id, 'FOREIGN_STREAM'); }
  restore(checkpoint) {
    requireSurface(same(checkpoint.key, this.key), 'CACHE_IDENTITY');
    if (checkpoint.cursor !== null) hex64(checkpoint.cursor);
    requireSurface(Object.keys(checkpoint.tombstones).length <= 1000, 'TOMBSTONE_BUDGET');
    for (const [loc, rev] of Object.entries(checkpoint.tombstones)) { hex64(loc); hex64(rev); }
    if (checkpoint.snapshot_token !== null) validateWindow({ ...this.pageFields(checkpoint), before: checkpoint.items[0]?.locator ?? null, after: checkpoint.items.at(-1)?.locator ?? null });
    else requireSurface(checkpoint.items.length === 0 && checkpoint.cursor === null, 'UNINITIALIZED_CACHE');
    requireSurface(checkpoint.items.every(i => !Object.hasOwn(checkpoint.tombstones, i.locator)), 'CACHE_RESURRECTION');
    this.snapshot = freezeSurface(this.bounded(structuredClone(checkpoint))); this.pending.clear(); this.recent.clear();
  }
  pageFields(s) {
    return { session_id: this.key.session_id, stream_id: this.key.stream_id, snapshot_seq: s.snapshot_seq, snapshot_token: s.snapshot_token, items: s.items, has_before: s.has_before, has_after: s.has_after, retained_from_locator: s.retained_from_locator, history_complete: s.history_complete, tail_locator: s.tail_locator };
  }
  save(next) {
    freezeSurface(next);
    const result = this.commit(next);
    requireSurface(!result || typeof result.then !== 'function', 'ASYNC_COMMIT_REQUIRES_SERIAL_HOST_ADAPTER');
    this.snapshot = freezeSurface(next);
  }
  result(appended = []) { return Object.freeze({ snapshot: this.snapshot, ackSeq: this.snapshot.cursor, appended: Object.freeze(appended), awaitingSeq: this.pending.size ? nextHex(this.snapshot.cursor) : null }); }
  applyWindow(page) {
    validateWindow(page); this.identity(page);
    const old = this.snapshot;
    requireSurface(old.snapshot_token === null || (old.snapshot_token === page.snapshot_token && old.snapshot_seq === page.snapshot_seq), 'SNAPSHOT_CHANGED_RESYNC_REQUIRED');
    const rows = new Map(old.items.map(i => [i.locator, i]));
    for (const i of page.items) this.merge(rows, old.tombstones, i);
    const next = this.bounded({ ...old, items: [...rows.values()].sort((a, b) => a.locator < b.locator ? -1 : a.locator > b.locator ? 1 : 0), cursor: old.cursor ?? page.snapshot_seq, snapshot_seq: page.snapshot_seq, snapshot_token: page.snapshot_token, retained_from_locator: page.retained_from_locator, history_complete: page.history_complete, has_before: page.has_before, has_after: page.has_after, tail_locator: page.tail_locator });
    this.save(next); return this.result();
  }
  applyEvent(event) {
    validateEvent(event); this.identity(event); const cursor = this.snapshot.cursor;
    requireSurface(cursor !== null, 'SNAPSHOT_REQUIRED');
    if (this.recent.has(event.seq)) requireSurface(same(this.recent.get(event.seq), event), 'SEQUENCE_CONFLICT');
    if (event.seq <= cursor) {
      const old = this.snapshot.items.find(i => i.locator === event.locator && i.revision === event.revision);
      if (event.item && old) requireSurface(same(old, event.item), 'REVISION_CONFLICT');
      return this.result();
    }
    const waiting = new Map(this.pending);
    if (waiting.has(event.seq)) requireSurface(same(waiting.get(event.seq), event), 'QUEUED_SEQUENCE_CONFLICT');
    waiting.set(event.seq, freezeSurface(event));
    requireSurface(waiting.size <= 64 && [...waiting.values()].reduce((n, e) => n + bytes(JSON.stringify(e)), 0) <= 1048576, 'GAP_BUFFER_FULL');
    const rows = new Map(this.snapshot.items.map(i => [i.locator, i])); const tombs = { ...this.snapshot.tombstones };
    const applied = [], appended = []; let highest = cursor;
    while (highest !== 'ffffffffffffffff') {
      const seq = nextHex(highest), e = waiting.get(seq); if (!e) break; waiting.delete(seq);
      const old = rows.get(e.locator), deleted = tombs[e.locator];
      if (e.kind === 'delete') {
        requireSurface(!old || old.revision !== e.revision, 'DELETE_REVISION_REUSED');
        if ((!old || e.revision > old.revision) && (!deleted || e.revision > deleted)) { rows.delete(e.locator); tombs[e.locator] = e.revision; }
      } else {
        const inserted = this.merge(rows, tombs, e.item);
        if (inserted && e.kind === 'append' && !old && !deleted) appended.push(e.locator);
      }
      applied.push(e); highest = seq;
    }
    requireSurface(Object.keys(tombs).length <= 1000, 'TOMBSTONE_BUDGET_RESYNC_REQUIRED');
    if (applied.length) this.save(this.bounded({ ...this.snapshot, items: [...rows.values()].sort((a, b) => a.locator < b.locator ? -1 : a.locator > b.locator ? 1 : 0), tombstones: tombs, cursor: highest }));
    this.pending = waiting;
    for (const e of applied) this.recent.set(e.seq, e);
    while (this.recent.size > 64) this.recent.delete(this.recent.keys().next().value);
    return this.result(appended);
  }
  merge(rows, tombs, incoming) {
    if (Object.hasOwn(tombs, incoming.locator)) return false;
    const old = rows.get(incoming.locator);
    if (old && old.revision >= incoming.revision) { requireSurface(old.revision !== incoming.revision || same(old, incoming), 'REVISION_CONFLICT'); return false; }
    rows.set(incoming.locator, freezeSurface(incoming)); return true;
  }
  bounded(checkpoint) {
    const rows = [...checkpoint.items]; let total = rows.reduce((n, i) => n + size(i), 0);
    while (rows.length > this.maxItems || total > this.maxBytes) {
      let pivot = this.anchor === null ? 0 : rows.findIndex(i => i.locator >= this.anchor); if (pivot < 0) pivot = rows.length - 1;
      let victim = -1, distance = -1;
      rows.forEach((i, index) => {
        if (this.protectedLocators.has(i.locator) || i.locator === this.anchor) return;
        const d = this.anchor === null ? rows.length - index : Math.abs(index - pivot);
        if (d > distance) { distance = d; victim = index; }
      });
      requireSurface(victim >= 0, 'PROTECTED_CACHE_EXCEEDS_BUDGET'); total -= size(rows.splice(victim, 1)[0]);
    }
    return { ...checkpoint, items: rows };
  }
}
