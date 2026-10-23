# Cursor GUI 客户端落地正本：Android Compose / Web–Tauri（M2/M3）

> **状态：Sol 架构定稿、可派单；不是客户端已实现或验收通过声明。** 版本1.0.2；含CR-01及后续[DR-01受控兼容槽裁定](../contracts/ADR-M4-DRIVER-COMPAT-ROUTING.md)：限定compat模式由唯一owner管理一根legacy+一根common，替代原全局单物理WS前置，不改变v1/1.1 wire。遵从 Leader 本轮裁决：先真实 HostFacade/1.1/窗口流，再卡片，再动作派发，最后测试与编译收口；Tester 的独立红测从第一步即并行开始。
>
> 事实锚点：app/web 工作树 `cfed2121501715c6c6460f71d2ce87fd4c24ab85`；已验收 M0/M1 施工树 `e3a9b120d9f5b034829f62e63be53d521b99ded4`。PR #45 的服务端适配器验收结论不被本文件重开；其验收范围也不被扩大为尚未实现的网络或客户端能力。

## 0. 正本、范围与不可越过的裁决

共同输入：[REQ-03](../requirements/REQ-03-LONG-CONTEXT-FLUENCY.md)、[REQ-04](../requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md)、[CTR-03](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04](../contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-06](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-1.1](../contracts/CTR-1.1-CURSOR-INTERACTIONS.md)、[完整 1.1 Schema](../schemas/1.1/README.md)、[Cursor 原生蓝图](CURSOR-GUI-ADAPTATION-SPEC.md)、[NF-01 基础 API](../contracts/CURSOR-ACP-GO-API-v1.md)、[服务端盲测交接](../contracts/CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md)。字段、错误码和网络状态机以这些版本化契约为准；本文件只冻结客户端结构、呈现、实施顺序及核验接口，不增改 wire。

**CLT-01～CLT-10 为本任务不可变不变量：**

1. **CLT-01 真数据。** Thinking 只显示 Provider 明确公开的正文、真实状态和有出处的耗时。无原生指标不得造 Token 数、速度或百分比。`folded` 是本地折叠偏好，不是 wire 的生命周期值。
2. **CLT-02 真问卷。** `QuestionnaireCard` 只有广告过的 `option_ids`，单选/多选严格按 `allow_multiple`。本轮无自由文本答案；入口明确为“取消问卷后作为普通消息发送”，不得伪装成一个选项。未来原生探针/独立版本增量不阻塞本轮。
3. **CLT-03 真平台。** Android 为 `app/` Jetpack Compose；Desktop 为同一份 `web/` 原生 HTML/CSS/JavaScript + Tauri WebView，不是 Compose Desktop，不引入第二套桌面业务模型。
4. **CLT-04 真链路。** DTO、截图用 fixture 和 HostFacade 集成完成是不同证据。适配器内部事件/逻辑 Blob 引用不等于 HTTP/WS 服务已经存在。
5. **CLT-05 不破坏旧端。** v1 八契约/十 Schema 字节冻结，legacy `conversation_v1` 不改名为 `conversation_window_v1`。Pi/Grok 既有消息、tmux/TUI、通知与按 ref 监听不倒退。旧端只读降级不得取消新端问卷。
6. **CLT-06 每client/host只有一个网络owner。** exclusive模式仍只一槽；DR-01限定compat模式可复用一根legacy并管理一根common，稳态各≤1/合计≤2，不能私开第三根或每会话WS。各槽认证/epoch/状态独立，禁止盗用listener或伪auth_ack/READY。不同客户端writer与双端交互CAS规则不变。
7. **CLT-07 有序投影。** 主机归档先于订阅；客户端连续 seq 与持久投影一起提交，HTTP/WS 回包不得回滚新 revision。不能拿 locator 当事件游标。
8. **CLT-08 阅读优先。** 流式、卡片折叠、图片和分页不抢 Reading 锚点；只有用户明确回到底部才恢复 Follow。
9. **CLT-09 动作诚实。** CAS 成功、操作 applied、原生投递 confirmed 是不同事实。超时/断线不等于未执行，不重新生成 operation_id 自动重发。
10. **CLT-10 双轨盲测。** Developer 不查看 Tester 私有源码、fixture 或随机种子；两轨依据同一公开正本并行，在独立验收工作树用真实构建/测试汇合。

本轮交付 Android 与 Desktop 完整可用链路。iOS 继续复用 Schema/交互规范但不虚报已做客户端。系统通知、全路由竞速、任意 Provider 新功能不因本文件自动扩张；未实现能力不广告。已有终端/Provider 的必要兼容适配属于“不倒退”边界，不能删掉以缩短 Cursor 工期。

## 1. 已核事实与应修改的位置

| 已读取锚点 | 当前事实 | 本轮处理 |
|---|---|---|
| `server/internal/cursorprovider/README.md`（上述 M1 树） | host-only；`Start/BeginPrompt/Cancel/Decide/State/Manifest/Interaction/Events` 已有。没有 HTTP/WS profile router；原始 structs 不是 wire | 新 HostFacade 包装已有 seam，不重写已验收 ACP codec、NF-01 或 CL-01 |
| 同上 | store 为 256MiB/8192-entry 有界归档；record/card ≤1MiB、Blob ≤64MiB。不是百万条窗口 DB；Blob path 尚为逻辑引用 | 实现授权 Blob 路由、可索引窗口/保留边界；不能把内部 ring 当无限历史 |
| `settings.gradle.kts`、`app/build.gradle.kts` | 仅 `include(":app")`，Core 由不可变 Maven artifact 引入 | 本轮保持既有Core版本；app内独占driver分支复用其公开transport接口，见CR-01。不能改未参与构建的副本、同名遮蔽类或反射改库 |
| `conversation/ConversationCenter.kt` | 现有 Pi reducer、单串行 hub、legacy transport decorator；按 ref 多会话 | 保持兼容 backend。新 common 数据独立 decoder/reducer，经同一 host owner 多路复用 |
| `conversation/ConversationState.kt` | `ConversationItem` 为 Pi 消息；seq 是 `Long`；扩展 UI 目前安全取消/Notice | 不把 Cursor ACP raw 交 Pi reducer；新 hex64 包装类型独立处理；旧输入行为仅留在旧 backend |
| `conversation/ConversationScreen.kt` | reverseLayout 的 LazyColumn、稳定 key、仅 Follow 尾部对齐；已有 PerfTrace | 复用主题、布局与首帧仪表；渲染新 typed rows，保持 Reading 语义 |
| `conversation/ConversationItems.kt`、`MarkdownText.kt` | 已有 Reasoning/Tool/CodeBlock/Markdown、折叠弹簧；旧工具行有 100ms ticker | 复用视觉 primitives，不复制每卡高频 timer，不给所有行永久骨架动画 |
| `service/ServiceWire.kt`、`OkHttpWebSocketTransport.kt` | Core owner；`NotificationCenter.wrap(ConversationCenter.wrap(transportFactory))` | 在版本化协议 owner 层接入；消息分派不依赖字符串前 48 字符的 type 搜索 |
| `web/ARCHITECTURE.md`、`web/js/client.js`、`protocol.js` | 无框架；单 Client；legacy auth/frame 白名单；尚无 1.1 surface | 新版本 decoder/host driver，不放宽旧 validator 使任意未知帧通过 |
| `web/js/app.js`、`terminal.js`、`web/src-tauri/` | 当前 SessionPage 是 xterm；Tauri 仅窗口/容器 | 新 StructuredSessionPage 和共享 reducer/components；原 xterm 页保留，不用 ANSI 假渲染卡片 |

**首步的真实依赖裁定：** M0/M1 已完成的 native adapter 不含网络公开面。M2 开工必须显式纳入 HostFacade、profile/auth/epoch、HTTP/Blob、窗口归档与客户端接入；仅改 Compose 文件不能让真实数据流转。卡片呈现可与此并行使用标明来源的公开 fixture，但不能因此跳过网络集成门。

## 2. 目标调用链与包边界（第 1 步）

### 2.1 服务端 HostFacade 的确定职责

新增建议边界 `server/internal/hostfacade/`，挂载点在已有 `server/internal/api/`，wire DTO 在已存在的 `server/internal/protocol/` 采用独立 1.1 名称空间。这些是**待实施路径**，不是已存在代码声明。不要把 API/认证代码塞回 `cursoracp`。

