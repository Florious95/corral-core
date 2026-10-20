package dev.agentmirror.app.conversation.surface

import android.animation.ValueAnimator
import androidx.compose.animation.*
import androidx.compose.animation.core.spring
import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.key
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import dev.agentmirror.app.conversation.CaptionStyle
import dev.agentmirror.app.conversation.CodeBlock
import dev.agentmirror.app.conversation.ConversationPalette
import dev.agentmirror.app.conversation.LabelStyle
import dev.agentmirror.app.conversation.MonoSmall

/** Stateless, versioned card component library; no socket/HTTP/timers/operation allocation.
 * @contract Parent retains CardPresentation by CardKey, not revision; Dispatcher owns all mutations.
 * @inv Readonly is the default; only visible actual running work animates; no fabricated metrics.
 */
@Composable
fun RichCard(card: SurfaceCard, palette: ConversationPalette, presentation: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    when (card) {
        is ThinkingCard -> ThinkingCard(card, palette, presentation, onIntent, modifier)
        is ToolExecutionCard -> ToolExecutionCard(card, palette, presentation, onIntent, modifier)
        is FileDiffCard -> FileDiffCard(card, palette, presentation, onIntent, modifier)
        is QuestionnaireCard -> QuestionnaireCard(card, palette, presentation, onIntent, modifier)
        is ApprovalDialog -> ApprovalDialog(card, palette, presentation, onIntent, modifier)
        is FallbackRawCard -> FallbackRawCard(card, palette, presentation, onIntent, modifier)
        is ArtifactCard -> ArtifactCard(card, palette, presentation, onIntent, modifier)
    }
}

@Composable
private fun CardFrame(card: SurfaceCard, title: String, status: String, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier, preview: (@Composable () -> Unit)? = null, body: @Composable () -> Unit) {
    Column(modifier.fillMaxWidth().background(p.surface).padding(12.dp).testTag("surface-card-${card.header.cardId.value}")) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Text(title, style = LabelStyle, color = p.ink)
                Text(status, style = CaptionStyle, color = p.inkSoft, modifier = Modifier.testTag("surface-status-${card.header.cardId.value}").semantics { stateDescription = status })
            }
            TextButton(onClick = { onIntent(CardIntent.Toggle) }, modifier = Modifier.heightIn(min = 48.dp).testTag("surface-toggle-${card.header.cardId.value}")) {
                Text(if (view.expanded) "收起" else "展开", color = p.accentInk)
            }
        }
        if (card.header.summary.isNotBlank() && card.header.summary != title) Text(card.header.summary, style = CaptionStyle, color = p.inkSoft)
        if (!view.expanded) preview?.invoke()
        val animate = ValueAnimator.areAnimatorsEnabled()
        AnimatedVisibility(
            view.expanded,
            enter = if (animate) expandVertically(spring(dampingRatio = .86f, stiffness = 420f)) + fadeIn() else EnterTransition.None,
            exit = if (animate) shrinkVertically(spring(dampingRatio = .86f, stiffness = 420f)) + fadeOut() else ExitTransition.None,
        ) { Column(Modifier.fillMaxWidth().padding(top = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) { body() } }
        view.validationMessage?.let { Text(it, color = p.danger, style = CaptionStyle) }
    }
}

private fun String.lastPreview(): String = if (codePointCount(0, length) <= 240) this else "…" + substring(offsetByCodePoints(length, -240))
private fun toolStatus(s: ToolStatus) = when (s) {
    ToolStatus.queued -> "等待执行"; ToolStatus.running -> "执行中"; ToolStatus.succeeded -> "成功"
    ToolStatus.failed -> "失败"; ToolStatus.cancelled -> "已取消"; ToolStatus.unknown -> "结果未知"
}

@Composable
fun ThinkingCard(card: ThinkingCard, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    val status = when (card.body.state) {
        ThinkingState.streaming -> "思考中"; ThinkingState.completed -> "思考完成"; ThinkingState.cancelled -> "已取消"
        ThinkingState.interrupted -> "已中断"; ThinkingState.failed -> "思考失败"
    }
    val elapsed = card.body.elapsedMillis(view.calibratedHostTime)
    val timing = elapsed?.let { " · 主机记录 ${it / 1000}s${if (card.body.state == ThinkingState.streaming) "（实时）" else ""}" } ?: ""
    CardFrame(card, "公开思考", status + timing, p, view, onIntent, modifier, preview = {
        Text(card.body.textPreview.lastPreview(), color = p.inkSoft, style = CaptionStyle, maxLines = 2)
    }) {
        SelectionContainer { Text(card.body.textPreview, color = p.ink) }
        if (!card.body.previewComplete) {
            Text("当前仅为预览", color = p.inkSoft, style = CaptionStyle)
            card.body.contentResource?.let { ResourceButton("读取完整公开正文", it, onIntent) }
        }
    }
}

