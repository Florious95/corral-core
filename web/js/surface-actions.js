import { PROFILE, validateCard, validateAnswers, validateError, validateOperation, uuid, hex64, freezeSurface, requireSurface } from './surface-protocol.js';
import { stableSurface } from './surface-store.js';

export const ActionState = Object.freeze(Object.fromEntries(['Sending', 'Reconciling', 'Resolved', 'Conflict', 'Expired', 'Unavailable', 'Unknown', 'Editable'].map(x => [x, x])));
const keyOf = target => `${target.host_id}/${target.session_id}/${target.stream_id}/${target.card_id}`;
const conflicts = new Set(['REVISION_CONFLICT', 'INTERACTION_RESOLVED', 'APPROVAL_RESOLVED']);
const deadline = (promise, ms) => new Promise((resolve, reject) => {
  const timer = setTimeout(() => reject(new Error('reply deadline')), ms);
  promise.then(v => { clearTimeout(timer); resolve(v); }, e => { clearTimeout(timer); reject(e); });
});
const sha256 = async source => [...new Uint8Array(await globalThis.crypto.subtle.digest('SHA-256', new TextEncoder().encode(source)))].map(v => v.toString(16).padStart(2, '0')).join('');

/** Client-side single-intent admission, not authoritative server CAS.
 * @contract host is a trusted injected HostSessionFacade; ledger atomically persists private records.
 * @inv Freeze one UUID/payload, persist before send, query rather than resend after uncertainty.
 * @inv No network owner or permanent poller; actual HTTP/epoch/auth and server CAS remain external ports.
 */
