# CTR-1.1 · Cursor、问卷、公开Thinking与控制动作增量契约

> **状态：Sol正式裁定/规范发布，M0c文档施工门解除。** 版本1.1.0；profile=`corral_common_v1_1`。这是开发与独立测试的共同正本，不是产品实现通过声明，不发布二进制、不改变生产配置。
>
> 对应 [Cursor蓝图](../blueprints/CURSOR-GUI-ADAPTATION-SPEC.md) §9/M0c；共同遵守 [REQ-04](../requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md)、[CTR-03](CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04](CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-05](CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-06](CTR-06-RICH-SURFACE-CARD-SCHEMA.md)。本文件在明确列出的1.1差异范围内优先；其余安全、幂等、窗口、资源与SLO条款继承原契约。

## C11-01 · 冻结边界与权威文件

v1 profile `corral_common_v1`、原十份Schema的$id/字节、CTR-01～08正文**一字不改**。1.1是独立完整Schema包，不是运行时JSON patch，不借同一个$id改变含义。

- 1.1命名空间：`https://corral.dev/contracts/v1.1/`；它是逻辑标识，解析器只用随包离线registry，禁止按$id联网取未知定义。
- 完整文件目录：[schemas/1.1](../schemas/1.1/)；包含common/identity/router/transport/paging/provider/surface/terminal/notification/wire及bootstrap共11份Schema。
- v1冻结SHA-256：[v1-freeze-manifest.json](../schemas/1.1/v1-freeze-manifest.json)，锁定10份机器Schema和8份原契约。
- 公开正反与跨版本例：[fixtures.json](../schemas/1.1/fixtures.json)。这是双方可读规范例，不是Tester私有红测。
- Go基础接口：[CURSOR-ACP-GO-API-v1](CURSOR-ACP-GO-API-v1.md)；盲测路径/汇合：[CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF](CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md)。

| Schema | 相对v1的精确增量 |
|---|---|
| [common](../schemas/1.1/common.schema.json) | 新增5个错误码；UUID/Hex/Blob/Operation语义不变 |
| [identity](../schemas/1.1/identity.schema.json) | 内容类型不变，引用完整指向1.1命名空间；主机信任不降级 |
| [router](../schemas/1.1/router.schema.json) | 类型/竞速/epoch fencing不变，仅版本引用迁移 |
| [transport](../schemas/1.1/transport.schema.json) | 新profile常量、4个能力、HTTP profile/epoch header结构 |
| [paging](../schemas/1.1/paging.schema.json) | item.content.card解析到1.1七种卡片，其余窗口字段不变 |
| [provider](../schemas/1.1/provider.schema.json) | cursor枚举、2控制动作、Controls/Changed、awaiting_input/active_turn_id |
| [surface](../schemas/1.1/surface.schema.json) | QuestionnaireCard、ThinkingCard、QuestionnaireDecision；原五卡结构不变 |
| [terminal](../schemas/1.1/terminal.schema.json) | 类型不变；原生ACP单写者保护不改普通TUI输入策略 |
| [notification](../schemas/1.1/notification.schema.json) | 类型不变；不因问卷创建新推送服务或重定义点击授权 |
| [wire](../schemas/1.1/wire.schema.json) | 新增questionnaire_decision、provider_controls_changed两个type |
| [bootstrap](../schemas/1.1/bootstrap.schema.json) | profile首包的有界路由验证；不是应用消息的宽松替代Schema |

Schema的anyOf根仅是类型集合；实际请求必须选该端点指定$defs，WS必须选wire，不能用“某个对象碰巧符合其它类型”放行。

## C11-02 · 协商、依赖与HTTP版本归属

### 2.1 首包与能力

