package dev.agentmirror.app.conversation.surface

import kotlinx.serialization.json.*

/** Window items use their own unsigned coordinates, never the legacy Pi sequence type. */
data class SurfaceItem(val locator: Hex64, val revision: Hex64, val role: String, val createdAt: String, val content: SurfaceContent, val encodedBytes: Int)
sealed interface SurfaceContent {
    data class Text(val text: String) : SurfaceContent
    data class Resource(val resource: SurfaceBlob, val previewText: String, val previewComplete: Boolean) : SurfaceContent
    data class Card(val card: SurfaceCard) : SurfaceContent
}
data class SurfaceWindow(
    val sessionId: SurfaceId, val streamId: SurfaceId, val snapshotSeq: Hex64, val snapshotToken: String,
    val items: List<SurfaceItem>, val before: Hex64?, val after: Hex64?, val hasBefore: Boolean, val hasAfter: Boolean,
    val retainedFromLocator: Hex64?, val historyComplete: Boolean, val tailLocator: Hex64?,
)
enum class WindowEventKind { append, replace, delete }
data class SurfaceEvent(
    val sessionId: SurfaceId, val streamId: SurfaceId, val seq: Hex64, val kind: WindowEventKind,
    val locator: Hex64, val revision: Hex64, val item: SurfaceItem?,
)

/** Structural/semantic paging validation shared by the HTTP and WS admission paths.
 * @inv No item with a conflicting nested card identity enters a window.
 */
internal object SurfacePaging {
    private fun id(o: JsonObject, field: String) = SurfaceId(SurfaceCodec.string(o, field))
    private fun hex(o: JsonObject, field: String) = Hex64(SurfaceCodec.string(o, field))
    private fun nullableHex(o: JsonObject, field: String) = if (o[field] == JsonNull) null else hex(o, field)
    private fun boolean(o: JsonObject, field: String): Boolean {
        val p = o[field] as? JsonPrimitive ?: SurfaceCodec.fail("boolean required")
        SurfaceCodec.requireWire(!p.isString && p.booleanOrNull != null, "boolean required")
        return p.boolean
    }
    private fun obj(e: JsonElement?): JsonObject = e as? JsonObject ?: SurfaceCodec.fail("object required")

    fun window(source: String): SurfaceWindow = SurfaceCodec.guarded {
        val o = obj(StrictSurfaceJson.parse(source, 1_048_576))
        SurfaceCodec.exact(o, setOf("session_id", "stream_id", "snapshot_seq", "snapshot_token", "items", "before", "after", "has_before", "has_after", "retained_from_locator", "history_complete", "tail_locator"))
        val session = id(o, "session_id"); val stream = id(o, "stream_id"); val token = SurfaceCodec.string(o, "snapshot_token")
        SurfaceCodec.opaque(token)
        val items = o["items"] as? JsonArray ?: SurfaceCodec.fail("items array required")
        SurfaceCodec.count(items, 0, 100)
        val rows = items.map { item(obj(it), session) }
        val locators = rows.map { it.locator }
        SurfaceCodec.requireWire(locators == locators.distinct().sorted(), "window locator ordering")
        val before = nullableHex(o, "before"); val after = nullableHex(o, "after")
        SurfaceCodec.requireWire(before == locators.firstOrNull() && after == locators.lastOrNull(), "window edges")
        SurfaceWindow(session, stream, hex(o, "snapshot_seq"), token, rows, before, after, boolean(o, "has_before"), boolean(o, "has_after"), nullableHex(o, "retained_from_locator"), boolean(o, "history_complete"), nullableHex(o, "tail_locator"))
    }

    fun event(source: String): SurfaceEvent = SurfaceCodec.guarded {
        val o = obj(StrictSurfaceJson.parse(source, 1_048_576))
        val kind = WindowEventKind.valueOf(SurfaceCodec.string(o, "kind"))
        val fields = setOf("session_id", "stream_id", "seq", "kind", "locator", "revision")
        SurfaceCodec.exact(o, if (kind == WindowEventKind.delete) fields else fields + "item")
        val session = id(o, "session_id"); val locator = hex(o, "locator"); val revision = hex(o, "revision")
        val row = if (kind == WindowEventKind.delete) null else item(obj(o["item"]), session)
        SurfaceCodec.requireWire(row == null || (row.locator == locator && row.revision == revision), "event item coordinates")
        SurfaceEvent(session, id(o, "stream_id"), hex(o, "seq"), kind, locator, revision, row)
    }

    private fun item(o: JsonObject, session: SurfaceId): SurfaceItem {
        SurfaceCodec.exact(o, setOf("locator", "revision", "role", "created_at", "content"))
        val locator = hex(o, "locator"); val revision = hex(o, "revision")
        val role = SurfaceCodec.string(o, "role"); val createdAt = SurfaceCodec.string(o, "created_at")
        SurfaceCodec.requireWire(role in setOf("user", "assistant", "system", "tool"), "item role")
        SurfaceCodec.timestamp(createdAt)
        val c = obj(o["content"])
        val content = when (SurfaceCodec.string(c, "kind")) {
            "text" -> {
                SurfaceCodec.exact(c, setOf("kind", "text")); val text = SurfaceCodec.string(c, "text")
                SurfaceCodec.limit(text, 4096); SurfaceContent.Text(text)
            }
            "resource" -> {
                SurfaceCodec.exact(c, setOf("kind", "resource", "preview_text", "preview_complete"))
                val blob = SurfaceCodec.json.decodeFromJsonElement<SurfaceBlob>(c.getValue("resource")); SurfaceCodec.blob(blob)
                val preview = SurfaceCodec.string(c, "preview_text"); SurfaceCodec.limit(preview, 2048, 1)
                SurfaceContent.Resource(blob, preview, boolean(c, "preview_complete"))
            }
            "card" -> {
                SurfaceCodec.exact(c, setOf("kind", "card"))
                SurfaceContent.Card(SurfaceCodec.card(obj(c["card"]), session, locator, revision))
            }
            else -> SurfaceCodec.fail("item content discriminator")
        }
        return SurfaceItem(locator, revision, role, createdAt, content, o.toString().toByteArray(Charsets.UTF_8).size)
    }
}
