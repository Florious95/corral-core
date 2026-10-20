package dev.agentmirror.app.conversation.surface

import kotlinx.serialization.decodeFromString
import kotlinx.serialization.json.*
import java.time.Instant

/** Exact corral_common_v1_1 card decoder; invalid wire is not converted into an ack-able card.
 * @contract Input is untrusted complete UTF-8 JSON; output satisfies structure and cross-field rules.
 * @err SurfaceProtocolException contains a content-free diagnostic, never raw provider text.
 * @inv No I/O, hidden reasoning inference, native action, or fallback fabrication occurs here.
 */
object SurfaceCodec {
    const val PROFILE = "corral_common_v1_1"
    const val MAX_CARD_BYTES = 1_048_576
    internal val json = Json { ignoreUnknownKeys = false; isLenient = false; explicitNulls = true; coerceInputValues = false }

    fun decodeCard(
        source: String,
        expectedSession: SurfaceId? = null,
        expectedLocator: Hex64? = null,
        expectedRevision: Hex64? = null,
    ): SurfaceCard = guarded {
        val value = StrictSurfaceJson.parse(source, MAX_CARD_BYTES) as? JsonObject ?: fail("card object required")
        card(value, expectedSession, expectedLocator, expectedRevision)
    }

    fun decodeWindow(source: String): SurfaceWindow = SurfacePaging.window(source)
    fun decodeEvent(source: String): SurfaceEvent = SurfacePaging.event(source)
    fun decodeOperation(source: String): SurfaceOperation = guarded {
        val operation = json.decodeFromJsonElement<SurfaceOperation>(StrictSurfaceJson.parse(source, 16384))
        validateOperation(operation); operation
    }
    fun assertProfile(profile: String) { requireWire(profile == PROFILE, "unsupported surface profile") }
    fun provider(provider: String): String {
        requireWire(provider in setOf("pi", "grok", "codex", "claude_code", "unknown", "cursor"), "unsupported provider discriminator")
        return provider
    }
    internal fun validateOperation(operation: SurfaceOperation) {
        timestamp(operation.expiresAt); operation.resultResource?.let(::blob); operation.error?.let(::validateError)
    }
    internal fun validateError(error: SurfaceError) {
        limit(error.message, 512); requireWire(error.retryAfterMs in 0..60000, "error retry budget")
    }

    internal fun card(value: JsonObject, session: SurfaceId?, locator: Hex64?, revision: Hex64?): SurfaceCard {
        exact(value, setOf("schema_version", "type", "card_id", "session_id", "locator", "revision", "summary", "raw_resource", "body"))
        requireWire(value["schema_version"] == JsonPrimitive(1), "card schema version")
        val header = CardHeader(
            SurfaceId(string(value, "card_id")), SurfaceId(string(value, "session_id")),
            Hex64(string(value, "locator")), Hex64(string(value, "revision")), string(value, "summary"),
            if (value["raw_resource"] == JsonNull) null else json.decodeFromJsonElement<SurfaceBlob>(value.getValue("raw_resource")),
        )
        requireWire(session == null || session == header.sessionId, "card session mismatch")
        requireWire(locator == null || locator == header.locator, "card locator mismatch")
        requireWire(revision == null || revision == header.revision, "card revision mismatch")
        limit(header.summary, 256)
        header.rawResource?.let(::blob)
        val body = value.getValue("body")
        val card = when (string(value, "type")) {
            "ToolExecutionCard" -> ToolExecutionCard(header, json.decodeFromJsonElement(body))
            "FileDiffCard" -> FileDiffCard(header, json.decodeFromJsonElement(body))
            "ArtifactCard" -> ArtifactCard(header, json.decodeFromJsonElement(body))
            "ApprovalDialog" -> ApprovalDialog(header, json.decodeFromJsonElement(body))
            "FallbackRawCard" -> FallbackRawCard(header, json.decodeFromJsonElement(body))
            "ThinkingCard" -> ThinkingCard(header, json.decodeFromJsonElement(body))
            "QuestionnaireCard" -> QuestionnaireCard(header, json.decodeFromJsonElement(body))
            else -> fail("unsupported wire card discriminator")
        }
        validate(card)
        return card
    }

