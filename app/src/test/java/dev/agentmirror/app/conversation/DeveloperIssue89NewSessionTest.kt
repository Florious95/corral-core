package dev.agentmirror.app.conversation

import kotlinx.serialization.json.*
import org.junit.After
import org.junit.Assert.*
import org.junit.Test
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/** Native protocol response probe: no model, no private worker reset prerequisite, no sleep. */
class DeveloperIssue89NewSessionTest {
    private val executor = Executors.newSingleThreadScheduledExecutor()
    private val sent = CopyOnWriteArrayList<String>()
    private val hub = ConversationHub(executor, { it.run() })
    private val link = hub.newLink { sent += it; true }
    private val ref = "/fixture/tmux\u001f%1"
    private val outcomes = CopyOnWriteArrayList<Pair<Boolean, String?>>()
    private val callbackItems = CopyOnWriteArrayList<List<ConversationItem>>()
    private fun barrier() { executor.submit {}.get(3, TimeUnit.SECONDS) }
    @After fun close() { executor.shutdownNow(); assertTrue(executor.awaitTermination(3, TimeUnit.SECONDS)) }
    private fun frame(type: String, body: JsonObject) = buildJsonObject { put("v", 1); put("type", type); put("payload", body) }.toString()
    private fun event(seq: Int, body: JsonObject) = hub.onFrame(link, frame("conversation_event", buildJsonObject { put("ref", ref); put("seq", seq); put("ts", 1000 + seq); put("event", body) }))
    private fun prepare(): String {
        hub.onAuthAck(link, """{"v":1,"type":"auth_ack","payload":{"ok":true,"capabilities":["conversation_v1"]}}"""); barrier()
        hub.attach(ref); barrier()
        hub.onFrame(link, frame("conversation_ready", buildJsonObject { put("ref", ref); put("stream", "fixture-stream"); put("head_seq", 0); put("reset", true); put("history_truncated", false); put("running", false); put("mode", "rpc"); put("server_time_ms", 1000) })); barrier()
        event(1, buildJsonObject { put("type", "message_start"); putJsonObject("message") { put("role", "user"); putJsonArray("content") { add(buildJsonObject { put("type", "text"); put("text", "old session fixture") }) } } }); barrier()
        assertEquals(1, hub.session(ref).state.value.items.size)
        hub.send(ref, "new_session") { ok, reason -> outcomes += ok to reason; callbackItems += hub.session(ref).state.value.items }
        barrier()
        val payload = Json.parseToJsonElement(sent.last()).jsonObject.getValue("payload").jsonObject
        assertEquals(ref, payload["ref"]?.jsonPrimitive?.content)
        assertEquals("new_session", payload.getValue("command").jsonObject["type"]?.jsonPrimitive?.content)
        return payload.getValue("id").jsonPrimitive.content
    }
    private fun response(id: String, success: Boolean, cancelled: Boolean? = null, error: String? = null) {
        event(2, buildJsonObject {
            put("type", "response"); put("id", id); put("command", "new_session"); put("success", success)
            cancelled?.let { putJsonObject("data") { put("cancelled", it) } }
            error?.let { put("error", it) }
        }); barrier()
    }
    @Test fun nativeConfirmationClearsBeforeSuccessCallbackWithoutSyntheticReset() {
        val id = prepare(); response(id, success = true, cancelled = false)
        assertTrue(outcomes.single().first)
        assertTrue("native confirmed new_session must clear before callback, not wait for worker-only reset", callbackItems.single().isEmpty())
        val session = hub.session(ref)
        assertEquals(LinkPhase.Live, session.phase.value); assertFalse(session.state.value.running); assertEquals(2L, session.state.value.lastSeq)
        event(3, buildJsonObject { put("type", "session_reset") }); barrier()
        assertTrue(session.state.value.items.isEmpty()); assertEquals(3L, session.state.value.lastSeq); assertEquals(1, outcomes.size)
    }
    @Test fun nativeCancelledCannotBeReportedAsNewSessionSuccess() {
        val id = prepare(); response(id, success = true, cancelled = true)
        assertFalse("native cancellation is not a created session", outcomes.single().first)
        assertFalse(outcomes.single().second.isNullOrBlank()); assertEquals(1, callbackItems.single().size)
    }
    @Test fun rpcSuccessWithoutNewSessionEvidenceIsUnknownNotAReset() {
        val id = prepare(); response(id, success = true)
        assertFalse("an ambiguous response cannot confirm the session changed", outcomes.single().first)
        assertFalse(outcomes.single().second.isNullOrBlank()); assertEquals(1, callbackItems.single().size)
    }
    @Test fun explicitNativeFailureKeepsExistingSessionAndDoesNotReplayIntent() {
        val id = prepare(); response(id, success = false, error = "fixture native denied")
        assertEquals(false to "fixture native denied", outcomes.single()); assertEquals(1, callbackItems.single().size)
        val commands = sent.map { Json.parseToJsonElement(it).jsonObject }.count { it["type"]?.jsonPrimitive?.content == "conversation_command" && it["payload"]?.jsonObject?.get("command")?.jsonObject?.get("type") == JsonPrimitive("new_session") }
        assertEquals(1, commands)
    }
}