1. TLS钉扎和短期认证仍按CTR-01完成。WS首包先用bootstrap做长度、envelope、profile名称与基本结构校验，再按profile选择**精确版本**的wire/payload Schema。
2. 新server同时支持v1和1.1。v1 hello原样进入原validator；1.1 hello进入新validator。未知profile返回UNSUPPORTED_VERSION并关闭，不能把它当v1去解析，不能返回一个假profile_ready。
3. 首包仍≤16384 UTF-8字节，v仍为1、id/reply_to/connection_epoch规则不变；所有应用消息只能在profile_ready之后发。
4. profile_ready只返回请求能力与实际实现能力的交集，再剔除不满足依赖者；未知能力是该版本Schema错误，不能擅自认领。
5. 初始写者激活及迁移仍用CTR-02 prepare/commit；profile_ready不是写权限授予。旧epoch不能执行问卷/模式/配置动作。

| 新能力 | 必需依赖 | 可发送/开放内容 |
|---|---|---|
| provider_cursor_acp_v1 | provider_spi_v1、control_plane_v1、host_identity_v2 | provider=cursor的Session/Manifest/创建与真实通用Provider操作 |
| questionnaire_v1 | provider_spi_v1、rich_surface_v1、conversation_window_v1 | QuestionnaireCard和questionnaire_decision |
| thinking_v1 | rich_surface_v1、conversation_window_v1 | ThinkingCard；只限Provider明确公开的思考 |
| provider_controls_v1 | provider_spi_v1、control_plane_v1 | Controls、controls_changed、set_execution_mode/set_config_option |

四项是**连接能力**，不是所有Cursor版本都自动具备的原生能力。Manifest功能capabilities再按实际native初始化/目录/实现投影；不能在未实现时全开。

### 2.2 HTTP与WS必须同一profile

1.1结构化HTTP请求必须同时带`Corral-Profile: corral_common_v1_1`和`Corral-Connection-Epoch: <已协商UUID>`，并带正常Bearer；Header结构见transport.$defs/HttpProfileHeaders。服务端核对该epoch属于同一认证client、仍存活且协商1.1及所需能力。修改类操作还须当前活动写者检查。HTTP成功/错误响应带同一Corral-Profile响应头。

任一header缺失/不匹配不得按猜测回1.1对象；两者都未提供的既有端点按v1响应/错误投影，1.1新增动作端点明确拒绝为UNSUPPORTED_CAPABILITY。Header不是授权凭据，URL不携带token/profile票据。Blob原始字节下载不需profile header，但资源归属与Bearer校验不变。Cache-Control:no-store，不用HTTP缓存混两版响应。

新client遇旧server不支持1.1，只可在相同已钉扎主机、同等身份认证下明确切至v1兼容显示；这是功能降级，不是回QR v1/明文认证。TLS/主机签名/权限错误不得触发安全降级。旧server若只返回通用错误/关闭，也不能把它误报为1.1已支持。

## C11-03 · Provider枚举、功能和新增消息

所有provider位置（Manifest、Session、CommandCatalog、Usage、SessionCreate）在**1.1包内**加入cursor；native_protocol使用已有acp，不发明cursor_rpc。未协商provider_cursor_acp_v1时不能发cursor枚举或执行cursor创建。

Manifest.capabilities原12项保留，1.1另加`questionnaire/thinking/set_execution_mode/set_config_option`；它们与连接能力分别检查。mode_switch仍只表示tui/rpc运行外观切换，不代表Agent/Plan/Ask；无无损resume实测证据不声明mode_switch。

ProviderState在1.1必须另有`awaiting_input:boolean`、`active_turn_id:UUID|null`。前者表示存在本实例未决问卷，后者表示当前主动turn；后台任务可在主动turn为null时提出问题，所以不把二者强行等同Streaming。awaiting_approval仍只表示真实权限/计划批准，不把问卷设为审批。

| WS type | 方向 | payload | 直接回复 |
|---|---|---|---|
| questionnaire_decision | C→S | surface.$defs/QuestionnaireDecision | operation_result或error，reply_to为本请求id |
| provider_controls_changed | S→C | provider.$defs/ProviderControlsChanged | 无；通知metadata失效后按需GET Controls |

