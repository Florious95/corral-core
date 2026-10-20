package dev.agentmirror.app.conversation.surface

import kotlinx.coroutines.*
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.*
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.Semaphore
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.sync.withPermit
import kotlinx.serialization.json.*
import java.io.ByteArrayOutputStream
import java.nio.ByteBuffer
import java.nio.charset.CodingErrorAction
import java.security.MessageDigest
import java.time.Instant
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicLong
import java.util.concurrent.atomic.AtomicReference

/** Read facts from the trusted host owner, not a profile_ready fabricated by this library. */
data class SurfaceReadAuthority(val hostId: String, val profile: String, val readable: Boolean, val epoch: SurfaceId, val serverNow: Instant?)
data class SurfaceBlobResponse(val status: Int, val mediaType: String, val redirected: Boolean, val body: Flow<ByteArray>)
data class SurfaceCreditReceipt(val stream: StreamKey, val seq: Hex64, val bytes: Int)
sealed interface SurfaceIncoming {
    val wireBytes: Int
    data class Event(val raw: String, override val wireBytes: Int) : SurfaceIncoming
    data class Reference(val sessionId: SurfaceId, val streamId: SurfaceId, val seq: Hex64, val event: SurfaceBlob, override val wireBytes: Int) : SurfaceIncoming
}
/** No socket implementation is provided in this offline stage; the real owner supplies this port.
 * @inv subscribe cleanup detaches only the local read and must not wait on its callback or abort native work.
 */
interface SurfaceReadHost {
    fun authority(): SurfaceReadAuthority
    suspend fun window(request: JsonObject, epoch: SurfaceId): String
    suspend fun subscribe(request: JsonObject, epoch: SurfaceId, receive: (SurfaceIncoming) -> Unit): AutoCloseable
    fun acknowledge(receipt: SurfaceCreditReceipt)
    suspend fun blob(path: String, epoch: SurfaceId): SurfaceBlobResponse
}
interface SurfaceCheckpointStore {
    fun read(session: SessionKey): SurfaceSnapshot?
    /** Atomic private content/tombstones/cursor commit, or throw without committing. */
    fun commit(snapshot: SurfaceSnapshot)
}
/** A trusted app-private streaming sink; never a model-supplied filename or URL. */
interface SurfaceBlobSink {
    fun append(bytes: ByteArray)
    fun finish(): String
    fun abort()
}
data class VerifiedSurfaceResource(val privateHandle: String, val blob: SurfaceBlob)

/** One host-wide budget for all loaders; idle has no tick, thread, or polling loop. */
class SurfaceBulkQueue {
    private val permits = Semaphore(2)
    private val participants = AtomicInteger()
    private val active = AtomicInteger()
    val activeCount: Int get() = active.get()
    suspend fun <T> read(block: suspend () -> T): T {
        if (participants.incrementAndGet() > 66) { participants.decrementAndGet(); SurfaceCodec.fail("bulk queue full") }
        try { return permits.withPermit { active.incrementAndGet(); try { block() } finally { active.decrementAndGet() } } }
        finally { participants.decrementAndGet() }
    }
}

/** CLIENT facade over the eventual single-owner port; not server HostFacade/auth/CAS/archive.
 * @contract Offline fixtures may inject the ports; this class never opens WS or advertises real readiness.
 */
