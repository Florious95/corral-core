package dev.agentmirror.app.conversation

import kotlinx.serialization.json.*
import org.junit.After
import org.junit.Assert.*
import org.junit.Test
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

/** Developer-owned black-box Hub probe; no native CLI/model, no private Tester implementation. */
class DeveloperIssue89CreateIdentityTest {
    private val executor = Executors.newSingleThreadScheduledExecutor()
    private val sent = CopyOnWriteArrayList<String>()
    private val hub = ConversationHub(executor, { it.run() })
    private val link = hub.newLink { sent += it; true }
    private fun barrier() { executor.submit {}.get(3, TimeUnit.SECONDS) }
    @After fun close() { executor.shutdownNow(); assertTrue(executor.awaitTermination(3, TimeUnit.SECONDS)) }
    private fun start(callback: (Boolean, String?, String?) -> Unit): Long {
        hub.onAuthAck(link, """{"v":1,"type":"auth_ack","payload":{"ok":true,"capabilities":["conversation_v1"]}}""")
        barrier()
        assertTrue(hub.create("/fixture/workspace", "/fixture/tmux\u001f%1", "pi", "fixture", callback))
        barrier()
        return Json.parseToJsonElement(sent.last()).jsonObject.getValue("payload").jsonObject.getValue("req_id").jsonPrimitive.long
    }
    @Test fun successWithoutAStringIdentityFailsVisiblyAndIsNotPublished() {
        val results = CopyOnWriteArrayList<Triple<Boolean, String?, String?>>()
        val id = start { ok, ref, reason -> results += Triple(ok, ref, reason) }
        hub.onFrame(link, """{"v":1,"type":"conversation_created","payload":{"req_id":$id,"ok":true}}""")
        barrier()
        assertEquals(1, results.size)
        assertFalse("ok=true without native ref cannot be mounted", results.single().first)
        assertNull(results.single().second)
        assertFalse("invalid creation identity must be visible", results.single().third.isNullOrBlank())
        assertFalse(hub.isConversation(""))
    }
    @Test fun nullOrNonstringIdentityDoesNotBecomeAConversation() {
        listOf("null", "42", "\"   \"").forEach { identity ->
            val results = CopyOnWriteArrayList<Triple<Boolean, String?, String?>>()
            val id = start { ok, ref, reason -> results += Triple(ok, ref, reason) }
            hub.onFrame(link, """{"v":1,"type":"conversation_created","payload":{"req_id":$id,"ok":true,"ref":$identity}}""")
            barrier()
            assertFalse("invalid identity $identity accepted", results.single().first)
            assertNull(results.single().second); assertFalse(results.single().third.isNullOrBlank())
        }
    }
    @Test fun confirmedIdentityMountsAnEmptyLiveWindowAndDuplicateRepliesDoNotReplay() {
        val results = CopyOnWriteArrayList<Triple<Boolean, String?, String?>>()
        val id = start { ok, ref, reason -> results += Triple(ok, ref, reason) }
        val ref = "/fixture/tmux\u001f%2"
        val created = buildJsonObject {
            put("v", 1); put("type", "conversation_created")
            putJsonObject("payload") { put("req_id", id); put("ok", true); put("ref", ref) }
        }.toString()
        hub.onFrame(link, created); hub.onFrame(link, created); barrier()
        assertEquals(1, results.size); assertEquals(Triple(true, ref, null), results.single()); assertTrue(hub.isConversation(ref))
        hub.attach(ref); barrier()
        assertEquals("conversation_subscribe", Json.parseToJsonElement(sent.last()).jsonObject["type"]?.jsonPrimitive?.content)
        hub.onFrame(link, buildJsonObject {
            put("v", 1); put("type", "conversation_ready")
            putJsonObject("payload") { put("ref", ref); put("stream", "fixture-stream"); put("head_seq", 0); put("reset", true); put("history_truncated", false); put("running", false); put("mode", "rpc"); put("server_time_ms", 1000) }
        }.toString()); barrier()
        val session = hub.session(ref)
        assertEquals(LinkPhase.Live, session.phase.value); assertTrue(session.state.value.items.isEmpty()); assertEquals(0L, session.state.value.lastSeq)
    }
}
