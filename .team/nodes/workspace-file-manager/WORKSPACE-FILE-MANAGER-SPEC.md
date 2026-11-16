# WORKSPACE-FILE-MANAGER-SPEC (contract `wfm.v1.1`)

Author: opus. Status: **wfm.v1.1 RATIFIED 2026-11-16**. v1.1 aligns with the taskbook acceptance and `.team/nodes/workspace-file-manager-sol/REMOVAL-AND-SECURITY-CONTRACT.md`. Where any older wording below conflicts with the v1.1 delta table, the table wins. Scope: remove Favorites completely from the Android app, and put a read-only Workspace File Manager in the bottom-nav slot Favorites used to hold, backed by two new HTTP endpoints on agentmirrord.

All code facts below were mapped on the two cut points. Client paths are relative to
`app/src/main/java/dev/agentmirror/app/` at `13b549e79`. Server paths are relative to `server/` at `d4f60a598`.

## v1.1 delta (leader ruling 2026-11-16, supersedes v1 text)

| # | v1 | **v1.1** |
|---|---|---|
| 1 | `os.Root`, symlinks that stay inside the workspace are followed | **No symlink is followed, anywhere.** A descriptor-relative walk from the trusted root fd: intermediate components use `O_DIRECTORY|O_NOFOLLOW|O_CLOEXEC`; the final component uses `O_NOFOLLOW|O_NONBLOCK|O_CLOEXEC`, then `fstat` on the same fd. Any symlink component → **403 `symlink_denied`**. `os.Root` alone is not sufficient. A swap race must leak zero outside bytes. |
| 2 | dotfiles returned; client hides them | **Any path segment starting with `.` → 403 `hidden_denied`**, decided lexically before any filesystem access. Dot entries are **removed** from listings, and `total` counts visible entries only. There is no show-hidden toggle. The same rule covers HTML/Markdown assets. |
| 3 | backslash allowed | **`\` in `path` → 400 `bad_path`.** |
| 4 | listing symlink has `target` | Listing shows `{"type":"symlink"}` with **no `target`**: the target is never disclosed. Client: every symlink is blocked (not openable). |
| 5 | MediaStore auto-save on API 29+ | **SAF `ACTION_CREATE_DOCUMENT` on every API level** (a user-approved destination). Bytes go to a private temp file first, and are written to the picked document only after the length matches. Failure or cancel deletes the document. |
| 6 | HTML relative assets don't load | **Workspace-local css and images load** through virtual origin `https://workspace.invalid/<dir>/` and `shouldInterceptRequest` → `GET /api/fs/file`, so the same server policy applies. Everything else gets an empty 403. JS, storage and file/content access are off. A CSP meta tag is added as a second layer. Links leave the app only on an explicit tap and only for http(s). |
| 7 | Markdown links unspecified | `LocalUriHandler` override: only http(s), only on tap, opened in an external browser. |
| 8 | §2.3 deletes `SessionFavoriteReorderTest` | **Keep that file's `duplicateRefsFromLinkedWindowsRenderOnceWithoutCrash`** (crash-fix test). Delete only its favorites cases. |
| 9 | keep `starOff` | Per the sol contract: switch `WorkspaceListScreen.kt:252` (the chevron) to an existing divider/meta token, **then** delete `starOff` along with `starOn`. |
| 10 | Files on a non-focused host | Client requests are **host-bound**: if the focused host is no longer the workspace's host, the request fails with `host_changed` instead of sending the path to another host. |

New error codes: `symlink_denied` (403), `hidden_denied` (403). All other codes, the JSON shape, auth, and Range behaviour are unchanged. The client scaffold that implements the client half of v1.1 is in `.team/nodes/workspace-file-manager/ui/`; see its README.

---

## 0. Locked decisions (leader ruling 2026-11-16)

| Item | Value |
|---|---|
| Server cut point | `d4f60a598`, the exact revision of prod PID 72125 (`fix/capture-n-on-track2`, track1 + capture -N). It does **not** contain zero-spawn P0/P1a/P2a or the server-side L2 dedupe. That is accepted. |
| Client cut point | `13b549e79`. It touches only `server/`, so its `app/` tree is identical to `59ebab9a3`, the source of APK `83dfe457`. |
| Remote branch name (both repos) | `workspace-file-manager`, with no `feat/`/`fix/` prefix |
| UI slot | The bottom nav keeps 3 slots. The **leftmost slot (old ★ 收藏, enum ordinal 0) becomes 文件**. Sessions and Settings are unchanged. |
| Favorites | Purged 100%: models, store, prefs file, star icons, long-press item, sort-by-starred, overlay star, tests. |
| Transport | **HTTP REST on :9900, no new WS frames.** Reasons: (1) WS frame codecs live in the published `core-protocol` artifact, so a new frame would force a corral-core Maven republish, while HTTP keeps the client change inside `:app`. (2) Downloads need Range, Content-Length and Content-Disposition, which HTTP gives natively. (3) There is precedent: `/upload` already uses the same Bearer auth. |