class HostSessionFacade(
    val hostId: String,
    internal val host: SurfaceReadHost,
    internal val persistence: SurfaceCheckpointStore,
    internal val worker: CoroutineDispatcher = Dispatchers.Default,
) {
    init { require(hostId.matches(Regex("[A-Z2-7]{25}[AEIMQUY4]"))) }
    val bulk = SurfaceBulkQueue()
    private val sessions = mutableMapOf<SurfaceId, CommonConversationSession>()
    fun authority(): SurfaceReadAuthority {
        val a = host.authority()
        SurfaceCodec.requireWire(a.hostId == hostId && a.profile == SurfaceCodec.PROFILE && a.readable, "common owner unavailable")
        return a
    }
    @Synchronized fun session(sessionId: SurfaceId): CommonConversationSession = sessions[sessionId] ?: run {
        SurfaceCodec.requireWire(sessions.size < 16, "session cache full")
        CommonConversationSession(this, SessionKey(hostId, sessionId)).also { sessions[sessionId] = it }
    }
    fun closeSession(sessionId: SurfaceId) { val session = synchronized(this) { sessions.remove(sessionId) }; session?.close() }

    /** Stream directly to a private sink; never retain 64MiB full blobs in the UI/model cache.
     * @post finish/private handle is produced only after full actual-byte MIME/size/hash/epoch validation.
     */
    suspend fun readBlob(blob: SurfaceBlob, sink: SurfaceBlobSink, current: () -> Boolean = { true }): VerifiedSurfaceResource = withContext(worker) {
        var finished = false
        try {
            SurfaceCodec.blob(blob); val a = authority()
            SurfaceCodec.requireWire(a.serverNow != null && a.serverNow < SurfaceCodec.timestamp(blob.expiresAt), "Blob expired or clock unavailable")
            bulk.read {
                SurfaceCodec.requireWire(current() && authority().epoch == a.epoch, "stale Blob request")
                val response = host.blob(blob.path, a.epoch)
                SurfaceCodec.requireWire(response.status == 200 && response.mediaType == blob.mediaType && !response.redirected, "Blob HTTP metadata")
                val digest = MessageDigest.getInstance("SHA-256"); var count = 0L
                response.body.collect { chunk ->
                    currentCoroutineContext().ensureActive()
                    SurfaceCodec.requireWire(current() && authority().epoch == a.epoch, "stale Blob response")
                    count += chunk.size
                    SurfaceCodec.requireWire(count <= blob.size && count <= 67_108_864L, "Blob byte budget")
                    digest.update(chunk); sink.append(chunk)
                }
                val hash = digest.digest().joinToString("") { "%02x".format(it) }
                SurfaceCodec.requireWire(count == blob.size && hash == blob.sha256 && current() && authority().epoch == a.epoch, "Blob size/hash/generation mismatch")
                val result = VerifiedSurfaceResource(sink.finish(), blob); finished = true; result
            }
        } finally { if (!finished) sink.abort() }
    }
}

data class SurfaceSessionState(val snapshot: SurfaceSnapshot? = null, val stale: Boolean = true, val loading: Boolean = false, val diagnostic: String? = null, val resyncRequired: Boolean = false)
enum class WindowDirection { before, after, around }

/** Offline-capable coordinator. Each open owns cancellable reads and a bounded event channel.
 * @inv Closing cancels only these reads; late epoch/generation replies cannot replace content or ack.
 */
class CommonConversationSession internal constructor(private val facade: HostSessionFacade, val key: SessionKey) {
    private data class Stamp(val generation: Long, val epoch: SurfaceId)
    private val generation = AtomicLong()
    private val invalid = AtomicBoolean()
    private val subscription = AtomicReference<AutoCloseable?>()
    private val mutex = Mutex()
    private var scope: CoroutineScope? = null
    private var store: SurfaceStore? = null
    private val pages = mutableMapOf<WindowDirection, Deferred<SurfaceSnapshot?>>()
    private val unacked = mutableMapOf<Hex64, Int>()
    private val mutableState = MutableStateFlow(SurfaceSessionState())
    val state: StateFlow<SurfaceSessionState> = mutableState.asStateFlow()
    private fun current(stamp: Stamp): Boolean = stamp.generation == generation.get() && runCatching { facade.authority().epoch == stamp.epoch }.getOrDefault(false)
    private fun newStore(streamId: SurfaceId) = SurfaceStore(StreamKey(key, streamId), facade.persistence::commit)