@Composable
fun ToolExecutionCard(card: ToolExecutionCard, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    CardFrame(card, card.body.toolName, toolStatus(card.body.status), p, view, onIntent, modifier) {
        if (view.activeVisible && ValueAnimator.areAnimatorsEnabled() && card.body.status in setOf(ToolStatus.running, ToolStatus.queued)) LinearProgressIndicator(Modifier.fillMaxWidth())
        if (card.body.inputPreview.isNotEmpty()) CodeBlock("输入预览", card.body.inputPreview, p, maxLines = 40)
        if (card.body.outputPreview.isNotEmpty()) CodeBlock("返回值预览", card.body.outputPreview, p, maxLines = 40)
        card.body.exitCode?.let { Text("退出码：$it", color = p.inkSoft, style = CaptionStyle) }
        card.body.resources.forEachIndexed { i, blob -> ResourceButton("读取原始资源 ${i + 1}", blob, onIntent) }
    }
}

@Composable
private fun ResourceButton(label: String, blob: SurfaceBlob, onIntent: (CardIntent) -> Unit) {
    TextButton(onClick = { onIntent(CardIntent.ReadResource(blob)) }, modifier = Modifier.heightIn(min = 48.dp)) { Text(label) }
}

@Composable
fun FileDiffCard(card: FileDiffCard, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    CardFrame(card, "文件差异 · ${card.body.files.size} 个文件", if (card.body.truncated) "预览已截断" else "结构化补丁", p, view, onIntent, modifier) {
        card.body.files.forEachIndexed { fileIndex, file ->
            key(file.path) {
                TextButton(onClick = { onIntent(CardIntent.OpenDiff(fileIndex, null)) }, modifier = Modifier.heightIn(min = 48.dp)) {
                    Text("${file.status} · ${file.oldPath?.let { "$it → " } ?: ""}${file.path}")
                }
                if (view.openDiffFile == fileIndex) file.hunks.forEachIndexed { hunkIndex, hunk ->
                    TextButton(onClick = { onIntent(CardIntent.OpenDiff(fileIndex, hunkIndex)) }, modifier = Modifier.heightIn(min = 48.dp)) {
                        Text("@@ -${hunk.oldStart},${hunk.oldLines} +${hunk.newStart},${hunk.newLines} @@")
                    }
                    if (view.openDiffHunk == hunkIndex) DiffHunkView(hunk, p, view.preferUnifiedDiff, onIntent)
                }
            }
        }
        if (card.body.truncated) Text("以上不是完整补丁；完整来源需另行读取。", style = CaptionStyle, color = p.warning)
        card.body.diffResource?.let { ResourceButton("读取完整补丁", it, onIntent) }
    }
}

@Composable
private fun DiffHunkView(hunk: DiffHunk, p: ConversationPalette, preferUnified: Boolean, onIntent: (CardIntent) -> Unit) {
    BoxWithConstraints(Modifier.fillMaxWidth()) {
        val wide = maxWidth.value / LocalDensity.current.fontScale >= 840 && maxWidth.value / 2 >= 360
        Column {
            if (wide) TextButton(onClick = { onIntent(CardIntent.ToggleDiffLayout) }) { Text(if (preferUnified) "切换双栏" else "切换统一差异") }
            // At most one selected hunk, <=200 lines. No unbounded nested vertical list.
            val rows = hunk.numberedLines()
            SelectionContainer {
                Column(Modifier.fillMaxWidth()) {
                    if (wide && !preferUnified) {
                        pairedLines(rows).forEach { (old, new) ->
                            Row(Modifier.fillMaxWidth()) {
                                DiffCell(old, true, p, Modifier.weight(1f))
                                DiffCell(new, false, p, Modifier.weight(1f))
                            }
                        }
                    } else rows.forEach { line ->
                        Row(Modifier.fillMaxWidth().background(diffColor(line, p))) {
                            Text(line.oldLine?.toString() ?: "", Modifier.width(46.dp), style = MonoSmall, color = p.codeSoft)
                            Text(line.newLine?.toString() ?: "", Modifier.width(46.dp), style = MonoSmall, color = p.codeSoft)
                            Text(diffPrefix(line) + line.line.text, Modifier.weight(1f).horizontalScroll(rememberScrollState()), style = MonoSmall, softWrap = false, color = p.codeInk)
                        }
                    }
                }
            }
        }
    }
}

