# M2/M3 offline public implementation seams

This documents **implemented production-source APIs**, not new wire, independent acceptance, or live network availability. Leader restricted this stage to offline components/reducers/actions. Real server HostFacade routes and authenticated Android/Tauri owner integration remain M4/M5. Nothing here changes the existing Core pins, legacy `Client`, Pi/Grok reducers or ServiceWire.

Inputs remain `server/docs/blueprints/CURSOR-GUI-CLIENT-SPEC.md` (including CR-01) and the frozen 1.1 schemas. Independent tests must not be copied into the Developer tree.

## Android

Package: `dev.agentmirror.app.conversation.surface`.

- `object SurfaceCodec`
  - `PROFILE: String = "corral_common_v1_1"`
  - `decodeCard(source: String, expectedSession: SurfaceId? = null, expectedLocator: Hex64? = null, expectedRevision: Hex64? = null): SurfaceCard`
  - `decodeWindow(source: String): SurfaceWindow`
  - `decodeEvent(source: String): SurfaceEvent`
  - `validateAnswers(questions: List<SurfaceQuestion>, answers: List<QuestionAnswer>): Unit`
  - Invalid input throws content-free `SurfaceProtocolException`, not an invented server fallback/card.
- `Hex64(value: String): Comparable<Hex64>`; `.next(): Hex64` refuses uint64 overflow. No signed numeric narrowing. `SurfaceId(value)` is a canonical v4 UUID. Keys are `SessionKey(hostId, sessionId)`, `StreamKey(session, streamId)`, `ItemKey(stream, locator)`, `CardKey(stream, cardId)`.
- Seven sealed `SurfaceCard` variants: `ThinkingCard`, `ToolExecutionCard`, `FileDiffCard`, `QuestionnaireCard`, `ApprovalDialog`, `FallbackRawCard`, `ArtifactCard`. All have `header: CardHeader` and their own typed `body`; property definitions are in `SurfaceModels.kt`. These internal presentation models are **not direct wire serialization DTOs**.
- `SurfaceStore(key: StreamKey, persist: (SurfaceSnapshot) -> Unit, maxItems: Int = 1000, maxBytes: Int = 8388608)`
  - `.snapshot`, `.applyWindow(page): SurfaceApplyResult`, `.applyEvent(event): SurfaceApplyResult`, `.restore(checkpoint)`.
  - `.anchor: Hex64?`, `.protectedLocators: Set<Hex64>` preserve the active neighborhood/operations during eviction.
  - `SurfaceApplyResult` has `snapshot`, `ackSeq`, `appended`, `awaitingSeq`. The commit port must atomically persist **content/tombstones + contiguous cursor**, or throw; no successful return/ack after failure. An injected in-memory test port proves ordering only, not durable filesystem storage.
- `ViewportReducer.reduce(SurfaceViewport, ViewportEvent): ViewportEffect`. Effects expose `scrollToTail` / `restoreAnchor`; actual layout scheduling/anchor compensation belongs to the owner screen. Events: `Opened`, `Read`, `Layout`, `Bottom`, `Suspend`, `Resume`, `Boundary`. Data/height updates cannot restore Follow from Reading.
- Compose entrypoint: `RichCard(card: SurfaceCard, palette: ConversationPalette, presentation: CardPresentation, onIntent: (CardIntent) -> Unit, modifier: Modifier = Modifier)` and the seven same-named card functions with those arguments.
  - `CardPresentation` is parent-owned by **CardKey, never revision**: `expanded`, `activeVisible`, `editable`, `unavailableReason`, `pendingOperation`, `answers: Map<String, Set<String>>`, `validationMessage`, `openDiffFile`, `openDiffHunk`, `preferUnifiedDiff`, `calibratedHostTime: Instant?`.
  - Readonly defaults; editing also requires calibrated time before expiry. Components own no HTTP, clock tick, operation ID or native decision. They emit sealed `CardIntent` values from `SurfaceModels.kt`.
  - Tags are the exact spec names; questionnaire options use real Radio/Checkbox semantics. One selected diff hunk, max 200 rows, is materialized at once.

