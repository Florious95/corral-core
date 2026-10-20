import { SurfaceCodec, PROFILE, bytes, uuid, hostId, hex64, validateBlob, requireSurface, shape } from './surface-protocol.js';
import { SurfaceStore } from './surface-store.js';

/** Shared bounded bulk admission for windows, references and blobs, not one pool per loader. */
export class SurfaceBulkQueue {
  constructor() { this.active = 0; this.waiters = []; }
  run(work, signal) {
    requireSurface(this.waiters.length < 64, 'BULK_QUEUE_FULL');
    return new Promise((resolve, reject) => {
      const entry = { work, signal, resolve, reject, abort: null };
      entry.abort = () => { const index = this.waiters.indexOf(entry); if (index >= 0) { this.waiters.splice(index, 1); signal?.removeEventListener('abort', entry.abort); reject(new Error('bulk read cancelled')); } };
      if (signal?.aborted) { reject(new Error('bulk read cancelled')); return; }
      signal?.addEventListener('abort', entry.abort, { once: true });
      this.waiters.push(entry); this.drain();
    });
  }
  drain() {
    while (this.active < 2 && this.waiters.length) {
      const entry = this.waiters.shift(); entry.signal?.removeEventListener('abort', entry.abort); this.active++;
      const finish = (callback, value) => { this.active--; this.drain(); callback(value); };
      Promise.resolve().then(() => { requireSurface(!entry.signal?.aborted, 'BULK_READ_CANCELLED'); return entry.work(entry.signal); }).then(v => finish(entry.resolve, v), e => finish(entry.reject, e));
    }
  }
}

/** CLIENT facade over one injected, already authenticated host-owner port.
 * @contract No WS/HTTP implementation or fabricated ready exists here; offline fixtures may inject the port.
 * @inv Server HostFacade/CAS/archive are not implemented by this class; legacy Client is untouched.
 */
export class HostSessionFacade {
  constructor({ host_id, port, persistence }) {
    requireSurface(port && persistence && typeof persistence.commit === 'function' && typeof persistence.read === 'function', 'SESSION_PORT_CONFIGURATION');
    hostId(host_id);
    this.hostId = host_id; this.port = port; this.persistence = persistence; this.bulk = new SurfaceBulkQueue(); this.sessions = new Map();
  }
  authority() {
    const a = this.port.authority();
    requireSurface(a?.host_id === this.hostId && a.profile === PROFILE && a.readable === true && a.epoch, 'COMMON_OWNER_UNAVAILABLE');
    uuid(a.epoch); return a;
  }
  session(session_id, callbacks = {}) {
    uuid(session_id);
    if (this.sessions.has(session_id)) return this.sessions.get(session_id);
    requireSurface(this.sessions.size < 16, 'SESSION_CACHE_BUDGET');
    const session = new StructuredSession({ facade: this, session_id, ...callbacks }); this.sessions.set(session_id, session); return session;
  }
  closeSession(session_id) { this.sessions.get(session_id)?.close(); this.sessions.delete(session_id); }
  async readBlob(blob, { signal, current = () => true } = {}) {
    validateBlob(blob); const initial = this.authority();
    requireSurface(Number.isFinite(initial.serverNow) && initial.serverNow < Date.parse(blob.expires_at), 'BLOB_REFERENCE_EXPIRED_OR_CLOCK_UNAVAILABLE');
    return this.bulk.run(async () => {
      requireSurface(current() && this.authority().epoch === initial.epoch, 'STALE_BLOB_REQUEST');
      const response = await this.port.blob({ path: blob.path, epoch: initial.epoch, signal });
      requireSurface(current() && this.authority().epoch === initial.epoch, 'STALE_BLOB_RESPONSE');
      requireSurface(response.status === 200 && response.media_type === blob.media_type && response.redirected !== true, 'BLOB_RESPONSE_METADATA');
      requireSurface(response.body && typeof response.body[Symbol.asyncIterator] === 'function', 'BOUNDED_BLOB_STREAM_REQUIRED');
      const parts = []; let size = 0;
      for await (const part of response.body) {
        requireSurface(!signal?.aborted && current() && part instanceof Uint8Array, 'BLOB_READ_CANCELLED_OR_INVALID');
        size += part.byteLength; requireSurface(size <= blob.size && size <= 67108864, 'BLOB_READ_BUDGET'); parts.push(part.slice());
      }
      requireSurface(size === blob.size, 'BLOB_SIZE_MISMATCH');
      const result = new Uint8Array(size); let at = 0; for (const part of parts) { result.set(part, at); at += part.byteLength; }
      const digest = [...new Uint8Array(await globalThis.crypto.subtle.digest('SHA-256', result))].map(n => n.toString(16).padStart(2, '0')).join('');
      requireSurface(digest === blob.sha256 && current() && this.authority().epoch === initial.epoch, 'BLOB_HASH_OR_GENERATION_MISMATCH');
      return { bytes: result, verified: 'full', media_type: blob.media_type };
    }, signal);
  }
}

