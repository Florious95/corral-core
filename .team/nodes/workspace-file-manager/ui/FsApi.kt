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

import dev.agentmirror.app.service.ServiceWire
import dev.agentmirror.app.tsnet.TsnetDial
import dev.agentmirror.app.tsnet.TsnetWire
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import okhttp3.Call
import okhttp3.Callback
import okhttp3.ConnectionPool
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okio.Buffer
import java.io.IOException
import java.net.Proxy
import java.util.concurrent.TimeUnit
import kotlin.coroutines.resumeWithException

// //! purpose: wfm.v1 §1 client — DTOs, GET /api/fs/list, ranged preview and streamed download over the WS route (tsnet/LAN)
// //! maturity: scaffold
// @inv Bearer header only; token never in URL/log; no redirects; request cancelled with its coroutine

@Serializable
data class FsEntry(
    val name: String,
    /** dir | file | symlink | other */
    val type: String,
    /** symlink only: dir | file | other | broken | outside */
    val target: String? = null,
    val size: Long = 0,
    @SerialName("mtime_ms") val mtimeMs: Long = 0,
    /** file / symlink→file only: markdown | html | text | none */
    val preview: String? = null,
) {
    // Strict policy (taskbook FM-S03): no symlink is ever followed, whatever `target` an older server reports.
    val isDir: Boolean get() = type == "dir"
    val isFile: Boolean get() = type == "file"
    /** Symlinks, fifos, sockets, devices: listed (name only) but never opened. */
    val blocked: Boolean get() = !isDir && !isFile
}

@Serializable
data class FsListing(
    val workspace: String,
    val path: String,
    val entries: List<FsEntry>,
    val total: Int,
    val truncated: Boolean,
)

@Serializable
private data class FsErrorBody(val code: String = "", val reason: String = "")

/** HTTP failure carrying the wfm.v1 `code` (§1.6); `code` is "http_<status>" for stdlib plain-text bodies. */
class FsHttpException(val status: Int, val code: String) : IOException("fs http $status $code")

/** First ≤1 MiB of a file. [total] is the full file size from Content-Range. */
class FsPreviewBytes(val bytes: ByteArray, val total: Long) {
    val truncated: Boolean get() = total > bytes.size
}

internal const val PREVIEW_LIMIT = 1 shl 20

internal object FsApi {
    private val json = Json { ignoreUnknownKeys = true }

    // One shared dispatcher/pool; idle sockets close after 30 s (bounded, no timer of our own).
    // Keep-alive matters on the relay path: every directory tap would otherwise pay a fresh TCP+relay handshake.
    private val base: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .retryOnConnectionFailure(false)
        .followRedirects(false).followSslRedirects(false)
        .proxy(Proxy.NO_PROXY)
        .connectionPool(ConnectionPool(2, 30, TimeUnit.SECONDS))
        .build()

    private fun client(url: HttpUrl, readSec: Long, callSec: Long): OkHttpClient {
        val b = base.newBuilder().readTimeout(readSec, TimeUnit.SECONDS).callTimeout(callSec, TimeUnit.SECONDS)
        TsnetDial.socketFactoryFor(TsnetWire.state, url.host)?.let(b::socketFactory)
        return b.build()
    }

    /**
     * Host binding: a request is built only for the host that owns the workspace. If focus moved to
     * another host meanwhile, fail with `host_changed` instead of sending this workspace's path there.
     * Base/token are resolved per call because the dial route (TS ⇄ LAN) may change while browsing.
     */
    private fun endpoint(hostKey: String, name: String, workspace: String, path: String): Pair<HttpUrl, String> {
        if (hostKey.isNotEmpty() && ServiceWire.focusedHost.value != hostKey) throw FsHttpException(0, "host_changed")
        val token = ServiceWire.currentConfig()?.token?.takeIf { it.isNotBlank() }
            ?: throw FsHttpException(401, "unauthorized")
        val root = ServiceWire.uploadBaseUrl?.toHttpUrlOrNull() ?: throw FsHttpException(0, "offline")
        val url = root.newBuilder()
            .encodedPath("/")
            .addPathSegments("api/fs/$name")
            .addQueryParameter("workspace", workspace)
            .apply { if (path.isNotEmpty()) addQueryParameter("path", path) }
            .build()
        return url to token
    }

    private fun request(url: HttpUrl, token: String, range: String? = null): Request =
        Request.Builder().url(url).header("Authorization", "Bearer $token")
            .apply { if (range != null) header("Range", range) }
            .get().build()

    private fun failure(r: Response): FsHttpException {
        val code = runCatching { json.decodeFromString<FsErrorBody>(r.body?.string().orEmpty()).code }
            .getOrNull()?.takeIf { it.isNotEmpty() } ?: "http_${r.code}"
        return FsHttpException(r.code, code)
    }

    /** Runs [read] on OkHttp's thread; coroutine cancellation cancels the socket (no stale queue on cellular). */
    private suspend fun <T> OkHttpClient.fetch(req: Request, read: (Response) -> T): T =
        suspendCancellableCoroutine { cont ->
            val call = newCall(req)
            cont.invokeOnCancellation { call.cancel() }
            call.enqueue(object : Callback {
                override fun onFailure(call: Call, e: IOException) = cont.resumeWithException(e)
                override fun onResponse(call: Call, response: Response) {
                    cont.resumeWith(runCatching { response.use(read) })
                }
            })
        }

