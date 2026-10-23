# DR-01 · M4会话定向路由与受控双协议兼容槽

> **Sol正式裁定，版本1.0.0，可施工。** 新事实表明common尚只注册Cursor，不能以“主机支持1.1”替代“主机全部既有会话已迁移”。本裁定**明确修订CR-01/M4的单物理WS约束**：保留单host owner，但在限定兼容模式授权复用一根legacy连接并增加一根common连接；不是执行席私开旁路，也不是每会话/每Provider一根连接。冻结v1/1.1 wire不改，Core制品不改。

适用当前[M4](../blueprints/CURSOR-GUI-M4-WIRING-SPEC.md)与[客户端CR-01](../blueprints/CURSOR-GUI-CLIENT-SPEC.md)。在本文件明确限定范围内，新裁定优先；其它场景继续遵守原单owner/真实握手/无伪READY/有界关闭约束。已验exclusive模式的单连接断言保留，新增compat模式单独验证，不删旧测试或把所有连接上限任意调大。

[源码与参考路由收据](../blueprints/evidence/cursor/m4-driver-compat-ruling.json)确认当前持久记录/Create仅Cursor、common未广告terminal_stream_v2、owner exclusive切换会关闭原连接且provider路由全局要求Cursor能力。收据的10个路由/8个稳态上限例子只验证规范谓词，不是新兼容模式实现通过。

## 1. 权威结论：按会话语义选择路由，Profile仍是连接级

**本轮正式路线是default Legacy + Cursor GUI Common兼容槽，不全局切换Common，不以全量旧桥移植作为Cursor GUI可用的前置条件。**

| 已由可信元数据证明的会话/入口 | 当前正式路由 | 不能做的事 |
|---|---|---|
| 已登记Cursor GUI，provider=cursor且native_protocol=acp，绑定/权限成立 | CommonHostDriver / corral_common_v1_1 | 不能在common失败时把ACP pane作为raw TUI回退 |
| 普通Cursor TUI | 原LegacyDriver / terminal | 不能只看provider=cursor就误路由GUI或新建ACP替代原会话 |
| 已有Pi结构化会话 | 原LegacyDriver / conversation_v1 / 原guirpc backend | 不能在缺规范化端口时喂给common decoder或静默降成TUI |
| Grok及其余现有终端 | 原LegacyDriver / 原terminal路径 | 不改旧输入/回执/尺寸/滚轮/历史/通知语义 |
| metadata尚不全或仅有标题/provider字符串 | 等可信身份/路由元数据，保留真实缓存 | 不猜UUID、不凭窗口名激活common或杀旧连接 |
| 后续真正完整移植的legacy backend | 只有显式通过common-only门后才可选Common | 不能以具备一两个动作当作全部旧功能已迁移 |

owner的COMPAT_DUAL是客户端传输拓扑，不是Provider的agent/ask/plan、GUI/TUI偏好或原生mode_switch，不向native发送它。每个客户端SessionAddress保存固定来源：Legacy为已验证host+legacy ref，Common为host+Corral UUID/backend binding。不得用全局`hostSupportsV11`、某一tab的provider或最后一次握手结果改写其它会话的路由。单个会话不能按按钮临时把未知动作透传另一协议来碰运气；后续迁移须显式handoff、处理未决操作并原子换路由。common-only配置条件不足时拒绝该配置并保留合法旧路由，不将本次失败的Common写命令改送Legacy。

**Profile不变成逐消息/逐会话字段。** 一根common WS仍只协商一个profile并复用所有合格common会话；legacy WS仍按原auth/codec。新策略是在一个owner中维护两个明确的协议槽，而不是在同一帧流里混装两种wire。

## 2. 受控兼容拓扑：一owner、两slot、有界授权

