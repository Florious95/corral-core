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

import android.content.SharedPreferences
import dev.agentmirror.app.conversation.MdBlock
import dev.agentmirror.app.conversation.parseMarkdown
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.IOException

// //! purpose: wfm.v1.1 §3 Files tab state — (host, workspace, path) location, LRU listing cache, filter/sort, preview
// //! maturity: scaffold
// @inv every request is keyed by host+workspace+path; a late response from a departed location is dropped (generation)
// @inv no timers, no polling, no WS/L2 usage: work happens only on user navigation or explicit refresh

/** Host identity + workspace identity. Two hosts may share a cwd, so the host key is part of every cache key. */
data class FilesLoc(val hostKey: String, val workspace: String) {
    val name: String get() = workspace.trimEnd('/').substringAfterLast('/').ifEmpty { workspace }
}

enum class FsSort(val label: String) { Name("名称"), Mtime("修改时间"), Size("大小") }

sealed interface DirUi {
    data object Loading : DirUi
    /** [refreshing] = cached listing shown while a background revalidation runs (stale-while-revalidate). */
    data class Ready(val listing: FsListing, val refreshing: Boolean) : DirUi
    data class Failed(val code: String, val stale: FsListing?) : DirUi
}

enum class PreviewKind { Text, Markdown, Html }

sealed interface PreviewUi {
    val entry: FsEntry
    val path: String

    data class Loading(override val entry: FsEntry, override val path: String) : PreviewUi
    data class Empty(override val entry: FsEntry, override val path: String) : PreviewUi
    data class Binary(override val entry: FsEntry, override val path: String) : PreviewUi
    data class Failed(override val entry: FsEntry, override val path: String, val code: String) : PreviewUi
    /** [lines] always present so "以文本方式查看" needs no re-decode; [blocks]/[html] per kind. */
    data class Ready(
        override val entry: FsEntry,
        override val path: String,
        val kind: PreviewKind,
        val lines: List<String>,
        val source: String,
        val blocks: List<MdBlock>,
        val truncated: Boolean,
        val total: Long,
    ) : PreviewUi
}