    internal fun validate(card: SurfaceCard) {
        when (card) {
            is ToolExecutionCard -> with(card.body) {
                limit(toolName, 128); opaque(executionId); limit(inputPreview, 2048); limit(outputPreview, 2048)
                count(resources, 0, 8); resources.forEach(::blob)
                val start = startedAt?.let(::timestamp); val end = finishedAt?.let(::timestamp)
                requireWire(start == null || end == null || end >= start, "tool time order")
                requireWire(status !in setOf(ToolStatus.queued, ToolStatus.running) || exitCode == null, "unfinished tool exit code")
            }
            is FileDiffCard -> with(card.body) {
                count(files, 0, 64); diffResource?.let(::blob)
                requireWire(!truncated || diffResource != null, "truncated diff without complete resource")
                files.forEach { file ->
                    path(file.path); file.oldPath?.let(::path); file.language?.let { limit(it, 64) }
                    requireWire((file.status == DiffStatus.renamed) == (file.oldPath != null), "diff rename identity")
                    count(file.hunks, 0, 20)
                    file.hunks.forEach { h ->
                        requireWire(listOf(h.oldStart, h.oldLines, h.newStart, h.newLines).all { it >= 0 }, "negative diff coordinate")
                        count(h.lines, 0, 200); h.lines.forEach { limit(it.text, 2048) }
                        requireWire(h.lines.count { it.kind != DiffKind.add } == h.oldLines, "diff old count")
                        requireWire(h.lines.count { it.kind != DiffKind.remove } == h.newLines, "diff new count")
                    }
                }
            }
            is ArtifactCard -> with(card.body) {
                limit(filename, 255, 1)
                requireWire(filename !in setOf(".", "..") && filename.none { it == '/' || it == '\\' || it < ' ' }, "artifact filename")
                blob(resource); limit(description, 1024)
            }
            is ApprovalDialog -> with(card.body) {
                limit(scopeText, 2048); timestamp(expiresAt)
                requireWire(choices.size == 2 && choices.toSet() == setOf(ApprovalChoice.allow_once, ApprovalChoice.deny), "approval choices")
            }
            is FallbackRawCard -> with(card.body) { limit(providerType, 128); limit(textPreview, 4096) }
            is ThinkingCard -> with(card.body) {
                requireWire(source == "provider_public", "thinking disclosure source")
                limit(textPreview, 4096, 1); val start = timestamp(startedAt); val end = endedAt?.let(::timestamp)
                requireWire(end == null || end >= start, "thinking time order")
                contentResource?.let { blob(it); requireWire(it.mediaType == "text/plain", "thinking resource MIME") }
                requireWire(previewComplete || contentResource != null, "thinking incomplete without resource")
                val allowed = when (state) {
                    ThinkingState.streaming -> setOf(null)
                    ThinkingState.completed -> setOf(ThinkingEnd.text_boundary, ThinkingEnd.tool_boundary, ThinkingEnd.turn_finished)
                    ThinkingState.cancelled -> setOf(ThinkingEnd.user_cancel)
                    ThinkingState.interrupted -> setOf(ThinkingEnd.transport_lost, ThinkingEnd.instance_replaced, ThinkingEnd.timeout)
                    ThinkingState.failed -> setOf(ThinkingEnd.native_error)
                }
                requireWire((state == ThinkingState.streaming) == (endedAt == null) && endReason in allowed, "thinking terminal evidence")
            }
            is QuestionnaireCard -> questionnaire(card.body)
        }
    }