### 0.1 Local branch mechanics (one monorepo, two cut points)

A monorepo cannot hold two local branches with the same name, so:

| Local branch | Base | Push |
|---|---|---|
| `workspace-file-manager` (server work) | `d4f60a598` | `bash tools/mirror-pr-serve.sh workspace-file-manager` → corral-serve `workspace-file-manager` + PR |
| `workspace-file-manager-app` (client work) | `13b549e79` | `git push app workspace-file-manager-app:workspace-file-manager` then `gh pr create -R Florious95/corral-app --base main --head workspace-file-manager` (`app/main` is an ancestor of `13b549e79`, so the PR is valid) |

- ⚠️ `mirror-pr-serve.sh` ends with `git push --force -u origin main`. That force-pushes corral-serve `main` from **local `main`** (currently `f114a2335`). Leader must confirm that is wanted before running it. Otherwise push the filtered branch only.
- `server/` on the client branch (track2) is never built or deployed. The only server truth is local `workspace-file-manager`.
- Seat worktrees go under the project (`.team/nodes/wfm/tmp/serve`, `.team/nodes/wfm/tmp/app`), never `/tmp`.

---

## 1. Server API contract (agentmirrord, port 9900, same listener as `/ws` and `/upload`)

New file `internal/api/fsapi.go` (+ `fsapi_test.go`). It is registered in `Server.Handler()` next to `server.go:325-328`:

```go
mux.HandleFunc("GET /api/fs/list", s.handleFsList)
mux.HandleFunc("GET /api/fs/file", s.handleFsFile)   // Go 1.22 "GET" pattern also matches HEAD
```

Go is 1.26.5, so `os.Root` is available (it shipped in Go 1.24). The two endpoints are read-only. There are **no** write, rename or delete operations, no zip-a-folder, and no recursive search in v1.

### 1.1 Authentication (tester item 2)

- **Only** `Authorization: Bearer <pairing-token>`. It is parsed by the existing `uploadBearerToken(r)` (`internal/api/upload.go:123`) and validated by `s.tokenValidator.ValidateToken`, the same constant-time validator `/ws` and `/upload` use.
- **No query-param token, no cookie.** Reasons: tokens in URLs leak into logs, and Android `DownloadManager` is not used (see §3.6), so no header-less download client exists.
- **Auth runs first, before any parameter parsing or filesystem access.** An unauthenticated request can never distinguish 400/404/409, so there is no existence oracle.
- Failure: `401 {"code":"unauthorized","reason":"missing bearer token"|"invalid authorization header"|"invalid token"}` + `WWW-Authenticate: Bearer`. Reuse `writeUploadError`.

### 1.2 Query parameters (tester item 1)

| Param | Endpoints | Required | Rules |
|---|---|---|---|
| `workspace` | list, file | yes | Absolute host path, **byte-equal** to a `cwd` the server currently publishes in L1 (`s.currentSnapshot()` → `modelSnapshot.byCWD`, `listing.go:59-68`). This is an identifier, not authority: the client cannot name an arbitrary directory. Not in the snapshot → `404 workspace_not_found`. |
| `path` | list, file | list: no (absent/empty = workspace root); file: yes | Workspace-relative path in **canonical form**, see §1.3 |

- Each param may appear at most once. A duplicate (`path=a&path=b`) → `400 bad_request`, which rules out parser-differential attacks. Unknown params are ignored.
- There is no `depth` param. Listing is always one level, and the client walks the tree lazily. A recursive tree dump is unbounded on real repos (`node_modules`, `.git`) and is not needed for navigation.
- The client builds the query with OkHttp `HttpUrl.Builder.addQueryParameter` (UTF-8 percent-encoding). The server reads `r.URL.Query()`.

### 1.3 Sandbox: zero escape outside the workspace (security boundary)

Two layers. Both must pass.

**Layer A: lexical validation of `path` (reject, never clean silently).** `400 bad_path` if any of these hold:
- not valid UTF-8, contains NUL, or longer than 4096 bytes;
- starts with `/`;
- split on `/`, any segment is `""`, `.` or `..`. This rejects `//`, a trailing `/`, a leading `./`, and every `..`;
- `!filepath.IsLocal(path)` (redundant guard).

Backslash is **not** rejected. On darwin/Linux it is an ordinary filename byte, and APFS allows it in names.

**Layer B: kernel-level containment.** `root, err := os.OpenRoot(workspace)`, then every access goes through `root.OpenFile` / `root.Stat` / `root.Lstat`, and `root` is closed per request.
- `os.Root` resolves component by component (openat-style). It refuses any symlink, absolute or relative, whose resolution leaves the root, and this holds under TOCTOU races, for example a directory swapped for a symlink mid-request. That kind of escape → `403 outside_workspace`.
- Symlinks that resolve **inside** the workspace are followed normally.
- **Hardlinks are not defendable** at this layer. A hardlink inside the workspace is just a regular file there. This is documented and accepted.