其余WS消息沿用版本化wire的完整定义；问卷/Thinking卡片仍走window_event或event_ref，不另建一条网络通道。

## C11-04 · QuestionnaireCard标准与答案断言

机器正本为 [surface.schema.json](../schemas/1.1/surface.schema.json) 的QuestionnaireCard/QuestionnaireDecision/Card；不是ApprovalDialog别名。

| 字段组 | 必填语义 |
|---|---|
| 共通 | schema_version=1、type=QuestionnaireCard、card_id/session_id/locator/revision/summary/raw_resource；schema_version是单卡类型的首次版本，不写浮点1.1 |
| body身份 | questionnaire_id、instance_id、turn_id均UUID；native RPC id只存主机映射，不暴露为可任意回写的控制id |
| 内容 | intro≤4096字符；questions 1..16；question_id/prompt/options/allow_multiple/required全部明确 |
| 选项 | 每题1..32个{option_id,label}；单/多选是显示与验证语义，不是权限强度 |
| 生命周期 | state=pending/answered/skipped/cancelled/expired；expires_at、resolved_at、resolution、answers与Schema条件一致 |
| 原生投递 | native_delivery=not_sent/pending/confirmed/unknown，区分人类答案已定与原生是否已接收，不能把排队/写入当Agent执行成功 |

Cursor未显式提供optional标记时，每题required=true；allowMultiple缺省为false。不能为了让空答案过校验私自把所有题设为optional。单卡完整编码≤1MiB、WS完整消息≤16KiB；超预算必须先资源化/降级并明确边界，不能仅凭字段条数上限放行。

原生问题/选项id可以是任意Provider字符串；公开question_id/option_id由主机映射为安全OpaqueID，不靠客户端解析或拼接原生id。映射在交互生命周期中稳定，修改问题/选项含义必须更高revision并使旧答案失效。intro/prompt/label均纯文本，不能携带动作回调或自动执行URI。

**跨字段语义断言（Schema之后必须执行）：**

- question_id在卡内唯一，option_id在所属题内唯一；答案question_id唯一，不出现未知题/未知选项或重复选择。
- answer必须覆盖所有required题，每个required题至少一个选项；allow_multiple=false的题至多一个；optional未答可以省略或空数组。不能把同一个option_id跨题复用解释成另一题。
- answer/skip/cancel三者唯一；skip/cancel禁止携带answers。一个原生请求只形成一个可决定交互，不按每个客户端复制问卷。
- 默认期限120s，原生更短用更短；服务端创建记录与原生截止决定期限，不信客户端时钟。answered等resolved_at是主机时间，不能早于创建记录。
- pending要求answers=[]、resolved_at=null、resolution=null、native_delivery=not_sent。终态state表示人类交互已结算，不再接受另一个选择；native_delivery单独表示投递真相。confirmed需原生相关结果/有意义后续事件的可证关联，单纯write完成只能pending。
- deadline/实例/内容revision在持久CAS和实际发送点复核。答案作为原生JSON值转换，不拼shell、不映射allow_always、不替用户选第一项。

## C11-05 · 问卷动作、生命周期与旧端

| HTTP | 请求/能力 | 成功与限制 |
|---|---|---|
| POST `/v1/questionnaires/{questionnaire_id}/decision` | QuestionnaireDecision；1.1+questionnaire_v1；input scope及会话授权 | 200终结QuestionnaireCard（原生投递可证），或202 Operation；3s内有限反馈 |
| GET `/v1/questionnaires/{questionnaire_id}` | 无正文；read及会话授权；profile/epoch | 200按该client能力投影的Card；不得通过GET执行答案 |

questionnaire_id必须等path；session_id、expected_instance_id、expected_revision逐项核对。operation_id沿CTR-03持久幂等；同id不同内容冲突，相同id返回原结果。多个客户端的选择共用一次CAS；不是设备租约，也不以最后写入覆盖先前答案。