| owner工作模式 | 稳态业务WS上限（HTTP bulk另按既有额度） | 启用条件 |
|---|---|---|
| LEGACY_ONLY（原默认） | legacy≤1，common=0 | 旧用户/只使用旧会话；不因存在v2记录自动开common |
| COMMON_ONLY | common≤1，legacy=0 | 只使用common资源的明确配置；若声称承载所有旧会话，须先通过§5完整桥门 |
| COMPAT_DUAL（本轮授权） | **legacy≤1，common≤1，合计≤2** | 用户确有Cursor GUI需求，且同一host的两种授权/身份均已验证；复用原legacy manager，不new第二个legacy manager |
| 全host切换/显式退出 | 等实际terminal callback清债；未证关闭的slot不冒充已回收 | 不用isOpen=false/manager.stop调用返回替代物理关闭 |

该授权仅限当前Legacy与Cursor common两个协议域，不扩展到每个Provider/会话/通知/资源下载再开常驻WS。现有path racing/make-before-break的暂态连接按CTR-02原上限、代次和只读准备规则单独记账，不能借compat模式放宽暂态预算、允许多个活动writer或遗留旧socket。

### 2.1 HostConnectionOwner必须真正拥有两个槽

当前ServiceWire.kt的HostConnectionOwner以一个Binding/Mode在enterCommon时stopCurrent并关闭全部Tracked。那是exclusive切换，不能直接用于此模式。app最小增量是：

1. 同一HostConnectionOwner持legacy/common两个独立slot lease、generation、物理债计数、重连/关闭状态；已有legacy ConnectionManager继续归它管理，CommonHostDriver使用common lease。一个slot错误/关闭不撤销另一个健康slot。
2. 保留原enterCommon/enterLegacy等exclusive语义供原测试/明确exclusive配置；新增明确的compat槽激活路径。现有SessionRoute和service/pump选择改由可信SessionAddress决定，不能点Pi时调用“关掉common的全局enterLegacy”，也不能点Cursor时停掉正在工作的legacy manager。
3. 同host切tab只切UI消费者/可见状态，不反复断开两槽、不重启native进程。没有common需求时不额外常驻；已在运行/需响应的common会话按既有有界session/订阅生命周期保持真实reader，不把“离屏”伪称仍有响应端。当前turn/问卷处理与回跳须实测，不能靠虚报HasQuestionnaireResponder。
4. 全host切换、配对对象更换或app显式释放才按owner关闭相应全部槽；晚到回调按host+slot+generation隔离。旧host未确认退出时不将其回调贴到新host。各slot的写入/重连/关闭仍有限可见。
5. 每个slot只有自己的codec/listener/request账本/状态；Common帧不进入Core旧FrameCodec，Legacy状态不被CommonReady覆盖。ServiceWire的legacy ref扇出/manager listener保留，不能抢全局listener槽。

稳态不是两个独立自治连接管理器：foreground service/网络事件/退出仍只有一个owner分派，不另起service、Native Agent worker、token轮询或每会话心跳。所有物理连接/lease都有归属与上限，空闲无固定子进程派生。

### 2.2 身份、凭据与端点不得混用

COMPAT_DUAL要求同host证明，不凭相同IP/名称/端口合并记录。legacy沿已配对token/HMAC identify与现有host路由；common沿已钉扎公钥/TLS及客户端持钥认证。未知legacy host_id须先用原受信identify链确认，不能仅取广播host_id。

两套凭据相互独立：v2 Bearer不装进legacy auth frame，legacy token不充common Bearer；common的read-only scope不因持有另一域授权而自动扩权。旧配对升级增加common记录时保留合法legacy绑定，不覆盖其token/endpoint；新用户只有v2授权时不能伪造legacy访问，须显式完成原legacy物理配对，或使用后来真正完成的common桥。不可从新认证端点秘密导出长期legacy token作为便捷交换。

Common endpoint/route不能覆盖ServiceWire的legacy config.url/uploadBaseUrl/上传token/路径徽标；分别保存并由当前会话读取。HTTP Blob只去其所属可信host/协议，不能将某一槽的凭据发给另一槽的URL。通用host“已连接”不等于所有会话可写，页面状态必须来自自己的slot与会话能力。

common认证/撤销失败不能自动把同一Cursor GUI资源改送legacy。独立legacy授权的撤销/轮换仍按旧域处理，不能谎称一次v2 client撤销已撤掉所有旧token；不得借legacy裸终端进入受保护ACP控制pane绕common权限。