    suspend fun open(anchor: ReadingAnchor? = null): SurfaceSnapshot? {
        require(anchor == null || anchor.key.stream.session == key)
        close(); invalid.set(false)
        val owner = CoroutineScope(SupervisorJob() + facade.worker); scope = owner
        val stamp = Stamp(generation.get(), facade.authority().epoch)
        return try { owned(owner) {
            mutex.withLock { if (current(stamp)) unacked.clear() }
            mutableState.update { it.copy(loading = true, diagnostic = null, resyncRequired = false) }
            facade.persistence.read(key)?.let { cached ->
                try {
                    val restored = newStore(cached.key.streamId); restored.restore(cached)
                    if (current(stamp)) { store = restored; mutableState.value = SurfaceSessionState(restored.snapshot, stale = true, loading = true) }
                } catch (_: Exception) { if (current(stamp)) mutableState.update { it.copy(diagnostic = "INVALID_CACHE") } }
            }
            val request = windowRequest(store?.key?.streamId, if (anchor == null) null else WindowDirection.around, anchor?.key?.locator, null, true)
            val raw = facade.bulk.read { facade.host.window(request, stamp.epoch) }
            if (!current(stamp)) return@owned null
            SurfaceCodec.requireWire(raw.toByteArray(Charsets.UTF_8).size <= 65536, "initial window byte budget")
            val page = SurfaceCodec.decodeWindow(raw)
            SurfaceCodec.requireWire(page.sessionId == key.sessionId && page.items.size <= 32, "initial window identity/limit")
            val snapshot = mutex.withLock {
                if (!current(stamp)) return@owned null
                val fresh = newStore(page.streamId); fresh.anchor = anchor?.key?.locator; fresh.applyWindow(page); store = fresh
                mutableState.value = SurfaceSessionState(fresh.snapshot, stale = false); fresh.snapshot
            }
            val channel = Channel<SurfaceIncoming>(64)
            owner.coroutineContext[Job]!!.invokeOnCompletion { channel.cancel() }
            owner.launch { for (message in channel) try { receiveAt(message, stamp) } catch (cancelled: CancellationException) { throw cancelled } catch (_: Exception) { fault(stamp) } }
            val payload = buildJsonObject { put("session_id", key.sessionId.value); put("stream_id", page.streamId.value); put("after_seq", page.snapshotSeq.value); put("snapshot_token", page.snapshotToken) }
            val detach = facade.host.subscribe(payload, stamp.epoch) { message ->
                if (current(stamp) && !invalid.get() && !channel.trySend(message).isSuccess) fault(stamp)
            }
            if (!current(stamp) || invalid.get()) detach.close() else subscription.set(detach)
            snapshot
        } } catch (cancelled: CancellationException) {
            if (current(stamp)) mutableState.update { it.copy(loading = false) }
            throw cancelled
        } catch (error: Exception) {
            if (current(stamp)) mutableState.update { it.copy(loading = false, diagnostic = "WINDOW_READ_FAILED", resyncRequired = true) }
            throw error
        }
    }

    suspend fun page(direction: WindowDirection, locator: Hex64): SurfaceSnapshot? {
        val owner = scope ?: SurfaceCodec.fail("session not open")
        val deferred = synchronized(pages) {
            pages[direction] ?: owner.async(start = CoroutineStart.LAZY) {
                val stamp = Stamp(generation.get(), facade.authority().epoch)
                val base = mutex.withLock { store?.snapshot ?: SurfaceCodec.fail("window not initialized") }
                val request = windowRequest(base.key.streamId, direction, locator, base.snapshotToken, false)
                val raw = facade.bulk.read { facade.host.window(request, stamp.epoch) }
                if (!current(stamp)) return@async null
                mutex.withLock {
                    if (!current(stamp) || store?.snapshot?.snapshotToken != base.snapshotToken) return@withLock null
                    val result = store!!.applyWindow(SurfaceCodec.decodeWindow(raw))
                    mutableState.value = SurfaceSessionState(result.snapshot, stale = false); result.snapshot
                }
            }.also { pages[direction] = it }
        }
        deferred.invokeOnCompletion { synchronized(pages) { if (pages[direction] === deferred) pages.remove(direction) } }
        deferred.start()
        return try { deferred.await() } catch (cancelled: CancellationException) { deferred.cancel(); throw cancelled }
    }

