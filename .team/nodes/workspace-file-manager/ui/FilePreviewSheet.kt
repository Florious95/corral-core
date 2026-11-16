/*
 * Copyright 2026 AgentMirror Project Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
package dev.agentmirror.app.files

import android.annotation.SuppressLint
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.platform.UriHandler
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import dev.agentmirror.app.conversation.ConversationLook
import dev.agentmirror.app.conversation.ConversationPalette
import dev.agentmirror.app.conversation.LocalConversationLook
import dev.agentmirror.app.conversation.MarkdownBlock
import dev.agentmirror.app.ui.theme.LocalAppPalette
import dev.agentmirror.app.ui.theme.LocalThemeSuite
import dev.agentmirror.app.ui.theme.Spacing
import dev.agentmirror.app.ui.theme.TermPalette
import dev.agentmirror.app.ui.theme.isDark
import java.io.ByteArrayInputStream

// //! purpose: wfm.v1.1 §3.4 full-screen preview layer — native text, native Markdown, inert sandboxed HTML
// //! maturity: scaffold
// @inv nothing previewed can execute or reach the network: no JS, no bridge, no file/content access, every WebView
//      request intercepted (only workspace-local css/images via the authenticated FsApi, same server policy)
// @inv links leave the app only on an explicit user tap, only http(s), never carrying credentials

private const val PREVIEW_ORIGIN = "workspace.invalid" // RFC 2606 reserved: can never resolve to a real host
private const val ASSET_LIMIT = 4 * 1024 * 1024
private val ASSET_MIME = mapOf(
    "css" to "text/css", "png" to "image/png", "jpg" to "image/jpeg", "jpeg" to "image/jpeg",
    "gif" to "image/gif", "webp" to "image/webp", "bmp" to "image/bmp", "ico" to "image/x-icon",
    "svg" to "image/svg+xml", // rendered as an image document with JS off: inert
)

@Composable
fun FilePreviewSheet(
    state: PreviewUi,
    loc: FilesLoc,
    onBack: () -> Unit,
    onDownload: (FsEntry, String) -> Unit,
    onCopyHostPath: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val p = LocalAppPalette.current
    var asSource by rememberSaveable(state.path) { mutableStateOf(false) }
    var wrap by rememberSaveable(state.path) { mutableStateOf(true) }
    val ready = state as? PreviewUi.Ready
    Column(modifier.fillMaxSize().background(p.screenBackground).testTag("files-preview")) {
        // Header: back · name · size · actions
        Row(
            Modifier.fillMaxWidth().padding(horizontal = Spacing.sm, vertical = Spacing.xs),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            TextButton(onClick = onBack) { Text("‹", fontSize = 22.sp, color = p.accent) }
            Column(Modifier.weight(1f)) {
                Text(state.entry.name, color = p.titleText, fontSize = 16.sp, maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
                Text(humanSize(state.entry.size) + " · " + relativeTime(state.entry.mtimeMs), color = p.metaText, fontSize = 12.sp)
            }
            if (ready != null && ready.kind != PreviewKind.Text) {
                TextButton(onClick = { asSource = !asSource }) { Text(if (asSource) "渲染" else "源码", color = p.accent) }
            }
            if (ready != null && (ready.kind == PreviewKind.Text || asSource)) {
                TextButton(onClick = { wrap = !wrap }) { Text(if (wrap) "不换行" else "换行", color = p.accent) }
            }
            TextButton(onClick = { onCopyHostPath(state.path) }) { Text("复制路径", color = p.accent) }
            TextButton(onClick = { onDownload(state.entry, state.path) }, modifier = Modifier.testTag("files-preview-download")) {
                Text("下载", color = p.accent)
            }
        }
        if (ready?.truncated == true) {
            Text(
                "仅预览前 1 MiB（共 ${humanSize(ready.total)}）· 下载完整文件",
                color = p.metaText, fontSize = 12.sp,
                modifier = Modifier.fillMaxWidth().background(p.accentContainer).padding(horizontal = Spacing.pageH, vertical = Spacing.xs),
            )
        }
        Box(Modifier.weight(1f).fillMaxWidth()) {
            when (state) {
                is PreviewUi.Loading -> LinearProgressIndicator(Modifier.fillMaxWidth())
                is PreviewUi.Empty -> Centered("空文件")
                is PreviewUi.Binary -> BinaryCard(state.entry) { onDownload(state.entry, state.path) }
                is PreviewUi.Failed -> Centered(fsErrorText(state.code))
                is PreviewUi.Ready -> when {
                    state.kind == PreviewKind.Text || asSource -> TextLines(state.lines, wrap)
                    state.kind == PreviewKind.Markdown -> MarkdownLazy(state)
                    else -> SandboxedHtml(state, loc)
                }
            }
        }
    }
}

@Composable
private fun Centered(text: String) {
    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        Text(text, color = LocalAppPalette.current.metaText, fontSize = 14.sp)
    }
}

@Composable
private fun BinaryCard(entry: FsEntry, onDownload: () -> Unit) {
    val p = LocalAppPalette.current
    Column(
        Modifier.fillMaxSize().padding(Spacing.xl),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(Spacing.sm, Alignment.CenterVertically),
    ) {
        Text("◆", fontSize = 40.sp, color = p.metaText)
        Text("该文件不是文本，无法预览", color = p.rowTitleText, fontSize = 15.sp)
        Text(humanSize(entry.size), color = p.metaText, fontSize = 13.sp)
        TextButton(onClick = onDownload) { Text("下载到手机", color = p.accent) }
    }
}

/**
 * One line per LazyColumn item: a single Text with 10k+ lines janks Compose text layout.
 * No-wrap: monospace makes the widest line computable (chars × advance), so the scroll width is stable
 * instead of jumping with whichever lines happen to be visible.
 */