| 当前状态 | 事件 | 前置条件 | 原子动作 | 下一状态 |
|---|---|---|---|---|
| Absent | 原生ask_question | schema有效、session/instance可关联、内容可披露 | 建一个交互记录与期限；向所有可读订阅者投影 | pending/not_sent |
| pending | answer | input授权、当前写epoch、instance/revision匹配、未过期、答案断言全过 | CAS封存答案+意图，revision增加；有界发送原生answered | answered/pending |
| pending | skip | 同上且无答案 | CAS封存，发送原生skipped | skipped/pending |
| pending | cancel | 同上且无答案 | CAS封存，发送原生cancelled | cancelled/pending |
| pending | deadline到 | 未有决策，服务端now≥deadline | 封存timeout，尽力发cancelled，失败保留真实投递状态 | expired/pending或not_sent |
| pending | 原生取消/turn取消 | 同请求仍待本方终结且transport可用 | 封存并回复类型正确的cancelled，不因父turn结束留下悬挂RPC | cancelled/pending |
| pending | 请求已终结/原生实例退出 | 已证该请求不再等待或通道已销毁 | 封存取消，不捏造已投递回包；说明原生实例结束 | cancelled/not_sent |
| 任意已结算 | 投递已证/丢失 | 同原生请求/实例，结果可证或不可证 | 只更新native_delivery与revision；不能改用户答案 | 原state/confirmed或unknown |
| 任意已结算 | 同operation重送 | 摘要一致 | 返回持久结果，不再次发送 | 原状态 |
| 任意已结算 | 另一答案 | 已有结算或执行预占 | INTERACTION_RESOLVED，保留原结果 | 原状态 |

表中pending/not_sent等记法是(state,native_delivery)，不是两个互相竞争的状态。operation的pending/unknown同样保留；用户必须能分辨“答案已提交、原生待核”与“Agent已执行”。不得用JSON-RPC response写入完成冒充模型效果exactly-once。

### 旧客户端与多端裁定

- v1或没有questionnaire_v1的client收到**合法v1 FallbackRawCard**，provider_type=QuestionnaireCard、reason=capability_unavailable，summary/preview说明只读及需1.1端作答，raw_resource保留允许披露的完整问卷，不渲染伪按钮。
- **一个旧端旁观不得取消另一个1.1端正在处理的问卷。** 降级是该连接的投影，不是Agent全局决策。服务端对所有已授权可回应的在线/通知目标按既有策略路由；存在合格回应端就等答案/期限，不因某端不认识卡片发cancel。
- 本来就没有任何合格回应端时，服务端可以在建立交互时明确cancelled/unavailable_client并给出有效原生cancelled；决定与无合格端的操作数入账。暂时离线且已配置通知的合格设备不能仅因WS不在线就断言不存在，仍遵期限与通知策略。
- GET降级/序列化错误本身不得触发cancel/answer；权限不足端看不到未授权内容。旧端主动提交1.1动作一律拒绝，不静默解释成ApprovalDecision。

## C11-06 · ThinkingCard的显式状态与生命周期

机器正本surface.$defs/ThinkingCard：type=ThinkingCard，schema_version=1；body必须有segment_id、instance_id、turn_id、source=provider_public、state、text_preview、preview_complete、content_resource、started_at/ended_at/end_reason。

**语义**：这是Provider明确公开的“思考输出段”，不是模型内部推理探针。首个非空原生agent_thought_chunk才建卡；没有该事件就没有ThinkingCard。不能根据延迟、工具名reflect、文字“让我想想”、隐藏日志或token流猜测Thinking。

