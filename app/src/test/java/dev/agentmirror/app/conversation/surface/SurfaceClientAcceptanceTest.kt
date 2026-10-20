package dev.agentmirror.app.conversation.surface

import java.io.File
import java.time.Instant
import java.util.concurrent.atomic.AtomicInteger
import kotlinx.coroutines.runBlocking
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Independent offline acceptance for the published Android surface seams. */
class SurfaceClientAcceptanceTest {
    private class Fixture {
        private val publicJson = Json { ignoreUnknownKeys = false }
        var card: QuestionnaireCard = run {
            val source = listOf(File("server/docs/schemas/1.1/fixtures.json"), File("../server/docs/schemas/1.1/fixtures.json")).first { it.isFile }
            val fixture = publicJson.parseToJsonElement(source.readText()).jsonObject["fixtures"]!!.jsonArray.first {
                val value = it.jsonObject["value"]?.jsonObject
                it.jsonObject["expect"]?.jsonPrimitive?.content == "accept" && value?.get("type")?.jsonPrimitive?.content == "QuestionnaireCard" && value["body"]!!.jsonObject["state"]!!.jsonPrimitive.content == "pending"
            }.jsonObject["value"]!!.toString()
            SurfaceCodec.decodeCard(fixture) as QuestionnaireCard
        }
        val stream = StreamKey(SessionKey("AAAQEAYEAUDAOCAJBIFQYDIOB4", card.header.sessionId), SurfaceId("22222222-2222-4222-8222-222222222222"))
        val approval = ApprovalDialog(card.header, ApprovalBody(SurfaceId("55555555-5555-4555-8555-555555555555"), "run fixture", listOf(ApprovalChoice.allow_once, ApprovalChoice.deny), card.body.expiresAt, ApprovalState.pending))
        var current: SurfaceCard = card
        val target get() = targetFor(card)
        fun targetFor(value: SurfaceCard) = DecisionTarget(CardKey(stream, value.header.cardId), value.header.revision, authority.instanceId)
        val operation = SurfaceId("33333333-3333-4333-8333-333333333333")
        var authority = ActionAuthority(stream, card.body.instanceId, SurfaceId("44444444-4444-4444-8444-444444444444"), SurfaceCodec.PROFILE, true, setOf("input", "approve"), setOf("rich_surface_v1", "questionnaire_v1", "questionnaire", "approve"), Instant.parse(card.body.expiresAt).minusMillis(1))
        var reply = ActionReply(stream.session.hostId, authority.epoch, 202, operation = SurfaceOperation(operation, OperationState.pending, null, null, card.body.expiresAt))
        val calls = AtomicInteger(0)
        val ledger = object : SurfaceActionLedger {
            var records = emptyList<ActionRecord>()
            override fun load() = records
            override fun commit(records: List<ActionRecord>) { this.records = records }
        }
        val host = object : SurfaceActionHost {
            override fun authority() = authority
            override fun currentCard(target: DecisionTarget) = current
            override fun acceptCard(card: SurfaceCard): SurfaceCard { this@Fixture.current = card; if (card is QuestionnaireCard) this@Fixture.card = card; return card }
            override suspend fun decide(request: DecisionRequest): ActionReply { calls.incrementAndGet(); return reply }
            override suspend fun operation(operationId: SurfaceId) = reply
            override fun refreshCard(target: DecisionTarget) {}
        }
        fun dispatcher() = ActionDispatcher(host, ledger, { operation }, kotlinx.coroutines.Dispatchers.Unconfined)
        fun terminalReply(request: DecisionRequest) {
            val answer = request.payload["answers"]!!.jsonArray.first().jsonObject
            val selected = QuestionAnswer(answer["question_id"]!!.jsonPrimitive.content, answer["option_ids"]!!.jsonArray.map { it.jsonPrimitive.content })
            card = card.copy(body = card.body.copy(state = QuestionnaireState.answered, nativeDelivery = NativeDelivery.confirmed, resolvedAt = card.body.expiresAt, resolution = QuestionnaireResolution.user_answer, answers = listOf(selected)))
            reply = ActionReply(stream.session.hostId, authority.epoch, 200, card = card)
        }
    }

    @Test fun questionnaireRequiresProviderCapabilityUnion() = runBlocking {
        val fixture = Fixture()
        fixture.authority = fixture.authority.copy(capabilities = setOf("rich_surface_v1", "questionnaire_v1"))
        var rejected = false
        try { fixture.dispatcher().decide(fixture.target, SurfaceDecision.cancel) } catch (_: SurfaceProtocolException) { rejected = true }
        assertTrue(rejected)
        assertEquals(0, fixture.calls.get())
    }

    @Test fun approvalRequiresProviderApproveCapability() = runBlocking {
        val fixture = Fixture()
        fixture.current = fixture.approval
        fixture.authority = fixture.authority.copy(capabilities = fixture.authority.capabilities - "approve")
        var rejected = false
        try { fixture.dispatcher().decide(fixture.targetFor(fixture.approval), SurfaceDecision.deny) } catch (_: SurfaceProtocolException) { rejected = true }
        assertTrue(rejected)
        assertEquals(0, fixture.calls.get())
    }

    @Test fun questionnaireAnswerUsesPublishedPortAndResolvesOnlyFromMatchingCard() = runBlocking {
        val fixture = Fixture()
        val question = fixture.card.body.questions.first()
        val answer = QuestionAnswer(question.questionId, listOf(question.options.first().optionId))
        fixture.reply = ActionReply(fixture.stream.session.hostId, fixture.authority.epoch, 200, card = fixture.card)
        val dispatcher = fixture.dispatcher()
        val record = dispatcher.decide(fixture.target, SurfaceDecision.answer, listOf(answer))
        assertEquals(ActionState.Reconciling, record.state)
        val terminal = fixture.card.copy(body = fixture.card.body.copy(
            state = QuestionnaireState.answered,
            nativeDelivery = NativeDelivery.confirmed,
            resolvedAt = fixture.card.body.expiresAt,
            resolution = QuestionnaireResolution.user_answer,
            answers = listOf(answer),
        ))
        fixture.reply = ActionReply(fixture.stream.session.hostId, fixture.authority.epoch, 200, card = terminal)
        assertEquals(ActionState.Resolved, dispatcher.observeCard(terminal, fixture.target)!!.state)
    }

    @Test fun ambiguousOrStatusMismatchedReplyNeverLooksResolved() = runBlocking {
        val fixture = Fixture()
        val dispatcher = fixture.dispatcher()
        fixture.reply = ActionReply(fixture.stream.session.hostId, fixture.authority.epoch, 200, card = fixture.card, operation = SurfaceOperation(fixture.operation, OperationState.pending, null, null, fixture.card.body.expiresAt))
        val record = dispatcher.decide(fixture.target, SurfaceDecision.cancel)
        assertEquals(ActionState.Reconciling, record.state)
        assertEquals(1, fixture.calls.get())
    }
}