/** Align only contiguous add/remove blocks in a single hunk, never cross-file invented pairs. */
internal fun pairedLines(lines: List<NumberedDiffLine>): List<Pair<NumberedDiffLine?, NumberedDiffLine?>> = buildList {
    var at = 0
    while (at < lines.size) {
        if (lines[at].line.kind == DiffKind.context) { add(lines[at] to lines[at]); at++; continue }
        val removed = mutableListOf<NumberedDiffLine>(); val added = mutableListOf<NumberedDiffLine>()
        while (at < lines.size && lines[at].line.kind != DiffKind.context) {
            val line = lines[at++]; if (line.line.kind == DiffKind.remove) removed += line else added += line
        }
        repeat(maxOf(removed.size, added.size)) { add(removed.getOrNull(it) to added.getOrNull(it)) }
    }
}
private fun diffColor(line: NumberedDiffLine?, p: ConversationPalette) = when (line?.line?.kind) { DiffKind.add -> p.success.copy(alpha = .1f); DiffKind.remove -> p.danger.copy(alpha = .1f); else -> p.code }
private fun diffPrefix(line: NumberedDiffLine) = when (line.line.kind) { DiffKind.add -> "+ "; DiffKind.remove -> "- "; DiffKind.context -> "  " }
@Composable
private fun DiffCell(line: NumberedDiffLine?, old: Boolean, p: ConversationPalette, modifier: Modifier) {
    Row(modifier.background(diffColor(line, p))) {
        Text((if (old) line?.oldLine else line?.newLine)?.toString() ?: "", Modifier.width(46.dp), style = MonoSmall, color = p.codeSoft)
        Text(line?.let { diffPrefix(it) + it.line.text } ?: " ", Modifier.weight(1f).horizontalScroll(rememberScrollState()), softWrap = false, style = MonoSmall, color = p.codeInk)
    }
}

private fun CardPresentation.canEdit(expiresAt: String): Boolean = editable && !pendingOperation && calibratedHostTime?.isBefore(SurfaceCodec.timestamp(expiresAt)) == true