/** Per-session window/replay coordinator; closing it only detaches local reads, never native work.
 * @inv Single host bulk pool, explicit generations, exact H continuation, ack after checkpoint only.
 */
export class StructuredSession {
  constructor({ facade, session_id, onSnapshot = () => {}, onDiagnostic = () => {} }) {
    this.facade = facade; this.sessionId = session_id; this.onSnapshot = onSnapshot; this.onDiagnostic = onDiagnostic;
    this.generation = 0; this.abort = null; this.unsubscribe = null; this.store = null; this.loading = new Map(); this.unacked = new Map(); this.streamFault = false;
  }
  stamp() { return { generation: this.generation, epoch: this.facade.authority().epoch }; }
  current(stamp) { try { return stamp.generation === this.generation && stamp.epoch === this.facade.authority().epoch && !this.abort?.signal.aborted; } catch { return false; } }
  makeStore(stream_id) {
    return new SurfaceStore({ key: { host_id: this.facade.hostId, session_id: this.sessionId, stream_id }, commit: checkpoint => this.facade.persistence.commit(checkpoint) });
  }
  async open({ anchor = null } = {}) {
    this.close(); this.streamFault = false; this.abort = new AbortController(); const stamp = this.stamp();
    const cached = this.facade.persistence.read({ host_id: this.facade.hostId, session_id: this.sessionId });
    if (cached) {
      try { const restored = this.makeStore(cached.key.stream_id); restored.restore(cached); this.store = restored; this.onSnapshot(restored.snapshot, { stale: true, cached: true }); }
      catch { this.onDiagnostic({ code: 'INVALID_CACHE', resync: true }); }
    }
    const request = { session_id: this.sessionId, stream_id: this.store?.key.stream_id ?? null, anchor: anchor ? { mode: 'around', locator: anchor.locator } : { mode: 'tail' }, limit: 32, max_bytes: 65536, snapshot_token: null };
    let raw;
    try { raw = await this.facade.bulk.run(() => this.facade.port.window({ request, epoch: stamp.epoch, signal: this.abort.signal }), this.abort.signal); }
    catch (error) { if (!this.current(stamp)) return null; throw error; }
    if (!this.current(stamp)) return null;
    requireSurface(typeof raw === 'string' && bytes(raw) <= request.max_bytes, 'WINDOW_RESPONSE_BUDGET');
    const page = SurfaceCodec.decodeWindow(raw);
    requireSurface(page.session_id === this.sessionId && page.items.length <= request.limit, 'WINDOW_RESPONSE_IDENTITY_OR_LIMIT');
    const store = this.makeStore(page.stream_id); store.anchor = anchor?.locator ?? null; store.applyWindow(page);
    this.store = store; this.onSnapshot(store.snapshot, { stale: false, cached: false });
    if (!this.current(stamp)) return null;
    const cleanup = await this.facade.port.subscribe({ session_id: this.sessionId, stream_id: page.stream_id, after_seq: page.snapshot_seq, snapshot_token: page.snapshot_token }, message => { this.receive(message, stamp).catch(() => {}); }, { epoch: stamp.epoch });
    if (!this.current(stamp)) { cleanup?.(); return null; }
    this.unsubscribe = cleanup; return store.snapshot;
  }
  async page(direction, locator) {
    requireSurface(['before', 'after', 'around'].includes(direction) && this.store, 'WINDOW_PAGE_STATE'); hex64(locator);
    if (this.loading.has(direction)) return this.loading.get(direction);
    const stamp = this.stamp(), base = this.store.snapshot;
    const request = { session_id: this.sessionId, stream_id: this.store.key.stream_id, anchor: { mode: direction, locator }, limit: 100, max_bytes: 1048576, snapshot_token: base.snapshot_token };
    const task = this.facade.bulk.run(async () => {
      const raw = await this.facade.port.window({ request, epoch: stamp.epoch, signal: this.abort.signal });
      if (!this.current(stamp) || this.store.snapshot.snapshot_token !== base.snapshot_token) return null;
      requireSurface(typeof raw === 'string' && bytes(raw) <= request.max_bytes, 'WINDOW_PAGE_BUDGET');
      const result = this.store.applyWindow(SurfaceCodec.decodeWindow(raw)); this.onSnapshot(result.snapshot, { stale: false, page: direction }); return result.snapshot;
    }, this.abort.signal);
    this.loading.set(direction, task); task.then(() => this.loading.delete(direction), () => this.loading.delete(direction)); return task;
  }
  async receive(message, stamp = this.stamp()) {
    if (!this.current(stamp) || !this.store) return;
    try {
    requireSurface(!this.streamFault, 'RESYNC_REQUIRED');
    requireSurface(Number.isInteger(message.wireBytes) && message.wireBytes >= 1 && message.wireBytes <= 16384, 'CONTROL_RECEIPT_BUDGET');
    let raw = message.raw;
    if (message.kind === 'event_ref') {
      const ref = message.reference;
      shape(ref, { lane: v => requireSurface(v === 'conversation', 'REFERENCE_LANE'), session_id: uuid, stream_id: uuid, seq: hex64, event: validateBlob });
      requireSurface(ref.session_id === this.sessionId && ref.stream_id === this.store.key.stream_id, 'REFERENCE_IDENTITY');
      const resource = await this.facade.readBlob(ref.event, { signal: this.abort.signal, current: () => this.current(stamp) });
      raw = new TextDecoder('utf-8', { fatal: true }).decode(resource.bytes);
      requireSurface(SurfaceCodec.decodeEvent(raw).seq === ref.seq, 'REFERENCE_SEQUENCE');
    } else requireSurface(message.kind === 'window_event' && typeof raw === 'string' && bytes(raw) <= 16384, 'WINDOW_EVENT_MESSAGE');
    if (!this.current(stamp)) return;
    const event = SurfaceCodec.decodeEvent(raw);
    requireSurface(event.session_id === this.sessionId && event.stream_id === this.store.key.stream_id, 'FOREIGN_EVENT_STREAM');
    this.unacked.set(event.seq, (this.unacked.get(event.seq) || 0) + message.wireBytes);
    requireSurface(this.unacked.size <= 64 && [...this.unacked.values()].reduce((a, b) => a + b, 0) <= 1048576, 'UNACKED_EVENT_BUDGET');
    const result = this.store.applyEvent(event); let releasedBytes = 0;
    for (const [seq, count] of this.unacked) if (seq <= result.ackSeq) { releasedBytes += count; this.unacked.delete(seq); }
    this.onSnapshot(result.snapshot, { stale: false, appended: result.appended, awaitingSeq: result.awaitingSeq });
    if (releasedBytes) this.facade.port.ack({ session_id: this.sessionId, stream_id: this.store.key.stream_id, seq: result.ackSeq, bytes: releasedBytes });
    } catch (error) {
      if (this.current(stamp)) {
        this.streamFault = true;
        const detach = this.unsubscribe; this.unsubscribe = null; detach?.();
        this.onDiagnostic({ code: 'INVALID_OR_UNCOMMITTED_STREAM', resync: true });
      }
      throw error;
    }
  }
  close() {
    this.generation++; this.abort?.abort();
    const detach = this.unsubscribe; this.unsubscribe = null;
    try { detach?.(); } catch { this.onDiagnostic({ code: 'LOCAL_DETACH_FAILED', resync: false }); }
    this.loading.clear(); this.unacked.clear();
    // Keep the real cached window available. No prompt abort/decision/native close is sent.
  }
}
