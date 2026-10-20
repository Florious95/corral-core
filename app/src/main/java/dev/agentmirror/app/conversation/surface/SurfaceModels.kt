package dev.agentmirror.app.conversation.surface

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import java.time.Instant

/** Fixed-width unsigned coordinates: never narrowed to signed Long or floating-point.
 * @contract construction rejects noncanonical wire values; next never wraps at uint64 max.
 */
@JvmInline
@Serializable
value class Hex64(val value: String) : Comparable<Hex64> {
    init { require(value.matches(Regex("[0-9a-f]{16}"))) { "invalid Hex64" } }
    override fun compareTo(other: Hex64) = value.compareTo(other.value)
    fun next(): Hex64 {
        val digits = value.toCharArray()
        for (i in digits.indices.reversed()) {
            if (digits[i] == 'f') { digits[i] = '0'; continue }
            digits[i] = "0123456789abcdef"["0123456789abcdef".indexOf(digits[i]) + 1]
            return Hex64(String(digits))
        }
        throw SurfaceProtocolException("sequence exhausted")
    }
    companion object { val ZERO = Hex64("0000000000000000") }
}

/** Public Corral identity, not an ACP native session ID. */
@JvmInline
@Serializable
value class SurfaceId(val value: String) {
    init { require(value.matches(Regex("[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}"))) { "invalid surface UUID" } }
}

data class SessionKey(val hostId: String, val sessionId: SurfaceId) {
    init { require(hostId.matches(Regex("[A-Z2-7]{25}[AEIMQUY4]"))) { "invalid host identity" } }
}
data class StreamKey(val session: SessionKey, val streamId: SurfaceId)
data class ItemKey(val stream: StreamKey, val locator: Hex64)
data class CardKey(val stream: StreamKey, val cardId: SurfaceId)

@Serializable
data class SurfaceBlob(
    val path: String,
    val size: Long,
    val sha256: String,
    @SerialName("media_type") val mediaType: String,
    @SerialName("expires_at") val expiresAt: String,
)

data class CardHeader(
    val cardId: SurfaceId,
    val sessionId: SurfaceId,
    val locator: Hex64,
    val revision: Hex64,
    val summary: String,
    val rawResource: SurfaceBlob?,
)

/** The seven typed 1.1 cards. Only SurfaceCodec admits wire objects into this model.
 * @inv Local expansion/drafts/operation state are separate from immutable server facts.
 */
sealed interface SurfaceCard { val header: CardHeader }
data class ToolExecutionCard(override val header: CardHeader, val body: ToolBody) : SurfaceCard
data class FileDiffCard(override val header: CardHeader, val body: DiffBody) : SurfaceCard
data class ArtifactCard(override val header: CardHeader, val body: ArtifactBody) : SurfaceCard
data class ApprovalDialog(override val header: CardHeader, val body: ApprovalBody) : SurfaceCard
data class FallbackRawCard(override val header: CardHeader, val body: FallbackBody) : SurfaceCard
data class ThinkingCard(override val header: CardHeader, val body: ThinkingBody) : SurfaceCard
data class QuestionnaireCard(override val header: CardHeader, val body: QuestionnaireBody) : SurfaceCard

@Serializable enum class ToolStatus { queued, running, succeeded, failed, cancelled, unknown }
@Serializable
data class ToolBody(
    @SerialName("tool_name") val toolName: String,
    @SerialName("execution_id") val executionId: String,
    val status: ToolStatus,
    @SerialName("input_preview") val inputPreview: String,
    @SerialName("output_preview") val outputPreview: String,
    val resources: List<SurfaceBlob>,
    @SerialName("exit_code") val exitCode: Int?,
    @SerialName("started_at") val startedAt: String?,
    @SerialName("finished_at") val finishedAt: String?,
)

@Serializable enum class DiffStatus { added, modified, deleted, renamed }
@Serializable enum class DiffKind { context, add, remove }
@Serializable data class DiffLine(val kind: DiffKind, val text: String)
@Serializable
data class DiffHunk(
    @SerialName("old_start") val oldStart: Int,
    @SerialName("old_lines") val oldLines: Int,
    @SerialName("new_start") val newStart: Int,
    @SerialName("new_lines") val newLines: Int,
    val lines: List<DiffLine>,
)
@Serializable
data class DiffFile(
    val path: String,
    @SerialName("old_path") val oldPath: String?,
    val status: DiffStatus,
    val language: String?,
    val hunks: List<DiffHunk>,
)
@Serializable
data class DiffBody(
    val files: List<DiffFile>,
    val truncated: Boolean,
    @SerialName("diff_resource") val diffResource: SurfaceBlob?,
)

data class NumberedDiffLine(val oldLine: Long?, val newLine: Long?, val line: DiffLine)
/** Coordinates come only from a validated hunk; no guessed full-file offsets. */
fun DiffHunk.numberedLines(): List<NumberedDiffLine> {
    var old = oldStart.toLong()
    var new = newStart.toLong()
    return lines.map { line ->
        NumberedDiffLine(
            if (line.kind != DiffKind.add) old++ else null,
            if (line.kind != DiffKind.remove) new++ else null,
            line,
        )
    }
}

