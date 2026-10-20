package dev.agentmirror.app.conversation.surface

import kotlinx.coroutines.*
import kotlinx.coroutines.flow.flowOf
import kotlinx.serialization.json.*
import org.junit.Assert.*
import org.junit.Test
import java.io.ByteArrayOutputStream
import java.security.MessageDigest
import java.time.Instant

class DeveloperSurfaceSessionTest {
    private val session = SurfaceId("11111111-1111-4111-8111-111111111111")
    private val stream = SurfaceId("22222222-2222-4222-8222-222222222222")
    private val epoch = SurfaceId("33333333-3333-4333-8333-333333333333")
    private val hostId = "AAAQEAYEAUDAOCAJBIFQYDIOB4"
    private fun hex(n: Int) = n.toString(16).padStart(16, '0')
    private val page = """{"session_id":"${session.value}","stream_id":"${stream.value}","snapshot_seq":"${hex(0)}","snapshot_token":"snapshot","items":[],"before":null,"after":null,"has_before":false,"has_after":false,"retained_from_locator":null,"history_complete":true,"tail_locator":null}"""
    private fun event(n: Int) = """{"session_id":"${session.value}","stream_id":"${stream.value}","seq":"${hex(n)}","kind":"append","locator":"${hex(n)}","revision":"${hex(1)}","item":{"locator":"${hex(n)}","revision":"${hex(1)}","role":"assistant","created_at":"2026-01-01T00:00:00.000Z","content":{"kind":"text","text":"fixture"}}}"""
    private inner class Host : SurfaceReadHost, SurfaceCheckpointStore {
        val receipts = mutableListOf<SurfaceCreditReceipt>()
        val checkpoints = mutableListOf<SurfaceSnapshot>()
        var windowGate: CompletableDeferred<String>? = null
        val windowEntered = CompletableDeferred<Unit>()
        var closed = 0
        var subscriptions = 0
        var failDisk = false
        var lastRequest: JsonObject? = null
        var body = "fixture".toByteArray()
        override fun authority() = SurfaceReadAuthority(hostId, SurfaceCodec.PROFILE, true, epoch, Instant.parse("2026-01-01T00:00:00.000Z"))
        override suspend fun window(request: JsonObject, epoch: SurfaceId): String { lastRequest = request; windowEntered.complete(Unit); return windowGate?.await() ?: page }
        override suspend fun subscribe(request: JsonObject, epoch: SurfaceId, receive: (SurfaceIncoming) -> Unit): AutoCloseable {
            subscriptions++; assertEquals(hex(0), request["after_seq"]?.jsonPrimitive?.content)
            return AutoCloseable { closed++ }
        }
        override fun acknowledge(receipt: SurfaceCreditReceipt) { receipts += receipt }
        override suspend fun blob(path: String, epoch: SurfaceId) = SurfaceBlobResponse(200, "text/plain", false, flowOf(body))
        override fun read(session: SessionKey): SurfaceSnapshot? = null
        override fun commit(snapshot: SurfaceSnapshot) { if (failDisk) error("fixture disk full"); checkpoints += snapshot }
        fun facade() = HostSessionFacade(hostId, this, this, Dispatchers.Unconfined)
    }
    @Test fun prefixPersistencePrecedesCreditsAndCloseOnlyDetachesLocalRead() = runBlocking {
        val host = Host(); val facade = host.facade(); val active = facade.session(session)
        active.open(); assertEquals(32, host.lastRequest?.get("limit")?.jsonPrimitive?.int)
        active.receive(SurfaceIncoming.Event(event(2), 300)); assertTrue(host.receipts.isEmpty())
        active.receive(SurfaceIncoming.Event(event(1), 300))
        assertEquals(Hex64(hex(2)), host.checkpoints.last().cursor)
        assertEquals(600, host.receipts.single().bytes); assertEquals(Hex64(hex(2)), host.receipts.single().seq)
        active.close(); assertEquals(1, host.closed); assertEquals(0, facade.bulk.activeCount)
    }
    @Test fun diskFailurePreservesReadableCheckpointAndDoesNotAck() = runBlocking {
        val host = Host(); val active = host.facade().session(session); active.open(); host.failDisk = true
        try { active.receive(SurfaceIncoming.Event(event(1), 300)); fail("disk failure accepted") } catch (_: IllegalStateException) {}
        assertTrue(host.receipts.isEmpty()); assertEquals(Hex64.ZERO, active.state.value.snapshot?.cursor)
        assertTrue(active.state.value.resyncRequired); active.close()
    }
    @Test fun closeCancelsOwnedReadAndCannotSubscribeFromDelayedReply() = runBlocking {
        val host = Host(); host.windowGate = CompletableDeferred()
        val facade = host.facade(); val active = facade.session(session)
        val opening = async(start = CoroutineStart.UNDISPATCHED) { active.open() }; host.windowEntered.await()
        active.close(); host.windowGate!!.complete(page)
        try { opening.await(); fail("owned open was not cancelled") } catch (_: CancellationException) {}
        assertEquals(0, host.subscriptions); assertEquals(0, facade.bulk.activeCount)
    }
    @Test fun sharedBulkBudgetOnlyRunsTwoBodiesAtOnce() = runBlocking {
        val queue = SurfaceBulkQueue(); val gates = List(3) { CompletableDeferred<Unit>() }; val entered = List(3) { CompletableDeferred<Unit>() }
        val jobs = gates.indices.map { i -> async(start = CoroutineStart.UNDISPATCHED) { queue.read { entered[i].complete(Unit); gates[i].await() } } }
        entered[0].await(); entered[1].await(); assertEquals(2, queue.activeCount); assertFalse(entered[2].isCompleted)
        gates[0].complete(Unit); entered[2].await(); assertEquals(2, queue.activeCount)
        gates[1].complete(Unit); gates[2].complete(Unit); jobs.awaitAll(); assertEquals(0, queue.activeCount)
    }
    @Test fun streamingBlobHashValidationFinishesOnlyVerifiedPrivateSink() = runBlocking {
        val host = Host(); val facade = host.facade()
        val hash = MessageDigest.getInstance("SHA-256").digest(host.body).joinToString("") { "%02x".format(it) }
        val blob = SurfaceBlob("/v1/blobs/$hash", host.body.size.toLong(), hash, "text/plain", "2026-01-01T00:00:05.000Z")
        class Sink : SurfaceBlobSink {
            val bytes = ByteArrayOutputStream(); var done = false; var aborted = false
            override fun append(bytes: ByteArray) { this.bytes.write(bytes) }
            override fun finish(): String { done = true; return "private-fixture-handle" }
            override fun abort() { aborted = true }
        }
        val good = Sink(); assertEquals("private-fixture-handle", facade.readBlob(blob, good).privateHandle); assertTrue(good.done); assertFalse(good.aborted)
        val bad = Sink(); host.body = "wrong".toByteArray()
        try { facade.readBlob(blob, bad); fail("bad hash/size accepted") } catch (_: SurfaceProtocolException) {}
        assertFalse(bad.done); assertTrue(bad.aborted); assertEquals(0, facade.bulk.activeCount)
    }
}