1. 由认证主机/工作区/session 注册表定位已授权的 adapter；HostFacade 不相信客户端给的 native sessionId、cwd、tmux socket、RPC id 或可执行路径。恢复仍遵守 CL-01；终态仍遵守 NF-01。
2. 主机级归档消费者始终 drain `Events`，与手机订阅数无关；将规范 item、卡片 revision、Blob 和顺序事件索引持久提交后才对外发布。归档失败必须可见并停止伪连续发布，不丢数据后继续报 healthy。
3. 对内部投影执行披露策略、语义校验及按 client 能力降级，显式转换为 1.1 DTO；不能直接 marshal Go 内部 structs。隐藏推理/秘密属于拒绝披露，**不是**可读 Fallback。
4. 实现 CTR-04 的一致快照 H、分页 token、增量接续和保留边界。主机可索引持久历史为用户历史正本；现有有界 store 保留活动实例/未决操作账本，不靠扩大内存 slice 冒充窗口化。归档副本与引用已持久、仍需对账/幂等的数据不受损后，才可安全退休已移交的内部记录；若M1尚无所需退休入口，以独立小增量补充并验证崩溃/引用边界，不能直接删除文件或把8192-entry上限当产品历史上限。内部容量满/缺口必须可见并投影真实 `retained_from_locator/history_complete`，不得silent truncate。
5. 公开授权资源 GET 与单 Range，校验同 host/session/workspace、过期、size/hash/media type；落盘与 HTTP 暴露失败不是“生成了链接即成功”。浏览器跨 origin 部署须有限 allowlist CORS、Authorization/Corral headers 预检与必要响应头暴露，不能通配凭据来源。
6. 将 `ProviderCommand` 映射到 `BeginPrompt/Cancel`，Questionnaire/Approval 映射到已有 `Decide`。从认证连接构造 Authority/current-writer/Recheck，不接收客户端提交的“有权限”布尔值；服务端决定操作的持久去重与 unknown。
7. WS 只传 ≤16384 UTF-8 字节的控制/窗口变化，超量 item 使用完整 `event_ref`/授权 HTTP，再连续归并。大 tool output、raw JSON、Thinking 完整正文与 diff 不塞 WS。实现信用/队列上限；心跳、input 回执和 decision 不被历史下载阻塞。
8. 对同一认证主机保持Pi/Grok与终端可用：当前按DR-01仍走原Legacy槽，不为Cursor GUI等待全量桥。以后若关闭legacy槽改common-only，才要求现有backend的**显式规范化桥**与全部等价端口；不能将Pi event当common payload或把未知动作临时透传另一协议。

### 2.2 单owner、受控协议槽与渐进兼容

| 主机/会话状态 | owner下的driver | 必须行为 |
|---|---|---|
| 旧主机，仅 legacy | 原 Core/ConversationCenter 或 Web Client | 完全沿用原认证、帧、Pi/Grok/TUI、通知；不发送 1.1 帧 |
| 有真实Cursor GUI需求且common1.1已验证 | CommonHostDriver槽；符合DR-01时与原Legacy槽兼容共存 | 真TLS/auth/profile/prepare/commit；common只复用其合格会话，不能因host支持1.1迁走Pi/TUI |
| 不支持 1.1 | legacy driver | Cursor GUI明确不可用，旧TUI/Pi不受影响，不降级认证 |
| common缺旧端口 | 保持旧会话Legacy路由；必要时启显式COMPAT_DUAL | 不等待全桥阻塞Cursor；只有未来default common-only才要求完整桥门 |
| 断线/网络迁移 | 同 owner 下重建 driver epoch | 本地窗口先画；新 writer 生效前禁写；旧 HTTP 回复按代次隔离 |

`control_plane_v1`、`host_identity_v2` 为 common 的硬依赖，真实信任/认证不具备时不得发假 ready。M2 不需为了宣称 Cursor 可用而广告尚未实现的 APNs、全路径迁移或配置能力。首次 writer 激活仍按既有 prepare/commit，不能用 profile_ready 替代。

**CR-01正式裁定：本轮不要求修改或发布新的corral-core制品。** 在app既有ServiceWire所有权边界内管理legacy/common driver槽，exclusive仍互斥、DR-01 compat明确授权双槽；复用已发布Core的协议中立transport接口和app既有拨号/tsnet路径，而非复用一个正在运行legacy协议的ConnectionManager来承载1.1。具体边界见下节。终端 renderer 不重写，若 common driver 承载终端，必须实现已广告 `terminal_stream_v2` 的传输适配，不能把旧二进制 v1 偷塞进新 lane。新 driver 承载旧功能的混合会话回归是放量门；legacy driver 不是被删除的过渡代码。

Desktop在共享HostController下按会话来源选择协议槽；exclusive一槽，DR-01 compat一legacy+一common，旧Client/`protocol.js`白名单保留原义，不为每个tab创建连接。**本轮 Desktop 的 common 生产传输采用 Tauri 平台窄桥**，给共享 JS 注入 WS factory 和 HTTP transport；底层负责已配对主机校验、TLS pin、Bearer 握手与有界帧/响应转发。现有 `web/src-tauri/Cargo.toml` 只有 tauri 依赖，不能声称这条桥已存在；若需新增 TLS/WS 依赖，在该独立工作包注明必要性/锁文件/许可证并走CI或授权远端构建。不要将 reducer、卡片、CAS 或 Provider 业务搬进Rust。

普通浏览器 JS 既不能读取/钉扎自签 TLS SPKI，也不能给标准 WebSocket 构造器添加 Authorization header；“可信HTTPS”只解决前一个问题的一部分。不得将Bearer塞URL、伪auth帧（common首包只能profile_hello）、关闭证书校验或凭空假设浏览器拥有native能力。浏览器可用注入fixture transport验证相同JS模型/DOM与HTTP错误，legacy浏览器链路保持原状；没有另行正式规定并实施的浏览器会话认证机制前，不把纯浏览器common生产认证列为已支持。此边界不阻塞本轮Android/Tauri Desktop交付，后续浏览器认证增量不得暗改1.1 wire。

平台窄桥只允许已配对host句柄、该host的WS/受控HTTP路径、send/receive/close/cancel；不开放任意URL/文件/进程调用。句柄绑定当前窗口/client/host/epoch，关闭时释放owned任务和有界队列，跨句柄旧回调丢弃。JS收到的原始wire仍由同一SurfaceCodec校验；平台桥不伪造业务ready/operation结果。桥自身的消息/字节队列必须有上限和背压，不因从网络换成IPC就绕过16KiB控制帧、bulk预算或故障可见性。

### 2.2.1 CR-01 · 不发布Core，但必须真实分离协议owner

**依据不是源码猜测。** 对app实际依赖的两个缓存jar做了无网络Java探针，收据见 [client-core-seam-ruling.json](evidence/cursor/client-core-seam-ruling.json)：

| 已发布制品 | SHA-256 | 实际观察 |
|---|---|---|
| `core-conn:20261002.background-liveness1` | `148f8d96a3bb99beb9f84b212f64e70e2e139e170405348ccff20a3d055cea6c` | `Connection.start/onOpen`自动发送legacy `auth`；收到经过1.1 Schema核验的profile_ready后触发`UNSUPPORTED_TYPE`，isReady=false，ready回调0 |
| `core-protocol:20260915.close` | `0543c87d6806970496ee58e2ce57e8279e5333c7118b64fa4b468f1026b7b855` | 当前闭集codec不能将common profile_ready解释为旧auth_ack |

因此“**零Core改动 + 直接在既有已打开的legacy ConnectionManager通道上说完整1.1**”不成立。现有ConversationTransport能在legacy auth后截获conversation_v1扩展，不能据此证明完整common profile能这样接入；禁止伪造auth_ack、吞掉Core握手、把profile_ready冒充旧READY，或暗改冻结wire加一个legacy绑定。

本轮采用以下最小可逆实现，不等待Core发版：