## 3. 当下最低服务端安全补线（不是全量legacy桥）

创建/注册的严格时序、host-only SPI与故障恢复已由[PG-01](ADR-M4-NATIVE-PANE-RESERVATION.md)正式细化：必须before-create durable预约及共同guard fence，native执行前完成持久绑定和单次启动许可，不能用事后marker缩小竞态。该增量授权native reserved-create窄seam，原普通pane创建语义不变。

两槽兼容不要求先将所有legacy ref注册到HostFacade。旧目录/会话继续来自原legacy源，GUI目录来自common；UI用host+source-kind+源ID隔离缓存与tab，不能按title/cwd猜同一会话。

**必须同时保护private协议pane：** common创建的ACP控制pane不能作为普通legacy terminal提供raw输入/resize/close/附件/滚轮/pipe订阅。所有权由创建时登记的reservation/live lease及验证的socket/pane/binding/PID事实判定，不靠窗口标题、客户端provider标志或只从列表隐藏。

最小实现授权api.Server接入host-owned的private-pane guard：公开list不把ACP控制pane冒充普通TUI，cold-ref/缓存旧ref/直接input等入口也执行同一检查；创建到注册期间不能先公开该ref。拒绝用既有受控错误，不泄私有路径/RPC。检查优先用已验证、有界的ownership registry，不在每个按键派生tmux进程或全盘扫描。legacy-only、无common实例的原路径应保持原快路径。合法Cursor TUI与既有Pi模式行为不被这个guard误伤。

这根小guard/wiring属于本轮必要隔离，不等于把整个TUI/Pi移植到common。共同监听9900的TLS/明文分流、DP-01、IJ-01、旧协议codec都保持既定规则。

## 4. 最低bridge规范（明确授权，但不是当前Cursor可用前置）

如果Leader另立“统一common-only/旧会话common访问”工作包，最低桥必须符合以下约束，不能用假wsConn/authed=true模拟一个旧客户端。

### 4.1 依赖方向与复用口

优先在`internal/api`增加窄的`CommonCompatibilityPort`实现hostfacade声明的backend接口，组合根注入。api复用已有catalog/bridge/guirpc服务，hostfacade不反向import api；commonapi只依赖统一facade，不新增客户端→服务器legacy WS。已有legacy Handler继续直接走旧服务，不经新common转译，避免放大回归面。

最小port职责：获得已验证、授权的live catalog binding；订阅/输入/resize/历史对应底层终端服务；连接已存在的Pi guirpc及其真实ready/replay/command回执。不能把HTTP/WS认证当成后台“万能authed”开关；每个common操作都携带其principal/scope/epoch与执行点recheck。

### 4.2 权威身份映射

| 对象 | 规范 |
|---|---|
| legacy ref | 仍是服务端socket+U+001F+pane_id，保持原旧端语义；不直接当public common UUID |
| imported binding key | host_id + 经验证tmux server/pane incarnation + surface/backend身份；Pi结构化还绑定真实managed Pi native session ID/worker身份 |
| common session_id | 为该逻辑binding分配一次CSPRNG UUID并持久；不能每次listing随机生成，不能仅hash ref（tmux重建可复用路径/pane_id） |
| native/runtime instance_id | 真实运行代次变化时更新；daemon/viewer重连不凭空改变已验证逻辑session身份；无法证明连续性则显式reset/不可写 |
| stream/cursor | conversation、terminal、worker原始序列各自分域；worker十进制seq/legacy binary序号不是common locator/seq，需有持久映射/检查点 |
| 旧pane消失/同ref重用 | tombstone旧binding；验证新incarnation后新身份，不把旧UUID授权给另一个pane/agent |
| 多surface同ref | 映射键显式含surface/backend；不得假设一个物理ref永远只代表一个逻辑聊天。Pi可证明同native session的RPC/TUI模式切换保持逻辑身份；不同会话无证明不拼历史 |
| 私密字段 | socket/cwd/pane PID/native控制映射只在host保存，不给Session增加legacy_ref/raw路径等未冻结字段 |