**FIFO / device DoS guard.** Open with `os.O_RDONLY|syscall.O_NONBLOCK`, then `f.Stat()` on the *opened* fd:
- `/file` requires `Mode().IsRegular()`, else `409 not_a_file`;
- `/list` requires `IsDir()`, else `409 not_a_directory`.

A FIFO therefore never blocks a handler. O_NONBLOCK has no effect on regular-file reads.

**Threat model, stated so nobody over-engineers it.** A paired client already holds a full shell through tmux input. These endpoints do not raise that privilege. The sandbox exists to (1) make unauthenticated access impossible and (2) keep the contract "this workspace only" exact. **No deny-lists** for `.env`, `.git` or similar. Dotfiles are hidden client-side by default (§3.3).

**Resource bounds.**
- One shared semaphore `fsSlots` of 8 covers both endpoints. When full → `429 busy` + `Retry-After: 1`.
- There is no per-request write deadline, so large downloads on slow cellular must not be cut. This matches the server, which sets no `WriteTimeout`.
- No background goroutines, no polling, no caching, and **no `os/exec`**, so it is zero-spawn by construction. That is machine-checked in §5.

### 1.4 `GET /api/fs/list`: response schema (tester item 3)

`200`, `Content-Type: application/json; charset=utf-8`, `Cache-Control: private, no-store`

```json
{
  "workspace": "/Users/alauda/proj",
  "path": "app/src",
  "entries": [
    {"name": "main",      "type": "dir",     "size": 0,    "mtime_ms": 1794861927360},
    {"name": "README.md", "type": "file",    "size": 1234, "mtime_ms": 1794861927360, "preview": "markdown"},
    {"name": "docs",      "type": "symlink", "target": "dir",     "size": 0,    "mtime_ms": 1794861927360},
    {"name": "notes.txt", "type": "symlink", "target": "file",    "size": 88,   "mtime_ms": 1794861927360, "preview": "text"},
    {"name": "etc",       "type": "symlink", "target": "outside", "size": 0,    "mtime_ms": 1794861927360},
    {"name": "gone",      "type": "symlink", "target": "broken",  "size": 0,    "mtime_ms": 1794861927360},
    {"name": "sock",      "type": "other",   "size": 0,    "mtime_ms": 1794861927360}
  ],
  "total": 7,
  "truncated": false
}
```

| Field | Rules |
|---|---|
| `workspace`, `path` | Echo of the request. `path` is `""` at the root. |
| `entries[].name` | Raw entry name, unique within the directory. Never contains `/`. APFS guarantees UTF-8 names. On Linux a non-UTF-8 name gets U+FFFD from `encoding/json` and will 404 on access. That is accepted and documented. |
| `type` | `dir` \| `file` \| `symlink` \| `other` (fifo, socket, device). Comes from `Lstat` (the dirent type). |
| `target` | Only when `type=symlink`. Comes from `root.Stat`, which follows the link inside the root: `dir` \| `file` \| `other` when it resolves inside; `broken` when `errors.Is(err, fs.ErrNotExist)`; `outside` for any other resolution error (the escape case). |
| `size` | Bytes. For `file`, or `symlink`→`file`, it is the target's size. Otherwise `0`. |
| `mtime_ms` | Unix epoch milliseconds, taken from the symlink target when it resolves, else from the entry itself. |
| `preview` | Only for `file` or `symlink`→`file`. A pure **extension** hint (lower-cased), so listing never reads file contents: `md`,`markdown` → `markdown`; `html`,`htm` → `html`; known-binary set (`png jpg jpeg gif webp heic ico bmp tiff pdf zip gz tgz bz2 xz 7z rar tar jar apk aab dex so dylib a o class wasm exe dll bin dmg iso mp3 mp4 m4a mov avi mkv wav flac ogg ttf otf woff woff2 sqlite db`) → `none`; everything else, including no extension → `text`. The client still sniffs bytes (§3.4). |
| ordering | Server sorts by `name` (byte order) **before** truncating, so truncation is deterministic. The client re-sorts for display. |
| `total` / `truncated` | At most **5000** entries are returned. `total` is the real count. |

Errors: `409 not_a_directory` (the path is a file, fifo, etc.), `404 not_found`, `403 outside_workspace`, `403 permission_denied` (EACCES).

### 1.5 `GET|HEAD /api/fs/file`: bytes for both preview and download (tester item 4)

One endpoint serves both preview and download. The client decides how to render. The daemon **never** serves HTML inline.

Response headers, set before `http.ServeContent(w, r, name, mtime, f)`:

```
Content-Type: application/octet-stream
Content-Disposition: <mime.FormatMediaType("attachment", {"filename": name})>   // stdlib emits RFC 2231 filename*=utf-8''… for non-ASCII
X-Content-Type-Options: nosniff
Content-Security-Policy: sandbox; default-src 'none'
Cache-Control: private, no-store
```

- **Encoding.** The body is the file's raw bytes, never transcoded and never `Content-Encoding`-compressed, so Range and Content-Length stay exact. Text decoding happens on the client (UTF-8, §3.4).
- **Length and streaming.** `ServeContent` always sets `Content-Length`, `Accept-Ranges: bytes` and `Last-Modified`. The response is streamed from the fd with no full-file buffering, so there is no size cap.
- **Range.** A single range gets `206 Partial Content` + `Content-Range: bytes a-b/total`. Multi-range gets `multipart/byteranges` (stdlib default; the client never sends it). An unsatisfiable range gets `416` + `Content-Range: bytes */total` with stdlib's plain-text body.
  - ⚠️ A Range request on a **0-byte file always returns 416** (stdlib). The client must not request a preview when `size == 0`, and must treat a 416 as empty.
- **Preview** = `Range: bytes=0-1048575` (1 MiB). It is truncated when `206` and the total in `Content-Range` exceeds 1048576.
- **Download** = a plain GET, no Range. Resume through Range is supported server-side for free, but it is **not used in v1**.
- `If-Modified-Since` / `If-Range` are handled by stdlib. The client always sends `Cache-Control: no-store` semantics, so in practice they are not used.

Errors: `409 not_a_file` (directory/fifo/socket/device), `404 not_found`, `403 outside_workspace`, `403 permission_denied`.

### 1.6 Error model (all endpoints)

The body is exactly the shape `/upload` already uses, `{"code":"<code>","reason":"<fixed human text>"}`, with `Content-Type: application/json`. `reason` **never** echoes the request path, workspace or token.

| HTTP | `code` | When |
|---|---|---|
| 400 | `bad_request` | missing required param, or duplicated param |
| 400 | `bad_path` | §1.3 Layer A failure |
| 401 | `unauthorized` | §1.1 (always checked first) |
| 403 | `outside_workspace` | `os.Root` refused the resolution (symlink escape) |
| 403 | `permission_denied` | EACCES/EPERM |
| 404 | `workspace_not_found` | `workspace` not in the current L1 snapshot. This includes "daemon just started and has not scanned yet": the client shows retry. |
| 404 | `not_found` | ENOENT |
| 405 | (stdlib plain text) | non-GET/HEAD. Comes from the mux method pattern, with an `Allow` header. |
| 409 | `not_a_directory` / `not_a_file` | type mismatch (§1.3 FIFO guard) |
| 416 | (stdlib plain text) | `/file` with an unsatisfiable Range |
| 429 | `busy` | `fsSlots` full. Carries `Retry-After: 1`. |
| 500 | `io_error` | anything else |

### 1.7 Server tester attack vectors (all must hold with `go test -count=1`)

1. No/garbled/duplicate `Authorization` header → 401 for **every** combination of otherwise-invalid params (auth runs first).
2. `path` = `..`, `../x`, `a/../../x`, `./a`, `a//b`, `a/`, `/etc/passwd`, `%2e%2e/x` (decodes to `../x`), `a%00b`, a 4097-byte path, invalid UTF-8 → 400 `bad_path`.
3. Symlink inside → `/etc` (absolute) and → `../../..` (relative), as both a file and a directory: list shows `target:"outside"`, and list/file through it → 403 `outside_workspace`.
4. Symlink chain `a→b→c` where `c` is outside → 403. Symlink inside→inside → followed, 200.
5. Race: replace a subdirectory with an outside symlink between requests and during a long download → never serves outside bytes.
6. `workspace` = `/`, `/etc`, a parent of a real workspace, a real workspace + `/`, a real workspace with different Unicode normalisation → 404 `workspace_not_found`.
7. FIFO inside the workspace: `/file` → 409 within 100 ms (no hang). `/list` on a FIFO → 409.
8. A directory passed to `/file` → 409 `not_a_file`. A file passed to `/list` → 409 `not_a_directory`.
9. Range: `bytes=0-0` → 206/1 byte; `bytes=0-1048575` on a 3 MiB file → 206 + `Content-Range: bytes 0-1048575/3145728`; `bytes=9999999-` → 416; any Range on an empty file → 416.
10. `Content-Disposition` for `报告 "v2".md` round-trips through `mime.ParseMediaType`. Response headers never contain the token.
11. 9 concurrent slow downloads → the 9th gets 429 `busy`.
12. 5001-entry directory → `total:5001`, `truncated:true`, 5000 name-sorted entries.
13. POST/PUT/DELETE → 405.

---

## 2. Favorites removal (client, commit C1, pure deletion)

The user's ruling: 100% purge, no residue. `PinnedWorkspaceStore` (L1 workspace pinning, prefs `workspace_pins`) is **not** Favorites and stays. If the user also means pins, that is a separate ruling.