### Android action/session assembly

- `SurfaceCodec.decodeOperation(json): SurfaceOperation`, `.assertProfile(profile)`, `.provider(provider)` provide exact 1.1 operation/profile/provider admission.
- `ActionDispatcher(host: SurfaceActionHost, ledger: SurfaceActionLedger, newId: () -> SurfaceId = UUIDv4, worker: CoroutineDispatcher = Dispatchers.Default)` exposes `records: StateFlow<Map<CardKey,ActionRecord>>`.
  - Suspend methods: `decide(target: DecisionTarget, decision: SurfaceDecision, answers: List<QuestionAnswer>? = null)`, `reconcile(target)`, `observeCard(card,target)`, `confirmFreshBasis(target)`.
  - Target is `DecisionTarget(CardKey, confirmedRevision, instanceId)`. Decisions: answer/skip/cancel/allow_once/deny. Payload construction is exact, and skip/cancel omit answers.
  - `SurfaceActionHost` supplies trusted `authority()`, `currentCard(target)`, `acceptCard(card)`, suspend `decide(DecisionRequest): ActionReply`, suspend `operation(operationId): ActionReply`, `refreshCard(target)`.
  - `ActionAuthority` carries `stream`, `instanceId`, `epoch`, `profile`, `writer`, `scopes`, **union of actual connection and this Provider's advertised `capabilities`**, calibrated `serverNow: Instant?`. Both connection `questionnaire_v1` and Provider `questionnaire` are required for questions; approval needs Provider `approve`.
  - `SurfaceActionLedger.load()/commit(recordList)` is mandatory private atomic persistence. No mutex is held across host I/O; persisted intent precedes send; timeout/caller cancellation preserves uncertainty and does not resend. Action payload/request `toString` is content-free.
  - `ActionReply(hostId,epoch,status,card?,operation?,error?)` is owner-stamped and has exactly one payload with matching HTTP status; the protocol card/operation/error shapes remain unchanged.
- `HostSessionFacade(hostId, host: SurfaceReadHost, persistence: SurfaceCheckpointStore, worker=Dispatchers.Default)` exposes `.session(sessionId): CommonConversationSession`, `.closeSession(sessionId)`, `.bulk`, suspend `.readBlob(blob,sink,current?): VerifiedSurfaceResource`.
  - `SurfaceReadHost` supplies `authority(): SurfaceReadAuthority`, suspend `window(JsonObject,epoch): rawJSON`, suspend `subscribe(JsonObject,epoch,receive): AutoCloseable`, `acknowledge(SurfaceCreditReceipt)`, suspend `blob(path,epoch): SurfaceBlobResponse`.
  - `SurfaceReadAuthority` is trusted owner output `(hostId,profile,readable,epoch,serverNow)`. `SurfaceCheckpointStore.read(SessionKey)/commit(SurfaceSnapshot)` supplies private atomic checkpoints.
  - `CommonConversationSession.state: StateFlow<SurfaceSessionState>` retains real cached content/staleness/loading/diagnostic/resync facts. Suspend `.open(ReadingAnchor?=null)`, `.page(WindowDirection,locator)`, `.receive(SurfaceIncoming)`; `.close()` cancels owned reads and detaches subscriptions, never native work.
  - `SurfaceIncoming.Event(raw,wireBytes)` / `.Reference(sessionId,streamId,seq,eventBlob,wireBytes)` are owner callback models, not new WS types. Reference UTF-8/hash/identity is verified before admission. Credit releases only after continuous atomic commit.
  - `SurfaceBlobResponse(status,mediaType,redirected,body:Flow<ByteArray>)` streams to mandatory trusted `SurfaceBlobSink.append/finish/abort`; full size/hash/MIME/epoch validation precedes `finish()` and its private handle. No 64MiB full body is retained in the Android UI model. Range is not falsely marked fully verified.
  - `SurfaceBulkQueue.read { ... }` shares two actual requests and a bounded waiting queue across host windows/resources/references. Session callbacks have a bounded channel and fail visibly on overflow.