@Composable
fun QuestionnaireCard(card: QuestionnaireCard, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    val body = card.body
    val editable = body.state == QuestionnaireState.pending && view.canEdit(body.expiresAt)
    val answers = body.questions.map { q -> QuestionAnswer(q.questionId, (view.answers[q.questionId] ?: emptySet()).sorted()) }
    val valid = runCatching { SurfaceCodec.validateAnswers(body.questions, answers) }.isSuccess
    CardFrame(card, "选择问卷", "${body.state} · 原生送达：${body.nativeDelivery}", p, view, onIntent, modifier) {
        Text(body.intro, color = p.ink)
        body.questions.forEach { question ->
            key(question.questionId) {
                Column(Modifier.fillMaxWidth().selectableGroup().testTag("surface-question-${question.questionId}")) {
                    Text(question.prompt + if (question.required) "（必答）" else "（可选）", color = p.ink, fontWeight = FontWeight.SemiBold)
                    val selected = if (body.state == QuestionnaireState.pending) view.answers[question.questionId] ?: emptySet() else body.answers.firstOrNull { it.questionId == question.questionId }?.optionIds?.toSet() ?: emptySet()
                    question.options.forEach { option ->
                        key(option.optionId) {
                            val checked = option.optionId in selected
                            val interaction = if (question.allowMultiple) Modifier.toggleable(checked, enabled = editable, role = Role.Checkbox) { onIntent(CardIntent.Select(question.questionId, option.optionId)) }
                            else Modifier.selectable(checked, enabled = editable, role = Role.RadioButton) { onIntent(CardIntent.Select(question.questionId, option.optionId)) }
                            Row(Modifier.fillMaxWidth().heightIn(min = 48.dp).then(interaction).testTag("surface-option-${question.questionId}-${option.optionId}"), verticalAlignment = Alignment.CenterVertically) {
                                if (question.allowMultiple) Checkbox(checked, onCheckedChange = null, enabled = editable)
                                else RadioButton(checked, onClick = null, enabled = editable)
                                Text(option.label, color = p.ink, modifier = Modifier.weight(1f).padding(8.dp))
                            }
                        }
                    }
                }
            }
        }
        if (body.state == QuestionnaireState.pending) {
            if (!editable) Text(if (view.pendingOperation) "正在核对，结果未确认" else view.unavailableReason, color = p.warning, style = CaptionStyle)
            if (editable && !valid) Text("请完成必答题，并仅选择列出的选项。", color = p.warning, style = CaptionStyle)
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                TextButton(onClick = { onIntent(CardIntent.Submit) }, enabled = editable && valid, modifier = Modifier.weight(1f).heightIn(min = 48.dp).testTag("surface-submit-${card.header.cardId.value}")) { Text("提交") }
                TextButton(onClick = { onIntent(CardIntent.Skip) }, enabled = editable, modifier = Modifier.weight(1f).heightIn(min = 48.dp)) { Text("跳过") }
                TextButton(onClick = { onIntent(CardIntent.Cancel) }, enabled = editable, modifier = Modifier.weight(1f).heightIn(min = 48.dp).testTag("surface-cancel-${card.header.cardId.value}")) { Text("取消问卷") }
            }
        }
        Text("此问卷仅支持列出的选项。需要补充文字？取消问卷后作为普通消息发送。", color = p.inkSoft, style = CaptionStyle)
    }
}

@Composable
fun ApprovalDialog(card: ApprovalDialog, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    val editable = card.body.state == ApprovalState.pending && view.canEdit(card.body.expiresAt)
    CardFrame(card, "操作审批", card.body.state.name, p, view, onIntent, modifier) {
        SelectionContainer { Text(card.body.scopeText, color = p.ink) }
        Text("仅本次批准。决定被记录不等于原生执行已完成。", color = p.warning, style = CaptionStyle)
        if (!editable) Text(if (view.pendingOperation) "正在核对，结果未确认" else view.unavailableReason, color = p.inkSoft, style = CaptionStyle)
        Row(Modifier.fillMaxWidth()) {
            // Deny comes first in keyboard traversal; no Enter/default-approve or implicit Escape action.
            TextButton(onClick = { onIntent(CardIntent.Deny) }, enabled = editable, modifier = Modifier.weight(1f).heightIn(min = 48.dp).testTag("surface-deny-${card.header.cardId.value}")) { Text("拒绝") }
            TextButton(onClick = { onIntent(CardIntent.AllowOnce) }, enabled = editable, modifier = Modifier.weight(1f).heightIn(min = 48.dp).testTag("surface-allow-${card.header.cardId.value}")) { Text("仅允许一次") }
        }
    }
}

@Composable
fun FallbackRawCard(card: FallbackRawCard, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    CardFrame(card, card.body.providerType, card.body.reason.name, p, view, onIntent, modifier) {
        SelectionContainer { Text(card.body.textPreview, color = p.ink, fontFamily = FontFamily.Monospace) }
        TextButton(onClick = { onIntent(CardIntent.CopyPreview) }, modifier = Modifier.heightIn(min = 48.dp).testTag("surface-copy-raw-${card.header.cardId.value}")) { Text("复制当前预览") }
        card.header.rawResource?.let { ResourceButton("读取完整原始数据（非预览）", it, onIntent) }
            ?: Text("完整原始资源不可得；仅保留当前可披露预览。", color = p.inkSoft, style = CaptionStyle)
    }
}

@Composable
fun ArtifactCard(card: ArtifactCard, p: ConversationPalette, view: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier) {
    CardFrame(card, card.body.filename, "${card.body.resource.mediaType} · ${card.body.resource.size} bytes", p, view, onIntent, modifier) {
        Text(card.body.description, color = p.ink)
        Text("授权资源按需读取并校验；不自动打开或执行。", color = p.inkSoft, style = CaptionStyle)
        ResourceButton("读取/下载资源", card.body.resource, onIntent)
    }
}