1. **唯一app owner：** HostConnectionOwner位于ServiceWire所有权边界。LegacyDriver委托原ConnectionManager，CommonHostDriver负责真1.1。原exclusive API/测试仍互斥；DR-01新增显式COMPAT_DUAL管理两个独立slot lease/代次/债计数，各≤1。该限定授权不是私开自治旁路/第二legacy manager，不得扩大到每Provider一连接。
2. **复用层级精确到接口：** CommonHostDriver复用现有`TransportFactory/WebSocketTransport/TransportListener`公开接口、app的OkHttp与HostDialCoordinator/tsnet选路实现。它不调用旧`Connection.start`或私取manager内部socket，不继承其legacy auth/list/heartbeat假设。1.1认证、epoch、心跳、credit与恢复由该common分支按正式契约完成。
3. **app传输需要真实扩展：** 当前`OkHttpWebSocketTransport`只以URL建Request，不带common Bearer/TLS pin材料。所需可信请求上下文/headers/pin在app传输层增加，或增加common专用factory实例；旧factory默认行为不变。共享底层选路/池不等于可以省掉认证。禁止给Model/Card任意设置URL或Authorization。
4. **调用者接线：** app客户端门面可命名`HostSessionFacade`，以窄的app-level状态/会话/输入/订阅port服务新结构化页面；legacy调用仍委托旧manager。现有`manager()/managerOrNull()`等入口不得在common分支被UI/service/network回调误触而懒创建第二个旧manager；所有start/resume/pause/reconnect/release从owner分派。common真实ready映射到客户端展示状态可以，向一个未完成握手的Core manager注入假READY不可以。
5. **协议选择与切换：** DR-01按可信SessionAddress选路，不按hostSupportsV11全局改路由。exclusive切换/全host变化仍先证关闭；compat切tab不互断两槽。common失败不得把ACP会话回退raw legacy；两域凭据/端点不混用，后续common-only须完整桥门。
6. **Server不是app：** §2.1的HostFacade、鉴权/Authority、CAS、持久归档/索引、HTTP/Blob与operation结果必须在服务端实现。app的HostSessionFacade只是客户端网络门面和水合，不能把这些服务端责任挪到手机或用本地fixture顶替。离线卡片/DTO/Reducer可先写，不等这些路由全部上线。
7. **制品边界：** `core-protocol:20260915.close`、`core-conn:20261002.background-liveness1`、既有core-terminal继续pin原版本。不得在app下复制同FQCN的Core实现、改jar、用反射改内部字段。如果另案决定让Core的ConnectionManager原生承载1.1，才需要真实Core源码变更/新不可变制品与单独兼容验收；这不是本轮离线或完整app-owner路线的前置条件。Desktop不依赖Android Maven制品，其Tauri窄桥任务保持不变。

**门禁裁定同步：** Leader已豁免envcheck的瞬时load/UNJUDGEABLE作为离线客户端组件和单元测试的开工阻塞；不将该结果改写成环境PASS。DTO/组件/Reducer/Dispatcher离线施工可继续。新任务的basegen登记缺口如实记录，由任务书流程补齐，不能伪称已生成知识基底；后续真实端到端/性能验收仍需按Leader授权范围、环境治理与原性能门执行。该豁免不是安全、协议、模拟器/真机或性能验收豁免。

### 2.3 本轮使用的正式网络面

所有结构化 HTTP 带 Bearer、`Corral-Profile: corral_common_v1_1`、`Corral-Connection-Epoch`；后者绑定已认证 client，修改还需活动 writer。Blob 下载按既有授权规范可不带 profile header。URL 不承载 token。

| 用途 | 正式入口与类型 | 客户端规则 |
|---|---|---|
| 首屏/更早/around | POST `/v1/conversations/{session_id}/window`，`WindowRequest/WindowResponse` | 首次 32 项/64KiB；同 H 翻页；请求字段完整，不以 null 混淆缺失 |
| 指定大事件/条目 | GET `/v1/conversations/{session_id}/items/{locator}`；CTR-03 `event_ref` 指定的同源授权资源 | 先校验类型、归属、seq、hash/预算，再归并 |
| 实时 | `window_subscribe/window_ready/window_event/window_unsubscribe` | after_seq 是事件 seq，不是末条 locator |
| 正文/原始卡片/附件 | `Blob.path` 指向的授权资源 | 禁止任意 URL、跨 origin 重定向、路径逃逸；不是直接打开模型给的网址 |
| Prompt/Abort/已广告 controls | `provider_command/provider_state/operation_result`；controls 按 CTR-1.1 端点 | 不给 Cursor 发送 Pi 的 get_state/get_commands/steer/thinking RPC |
| 问卷 | POST `/v1/questionnaires/{id}/decision`，GET `/v1/questionnaires/{id}` | 首选 HTTP；WS `questionnaire_decision` 是等价备选，不同时发两份 |
| 审批 | POST `/v1/approvals/{id}/decisions`，GET `/v1/approvals/{id}` | 既定 ApprovalDecision；不发明 approval_decision WS type |
| 操作查询 | GET `/v1/operations/{operation_id}` 或 `operation_query/result` | unknown 只显示未知/对账，不自动重新执行 |

本轮不新建“客户端直连 ACP”协议。Native RPC id、opaque permission option、问卷 ext request id 只在服务端映射；手机和桌面只能发送正式公共 ID/decision。

## 3. Typed 模型、校验与水合

### 3.1 Android 与 Desktop 的对应边界

Android 新包 `dev.agentmirror.app.conversation.surface`（`app/src/main/java/.../conversation/surface/`）。建议按下表职责分文件，不要求为每个 DTO 建一个文件。Desktop 对应模块在同一 `web/js/` 中，不引入 React/Vue 或第二份 Tauri reducer。

| 公开可测边界名 | Android 建议文件 | Desktop 对应 | 单一责任 |
|---|---|---|---|
| `SurfaceCodec` | `SurfaceProtocol.kt` | `surface-protocol.js` | 精确版本 envelope/payload/卡片 DTO 校验；已知类型强类型，保留允许披露的 raw |
| `SurfaceStore` | `SurfaceStore.kt` | `surface-store.js` | 纯 reducer、revision/seq 去重、窗口投影、原子 checkpoint、资源状态 |
| `ViewportReducer` | `SurfaceViewport.kt` | `surface-viewport.js` | Follow/Reading/Opening/Suspended；返回锚点与是否允许尾部对齐，不执行网络 |
| `ActionDispatcher` | `SurfaceActions.kt` | `surface-actions.js` | 全部交互 CAS/operation 对账，依赖可注入 host/clock/store；不依赖具体按钮 |
| `RichCard` | `RichCards.kt`，较大 Diff/Form 可拆同目录 | `surface-cards.js` | 只消费不可变展示模型和显式用户 action；无内置 HTTP/RPC |
| common 会话接入 | `CommonConversationSession.kt` | `structured-session.js` | window/stream 生命周期，接既有 host owner，与 legacy session backend 分离 |

冻结的是上述可测职责、类型语义和语义标签，不强迫生产包采用测试专用抽象。Developer 第一步完成公开可编译声明后将其签名/hash作为共同接口收据交 Leader；Tester 依正本同步写场景/属性测试，若需编译 shim 只放 Tester 工作树。签名不一致先对齐公开接口，禁止通过偷看红测修编译。无需为本任务引入新的 JSON Schema runtime 依赖；已安装的 Kotlin serialization / JS 解析器可做类型与约束校验，公开 Schema 的正反例及语义断言必须一致，不能用 `ignoreUnknownKeys` 放过未知 profile/错误 discriminator。

现有 `ConversationItem`/Pi reducer 留在 legacy backend。屏幕层组合为带来源的行：旧 `LegacyRow` 与 common `SurfaceRow`；不把既有 Pi ToolPhase 的 Succeeded 偷当 common unknown。用户输入、快捷命令和模型控件按**该会话后端/实际能力**分派，不用一个全局“当前是 Cursor”开关影响其他 tab。

### 3.2 坐标、身份与本地状态