These are real compilable implementations with Developer-owned deterministic JVM/Compose/port tests. No real network owner, server route, Tauri authenticated bridge, filesystem cache durability or real Agent business acceptance is implied by injecting offline ports.

## Desktop shared JavaScript (ES modules)

All six modules import successfully without a DOM/global WebSocket/network connection. No framework/runtime validator dependency was added.

### `surface-protocol.js`

`SurfaceCodec` is a frozen object (not a constructor):

- `.decodeCard(jsonString, expected = {})`, `.decodeWindow(jsonString)`, `.decodeEvent(jsonString)`, `.decodeOperation(jsonString)` return deeply frozen validated wire-shaped objects.
- `expected` keys are `session_id`, `locator`, `revision`.
- `.validateAnswers(questions, answers)`; `.assertProfile(profile)`; `.provider(provider)` includes exact `cursor` / `claude_code` enum values, not guessed names.
- Exports include `SurfaceProtocolError`, `nextHex`, `parseSurface`, `validateCard`, `validateWindow`, `validateEvent`, `validateAnswers`, `validateBlob`, `validateError`, `validateOperation`, and identity/budget helpers. `parseSurface` detects escaped duplicate keys before JSON.parse; no invalid wire is silently acknowledged.

### `surface-store.js`

`new SurfaceStore({key, commit, maxItems=1000, maxBytes=8388608})`.

- `key = {host_id, session_id, stream_id}`.
- `.snapshot`, `.applyWindow(page)`, `.applyEvent(event)`, `.restore(checkpoint)`.
- `.anchor: hex|null`, `.protectedLocators: Set<hex>`.
- Result: `{snapshot, ackSeq, appended: hex[], awaitingSeq}`. Snapshot uses `items`, `tombstones`, `cursor`, `snapshot_seq`, `snapshot_token`, history/boundary metadata and `key`.
- `commit(checkpoint)` is a required synchronous atomic persistence port. A Promise-returning port is not falsely treated as committed. A real asynchronous persistence adapter must serialize/await its transaction before admitting/acknowledging events; no disk implementation is claimed by the offline port.
- `stableSurface(value)` is canonical object-key-order-insensitive equality representation, **not for logs**; payloads can be private.

### `surface-viewport.js`

`ViewportReducer.initial()` and `.reduce(state,event) -> {state,scrollToTail,restoreAnchor}`.

Event objects:

- `{type:'opened',follow,anchor?}` / `{type:'read',anchor}`
- `{type:'items'|'layout',appended?:hex[]}`
- `{type:'bottom',explicit,gestureEnded,distanceRows}`
- `{type:'suspend'|'resume'}` / `{type:'boundary',anchor:anchor|null}`

Anchor is `{locator,offset_dp}`. States are `Opening/Follow/Reading/Suspended`. The outer session/layout owns the StreamKey and one coalesced frame correction.

### `surface-cards.js`

`new RichCard({card,presentation={},onIntent,document=globalThis.document})` yields `.element`; `.update(card,presentation)` preserves ordinary-revision form controls; `.destroy()` removes DOM and emits no native action.

Include scoped `css/surface-cards.css` in the consuming page. It reuses existing theme variables, has reduced-motion behavior and text-scaling-aware diff layout. No legacy stylesheet/page is modified.

Presentation uses camelCase as in Android, except `answers` is an object of question-ID -> array/Set of advertised option IDs, and `calibratedHostTime` is calibrated host **epoch milliseconds**, not local Date.now().

Intents: `{type:'toggle'|'submit'|'skip'|'cancel'|'allow-once'|'deny'|'copy-preview'|'toggle-diff-layout'}`, `{type:'select',questionId,optionId}`, `{type:'open-diff',file,hunk}`, `{type:'read-resource',blob}`. They are **not wire frames**. Card IDs/semantic tags match the formal spec. Server text uses textContent, never HTML execution. Components own no fetch, timers or operation creation.

Pure diff helpers: `numberedDiffLines(hunk)`, `pairedDiffLines(numberedLines)`.

### `surface-actions.js`

`new ActionDispatcher({host,ledger,newId?,digest?,wait?,onChange?})`.

