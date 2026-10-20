package dev.agentmirror.app.conversation.surface

import kotlinx.coroutines.*
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerialName
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.*
import java.security.MessageDigest
import java.time.Instant
import java.util.UUID

@Serializable enum class SurfaceOutcome { not_applied, applied, unknown, not_applicable }
@Serializable enum class SurfaceErrorCode {
    BAD_REQUEST, UNSUPPORTED_VERSION, UNSUPPORTED_CAPABILITY, UNAUTHORIZED, FORBIDDEN, HOST_MISMATCH, KEY_MISMATCH, INVALID_SIGNATURE, CHALLENGE_EXPIRED, CHALLENGE_REPLAY, PAIR_USED, PAIR_EXPIRED, RATE_LIMITED, PATH_UNAVAILABLE, MIGRATION_CONFLICT, STALE_EPOCH, FRAME_TOO_LARGE, BACKPRESSURE, CURSOR_INVALID, STREAM_RESET, HISTORY_GONE, NOT_FOUND, REVISION_CONFLICT, PROVIDER_UNAVAILABLE, PROVIDER_TIMEOUT, UNSUPPORTED_OPERATION, DISCOVERY_BUDGET, APPROVAL_EXPIRED, APPROVAL_RESOLVED, INPUT_UNKNOWN, STORAGE_FULL, RESOURCE_TOO_LARGE, HASH_MISMATCH, INTERNAL, INTERACTION_EXPIRED, INTERACTION_RESOLVED, INVALID_ANSWER, CONFIG_CONFLICT, MODEL_NOT_AUTHORIZED,
}
@Serializable
data class SurfaceError(
    val code: SurfaceErrorCode, val message: String,
    @SerialName("request_id") val requestId: SurfaceId?, val retryable: Boolean,
    @SerialName("retry_after_ms") val retryAfterMs: Int, val outcome: SurfaceOutcome,
)
@Serializable enum class OperationState { pending, applied, not_applied, unknown }
@Serializable
data class SurfaceOperation(
    @SerialName("operation_id") val operationId: SurfaceId, val state: OperationState,
    @SerialName("result_resource") val resultResource: SurfaceBlob?, val error: SurfaceError?,
    @SerialName("expires_at") val expiresAt: String,
)

data class DecisionTarget(val key: CardKey, val revision: Hex64, val instanceId: SurfaceId)
/** Trusted current owner output; capabilities is the union of actual connection and this Provider's capabilities. */
data class ActionAuthority(
    val stream: StreamKey, val instanceId: SurfaceId, val epoch: SurfaceId,
    val profile: String, val writer: Boolean, val scopes: Set<String>, val capabilities: Set<String>, val serverNow: Instant?,
)
enum class SurfaceDecision { answer, skip, cancel, allow_once, deny }
enum class ActionState { Sending, Reconciling, Resolved, Conflict, Expired, Unavailable, Unknown, Editable }
data class ActionRecord(
    val target: DecisionTarget, val cardType: String, val operationId: SurfaceId, val epoch: SurfaceId,
    val path: String, val payload: JsonObject, val payloadSha256: String, val state: ActionState, val diagnostic: String? = null,
) {
    // Avoid accidental credential/answer disclosure through interpolated data-class diagnostics.
    override fun toString() = "ActionRecord(operationId=${operationId.value}, state=$state)"
}
data class DecisionRequest(val path: String, val payload: JsonObject, val epoch: SurfaceId, val profile: String) {
    override fun toString() = "DecisionRequest(profile=$profile)"
}
/** Normalized HTTP port receipt; host/epoch are supplied by the owner, not trusted from a card. */
data class ActionReply(val hostId: String, val epoch: SurfaceId, val status: Int, val card: SurfaceCard? = null, val operation: SurfaceOperation? = null, val error: SurfaceError? = null)
interface SurfaceActionHost {
    fun authority(): ActionAuthority
    fun currentCard(target: DecisionTarget): SurfaceCard?
    fun acceptCard(card: SurfaceCard): SurfaceCard
    suspend fun decide(request: DecisionRequest): ActionReply
    suspend fun operation(operationId: SurfaceId): ActionReply
    fun refreshCard(target: DecisionTarget)
}
/** Private scoped ledger. commit is synchronous and atomic; never log payloads/answers. */
interface SurfaceActionLedger {
    fun load(): List<ActionRecord>
    fun commit(records: List<ActionRecord>)
}