export class ActionDispatcher {
  constructor({ host, ledger, newId = () => globalThis.crypto.randomUUID(), digest = sha256, wait = deadline, onChange = () => {} }) {
    requireSurface(host && ledger && typeof ledger.commit === 'function' && typeof ledger.load === 'function', 'ACTION_CONFIGURATION');
    this.host = host; this.ledger = ledger; this.newId = newId; this.digest = digest; this.wait = wait; this.onChange = onChange;
    this.records = new Map(ledger.load().map(r => [keyOf(r.target), freezeSurface(structuredClone(r))]));
    requireSurface(this.records.size <= 1000, 'OPERATION_LEDGER_BUDGET'); this.inflight = new Map();
  }
  record(target) { return this.records.get(keyOf(target)) ?? null; }
  guard(target) {
    const a = this.host.authority(), card = this.host.currentCard(target);
    uuid(target.card_id); uuid(target.instance_id); hex64(target.revision);
    requireSurface(a && a.profile === PROFILE && a.writer === true && a.epoch && a.host_id === target.host_id && a.session_id === target.session_id && a.stream_id === target.stream_id && a.instance_id === target.instance_id, 'WRITE_AUTHORITY_CHANGED');
    validateCard(card, { session_id: target.session_id, revision: target.revision });
    requireSurface(card.card_id === target.card_id && ['ApprovalDialog', 'QuestionnaireCard'].includes(card.type) && card.body.state === 'pending', 'INTERACTION_NOT_PENDING');
    requireSurface(Number.isFinite(a.serverNow) && a.serverNow < Date.parse(card.body.expires_at), 'INTERACTION_EXPIRED_OR_CLOCK_UNAVAILABLE');
    requireSurface(a.scopes.includes(card.type === 'QuestionnaireCard' ? 'input' : 'approve'), 'SCOPE_REQUIRED');
    requireSurface(a.capabilities.includes(card.type === 'QuestionnaireCard' ? 'questionnaire' : 'approve'), 'PROVIDER_CAPABILITY_REQUIRED');
    requireSurface(a.capabilities.includes('rich_surface_v1') && (card.type !== 'QuestionnaireCard' || (a.capabilities.includes('questionnaire_v1') && card.body.instance_id === target.instance_id)), 'CAPABILITY_OR_INSTANCE_CHANGED');
    return { authority: a, card };
  }
  decide(target, decision, answers) {
    const key = keyOf(target);
    if (this.inflight.has(key)) return this.inflight.get(key);
    const previous = this.records.get(key);
    if (previous && previous.state !== 'Editable') return Promise.resolve(previous);
    const task = this.submit(structuredClone(target), decision, answers);
    this.inflight.set(key, task);
    task.then(() => this.inflight.delete(key), () => this.inflight.delete(key));
    return task;
  }
  async submit(target, decision, answers) {
    const { authority, card } = this.guard(target), operationId = this.newId(); uuid(operationId);
    let path, payload;
    if (card.type === 'QuestionnaireCard') {
      requireSurface(['answer', 'skip', 'cancel'].includes(decision), 'QUESTION_DECISION');
      if (decision === 'answer') validateAnswers(card.body.questions, answers);
      else requireSurface(answers === undefined, 'NONANSWER_MUST_OMIT_ANSWERS');
      path = `/v1/questionnaires/${card.body.questionnaire_id}/decision`;
      payload = { operation_id: operationId, session_id: target.session_id, questionnaire_id: card.body.questionnaire_id, expected_instance_id: target.instance_id, expected_revision: target.revision, decision, ...(decision === 'answer' ? { answers: structuredClone(answers) } : {}) };
    } else {
      requireSurface(['allow_once', 'deny'].includes(decision) && answers === undefined, 'APPROVAL_DECISION');
      path = `/v1/approvals/${card.body.approval_id}/decisions`;
      payload = { operation_id: operationId, expected_revision: target.revision, decision };
    }
    freezeSurface(payload);
    const fingerprint = await this.digest(stableSurface(payload));
    requireSurface(typeof fingerprint === 'string' && /^[0-9a-f]{64}$/.test(fingerprint), 'PAYLOAD_DIGEST');
    const current = this.guard(target);
    requireSurface(current.authority.epoch === authority.epoch, 'WRITE_EPOCH_CHANGED');
    const record = freezeSurface({ target, cardType: card.type, operationId, epoch: authority.epoch, path, payload, fingerprint, state: 'Sending', diagnostic: null });
    this.save(record); // A failed pre-send ledger commit prevents host.decide entirely.
    const receive = Promise.resolve().then(async () => {
      try {
        const fresh = this.guard(target); requireSurface(fresh.authority.epoch === record.epoch, 'SEND_TIME_EPOCH_CHANGED');
      } catch { return this.transition(record, 'Unavailable', 'SEND_TIME_GUARD_REJECTED_NOT_SENT'); }
      try { return this.acceptReply(record, await this.host.decide({ path, payload, epoch: record.epoch, profile: PROFILE })); }
      catch { return this.transition(record, 'Reconciling', 'RESULT_NOT_CONFIRMED'); }
    });
    try { await this.wait(receive, 3000); }
    catch { this.transition(record, 'Reconciling', 'REPLY_DEADLINE_RESULT_NOT_CONFIRMED'); }
    return this.record(target);
  }
  save(record) {
    const next = new Map(this.records); next.set(keyOf(record.target), freezeSurface(record));
    requireSurface(next.size <= 1000, 'OPERATION_LEDGER_BUDGET');
    const committed = this.ledger.commit([...next.values()]);
    requireSurface(!committed || typeof committed.then !== 'function', 'ATOMIC_LEDGER_COMMIT_REQUIRED');
    this.records = next; this.onChange(record);
    return record;
  }
  transition(record, state, diagnostic = null) {
    const current = this.record(record.target);
    if (!current || current.operationId !== record.operationId) return current;
    if (current.state === 'Resolved') return current;
    if (current.state === 'Unknown' && ['Sending', 'Reconciling'].includes(state)) return current;
    if (['Conflict', 'Expired', 'Unavailable', 'Editable'].includes(current.state) && ['Sending', 'Reconciling', 'Unknown'].includes(state)) return current;
    try { return this.save({ ...current, state, diagnostic }); }
    catch {
      const failed = freezeSurface({ ...current, state: 'Unknown', diagnostic: 'LOCAL_LEDGER_FAILURE_RESULT_NOT_CONFIRMED' });
      this.records.set(keyOf(record.target), failed); this.onChange(failed); return failed;
    }
  }
  acceptReply(record, reply, queried = false) {
    try {
      const expectedEpoch = queried ? this.host.authority()?.epoch : record.epoch;
      requireSurface(reply && reply.host_id === record.target.host_id && reply.epoch === expectedEpoch, 'REPLY_PROVENANCE');
      requireSurface([reply.card, reply.operation, reply.error].filter(v => v != null).length === 1, 'REPLY_PAYLOAD_AMBIGUITY');
      requireSurface((!reply.card || reply.status === 200) && (!reply.operation || [200, 202].includes(reply.status)) && (!reply.error || (reply.status >= 400 && reply.status <= 599)), 'REPLY_STATUS_PAYLOAD');
      if (reply.status === 200 && reply.card) {
        const c = reply.card; validateCard(c, { session_id: record.target.session_id });
        requireSurface(c.card_id === record.target.card_id && c.revision >= record.target.revision && c.type === record.cardType, 'REPLY_CARD_IDENTITY');
        if (c.type === 'QuestionnaireCard') requireSurface(c.body.instance_id === record.target.instance_id, 'REPLY_INSTANCE');
        const a = this.host.authority();
        let latest = c;
        if (a?.epoch === record.epoch && a.instance_id === record.target.instance_id) latest = this.host.acceptCard(c) || c;
        if (latest.body.state === 'pending') return this.transition(record, 'Reconciling');
        if (latest.type === 'QuestionnaireCard' && latest.body.native_delivery !== 'confirmed') return this.transition(record, latest.body.native_delivery === 'unknown' ? 'Unknown' : 'Reconciling');
        return this.transition(record, 'Resolved');
      }
      if (reply.operation) return this.acceptOperation(record, reply.operation);
      if (reply.error) {
        validateError(reply.error);
        if (conflicts.has(reply.error.code)) { this.host.refreshCard?.(record.target); return this.transition(record, 'Conflict', reply.error.code); }
        if (['INTERACTION_EXPIRED', 'APPROVAL_EXPIRED'].includes(reply.error.code)) return this.transition(record, 'Expired', reply.error.code);
        if (reply.error.outcome === 'not_applied') return this.transition(record, 'Editable', reply.error.code);
      }
      return this.transition(record, 'Reconciling', 'UNPROVEN_REPLY');
    } catch { return this.transition(record, 'Reconciling', 'INVALID_REPLY_RESULT_NOT_CONFIRMED'); }
  }
  acceptOperation(record, op) {
    validateOperation(op);
    requireSurface(op.operation_id === record.operationId, 'OPERATION_IDENTITY');
    if (op.state === 'not_applied') return this.transition(record, 'Editable', op.error?.code || 'NOT_APPLIED');
    if (op.state === 'unknown') return this.transition(record, 'Unknown');
    if (op.state === 'applied') { this.host.refreshCard?.(record.target); return this.transition(record, 'Reconciling', 'RECORDED_AWAITING_NATIVE_FACTS'); }
    return this.transition(record, 'Reconciling');
  }
  async reconcile(target) {
    const record = this.record(target); if (!record || ['Resolved', 'Expired', 'Conflict'].includes(record.state)) return record;
    try { const reply = await this.wait(this.host.operation(record.operationId), 3000); return this.acceptReply(record, reply, true); }
    catch { return this.transition(record, 'Unknown', 'OPERATION_QUERY_FAILED'); }
  }
  observeCard(card, target) {
    validateCard(card, { session_id: target.session_id });
    const record = this.record(target);
    if (!record || card.card_id !== record.target.card_id || card.type !== record.cardType || card.revision < record.target.revision) return record;
    if (card.type === 'QuestionnaireCard' && card.body.instance_id !== record.target.instance_id) return record;
    if (card.body.state === 'pending') return record;
    if (card.type === 'QuestionnaireCard' && card.body.native_delivery !== 'confirmed') return this.transition(record, card.body.native_delivery === 'unknown' ? 'Unknown' : 'Reconciling');
    return this.transition(record, 'Resolved');
  }
  confirmFreshBasis(target) {
    const previous = this.record(target); requireSurface(previous && ['Conflict', 'Unavailable', 'Editable'].includes(previous.state), 'EXPLICIT_CONFIRMATION_NOT_SAFE');
    this.guard(target); return this.save({ ...previous, target: structuredClone(target), state: 'Editable', diagnostic: null });
  }
}