- `.decide(target, decision, answers?) -> Promise<record>`.
- `.record(target)`, `.observeCard(card,target)`, `.reconcile(target)`, `.confirmFreshBasis(target)`.
- Target: `{host_id,session_id,stream_id,card_id,instance_id,revision}`; it is the user's **confirmed basis**, not silently refreshed after conflict.
- Questionnaire decisions `answer/skip/cancel`; skip/cancel **omit** answers. Approval decisions `allow_once/deny`; no extra session/instance fields added to the approval payload.
- Host port: `authority()`, `currentCard(target)`, `acceptCard(card)` (same revision reducer), `decide({path,payload,epoch,profile})`, `operation(operationId)`, optional `refreshCard(target)`.
- `authority()` is trusted owner output: target host/session/stream/instance, `profile`, `epoch`, `writer`, `scopes[]`, `capabilities[]`, calibrated `serverNow` milliseconds. `capabilities` is the union of the actual connection flags and the current session Provider manifest: questionnaire writes require `rich_surface_v1` + `questionnaire_v1` + Provider `questionnaire`; approvals require `rich_surface_v1` + Provider `approve`. It is **not** permission data accepted from a wire card. This explicit Provider guard was tightened after the initial 80019edac handoff.
- Responses are owner-stamped `{host_id,epoch,status,card? | operation? | error?}`; actual card/operation/error shapes remain frozen public wire. Reconnect queries use current transport epoch while retaining original operation ID/write basis.
- Ledger: `load()->record[]`, synchronous atomic `commit(record[])`. It must be private scoped persistence in the real owner. No default fake durability. Records retain a SHA-256 payload digest and original frozen payload; never log them.
- `wait(promise,3000)` / `digest(canonicalPayload)` are injectable for deterministic offline scheduling; defaults are a bounded deadline and WebCrypto SHA-256. No permanent polling. Timeout/unknown never sends the mutation again.
- These enforce local intent uniqueness only; authoritative server CAS is not emulated in the client.

### `structured-session.js`

`new HostSessionFacade({host_id,port,persistence})` is a **client facade, not server HostFacade**.

- `.session(session_id,{onSnapshot?,onDiagnostic?}) -> StructuredSession`; max16 cached sessions.
- `.closeSession(session_id)` detaches local subscriptions only.
- `.readBlob(blob,{signal?,current?})` uses the shared bulk pool, verifies actual bounded streaming bytes/MIME/hash and returns `{bytes,verified:'full',media_type}`; partial/redirected/mismatched responses are not falsely full-verified.
- Required injected owner port: `authority() -> {host_id,profile,readable,epoch,serverNow}`, `window({request,epoch,signal}) -> Promise<rawWindowJSON>`, `subscribe(WindowSubscribe,onMessage,{epoch}) -> Promise<cleanup>`, `ack({session_id,stream_id,seq,bytes})`, `blob({path,epoch,signal}) -> Promise<{status,media_type,redirected?,body:AsyncIterable<Uint8Array>}>`.
- Persistence: `read({host_id,session_id}) -> checkpoint|null`, synchronous atomic `commit(checkpoint)`.
- StructuredSession: `.open({anchor?:{locator}})`, `.page(direction,locator)`, `.receive(message)`, `.close()`, `.store`. Callbacks receive real checkpoint snapshots plus stale/page/append/gap metadata; no loading skeleton is counted as content.
- Normalized owner-to-session messages: `{kind:'window_event',raw,wireBytes}` or `{kind:'event_ref',reference,wireBytes}`. `reference` is the real EventRef payload. These callback wrappers are **not new WS types/envelopes**. Reference resources are fetched/verified before sequence admission. Credit receipt follows atomic continuous commit, not arrival order.
- `SurfaceBulkQueue` is shared for all host windows/references/blobs: two actual requests, bounded queue, abortable pending work. There is no per-card second socket/bulk pool.

**No module above advertises live 1.1 support or manufactures TLS/auth/READY.** Existing legacy clients stay on their unchanged owner. Tests using injected fixture ports prove offline model/component behavior, not M4/M5 real authentication/network/UI rollout.