class FilesViewModel(
    private val prefs: SharedPreferences,
    private val scope: CoroutineScope = MainScope(),
) {
    private val _loc = MutableStateFlow<FilesLoc?>(null)
    val loc: StateFlow<FilesLoc?> = _loc.asStateFlow()

    private val _segments = MutableStateFlow<List<String>>(emptyList())
    val segments: StateFlow<List<String>> = _segments.asStateFlow()

    private val _dir = MutableStateFlow<DirUi>(DirUi.Loading)
    val dir: StateFlow<DirUi> = _dir.asStateFlow()

    val filter = MutableStateFlow("")

    private val _sort = MutableStateFlow(FsSort.entries.getOrElse(prefs.getInt(KEY_SORT, 0)) { FsSort.Name })
    val sort: StateFlow<FsSort> = _sort.asStateFlow()
    private val _desc = MutableStateFlow(prefs.getBoolean(KEY_DESC, false))
    val desc: StateFlow<Boolean> = _desc.asStateFlow()

    private val _preview = MutableStateFlow<PreviewUi?>(null)
    val preview: StateFlow<PreviewUi?> = _preview.asStateFlow()

    /** Display list, computed off-main: dot entries dropped (defensive; server already filters), dirs first. */
    val visible: StateFlow<List<FsEntry>> = combine(_dir, filter, _sort, _desc) { d, f, s, desc ->
        val entries = when (d) {
            is DirUi.Ready -> d.listing.entries
            is DirUi.Failed -> d.stale?.entries.orEmpty()
            DirUi.Loading -> emptyList()
        }
        val q = f.trim()
        val key: Comparator<FsEntry> = when (s) {
            FsSort.Name -> compareBy(String.CASE_INSENSITIVE_ORDER) { it.name }
            FsSort.Mtime -> compareBy { it.mtimeMs }
            FsSort.Size -> compareBy { it.size }
        }
        entries.asSequence()
            .filter { !it.name.startsWith(".") }
            .filter { q.isEmpty() || it.name.contains(q, ignoreCase = true) }
            .distinctBy { it.name } // LazyColumn key safety: a duplicate key crashed 83dfe457's L2 list
            .sortedWith(compareByDescending<FsEntry> { it.isDir }.then(if (desc) key.reversed() else key))
            .toList()
    }.flowOn(Dispatchers.Default).stateIn(scope, SharingStarted.Eagerly, emptyList())

    // LRU of 64 listings across workspaces; key includes host so same-cwd hosts never share entries.
    private val cache = object : LinkedHashMap<String, FsListing>(16, 0.75f, true) {
        override fun removeEldestEntry(eldest: MutableMap.MutableEntry<String, FsListing>?) = size > CACHE_DIRS
    }
    private var dirJob: Job? = null
    private var dirGen = 0L
    private var previewJob: Job? = null
    private var previewGen = 0L

    val path: String get() = _segments.value.joinToString("/")

    /** Tab entry rule (§3.2): follow the workspace currently open in Sessions, else keep our own place. */
    fun followSessions(hostKey: String?, cwd: String?) {
        if (cwd == null) return
        val target = FilesLoc(hostKey.orEmpty(), cwd)
        if (_loc.value != target) openWorkspace(target)
    }

    fun openWorkspace(target: FilesLoc) {
        closePreview()
        _loc.value = target
        _segments.value = emptyList()
        load()
    }

    /** Back to the workspace picker (same list as Sessions L1). */
    fun closeWorkspace() {
        closePreview()
        dirJob?.cancel()
        dirGen++
        _loc.value = null
        _segments.value = emptyList()
        _dir.value = DirUi.Loading
    }

    fun enter(entry: FsEntry) {
        if (!entry.isDir) return
        _segments.value = _segments.value + entry.name
        load()
    }

    fun popTo(depth: Int) {
        if (depth == _segments.value.size) return
        _segments.value = _segments.value.take(depth)
        load()
    }

    /** System back inside the tab: preview → parent dir → picker. Returns false when the app should handle it. */
    fun back(): Boolean = when {
        _preview.value != null -> { closePreview(); true }
        _segments.value.isNotEmpty() -> { popTo(_segments.value.size - 1); true }
        _loc.value != null -> { closeWorkspace(); true }
        else -> false
    }

    fun refresh() = load()

    fun setSort(s: FsSort) {
        if (_sort.value == s) _desc.value = !_desc.value else _sort.value = s
        prefs.edit().putInt(KEY_SORT, _sort.value.ordinal).putBoolean(KEY_DESC, _desc.value).apply()
    }

    private fun load() {
        val l = _loc.value ?: return
        val p = path
        val key = "${l.hostKey}\u0000${l.workspace}\u0000$p"
        val my = ++dirGen
        dirJob?.cancel() // cancels the OkHttp call too: no stale queue on a slow cellular/relay link
        filter.value = ""
        val cached = cache[key]
        _dir.value = if (cached != null) DirUi.Ready(cached, refreshing = true) else DirUi.Loading
        dirJob = scope.launch {
            val result = runCatching { FsApi.list(l.hostKey, l.workspace, p) }
            if (my != dirGen) return@launch // late response for a location we already left
            result.onSuccess {
                cache[key] = it
                _dir.value = DirUi.Ready(it, refreshing = false)
            }.onFailure {
                if (it is CancellationException) throw it
                _dir.value = DirUi.Failed(errorCode(it), cached)
            }
        }
    }

    fun openPreview(entry: FsEntry) {
        val l = _loc.value ?: return
        if (!entry.isFile) return
        val p = (_segments.value + entry.name).joinToString("/")
        previewJob?.cancel()
        val my = ++previewGen
        // size 0: stdlib answers 416 to any Range on an empty file, so never ask.
        if (entry.size == 0L) { _preview.value = PreviewUi.Empty(entry, p); return }
        if (entry.preview == "none") { _preview.value = PreviewUi.Binary(entry, p); return }
        _preview.value = PreviewUi.Loading(entry, p)
        previewJob = scope.launch {
            val result = runCatching {
                val bytes = FsApi.preview(l.hostKey, l.workspace, p)
                withContext(Dispatchers.Default) { buildPreview(entry, p, bytes) }
            }
            if (my != previewGen) return@launch
            _preview.value = result.getOrElse {
                if (it is CancellationException) throw it
                PreviewUi.Failed(entry, p, errorCode(it))
            }
        }
    }

    fun closePreview() {
        previewJob?.cancel()
        previewGen++
        _preview.value = null
    }

    /** Absolute host path, for "复制主机路径" (pasting into an agent terminal is the main use). */
    fun hostPath(rel: String): String? = _loc.value?.let { l ->
        if (rel.isEmpty()) l.workspace else l.workspace.trimEnd('/') + "/" + rel
    }

    fun relPath(name: String): String = (_segments.value + name).joinToString("/")

    fun dispose() {
        dirJob?.cancel()
        previewJob?.cancel()
    }

    companion object {
        private const val CACHE_DIRS = 64
        private const val KEY_SORT = "sort"
        private const val KEY_DESC = "desc"
        const val PREFS = "files_prefs"

        internal fun errorCode(t: Throwable): String = when (t) {
            is FsHttpException -> t.code
            is IOException -> "network"
            else -> "io_error"
        }

        internal fun buildPreview(entry: FsEntry, path: String, b: FsPreviewBytes): PreviewUi {
            if (b.bytes.isEmpty()) return PreviewUi.Empty(entry, path)
            if (looksBinary(b.bytes)) return PreviewUi.Binary(entry, path)
            val text = decodePreview(b.bytes, b.truncated)
            val kind = when (entry.preview) {
                "markdown" -> PreviewKind.Markdown
                "html" -> PreviewKind.Html
                else -> PreviewKind.Text
            }
            return PreviewUi.Ready(
                entry = entry,
                path = path,
                kind = kind,
                lines = text.split('\n'),
                source = text,
                blocks = if (kind == PreviewKind.Markdown) parseMarkdown(text) else emptyList(),
                truncated = b.truncated,
                total = b.total,
            )
        }
    }
}

/** wfm.v1.1 §1.6 codes → user text. */
internal fun fsErrorText(code: String): String = when (code) {
    "workspace_not_found" -> "该工作区已不在线（此目录下已无 Agent）"
    "symlink_denied" -> "符号链接不可访问"
    "hidden_denied" -> "隐藏文件不可访问"
    "outside_workspace" -> "路径在工作区之外，已拦截"
    "permission_denied" -> "无权限读取"
    "not_found" -> "文件或目录不存在"
    "not_a_directory", "not_a_file" -> "类型不匹配（可能已被替换）"
    "unauthorized" -> "配对失效，请重新配对"
    "busy" -> "主机繁忙，请稍后重试"
    "host_changed" -> "已切换到其他主机，请重新选择工作区"
    "offline" -> "主机离线"
    "network" -> "网络不可达"
    else -> "读取失败（$code）"
}