可通过OS进程birth/start identity、socket身份及可信tmux/worker元数据证明incarnation；pid、标题或路径单项都不够。不得读取/记录进程秘密argv做映射。目录仍用既有WorkspaceList/SessionList/Session/Manifest，GET导入已有元数据不能spawn/clone Provider。

**import不是create。** HostFacade.Create可以继续只实现Cursor；桥先被动登记已有legacy资源。不能只删validSessionRecord里的cursor条件，让不满足NativeLease/ACP不变量的记录蒙混通过。新增明确ManagedCursor/ImportedTerminal/ImportedPi记录分支，各有完整校验和backend port；无关字段不伪造，未实现provider动作不广告。

### 4.3 终端桥最低行为

- terminal_stream_v2→经UUID/instance映射的既有bridge，不经legacy网络循环；只在真正实现时协商该能力。
- terminal_subscribe/ready/delta/unsubscribe使用冻结terminal Schema：真实尺寸/mouse/alt/2026种子，snapshot Blob与seq线性化、无重复/缺口，raw块≤8192字节，丢失明确gap/reset。不能把旧binary header直接当新payload。
- terminal_input的input_id、terminal_stream_id、scope/epoch、坐标/模式、单在途/有限结果保持CTR-07；若映射旧reqId，必须有无冲突的有界持久关联，不截断UUID成32位猜唯一。native写结果不明仍unknown，不重放。
- resize/presence/最后订阅尺寸恢复复用已验证逻辑，服务端不新增跨端尺寸仲裁。private ACP pane不能进入terminal桥。
- 旧历史/选区/附件/滚轮等实际功能须有明确等价端口与证据；冻结Schema表达不了的部分另签版本化增量，不能塞进未知字段或用raw JSON隧道绕过。未完成时不要把该terminal route从Legacy改到common。

### 4.4 Pi结构化桥最低行为

复用现有guirpc worker/Unix hello/ready/有界replay，不spawn第二Pi、私有新worker或把原生CLI替换成中间人。worker stream/reset/truncated必须真实映射；对已存历史按IJ式来源检查点幂等，不能用文本相等猜重，也不把8MiB/4000条内存历史冒充无限完整历史。

将已支持native事件规范化为现有text/resource/cards，未知公开布局走该Provider明确安全投影，DP-01的Cursor类型不能当Pi通配符。现有commonapi providerCommand中全局要求provider_cursor_acp_v1的条件不能用于Pi：先查授权session/backend，再核通用provider_spi与该Provider实际能力。

prompt/abort/commands/model或其它controls只映射已验证的Pi接口与回执，common operation_id与native命令ID正确相关，结果未知不自动重发。steer、图片/附件、完整终端历史等若当前1.1无等价语义，不伪装为普通prompt/opaque invoke_command；保持Pi在Legacy，或另立已审增量后迁移。**不能按每个按钮偷换路由**。

### 4.5 common-only放量门

只有所有目标旧流程（Pi结构化、传统终端、历史/附件/控制、通知/恢复等）具备等价端口、source身份/权限、缓存/性能证据后，才可把这类会话或整个host默认common-only。只做terminal basic和Pi basic不叫100%迁移。

该门约束**以后关闭legacy槽/全局common默认**，不再阻塞当前COMPAT_DUAL下Cursor GUI真实使用。两槽兼容若已过本轮回归、性能与安全门，可作为正式M4交付拓扑，不需要等所有旧协议功能被重新实现一次。

## 5. write_scope授权与不得越界事项

