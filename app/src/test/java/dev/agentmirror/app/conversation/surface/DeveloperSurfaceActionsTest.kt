package dev.agentmirror.app.conversation.surface

import kotlinx.coroutines.*
import kotlinx.serialization.json.*
import org.junit.Assert.*
import org.junit.Test
import java.io.File
import java.net.SocketTimeoutException
import java.time.Instant

class DeveloperSurfaceActionsTest {
    private class Fixture : SurfaceActionHost, SurfaceActionLedger {
        var card: QuestionnaireCard = run {
            val f = listOf(File("server/docs/schemas/1.1/fixtures.json"), File("../server/docs/schemas/1.1/fixtures.json")).first { it.isFile }
            val value = Json.parseToJsonElement(f.readText()).jsonObject.getValue("fixtures").jsonArray.map { it.jsonObject }.first {
                it["expect"]?.jsonPrimitive?.content == "accept" && (it["value"] as? JsonObject)?.get("type") == JsonPrimitive("QuestionnaireCard") && it["value"]?.jsonObject?.get("body")?.jsonObject?.get("state") == JsonPrimitive("pending")
            }.getValue("value")
            SurfaceCodec.decodeCard(value.toString()) as QuestionnaireCard
        }
        val stream = StreamKey(SessionKey("AAAQEAYEAUDAOCAJBIFQYDIOB4", card.header.sessionId), SurfaceId("22222222-2222-4222-8222-222222222222"))
        val target = DecisionTarget(CardKey(stream, card.header.cardId), card.header.revision, card.body.instanceId)
        val opId = SurfaceId("44444444-4444-4444-8444-444444444444")
        var a = ActionAuthority(stream, card.body.instanceId, SurfaceId("33333333-3333-4333-8333-333333333333"), SurfaceCodec.PROFILE, true, setOf("read", "input"), setOf("rich_surface_v1", "questionnaire_v1", "questionnaire"), Instant.parse(card.body.expiresAt).minusMillis(1))
        val called = CompletableDeferred<DecisionRequest>()
        val reply = CompletableDeferred<ActionReply>()
        var committed = emptyList<ActionRecord>()
        var calls = 0
        var queries = 0
        var timeout = false
        var failStorage = false
        var afterCommit: (() -> Unit)? = null
        override fun authority() = a
        override fun currentCard(target: DecisionTarget) = card
        override fun acceptCard(card: SurfaceCard): SurfaceCard { if (card.header.revision > this.card.header.revision) this.card = card as QuestionnaireCard; return this.card }
        override suspend fun decide(request: DecisionRequest): ActionReply { calls++; called.complete(request); if (timeout) throw SocketTimeoutException("fixture"); return reply.await() }
        override suspend fun operation(operationId: SurfaceId): ActionReply { queries++; assertEquals(opId, operationId); return response(OperationState.unknown) }
        override fun refreshCard(target: DecisionTarget) {}
        override fun load() = committed
        override fun commit(records: List<ActionRecord>) { if (failStorage) error("fixture disk full"); committed = records; afterCommit?.invoke() }
        fun response(state: OperationState) = ActionReply(stream.session.hostId, a.epoch, 202, operation = SurfaceOperation(opId, state, null, null, card.body.expiresAt))
        fun dispatcher() = ActionDispatcher(this, this, { opId }, Dispatchers.Unconfined)
    }

    @Test fun concurrentDecisionsPersistOneFrozenIntentAndCancelOmitsAnswers() = runBlocking {
        val f = Fixture(); val dispatcher = f.dispatcher()
        val first = async(start = CoroutineStart.UNDISPATCHED) { dispatcher.decide(f.target, SurfaceDecision.cancel) }
        val request = f.called.await()
        val duplicate = dispatcher.decide(f.target, SurfaceDecision.cancel)
        assertEquals(ActionState.Sending, duplicate.state); assertEquals(1, f.calls)
        assertEquals(f.opId.value, request.payload["operation_id"]?.jsonPrimitive?.content)
        assertFalse(request.payload.containsKey("answers")); assertEquals(64, f.committed.single().payloadSha256.length)
        f.reply.complete(f.response(OperationState.pending))
        assertEquals(ActionState.Reconciling, first.await().state)
    }
    @Test fun invalidAnswersExpiryAndPreSendDiskFailureCannotSend() = runBlocking {
        val f = Fixture(); val dispatcher = f.dispatcher()
        try { dispatcher.decide(f.target, SurfaceDecision.answer, listOf(QuestionAnswer(f.card.body.questions.first().questionId, listOf("unadvertised")))); fail("invalid answer accepted") } catch (_: SurfaceProtocolException) {}
        try { dispatcher.decide(f.target, SurfaceDecision.cancel, emptyList()); fail("cancel answer property accepted") } catch (_: SurfaceProtocolException) {}
        f.a = f.a.copy(serverNow = Instant.parse(f.card.body.expiresAt))
        try { dispatcher.decide(f.target, SurfaceDecision.cancel); fail("expired accepted") } catch (_: SurfaceProtocolException) {}
        assertEquals(0, f.calls)
        f.a = f.a.copy(serverNow = Instant.parse(f.card.body.expiresAt).minusMillis(1)); f.failStorage = true
        try { dispatcher.decide(f.target, SurfaceDecision.cancel); fail("disk failure accepted") } catch (_: IllegalStateException) {}
        assertEquals(0, f.calls); assertTrue(f.committed.isEmpty())
    }
    @Test fun sendTimeEpochGuardIsNotAnUnconfirmedNativeWrite() = runBlocking {
        val f = Fixture(); f.afterCommit = { f.a = f.a.copy(epoch = SurfaceId("55555555-5555-4555-8555-555555555555")) }
        assertEquals(ActionState.Unavailable, f.dispatcher().decide(f.target, SurfaceDecision.cancel).state)
        assertEquals(0, f.calls)
    }
    @Test fun timeoutAndRestartQueryOriginalOperationWithoutResend() = runBlocking {
        val f = Fixture(); f.timeout = true
        val first = f.dispatcher(); assertEquals(ActionState.Reconciling, first.decide(f.target, SurfaceDecision.cancel).state)
        f.a = f.a.copy(epoch = SurfaceId("55555555-5555-4555-8555-555555555555"))
        val restarted = f.dispatcher(); assertEquals(ActionState.Unknown, restarted.reconcile(f.target)?.state)
        restarted.decide(f.target, SurfaceDecision.cancel); assertEquals(1, f.calls); assertEquals(1, f.queries)
    }
    @Test fun streamTerminalCannotRegressFromLatePendingHttp() = runBlocking {
        val f = Fixture(); val dispatcher = f.dispatcher()
        val call = async(start = CoroutineStart.UNDISPATCHED) { dispatcher.decide(f.target, SurfaceDecision.cancel) }; f.called.await()
        val terminal = f.card.copy(header = f.card.header.copy(revision = Hex64("000000000000ffff")), body = f.card.body.copy(state = QuestionnaireState.cancelled, nativeDelivery = NativeDelivery.confirmed, resolvedAt = f.card.body.expiresAt, resolution = QuestionnaireResolution.user_cancel))
        f.acceptCard(terminal); assertEquals(ActionState.Resolved, dispatcher.observeCard(terminal, f.target)?.state)
        f.reply.complete(f.response(OperationState.pending)); assertEquals(ActionState.Resolved, call.await().state)
    }
}
