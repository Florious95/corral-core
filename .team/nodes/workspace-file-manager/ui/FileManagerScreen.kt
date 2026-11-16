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

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.widget.Toast
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.agentmirror.app.ui.components.LocalFloatingNavInset
import dev.agentmirror.app.ui.components.ScreenHeader
import dev.agentmirror.app.ui.model.WorkspaceItem
import dev.agentmirror.app.ui.screens.WorkspaceListScreen
import dev.agentmirror.app.ui.theme.LocalAppPalette
import dev.agentmirror.app.ui.theme.Spacing

// //! purpose: wfm.v1.1 §3.2–3.3 Files tab (bottom-nav slot 0, the former favorites slot): picker ⇄ browser ⇄ preview
// //! maturity: scaffold
// @inv composes and fetches nothing until shown (pager beyondViewportPageCount = 0); never touches the WS / L2 slot
// @inv back inside the tab: preview → parent dir → picker; then the app's own back handling

/**
 * @param workspaces the same merged, pinned-first list Sessions L1 shows (caller builds it exactly as WorkspaceScreen does).
 * @param onPickWorkspace caller focuses the row's host first (focusSavedHost) and then calls vm.openWorkspace.
 * @param onPreviewOpenChange caller sets the pager's userScrollEnabled = !open so WebView / no-wrap gestures never flip tabs.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun FileManagerScreen(
    vm: FilesViewModel,
    workspaces: List<WorkspaceItem>,
    isActive: Boolean,
    onPickWorkspace: (WorkspaceItem) -> Unit,
    onPreviewOpenChange: (Boolean) -> Unit,
    modifier: Modifier = Modifier,
) {
    val loc by vm.loc.collectAsState()
    val preview by vm.preview.collectAsState()
    val context = LocalContext.current

    // Pending SAF target survives activity recreation while the picker is up: "host\u0000workspace\u0000rel\u0000name".
    var pending by rememberSaveable { mutableStateOf<String?>(null) }
    val saver = rememberLauncherForActivityResult(CreateDocumentFor) { uri ->
        val parts = pending?.split('\u0000')
        pending = null
        if (uri != null && parts != null && parts.size == 4) {
            FileDownloads.start(context, uri, FilesLoc(parts[0], parts[1]), parts[2], parts[3])
        }
    }
    val requestDownload: (FsEntry, String) -> Unit = { entry, rel ->
        loc?.let { l ->
            pending = listOf(l.hostKey, l.workspace, rel, entry.name).joinToString("\u0000")
            saver.launch(entry.name to mimeFor(entry.name))
        }
    }
    val copyHostPath: (String) -> Unit = { rel -> vm.hostPath(rel)?.let { copy(context, it, "已复制主机路径") } }

    BackHandler(enabled = isActive && (loc != null || preview != null)) { vm.back() }
    val previewOpen = preview != null
    DisposableEffect(previewOpen) {
        onPreviewOpenChange(previewOpen)
        onDispose { if (previewOpen) onPreviewOpenChange(false) }
    }

    val l = loc
    Box(modifier.fillMaxSize().testTag("three-pane-files")) {
        if (l == null) {
            WorkspaceListScreen(workspaces = workspaces, onWorkspaceClick = onPickWorkspace)
        } else {
            Browser(vm, l, requestDownload, copyHostPath)
            preview?.let { pv ->
                FilePreviewSheet(
                    state = pv,
                    loc = l,
                    onBack = vm::closePreview,
                    onDownload = requestDownload,
                    onCopyHostPath = copyHostPath,
                )
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class, ExperimentalFoundationApi::class)
@Composable
private fun Browser(
    vm: FilesViewModel,
    loc: FilesLoc,
    onDownload: (FsEntry, String) -> Unit,
    onCopyHostPath: (String) -> Unit,
) {
    val p = LocalAppPalette.current
    val dir by vm.dir.collectAsState()
    val visible by vm.visible.collectAsState()
    val segments by vm.segments.collectAsState()
    val filter by vm.filter.collectAsState()
    val sort by vm.sort.collectAsState()
    val desc by vm.desc.collectAsState()
    val downloads by FileDownloads.items.collectAsState()
    val context = LocalContext.current
    val navInset = LocalFloatingNavInset.current

    Column(Modifier.fillMaxSize().background(p.screenBackground)) {
        ScreenHeader(title = "文件", meta = "${visible.size} ITEMS")
        Breadcrumbs(loc, segments, onRoot = vm::closeWorkspace, onPopTo = vm::popTo, onCopy = { rel -> onCopyHostPath(rel) })
        Toolbar(filter, { vm.filter.value = it }, sort, desc, vm::setSort)
        val refreshing = (dir as? DirUi.Ready)?.refreshing == true
        if (refreshing || dir is DirUi.Loading) LinearProgressIndicator(Modifier.fillMaxWidth().height(2.dp))
        DownloadStrip(downloads, context)
        PullToRefreshBox(isRefreshing = false, onRefresh = vm::refresh, modifier = Modifier.weight(1f).fillMaxWidth()) {
            val d = dir
            when {
                d is DirUi.Failed && d.stale == null -> ErrorState(fsErrorText(d.code), d.code, vm)
                d is DirUi.Loading -> Unit // progress bar above; no skeleton flash for fast responses
                visible.isEmpty() && filter.isNotEmpty() -> Hint("没有匹配“$filter”的文件")
                visible.isEmpty() -> Hint("空目录")
                else -> {
                    val listState = rememberLazyListState()
                    LaunchedEffect(segments) { listState.scrollToItem(0) }
                    LazyColumn(
                        state = listState,
                        modifier = Modifier.fillMaxSize(),
                        contentPadding = PaddingValues(bottom = navInset + Spacing.lg),
                    ) {
                        if (d is DirUi.Failed) item { Banner(fsErrorText(d.code)) }
                        items(visible, key = { it.name }) { e ->
                            EntryRow(e, onOpen = { if (e.isDir) vm.enter(e) else vm.openPreview(e) },
                                onDownload = { onDownload(e, vm.relPath(e.name)) },
                                onCopyHostPath = { onCopyHostPath(vm.relPath(e.name)) },
                                onCopyRel = { copy(context, vm.relPath(e.name), "已复制相对路径") })
                        }
                        val listing = (d as? DirUi.Ready)?.listing
                        if (listing?.truncated == true) {
                            item { Hint("仅显示前 ${listing.entries.size} 项（共 ${listing.total} 项）") }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Breadcrumbs(
    loc: FilesLoc,
    segments: List<String>,
    onRoot: () -> Unit,
    onPopTo: (Int) -> Unit,
    onCopy: (String) -> Unit,
) {
    val p = LocalAppPalette.current
    val state = rememberLazyListState()
    LaunchedEffect(segments.size) { state.animateScrollToItem(segments.size) }
    LazyRow(
        state = state,
        modifier = Modifier.fillMaxWidth().padding(horizontal = Spacing.pageH, vertical = Spacing.xs).testTag("files-breadcrumbs"),
        horizontalArrangement = Arrangement.spacedBy(Spacing.xs),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        item { Chip("${loc.name} ▾", selected = segments.isEmpty(), onClick = onRoot, onLongClick = { onCopy("") }) }
        itemsIndexed(segments) { i, seg ->
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("›", color = p.metaText, fontSize = 14.sp)
                Spacer(Modifier.width(Spacing.xs))
                Chip(seg, selected = i == segments.lastIndex, onClick = { onPopTo(i + 1) },
                    onLongClick = { onCopy(segments.take(i + 1).joinToString("/")) })
            }
        }
    }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun Chip(text: String, selected: Boolean, onClick: () -> Unit, onLongClick: () -> Unit) {
    val p = LocalAppPalette.current
    Text(
        text,
        color = if (selected) p.onAccent else p.accent,
        fontSize = 13.sp,
        maxLines = 1,
        modifier = Modifier
            .clip(RoundedCornerShape(12.dp))
            .background(if (selected) p.accent else p.accentContainer)
            .combinedClickable(onClick = onClick, onLongClick = onLongClick)
            .padding(horizontal = 10.dp, vertical = 4.dp),
    )
}

@Composable
private fun Toolbar(filter: String, onFilter: (String) -> Unit, sort: FsSort, desc: Boolean, onSort: (FsSort) -> Unit) {
    val p = LocalAppPalette.current
    var menu by remember { mutableStateOf(false) }
    Row(
        Modifier.fillMaxWidth().padding(horizontal = Spacing.pageH, vertical = Spacing.xs),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).background(p.listBackground)
                .padding(horizontal = 10.dp, vertical = 8.dp),
        ) {
            if (filter.isEmpty()) Text("筛选当前目录…", color = p.metaText, fontSize = 14.sp)
            BasicTextField(
                value = filter,
                onValueChange = onFilter,
                singleLine = true,
                textStyle = TextStyle(color = p.rowTitleText, fontSize = 14.sp),
                cursorBrush = SolidColor(p.accent),
                modifier = Modifier.fillMaxWidth().testTag("files-filter"),
            )
        }
        Box {
            TextButton(onClick = { menu = true }) { Text("⇅ ${sort.label}${if (desc) "↓" else "↑"}", color = p.accent, fontSize = 13.sp) }
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                FsSort.entries.forEach { s ->
                    DropdownMenuItem(
                        text = { Text(if (s == sort) "${s.label}（再点切换升/降序）" else s.label) },
                        onClick = { onSort(s); menu = false },
                    )
                }
            }
        }
    }
}

@OptIn(ExperimentalFoundationApi::class)
@Composable
private fun EntryRow(
    e: FsEntry,
    onOpen: () -> Unit,
    onDownload: () -> Unit,
    onCopyHostPath: () -> Unit,
    onCopyRel: () -> Unit,
) {
    val p = LocalAppPalette.current
    var menu by remember { mutableStateOf(false) }
    val blocked = e.blocked
    Box {
        Row(
            Modifier.fillMaxWidth()
                .combinedClickable(enabled = !blocked, onClick = onOpen, onLongClick = { if (e.isFile || e.isDir) menu = true })
                .padding(horizontal = Spacing.pageH, vertical = 10.dp)
                .testTag("files-row-${e.name}"),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(glyph(e), fontFamily = FontFamily.Monospace, fontSize = 14.sp, color = if (e.isDir) p.accent else p.metaText,
                modifier = Modifier.width(32.dp))
            Column(Modifier.weight(1f)) {
                Text(e.name, color = if (blocked) p.metaText else p.rowTitleText, fontSize = 15.sp, maxLines = 1,
                    overflow = TextOverflow.MiddleEllipsis)
                val meta = when {
                    blocked && e.type == "symlink" -> "符号链接 · 不可访问"
                    blocked -> "特殊文件 · 不可访问"
                    e.isDir -> relativeTime(e.mtimeMs)
                    else -> humanSize(e.size) + " · " + relativeTime(e.mtimeMs)
                }
                Text(meta, color = p.metaText, fontSize = 12.sp, maxLines = 1)
            }
            if (e.isDir) Text("›", color = p.metaText, fontSize = 18.sp)
        }
        DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
            if (e.isFile) DropdownMenuItem(text = { Text("下载") }, onClick = { menu = false; onDownload() })
            DropdownMenuItem(text = { Text("复制主机路径") }, onClick = { menu = false; onCopyHostPath() })
            DropdownMenuItem(text = { Text("复制相对路径") }, onClick = { menu = false; onCopyRel() })
        }
    }
}

private fun glyph(e: FsEntry): String = when {
    e.isDir -> "▸"
    e.type == "symlink" -> "↗"
    e.blocked -> "·"
    e.preview == "markdown" -> "M↓"
    e.preview == "html" -> "</>"
    e.preview == "none" -> "◆"
    else -> "≡"
}

@Composable
private fun DownloadStrip(items: List<FileDownloads.Item>, context: Context) {
    val p = LocalAppPalette.current
    items.take(3).forEach { item ->
        Row(
            Modifier.fillMaxWidth().background(p.listBackground).padding(horizontal = Spacing.pageH, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(Modifier.weight(1f)) {
                val label = when (item.state) {
                    FileDownloads.State.Running -> "下载中 " + (if (item.total > 0) "${(item.fraction * 100).toInt()}%" else humanSize(item.done))
                    FileDownloads.State.Done -> "已保存"
                    FileDownloads.State.Failed -> "下载失败（${fsErrorText(item.error ?: "io_error")}）"
                    FileDownloads.State.Cancelled -> "已取消"
                }
                Text("$label · ${item.name}", color = p.rowTitleText, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
                if (item.state == FileDownloads.State.Running) {
                    LinearProgressIndicator(progress = { item.fraction }, modifier = Modifier.fillMaxWidth().padding(top = 4.dp))
                }
            }
            when (item.state) {
                FileDownloads.State.Running -> TextButton(onClick = { FileDownloads.cancel(item.id) }) { Text("取消", color = p.accent) }
                FileDownloads.State.Done -> {
                    TextButton(onClick = { if (!FileDownloads.open(context, item)) toast(context, "没有可打开此文件的应用") }) {
                        Text("打开", color = p.accent)
                    }
                    TextButton(onClick = { FileDownloads.dismiss(item.id) }) { Text("×", color = p.metaText) }
                }
                else -> TextButton(onClick = { FileDownloads.dismiss(item.id) }) { Text("×", color = p.metaText) }
            }
        }
    }
}

@Composable
private fun ErrorState(text: String, code: String, vm: FilesViewModel) {
    val p = LocalAppPalette.current
    Column(
        Modifier.fillMaxSize().padding(Spacing.xl),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(Spacing.sm, Alignment.CenterVertically),
    ) {
        Text(text, color = p.rowTitleText, fontSize = 15.sp)
        if (code == "workspace_not_found" || code == "host_changed") {
            TextButton(onClick = vm::closeWorkspace) { Text("返回工作区列表", color = p.accent) }
        } else {
            TextButton(onClick = vm::refresh) { Text("重试", color = p.accent) }
        }
    }
}

@Composable
private fun Hint(text: String) {
    Box(Modifier.fillMaxWidth().padding(Spacing.xl), contentAlignment = Alignment.Center) {
        Text(text, color = LocalAppPalette.current.metaText, fontSize = 13.sp)
    }
}

@Composable
private fun Banner(text: String) {
    val p = LocalAppPalette.current
    Text(text + " · 显示的是缓存", color = p.metaText, fontSize = 12.sp,
        modifier = Modifier.fillMaxWidth().background(p.accentContainer).padding(horizontal = Spacing.pageH, vertical = Spacing.xs))
}

private fun copy(context: Context, text: String, toastText: String) {
    val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
    cm.setPrimaryClip(ClipData.newPlainText("path", text))
    toast(context, toastText)
}

private fun toast(context: Context, text: String) = Toast.makeText(context, text, Toast.LENGTH_SHORT).show()
