# Cursor GUI M4：真实网络接线、生产切换与可用包闭环任务书

> **Sol 架构正本 1.0.7，可派单。含DG-01/DG-02、CRYPTO-26、CRYPTO-GO-01、IJ-01、DP-01、DR-01及PG-01原生创建预约/BS-01冷启候选恢复裁定。不是 M4 已实现、生产已更新或 APK 已分发声明。** 调研锚点 `b1a11eb147ecf84c2c25bd96a3e491871321b384`。承接已独立验收的 M0/M1（PR #45）与 M2/M3（PR #88），不重开其既定验收；也不把内部/离线组件绿扩大成网络、主机认证、真机或生产绿。
>
> 用户目标：**能完全可用之前不停在局部成果上。** M4 必须把“主机建立 Cursor GUI 会话 → 两端真实打开 → 发消息/收卡片/反向决定 → 断线恢复 → 部署/出包”接成一条链。阻塞某一门时继续其它可执行工作，但未过的门如实保留，不能通过改名或假数据消除。

## 0. 正本与本轮裁决

共同输入：[客户端 M2/M3 与 CR-01](CURSOR-GUI-CLIENT-SPEC.md)、[原生 ACP 蓝图](CURSOR-GUI-ADAPTATION-SPEC.md)、[CTR-1.1](../contracts/CTR-1.1-CURSOR-INTERACTIONS.md)、[1.1 Schema 包](../schemas/1.1/README.md)、[CTR-01](../contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-03](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04](../contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-05](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-06](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[NF-01 API](../contracts/CURSOR-ACP-GO-API-v1.md)。原 v1 八契约/十 Schema 与已发布1.1 wire不改字节。

本轮确定以下实现选择，不把关键决定留给开发猜：

1. **服务端 HostFacade 属于 daemon，不属于手机。** 它拥有授权实例注册表、持久窗口历史、Blob、操作结果与客户端能力投影。`cursorprovider` 继续只懂 native ACP/内部投影；不将 HTTP、手机订阅或 Bearer 塞回适配器。[DP-01](../contracts/ADR-M4-CURSOR-DISCLOSURE.md)已固定P9/D3/S1归一化公开集合与来源证明：session/update是外层分派，不是整份raw公开权限；未知布局/rpc_error/stop_reason只走安全摘要，不用cursor.*或任意method字符串兜底。
2. **同一9900入口，协议分层隔离。** 既有明文HTTP/legacy WS保持原样；新增common仅经TLS。用受限的一次性TLS/明文listener分类器接入现有LAN/tailnet listener，按连接分到两个独立HTTP handler，不把9900整体改TLS-only、不新增用户必须转发的9901端口、不做每消息嗅探。
3. **完整1.1，不借旧auth伪装。** common `/ws` 的首帧是profile_hello，真正使用CTR-01短期Bearer、TLS pin与客户端持钥认证；不将legacy配对token当新能力证明。旧入口永远不返回假common ready。
4. **不要求发新Core，DR-01修订单物理WS前置。** [会话定向路由与兼容槽](../contracts/ADR-M4-DRIVER-COMPAT-ROUTING.md)授权一个host owner管理原Legacy≤1与Cursor Common≤1两个明确槽，旧Pi/Grok/TUI保持Legacy，不全局切Common、不等全桥。exclusive原单槽规则保留，不许第三根/每会话WS。旧ConnectionManager不能承载完整1.1的[实际jar事实](evidence/cursor/client-core-seam-ruling.json)不变；Desktop同义，Tauri安全边界不变。
5. **GUI新建/恢复不等于劫持TUI。** `NewTmuxTransport`只创建显式新ACP pane，不能原地把任意正在运行的Cursor TUI变RPC。入口提供“新建Cursor GUI”及“恢复已登记GUI”；原TUI仍是TUI。无原生ID/授权/已验证导入路径，不宣称导入了旧聊天。
6. **无模型网络E2E与真实Cursor分账。** 前者必须真TLS/HTTP/WS/主机进程/native fixture全链路，后者必须官方可执行程序/已有登录/真实最小prompt；不能用fixture替代实际可用凭证。
7. **生产只由Leader/授权Operator操作。** 执行席不得触碰生产daemon或用户tmux。当前swap helper不是零中断HA且不能独立恢复“新进程未监听”形状；§8给出已复现的安全补门，不假称脚本一响就安全。
8. **Release不等于可分发。** 当前`release`使用`releasePerfCompare`公开debug keystore且源码明禁分发；须先落实合规分发签名，或取得用户对特定私人测试包的明确例外。单独`assembleRelease`成功不授权上传。

## 1. 已核事实：M4真正缺的是哪几根线

| 代码锚点 | 客观现状 | M4要补的线 |
|---|---|---|
| `server/cmd/agentmirrord/main.go` | 解析stateDir/token/hostID，建tsnet/LAN group，`api.NewServer`后以普通`http.Server.Serve`服务；仍打印legacy QR | common身份/证书/注册表初始化，listener分类，common路由依赖注入、QR v2与关闭顺序 |
| `server/internal/api/server.go` | Handler仅`/ws`、`/upload`、`/pair/whoami`、`/pair/identify`；handleWS进入legacy serveConn | 独立CommonHandler/ProfileRouter，不放宽旧codec/Origin规则来接common |
| `server/internal/api/ws_conn.go`、`ws_handler.go` | legacy auth→auth_ack、v1 FramePayload、listing/terminal/conversation_v1 | bootstrap精确分profile的common连接，scope/client/epoch/credit/窗口路由 |
| `server/internal/api/create_agent.go` | structured=true仅Pi，启动gui-worker；Cursor普通launcher为`agent`且原TUI有force选项 | common SessionCreate走新的Cursor native factory；绝不转发Pi worker、TUI bypass或force到ACP |
| `server/internal/cursorprovider/adapter.go` | `Start`、`Events`、`BeginPrompt`、`Operation`、`Cancel`、`Decide`可用；nativeSession私有；Start同步投影startup replay后才返回，默认Events队列64 | host-only binding快照/持久移交、startup可用的sink、内部→wire归档；不反射私有字段，也不等Start返回后才安装唯一消费者 |
| `cursorprovider/tmux_transport.go` | 显式socket/session/cwd/executable/privateRoot；只建新ACP pane；Close不等于杀用户native进程 | 授权工厂、所有权/重启恢复证明与资源清理；不猜默认socket/抢现有pipe |
| `cursorprovider/store.go`、`mapper.go` | 256MiB/8192-entry内部store；card locator/revision来自内部counter；不是全局文本+卡片历史序列 | 独立索引历史、持久坐标映射与安全退休，不把内部counter当window seq |
| Android `surface/CommonConversationSession.kt` | 真实实现的`HostSessionFacade/CommonConversationSession`依赖`SurfaceReadHost`；注释明确本阶段无socket实现 | CommonHostDriver、认证HTTP/WS ports与app-private checkpoint/blob sink |
| Android `surface/SurfaceActions.kt` | `SurfaceActionHost/SurfaceActionLedger/ActionDispatcher`依赖注入；不自带网络owner | 实际authority/card/decision/operation映射及当前实例/epoch管理 |
| Android `surface/RichCards.kt` | 无网络的`RichCard`与CardIntent；已验离线组件 | 新CommonConversationRoute/VM消费state并把用户意图接Dispatcher/Blob读取 |
| `session/SessionRoute.kt` | 在创建ConversationHub/Pi模式状态后才建TUI VM；仍通过ServiceWire.manager | common分支必须在这些副作用**之前**选中；不能先建旧manager再跳新页 |
| Web `structured-session.js`、`surface-actions.js`、`surface-cards.js` | 有port注入、状态/DOM组件；`app.js.openSession`仍总是new SessionPage(xterm) | 真common owner/端口、StructuredSessionPage与按可信元数据的路由 |
| `web/src-tauri/src/lib.rs` | 目前只Builder+run，没有common认证WS/HTTP桥 | 有界平台网络桥，业务仍留JS，Rust构建走CI/授权远端 |
| `tools/swap-prod-daemon.sh`、`app/build.gradle.kts` | helper仅核端口；release仍debug签名 | §8部署guard、§9签名/115门，不能把现状误作已满足 |

证据 [m4-preflight-boundaries.json](evidence/cursor/m4-preflight-boundaries.json)记录了隔离rollback探针与签名源码事实。本次调研没有查询生产argv、没有接入生产9900、没有读密钥、没有启动模型或设备。

## 2. 工作包A：启动、身份与Profile Router

### 2.1 组合根与目录

新增生产边界建议为`server/internal/hostfacade/`（实例/历史/操作）、`server/internal/commonapi/`（版本化HTTP/WS handler）、`server/internal/portmux/`（仅listener分类）。`api.Options`新增依赖注入字段/窄接口；旧零值行为不变。`main.go`只做组合根，不累积ACP解析或卡片业务。

启动顺序固定：

1. 保持现有单实例锁、HostID、legacy token、nodeprobe/notifications初始化与原错误边界。
2. 在现有stateDir下初始化0700的common状态根：主机身份私钥/公钥、TLS私钥/证书、已登记client/scopes/撤销代次、workspace/session注册表、历史/Blob、操作与writer账本。秘密不打印，不能复用TS_AUTHKEY或从旧token导出签名钥；文件权限/持久失败使common不可用并可见，不令旧TUI失效。
3. 使用CTR-01生成/验证QR v2、challenge/complete、短期令牌与吊销。Android Keystore、Desktop系统密钥存储及已钉扎主机认证必须实作；Android minSdk26上的两种验签算法需实测，不能假设系统原生有Ed25519；[CRYPTO-26](../contracts/ADR-M4-ANDROID-ED25519.md)已批准app唯一新增`org.bouncycastle:bcprov-jdk15to18:1.86`（MIT、零传递依赖），只调用low-level完整公钥校验/verify，不注册全局Provider、不改Core/minSdk、不降级验签。该制品并非几十KB，APK实际增量/性能须如实测量。旧QR v1只留在明确legacy流程。已配对旧用户需要显式物理认领/受信迁移，不凭广播同HostID覆盖公钥；原legacy绑定保留可用。
4. 建HostFacade及CommonHandler，向`api.NewServer`注入；同一daemon stateDir一个实例注册表，不每个WS new adapter。
5. 将现有LAN与稍后可用的tailnet listener接入同一个portmux，再供legacy/common两个HTTP server。保持“LAN先可用、TS失败不拖LAN”原序；分类器是连接级，不等待TS入网后才Serve。
6. 可见发布legacy与common各自就绪事实；仅common身份/TLS/auth/router全部可用才发v2候选。QR秘密仍不进日志或本次证据；证据只留QR v2结构检查、host_id、pin公有指纹与候选是否可达。

**CRYPTO-GO-01验签前公钥门生效：** [Go依赖裁定](../contracts/ADR-M4-GO-ED25519.md)批准将已存在的`filippo.io/edwards25519 v1.2.0`由indirect提升direct，固定版本不升级；先canonical/非identity/素数阶子群完整检查，再调用标准库Verify，覆盖pair/auth/BS/持久化重载统一入口。不写曲线数学或坏点黑名单；完整可编译参考及8项产品义务在ADR。独立151向量与库自身测试通过不是产品HTTP通过。

**BS-01冷启恢复增量生效：** [identity_bootstrap_v1](../contracts/ADR-M4-IDENTITY-BOOTSTRAP.md)新增精确的免Bearer `POST /v1/identity/bootstrap`，以已钉扎TLS及已登记client签名获取真实当前CandidateSet；[完整Schema](../schemas/m4/bootstrap.schema.json)不改冻结v1/1.1。新鲜发现提示只能bootstrap-only拨号，不能使用过期Candidate冒充新提示；请求无需candidate_id，结果绑定nonce/origin/pin/双哈希与host签名，随后仍完整走原challenge/complete。旧authenticated candidates仍需Bearer；无新发现/无可信钥轮换明确失败，不放宽认证。

common首次物理认领入口也必须真的可用：新增Operator本地`agentmirrord pair-v2`管理命令，通过stateDir内0700目录/0600 Unix socket向在跑daemon请求一次PairQR；本地IPC为POST `/pairing/claims`、正文恰好空JSON对象、响应为既定`identity.PairQR`，≤1s，拒绝额外字段/非本机授权UID，不挂公网Handler。daemon生成并登记单次pair_id/secret，CLI只在用户明确打开的本机交互TTY绘制QR，不能把完整QR/secret写日志、证据或本次Agent工具输出。无TTY有限失败并说明需本机物理认领，不输出秘密当错误。用户扫码后Android/Tauri按既定challenge/complete认证；仅打印legacy启动QR或让Operator从生产日志找token不算M4可用。私有fixture可以用合成PairQR走同一流程，不冒充现场扫码。

### 2.2 同9900的TLS/明文隔离

分类器只peek足够判断TLS ClientHello的前缀，已peek字节必须经buffered Conn无损交还下游；非法前缀有限关闭。legacy的HTTP字节不被改写或重复消费。禁止同步卡住Accept：默认最多64个未分类连接、无额外等待队列、每连接≤3s首字节deadline；子listener交接队列各64槽，满额时≤100ms内关闭该新连接并记录计数，不积累无界goroutine。分类后清除临时deadline；common HTTP ReadHeaderTimeout与TLS握手deadline均≤3s，headers≤16KiB，body/stream按各端点预算而非一个会截断大Blob的全局短ReadTimeout。关闭须取消全部未分类任务并结算连接。

- 明文子listener仅给原legacy Handler；原`/ws` auth、`/upload`、whoami/identify和二进制链不变。明文`/v1/`拒绝服务，不重定向时携带凭据。
- TLS子listener使用主机证书/pin，TLS1.3或等效TLS1.2；只给CommonHandler。`/ws`只收common profile；legacy auth帧不得穿过去。common客户端不能在TLS失败后自动改走明文。
- 不依靠用户提供的转发header判“已经TLS”。Relay须透明传内层TLS或有明确受信终止模型；不可把明文TLS终止代理自报header当端到端pin。已有只转发9900的路径应无需增端口，仍须实际验证LAN/TS/Relay可达，不能用LAN绿代替蜂窝中转体验。
- 同一底层listener只能有一个Accept owner；停止时关闭分类器、两子listener与HTTP server，拒绝新请求后做§3.5的drain。健康检查要区分legacy与common，不把“9900有个进程听”当新协议正常。

本设计不自动扩大listen绑定/防火墙权限，也不把legacy明文面直接开放公网；“公网面”在此指可达客户端API。增加一次握手分类而不碰终端数据热路径，仍必须过同批非回归门；“只多一层”不是性能证据。

### 2.3 common `/ws` 严格接入序列

| 状态 | 事件 | 前置条件 | 动作 | 下一状态/拒绝 |
|---|---|---|---|---|
| AcceptedTLS | HTTP upgrade | pin/主机信任已建立；Bearer有效且绑定client；Origin为明确allowlist（无Origin的native仍核认证） | 绑定认证上下文/限流，开始3s首包预算 | Negotiating；否则401/403/有限关闭 |
| Negotiating | profile_hello | 完整UTF-8≤16384字节；bootstrap合法；profile为原v1或1.1，payload.client_id等认证client | 选**精确版本**validator，求实际能力交集/依赖，记录connection_epoch | ReadOnly；未知profile不猜v1 |
| ReadOnly | 发profile_ready | control_plane_v1/host_identity_v2真实可用 | 回profile、host_id、server_time、cap交集、active_epoch事实；不开provider进程 | ReadOnly |
| ReadOnly | path_prepare/commit | CTR-02 ticket/previous_epoch/client全部有效 | 持久/原子激活本client/host唯一writer，fence旧epoch | Writable；冲突只查询 |
| ReadOnly/Writable | read/window/subscribe | 会话/workspace授权、能力及epoch匹配 | bounded读取/订阅；初始credit64KiB，ack只按连续已应用seq | 原状态 |
| Writable | provider_command/decision | scope、能力、instance、revision、expiry、writer全部通过 | 持久意图，调用HostFacade；3s内Operation/确定结果 | 原状态；不明确效果则unknown |
| 任意 | 断线/吊销/关闭 | 当前连接代次匹配 | fence写者、detach该viewer、结算未知操作；不停止host实例/归档 | Closed |

新ProfileRouter单独实现，不给旧`protocol.Decode`增加“未知type就放行”。同TLS入口支持已冻结common v1及1.1；v1客户端不能获取cursor枚举/新卡原样数据，按CTR-1.1只读投影。完整首包/错误response必须符合对应wire Schema，禁止返回虚构auth_ack或把Common状态注入未握手Core。

HTTP结构化端点全部核Bearer、`Corral-Profile`、`Corral-Connection-Epoch`，响应回相同profile、no-store；epoch属于同认证client且活跃，写入另核current writer。读scope不等于manage/input/approve。Blob虽可不带profile header仍核资源归属和授权。浏览器CORS精确origin/header/方法allowlist；不继承旧handleWS的宽Origin策略。

## 3. 工作包B：HostFacade、会话与持久投影

### 3.1 从工作区到真正的GUI Session

现行SessionCreate需opaque `workspace_id`，但冻结契约没有提供工作区目录发现入口。M4因此**正式增加独立HTTP目录契约**，完整Schema见 [m4/workspaces.schema.json](../schemas/m4/workspaces.schema.json)，命名空间`https://corral.dev/contracts/m4/`；不改1.1 Session/WS字段或能力枚举。

| 入口 | 请求/响应 | 授权与边界 |
|---|---|---|
| GET `/v1/workspaces` | 无body；200 WorkspaceList；`schema_version=1`、items、next_page_token全部必有 | 1.1+session_management_v1+read；query仅limit/page_token，limit缺省100、范围1..100，token缺省null；拒重复/未知参数。页≤1MiB、3s反馈，token60s绑定client/目录快照；无token时不发送该query字段 |
| GET `/v1/sessions` | 原1.1 SessionList | query必带目录得到的workspace_id，其余按CTR-05分页；不让客户端发送绝对cwd/socket |
| POST `/v1/sessions` | 原1.1 SessionCreate →201 Session或202 Operation | manage+writer；provider=cursor时由下述Cursor工厂创建；其它provider保持原适配/明确不可用 |
| GET `/v1/sessions/{id}`及Manifest入口 | 原Session/Manifest | 稳定session_id +真实native_protocol/state/capabilities决定GUI，不凭标题 |
| POST `/v1/sessions/{id}/resume` | 原SessionResume →200/202 | 已活实例只附着，不重复spawn；已停实例仅按登记native ID恢复 |

实际page_token须为上一页响应的合法opaque token，按RFC3986编码且仅解码一次。WorkspaceList的providers表示已验证可用的backend/launcher，不证明已登录或已启动模型；空列表合法。目录只含workspace_id/display_name/providers，不披露cwd、socket、进程argv或secret。

每页workspace_id必须唯一，跨页同快照不得重号；display_name为NFC非空展示文本，不作为身份或路径。主机注册表将workspace_id稳定绑定授权canonical cwd与明确tmux socket/session锚点；同cwd在多个tmux目标时分别有可区分目录项。目标消失时失败/刷新，不改选默认socket。服务端从既有catalog/nodeprobe确认可用锚点、官方agent绝对路径/版本/所有权，再创建privateRoot。

用户显式创建后：持久create意图/operation_id与Corral session_id → `OpenStore` → `NewTmuxTransport` → `cursorprovider.Start(NewSession=true)` → 绑定native session ID/instance与pane所有权 → 持久Session/Operation并发布Ready。3s内返pending，startup≤15s后给可见成功/失败/unknown。手机断开不取消这个事务，也不再次session/new；崩溃发生在native创建后/身份持久前必须标unknown，不能当“没创建”再spawn。

M4需补充最小host-only binding持久移交：native new/load返回并校验ID之后、Ready发布/允许prompt之前，由新增可选`Options.OnNativeBinding`回调将真实Corral/native/instance绑定交HostFacade持久提交；回调返回error则startup失败且保留unknown边界。transport另提供只读pane/binding/PID所有权快照，不读私有Go字段、不从窗口标题猜。nil回调保留已验离线调用行为；这些新增host API独立测试，不直接marshal为wire。两端以授权Corral ID操作，不接收native可执行路径/CLI参数，也不把TUI的force/yolo选项搬进GUI。

**PG-01创建顺序增量生效：** [Native pane预约与启动门](../contracts/ADR-M4-NATIVE-PANE-RESERVATION.md)要求host先fsync预约并发布全入口guard fence，才可CreateWindow；首次进程只能等待私有permit，pane/binding/PID-birth/I/O持久绑定后记录ReleaseIntent，再且仅再释放一次native启动许可。不能等NewTmuxTransport返回Lease才登记，不能先启动agent再打marker，也不能用SIGSTOP/延时冒充授权门。恢复按阶段及socket/server incarnation处理，ReleaseIntent后不确定即unknown/RecoveryRequired；热路径每键零tmux fork。PG-01/BS-01各自公开12项附加验收义务，原23项不被替代。

本轮显式SessionCreate建立的ACP pane登记为host-managed lease，UI说明其寿命由主机管理；任意既有TUI/用户外建进程不属该lease。计划退出时HostFacade可在**已证实空闲、无未决交互、native ID/历史已持久**后，按socket/pane/binding/PID逐项相等执行独立StopOwnedNative并等待真实退出，记录Stopped，再释放transport/store。不要改M1 `Transport.Close`的“保留native”语义或让手机离页触发kill。空闲退租使下一次daemon启动能以已知ID新建ACP进程并load；在飞/身份不符时不擅杀、不并行spawn，走下表RecoveryRequired。

### 3.2 实例注册表与恢复状态机

| 注册状态 | 事件/前提 | 原子/有序动作 | 结果 |
|---|---|---|---|
| Absent | 显式create且授权 | 冻结operation/payload/workspace绑定，分配一次session ID | Starting |
| Starting | 同operation重到 | payload一致 | 返回同pending/结果，不重复pane/agent |
| Starting | 真实native握手完成 | 同绑定，记录native ID/instance与进程所有权已持久 | Ready；网络发布晚于持久提交 |
| Ready/Streaming | 新viewer/open | 资源授权有效 | 附着唯一实例/历史，不启动另一个agent |
| Ready/Streaming | viewer断线 | 仅连接关闭 | detach读订阅、fence该client写者；host继续归档 | 原状态 |
| Ready | 计划daemon退出且host-managed lease空闲 | 无active turn/未决交互、绑定与历史已持久 | StopOwnedNative逐项核所有权并等退出，记Stopped；失败不伪称已停 | Stopped或RecoveryRequired |
| Terminated/Stopped | resume | 真实已停证明、已登记native ID、revision/operation有效 | 新ACP进程+session/load；同Corral session ID，新instance | Starting；失败不改session/new |
| 任意 | daemon重启发现旧owned native仍活/旧turn未决 | 没有可验证的重新接管或停机证明 | 保留历史、旧操作unknown，禁止另开并发writer/重复prompt；显式可见恢复原因 | RecoveryRequired |
| RecoveryRequired | 经独立验证可接管，或明确管理动作已停止旧owned实例 | 身份与活跃任务/外部效果边界记录充分 | 再执行确定的load路径；旧操作不冒称撤回/完成 | Starting或仍RecoveryRequired |
| 任意 | archive/离页 | 不等于kill/abort | 只改元数据或本地读取 | 实例寿命不变 |

`NewTmuxTransport`现状不支持原地接管既有ACP pane；不能在任务书里假设“重启再initialize就好了”。M4执行席必须用官方native版本探针验证所选择的接管/显式停旧后load流程。无此证据，保持RecoveryRequired且界面能解释、管理，不自动spawn第二个。正常计划部署尽量在已管理实例空闲/账本已flush时执行；用户允许重启daemon并不等于允许无声杀掉原生在飞任务。

已登记GUI的历史以主机archive为正本。session/load会在返回前重放历史；M4 host事件必须区分startup replay与新live片段：补最小有序provenance/boundary字段或宿主staging，不靠相同文本猜重。已拥有archive的会话不将load replay盲追加成新消息；保留校验/审计，历史外部变化无法证明齐全时history_complete=false并说明。旧instance审批/问卷不能在新instance重新可写。无稳定native ID的未登记TUI历史导入另案探针，不假冒本轮必有能力。

### 3.3 内部事件到window：坐标与CAS不能直接透传

HostFacade拥有一个adapter的唯一投影消费者，不受手机是否订阅影响；禁止每个viewer竞争读同一个Go channel。**startup接线不能晚：** 现有Start在返回前已同步投影replay，Events仅64槽，单纯Start返回后再drain不能被当作长历史接入方案。M4增加可选host-only `Options.EventSink`（类型`func(Event) error`），在Start之前装好，投影顺序与错误向上语义不变；配置sink时只向sink交付，不双投到无人读取的Events，未配置时保留原Events行为。sink不调用adapter的State/Close/Done等待制造重入锁循环；只能做受限、可判结果的投影移交/持久操作，不能等手机或网络。历史replay按§3.2 staging/去重，队列/临时磁盘/耗时有预算且失败可见，不能无界加内存。Tester须用超过64条的startup replay检验该接线；这属于M4新增宿主seam验收，不把原组件验收扩大解释。实例关闭等Done/消费者结束后才关Store。

**IJ-01增量正式生效：** 合法50×1KiB突发已出现NF-01 deadline红测；[Ingress Journal签署](../contracts/ADR-M4-INGRESS-JOURNAL.md)允许EventSink只做有界、严格顺序的**durable-on-return**交割，再由唯一projector投影。A/D/P与固定F分开，公开Ready/Operation、HTTP/WS终态与下一Prompt均须过真实持久投影屏障；Host.Operation不得绕过它直接采信adapter terminal。File.Write/page cache不算交割，未另签durable fence前不授权buffered-success/group commit。Client队列/NF-01 3s与原红测不改，native Store在Sink前的I/O仍须测量；不能仅换异步就宣称修复。

| 内部事实 | wire投影 | 必须持久的关联 |
|---|---|---|
| text片段（role、turn、Resource） | 有序text/resource ConversationItem；同连续文本段可replace，不每token建气泡 | turn+段边界→wire locator；使用完整Resource读取/拼接，不只拼4096 preview造成丢字 |
| card新建/更新 | ConversationItem.content.card | internal card ID→wire locator/revision + internal revision；所有内外header一致 |
| state/Manifest | provider_state及授权GET | instance、真实capability、active turn；scope与provider能力分别记录 |
| TurnOperation/交互决定 | CTR-03 Operation/最终Card | operation_id、payload摘要、phase/outcome、过期与native_delivery；不能直接marshal内部phase |
| 大内容 | 授权Blob/event_ref | hash/size/MIME、session/workspace引用与保留；逻辑path真的有HTTP服务 |

**两套counter明确分开：** adapter内部card counter不是主机事件seq，也不能和主机文本locator混用。HostFacade分配统一递增wire locator/revision与连续seq，并持久保存到internal card revision的映射。公共CAS收到expected_revision后，在同一锁/事务读取映射、核当前wire revision/instance，再把对应**内部**revision传给`Decide`；Recheck在native写入点再次核writer/授权/实例。不能把重编号后的wire revision原封传给adapter导致永远冲突，也不能为了通过而绕过内部CAS。

文本段在tool/thinking/turn边界正确结束；M0 NF-01仍决定native通知处理完成与turn闭合，HostFacade不能因HTTP prompt已返回就封口。user prompt以同operation入账一次；native echo与本地待发送行须以真实operation/provenance关联，不用文本相等做全局去重。load replay无turn ID时不得套入下一轮。

归档以可索引磁盘结构完成CTR-04 O(log N+page size)、H快照+60s token、订阅H+1无缝接续、删除墓碑/保留边界。先落投影/事件/资源引用与checkpoint，再发布；WS≤16KiB，超大事件先授权HTTP再按序应用。内部8192-entry store的安全退休必须在主机副本持久/引用可达、幂等/未决交互不受损后进行；没有退休接口则以小增量补并测崩溃边界，不能增加内存slice假装百万历史。

### 3.4 必须实际挂载的端点与调用

| 入口 | 正式类型/内部调用 | 有限结果与安全边界 |
|---|---|---|
| `/v1/auth/challenge`、`/complete` | CTR-01双签/持钥/HMAC pair | 真TLS pin/client注册/5min token，不复用长期legacy token |
| `/v1/identity/candidates`、`/rotation`、client撤销 | 原identity/router类型 | 受信发现、轮换、撤销；host_id不变 |
| `/v1/workspaces`、`/v1/sessions`、`/v1/sessions/{id}`、`/v1/sessions/{id}/provider`、`/v1/sessions/{id}/resume` | §3.1及CTR-05 | directory/Session/Manifest/Operation；只读GET不spawn |
| POST `/v1/conversations/{id}/window` | WindowRequest/Response | 真实索引页；首32/64KiB；path/body/session/授权一致 |
| GET `/v1/conversations/{id}/items/{locator}` | ConversationItem | 404/410区别；同快照/当前策略按契约，不能越权 |
| GET `/v1/blobs/{sha256}` | 已授权Blob字节 | 同host/session授权、size/hash/MIME/Range；不能裸露整个store目录 |
| POST `/v1/questionnaires/{id}/decision`、GET同id | QuestionnaireDecision→`Adapter.Decide` | input/current-writer/CAS/expiry；answers仅广告option_ids；200或202 |
| POST `/v1/approvals/{id}/decisions`、GET同id | ApprovalDecision→`Adapter.Decide` | approve+CAS；schema无instance字段，由宿主绑定补齐内部Decision，不新增wire字段 |
| GET `/v1/operations/{operation_id}` | HostFacade账本+adapter事实 | 只读；not_applied/applied/unknown不混，超时不重执行 |
| common WS provider_command | `BeginPrompt/Cancel`或真实已实现action | expected_instance校验；Abort只有真实native cancelled才能说取消成功 |
| common WS window与flow/heartbeat/path消息 | 原1.1完整wire | initial64KiB、累计credit≤256KiB、gap/reset/epoch fencing；urgent不饿死 |

Manifest正式入口是CTR-05的`/v1/sessions/{session_id}/provider`，不是另起`/manifest`；不能写客户端专用的近似URL。`HasQuestionnaireResponder`来自已认证、有能力且获该session响应权限的viewer注册表，不是“任何旧客户端在线”。动态观察到questionnaire/approve/thinking后更新真实Manifest；连接能力表示端支持协议，Manifest能力表示native可用，两者不可混。未实现model/config/artifact/clone/usage不广告；Thinking依旧无虚构Token，自由文本仍显式取消问卷后普通composer发送。

### 3.5 退出与停机

CommonHandler先停止新意图、fence写者并给未决有限结果，再停止订阅/flush主机archive、处理实例生命周期、等adapter Done后释放Store锁；不以HTTP server Shutdown自动等价于WS都已关闭。端WS断开不停止native；daemon退出的owned控制helper/pipe/fifo和用户native进程分别列清，不能把保留的用户进程称为孤儿清掉，也不能把本应退休的自建helper留作泄漏。所有关闭等待有deadline，无法证明外部结果保留unknown和恢复记录。

## 4. 工作包C：Android真实页面与ports

### 4.1 单owner与导航入口

在ServiceWire边界落实CR-01/DR-01唯一HostConnectionOwner：LegacyDriver复用原Core manager，CommonHostDriver真走TLS/auth/profile/prepare/commit；exclusive仍互斥，显式COMPAT_DUAL各槽≤1且独立lease/代次/凭据/端点/状态。service/network/退出由同一owner分派，切tab不互断连接。现有getter/pump/decorator不能创建第二legacy manager、抢listener或把common状态写进旧config/uploadBase；保持Maven pin与legacy默认。

导航区分本地`LegacyRef`与`CommonSessionKey(host_id,session_id)`，不将UUID拼成假的tmux ref。工作区入口从授权目录取ID，创建按钮调用SessionCreate后轮询同Operation并打开Session；结果unknown只对账，不自动再次create。已登记GUI从SessionList打开；恢复按钮调用SessionResume，不在页面首次组合中偷偷启动模型。

**SessionRoute.kt最前面的分支规则：** 在任何`ConversationCenter.hub.session(ref)`、`ensureSessionConnection`、`createSessionViewModel`及ServiceWire.manager副作用之前，用可信导航/Session/Manifest选择common。只有profile=1.1且有read权限，Session.provider=cursor、Manifest.native_protocol=acp且绑定有效时进入新`CommonConversationRoute`；metadata加载中显示缓存/明确loading，不先建TUI“兜底”。provider=cursor本身不足以证明ACP：普通Cursor TUI仍走terminal。曾证明RPC的会话断线不自动改raw输入到ACP pane。

已有SessionViewModel保持Legacy终端职责；新增CommonConversationViewModel组合已有surface组件，不把终端VM改成Cursor解析器。本轮Pi/传统终端继续走自己真实运行的Legacy槽；只有以后完整bridge并明确选择common-only的会话才用terminal_stream_v2/Pi规范化port。host有common能力不是迁移所有会话的依据，见§6/DR-01。

### 4.2 真实port对照（使用现有接口，不重写离线库）

| 已有接口/方法 | M4实际实现 |
|---|---|
| `SurfaceReadHost.authority()` | 从CommonHostDriver的已认证host/profile/readable/epoch和已校准serverNow取值；不是UI猜ready |
| `window(request,epoch)` | 同host授权POST，带profile/epoch，严格字节预算/timeout/no redirect；响应原始字符串交SurfaceCodec |
| `subscribe(request,epoch,receive)` | 发真window_subscribe，等待合法window_ready/处理reset；Event/Reference分派，close只本地unsubscribe，不abortnative |
| `acknowledge(SurfaceCreditReceipt)` | 以持久连续seq发flow_credit；实际完整frame字节去重归还，不能每卡/重复回调重复授信 |
| `blob(path,epoch)` | 同可信host的授权流；2个bulk共享额度；SurfaceBlobResponse保留status/MIME/redirected/body，交现有hash sink校验 |
| `SurfaceCheckpointStore`/`SurfaceBlobSink` | app-private原子落盘，content/tombstone/cursor一事务；完整校验后才发布privateHandle；8MiB/1000item/全局256MiB约束 |
| `SurfaceActionHost.authority/currentCard/acceptCard` | 当前stream/instance/writer/scopes、连接能力与真实Manifest能力；统一revision reducer，非每按钮单独JSON状态 |
| `decide/operation/refreshCard` | §3.4正式HTTP路径；ActionReply的host/epoch来自该请求上下文；200/202/Error结构完整校验，再交Dispatcher |
| `SurfaceActionLedger` | app-private原子pending记录；恢复先查原operation，所有payload/答案不进日志 |

现有SurfaceIncoming不应接收不合法event_ref/错epoch后假装成功；port负责校验完整wire，库负责窗口/卡片语义，两层边界清晰。若需要补齐owner通知/Manifest刷新等接口，采用最小可编译增量，保留既有离线测试，不复制第二套reducer。

### 4.3 页面组合与真实交互

新CommonConversationRoute沿用既有主题和LazyColumn/reverseLayout、稳定ItemKey与PerfTrace。消费session.state中的真实snapshot，text/resource/card分别呈现；卡片调用现有`RichCard(card,palette,presentation,onIntent)`。CardPresentation按CardKey保持，不随revision重建，校准时间与activeVisible由页面/owner提供，不另起每卡timer。

- Toggle/OpenDiff/选择仅改展示草稿；ReadResource走HostSessionFacade.readBlob+私有sink后显示已验证内容/明确错误；CopyRaw区分完整与预览。
- Submit/Skip/Cancel/Allow/Deny构造DecisionTarget，统一进已有ActionDispatcher；同步records到presentation锁/错误；WS卡片与HTTP回应都进同一SurfaceStore/dispatcher观察，不能收到旧200又解锁。
- 普通composer发正式ProviderCommand.prompt并用同operation ID对账；不调用Pi `get_state/get_commands/steer`。Abort只发正式abort，不向ACP pane塞Ctrl-C。
- Questionnaire无自由文本答案；显示明确降级入口，取消确认/本轮可发送后由用户手动发普通消息，不自动串发cancel+prompt。Thinking只显示公开原文/真实耗时，无Token估算。
- 退出/旋转只detach本地读；VM/owner寿命分开。Reading锚点、草稿、pending操作恢复；服务端新instance后旧审批不可继续。曾就绪后重连不清成空屏、不回退TUI。

## 5. 工作包D：Desktop共享Web接线

现有`app.js.openSession`总建xterm SessionPage。改为按可信Session+Manifest建立`StructuredSessionPage`或原terminal page；tab缓存键含host/session/backend，不能把common UUID当legacy ref复用。新页面组合现有`HostSessionFacade/StructuredSession`、SurfaceStore/ViewportReducer、ActionDispatcher与`surface-cards.js.RichCard`，不在DOM里另写协议/重试算法。

RichCard实例按card_id复用，revision时`update`，离开/删除时`destroy`；text/resource/unknown分别处理。DOM只用textContent/createTextNode；按钮意图交Dispatcher；窗口虚拟化/锚点补偿与Android同义。WS/HTTP/Manifest刷新与Node单测使用同一ports，不将fetch藏在卡片里。

common生产平台用Tauri窄桥：系统安全存储中的client key生成/签名、配对验签/信任上下文，及仅已配对host句柄/允许路径的TLS pin、Bearer、受限WS/HTTP send/read/close/cancel；Rust内无卡片/Provider业务。授权材料不进URL/日志/DOM。共享HostController按DR-01管理legacy/common明确槽并按SessionAddress选路，不为每tab new连接；桥与JS两侧有队列/字节预算、epoch fence及终结回调，不因IPC无限缓存。

**纯浏览器边界：** 标准WebSocket不能设置Authorization，普通JS不能读取TLS SPKI。M4不悄悄加cookie票据、query token、伪auth首帧或关闭TLS校验；浏览器用注入fixture transport验证共享业务，真正Desktop用Tauri桥验证生产认证。若用户另要求纯浏览器也生产直连，必须独立正式认证增量，不能把那项未实现冒充本轮Desktop失败或假成功。Tauri构建走CI/授权远端，不在Mac执行Cargo。

## 6. 工作包E：兼容与放量隔离

“100%隔离”指legacy wire/路由/默认行为不被新profile改写，不是声称无需做旧功能回归。旧客户端继续明文原入口；新common为独立parser/连接表/流控/handler，共享主机注册与授权过的底层服务而不共享legacy解码状态。

| 组合 | M4必须实现/验证 |
|---|---|
| 老Android/Web+Pi/Grok/Cursor TUI | auth/list/subscribe/input/resize/二进制/通知/conversation_v1完全走旧支；不开common实例 |
| 新common+Cursor ACP | 真1.1 Session/Manifest/window/rich/action；不碰Pi gui-worker |
| 新客户端同时用传统TUI（含Cursor TUI/Grok） | 当前走原Legacy槽；未来完整bridge才可common terminal_stream_v2，不把未知字节塞SurfaceCodec |
| 新客户端同时用Pi结构化会话 | 当前走原Legacy conversation_v1/guirpc；未来完整规范化桥后才能迁移，绝不把Pi raw event当common Card |
| v1 common viewer+1.1交互 | cursor/new卡按既定read-only fallback；旧端看消息不取消有资格的新端问卷 |
| 双端1.1 | 每client/host各自唯一writer；共享交互CAS一胜一冲突，非主机全局只允许一台手机 |

**DR-01正式授权限定COMPAT_DUAL：** 同host唯一owner可保留原legacy连接处理旧Pi/Grok/TUI，并管理一根common处理Cursor GUI，稳态各≤1/合计≤2；不是私开自治旁路。完整legacy桥不再是当前Cursor可用前置。仅未来关闭legacy槽/全局common-only仍须全桥门；受控兼容模式通过安全/混合场景/后台通知与真实性能门后可作为正式M4交付。private ACP pane必须由服务端guard禁止legacy raw控制。

## 7. 无模型真实网络回归与实机验收

### 7.1 双轨目录与隔离

Developer只读本正本、公共Schema/fixtures与既有公开生产API，不读Tester私有suite。Tester在独立工作树实现`server/acceptance/cursor_m4/`外部suite、Android `app/src/androidTest/java/dev/agentmirror/app/conversation/surface/SurfaceM4NetworkAcceptanceTest`、Web `web/test/m4-*.test.js`与`web/test/e2e-m4/`。Leader/Runner在第三个组合验收树汇合；Developer只获用例ID、语义复现、脱敏断言与退出码。

真实network fixture必须使用同一daemon组合根/Options构建真实TCP/TLS/HTTP/WS，不是手写一组返回卡片的假handler。测试注入native factory/clock/discoverer，fake executable通过私有tmux运行合法ACP，fixture宣称cursor_login只为合成测试；测试入口不编进/不暴露给生产agentmirrord。native fixture目录/版本/hash与production官方可执行路径严格分开，生产拒绝从请求/不受信env覆盖执行文件。

私有stateDir/socket/工作区/端口全部在`.team/nodes/cursor-m4-tester/`，监听127.0.0.1:0或明确测试端口，绝不9900；tmux -S创建后立刻list-sessions自检socket，测试只清自建资源。child env用allowlist排除真实provider凭据，不输出环境/认证原文。fixture可断言零外部模型HTTP、零真实CLI调用。

### 7.2 必须执行的公开场景

| ID | 实际触发/故障 | 断言与证据 |
|---|---|---|
| M4-01 | 同测试端口明文legacy与TLScommon并行连接，分片首字节/慢客户端 | legacy字节无损、common真TLS；分类有界/超时；不互读/不阻塞Accept |
| M4-02 | 本地pair-v2管理入口→QR v2→challenge/complete→Bearer，Android26/当前系统两算法、错pin/签名/client/撤销/旧token | 真安全上下文/物理认领可用；legacy token不能伪造host_identity_v2；秘密不落输出 |
| M4-03 | common首包v1/v1.1/未知profile、超16KiB、伪auth帧 | 精确路由/拒绝；旧codec保持旧行为；3s内可见结果 |
| M4-04 | profile_ready后立即写、首次prepare/commit、迁移旧epoch | ready仅只读；writer真实激活；执行点再次fence；两client独立 |
| M4-05 | 授权workspaces→SessionCreate，快速双击/超时/断线重试同ID | 正式opaque workspace，最多一个session/pane/agent；unknown不再次create |
| M4-06 | native未登录/官方路径失效/workspace锚点消失 | 有限真实失败；不静默登录、不force、不猜default socket，不影响legacy |
| M4-07 | adapter发长文本/Tool/Thinking/card，32项首屏+实时replace | 真端点/索引/Blob可达；Text不是preview丢字，header一致，64KiB首屏预算 |
| M4-08 | snapshot H后更新/删除、分页晚到、gap/zero credit | H+1无缺口；持久后ack，credit不重复，urgent不饿死；旧页不复活 |
| M4-09 | 内部card counter与主机文本locator交错，wire/internal revision不同 | 序列正确，真实Decide仍可成功；旧wire CAS确实冲突而非被绕过 |
| M4-10 | fixture native反向questionnaire与permission，Android/桌面各提交/拒绝 | HTTP→HostFacade→真实反向RPC→native fixture收到精确option；无复制假成功 |
| M4-11 | 双端抢决定、WS终态早于HTTP旧结果、expiry/instance换代 | 一胜一冲突；不能回滚/解锁/自动换revision重投；native_delivery独立 |
| M4-12 | 202/连接丢失/写入后崩溃、重连query operation | 只查原ID；未知外部效果保持unknown，无自动重复prompt/审批 |
| M4-13 | Blob跨session/host、Range/hash/size/MIME/redirect攻击 | 授权隔离、有限错误、无跨源Bearer；局部下载不冒充完整hash |
| M4-14 | 空闲managed lease退租后私有daemon重启/GUI恢复；另测busy旧pane仍活、load无sessionId回显 | 空闲真恢复原native ID/历史；CL-01合法；busy不误杀/duplicate，旧turn未知不假完成；恢复边界可见 |
| M4-15 | 超过64条startup/load replay与live交错，旧archive已有同消息 | Start期间sink已可用、无无人消费的队列溢出；replay不重复追加/不串下一turn，staging有界；外部历史无证明则标不完整 |
| M4-16 | 100万索引历史/超1MiB正文、容量/磁盘故障、内部安全退休 | 不读全库；真保留边界/资源引用；满盘失败不静默丢记录 |
| M4-17 | SessionRoute进入Cursor GUI时触发service/network/manager getter | 来源路由先于错误副作用；exclusive原单槽不变，DR-01 compat各槽≤1/合计≤2，不伪READY；Core hash不变 |
| M4-18 | UI实际发送prompt→native fixture推卡→问卷/审批→结束 | Android screenshot/视频及Desktop真实WebView；host/operation关联，无仅fixture直喂UI |
| M4-19 | Reading流式、分页、资源/折叠、后台重进与旋转 | 原锚点≤1dp、草稿/展开保留；不白屏/不抢尾，后台无ticker/永久轮询 |
| M4-20 | 混合Pi/Grok/TUI/通知/多tab+新Cursor | §6全部适用行通过；新profile不破坏原首帧/鼠标/尺寸/快捷输入 |
| M4-21 | 私有部署无监听、错PID/错二进制、状态存储不兼容、argv含空格 | 部署guard真恢复已知好版本，不碰生产；不泄argv，回滚不只看端口 |
| M4-22 | 真官方Cursor已有登录，界面显式创建/发最小prompt/中止/重开 | native binary/version+真实服务端关联、双端可操作；与无模型fixture分列 |
| M4-23 | Release签名、实际安装/升级、115上传后回读 | 签名/文件SHA/size一致，用户可用路径与安装后连接/打开证据齐全 |

Reviewer仍按场景+确定性REPRO举证，Tester独立复现后才改修；不能复现只有一次修正机会。测试时序用channels/受控clock/明确barrier，不用time.Sleep假造通知/turn完成。应用层没有token指标就不展示，native未产出的card不能造一段事件冒充真实观察。

### 7.3 测试/构建入口与性能门

在组合验收树中，suite尚未交付/环境缺失不得以跳过视为绿：

```bash
(cd server && go test -count=1 -race ./internal/cursoracp ./internal/cursorprovider ./internal/api)
# 新目录由M4开发/测试工作包落地后运行
(cd server && go test -count=1 -race ./internal/hostfacade ./internal/commonapi ./internal/portmux ./acceptance/cursor_m4)
./gradlew :app:testDebugUnitTest --rerun-tasks
./gradlew :app:connectedDebugAndroidTest --rerun-tasks -Pandroid.testInstrumentationRunnerArguments.class=dev.agentmirror.app.conversation.surface.SurfaceM4NetworkAcceptanceTest
(cd web && npm test && npm run build)
python3 server/docs/tools/validate_m4.py
python3 server/docs/tools/validate_v11.py
python3 server/docs/tools/validate.py
```

Go用1.26.5及仓库依赖，不升级依赖掩盖行为。Gradle必须真实执行，JDK17/SDK按仓库配置。Tauri壳在官方CI/授权远端构建，记录commit/lock/二进制hash，Mac不跑Cargo。现行archwiki strict-t3必须PASS；M4新任务先登记write_scope并运行basegen，不能把“无任务登记”伪称知识基底已完成。

Leader先前仅豁免离线组件/单测的环境闸；M4真实端到端/性能验收须先治理环境并过`sh tools/perfbase/envcheck.sh --gate`，UNJUDGEABLE仍不可判。前置不满足时可继续离线/契约/编译工作，不停在等待，但不签发端到端或性能通过。按原CONTRACT同批三夹具四段A/B/A/B、B/A≤1.10执行，三规模冷热各30次、真实首帧p95<100ms受REQ-03网络档位约束、Reading≤1dp/60Hz p95≤16.7ms。不能用骨架首帧、无效null基线、Node单测或本地LAN绿替代用户真机蜂窝中转“秒开无空白”。

## 8. 生产9900部署：现有helper + 必须先完成的安全guard

### 8.1 已确定的helper能力边界

`tools/swap-prod-daemon.sh`会备份现二进制、从旧进程读取启动参数（不打印）、kill后等待、覆盖并重启、再核9900监听。它不是socket activation/零中断滚动：代码含kill与固定等待，客户端必须按协议重连并对账，不能描述为零丢失/零停顿。

**真实隔离复现：** 用只返回失败的lsof stub运行helper `--rollback`，退出1并输出“:9900上没有监听进程”。初始PID检查发生在选择备份之前。因此新daemon若起不来，helper提示“立刻--rollback”本身并不能恢复。收据见 [m4-preflight-boundaries.json](evidence/cursor/m4-preflight-boundaries.json)；未查询/操作生产。

**生产前置G-DEPLOY：** 单独小工作包补一个一次性Operator deployment guard（建议`tools/m4/deploy-guard.py`），必须先在私有daemon/failure injection跑M4-21。保留既有swap helper作为实际替换动作，不为这次架构任务现在就改/跑生产脚本。

Guard最低语义：

1. 确认9900恰好一个旧PID、已知可执行文件/host_id与配置根；以OS原始argv接口或已验证的启动描述无损取得启动参数，**只在受限进程内存**使用、不echo、不写文件/日志。不能把模型读到的argv重新拼接；原helper的ps字符串+shlex并非任意空格/引号参数的无损序列化证明，私有测试须覆盖该边界。
2. 备份已知好binary与兼容状态快照（加密材料保持原权限，不做内容日志）；记录公有SHA/旧PID/版本/路径，固定这一个回滚目标。状态迁移必须可逆/读兼容；否则不得热替换到只能前进的schema。
3. 先冻结DG-01的旧基线/候选必需协议集，通过DG-02无损兼容预检后才调既有`sh tools/swap-prod-daemon.sh`；全过程禁set -x、禁外层打印环境/原始argv。新PID必须与旧不同，旧PID退出，新exe路径/SHA等候选，9900确由新PID监听；候选按DG-01核legacy+common1.1，不能只检查任意进程占端口。
4. helper失败/新进程无监听时，guard仍拥有旧启动上下文：在确认目标身份且无其它owner后恢复固定好binary并执行旧argv；不能再依赖一个不存在的9900 PID。若新进程已活但健康检查失败，只停guard启动且身份匹配的新PID，不能杀端口上的陌生进程。
5. 回滚后再次核PID/二进制hash/host_id/状态兼容及**旧基线冻结的必需协议集**，不是一概要求旧版common健康，见DG-01；不能仅打印rollback成功。guard有限时退出、无常驻守护/孤儿、不留含秘密argv文件。不要连续`--rollback`在好坏版本之间翻转；固定好版本而非“最新备份”推测。

这一门是我方部署工具缺口，不是编排框架调查任务；不要求框架队修复。guard开发、网络/客户端/签名工作可并行，绝不因此停掉整个M4。

### 8.1.1 DG-01 · 首次上线与回滚的预期能力集

**裁定：首次旧基线可仅legacy健康；候选必须legacy+common1.1双绿。回滚以恢复旧基线为成功，不以完成候选升级为成功。** 不改变安全/身份/状态兼容门。

定义`L=legacy`、`C=corral_common_v1_1`；`B`为替换前冻结的旧基线必需协议集，M4目标`T={L,C}`。三个阶段的规则为：

| 阶段 | 必需集 | 首次B={L}的例子 | B已为{L,C}的例子 |
|---|---|---|---|
| baseline（替换前） | B | legacy_ok=true即可；common=false不是该版本的失败，不称common已绿 | legacy与common1.1都必须true |
| candidate（候选起后） | B∪T | legacy与common1.1都必须true | 同左，不因首次模式降低目标 |
| rollback（固定旧版恢复后） | B | 恢复legacy及旧身份/二进制/状态即符合回滚健康集，common不要求 | 必须恢复common1.1，不能退成仅legacy |

`B`不从“common探测失败/timeout”反推。必须在任何停机/覆盖/迁移之前，由已验证的历史部署/发布收据确定；首个缺少该记录的旧版，可由Operator显式`--baseline-profile legacy_only`认领，绑定实际旧binary SHA、host_id、健康probe SHA及授权记录。双协议旧版用`legacy_common_v1_1`。缺少可用期望来源、版本身份不匹配或与已有该SHA的common支持记录冲突，fail-closed；不可加自动legacy-only fallback或skip-common绕门。

冻结收据记录`baseline_required_protocols`、`candidate_required_protocols`及来源身份，执行中不得修改B。候选必需集固定含L/C，不接受通过CLI将其改为legacy_only。成功applied的新版本须记录其已验证协议集；以后以该SHA作基线就不能再用首次上线例外删掉C。

**健康probe交接规范：** Guard在受限stdin/内存输入中明确传`phase`（baseline/candidate/rollback）与该阶段`required_protocols`；probe不能自己选择更弱集合。`legacy_ok`、`common_ok`须为真正JSON boolean，host_id精确匹配。`common_ok=true`的含义必须是已验证的corral_common_v1_1真TLS/pin、认证与profile/所需read能力健康，不是端口通、证书能读或仅common v1；由已审查且SHA固定的probe负责协议事实。无common要求时可不探测并返回common_ok=false，收据标`not_required`，不得将其标成已验证通过。probe退出0仅说明所有**必需**检查通过；超时、非法JSON、身份错、必需项缺失/非boolean、probe内部异常一律失败，不能当“不支持”。原来无条件以dual返回非零的probe也须同步阶段化，不能仅在Guard里忽略其错误码。

候选首次没有已登记GUI session时，common读健康可核正式workspace/session-list的合法空结果与受控NOT_FOUND，不能为了健康检查启动模型/伪造window。存在已登记授权会话则核其window读；私有端到端window/CAS门仍必须通过，发布后首个真实会话继续完成实际业务验证。健康收据分别标所跑检查，空列表不是卡片业务已验。

结果语义：只有候选全部目标检查通过才`applied`（exit0）；恢复B成功是`rolled_back`（保持非成功部署退出语义，现有exit2可保留），明确目标common未上线。基线不健康/参数预检失败且尚未替换为`failed`并标生产未变；回滚本身失败则`failed`，不称回滚成功。legacy_only基线回滚成功不准被包装成M4已完全可用。

### 8.1.2 DG-02 · 旧helper argv安全round-trip

**批准Developer提出的fail-closed边界。** OS原始argv为权威，旧helper只在被证明能原样恢复该次argv时可用；这不声称helper能支持任意argv，也不授权写argv临时文件绕过。

1. 原始参数按OS给出的有序byte-vector保存于受限内存，包含argv[0]、空参数和每个字节。使用OS原始argv接口，不能拿ps+shlex的结果当原始真相；不打印/持久化原文、argv_hex、base64或可逆转义串。这些编码不是脱敏。
2. 预检必须模拟**实际固定版本helper路径**：同一ps选项/渲染、shell命令替换去尾LF、quoted printf、实际python3/stdin编码与shlex.split，再按实际exec编码还原byte-vector。比较项数、顺序及逐字节相等；不trim参数、不Unicode规范化、不补引号/合并项/忽略空参数。解析失败、截断、编码不可证、预算超时或任何一字节不同，均拒绝，且发生在helper/kill/覆盖/状态迁移之前。
3. 有空格/引号不等于一律非法；只有该次实际渲染确能相等才允许。反过来“没有空格”也不等于安全：字面引号、反斜杠、空参数、tab/换行等都须走同一比较。shell元字符只作为argv数据，绝不eval/拼成shell执行。
4. helper源码SHA、实际解释器/工具解析路径/locale须与预检固定一致；实际helper取得的cwd与OS原始cwd、argv[0]在该cwd/PATH下解析的可执行文件也要与已认领目标一致。调用前再核同PID/start identity、exe SHA、cwd/argv未换代。目标或helper发生变化即拒绝；不能宣称一次预检消除了所有check→exec竞态。
5. 仍保留OS原始启动上下文作为无listener时的回滚来源，回滚直接执行该byte-vector，不再用helper重建。候选起后再从OS核新进程argv与原向量一致，并核PID/二进制/host/健康；不一致不能applied。身份不清时不杀陌生进程，由既有ownership/rollback规则处理，不能为了报绿放宽检查。

内容无关错误建议`HELPER_CANNOT_ROUNDTRIP_RAW_ARGV`；只记argc、比较是否相等、失败类别、公开二进制/helper SHA，不记参数值或其可逆编码。无法round-trip是当前helper不适用，**不是允许有损上线**。该次部署安全拒绝后，另立一个小任务把helper改为受限匿名管道/直接exec的原始argv传递并独立验证；其它M4开发、测试和出包准备继续，不能停掉产品任务，也不能偷偷绕原helper路径。

### 8.1.3 DG测试交接与证据边界

公开参考收据 [m4-deploy-policy-ruling.json](evidence/cursor/m4-deploy-policy-ruling.json)：实际调用Developer guard的check_health时注入合成host/probe，复现现有无条件dual检查拒绝健康legacy-only基线；另核8个分阶段健康谓词、10个合成shell/printf/shlex流水线样例。所有参数均合成，未查询任何真实daemon/argv/端口，不是修改后Guard上线验收。

Tester在私有suite扩充M4-21，至少覆盖：首次B={L}的预检/候选双绿/失败回滚legacy；已知B={L,C}缺common时必须失败；不能从timeout自降基线/不能削弱候选；回滚状态不冒充applied；byte-vector安全与不安全样例、失败前无kill/copy/迁移、旧helper/source/PID/cwd变更、候选raw argv复核与无listener原始argv恢复。沿原盲测目录/汇合规则，Developer只读这些公开义务和结果，不读Tester私有实现。

### 8.2 候选构建与Operator顺序

候选构建可由执行席在隔离工作树完成，生产操作只交Leader/Operator。以下变量为实际可执行参数，缺值明确失败，不使用秘密命令行：

```bash
ROOT=$(git rev-parse --show-toplevel)
REV=$(git rev-parse HEAD)
OUT="$ROOT/.team/nodes/cursor-gui-m4/artifacts/$REV"
mkdir -p "$OUT"
(cd server && go build -trimpath -o "$OUT/agentmirrord" ./cmd/agentmirrord)
shasum -a 256 "$OUT/agentmirrord"
```

Operator在G-DEPLOY/私有端到端/状态兼容验收之后，确认生产是否有未决native turn并按§3.2处理，然后由guard调用`sh tools/swap-prod-daemon.sh "$OUT/agentmirrord"`。不把未实现guard的伪命令列成可以现在执行的入口。

部署收据必须有：候选commit/buildSHA、已知好备份SHA、旧/新PID、实际exe SHA、9900归属、stable host_id、DG-01基线/候选必需集及各阶段实际检查、DG-02无损预检结论、legacy无模型auth/read/terminal smoke、common真TLS/auth/profile与已授权读/operation查询（无会话时按DG-01诚实标空列表/未跑window）、耗时/短暂断线事实与是否回滚。取令牌/密钥仅在受控进程注入，不输出值；不tail生产daemon日志或读未经净化的argv。部署后先做不启动模型的smoke，真实prompt按已授权场景单独记录。

## 9. Release APK、115交付与真机凭证

### 9.1 签名门G-SIGN

当前app release固定debug keystore，仅供本地性能比较且不可分发。M4不能直接把该产物上传115冒充最终release。Operator须先选择并留授权记录：

- **默认：** 使用已批准可分发的release签名，Gradle配置只通过安全注入/现有受控签名流程取材料，无debug fallback；公有证书SHA与已安装目标的升级证书兼容，versionCode满足升级。秘密不进Git、命令输出或构建扫描。
- **仅明确用户例外：** 如果用户专门授权将某个debug签名包作为私人测试包传其115，凭包SHA/范围记录授权，文件与通知明确标“私人测试，非分发release”，不扩大为以后都可分发。没有该授权就继续其它M4工作，签名门保持未过，不擅自卸载真机旧app/清数据来绕升级失败。

不重新生成/覆盖签名钥，不读cookies/keystore口令原文。使用`apksigner verify --print-certs`只记录公开证书指纹和验证结果，与批准的指纹匹配；有签名不等于签名获准。

### 9.2 构建、安装与上传顺序

先通过M4网络、设备、性能与签名门，再做最终新鲜构建；构建后对**这个确切APK**再安装/打开真实会话，不用上一版debug截图替它背书。

```bash
./gradlew :app:assembleRelease --rerun-tasks
ROOT=$(git rev-parse --show-toplevel)
REV=$(git rev-parse HEAD)
OUT="$ROOT/.team/nodes/cursor-gui-m4/artifacts/$REV"
mkdir -p "$OUT"
APK="$OUT/corral-cursor-m4-$REV.apk"
cp app/build/outputs/apk/release/app-release.apk "$APK"
shasum -a 256 "$APK"
md5 -q "$APK"
stat -f '%z' "$APK"
```

用已安装SDK的apksigner/aapt核package/version/minSdk/签名；工具路径由Runner实际SDK解析，不猜版本目录。明确设备serial后安装并验证保留已有绑定/草稿/应用数据；不使用卸载、降级安装或不同签名强行覆盖用户app。记录该APK真实首帧/GUI交互/重连及daemon关联。Desktop同样用对应新Web资源/Tauri构建，不以浏览器fixture页代替生产WebView。

115仅用本机CLI（不经MCP，不读cookie文件原文）：由Leader确认实际remote目录后上传，再list与下载回读校验。目录不是某个虚构共享URL，上传成功也不意味着生成公网分享链接。

```bash
: "${APK:?set to the exact verified M4 APK}"
: "${RELEASE_115_DIR:?set to the operator-approved existing 115 directory}"
: "${OUT:?set to the project-local artifact directory}"
CLI="$HOME/.pi/agent/skills/115-cloud-cli/scripts/115-cli"
"$CLI" upload "$APK" "$RELEASE_115_DIR" --name "$(basename "$APK")" --json > "$OUT/115-upload-receipt.json"
"$CLI" ls "$RELEASE_115_DIR" --json > "$OUT/115-directory-receipt.json"
"$CLI" download "${RELEASE_115_DIR%/}/$(basename "$APK")" "$OUT/115-roundtrip.apk" --json > "$OUT/115-download-receipt.json"
shasum -a 256 "$APK" "$OUT/115-roundtrip.apk"
cmp "$APK" "$OUT/115-roundtrip.apk"
```

收据原始返回若含临时下载票据，留在app/项目私有artifact权限内，只在最终说明提供目录/文件名、稳定file ID（若CLI真实返回）、SHA/size与安装结果，不把临时cookie/签名URL贴进文档。CLI未登录/失效时有限说明需用户扫码，沿skill已有auth流程，不打印cookie或声称上传过。允许继续其余开发/验证，但上传门未过不得宣布全部交付。

### 9.3 真机可用凭证最小集合

一份脱敏JSON/说明至少包含：source commit、server binary SHA与新PID/9900归属、host_id/公有pin指纹、profile及真实能力交集、APK package/version/certSHA/SHA256/MD5/size、115目录/文件名/实际回读一致结果、设备/网络路径、测试session_id与匿名operation关联、创建/发送/至少一次真实native回复/反向交互验证范围、重连/阅读/首帧结果、截图或录屏路径、所有未验证边界。

不提供Bearer、完整QR、TLS私钥、native argv、原始答案/Thinking。fixture card覆盖与真实native已观察的card覆盖分列；未产出的能力标未验证，不编造Token/响应/文件差异/问卷。

## 10. 可直接派单的里程碑与完成规则

| 包 | 施工范围 | 首个可复核交付 | 依赖/验收 |
|---|---|---|---|
| M4-A 网络根 | common身份/TLS/portmux/profile/auth；main/api组合接线 | 私有daemon同端口legacy/common真握手，不启动模型 | M4-01～04；legacy回归；不等UI |
| M4-B HostFacade | workspace/session注册、Cursor工厂、binding/replay、历史/Blob/operation/CAS映射 | TLS客户端真创建并window/subscribe/decision，无手写假handler | M4-05～16；与A接口公开冻结，Tester不看开发实现猜判据 |
| M4-C Android接线 | DR-01 owner/兼容槽、会话来源导航、Common VM/Route/composer/资源/动作 | 真实测试host点开并双向交互，旧Core hash不变 | M4-17～20；同app模块一个开发席施工 |
| M4-D Desktop接线 | 共用Web owner/page/port、Tauri网络窄桥 | 实际WebView真TLS会话与动作 | M4-10/18/20；Rust CI/远端构建 |
| M4-E 验收/原生探针 | Tester并行私有红测、fixture-native、真实官方Cursor、性能 | 每条有原始值/结果、red→green、新构建截图/录屏 | 不用单测代替设备/真实native |
| M4-F 发布闭环 | deploy guard、状态兼容、G-SIGN、最终APK、115与真机说明 | 私有故障恢复先绿，再Leader部署；最终文件回读一致 | M4-21～23；Operator权限，不交施工席操作生产 |

A/B/C/D可在公开接口/fixtures上并行；C同一app模块不得多人同时改。Tester从开工并行，不等开发完成才写红测；审查席独立做根因/并发探针，发现真实缺陷先复现再改。每包一事一PR，seal后先推分支开PR再评审，本地并线后立刻推main闭环；部署前确认所有需要的提交确在发布谱系上。代码带现行机器可验外骨骼注释与知识闭包，未过的架构/安全门不能靠删判据放行。

**终态定义：** 用户拿到115上那个确切已验证APK，连已更新daemon，在Android及真实Desktop中能显式建立/打开已登记Cursor GUI、发真实消息、看到真实回复/卡片、对支持的审批/问卷作出真实反向决定、断线后对账恢复；旧Pi/Grok/TUI与稳定性能不倒退。只有内部组件绿、网络fixture绿、代码合并、端口绿、打包绿或上传绿任何一个单项，都不是“完全可用”。

本任务书制定阶段只执行文档/Schema离线核验及明确隔离探针；不执行生产替换、Go/Gradle大构建、模型、设备或115上传。后续执行席须为每个实际动作落独立收据，Leader无需重新通读源码才能派单。