| 本地概念 | 完整键/内容 | 不允许的替代 |
|---|---|---|
| SessionKey | host_id + session_id | pane title、tab index、native sessionId |
| StreamKey | SessionKey + stream_id | 仅 session_id 跨重建拼历史 |
| ItemKey | StreamKey + locator | 列表 index、随 revision 变动的 key |
| CardKey | StreamKey + card_id；校验其 session/locator 与外层 item 一致 | 以 summary/type 当卡片 ID |
| Item/Card revision | 16 位小写 Hex64，固定宽度逐字典序比较 | Android signed Long、JS Number、未校验任意字符串 |
| 事件连续游标 | StreamKey + highest **连续持久应用** seq | 最大看到的 seq、locator、HTTP 回包顺序 |
| 本地展示状态 | CardKey → expanded、代码换行/单双栏偏好、选区/局部展开位置 | 以 revision 为 key 导致每个 token 关闭展开 |
| 问卷草稿 | CardKey + questionnaire_id + instance_id + 基准 revision → option_ids | 混入已提交的 wire answers，跨 instance 自动套用 |
| 待对账操作 | host/session + operation_id + 冻结 payload 摘要、原 revision/instance、截止/结果 | 重连新建 operation_id、从按钮 enabled 推断权限 |

hex 的增量/相邻校验使用无符号安全实现或字符串进位；JavaScript `BigInt` 可用于内部计算，但 JSON 始终为原始固定宽度字符串，不序列化为 JSON number。不存在的指标以“未提供”或不显示处理，不能补零。

### 3.3 反序列化与水合顺序

1. 由已选择 driver 读取完整帧；先做 UTF-8 字节上限、JSON 深度/容器/字符串预算、profile/epoch/envelope 检查，再按精确 `type` 选 payload。只在允许阶段接收；旧帧送旧 driver，不试探多个 reducer 直到某个成功。
2. 1.1 的 `ConversationItem.content` 精确为 text/resource/card。Card 依据已冻结 `type` 选七种 DTO；header 与外层 locator/revision/session 必须相等，状态、时间、hunk 计数和选项唯一性再做语义校验。`schema_version` 仍为 1，不因 profile1.1 改成 1.1。
3. 服务端应将未知/无效/超限且允许披露的 native 内容规范化为有效 FallbackRawCard。客户端对**合法但本渲染器不支持**的卡片可展示本地只读 fallback；不把一份违反当前 wire Schema 的未知 card/event 当合法连续更新确认。非法协议隔离、可见诊断并请求 resync，已画内容保留；本地错误行不伪造成服务器卡片。
4. 解码/语义校验/Markdown 和 diff 预处理在串行工作线程或后台任务；主线程仅提交不可变窗口快照。Kotlin 使用现有 coroutine/dispatcher，Web 大资源解析分块让出事件循环，超过预算可用 Worker；不要为了普通 4KiB 预览全局加一套 Worker 池。
5. 以 revision 单调合并：较旧忽略；同 revision 同内容幂等；同 revision 内容冲突为协议错误；delete 留足够 tombstone 防晚到旧 HTTP 页复活。HTTP 与 WS 使用同一 reducer，不直接各自改 Compose/DOM 状态。
6. 持久内容/删除/连续 cursor 原子提交后才能 ack_seq/返 credit。资源描述符+真实预览已持久可计为 item 应用，无需等用户从未展开的 64MiB 正文下载；但不能 ack 尚未取回的必需 event_ref 或尚未校验的事件。
7. UI 发布按显示帧合并同卡多次 replace；不可合并丢失 CAS 终态、delete、错误、boundary 或乱序证据。合并渲染不等于跳过持久事件顺序。

### 3.4 资源加载与缓存

- 首屏只画真实 text/preview/card summary；折叠态不取完整正文。按需展开/复制/下载才获取 Blob；每个客户端对该主机的窗口、event_ref与Blob共用最多2个bulk请求额度，优先可见窗口/连续事件，超限排队且可取消，不能各loader各开2条。单 Blob ≤64MiB；单次页 ≤100 项/1MiB，首屏默认32项/64KiB；不把大 raw 全量转成主线程一个 Text。
- Blob path 必须匹配契约规定的相对授权路径、当前 host 和资源身份。禁止跟随跨 origin 重定向；不得把 Authorization 交给第三方。端点变更只能由可信 host 路由 owner 更新，不由卡片 URL 控制。
- 校验实际读取字节上限、media_type 与完整 SHA-256。Range 局部只显示局部校验状态，不能标“全文验证通过”。过期引用通过授权 item/card 刷新，不改 token 绕过，不因引用过期删持久历史。
- 资源状态独立为 NotRequested/Loading/Ready/Failed/Unavailable，错误可见且只重试读取，不重做工具执行/决策。版本/stream 变更后的旧下载回复不得覆盖新卡；取消 UI 订阅不取消主机 native turn。
- 活跃 session item cache 上限 1000 项或 8MiB 取先到；全局磁盘缓存256MiB，按既有 CTR-04 淘汰。当前锚点邻域、尚待对账 operation 和必要 cursor 不得被无声逐出；超预算先收缩远离视口的缓存。Blob/解析结果/展开状态同样有 LRU 上限，不能单独无限增长。
- 缓存隔离按主机/用户/工作区；app-private/现有安全存储，不写公共下载目录。Desktop 凭据沿用受信平台边界，不把新短期 Bearer、草稿答案或 raw 写进日志、DOM 属性和 URL。用户显式导出/复制另行说明其内容范围。

## 4. 窗口与 Follow/Reading：不得被流式打断

### 4.1 首屏与增量水合

1. 打开 session 立即核对 StreamKey 后绘制本地真实窗口，标记过期状态，恢复保存锚点；无缓存才显示 loading，loading 不是“真实首帧”。并行取 tail/around 窗口，不下载全部历史。
2. 无缓存时用首个 WindowResponse 的 stream_id、snapshot_seq=H、snapshot_token 建一致窗口，再以 H `window_subscribe`。缓存恢复也必须核对 stream/reset 与缺口；不能直接把旧 `lastSeq:Long` 放进 after_seq。
3. 同 token 的 before/after 页保持 H；实时事件独立按连续 seq 合并。实时较新 revision 优先于晚到快照，delete/tombstone 优先于旧页，前后翻页不会重放旧版本。
4. 每个翻页方向最多一个在途。请求持有 host/session/stream/token/加载代次，匹配后才提交；不同会话旧回复即使 locator 相同也丢弃。上页失败留锚点并给可重试行。
5. `stream_gap/reset/HISTORY_GONE` 不假连续：保留可读缓存，围绕当前锚点重取；锚点确已清理选最近保留邻项并解释边界，无邻项才取尾部。`history_complete=false` 不能显示“已到所有历史开头”。

### 4.2 严格视口跃迁表

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Opening | 已有缓存 | StreamKey/缓存校验通过 | 先画内容、恢复记录锚点；启动增量/窗口核验 | Follow 或 Reading |
| Opening | 初始页到达 | 当前加载代次/stream 正确 | 原子建窗口；首次 tail 对齐，around 恢复定位 | Follow 或 Reading |
| Follow | 用户向历史滚动/选择 | 离尾 ≥1行，或主动选择 | 记录语义首可见 ItemKey+offset_dp，冻结自动对齐 | Reading |
| Follow | 新增/replace/图片完成 | 无历史手势/选择 | 同一布局帧最多一次尾部定位，不逐 token smoothScroll | Follow |
| Reading | 新增 | stream 连续 | 合并；新可见条目增加未读，replace不重复计数；不拉每条完整尾部正文 | Reading |
| Reading | 分页/卡片高度变化 | 原锚点仍在 | 布局前保存 ItemKey+offset，布局后同 key 补偿，漂移≤1dp | Reading |
| Reading | 用户点回底部/手动触底 | 明确动作，或≤1行阈值且手势结束 | 清未读与阅读锚点，尾部一次定位 | Follow |
| Follow/Reading | 后台/断线/切 tab | 有可读窗口 | 保存锚点、草稿和连续 cursor；停离屏动画/计时器 | Suspended |
| Suspended | 恢复 | 新 driver 可读，stream 连续 | 先画原窗口再追赶，不清草稿 | 原 Follow/Reading |
| 任意 | stream重建/锚点清理 | 服务端已证明不连续或不存在 | 隔离旧资源/事件代次，around重取并解释边界 | Reading 或 Follow |

Android 保留既有 reverseLayout 方向；“首可见”按语义页面坐标选稳定 ItemKey，不硬编码 list index0 为历史锚点。折叠/图片异步测量、字体大小/旋转也走同一补偿。不要用每次 `items` 变化 `scrollToItem(0)`；保留现有仅 Follow 才 `requestScrollToItem` 的模式。Web 以 item 的 `getBoundingClientRect` 与容器 offset 做同一补偿，虚拟列表回收也按 key；原生 scroll anchoring 不得与应用补偿重复执行。