text_preview最多4096字符；preview_complete=false必须给出完整且可披露的text/plain Blob。原始大内容不能进入WS；content_resource仅保存公开段，不能藉fallback公开隐藏推理或system prompt。思考默认可折叠，用户显示偏好不改变真实状态，也不授权披露私密内容。

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态/end_reason |
|---|---|---|---|---|
| Absent | 首个公开thought chunk | session/instance/turn可关联，文本非空 | 分配segment/card/locator，记开始时间 | streaming/null |
| streaming | 后续公开chunk | 同segment，连续原生流 | 追加公开内容、revision增加，保留阅读锚点 | streaming/null |
| streaming | 本主动turn首个正文边界 | 可证与本segment同turn，不是历史/其它后台输出 | 封存公开段；不是宣称模型内部从此不再思考 | completed/text_boundary |
| streaming | 本turn模型发起工具边界 | 可证相同turn，非迟到后台工具状态 | 同上 | completed/tool_boundary |
| streaming | 原prompt正常终结 | 同native id/turn，已证stopReason | 封存 | completed/turn_finished |
| streaming | 原prompt取消已确认 | 本turn已证cancelled，而非仅用户点停止 | 封存取消 | cancelled/user_cancel |
| streaming | 断流/实例替换/恢复预算到 | 连续性不能证明 | 保留已有公开内容，明确中断，不造completed | interrupted/transport_lost或instance_replaced或timeout |
| streaming | 真实native error | 同turn可关联且错误已证 | 封存失败 | failed/native_error |
| 任何终态 | 迟到旧chunk/重复终态 | 已封存同segment | 不复活、不重复追加；记录来源异常 | 原状态 |
| 任何终态 | 新的公开思考段 | 合法后续turn或同turn新阶段 | 新segment/card/locator，不改旧卡state | 新streaming |

terminal state必须ended_at≥started_at；streaming的ended_at/end_reason均null。completed只说明这一个公开段边界已结束，不表示任务/工具成功。用户取消在确认前显示操作cancelling，不能提前把卡标cancelled。没有边界证据的EOF为interrupted，不是completed或succeeded。

v1或无thinking_v1时转FallbackRawCard(provider_type=ThinkingCard)，同card_id/session_id/locator/revision，纯文本preview仅含公开内容，完整允许内容指向raw_resource；不新开普通assistant回复、不丢原段、不产生按钮。仅UI隐藏偏好时可折叠摘要，不藉此改变服务端记录。

## C11-07 · 执行模式/配置控制

| HTTP/WS | payload | 行为 |
|---|---|---|
| GET `/v1/sessions/{session_id}/controls` | provider.$defs/ProviderControls响应 | 1.1+provider_controls_v1；当前instance的modes/config选项，≤1.5s完整或可见失败 |
| provider_command action=set_execution_mode | arguments.kind一致，mode_id、mode_revision | mode_id来自当前Controls；转原生session/set_mode |
| provider_command action=set_config_option | config_id、config_revision、value:string或boolean | 严格当前选项集合/类型；转session/set_config_option |
| provider_controls_changed | session_id、instance_id、revision | 元数据失效事实，不替用户自动选新值 |

modes≤32、config_options≤64；select选项≤128。mode/config/option的公开id/value字符串是当前revision内的安全映射；不能让客户端提交任意原生模型DSL、shell或绝对路径。boolean没有options；select的当前value和请求value必须属于已广告候选；id唯一，current_mode_id非null时必须属于modes。

mode_revision与config_revision都必须等于响应的ProviderControls.revision，不另设猜测计数；任意模式/配置变化使该revision严格增加。控制动作复用operation_id和expected_instance_id；配置revision CAS，不符CONFIG_CONFLICT；未知候选INVALID_ANSWER/BAD_REQUEST，不猜最接近项。成功只在native确认后写新Controls revision并失效广播；失败保留旧值，原生结果未知不假回滚。模型选择还需主机政策和明确用户授权，禁止自动开启未经允许的高级模型。配置动作不是模型prompt，不用mode_switch(tui/rpc)冒充。

## C11-08 · v1投影与错误映射