    suspend fun list(hostKey: String, workspace: String, path: String): FsListing {
        val (url, token) = endpoint(hostKey, "list", workspace, path)
        return client(url, 15, 20).fetch(request(url, token)) { r ->
            if (!r.isSuccessful) throw failure(r)
            json.decodeFromString<FsListing>(r.body!!.string())
        }
    }

    /** Caller must not call this for size == 0 (stdlib answers 416 to any Range on an empty file). */
    suspend fun preview(hostKey: String, workspace: String, path: String): FsPreviewBytes {
        val (url, token) = endpoint(hostKey, "file", workspace, path)
        return client(url, 20, 30).fetch(request(url, token, "bytes=0-${PREVIEW_LIMIT - 1}")) { r ->
            if (r.code == 416) return@fetch FsPreviewBytes(ByteArray(0), 0)
            if (!r.isSuccessful) throw failure(r)
            val body = r.body!!
            val total = r.header("Content-Range")?.substringAfterLast('/')?.toLongOrNull() ?: body.contentLength()
            val buf = Buffer()
            body.source().use { src ->
                while (buf.size < PREVIEW_LIMIT && src.read(buf, PREVIEW_LIMIT - buf.size) != -1L) Unit
            }
            FsPreviewBytes(buf.readByteArray(minOf(buf.size, PREVIEW_LIMIT.toLong())), maxOf(total, 0))
        }
    }

    /** Full-file GET; [sink] streams the body on OkHttp's thread. Cancelling the coroutine aborts the socket. */
    suspend fun <T> download(hostKey: String, workspace: String, path: String, sink: (Response) -> T): T {
        val (url, token) = endpoint(hostKey, "file", workspace, path)
        val b = base.newBuilder().readTimeout(30, TimeUnit.SECONDS) // idle read; no call timeout for big files
        TsnetDial.socketFactoryFor(TsnetWire.state, url.host)?.let(b::socketFactory)
        return b.build().fetch(request(url, token)) { r ->
            if (!r.isSuccessful) throw failure(r)
            sink(r)
        }
    }

    /**
     * Blocking bounded read for WebView subresources (called on WebView's IO thread, never main).
     * Same endpoint ⇒ same server policy (auth, hidden, no-follow) as list/preview/download.
     */
    fun readBlocking(hostKey: String, workspace: String, path: String, limit: Int): ByteArray? = runCatching {
        val (url, token) = endpoint(hostKey, "file", workspace, path)
        client(url, 10, 15).newCall(request(url, token)).execute().use { r ->
            if (!r.isSuccessful) return null
            val body = r.body ?: return null
            if (body.contentLength() > limit) return null
            val buf = Buffer()
            body.source().use { src -> while (buf.size <= limit && src.read(buf, 64L * 1024) != -1L) Unit }
            if (buf.size > limit) null else buf.readByteArray()
        }
    }.getOrNull()
}

// ── Pure decode helpers (wfm.v1 §3.4); unit-test these directly. ──

/** NUL in the first 8 KiB ⇒ binary. */
internal fun looksBinary(bytes: ByteArray): Boolean {
    val n = minOf(bytes.size, 8192)
    for (i in 0 until n) if (bytes[i] == 0.toByte()) return true
    return false
}

/** UTF-8 decode: strip BOM, drop a trailing sequence cut by the 1 MiB window, malformed → U+FFFD, CRLF → LF. */
internal fun decodePreview(bytes: ByteArray, truncated: Boolean): String {
    val start = if (bytes.size >= 3 && bytes[0] == 0xEF.toByte() && bytes[1] == 0xBB.toByte() && bytes[2] == 0xBF.toByte()) 3 else 0
    val end = if (truncated) completeUtf8End(bytes, start, bytes.size) else bytes.size
    return bytes.decodeToString(start, end).replace("\r\n", "\n")
}

internal fun completeUtf8End(b: ByteArray, start: Int, end: Int): Int {
    var i = end - 1
    var cont = 0
    while (i >= start && cont < 3 && (b[i].toInt() and 0xC0) == 0x80) { i--; cont++ }
    if (i < start) return end
    val lead = b[i].toInt() and 0xFF
    val need = when {
        lead < 0x80 -> 1
        lead shr 5 == 0x6 -> 2
        lead shr 4 == 0xE -> 3
        lead shr 3 == 0x1E -> 4
        else -> 1
    }
    return if (end - i < need) i else end
}

internal fun humanSize(bytes: Long): String = when {
    bytes < 1024 -> "$bytes B"
    bytes < 1024 * 1024 -> "%.1f KB".format(bytes / 1024.0)
    bytes < 1024L * 1024 * 1024 -> "%.1f MB".format(bytes / (1024.0 * 1024))
    else -> "%.2f GB".format(bytes / (1024.0 * 1024 * 1024))
}

internal fun relativeTime(mtimeMs: Long, nowMs: Long = System.currentTimeMillis()): String {
    val d = (nowMs - mtimeMs).coerceAtLeast(0) / 1000
    return when {
        d < 60 -> "刚刚"
        d < 3600 -> "${d / 60} 分钟前"
        d < 86_400 -> "${d / 3600} 小时前"
        d < 2 * 86_400 -> "昨天"
        d < 30 * 86_400 -> "${d / 86_400} 天前"
        else -> java.text.SimpleDateFormat("yyyy-MM-dd", java.util.Locale.ROOT).format(java.util.Date(mtimeMs))
    }
}
