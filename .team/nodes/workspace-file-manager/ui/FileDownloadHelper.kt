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

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.provider.DocumentsContract
import android.webkit.MimeTypeMap
import androidx.activity.result.contract.ActivityResultContract
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.io.File
import java.io.IOException
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.atomic.AtomicLong

// //! purpose: wfm.v1.1 §3.5 download — user picks the destination (SAF, every API level), bytes stream in-app over tsnet
// //! maturity: scaffold
// @inv DownloadManager is never used: it runs in the system process and cannot reach the host through in-process tsnet
// @inv the picked document receives bytes only after the full body arrived and its length matched; on any failure or
//      cancel the document is deleted, so a partial file can never pose as a finished download
// @inv token never leaves FsApi (header only); nothing here logs URLs or paths

/** SAF save picker pre-filled with the remote name. Input = (displayName, mime). */
object CreateDocumentFor : ActivityResultContract<Pair<String, String>, Uri?>() {
    override fun createIntent(context: Context, input: Pair<String, String>): Intent =
        Intent(Intent.ACTION_CREATE_DOCUMENT)
            .addCategory(Intent.CATEGORY_OPENABLE)
            .setType(input.second)
            .putExtra(Intent.EXTRA_TITLE, input.first)

    override fun parseResult(resultCode: Int, intent: Intent?): Uri? = intent?.data
}

internal fun mimeFor(name: String): String =
    MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substringAfterLast('.', "").lowercase())
        ?: "application/octet-stream"

object FileDownloads {
    enum class State { Running, Done, Failed, Cancelled }

    data class Item(
        val id: Long,
        val name: String,
        val target: Uri,
        val done: Long,
        val total: Long,
        val state: State,
        val error: String? = null,
    ) {
        val fraction: Float get() = if (total > 0) (done.toFloat() / total).coerceIn(0f, 1f) else 0f
    }

    private const val KEEP = 8
    private const val TEMP_DIR = "wfm-downloads"
    private val ids = AtomicLong()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO) // app-scoped: leaving the tab never kills a download
    private val jobs = ConcurrentHashMap<Long, Job>()
    private val _items = MutableStateFlow<List<Item>>(emptyList())
    val items: StateFlow<List<Item>> = _items.asStateFlow()

    /** Call once at process start: drops temp files left by a killed process (never visible to the user). */
    fun cleanStale(context: Context) {
        File(context.cacheDir, TEMP_DIR).listFiles()?.forEach { it.delete() }
    }

    fun start(context: Context, target: Uri, loc: FilesLoc, relPath: String, name: String) {
        val app = context.applicationContext
        val id = ids.incrementAndGet()
        _items.update { (listOf(Item(id, name, target, 0, -1, State.Running)) + it).take(KEEP) }
        jobs[id] = scope.launch {
            val dir = File(app.cacheDir, TEMP_DIR).apply { mkdirs() }
            val temp = File.createTempFile("dl-", ".part", dir)
            try {
                // 1) host → private temp (bounded 64 KiB buffer, progress throttled to ~every 256 KiB)
                val copied = FsApi.download(loc.hostKey, loc.workspace, relPath) { r ->
                    val body = r.body ?: throw IOException("empty body")
                    val total = body.contentLength()
                    var n = 0L
                    var reported = 0L
                    body.byteStream().use { input ->
                        temp.outputStream().use { out ->
                            val buf = ByteArray(64 * 1024)
                            while (true) {
                                val k = input.read(buf)
                                if (k < 0) break
                                out.write(buf, 0, k)
                                n += k
                                if (n - reported >= 256 * 1024) { reported = n; progress(id, n, total) }
                            }
                        }
                    }
                    if (total >= 0 && n != total) throw IOException("short body $n/$total")
                    progress(id, n, total)
                    n
                }
                // 2) temp → user-approved document, only now that the bytes are complete
                val out = app.contentResolver.openOutputStream(target, "wt") ?: throw IOException("destination unavailable")
                out.use { o -> temp.inputStream().use { it.copyTo(o, 64 * 1024) } }
                finish(id, State.Done, copied, null)
            } catch (e: CancellationException) {
                discard(app, target)
                finish(id, State.Cancelled, null, null)
                throw e
            } catch (e: Exception) {
                discard(app, target)
                finish(id, State.Failed, null, FilesViewModel.errorCode(e))
            } finally {
                temp.delete()
                jobs.remove(id)
            }
        }
    }

    fun cancel(id: Long) {
        jobs[id]?.cancel() // cancels the coroutine → FsApi.fetch cancels the OkHttp call → socket aborts
    }

    fun dismiss(id: Long) {
        _items.update { list -> list.filterNot { it.id == id && it.state != State.Running } }
    }

    /** Opens a finished download with whatever viewer the user has (read grant only). */
    fun open(context: Context, item: Item): Boolean = try {
        val type = context.contentResolver.getType(item.target) ?: mimeFor(item.name)
        context.startActivity(
            Intent(Intent.ACTION_VIEW).setDataAndType(item.target, type)
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK),
        )
        true
    } catch (_: ActivityNotFoundException) {
        false
    }

    private fun progress(id: Long, done: Long, total: Long) =
        _items.update { list -> list.map { if (it.id == id) it.copy(done = done, total = total) else it } }

    private fun finish(id: Long, state: State, done: Long?, error: String?) =
        _items.update { list ->
            list.map { if (it.id == id) it.copy(state = state, done = done ?: it.done, error = error) else it }
        }

    /** The picker already created an empty document; remove it so nothing half-written stays behind. */
    private fun discard(context: Context, target: Uri) {
        runCatching { DocumentsContract.deleteDocument(context.contentResolver, target) }
    }
}
