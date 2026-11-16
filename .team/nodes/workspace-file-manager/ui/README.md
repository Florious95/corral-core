# Files tab scaffold (wfm.v1.1). Ready to adopt after C1.

Package `dev.agentmirror.app.files`. Self-check against the client parent `13b549e79`, in a private worktree:
- `./gradlew :app:compileDebugKotlin --offline` → exit 0
- `./gradlew :app:testDebugUnitTest --tests 'dev.agentmirror.app.files.*' --rerun --offline` → exit 0, `FsDecodeTest` 6/6 (uncached)

Logs: `../tmp/wfm-scaffold-compile.log`, `../tmp/wfm-scaffold-test.log`.

| File | Contents |
|---|---|
| `FsApi.kt` | DTOs (match `server-candidate.patch` JSON tags). `list` / `preview` (Range 0–1 MiB) / `download` / `readBlocking` (HTML assets). Bearer header only. Host-bound: `host_changed` if focus moved. Coroutine cancel → `Call.cancel()`. Pure helpers: `looksBinary`, `decodePreview`, `completeUtf8End`, `humanSize`, `relativeTime`. |
| `FilesViewModel.kt` | Plain class like `WorkspaceViewModel`: `(host, workspace)` location, segment stack, 64-dir LRU with stale-while-revalidate, generation guard against late responses, off-main filter/sort (dirs first, `distinctBy{name}`), preview state, error-code → text. |
| `FileManagerScreen.kt` | Tab root: picker (reuses `WorkspaceListScreen`) ⇄ browser (header, breadcrumbs, filter, sort, pull-to-refresh, rows with long-press menu 下载/复制主机路径/复制相对路径, download strip) ⇄ preview layer. Tab-scoped `BackHandler`. SAF launcher; the pending target survives recreation. |
| `FilePreviewSheet.kt` | Text: lazy per-line, gutter, wrap/no-wrap with stable monospace width, long-press copies a line. Markdown: native `parseMarkdown` blocks rendered lazily; links http(s) only. HTML: WebView with JS/storage/file/content off and every request intercepted. Only workspace-local css/images are served from virtual origin `https://workspace.invalid/`, through `FsApi`, so the server policy applies. CSP meta goes in as a second layer. External links open only on a tapped http(s) link. |
| `FileDownloadHelper.kt` | SAF `CreateDocumentFor` contract. App-scoped `FileDownloads`: host → private temp → picked document only after the length matches. Failure or cancel deletes the document (`DocumentsContract.deleteDocument`). `cleanStale()` runs at startup. No DownloadManager. |
| `FsDecodeTest.kt` | goes to `app/src/test/kotlin/dev/agentmirror/app/files/` |

## Adoption steps (after C1 lands)

1. Copy `*.kt`, except the test, into `app/src/main/java/dev/agentmirror/app/files/`. Copy the test as above.
2. In `conversation/MarkdownText.kt:354`, change `private fun MarkdownBlock(` to `internal fun MarkdownBlock(`. This is the only edit to existing code that the scaffold needs.
3. `MainActivity.onCreate`:
   ```kotlin
   FileDownloads.cleanStale(this)
   filesViewModel = FilesViewModel(getSharedPreferences(FilesViewModel.PREFS, MODE_PRIVATE))
   ```
   Pass it down to `ThreePaneHome` the same way `workspaceViewModel` is passed.
4. `ThreePane.kt`:
   - Enum slot 0 becomes `Files("文件", "▤", "bottom-tab-files")`. This is the same ordinal, so `KEY_HOME_PANE` still means "leftmost".
   - Add `var pagerSwipe by remember { mutableStateOf(true) }` and pass `userScrollEnabled = pagerSwipe` to the `HorizontalPager`.
   - Pager branch:
   ```kotlin
   ThreePane.Files -> {
       val active = navState.homePane == ThreePane.Files && navState.activeSession == null
       LaunchedEffect(active) {
           if (active) filesViewModel.followSessions(ServiceWire.focusedHost.value, navState.selectedWorkspaceCwd)
       }
       FileManagerScreen(
           vm = filesViewModel,
           workspaces = l1WorkspaceItems,   // see step 5
           isActive = active,
           onPickWorkspace = { item ->
               if (item.hostId.isNotEmpty() && item.hostId != ServiceWire.focusedHost.value) focusSavedHost(item.hostId, context)
               filesViewModel.openWorkspace(FilesLoc(item.hostId, item.path))
           },
           onPreviewOpenChange = { open -> pagerSwipe = !open },
       )
   }
   ```
5. `l1WorkspaceItems`: the merged, pinned-first `List<WorkspaceItem>` that `WorkspaceScreen.kt:120-130,286-299` builds inline. Extract that block into one `@Composable internal fun rememberL1WorkspaceItems(viewModel): List<WorkspaceItem>` and call it from both places. ⛔ Do not copy it.
6. `AppBottomNav.kt`: `NavTab.Files`, label 文件, tag `bottom-tab-files`, for both the capsule and `RuledBottomNav`.

## Notes for the reviewer / tester

- **Late responses:** each directory or preview load bumps a generation. Responses from a departed location are dropped, and the in-flight call is cancelled.
- **No background work:** no timers, polling, WS or L2. The tab composes only when shown (`beyondViewportPageCount = 0`).
- **Bounded resources:** listing ≤ 5000 entries (server), preview ≤ 1 MiB, assets ≤ 4 MiB each, cache 64 directories, download buffer 64 KiB. Only one WebView, created on HTML preview open and destroyed on close.
- **Credentials:** the token appears only in the `Authorization` header inside `FsApi`. Never in URLs, the WebView, logs or intents.
- **Download integrity:** a partial file can never pose as complete. The picked document is written only after the byte count matches `Content-Length`, and it is deleted on failure or cancel. Process death leaves at most the empty document the picker created, never a truncated file under the real name.