## 5. Compose/DOM 卡片组件规范（第 2 步）

### 5.1 共有骨架与可访问性

沿用 `AppTheme/TermPalette/ConversationPalette/ConversationLook`、现有 CodeBlock/Markdown 和 disclosure 弹簧（现参数 dampingRatio=.86、stiffness=420），不是新视觉改版。统一 header：类型图标、真实标题/summary、文字状态 Badge、折叠按钮；body 按卡型。状态必须同时有文本/可访问说明，不只靠颜色。

折叠状态用 CardKey 保持，revision 更新不复位。Android `LazyColumn` 稳定 key/contentType，Desktop 虚拟列表/有界可见邻域；超大内容的行/块才按需构建。按系统减弱动画设置关闭折叠动效；Reading 中动画每帧也不得拉底。活跃、可见且确有进行状态的行共用一个最多1Hz耗时 tick；隐藏/后台/终态零 tick，不为每张卡起100ms循环。骨架只表示实际等待完整字段/资源，不掩盖错误/unknown或在后台永远闪烁。

语义标签固定为 `surface-card-<card_id>`、`surface-toggle-<card_id>`、`surface-status-<card_id>`；问卷为 `surface-question-<question_id>`、`surface-option-<question_id>-<option_id>`、`surface-submit-<card_id>`、`surface-cancel-<card_id>`；审批 `surface-allow-<card_id>`、`surface-deny-<card_id>`；fallback `surface-copy-raw-<card_id>`。标签按所在 card 的容器查询，避免不同问卷重用原生 question_id 冲突。Compose 用 semantics/testTag，Web 用 data-testid 与真实 aria roles。测试读公开语义/模型，不依赖像素坐标、动画私有节点或类名。

移动触控目标≥48dp；Desktop 支持 Tab/Shift-Tab、Enter/Space、可见焦点与 Escape 的明确语义。代码可选中/复制、CJK/emoji正确，字号放大不裁掉决策按钮。用户正在操作的控件不得因普通流式 replace 被整树销毁而丢焦点；如果 revision/instance/expiry 改变导致不可操作，保留可见原因并移到安全焦点。

### 5.2 卡型遍历矩阵

| 卡型 | 数据与默认态 | 展开内容/状态 | 明确禁止 |
|---|---|---|---|
| **ThinkingCard** | `source=provider_public`；默认折叠，最近真实片段预览；streaming 时显示“思考中” | 完整公开正文按需加载；started/ended 可证的耗时；completed/cancelled/interrupted/failed 分别显示。折叠/展开仅本地 | 估算Token、展示隐藏推理、把传输EOF标completed、把folded写wire |
| **ToolExecutionCard** | tool_name/execution_id、真实 status；默认折叠长输入/输出，短真实预览可见 | input_preview/output_preview、resources；执行中轻量占位/状态，失败/unknown明确。exit_code仅存在时显示 | 把preview猜成完整JSON参数；把native completed无证明当成功；点击卡片重执行 |
| **FileDiffCard** | path/old_path/status、真实hunk计数；默认文件摘要 | 统一diff行号/高亮、按文件/hunk展开；完整 diff_resource 按需读取，truncated明确 | 由局部oldText/newText编造全文件行号、自动写文件/应用patch |
| **QuestionnaireCard** | intro、questions、截止时间；pending且有授权/当前instance/epoch才可编辑 | Radio/Checkbox、必答校验、提交/跳过/取消；已解决展示服务器答案与native_delivery | 自由文本答案、猜option_id、自动选第一项/自动提交、旧端取消别人 |
| **ApprovalDialog** | scope_text、真实pending、截止时间；内联卡片 | Allow once/Deny，显式焦点弹窗可选；等待中锁定、终态不可再批 | 正则匹配危险文本即造审批、Allow always、默认批准、HTTP202说已放行 |
| **FallbackRawCard** | 来源类型、reason、安全text_preview；只读 | 用户显式打开原始JSON/文本、复制；原始不可得解释原因 | 执行JSON/HTML、赋予approve/prompt动作、借fallback泄露秘密 |
| **ArtifactCard** | filename/description/size/MIME；安全预览或无预览 | 按需text/image，显式下载/复制；大图采样解码 | 自动执行/打开外链、把HTML/SVG直接注入页面、假称native未支持artifact |

用户要求的六大核心卡片之外，`ArtifactCard` 是既定 Schema 的第七类，必须至少安全只读呈现/下载，不能落入黑洞。M1 没广告原生 Artifact/controls，不代表客户端不能用规范 fixture 验证渲染；这种验证需标明合成来源，不冒充真实 Cursor 产物。

### 5.3 Thinking 的时间与折叠

优先用 server started_at/ended_at 的有效差值表示“主机记录耗时”；streaming 用已同步主机时钟估计且注明实时值，缺时钟校准/异常时间则只显示状态、不造0秒。校准后进度计时采用单调时钟推进，不能受手机改系统时间跳变。完成后冻结实际结束耗时；中断显示“已中断”，不是“思考完成”。跨HTTP资源加载不重新开始计时。

`streaming/completed/cancelled/interrupted/failed` 是真实生命周期轴；`folded/expanded` 是呈现轴，两者正交。Header 的 token 区域本轮不渲染；未来有真实统计须独立版本/来源，不能拿会话总 token 或字符数冒充单段 Thinking token。

### 5.4 Tool 参数、输出与 Diff

Tool 只把现有 `input_preview` 标成“输入预览”；若资源确实给出允许披露的原始 JSON，可按需展示“原始参数/事件”，不能因字符串看起来像JSON就补全不存在字段。输出折叠不丢状态。取消/拒绝/非零退出按实际schema与服务端投影展示，unknown显式“结果未知”。没有进度指标不做0～100%动画。

Diff 以规范化 hunks 为渲染事实源。每个 context 行同时推进old/new；remove只推进old，new列为空；add只推进new，old列为空。起始值及计数严格来自hunk，校验不通过不给伪行号，只读fallback/错误说明。统一高亮用 `+/-/空格`、文本标签及主题色，不对任意语言装作精确AST；可复用已有代码样式，未安装的语言解析库不作为前置。

窄屏默认单栏，行号区保留old/new两列；有效内容宽≥840dp且两侧各可≥360dp时可双栏，用户可切回单栏，字体放大不足则自动单栏。Desktop用等价CSS逻辑尺寸。双栏按连续删除/新增块在块内对齐，不把不同文件/不同hunk行强配成同一原始行。长行横向滚动与纵向父列表手势分离；大diff按文件/hunk/行块虚拟化，不能在无界 LazyColumn 内嵌无界垂直列表。显示截断与“读取完整补丁”，没有完整可信来源就不宣称显示完整patch。

### 5.5 Questionnaire 的完整交互

- 每题按 `allow_multiple` 渲染 Radio（至多1）或 Checkbox；选项ID来自当前广告的options，不从label生成。required题至少1项；非required可空；回答中的question_id/option_id唯一且确属该卡，答案数/选项数遵守16/32上限。
- 本地选择只改草稿，不卡网络；提交时验证**当前**卡 revision/instance/expiry/权限。提交后锁该卡，不因用户快速双击生成第二操作；清空本地选择也不能撤销已经提交的决定。
- “跳过”发送skip；“取消问卷”发送cancel，均省略answers。退出弹窗/切tab/折叠只是关闭本地视图，**不是取消原生问卷**。无能力/只读客户端展示原因与真状态，不发送决定。
- 终结卡展示state与`native_delivery`两条信息：例如“答案已记录，等待原生确认”或“原生送达结果未知”。answered不自动等于Agent已经采纳；unknown禁止重复投递。
- **自由文本降级固定文案与流程：**“此问卷仅支持列出的选项。需要补充文字？取消问卷后作为普通消息发送。”用户可以先编辑普通composer草稿，但必须显式确认取消。cancel经Dispatcher对账后，等待该native交互已解除/当前turn可接受下一条prompt，再由用户在普通输入框点击发送；不把cancel与prompt捆成自动操作。不确定/仍Streaming时保留草稿并说明，可显式停止当前轮后等待真实终态，不能用time.Sleep猜已结束。取消未证实不得自动发文字，不为走通UI发虚构选项。

### 5.6 Approval 与 Fallback/Artifact

