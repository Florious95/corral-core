package dev.agentmirror.app.conversation.surface

/** A checkpoint contains content/tombstones and its highest contiguous cursor as one unit. */
data class SurfaceSnapshot(
    val key: StreamKey,
    val items: List<SurfaceItem> = emptyList(),
    val tombstones: Map<Hex64, Hex64> = emptyMap(),
    val cursor: Hex64? = null,
    val snapshotSeq: Hex64? = null,
    val snapshotToken: String? = null,
    val retainedFromLocator: Hex64? = null,
    val historyComplete: Boolean = false,
    val hasBefore: Boolean = false,
    val hasAfter: Boolean = false,
    val tailLocator: Hex64? = null,
)
data class SurfaceApplyResult(val snapshot: SurfaceSnapshot, val ackSeq: Hex64?, val appended: Set<Hex64>, val awaitingSeq: Hex64?)

/** Serial-worker reducer with a mandatory atomic persistence port (no default fake durability).
 * @contract persist must atomically save the entire checkpoint or throw without committing it.
 * @post ackSeq is returned only after persist succeeds; failed admission preserves the old state.
 * @inv Revision monotonicity, tombstones, fixed snapshot H, <=1000 items / 8MiB; no I/O or timers owned.
 */
class SurfaceStore(
    val key: StreamKey,
    private val persist: (SurfaceSnapshot) -> Unit,
    private val maxItems: Int = 1000,
    private val maxBytes: Int = 8 * 1024 * 1024,
) {
    init { require(maxItems in 1..1000 && maxBytes in 1..8 * 1024 * 1024) }
    var snapshot = SurfaceSnapshot(key)
        private set
    private var pending = sortedMapOf<Hex64, SurfaceEvent>()
    private var recent = linkedMapOf<Hex64, SurfaceEvent>()
    var protectedLocators: Set<Hex64> = emptySet()
    var anchor: Hex64? = null

    fun restore(checkpoint: SurfaceSnapshot) {
        requireIdentity(checkpoint.key.session.sessionId, checkpoint.key.streamId)
        SurfaceCodec.requireWire(checkpoint.key == key, "cache host identity")
        if (checkpoint.snapshotToken == null) {
            SurfaceCodec.requireWire(checkpoint.cursor == null && checkpoint.snapshotSeq == null && checkpoint.items.isEmpty() && checkpoint.tombstones.isEmpty(), "uninitialized cache contains progress")
        } else {
            SurfaceCodec.opaque(checkpoint.snapshotToken)
            SurfaceCodec.requireWire(checkpoint.cursor != null && checkpoint.snapshotSeq != null && checkpoint.cursor >= checkpoint.snapshotSeq, "cache snapshot/cursor mismatch")
        }
        SurfaceCodec.requireWire(checkpoint.items.map { it.locator } == checkpoint.items.map { it.locator }.distinct().sorted(), "cache ordering")
        SurfaceCodec.requireWire(checkpoint.items.none { checkpoint.tombstones.containsKey(it.locator) }, "cache resurrected tombstone")
        SurfaceCodec.requireWire(checkpoint.tombstones.size <= 1000, "cache tombstone budget")
        snapshot = bounded(checkpoint.copy(items = checkpoint.items.toList(), tombstones = checkpoint.tombstones.toMap()))
        pending.clear(); recent.clear()
    }

    /** First page establishes H; subsequent pages must use the exact same snapshot token and H. */
    fun applyWindow(page: SurfaceWindow): SurfaceApplyResult {
        requireIdentity(page.sessionId, page.streamId)
        val old = snapshot
        SurfaceCodec.requireWire(old.snapshotToken == null || (old.snapshotToken == page.snapshotToken && old.snapshotSeq == page.snapshotSeq), "window snapshot changed; explicit resync required")
        val rows = old.items.associateBy { it.locator }.toMutableMap()
        page.items.forEach { merge(rows, old.tombstones, it) }
        val next = bounded(old.copy(
            items = rows.values.sortedBy { it.locator }, cursor = old.cursor ?: page.snapshotSeq,
            snapshotSeq = page.snapshotSeq, snapshotToken = page.snapshotToken,
            retainedFromLocator = page.retainedFromLocator, historyComplete = page.historyComplete,
            hasBefore = page.hasBefore, hasAfter = page.hasAfter, tailLocator = page.tailLocator,
        ))
        persist(next); snapshot = next
        return SurfaceApplyResult(next, next.cursor, emptySet(), pending.keys.firstOrNull())
    }

    fun applyEvent(event: SurfaceEvent): SurfaceApplyResult {
        requireIdentity(event.sessionId, event.streamId)
        val cursor = snapshot.cursor ?: SurfaceCodec.fail("snapshot required before events")
        recent[event.seq]?.let { SurfaceCodec.requireWire(it == event, "same sequence conflicting event") }
        if (event.seq <= cursor) {
            event.item?.let { incoming ->
                snapshot.items.firstOrNull { it.locator == incoming.locator && it.revision == incoming.revision }?.let {
                    SurfaceCodec.requireWire(it == incoming, "same revision conflicting content")
                }
            }
            return SurfaceApplyResult(snapshot, cursor, emptySet(), pending.keys.firstOrNull())
        }
        val waiting = pending.toSortedMap()
        waiting[event.seq]?.let { SurfaceCodec.requireWire(it == event, "queued sequence conflict") }
        waiting[event.seq] = event
        SurfaceCodec.requireWire(waiting.size <= 64 && waiting.values.sumOf { it.item?.encodedBytes?.toLong() ?: 256L } <= 1_048_576, "event gap buffer full; resync required")
        val rows = snapshot.items.associateBy { it.locator }.toMutableMap()
        val tombs = snapshot.tombstones.toMutableMap()
        val appended = linkedSetOf<Hex64>()
        val applied = mutableListOf<SurfaceEvent>()
        var highest = cursor
        while (highest.value != "ffffffffffffffff") {
            val e = waiting.remove(highest.next()) ?: break
            val old = rows[e.locator]; val deleted = tombs[e.locator]
            if (e.kind == WindowEventKind.delete) {
                SurfaceCodec.requireWire(e.item == null, "delete contains item")
                if (old != null) SurfaceCodec.requireWire(old.revision != e.revision, "delete reuses content revision")
                if ((old == null || e.revision > old.revision) && (deleted == null || e.revision > deleted)) {
                    rows.remove(e.locator); tombs[e.locator] = e.revision
                }
            } else {
                val item = e.item ?: SurfaceCodec.fail("event item missing")
                SurfaceCodec.requireWire(item.locator == e.locator && item.revision == e.revision, "event coordinates")
                val inserted = merge(rows, tombs, item)
                if (inserted && e.kind == WindowEventKind.append && old == null && deleted == null) appended += e.locator
            }
            applied += e; highest = e.seq
        }
        SurfaceCodec.requireWire(tombs.size <= 1000, "tombstone budget full; resync required")
        val next = bounded(snapshot.copy(items = rows.values.sortedBy { it.locator }, tombstones = tombs.toMap(), cursor = highest))
        if (applied.isNotEmpty()) { persist(next); snapshot = next }
        pending = waiting
        applied.forEach { recent[it.seq] = it }
        while (recent.size > 64) recent.remove(recent.keys.first())
        return SurfaceApplyResult(snapshot, snapshot.cursor, appended, pending.keys.firstOrNull())
    }

    private fun merge(rows: MutableMap<Hex64, SurfaceItem>, tombs: Map<Hex64, Hex64>, incoming: SurfaceItem): Boolean {
        val deleted = tombs[incoming.locator]
        // A deleted logical item cannot be resurrected by a late page (even one with a forged higher revision).
        if (deleted != null) return false
        val old = rows[incoming.locator]
        if (old != null && old.revision >= incoming.revision) {
            SurfaceCodec.requireWire(old.revision != incoming.revision || old == incoming, "same revision conflicting content")
            return false
        }
        rows[incoming.locator] = incoming
        return true
    }

    private fun bounded(value: SurfaceSnapshot): SurfaceSnapshot {
        val rows = value.items.toMutableList()
        var bytes = rows.sumOf { it.encodedBytes.toLong() }
        SurfaceCodec.requireWire(rows.all { it.encodedBytes in 1..1_048_576 }, "cache item byte accounting")
        while (rows.size > maxItems || bytes > maxBytes) {
            val candidates = rows.withIndex().filter { it.value.locator !in protectedLocators && it.value.locator != anchor }
            val index = if (anchor == null) candidates.firstOrNull()?.index else {
                val pivot = rows.indexOfFirst { it.locator >= anchor!! }.let { if (it < 0) rows.lastIndex else it }
                candidates.maxByOrNull { kotlin.math.abs(it.index - pivot) }?.index
            }
            SurfaceCodec.requireWire(index != null, "protected cache exceeds budget")
            bytes -= rows.removeAt(index!!).encodedBytes
        }
        return value.copy(items = rows.toList())
    }
    private fun requireIdentity(session: SurfaceId, stream: SurfaceId) {
        SurfaceCodec.requireWire(session == key.session.sessionId && stream == key.streamId, "foreign session/stream")
    }
}