### 2.1 Files to delete

`workspace/FavoriteRecord.kt`, `workspace/FavoriteStore.kt`, `workspace/FavoriteBook.kt`, `workspace/FavoriteList.kt`, `ui/screens/FavoritesScreen.kt`.

### 2.2 Edits

| File | Change |
|---|---|
| `MainActivity.kt:42,153` | Drop `SharedPreferencesFavoriteStore`. **Add the one-shot purge** `deleteSharedPreferences("favorites")`. It is idempotent and is the only line in the tree still allowed to say `favorites` (see §5 grep). |
| `workspace/WorkspaceViewModel.kt` | Remove the ctor param `:159`, `favoriteBook :163`, `_favorites/favorites :180-183`, both `toggleFavorite :549,:568`, and the whole fetch machinery `:688-836` (`FavoriteFetchStats`, queue/in-flight, `favoriteLiveGen`, `enter/leave/cancel/check/pumpFavorites`, `onFavoriteWorkspaceFetched`, `favoriteRows`, `liveForFavorites`). ⚠️ **L2-slot coupling**: delete only the `favoriteFetchInFlight` branches in `favoriteGeneration :234`, `enterLevel2 :355`, `leaveLevel2 :407`, `checkLevel2Quiet :421`, `:492`, `enterSessionLive :652`, `:860`, READY re-subscribe `:932-935` and `applyLevel2 :1029-1037`. The Sessions-L2 / session-live path through each function must stay byte-for-byte the same in behaviour. Also delete the auto-unfavorite in `closeSession :542-545` and the favorites-first lookup in `resolveWorkspaceForSession :677`. |
| `ThreePane.kt` | Enum `:85` `Favorites("收藏","★","bottom-tab-favorites")` → `Files("文件", <folder glyph>, "bottom-tab-files")` **at the same ordinal 0**, so the restored `KEY_HOME_PANE` ordinal still means "leftmost slot". Fix the mappings `:91,97`. The pager branch `:239-244` renders `FilesPane` (§3). Delete `FavoritesPane :293-353`. |
| `ui/model/Models.kt` | `:110` `NavTab { Favorites, Sessions, Settings }` → `{ Files, Sessions, Settings }`. Delete `SessionItem.starred :63`. |
| `ui/components/AppBottomNav.kt` | Tab lists `:80,:201`, plus glyph/label/tag `:305,:311,:317`. Both the liquid-glass capsule and `RuledBottomNav`. |
| `ui/components/SessionActionBottomSheet.kt` | Delete option 1 "收藏/取消收藏" `:154-172` and `ActionStarIcon :394`. "关闭会话" remains the only action. |
| `ui/components/SessionRow.kt:75-76,171` | Drop `onToggleFavorite` / `unfavoriteOnly`. `allowClose` loses the `!unfavoriteOnly &&` term. |
| `ui/screens/SessionListScreen.kt` | Drop `onToggleStar :132,229,778,805`. **`:787` becomes `sessions.distinctBy { it.id }`. KEEP `distinctBy`**: it is the 83dfe457 crash fix (linked-window duplicate keys). |
| `ui/components/SessionSwitchSheet.kt :78,198,244,280` + `ui/components/CommonUi.kt:332-352` | Remove `onToggleStar`. Delete `StarButton`. |
| `workspace/L2SessionList.kt:50-68,79` | Drop `favorited`/`onToggleFavorite`/`L2FavoriteStar`. |
| `workspace/DesignListMapping.kt:69,81` | Drop the `starred` param. Delete `FavoriteRow.toSessionItem()`. |
| `workspace/WorkspaceScreen.kt:116,227-240` | Drop the favorites collection and the starred set. |
| `AgentMirrorApp.kt:151-152,218,237-245` | Drop the collections. **Remove `overlayFavorites` from the `enterSessionLive` DisposableEffect keys and keep the other keys.** Drop the 3 params to `SessionRoute`. |
| `session/SessionRoute.kt:102-105,277,311-314` | Drop the params and the provider fallback `?: favoriteRows…provider`. |
| `session/SessionScreen.kt:119-124,181-184,405,596-597` | Drop the imports, params, overlay star state and toggle. |
| `ui/theme/DesignTokens.kt`, `ModernistThemeSuite.kt` | Delete `starOn`. **Keep `starOff`**: `WorkspaceListScreen.kt:252` uses it for the "›" chevron. |
| Comment-only mentions | `MainNavState.kt:63`, `perf/PerfTrace.kt:306,369`, `perf/PackageDoc.kt:23`, `workspace/PackageDoc.kt:25`, `pairing/HostDirectory.kt:110`, `workspace/L2Models.kt:71,101,103,131`, `DesignTokens.kt:44,141`: reword. |

### 2.3 Tests