    internal fun questionnaire(body: QuestionnaireBody) = with(body) {
        limit(intro, 4096); count(questions, 1, 16); unique(questions.map { it.questionId })
        questions.forEach { q ->
            opaque(q.questionId); limit(q.prompt, 2048, 1); count(q.options, 1, 32); unique(q.options.map { it.optionId })
            q.options.forEach { opaque(it.optionId); limit(it.label, 512, 1) }
        }
        timestamp(expiresAt); resolvedAt?.let(::timestamp); count(answers, 0, 16)
        answers.forEach { a -> opaque(a.questionId); count(a.optionIds, 0, 32); unique(a.optionIds); a.optionIds.forEach(::opaque) }
        when (state) {
            QuestionnaireState.pending -> requireWire(resolvedAt == null && resolution == null && answers.isEmpty() && nativeDelivery == NativeDelivery.not_sent, "pending questionnaire terminal data")
            QuestionnaireState.answered -> {
                requireWire(resolvedAt != null && resolution == QuestionnaireResolution.user_answer, "questionnaire answer evidence")
                validateAnswers(questions, answers)
            }
            QuestionnaireState.skipped -> requireWire(resolvedAt != null && resolution == QuestionnaireResolution.user_skip && answers.isEmpty(), "questionnaire skip evidence")
            QuestionnaireState.expired -> requireWire(resolvedAt != null && resolution == QuestionnaireResolution.timeout && answers.isEmpty(), "questionnaire expiry evidence")
            QuestionnaireState.cancelled -> requireWire(resolvedAt != null && resolution in setOf(QuestionnaireResolution.user_cancel, QuestionnaireResolution.native_cancel, QuestionnaireResolution.turn_cancel, QuestionnaireResolution.stream_lost, QuestionnaireResolution.unavailable_client) && answers.isEmpty(), "questionnaire cancel evidence")
        }
    }

    /** Shared form/Dispatcher/server-card invariant: only the current advertised option IDs. */
    fun validateAnswers(questions: List<SurfaceQuestion>, answers: List<QuestionAnswer>) {
        count(answers, 0, 16); unique(answers.map { it.questionId })
        val byId = questions.associateBy { it.questionId }
        answers.forEach { answer ->
            val q = byId[answer.questionId] ?: fail("unknown answer question")
            count(answer.optionIds, 0, 32); unique(answer.optionIds)
            requireWire(answer.optionIds.all { id -> q.options.any { it.optionId == id } }, "unadvertised answer choice")
            requireWire(q.allowMultiple || answer.optionIds.size <= 1, "single-select answer count")
            requireWire(!q.required || answer.optionIds.isNotEmpty(), "required answer empty")
        }
        requireWire(questions.all { !it.required || answers.any { a -> a.questionId == it.questionId && a.optionIds.isNotEmpty() } }, "required answer missing")
    }

    internal fun blob(b: SurfaceBlob) {
        requireWire(b.sha256.matches(Regex("[0-9a-f]{64}")) && b.path == "/v1/blobs/${b.sha256}", "Blob path/hash")
        requireWire(b.size in 0..67_108_864, "Blob size")
        limit(b.mediaType, 127, 1)
        requireWire(b.mediaType.matches(Regex("[a-z0-9!#$&^_.+\\-]+/[a-z0-9!#$&^_.+\\-]+")), "Blob MIME")
        timestamp(b.expiresAt)
    }
    internal fun timestamp(s: String): Instant {
        requireWire(s.matches(Regex("[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\\.[0-9]{3}Z")), "timestamp shape")
        return Instant.parse(s)
    }
    internal fun path(s: String) {
        limit(s, 1024, 1)
        requireWire(!s.startsWith('/') && !s.matches(Regex("^[A-Za-z]:.*")) && s.none { it == '\\' || it < ' ' } && s.split('/').none { it == ".." }, "unsafe relative path")
    }
    internal fun opaque(s: String) { requireWire(s.matches(Regex("[A-Za-z0-9._~\\-]{1,255}")), "opaque identity") }
    internal fun limit(s: String, max: Int, min: Int = 0) { requireWire(s.codePointCount(0, s.length) in min..max, "string length budget") }
    internal fun count(values: Collection<*>, min: Int, max: Int) { requireWire(values.size in min..max, "collection budget") }
    internal fun unique(values: List<*>) { requireWire(values.size == values.toSet().size, "duplicate identity") }
    internal fun exact(value: JsonObject, fields: Set<String>) { requireWire(value.keys == fields, "unexpected/missing fields") }
    internal fun string(value: JsonObject, key: String): String {
        val p = value[key] as? JsonPrimitive ?: fail("string required")
        requireWire(p.isString, "string required")
        return p.content
    }
    internal fun requireWire(ok: Boolean, diagnostic: String) { if (!ok) fail(diagnostic) }
    internal fun fail(diagnostic: String): Nothing = throw SurfaceProtocolException(diagnostic)
    internal inline fun <T> guarded(block: () -> T): T = try { block() } catch (e: SurfaceProtocolException) { throw e } catch (_: Exception) { fail("invalid surface structure or value") }
}