    suspend fun receive(message: SurfaceIncoming) = withContext(facade.worker) {
        val stamp = Stamp(generation.get(), facade.authority().epoch)
        try { receiveAt(message, stamp) } catch (cancelled: CancellationException) { throw cancelled } catch (error: Exception) { fault(stamp); throw error }
    }
    private suspend fun receiveAt(message: SurfaceIncoming, stamp: Stamp) {
        if (!current(stamp)) return
        SurfaceCodec.requireWire(!invalid.get() && message.wireBytes in 1..16384, "stream invalid/control budget")
        val event = when (message) {
            is SurfaceIncoming.Event -> {
                SurfaceCodec.requireWire(message.raw.toByteArray(Charsets.UTF_8).size <= 16384, "WS event byte budget")
                SurfaceCodec.decodeEvent(message.raw)
            }
            is SurfaceIncoming.Reference -> {
                val stream = mutex.withLock { store?.key?.streamId }
                SurfaceCodec.requireWire(message.sessionId == key.sessionId && message.streamId == stream && message.event.size <= 1_048_576 && message.event.mediaType == "application/json", "event reference identity/budget")
                val buffer = ByteArrayOutputStream()
                val sink = object : SurfaceBlobSink {
                    override fun append(bytes: ByteArray) { buffer.write(bytes) }
                    override fun finish() = "private-event-buffer"
                    override fun abort() { buffer.reset() }
                }
                facade.readBlob(message.event, sink) { current(stamp) }
                val decoder = Charsets.UTF_8.newDecoder().onMalformedInput(CodingErrorAction.REPORT).onUnmappableCharacter(CodingErrorAction.REPORT)
                SurfaceCodec.decodeEvent(decoder.decode(ByteBuffer.wrap(buffer.toByteArray())).toString()).also { SurfaceCodec.requireWire(it.seq == message.seq, "event reference seq") }
            }
        }
        mutex.withLock {
            if (!current(stamp)) return
            val active = store ?: SurfaceCodec.fail("window not initialized")
            SurfaceCodec.requireWire(event.sessionId == key.sessionId && event.streamId == active.key.streamId, "foreign event stream")
            unacked[event.seq] = (unacked[event.seq] ?: 0) + message.wireBytes
            SurfaceCodec.requireWire(unacked.size <= 64 && unacked.values.sumOf { it.toLong() } <= 1_048_576, "unacked event budget")
            val result = active.applyEvent(event)
            if (!current(stamp)) return
            val covered = unacked.filterKeys { it <= result.ackSeq!! }; covered.keys.forEach(unacked::remove)
            mutableState.value = SurfaceSessionState(result.snapshot, stale = false, diagnostic = if (result.awaitingSeq != null) "STREAM_GAP_AWAITING_PREFIX" else null)
            if (covered.isNotEmpty()) facade.host.acknowledge(SurfaceCreditReceipt(active.key, result.ackSeq!!, covered.values.sum()))
        }
    }

    private fun windowRequest(stream: SurfaceId?, direction: WindowDirection?, locator: Hex64?, token: String?, initial: Boolean) = buildJsonObject {
        put("session_id", key.sessionId.value); put("stream_id", stream?.let { JsonPrimitive(it.value) } ?: JsonNull)
        putJsonObject("anchor") { put("mode", direction?.name ?: "tail"); locator?.let { put("locator", it.value) } }
        put("limit", if (initial) 32 else 100); put("max_bytes", if (initial) 65536 else 1048576); put("snapshot_token", token?.let(::JsonPrimitive) ?: JsonNull)
    }
    private suspend fun <T> owned(owner: CoroutineScope, block: suspend () -> T): T {
        val task = owner.async { block() }
        return try { task.await() } catch (cancelled: CancellationException) { task.cancel(); throw cancelled }
    }
    private fun fault(stamp: Stamp) {
        if (current(stamp) && invalid.compareAndSet(false, true)) {
            runCatching { subscription.getAndSet(null)?.close() }
            mutableState.update { it.copy(loading = false, diagnostic = "INVALID_OR_UNCOMMITTED_STREAM", resyncRequired = true) }
        }
    }
    fun close() {
        generation.incrementAndGet(); scope?.cancel(); scope = null
        runCatching { subscription.getAndSet(null)?.close() }
        synchronized(pages) { pages.clear() }
        // Old event queue belongs to the cancelled scope; do not mutate its in-flight store here.
        mutableState.update { it.copy(loading = false, stale = true) }
    }
}