- **Delete:** `FavoriteIdentityTest`, `TestFavorite`, `FavoriteToggleClickTest`, `FavRowParityTest`, `FavoriteLongPress`, `SessionFavoriteReorderTest`.
- **Rewrite for `Files`:** `TestThreePane`, `BottomTabsTest`, `TabScrollTest`.
- **Mechanical update**, removing `starred=` and favorites params: the ~25 incidental tests listed in the mapping, including `WorkspaceSessionRecoveryTest`, `SessionLiveSubscribeTest`, `WorkspaceCloseSessionTest` and `SessionActionBottomSheetTest`.
- **New:** a test asserting the `favorites` prefs file is gone after `MainActivity` init.

Out of scope unless leader says otherwise: `web/` client, and the `emulator-manual-test` skill text, which still lists 收藏 in its flow. Leader owns skill edits.

---

## 3. Android Files tab (client, commits C2–C4)

### 3.1 Files (kept few)

```
files/FsApi.kt          DTOs (@Serializable FsListing/FsEntry/FsError) + OkHttp calls list()/preview()/download()
files/FilesViewModel.kt workspace + path stack, LRU listing cache, filter/sort/hidden, preview & download state
files/FilesPane.kt      tab root: workspace picker ⇄ browser ⇄ preview; breadcrumbs; list rows; sheets
files/FilePreview.kt    TextPreview / MarkdownPreview / HtmlPreview / BinaryCard
files/FileSaver.kt      MediaStore (API 29+) / SAF CreateDocument (API 26–28)
res/xml/file_paths.xml  (no change: downloads go to public Downloads, not FileProvider cache)
```

**HTTP client.** Copy the exact construction from `conversation/SessionExport.kt:28-38`:
- `TsnetDial.socketFactoryFor(TsnetWire.state, host)`
- no redirects, `Proxy.NO_PROXY`, zero-idle connection pool
- base = `ServiceWire.uploadBaseUrl` (`ServiceWire.kt:173`); token = `ServiceWire.currentConfig()?.token`
- header `Authorization: Bearer <token>`

Timeouts:

| Call | connect | read | call |
|---|---|---|---|
| list | 10 s | 15 s | 20 s |
| preview | 10 s | 20 s | 30 s |
| download | 10 s | 30 s idle | none |

### 3.2 Workspace context and the "直接呈现该工作区" rule

- The Files tab owns `filesWorkspace: (hostKey, cwd)?` plus its own path stack.
- **On tab entry:** if the Sessions tab currently has `MainNavState.selectedWorkspaceCwd != null` and it differs from `filesWorkspace`, Files switches to that workspace at its root. If `filesWorkspace` is still null, Files shows the **workspace picker**: it reuses `WorkspaceListScreen` (same rows, pinned first) in pick mode, so 文件 has the same L1 directory as 会话.
- Tapping the breadcrumb root chip (`<workspace name> ▾`) returns to the picker to switch workspace.
- **Multi-host:** picking a workspace on a non-focused host calls `focusSavedHost` first, as `WorkspaceScreen.kt:306-309` does. Requests go to the focused host's base. A host offline gives a "主机离线" state with retry.
- Back stack inside the tab: preview → current dir → parent dirs → picker. The handler is wired into `MainNavState` back handling (`:136-159`) and is active **only while `homePane == Files`**.
- `filesWorkspace` and path are saved in the same saved-state bundle as `KEY_HOME_PANE`.

### 3.3 Browser layout

```
┌──────────────────────────────────────────┐
│ [远程Agent安卓 ▾] › app › src › main      │  breadcrumbs: LazyRow chips, auto-scroll to end;
│                                          │  tap chip = pop to level; long-press = copy abs path
│ 🔍 筛选当前目录…            ⇅ 名称  ◐ 隐藏 │  filter (local, case-insensitive substring),
├──────────────────────────────────────────┤  sort menu, show-hidden toggle
│ 📁 java                               ›  │
│ 📁 res                                ›  │  dirs always first, then by the chosen key
│ 📝 README.md          1.2 KB · 3 分钟前   │
│ 🌐 index.html         8.4 KB · 昨天       │
│ 📄 build.gradle.kts   6.1 KB · 2 天前     │
│ ↗ etc → 工作区外（已拦截）                 │  symlink target=outside|broken: greyed, not tappable
└──────────────────────────────────────────┘
          [ 文件 ]   [ 会话 ]   [ 设置 ]        ← bottom nav, slot 0 = old 收藏
```

- **Sort:** 名称 / 修改时间 / 大小, ascending or descending, directories always first. The sort key and the show-hidden toggle persist in prefs file `files_prefs`. Dotfiles are hidden by default.
- **Search (v1)** = a filter over the current directory listing, done locally with no request. Recursive workspace search is deferred to v2 (it needs a bounded server walk).
- **Row tap:** `dir` or `symlink→dir` pushes the path; a file opens Preview (§3.4).
- **Row long-press** opens a bottom sheet:
  - **下载**
  - **复制主机路径**: absolute `cwd/path`, which is the most useful thing to paste into an agent's terminal
  - **复制相对路径**