审批只能来自真实的已规范化 `ApprovalDialog`。默认内联，用户点开才弹阻断对话框，后台/其他tab的事件不抢焦点。范围若含命令/路径要可完整查看，不在危险操作核心部分用省略号蒙混；新revision改变范围须让用户重新确认。Allow once/Deny并列但安全焦点在Deny；Enter不默认批准。Escape只关闭本地弹窗，超时由服务端按default-deny处理；明确Deny才发deny。现有Schema没有单独native_delivery，未证实的外部效果通过Operation/服务器状态体现，不向Approval body偷偷加字段。

Fallback显示可披露原文，不在正文里猜测按钮/工具。JSON美化在后台按预算完成，原始字节/原始JSON复制和“复制当前预览”分开标记。完整resource未到不能将截断预览标成“完整原始数据”；复制错误可见、不自动写剪贴板。Web使用textContent/createTextNode和受控DOM，不用server文本拼innerHTML；Markdown链接按允许scheme处理，HTML/SVG默认不内联执行。Artifact只用授权Blob；图片先校验MIME/大小并采样，不把文件名作为本地任意路径。没有支持的安全渲染器则保留下载和说明。

## 6. Action Dispatcher 与反向 RPC（第 3 步）

### 6.1 一个入口，不在卡片里发请求

`RichCard` 只发用户意图（选择、Submit/Skip/Cancel、Allow/Deny、复制/展开）。所有变更类意图经 `ActionDispatcher`，先读当前 SessionKey/StreamKey/instance/epoch/scopes/capabilities/卡 revision；权限缺失不是排队，立即给可见原因。展开、草稿和只读资源加载不走native action。

对questionnaire固定 `operation_id/session_id/questionnaire_id/expected_instance_id/expected_revision/decision`，answer另带answers；skip/cancel不得有answers。对approval严格既有 `operation_id/expected_revision/decision`，**不额外添加**schema没有的expected_instance_id/session_id；目标approval_id、服务器归属与实例注册表完成绑定检查，认证epoch在header中。approval的实例变化由host映射和客户端当前归属检查，不伪造wire字段。

Provider prompt/abort用既定 `ProviderCommand` 的expected_instance_id与操作ID；`set_execution_mode/set_config_option` 只在controls真实广告且已实施时启用。原生“plan/ask/agent”不是GUI/TUI的mode_switch。Cursor未支持的Pi快捷按钮应隐藏或解释不可用，不发送一次看是否碰巧成功。

### 6.2 本地操作状态机（不混同卡片wire状态）

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Editable | 改选择/输入普通草稿 | 当前卡pending且只改本地 | 更新本地草稿，不执行网络 | Editable |
| Editable | Submit/Skip/Cancel/Allow/Deny | 当前writer/授权/能力、instance、revision、有效期全部通过；答案合法 | 冻结payload与唯一UUID operation_id、持久记录pending；单卡原子占位 | Sending |
| Editable | 守卫失败 | 任一不满足 | 显示原始比较依据的脱敏原因，不创建native操作 | Editable或Unavailable |
| Sending | 重复点击/同快捷键 | 已有同卡pending | 只显示已有操作，不再生成ID/请求 | Sending |
| Sending | HTTP200终结卡 | 当前host/epoch/目标匹配且语义合法 | 经统一reducer合并；卡已更高revision则不回滚 | Resolved或Reconciling |
| Sending | HTTP202 Operation.pending | operation_id匹配 | 保持锁定；按账本对账，不显示“已执行” | Reconciling |
| Sending | 超时/掉线/调用者取消 | 请求是否执行未知 | 保留同一operation_id与草稿摘要；不自动重发，等恢复查询 | Reconciling |
| Sending/Reconciling | 权威Error明确outcome=not_applied | 目标/操作匹配且拒绝发生在执行前 | 显示授权/参数/能力错误；保留草稿，刷新当前卡；修正后也须用户重新显式提交 | Editable或Unavailable |
| Sending/Reconciling | 5xx/非法回包/无可信outcome | 不能证明未执行 | 隔离错误，查询同一operation；不凭HTTP类别猜安全重试 | Reconciling或Unknown |
| Sending/Reconciling/Unknown | 新卡/Operation结果 | 身份匹配，revision不回退且证据比未知结果更新 | 合并最新card/查询结果；对照原生投递事实 | Resolved、Reconciling或Unknown |
| Sending/Reconciling | REVISION_CONFLICT/INTERACTION_RESOLVED/APPROVAL_RESOLVED等 | 有明确冲突 | 拉最新卡，保留可复制草稿但不能套新revision自动重批 | Conflict |
| Sending/Reconciling | 过期/instance替换/目标取消 | 有当前服务端证据 | 禁止再写旧交互；可只读查看原草稿/结果 | Expired或Unavailable |
| Reconciling | Operation.not_applied | 权威账本明确未执行 | 刷新当前卡与授权；只有用户新一次显式决定才能另建操作 | Editable或Unavailable |
| Reconciling | Operation.unknown/账本已过期 | 无法证明外部结果 | 展示未知与当前原生/卡状态，只读对账；不能推断not_applied | Unknown |
| Conflict/Unavailable | 用户重新查看当前卡/权限恢复 | 刷新后确为pending、当前授权/instance/epoch有效 | 明确新确认基准，保留旧草稿为可复制记录，不自动套答案/发送 | Editable |
| Resolved/Conflict/Expired/Unknown | 延迟旧HTTP/旧epoch通知 | 不能优于当前事实 | 忽略旧投影或仅补充同operation诊断，绝不重新开放旧按钮 | 原状态或新的权威终态 |

初始请求在3s内要有可见的已终结/pending/unknown反馈；未获回复则明确“正在核对，结果未确认”，不是无限spinner。pending普通总截止按CTR-03（30s）处理为对账/unknown，不当作安全重试点。对账只在有未决操作且前台/恢复时有限进行：优先WS结果，必要时HTTP指数退避1/2/4/8s、有总截止并尊重服务端限制；后台停止主动轮询。读取失败可重试，变更意图不自动重执行；进入unknown后只允许显式查询/新的独立用户操作，不能固定频率永久派生请求。

### 6.3 CAS、双端竞争与重连

- 客户端单卡锁仅是防双击；权威CAS、operation去重与writer fencing全部在HostFacade/已有adapter执行。`expected_revision` 来自用户看到并确认的同卡，不得收到409后后台替换成新revision重试。
- HTTP主路径和WS备选只能选一个发送，不能“竞速提交”。同operation同payload可在服务端去重；客户端在不确定时先查结果，不能借幂等声明盲目重放native写。
- WS新终态先到、HTTP旧200后到时，由统一revision reducer保证只前进；202也不能把已确认终态退回pending。answered+native_delivery=unknown即使Operation已记录仍不解除为可重答。
- 多端同时决定，唯一CAS胜者，其余拉取结果显示“已由其他端处理”；仍可复制自己的草稿但不再提交。旧v1 fallback浏览不影响该流程。
- 后台、旋转、进程恢复：安全持久化pending ID和必要目标/摘要；恢复真实认证与epoch后先GET operation/card，旧epoch响应只供匹配operation对账，不能当新writer授权。实例更换使旧互动不可写；服务端仍可返回该旧操作的unknown/终态事实，不串到新实例。
- 取消本地网络请求不是撤回已批准动作；关闭页面不发deny/cancel。只有显式Deny/Cancel/Abort意图才触发相应公共动作。

### 6.4 诊断：记录判据操作数，不记录秘密

记录 host/session/stream 的脱敏关联标识、profile/epoch代次、seq/revision两边、operation_id、HTTP状态/错误code、card状态/native_delivery与UI锁状态。守卫失败必须同时留expected/current revision、expected/current instance是否一致、current-writer比较结果、expiry与校准时间来源；答案记录question/choice数量与校验结论，不记录正文、命令、Bearer、原始Thinking或选项答案。性能trace区分用户点击、真实首帧、layout settled、资源加载与操作回执。调试开关关闭不产生逐token重日志/无界磁盘增长。

## 7. 四步实施任务书与可并行边界

**派单由Leader按现行编排统一发出，本文件不直接给其他席位补投。** 每个工作包一事一PR；同一Gradle模块同一时间仅一开发席施工。Tester用独立工作树，Android与Desktop可分工但共用公开协议fixture。契约变更必须另交Sol裁定，禁止施工中回改冻结v1。