@Serializable enum class PreviewKind { text, image, none }
@Serializable
data class ArtifactBody(
    val filename: String,
    val resource: SurfaceBlob,
    @SerialName("preview_kind") val previewKind: PreviewKind,
    val description: String,
)
@Serializable enum class ApprovalState { pending, allow_once, denied, expired, cancelled }
@Serializable enum class ApprovalChoice { allow_once, deny }
@Serializable
data class ApprovalBody(
    @SerialName("approval_id") val approvalId: SurfaceId,
    @SerialName("scope_text") val scopeText: String,
    val choices: List<ApprovalChoice>,
    @SerialName("expires_at") val expiresAt: String,
    val state: ApprovalState,
)
@Serializable enum class FallbackReason { unsupported, invalid, oversized, capability_unavailable }
@Serializable
data class FallbackBody(
    @SerialName("provider_type") val providerType: String,
    val reason: FallbackReason,
    @SerialName("text_preview") val textPreview: String,
)

@Serializable enum class ThinkingState { streaming, completed, cancelled, interrupted, failed }
@Serializable enum class ThinkingEnd { text_boundary, tool_boundary, turn_finished, user_cancel, transport_lost, instance_replaced, timeout, native_error }
@Serializable
data class ThinkingBody(
    @SerialName("segment_id") val segmentId: SurfaceId,
    @SerialName("instance_id") val instanceId: SurfaceId,
    @SerialName("turn_id") val turnId: SurfaceId,
    val source: String,
    val state: ThinkingState,
    @SerialName("text_preview") val textPreview: String,
    @SerialName("preview_complete") val previewComplete: Boolean,
    @SerialName("content_resource") val contentResource: SurfaceBlob?,
    @SerialName("started_at") val startedAt: String,
    @SerialName("ended_at") val endedAt: String?,
    @SerialName("end_reason") val endReason: ThinkingEnd?,
) {
    /** null means no calibrated clock/no trustworthy duration, not zero seconds.
     * Streaming callers supply host time derived from a calibrated monotonic clock.
     */
    fun elapsedMillis(calibratedHostTime: Instant? = null): Long? {
        val end = endedAt?.let(Instant::parse) ?: if (state == ThinkingState.streaming) calibratedHostTime else null
        return end?.toEpochMilli()?.minus(Instant.parse(startedAt).toEpochMilli())?.takeIf { it >= 0 }
    }
}

@Serializable enum class QuestionnaireState { pending, answered, skipped, cancelled, expired }
@Serializable enum class NativeDelivery { not_sent, pending, confirmed, unknown }
@Serializable enum class QuestionnaireResolution { user_answer, user_skip, user_cancel, timeout, native_cancel, turn_cancel, stream_lost, unavailable_client }
@Serializable data class QuestionOption(@SerialName("option_id") val optionId: String, val label: String)
@Serializable
data class SurfaceQuestion(
    @SerialName("question_id") val questionId: String,
    val prompt: String,
    val options: List<QuestionOption>,
    @SerialName("allow_multiple") val allowMultiple: Boolean,
    val required: Boolean,
)
@Serializable
data class QuestionAnswer(
    @SerialName("question_id") val questionId: String,
    @SerialName("option_ids") val optionIds: List<String>,
)
@Serializable
data class QuestionnaireBody(
    @SerialName("questionnaire_id") val questionnaireId: SurfaceId,
    @SerialName("instance_id") val instanceId: SurfaceId,
    @SerialName("turn_id") val turnId: SurfaceId,
    val intro: String,
    val questions: List<SurfaceQuestion>,
    val state: QuestionnaireState,
    @SerialName("native_delivery") val nativeDelivery: NativeDelivery,
    @SerialName("expires_at") val expiresAt: String,
    @SerialName("resolved_at") val resolvedAt: String?,
    val answers: List<QuestionAnswer>,
    val resolution: QuestionnaireResolution?,
)

class SurfaceProtocolException(message: String) : IllegalArgumentException(message)

/** No authority is inferred from a rendered card. The Dispatcher supplies this presentation gate. */
data class CardPresentation(
    val expanded: Boolean = false,
    val activeVisible: Boolean = false,
    val editable: Boolean = false,
    val unavailableReason: String = "只读；尚未取得当前写入权限",
    val pendingOperation: Boolean = false,
    val answers: Map<String, Set<String>> = emptyMap(),
    val validationMessage: String? = null,
    val openDiffFile: Int? = null,
    val openDiffHunk: Int? = null,
    val preferUnifiedDiff: Boolean = false,
    val calibratedHostTime: Instant? = null,
)

/** User intents only. Components never perform I/O or allocate an operation ID. */
sealed interface CardIntent {
    data object Toggle : CardIntent
    data class Select(val questionId: String, val optionId: String) : CardIntent
    data object Submit : CardIntent
    data object Skip : CardIntent
    data object Cancel : CardIntent
    data object AllowOnce : CardIntent
    data object Deny : CardIntent
    data object CopyPreview : CardIntent
    data class ReadResource(val blob: SurfaceBlob) : CardIntent
    data class OpenDiff(val file: Int, val hunk: Int?) : CardIntent
    data object ToggleDiffLayout : CardIntent
}