- `truncated:true` shows a footer: "仅显示前 5000 项（共 N 项）".
- Error states map from `code`:
  - `workspace_not_found` → "该工作区已不在线（此目录下已无 Agent）" + 返回工作区列表
  - `outside_workspace` → "链接指向工作区外，已拦截"
  - `unauthorized` → "配对失效，请重新配对"
  - `busy` / network → 重试
  - `permission_denied` → "无权限读取"

### 3.4 Preview components (full-screen layer inside the Files page)

The top bar shows the file name, then **下载**, **复制主机路径**, and an overflow menu (`以文本方式查看` for md/html, `换行/不换行` for text).

Fetch rules:
- `size == 0` → "空文件", no request. Treat a 416 the same way.
- `preview == "none"` → BinaryCard (icon, size, mtime, 下载). No request.
- Otherwise `GET /api/fs/file` with `Range: bytes=0-1048575`. If truncated, show a banner "仅预览前 1 MiB（共 X MB）· 下载完整文件".

Decode, all on `Dispatchers.Default`:
1. **Sniff:** a NUL in the first 8 KiB → BinaryCard.
2. Strip the UTF-8 BOM, and drop a trailing *incomplete* multibyte sequence (≤3 bytes) left by the 1 MiB cut.
3. `decodeToString()` (malformed bytes → U+FFFD).
4. Strip `\r` before `\n`.

Renderers:

| Kind | Renderer |
|---|---|
| **Text** | `LazyColumn` of lines with a line-number gutter, monospace. **One line per item, never one giant `Text`**: Compose text layout of 10k+ lines janks. Wrap on by default; no-wrap adds a shared horizontal scroll. Long-press a line → copy that line; top-bar overflow → 复制全部. |
| **Markdown** | **Reuse** the hand-rolled parser `conversation/MarkdownText.kt` (`parseMarkdown :154`, `MdBlock :17`, `CodeBlock :395/:422` with copy, `MarkdownTable.kt:81`). Add a lazy variant: `parseMarkdown` off-main → `LazyColumn(items = blocks)` → the existing per-block renderer, so a big README does not compose as one Column. Palette from the current theme (`ConversationPalette` / `LocalConversationLook`, as `MessageBodyContent.kt` does). No new dependency. |
| **HTML** | Platform `WebView` via `AndroidView`, no dependency. Settings: `javaScriptEnabled=false`, `allowFileAccess=false`, `allowContentAccess=false`, `blockNetworkLoads=true`, `blockNetworkImage=true`, `domStorageEnabled=false`. Load with `loadDataWithBaseURL(null, html, "text/html", "utf-8", null)`. `shouldInterceptRequest` → empty response for everything. `shouldOverrideUrlLoading` → block; `http(s)` links are offered via `ACTION_VIEW` to an external browser. Relative images and CSS do not load in v1 (documented). The WebView is created **only** when an HTML preview opens and is destroyed on dispose; it is never pre-warmed. |
| **BinaryCard** | name, size, mtime, 下载 button |

While a preview is open, the pager gets `userScrollEnabled = false` (`ThreePane.kt:232`), so WebView and no-wrap horizontal gestures never flip tabs.

### 3.5 Download workflow