| 1.1内容 | v1连接的合法结果 | 禁止 |
|---|---|---|
| provider=cursor Session/Manifest | Session.provider=unknown；Manifest.provider=unknown、native_protocol=terminal_only、capabilities=[]，允许只读历史/兼容显示 | 发送不认识的cursor enum、新cap、awaiting_input字段 |
| QuestionnaireCard/ThinkingCard | 现有FallbackRawCard，保留身份/版本/公开内容 | 原样塞旧Card union、用ApprovalDialog伪装问卷、拼成重复assistant回复 |
| ProviderState | 去掉1.1字段；awaiting_approval只描述真审批；问题用只读Fallback说明 | 把问卷标approval来骗旧UI出现批准按钮 |
| 新controls/decision动作 | UNSUPPORTED_CAPABILITY/UNSUPPORTED_OPERATION | 降级执行另一个旧动作或写原生ACP的raw stdin |
| 原五卡与通用文字 | 原schema结构/既有规则，不改内容语义 | 为升级把Pi/Grok/Codex/Claude已用卡片改版 |

v1或未协商provider_cursor_acp_v1的Cursor兼容视图统一只读：prompt、原生stdin、审批/计划决定、问卷、模式/配置修改均不得执行；其中ApprovalDialog也按能力不足转只读Fallback，避免旧端出现实际上不可用的批准按钮。正常非Cursor的v1操作与原五卡不受影响；已协商Cursor能力的1.1端仍可使用其真实支持的通用审批。

对原生ACP pane，旧端兼容视图不得开放普通raw终端输入去污染JSON stdin；只是此结构化会话的能力限制，不改变普通TUI共享输入或服务端几何零策略拦截。原生TUI Cursor仍沿原终端行为。

| 新code | HTTP | 原v1可见映射 |
|---|---:|---|
| INTERACTION_EXPIRED | 410 | REVISION_CONFLICT，并脱敏说明已过期 |
| INTERACTION_RESOLVED | 409 | REVISION_CONFLICT |
| INVALID_ANSWER | 400 | BAD_REQUEST |
| CONFIG_CONFLICT | 409 | REVISION_CONFLICT |
| MODEL_NOT_AUTHORIZED | 403 | FORBIDDEN |

Error.request_id/reply_to、retryable/outcome沿CTR-03；不得仅凭retryable自动重发答案。错误映射不是执行重试，v1不接收新枚举。

## C11-09 · 实施交接与验收责任

原生恢复身份的正式解释以 [蓝图CL-01](../blueprints/CURSOR-GUI-ADAPTATION-SPEC.md)为准：session/load成功对象允许省略sessionId并绑定已授权请求ID；存在该字段则必须有效且一致。session/new仍须返回ID。这是native ACP业务判定勘误，不变更本包Wire Schema，不放宽鉴权/回放隔离。

1. Developer基础包按已冻结Go API可立即推进纯离线codec/client/transport，不必等卡片UI；不改Pi、WS/v1就能实现该层。版本Schema是接下来的协议施工依据，不能以此宣称已接入生产。
2. Tester在独立worktree的`server/acceptance/cursor_gui/`写外部包盲测；不向Developer展示私有source、fixture、随机种子。双方只共享本文件、Go API、公开Schema/例及go test结果。
3. 必须验证：v1字节冻结、profile选择、cursor枚举隔离、两种新卡生命周期、旧端降级不取消新端问卷、无合格响应端、双端CAS、过期/unknown、Thinking断流不完成、配置选项/instance/revision校验。
4. Go汇合路径/命令/收据、红测有效性、后续真实ACP与双端证据由 [盲测交接正本](CURSOR-GUI-v1.1-BLIND-TEST-HANDOFF.md)约束。公开Schema校验不替代独立Go红测、真实原生交互或实机性能门。
5. 本次规范可解除蓝图§9的“尚无1.1正本”阻塞；真实Cursor权限/问卷/Thinking能力仍需本机版本的业务验证。不得读取凭据原文、调用未授权模型、动生产daemon，或因deadline把未知外部效果写成success。

离线核验命令：`python3 server/docs/tools/validate_v11.py`，另跑既有`python3 server/docs/tools/validate.py`。报告分别位于版本目录和原文档根；验证报告的PASS只限所列离线范围。