| 步骤/工作包 | Developer具体顺序 | 本步完成判据/证据 |
|---|---|---|
| **第1步 A：HostFacade与真实网络** | 并入已验PR45；绑定已有adapter、鉴权/epoch与主机归档；落HTTP/Blob/operation路由和版本化WS；补索引窗口/H接续/保留边界；接Pi/Grok规范化与必要terminal transport兼容 | 隔离host上从adapter→持久item→HTTP32项页/Blob→WS增量可追溯；不只返回fixture；越权/旧epoch/16KiB/断流门通过 |
| **第1步 B：客户端DTO/水合** | 按CR-01/DR-01单owner管理exclusive或显式compat槽，保持Core原pin；接现有Surface接口、Tauri窄桥与缓存/视口 | 真实typed流、32/64KiB窗口；旧Pi/Grok/TUI保持Legacy；按工作模式核≤1或≤2稳态连接，无假握手 |
| **第2步：卡片呈现** | Android六核心组件+Artifact安全只读；复用主题/Markdown/CodeBlock；Web同等语义DOM/键盘；折叠/资源/差异/可访问语义 | 七型可见、六核心完整；真实/合成来源分别标记；大输出/Reading/动态字号不卡位，未知/无能力诚实降级 |
| **第3步：交互Dispatcher** | CAS/operation队列、HTTP主路径、权限与expiry、双端冲突；Questionnaire自由文本显式普通消息降级；审批Allow once/Deny | 真host端到端提交/取消/拒绝与native结果；无双击重投/超时重投；关页/后台不自动作答；unknown仍可解释 |
| **第4步：盲测/编译/实测收口** | 独立验收树接入Testersuite；新构建Android APK/Web资源；在私有host/设备逐项复走；修复先复现再改；留前后证据 | 新鲜测试/编译退出码、真实截图/录屏与服务端关联记录、性能同批A/B门、混合会话回归；不是仅单测绿 |

Tester从第1步开始设计场景、属性红测与真实验收脚本；第4步是红→绿与设备收口，**不是等Developer全写完才开始测试**。UI/Dispatcher可以依公共fixture并行于网络施工，但第1步网络未真通不能跳过。第2/3步可同一Developer串行，避免app模块并发写冲突。

### 7.1 公开交接与目录规范

| 内容 | 固定位置/边界 |
|---|---|
| 本轮公开规范与已发布Schema/fixture | 本文、`server/docs/schemas/1.1/`、该目录已有examples；开发可读 |
| 新增公共客户端互操作fixture | `server/docs/examples/cursor-client/`；纯合成、Schema校验、记录来源/期望语义；由实现/测试共同依赖但不是私有红测 |
| Android生产 | `app/src/main/java/dev/agentmirror/app/conversation/surface/` 与最小既有接线文件 |
| Desktop生产 | `web/js/surface-*.js`、`structured-session.js` 及最小app/client接线；Tauri新增common认证WS/HTTP平台窄接口，业务不分叉 |
| Tester私有工作树 | `.team/nodes/cursor-client-tester/worktree/`（不提交到Developer分支） |
| Android独立JVM/Compose红测（在Tester树） | `app/src/test/java/dev/agentmirror/app/conversation/surface/`，测试类以 `Surface` 开头；Robolectric/现有Compose test依赖 |
| Android设备测试（在Tester树） | `app/src/androidTest/java/dev/agentmirror/app/conversation/surface/`，`SurfaceDeviceAcceptanceTest` |
| Desktop纯JS红测（在Tester树） | `web/test/surface-*.test.js`；Node原生test，fake host/clock依赖注入 |
| Desktop浏览器/壳场景 | Tester树 `web/test/e2e-surface/`；显式私有host/端口/fixture session，实际WebView证据另存 |
| HostFacade端到端验收 | Tester树 `server/acceptance/cursor_client/`，外部package，沿用先前服务端suite而不复制其私有源码 |
| 证据/结果 | `.team/nodes/cursor-client-tester/evidence/`、Developer对应node产物；归档摘要由Leader写正式evidence，不含密钥 |

开发分支不含Tester私有红测；独立验收runner将Developer提交和Tester suite组合到**第三个验收树**编译。Developer仅获用例ID、失败断言/输入语义、退出码和脱敏证据，不打开该树私有测试实现/seed。公开Schema例子、Developer自己的单测、公共接口声明不属盲测秘密。

对新模块没有旧可编译API时，Tester先证实基线缺少能力/渲染的红场景；不能把未解析的依赖/错包名称作业务红测。待公开声明完成，用同一语义断言稳定跑红，再与实现汇合。两轨发现API歧义由Leader/Sol单次对齐公开声明，不将测试源码发给Developer。

## 8. Tester 客观验收矩阵

下面是**公开验收义务**，不是Tester私有测试代码。每项须报告候选commit/构建hash、夹具来源、平台、初始状态、实际操作数、预期/实际值和退出码；不得把尚未执行条目标PASS。

| ID | 独立场景/故障注入 | 必须可观察结果 |
|---|---|---|
| CUI-01 | 对同host开Cursor、Pi/Grok和TUI多tab | 一个host owner；DR-01 compat各槽≤1/合计≤2；按来源分派，旧输入/通知/终端不被surface吃掉 |
| CUI-02 | 旧host、v1viewer、1.1viewer分别连 | profile隔离；旧viewer只读fallback不取消新端问卷；未知profile有限失败 |
| CUI-03 | 全七类卡，known合法/未知type/坏header/过限帧 | typed映射正确；合法fallback可读；非法wire不被ack成连续，旧内容不白屏 |
| CUI-04 | hex跨`7fffffffffffffff`与JS精度边界、乱序/重复 | 不转signed/Number；按固定hex去重，连续cursor不跳洞；冲突可见 |
| CUI-05 | 快照H后replace/delete先到，旧HTTP页后到 | 高revision/删除不回退；无复活，无重复条目 |
| CUI-06 | 32项/64KiB首屏、100万条主机历史与>1MiB正文 | 不取全量；首屏真preview，正文按需；保留边界诚实 |
| CUI-07 | 中部Reading，30s流式+工具高度+前页/图片/折叠 | 锚点漂移≤1dp，不跳底；replace未读不重复；只有显式触底恢复Follow |
| CUI-08 | 快速切session/stream reset时延迟旧页/Blob | 代次隔离，不串历史/标题/草稿；重建明确边界 |
| CUI-09 | Thinking公开片段、折叠、正常终态/EOF/错误 | 原文/真实耗时；EOF interrupted；无Token字段、无隐藏推理、无folded wire值 |
| CUI-10 | Tool大参数/输出、pending/running/error/unknown | 预览真实、按需原始资源；不猜JSON字段；无假success/百分比 |
| CUI-11 | 可信完整diff、新增/删除/改名、坏计数、仅native片段 | 行号对照正确；无来源坐标不伪造FileDiffCard；truncated可见 |
| CUI-12 | 窄屏/宽屏/字体200%/CJK/长行diff | 单双栏正确切换；按钮/行号可达；选择/横滚不抢纵向阅读 |
| CUI-13 | Questionnaire必答/可选、单/多选、重复/外来ID | 真实Radio/Checkbox；错误就地可见；只提交广告ID，无自动选择 |
| CUI-14 | Questionnaire Submit双击/键盘连发 | 唯一operation_id、一次外部意图；按钮锁定，revision更新不产生第二请求 |
| CUI-15 | 两个1.1端同revision反向决定 | 一个CAS胜者；另一端Conflict并看到最新，不能自动换revision重试 |
| CUI-16 | HTTP202/timeout、WS终态先到旧200后到、掉线重连 | 一致reducer单调；先查询旧operation；无重发/假已执行，native_delivery独立 |
| CUI-17 | 未授权/只读/旧epoch/instance替换/过期 | 前后端都拒写；旧交互不会影响新turn；诊断有两边操作数 |
| CUI-18 | 用户要自由文本、取消未知/成功、仍Streaming | 只保留composer草稿；确认解除/可发prompt后由用户手动发；不向answers塞text |
| CUI-19 | Approval Allow/Deny/Enter/Escape/后台出现 | 无自动批准；Enter安全、Escape不隐式native决策；202不宣称放行 |
| CUI-20 | Fallback恶意HTML/SVG/脚本/外链、raw截断/复制失败 | 无执行/跨origin凭据泄漏；完整/预览复制标签准确；未知卡无变更动作 |
| CUI-21 | Artifact安全text/image/unknown MIME/恶意路径 | 按需授权下载，校验/采样；不自动开外链/执行；无资源可见解释 |
| CUI-22 | Blob hash不符/超限/Range局部/引用过期 | 可见资源错误；不把局部hash当完整；不重跑工具，不泄Bearer |
| CUI-23 | 后台、旋转、进程重建、Tauri tab切换 | 草稿/折叠/阅读锚点保留；待定操作先对账；后台无卡片tick/固定轮询 |
| CUI-24 | 三规模冷热各30次+10分钟翻页流式 | 分档真实首帧/settled/帧耗时/内存磁盘；预算收敛；不是骨架计首帧 |
| CUI-25 | TalkBack/键盘/减弱动画/剪贴板/大字号 | 角色/状态/焦点可读，拒绝可达；普通revision不重建正在编辑控件 |
| CUI-26 | 实际登录Cursor的新建/恢复、工具/公开Thinking/审批/问卷 | 新构建双端真实链路证据；不支持/未触发条目明确未验证，不能拿mock冒充 |
| CUI-27 | 私有host退出/断线/重启、关闭全部客户端，再显式关闭测试host | 客户端关闭不停止host archiver/native用户会话；测试host关闭后自有helper无孤儿/残端口；资源/日志有界、错误有限可见 |
| CUI-28 | Cursor与Pi/Grok命令/模型/输入切换 | 只调本会话真实能力，无Pi RPC泄到Cursor；已有模型/发送语义不倒退 |
| CUI-29 | Tauri真实WS/HTTP握手、错pin/host、普通浏览器无header能力 | Desktop平台桥真认证且有界；错信任拒绝；业务JS同一份；浏览器不伪造common ready、不泄token到URL |
| CUI-30 | Android owner exclusive切换并发触发getter/resume/network/旧回调；另按DR-T01～10验compat | exclusive原单槽断言不变；compat须显式授权且复用唯一legacy manager，各槽/host回调隔离；无伪auth_ack/READY，Core hash不变 |