Why not `DownloadManager`: it runs in the system process and cannot route through the app's **in-process tsnet** socket factory. On the user's real path (cellular + Guangzhou relay through tsnet) it would simply fail. So every download is done in-app:
- **API 29+ (one tap, no permission):** insert into `MediaStore.Downloads` with `RELATIVE_PATH = "Download/Corral/"` and `IS_PENDING = 1`. Stream `/api/fs/file` into `openOutputStream(uri)` with a 64 KiB buffer, then set `IS_PENDING = 0`. Name collisions are auto-suffixed by MediaStore.
- **API 26–28 (minSdk 26):** `ActivityResultContracts.CreateDocument("*/*")` pre-filled with the name, then stream into the returned URI. No storage permission is requested on any API level.
- **State:** an app-scoped `FileSaver` (an application `CoroutineScope`, not the screen's), so leaving the preview or tab does not kill the download. Progress is `bytes / Content-Length`, shown as a thin bar under the preview top bar and on the list row. 取消 cancels the call.
- **Outcome:** on failure or cancel the pending MediaStore row (or SAF doc) is deleted, so no partial files are left. On success a snackbar "已保存到 下载/Corral/<name>" offers 打开, which is `ACTION_VIEW` on the content URI with `FLAG_GRANT_READ_URI_PERMISSION`.
- **Size:** no cap. If `size > 200 MiB` on a metered network, a one-line confirm dialog appears first.
- **Not in v1:** resume through Range, and folder download.

### 3.6 Smoothness guardrails (my role; each is checkable)

1. **Switching to or from 文件 never touches the WS.** No unsubscribe, no L2 slot change, no reconnect. `beyondViewportPageCount = 0` already means the Files page composes and fetches nothing until it is shown.
2. **Instant back-navigation:** a per-workspace LRU cache of 64 directory listings, stale-while-revalidate. A cached directory renders in the first frame and refreshes in the background. A skeleton appears only when there is no cache. Pull-to-refresh forces a fetch.
3. **Stable keys:** `LazyColumn` key = `entry.name`, plus a defensive `distinctBy { it.name }`. This costs nothing, and the 83dfe457 crash was exactly a duplicate-key `LazyColumn`.
4. **Off-main work:** JSON decode, sort and filter, UTF-8 decode, line split and markdown parse run on `Dispatchers.Default`. Only display lists reach composition.
5. **Cancel on navigate:** each directory or preview request is a `Job`. Navigating away cancels it (`Call.cancel()`), so rapid tapping on a slow cellular link never queues stale requests.
6. **Server is request-driven only:** zero spawn, zero goroutines at idle, zero polling, so idle CPU is unchanged.

---

## 4. Commit plan (one fix per commit; each verified before the next)

| # | Branch | Commit | Gate |
|---|---|---|---|
| S1 | `workspace-file-manager` | `feat(serve): read-only workspace files API (list + file) sandboxed by os.Root` | §1.7 all green with `go test -count=1 ./internal/api/...`; `go vet`; §5 server checks |
| C1 | `workspace-file-manager-app` | `refactor(app): remove favorites entirely` | `./gradlew testDebugUnitTest --rerun-tasks` green; §5 grep = exactly 1 hit; **perf**: `sh tools/perfbase/envcheck.sh --gate` then the CONTRACT same-batch A/B/A/B on session open, B/A ≤ 1.10 (C1 rewires the L2 slot and `enterSessionLive` keys, so this is the commit that could regress 秒开). Emulator: open a session from L2 and from the overlay switcher → no blank screen. |
| C2 | same | `feat(app): Files tab replaces the favorites slot` (picker, browser, breadcrumbs, filter, sort, hidden) | unit tests; emulator screenshots |
| C3 | same | `feat(app): text / markdown / html file preview` | unit tests (decode edge cases: BOM, cut multibyte, NUL sniff, CRLF); emulator screenshots of all 3 |
| C4 | same | `feat(app): download workspace files to Downloads/Corral` | emulator: file visible in system Files app `Download/Corral`; cancel leaves no partial file |

PR discipline (CLAUDE.md): push the branch and open the PR right after each seal, before review. After land, push main so the PR shows as merged.

---

## 5. Machine-checkable acceptance

**Server**
- `grep -n '"os/exec"' internal/api/fsapi.go` → empty (zero-spawn by construction).
- `go test -count=1 ./internal/api/ -run 'Fs'` → all §1.7 vectors pass.
- **Live check on the swapped prod daemon** (leader). `$T` is injected from the env and never echoed.
  - `curl -s -o /dev/null -w '%{http_code}' 'http://127.0.0.1:9900/api/fs/list?workspace=<L1 cwd>'` → `401`
  - same with `-H "Authorization: Bearer $T"` → `200`
  - `…&path=..` → `400`
  - `lsof -nP -iTCP:9900 -sTCP:LISTEN` shows the new PID

**Client**
- `grep -rniE 'favorit|收藏|starred|StarButton|starOn|bottom-tab-favorites' app/src` → **exactly 1 hit**, the `deleteSharedPreferences("favorites")` purge line.
- Emulator, seen with my own eyes (`emulator-manual-test`), screenshots in `.team/evidence/wfm/`:
  1. Bottom nav slot 0 = 文件. No ★ anywhere: L2 rows, the long-press sheet (only 关闭会话) and the overlay switcher.
  2. 文件 → the workspace picker, or straight into the workspace already selected in Sessions.
  3. Navigate 3 levels, use the breadcrumbs to jump back, use system back to pop.
  4. Preview `.txt` (≥10k lines, smooth scroll), `.md` (headings, table, code block with copy), `.html` (rendered, no network).
  5. An outside symlink is greyed and blocked.
  6. Download → present in `Download/Corral`, and 打开 works.
- Perf: the C1 A/B above, plus the final user real-device judgement "秒开无空白" (092 §11). The Files tab must not change it.

**Delivery (leader)**
- **Hot-swap:** follow the same runtime-swap procedure used for PID 72125. Prod runs from `~/Library/Application Support/com.corral.native.dev/runtime/<hash>/agentmirrord`, and earlier swaps required the runtime re-seal step (see `.team/nodes/claude-registry-bundle/DELIVERY.md`). Back up the current binary first. Do not just overwrite the file.
- APK built from `workspace-file-manager-app`, md5 recorded, uploaded to 115 `/Corral`, local copy in `~/Downloads`.