| 范围 | 本轮立即授权 | 后续完整桥按单独工作包授权内容 |
|---|---|---|
| `server/internal/api/**` | 仅private ACP pane guard、catalog/raw操作一致检查及最小port seam；旧v1 wire/默认行为不变 | CommonCompatibilityPort，复用已有terminal/guirpc服务，必要的小粒度逻辑抽取 |
| `server/cmd/agentmirrord/**` | 组合根注入guard/两协议授权状态，监听仍按M4 | 注入兼容backend，无新native worker |
| `server/internal/hostfacade/**` | 提供private lease/reservation查询所需最小接口，不泛化Create | 独立Imported记录、持久UUID/incarnation/stream映射、授权/发布/恢复 |
| `server/internal/commonapi/**` | 当前Cursor能力/路由不伪装支持旧会话 | 真实backend dispatch/terminal能力；不得无条件去掉Cursor guard后通配执行 |
| app `ServiceWire.kt`、`conversation/surface/CommonHostDriver.kt`、根路由/配对存储/`session/SessionRoute.kt` | 单owner双slot、typed会话路由、独立凭据/端点/状态、真实后台reader寿命；原SessionViewModel/Core终端路径继续用Legacy | 完整bridge才新增common terminal/Pi ports并切对应会话；不能抢全局listener |
| `web/js/client.js`、`app.js`、现有common driver/session模块、Tauri窄桥 | 单HostController两个协议槽、DOM/tab按来源路由，凭据/队列有界 | 未来common-only端口，不复制第二份业务reducer |
| `server/internal/bridge/**`、`server/internal/guirpc/**` | 不预授权大改；优先调用已有API | 仅确需的小型导出/复用seam，原时序/原生进程语义不改；行为重构另行审查 |
| Schema/Core/生产 | 不改冻结v1/1.1、不发新Core、不操作生产daemon | 新wire需求先单独正式增量；生产仍只Operator |

Leader据此更新对应工作包的write_scope并走现行派单，不让Developer因旧scope不含api而假造反序列化/旁路。多席不同时改同Gradle模块；bridge包不是当前Cursor任务的隐藏前置。

## 6. 公开验收义务与当前断言的版本化

| ID | 必须客观验证 |
|---|---|
| DR-T01 | 旧用户默认仍Legacy；打开Cursor GUI只激活common槽，原legacy manager与实际连接/监听保持同一归属，不重新握手/被替换；输入/通知不中断，无第二legacy manager |
| DR-T02 | 同hostPi结构化、Grok/TUI与Cursor GUI同时活动/切tab，session路由正确；普通Cursor TUI不误认ACP，common失败不回退raw ACP |
| DR-T03 | 已验exclusive模式仍至多1槽；compat稳态各≤1且总≤2，3rd/每会话socket拒绝；真实terminal callback清债，路径暂态遵原预算 |
| DR-T04 | 两槽独立重连/失败/epoch/HTTP base/token，common不改legacy uploadBase/config/listener/路径徽标，旧回调不串新host |
| DR-T05 | 无legacy授权/无common授权/host证明不匹配，不能交换token、强并记录或声称另一槽ready；v2撤销无旁路进入ACP |
| DR-T06 | 用户离屏/后台再回跳，真实活动common reader/问卷、legacy通知与缓存仍正确；不能以无viewer静默取消任务后报兼容通过 |
| DR-T07 | ACP pane在列表、cold ref、缓存旧ref、直接raw输入/尺寸/关闭/附件等入口都受服务端private guard；合法TUI/Pi不误伤、不每键fork |
| DR-T08 | 全host切换/退出、快速连续导航、失败关闭，只有一个owner且所有owned连接可计数/有界回收，native任务不被离页杀掉 |
| DR-T09 | 双槽存在时跑原同批A/B、打开/排布/滚动/输入/后台资源门；保留已验证“秒开无空白”而不是以新功能为由降低地板 |
| DR-T10 | 若实现桥：同ref重建/改名/cwd变化/worker重连/来源reset、权限/epoch和公共UUID稳定规则正确；没全覆盖不能打开common-only默认 |

Tester在原M4私有suite独立扩充，Developer不看其实现。旧单槽测试继续跑原exclusive模式；新增compat模式以明确新许可验证2槽上限，不改无模型burst/NF-01/IJ断言和deadline。不能将“正式架构例外”泛化成所有模式允许无限socket。

**本签署不是产品通过。** 当前源审查已确认common注册/能力缺口和exclusive owner会关闭legacy；新的slot/隔离必须实测后才能声明兼容。现阶段无需先实现全量legacy桥，因此不存在以桥未完为理由冻结Cursor端到端的架构前置死锁。