属性红测至少覆盖：随机合法hex/revision序列的幂等与不回退、快照/实时任意交错的无重复无复活、窗口缓存上界、答案必须为广告集合子集、同卡并发操作至多一个本地发送、时钟/expiry/epoch边界、资源到达与viewport变化交错。使用可注入clock、可控transport和确定性调度/队列，不用time.Sleep模拟因果屏障。随机seed由Tester私有保管；给Developer足够语义复现而不公开私有生成器。

### 8.1 分层执行入口（在组合后的独立验收树）

以下命令是**待执行的验收入口**，本次文档编写未运行。JDK/SDK/Node/Go按仓库现有锁定配置，不为跑测试擅自升级依赖。

```bash
# Android JVM + Robolectric/Compose；--rerun-tasks 防任务缓存假绿
./gradlew :app:testDebugUnitTest --rerun-tasks --tests 'dev.agentmirror.app.conversation.surface.Surface*'
./gradlew :app:assembleDebug --rerun-tasks
# 有明确隔离设备后运行，不隐式挑用户真机
./gradlew :app:connectedDebugAndroidTest --rerun-tasks -Pandroid.testInstrumentationRunnerArguments.class=dev.agentmirror.app.conversation.surface.SurfaceDeviceAcceptanceTest
# 同时执行全套旧客户端回归，不只新卡片筛选
./gradlew :app:testDebugUnitTest --rerun-tasks
# Web全套Node测试每次新进程，无结果缓存
(cd web && npm test && npm run build)
# HostFacade外部suite：新目录由Tester交付后才存在
(cd server && go test -count=1 -race ./acceptance/cursor_client)
```

若无可用设备、SDK/依赖错误或新suite未交付，结果是未执行/阻塞，不能改命令跳过后宣布通过。Compose JVM tests证明模型/节点行为，不证明真实帧时序/OS交互。先浏览器+Chrome DevTools检验Web完整交互，再Android设备/模拟器，再Tauri实际WebView与用户真机。Tauri若需Rust构建走官方CI/已授权远端，Mac不跑Cargo。既有 `web/scripts/e2e.mjs` 会选择会话并输入，**不得**不加隔离直接对生产或用户首个session运行；新场景必须显式使用私有host、端口、测试工作区与session。

### 8.2 设备与真实原生场景

启动模拟器前核资源，使用明确设备serial；生产daemon、用户tmux与用户会话不碰。服务器fake-native集成可验证全部故障与卡型，但要标记fixture executable/hash。真实官方Cursor验收使用已授权本机登录，不读凭据原文、不静默登录、不加force/yolo；新建/恢复、审批、选择题等若需交互，按用户已授权场景运行并保存脱敏证据。不能生成真实卡型时，保留“渲染已验证/原生能力未证”的两列，不能编造一段native事件补PASS。

修复问题须先按CUI场景在设备/浏览器实际复现留证，再修；修后同路径重走，截图/录屏标注版本与来源。每个审查缺陷附用户受损场景与确定性REPRO，Tester独立复现；不能复现仅允许一次修正，仍不能复现则驳回意见而不叠加代码。

## 9. 性能、资源与最终放行

性能判据继续引用REQ-03与项目稳定基线，不重新造一套容易放行的指标：

- 热开真实首屏p95<100ms；冷开受控网络（已认证、RTT≤20ms、有效下行≥20Mbps）p95<100ms；广域网单列网络等待，不谎称低于物理RTT。记录首个真实可读帧与layout settled两个时间，不计空容器/骨架。
- 60Hz设备流式+Reading 30s，p95帧耗时≤16.7ms、锚点漂移≤1dp；1千/10万/100万落盘记录含>1MiB正文，各冷热30次。M1的8192-entry内部store本身不能充当百万记录验收数据源。
- 每次性能运行先 `sh tools/perfbase/envcheck.sh --gate`，环境不合格为不可判；按项目 `.team/nodes/input-full-auto/perf-design/CONTRACT.md` 同批三夹具四段 A/B/A/B 门（B/A≤1.10）执行，不用失效的null基线/旧judge代替。最终仍是用户真机蜂窝/中转路径“秒开无空白”金标准。
- 空闲/后台卡片计时与动画停止、没有固定频率子进程、active连接/页面资源可数、退出无孤儿无残端口；十分钟翻页+流式后item/Blob/解析缓存、日志、磁盘在预算内收敛。不能仅测终态静止截图而忽略进行中ticker。
- 保存候选/基线APK及资源hash、Core不可变制品坐标/hash、设备/渲染后端、网络路径、冷暖缓存、记录数量/字节、原始样本、错误/降级与环境闸结果。不可判与失败都不能写PASS。

**最终放行清单：** 第1步真实网络与两端水合、第2步七型呈现/六核心交互基础、第3步CAS双向动作、第4步新鲜编译/盲测/真实设备/性能/旧功能混合回归全部有证。仅M1适配器绿、仅卡片fixture截图、仅APK编译或仅单测绿均不叫“走到底”。未经实际触发的原生能力与未配置平台功能必须列明边界，不以伪造数据补齐。

## 10. 追踪与交付回执

| 需求/契约 | 本文落点 | 核验 |
|---|---|---|
| REQ-03.1/03.3/03.4/03.5；CTR-03/04 | §2～4、§9 | CUI-04～08、22～24、27 |
| REQ-03.2；CTR-04.3/CTR-06.4 | §4、§5.1 | CUI-07/12/23/25 |
| REQ-04.1/04.2；CTR-05/CTR-1.1 C11-03/07 | §2、§3、§6 | CUI-01/02/26/28 |
| REQ-04.3/04.4/04.5；CTR-06 | §3/5/6 | CUI-03/10～12/19～22/25 |
| CTR-1.1 C11-02/04/05/06/08/09；NF-01/CL-01 | §0/2/3/5.3/5.5/6 | CUI-02/09/13～18/26/29 |

本文是开发与测试共同输入，不是独立测试实现。交付时仅声明文档/Schema离线核验实际执行的范围；Go、Gradle、设备、浏览器、真实模型与性能结果必须由对应执行席后续落独立收据。Leader负责统一派单、接口裁决、PR与最终并线，不需重新探索本文件已列的源码素材。