@Composable
private fun TextLines(lines: List<String>, wrap: Boolean) {
    val p = LocalAppPalette.current
    val style = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 12.sp, lineHeight = 17.sp, color = p.bodyText)
    val gutterStyle = style.copy(color = p.metaText)
    val measurer = rememberTextMeasurer()
    val density = LocalDensity.current
    val advance = remember(style) { measurer.measure("0", style).size.width }
    val digits = lines.size.toString().length
    val gutter = with(density) { (advance * (digits + 1)).toDp() }
    val maxChars = remember(lines) { minOf(lines.maxOfOrNull { it.length } ?: 0, 4000) }
    val context = LocalContext.current
    val body = @Composable { mod: Modifier ->
        LazyColumn(mod, contentPadding = PaddingValues(vertical = Spacing.sm)) {
            itemsIndexed(lines) { i, line ->
                Row(
                    Modifier.fillMaxWidth()
                        .combinedClickable(onClick = {}, onLongClick = { copyText(context, line) })
                        .padding(horizontal = Spacing.sm),
                ) {
                    Text((i + 1).toString(), style = gutterStyle, modifier = Modifier.width(gutter), maxLines = 1)
                    Text(line, style = style, softWrap = wrap, maxLines = if (wrap) Int.MAX_VALUE else 1)
                }
            }
        }
    }
    if (wrap) {
        body(Modifier.fillMaxSize())
    } else {
        val width = with(density) { (advance * maxChars).toDp() } + gutter + Spacing.sm * 2
        Box(Modifier.fillMaxSize().horizontalScroll(rememberScrollState())) { body(Modifier.width(width).fillMaxSize()) }
    }
}

/** Reuses the app's native Markdown blocks, but lazily, so a big README never composes as one Column. */
@Composable
private fun MarkdownLazy(state: PreviewUi.Ready) {
    val dark = LocalAppPalette.current.isDark
    val palette = remember(dark) { ConversationPalette.of(TermPalette.of(dark), dark) }
    val context = LocalContext.current
    CompositionLocalProvider(
        LocalConversationLook provides ConversationLook.of(LocalThemeSuite.current),
        LocalUriHandler provides remember(context) { SafeUriHandler(context) },
    ) {
        LazyColumn(
            Modifier.fillMaxSize().background(palette.canvas),
            contentPadding = PaddingValues(horizontal = Spacing.pageH, vertical = Spacing.md),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            itemsIndexed(state.blocks) { _, block -> MarkdownBlock(block, palette, null) }
        }
    }
}

/** Only http(s), only on tap, handed to an external browser; javascript:/file:/content:/intent: are dropped. */
private class SafeUriHandler(private val context: Context) : UriHandler {
    override fun openUri(uri: String) {
        openExternal(context, Uri.parse(uri))
    }
}