/** One local intent per card, not a replacement for authoritative server CAS.
 * @contract Callbacks/ledger run on a worker; persist before sending, release the mutex before I/O.
 * @inv Unknown/caller cancellation/timeout never regenerates an operation or resends native intent.
 */
class ActionDispatcher(
    private val host: SurfaceActionHost,
    private val ledger: SurfaceActionLedger,
    private val newId: () -> SurfaceId = { SurfaceId(UUID.randomUUID().toString()) },
    private val worker: CoroutineDispatcher = Dispatchers.Default,
) {
    private val mutex = Mutex()
    private val mutableRecords = MutableStateFlow(load())
    val records: StateFlow<Map<CardKey, ActionRecord>> = mutableRecords.asStateFlow()

    private fun load(): Map<CardKey, ActionRecord> {
        val records = ledger.load()
        SurfaceCodec.requireWire(records.size <= 1000 && records.map { it.target.key }.distinct().size == records.size, "operation ledger budget/duplicate key")
        records.forEach { SurfaceCodec.requireWire(sha(it.payload) == it.payloadSha256 && SurfaceCodec.string(it.payload, "operation_id") == it.operationId.value, "operation ledger payload mismatch") }
        return records.associate { it.target.key to if (it.state == ActionState.Sending) it.copy(state = ActionState.Reconciling) else it }
    }
    private fun guard(target: DecisionTarget): Pair<ActionAuthority, SurfaceCard> {
        val a = host.authority(); val card = host.currentCard(target) ?: SurfaceCodec.fail("interaction unavailable")
        SurfaceCodec.requireWire(a.profile == SurfaceCodec.PROFILE && a.writer && a.stream == target.key.stream && a.instanceId == target.instanceId, "current writer/stream/instance differs")
        SurfaceCodec.validate(card)
        SurfaceCodec.requireWire(card.header.cardId == target.key.cardId && card.header.sessionId == target.key.stream.session.sessionId && card.header.revision == target.revision, "confirmed card basis differs")
        val expiry: String
        val scope: String
        when (card) {
            is QuestionnaireCard -> {
                SurfaceCodec.requireWire(card.body.state == QuestionnaireState.pending && card.body.instanceId == target.instanceId && "questionnaire_v1" in a.capabilities && "questionnaire" in a.capabilities, "questionnaire pending/capability/instance")
                expiry = card.body.expiresAt; scope = "input"
            }
            is ApprovalDialog -> {
                SurfaceCodec.requireWire(card.body.state == ApprovalState.pending && "approve" in a.capabilities, "approval pending/capability")
                expiry = card.body.expiresAt; scope = "approve"
            }
            else -> SurfaceCodec.fail("card is readonly")
        }
        SurfaceCodec.requireWire(scope in a.scopes && "rich_surface_v1" in a.capabilities, "interaction scope/capability")
        SurfaceCodec.requireWire(a.serverNow != null && a.serverNow < SurfaceCodec.timestamp(expiry), "interaction expired or clock unavailable")
        return a to card
    }

    suspend fun decide(target: DecisionTarget, decision: SurfaceDecision, answers: List<QuestionAnswer>? = null): ActionRecord = withContext(worker) {
        val admission = mutex.withLock {
            val previous = mutableRecords.value[target.key]
            if (previous != null && previous.state != ActionState.Editable) return@withLock previous to false
            val (a, card) = guard(target); val id = newId()
            val path: String
            val payload = buildJsonObject {
                put("operation_id", id.value); put("expected_revision", target.revision.value)
                put("decision", decision.name)
                when (card) {
                    is QuestionnaireCard -> {
                        SurfaceCodec.requireWire(decision in setOf(SurfaceDecision.answer, SurfaceDecision.skip, SurfaceDecision.cancel), "invalid questionnaire decision")
                        if (decision == SurfaceDecision.answer) {
                            SurfaceCodec.validateAnswers(card.body.questions, answers ?: SurfaceCodec.fail("answers required"))
                            put("answers", SurfaceCodec.json.encodeToJsonElement(answers))
                        } else SurfaceCodec.requireWire(answers == null, "nonanswer must omit answers")
                        put("session_id", card.header.sessionId.value); put("questionnaire_id", card.body.questionnaireId.value); put("expected_instance_id", target.instanceId.value)
                    }
                    is ApprovalDialog -> SurfaceCodec.requireWire(decision in setOf(SurfaceDecision.allow_once, SurfaceDecision.deny) && answers == null, "invalid approval decision")
                    else -> SurfaceCodec.fail("readonly decision")
                }
            }
            path = when (card) {
                is QuestionnaireCard -> "/v1/questionnaires/${card.body.questionnaireId.value}/decision"
                is ApprovalDialog -> "/v1/approvals/${card.body.approvalId.value}/decisions"
                else -> SurfaceCodec.fail("readonly decision")
            }
            val record = ActionRecord(target, card.javaClass.simpleName, id, a.epoch, path, payload, sha(payload), ActionState.Sending)
            SurfaceCodec.requireWire(guard(target).first.epoch == a.epoch, "admission epoch changed")
            save(record); record to true
        }
        val record = admission.first
        if (!admission.second) return@withContext record
        try {
            try { SurfaceCodec.requireWire(guard(target).first.epoch == record.epoch, "send epoch changed") }
            catch (_: Exception) { return@withContext mutex.withLock { transition(record, ActionState.Unavailable, "SEND_TIME_GUARD_REJECTED_NOT_SENT") } }
            val reply = withTimeout(3000) { host.decide(DecisionRequest(record.path, record.payload, record.epoch, SurfaceCodec.PROFILE)) }
            mutex.withLock { acceptReply(record, reply, false) }
        } catch (_: TimeoutCancellationException) {
            mutex.withLock { transition(record, ActionState.Reconciling, "REPLY_DEADLINE_RESULT_NOT_CONFIRMED") }
        } catch (cancelled: CancellationException) {
            withContext(NonCancellable) { mutex.withLock { transition(record, ActionState.Reconciling, "CALLER_CANCELLED_RESULT_NOT_CONFIRMED") } }
            throw cancelled
        } catch (_: Exception) { mutex.withLock { transition(record, ActionState.Reconciling, "RESULT_NOT_CONFIRMED") } }
    }

    suspend fun reconcile(target: DecisionTarget): ActionRecord? = withContext(worker) {
        val record = mutex.withLock { mutableRecords.value[target.key] } ?: return@withContext null
        if (record.state in setOf(ActionState.Resolved, ActionState.Conflict, ActionState.Expired)) return@withContext record
        try {
            val reply = withTimeout(3000) { host.operation(record.operationId) }
            mutex.withLock { acceptReply(record, reply, true) }
        } catch (_: TimeoutCancellationException) {
            mutex.withLock { transition(record, ActionState.Unknown, "OPERATION_QUERY_DEADLINE") }
        } catch (cancelled: CancellationException) {
            withContext(NonCancellable) { mutex.withLock { transition(record, ActionState.Unknown, "OPERATION_QUERY_CANCELLED") } }; throw cancelled
        } catch (_: Exception) { mutex.withLock { transition(record, ActionState.Unknown, "OPERATION_QUERY_FAILED") } }
    }

    suspend fun observeCard(card: SurfaceCard, target: DecisionTarget): ActionRecord? = withContext(worker) { mutex.withLock {
        SurfaceCodec.validate(card)
        val record = mutableRecords.value[target.key] ?: return@withLock null
        if (card.header.cardId != record.target.key.cardId || card.header.sessionId != record.target.key.stream.session.sessionId || card.header.revision < record.target.revision || card.javaClass.simpleName != record.cardType) return@withLock record
        if (card is QuestionnaireCard && card.body.instanceId != record.target.instanceId) return@withLock record
        terminal(record, card)
    } }

    suspend fun confirmFreshBasis(target: DecisionTarget): ActionRecord = withContext(worker) { mutex.withLock {
        val previous = mutableRecords.value[target.key] ?: SurfaceCodec.fail("operation not found")
        SurfaceCodec.requireWire(previous.state in setOf(ActionState.Conflict, ActionState.Unavailable, ActionState.Editable), "explicit confirmation is unsafe")
        guard(target); save(previous.copy(target = target, state = ActionState.Editable, diagnostic = null))
    } }

    private fun acceptReply(record: ActionRecord, reply: ActionReply, queried: Boolean): ActionRecord = try {
        SurfaceCodec.requireWire(reply.hostId == record.target.key.stream.session.hostId && reply.epoch == (if (queried) host.authority().epoch else record.epoch), "reply host/epoch")
        SurfaceCodec.requireWire(listOfNotNull(reply.card, reply.operation, reply.error).size == 1, "reply payload ambiguity")
        SurfaceCodec.requireWire((reply.card == null || reply.status == 200) && (reply.operation == null || reply.status in setOf(200, 202)) && (reply.error == null || reply.status in 400..599), "reply HTTP status/payload")
        when {
            reply.status == 200 && reply.card != null -> {
                val c = reply.card; SurfaceCodec.validate(c)
                SurfaceCodec.requireWire(c.header.cardId == record.target.key.cardId && c.header.sessionId == record.target.key.stream.session.sessionId && c.header.revision >= record.target.revision && c.javaClass.simpleName == record.cardType, "reply card identity")
                if (c is QuestionnaireCard) SurfaceCodec.requireWire(c.body.instanceId == record.target.instanceId, "reply native instance")
                val a = host.authority()
                val latest = if (a.epoch == record.epoch && a.instanceId == record.target.instanceId) host.acceptCard(c) else c
                terminal(record, latest)
            }
            reply.operation != null -> {
                val op = reply.operation; SurfaceCodec.validateOperation(op)
                SurfaceCodec.requireWire(op.operationId == record.operationId, "reply operation identity")
                when (op.state) {
                    OperationState.not_applied -> transition(record, ActionState.Editable, op.error?.code?.name ?: "NOT_APPLIED")
                    OperationState.unknown -> transition(record, ActionState.Unknown)
                    OperationState.pending -> transition(record, ActionState.Reconciling)
                    OperationState.applied -> { host.refreshCard(record.target); transition(record, ActionState.Reconciling, "RECORDED_AWAITING_NATIVE_FACTS") }
                }
            }
            reply.error != null -> {
                val error = reply.error; SurfaceCodec.validateError(error)
                when (error.code) {
                    SurfaceErrorCode.REVISION_CONFLICT, SurfaceErrorCode.INTERACTION_RESOLVED, SurfaceErrorCode.APPROVAL_RESOLVED -> { host.refreshCard(record.target); transition(record, ActionState.Conflict, error.code.name) }
                    SurfaceErrorCode.INTERACTION_EXPIRED, SurfaceErrorCode.APPROVAL_EXPIRED -> transition(record, ActionState.Expired, error.code.name)
                    else -> transition(record, if (error.outcome == SurfaceOutcome.not_applied) ActionState.Editable else ActionState.Reconciling, error.code.name)
                }
            }
            else -> transition(record, ActionState.Reconciling, "UNPROVEN_REPLY")
        }
    } catch (_: Exception) { transition(record, ActionState.Reconciling, "INVALID_REPLY_RESULT_NOT_CONFIRMED") }

    private fun terminal(record: ActionRecord, card: SurfaceCard): ActionRecord = when (card) {
        is QuestionnaireCard -> when {
            card.body.state == QuestionnaireState.pending -> transition(record, ActionState.Reconciling)
            card.body.nativeDelivery == NativeDelivery.confirmed -> transition(record, ActionState.Resolved)
            card.body.nativeDelivery == NativeDelivery.unknown -> transition(record, ActionState.Unknown)
            else -> transition(record, ActionState.Reconciling)
        }
        is ApprovalDialog -> transition(record, if (card.body.state == ApprovalState.pending) ActionState.Reconciling else ActionState.Resolved)
        else -> transition(record, ActionState.Reconciling, "UNEXPECTED_INTERACTION_CARD")
    }
    private fun save(record: ActionRecord): ActionRecord {
        val next = mutableRecords.value + (record.target.key to record)
        SurfaceCodec.requireWire(next.size <= 1000, "operation ledger full")
        ledger.commit(next.values.toList()); mutableRecords.value = next; return record
    }
    private fun transition(record: ActionRecord, state: ActionState, diagnostic: String? = null): ActionRecord {
        val current = mutableRecords.value[record.target.key] ?: return record
        if (current.operationId != record.operationId || current.state == ActionState.Resolved) return current
        if (current.state == ActionState.Unknown && state in setOf(ActionState.Sending, ActionState.Reconciling)) return current
        if (current.state in setOf(ActionState.Conflict, ActionState.Expired, ActionState.Unavailable, ActionState.Editable) && state in setOf(ActionState.Sending, ActionState.Reconciling, ActionState.Unknown)) return current
        return try { save(current.copy(state = state, diagnostic = diagnostic)) } catch (_: Exception) {
            val failed = current.copy(state = ActionState.Unknown, diagnostic = "LOCAL_LEDGER_FAILURE_RESULT_NOT_CONFIRMED")
            mutableRecords.value = mutableRecords.value + (record.target.key to failed); failed
        }
    }
    private fun sha(payload: JsonObject): String = MessageDigest.getInstance("SHA-256").digest(payload.toString().toByteArray(Charsets.UTF_8)).joinToString("") { "%02x".format(it) }
}