/** Bounded lexical guard before the installed JSON parser: duplicate keys must not disappear.
 * @inv At most 64 nesting levels / 65536 values, complete input, Unicode scalar strings only.
 */
internal object StrictSurfaceJson {
    fun parse(source: String, maxBytes: Int): JsonElement {
        SurfaceCodec.requireWire(source.length <= maxBytes && source.toByteArray(Charsets.UTF_8).size <= maxBytes, "JSON byte budget")
        val scanner = Scanner(source)
        scanner.value(0); scanner.space()
        SurfaceCodec.requireWire(scanner.at == source.length, "trailing JSON")
        return SurfaceCodec.json.parseToJsonElement(source)
    }
    private class Scanner(val s: String) {
        var at = 0
        var values = 0
        fun space() { while (at < s.length && s[at] in " \t\r\n") at++ }
        private fun take(c: Char) { space(); SurfaceCodec.requireWire(at < s.length && s[at++] == c, "JSON delimiter") }
        private fun peek(): Char { space(); return s.getOrNull(at) ?: SurfaceCodec.fail("incomplete JSON") }
        private fun string(): String {
            space(); val start = at; take('"')
            while (at < s.length) {
                val c = s[at++]
                if (c == '\\') { SurfaceCodec.requireWire(at < s.length, "incomplete string escape"); at++; continue }
                if (c != '"') continue
                val decoded = SurfaceCodec.json.decodeFromString<String>(s.substring(start, at))
                var i = 0
                while (i < decoded.length) {
                    val ch = decoded[i++]
                    if (ch.isHighSurrogate()) { SurfaceCodec.requireWire(i < decoded.length && decoded[i++].isLowSurrogate(), "invalid Unicode scalar") }
                    else SurfaceCodec.requireWire(!ch.isLowSurrogate(), "invalid Unicode scalar")
                }
                return decoded
            }
            SurfaceCodec.fail("unterminated string")
        }
        fun value(depth: Int) {
            SurfaceCodec.requireWire(depth <= 64 && ++values <= 65_536, "JSON container budget")
            when (peek()) {
                '{' -> {
                    at++; val keys = HashSet<String>()
                    if (peek() == '}') { at++; return }
                    while (true) {
                        SurfaceCodec.requireWire(keys.add(string()), "duplicate JSON key")
                        take(':'); value(depth + 1)
                        if (peek() == '}') { at++; return }; take(',')
                    }
                }
                '[' -> {
                    at++; if (peek() == ']') { at++; return }
                    while (true) { value(depth + 1); if (peek() == ']') { at++; return }; take(',') }
                }
                '"' -> string()
                else -> {
                    val start = at
                    while (at < s.length && s[at] !in ",]} \t\r\n") at++
                    SurfaceCodec.requireWire(at > start, "JSON value required")
                }
            }
        }
    }
}