private fun openExternal(context: Context, uri: Uri) {
    if (uri.scheme?.lowercase() !in setOf("http", "https")) return
    try {
        context.startActivity(
            Intent(Intent.ACTION_VIEW, uri).addCategory(Intent.CATEGORY_BROWSABLE).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
        )
    } catch (_: ActivityNotFoundException) {
    }
}

private fun copyText(context: Context, text: String) {
    val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as android.content.ClipboardManager
    cm.setPrimaryClip(android.content.ClipData.newPlainText("text", text))
}

/**
 * Inert HTML. Document origin is https://workspace.invalid/<dir>/ so relative css/img resolve to workspace paths;
 * URL resolution cannot climb above "/", and the server re-applies hidden/no-follow/auth to every asset anyway.
 * Every other request (remote, data frames, forms, iframes, redirects) gets an empty 403.
 */
@SuppressLint("SetJavaScriptEnabled")
@Composable
private fun SandboxedHtml(state: PreviewUi.Ready, loc: FilesLoc) {
    val dir = state.path.substringBeforeLast('/', "")
    val base = "https://$PREVIEW_ORIGIN/" + dir.split('/').filter { it.isNotEmpty() }.joinToString("") { Uri.encode(it) + "/" }
    val html = remember(state.source) { withCsp(state.source) }
    key(state.path) {
        AndroidView(
            factory = { ctx ->
                WebView(ctx).apply {
                    settings.apply {
                        javaScriptEnabled = false
                        javaScriptCanOpenWindowsAutomatically = false
                        domStorageEnabled = false
                        allowFileAccess = false
                        allowContentAccess = false
                        mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
                        cacheMode = WebSettings.LOAD_NO_CACHE
                        setSupportMultipleWindows(false)
                        setGeolocationEnabled(false)
                        builtInZoomControls = true
                        displayZoomControls = false
                    }
                    webViewClient = SandboxClient(loc)
                    loadDataWithBaseURL(base, html, "text/html", "utf-8", null)
                }
            },
            onRelease = { it.stopLoading(); it.destroy() },
            modifier = Modifier.fillMaxSize(),
        )
    }
}

/** Defense in depth only (the interceptor is the real boundary). Inserted after a doctype to avoid quirks mode. */
internal fun withCsp(source: String): String {
    val meta = "<meta http-equiv=\"Content-Security-Policy\" content=\"default-src 'none'; " +
        "img-src https://$PREVIEW_ORIGIN data:; style-src https://$PREVIEW_ORIGIN 'unsafe-inline'; " +
        "form-action 'none'; frame-src 'none'; base-uri 'none'\">"
    val doctype = Regex("^\\s*<!doctype[^>]*>", RegexOption.IGNORE_CASE).find(source)
    return if (doctype != null) source.substring(0, doctype.range.last + 1) + meta + source.substring(doctype.range.last + 1)
    else meta + source
}

private class SandboxClient(private val loc: FilesLoc) : WebViewClient() {
    override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse {
        val url = request.url
        if (request.method == "GET" && url.scheme == "https" && url.host == PREVIEW_ORIGIN) {
            val rel = url.path.orEmpty().removePrefix("/") // Uri.getPath() is already percent-decoded once
            val mime = ASSET_MIME[rel.substringAfterLast('.', "").lowercase()]
            val segs = rel.split('/')
            val lexicallyOk = rel.isNotEmpty() && '\\' !in rel && '\u0000' !in rel &&
                segs.none { it.isEmpty() || it == "." || it == ".." || it.startsWith(".") }
            if (mime != null && lexicallyOk) {
                // Runs on WebView's IO thread; bounded size; same endpoint ⇒ same server policy as preview/download.
                FsApi.readBlocking(loc.hostKey, loc.workspace, rel, ASSET_LIMIT)?.let { bytes ->
                    return WebResourceResponse(mime, null, 200, "OK", mapOf("Cache-Control" to "no-store"), ByteArrayInputStream(bytes))
                }
            }
        }
        return WebResourceResponse("text/plain", "utf-8", 403, "Forbidden", emptyMap(), ByteArrayInputStream(ByteArray(0)))
    }

    /** Never navigate inside the sandbox. A user-tapped http(s) link may leave to an external browser. */
    override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
        if (request.isForMainFrame && request.hasGesture() && request.url.host != PREVIEW_ORIGIN) {
            openExternal(view.context, request.url)
        }
        return true
    }
}
