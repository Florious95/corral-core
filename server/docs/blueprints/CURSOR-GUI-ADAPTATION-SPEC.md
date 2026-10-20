# Cursor GUI 模式适配：权威架构与全生命周期遍历方案

> 设计版本：1.0；源码锚点 `7f1df440db28199ead2bc567e17f3560b27391db`；本机 Agent `2026.10.18-ea085cb`，编辑器 `3.22.7`。本文件制定设计与实施门，不声明产品适配完成。
>
> 上位：[REQ-04](../requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md)、[CTR-05](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-06](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)。性能/窗口/终端分别遵循 [REQ-03](../requirements/REQ-03-LONG-CONTEXT-FLUENCY.md)、[CTR-03](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04](../contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-07](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)。本蓝图不偷偷修改冻结契约或现有四 Provider 的实现。

## 0. 架构裁定与证据分级

**确定主链：Cursor 原生 `agent acp` → stdio / NDJSON / JSON-RPC 2.0 → 服务端 ACP Client/Provider Adapter → 持久化窗口投影与标准卡片 → Android/Desktop/iOS。** 不以 PTY 屏幕抓取、ANSI 文案识别、IDE 私有接口或 print-mode 单向流充当完整 GUI 协议。

六项硬裁定：

1. **本机确实支持 ACP，且是隐藏子命令。** `--help` 没列出不等于不存在；已实际完成 `initialize`。`--mode rpc` 本机明确拒绝，`--mode agent` 也拒绝；不能照抄 Pi 启动参数。CLI 的 plan/ask 是执行模式，不是传输协议；ACP 的 agent/plan/ask 通过 `session/set_mode` 管理。
2. **沿用 tmux 原生命令与非侵入原则。** 存量交互式 Cursor 保持 TUI，不劫持 stdin、不改启动命令。显式新建 GUI 时运行原生 `agent acp`；corral 只做透明终端配置、I/O 桥接和 ACP 客户端，不引入 `gui-worker` 私有进程。raw PTY + 无输入回显 + stderr 分离的 tmux 接线已用 8424 字节初始化请求验证；这不是从 TUI 绘图提取语义。
3. **print/stream-json 是降级批处理协议，不是双向 RPC。** 可收文本/工具事件，不能据此宣称拥有通用审批、持续多轮 stdin 或完整 Thinking。默认不加 force/yolo/approve-mcps/trust，不以自动放行绕过缺少审批。
4. **权限、问卷、计划是不同交互。** 标准 ACP 权限和计划批准可映射现有 ApprovalDialog；多题/多选 `cursor/ask_question` 不能硬塞两按钮。完整适配必须先评审问卷卡片增量；旧卡片集合下保真只读展示并明确取消，而非静默挂起或默认选第一项。
5. **以收到的 JSON-RPC envelope 决定是否需要回复。** 本版本所谓“非阻塞通知”实际也通过 extMethod 发带 id 的请求；有 id 必须有终结响应，只有真正 notification 才不回。不能照官方示例自动选 allow-once。
6. **字段真实才呈现高级语义。** 工具 completed 不一定意味着执行成功；原生 diff 可能由片段拼成旧/新文本，不一定是完整文件。没有可证完整前后内容时保真降级，不捏造成功、文件行号、补丁或费用。

证据等级：**L**=本机隔离实测；**S**=固定版本安装包公开代码静态证明；**D**=官方协议/文档说明；**P**=本蓝图决策；**U**=仍需带认证的业务实测。D/S 不替代 L，更不等于产品验收。

## 1. 本机与通用环境调查

### 1.1 可执行程序不能按名字混淆

| 入口 | 实际性质/本机观测 | 对接结论 |
|---|---|---|
| `/Applications/Cursor.app/Contents/Resources/app/bin/cursor` | 编辑器启动 CLI，help 显示 Cursor 3.22.7；支持文件、diff、chat、扩展和 agent 子入口 | 不采集 IDE 私有 chat 数据库/DOM，不把编辑器 `--diff` 当 Agent 工具事件 |
| PATH 中 `cursor` | 本机为 `~/.local/bin/cursor` 本地包装，非直接等价于官方编辑器命令 | 只记录路径/哈希，不读取可能含凭据的本地代理配置，不把别名行为当产品 ABI |
| PATH 中 `agent`、`cursor-agent` | 本机先命中 `~/.cursor/proxy/bin/`，存在代理层 | 探针绕过代理，使用已确定的官方安装版本路径；生产需明确解析与验证实际执行文件 |
| `~/.local/bin/agent`、`~/.local/bin/cursor-agent` | 指向官方版本目录中的 `cursor-agent` | 名称是入口别名，不是两种 Agent 协议 |
| 固定官方 `cursor-agent` | `2026.10.18-ea085cb`，脚本启动随包 Node 与 index.js | 本次全部 Agent 机制结论绑定这一版本，而非未来所有版本 |

本机根目录 help、编辑器 help、参数失败与子命令记录见 [help](evidence/cursor/agent-help.txt)、[编辑器 help](evidence/cursor/editor-help.txt)、[版本](evidence/cursor/agent-version.txt)、[命令收据](evidence/cursor/command-receipts.json)、[机制探针](evidence/cursor/mechanism-probes.json)。`--acp --help`、`--input-format stream-json --help` 都返回全局帮助，**不能证明这些 flag 可用**；这是 help 短路，不采为支持证据。

### 1.2 通信能力对照

| 模式/能力 | L/S/D 事实 | 设计用途 |
|---|---|---|
| 交互式 `agent` | L help + D：原生 TUI、slash、@、终端审批 | 原样终端镜像；不从文字反推结构化状态 |
| `--mode rpc` | L：exit 1，允许值仅 plan/ask | 禁止使用 |
| `agent acp` | L：JSON-RPC initialize 成功；S：隐藏 command；D：官方 ACP 文档 | 首选双向长期通信 |
| ACP framing | L stdout 为一行一个 JSON-RPC 对象，stderr 为空；D：stdio/NDJSON | 不使用 Content-Length/LSP framing，不使用 WebSocket 连接 Agent |
| ACP auth | L authMethods 包含 cursor_login；无凭据 session/new 返回 -32000 Authentication required | 主机既有登录/独立授权；不从手机透传主机配对 token 作为 Cursor token |
| ACP sessions | L loadSession=true、sessionCapabilities.list={} | 可以宣称初始化报告支持 load/list；实际历史/分页语义待 U 验证 |
| ACP prompt content | L image=true、audio=false、embeddedContext=false | 可规划图片；禁止默认发送音频/embedded resource；resource_link 仍须版本测试 |
| ACP cancel/permission/modes | D + S 有实现 | M1/M4 必须用真实会话验证，不写成已跑通 |
| `-p --output-format stream-json --stream-partial-output` | L help + D NDJSON 事件 | 非 ACP 版本的只读/批处理降级，不冒充双向会话 |
| `--output-format json` | D：完成后单一 result，无实时工具流 | 导出/批处理，不作实时 GUI 主通道 |
| `persist` | L help：原生长期终端 session 的 list/attach/stop | 不是 ACP endpoint，也不等于能 attach 到一个已运行进程的 stdio |
| MCP | D：工具/资源集成；ACP 支持项目/用户配置，团队 dashboard MCP 未支持 | MCP 是工具协议，不是 Agent 对话协议；不得当成 ACP 替代 |

### 1.3 实测收据与边界

[direct ACP 收据](evidence/cursor/acp-live-probe.json)：清除 Cursor token 环境变量，配置/数据/缓存均隔离到项目内，无 login、authenticate、模型 prompt、工具调用和账号读写。初始化回复原样为：

```json
{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":1,"agentCapabilities":{"loadSession":true,"mcpCapabilities":{"http":true,"sse":true},"promptCapabilities":{"audio":false,"embeddedContext":false,"image":true},"sessionCapabilities":{"list":{}}},"authMethods":[{"id":"cursor_login","name":"Cursor Login","description":"Authenticate using existing Cursor login credentials. Run 'agent login' first if not logged in."}]}}
```

第二个 session/new 只验证认证边界，得到 -32000；未执行真实任务。direct 探针 exit 143 是**探针主动 SIGTERM 收尾**，不是错误地把 Agent 崩溃判绿。

[tmux raw 收据](evidence/cursor/acp-tmux-raw-probe.json)：先自检私有 socket；原生 ACP 在 raw/no-echo PTY 中运行，stderr 单独文件，stdout 由共享 pipe-pane 捕获，输入按256字节 send-keys -H 分片；8424字节请求成功初始化且没有输入回显。只清理自建 tmux server，未接触生产 :9900 或真实用户 pane。

收尾另实证了tmux kill-server可能保留死Unix socket inode：本次在确认无listener后仅清自己创建的socket，见 [资源清理收据](evidence/cursor/resource-cleanup.json)；通用文档隔离scope探针也已补同样收尾并重跑。残留socket会污染后续空闲/性能环境，不能只凭kill命令成功当干净。

该实测只证明**传输接线与大于典型 canonical 行长度的请求可达**。长输出、stderr 混杂、进程退出后的 termios 恢复、断线再附着、原账号会话恢复、模型 Thinking/工具/审批仍为 U；不把初始化当全功能绿测。

## 2. 原生协议与承载架构

### 2.1 分层与所有权

数据路径按职责分成七层，不增加第二个跨端连接框架：

1. **NativeRuntimeBinding**：将 host/session/instance 精确绑定到 tmux socket、pane、PID+start identity、可执行版本、工作区。手机退订不结束主机任务；存量 CLI 不因“发现”而重启。
2. **TransparentStdioBridge**：输出复用按 pane 的单一 pipe-pane；命令输入复用 CTR-07 常驻 -C 的精确字节注入；stderr 走独立受限日志通道。-C 不是跨 session 的 stdout 总线，不能拿它的 %output 替代全 pane 输出桥。
3. **ACP Duplex Codec/Dispatcher**：NDJSON 增量解包、JSON-RPC 双向 request/response/notification、pending request 与取消/截止时间。
4. **Cursor ACP Adapter**：能力、会话、命令、权限/问卷/计划、原生工具结果归一；禁止把 Cursor 原始对象直接塞给 Pi command handler。
5. **Projection Journal**：先持久化可披露事件、来源、关联与业务结果，再分配 Corral seq/locator/revision；大内容 Blob 化。
6. **公共 API**：CTR-04 窗口与增量、CTR-06 卡片、CTR-03 背压及认证/HTTP bulk，复用原单 WS。
7. **端渲染**：Android/Desktop 首批联调，iOS 用同样 Schema/fixture；端侧不懂 Cursor 私有路径、token、工具内部 protobuf。

### 2.2 tmux 原生纯净接线的确定规则

- **新建**须用户显式选择 Cursor GUI；pane 内真实 Agent 命令为官方 `agent acp`，不出现 `agentmirrord gui-worker`、私有 launcher 或替代 Agent 进程。通用 shell 重定向不做协议解释，exec 后只留下原生 Agent；stderr 私有目录0700、文件/FIFO0600。
- 先保留原 termios，再在目标 slave 设置 raw/no-echo，确保 canonical 输入不截断、输入不回显进 stdout。设置只作用于显式创建/已同意接管的 ACP pane；失败不继续发 JSON。原生进程退出或放弃接管必须恢复原 termios，不能留下不能打字的 shell。
- stderr 必须与 stdout 分离；短期探针用私有文件，产品实现用可持续排空的独立 FD/FIFO与有界轮转。不得把 stderr 的日志或工具文字 JSON 猜成控制消息；不依靠“parse 成功就当 RPC”消除混流。
- 输出桥先就绪再发送 initialize。只有单个 adapter 拥有 JSON stdin 写权，串行完整行写入；长请求分片只用于底层字节输送，不改变 NDJSON 逻辑边界。下游发送回执不是 Cursor 已接收 prompt 的确认。
- GUI 承载中的终端镜像可看原生 JSON；未协调的人类/其他工具不能同时向同 stdin 写 JSON。corral只能保证自己桥内的单写锁，不能可靠检测主机手工键入或所有外部写者；不能声称可无损共享stdin。已知第二客户端控制冲突时拒绝接管，实际字节污染则按原生解析错误/丢行显式失联，不抢占JetBrains/Zed/其他ACP client。
- **存量 TUI**只读镜像并保留原输入体验。未经同意不注入 stty、不加 flags、不 respawn。纯 PTY TUI 不具可信结构化语义时，GUI按钮不可假点亮。
- GUI↔TUI 切换必须先证明 CLI --resume 与 ACP session/load 同一原生会话可互通并且无运行中任务，再开放 mode_switch；本次未验证，初始不声明此能力。不能复制终端文本新开空会话冒充无损切换。
- daemon 重启后不能假设 ACP 会重放丢失的权限请求；只有 native instance 和已持久化 I/O 水位均连续，才恢复同连接控制。存在读到但未落账的缺口时关闭写入并显式恢复/重载，不自动重发未知 prompt 或回复审批。

**拒绝方案**：抓 IDE DOM/私有聊天库；解析 TUI 提示文字；在既有进程上偷绑 stdin；root flag `--mode rpc`；每手机一个 ACP/Provider；每手势 fork；只用 print-json 拼多轮；默认 --force；要求用户先重装/换 key；以托管包装器绕开透明接线门。

### 2.3 当前仓库接入点与禁止复用处

实际已读 `server/internal/api/conversation.go`、`conversation_upgrade.go`、`guirpc/worker.go`、`guirpc/supervisor.go`：当前结构化链有 Pi 专用私有 worker/UDS、白名单命令与有限内存回放，**不是已存在通用 ACP SPI**。

实施时复用协议层/auth/WS路由、目标catalog、term桥与几何防护；在已评审的 Provider SPI 后新增 Cursor Adapter/ACP codec。不要把 `{"method":"session/prompt"}` 转发进 Pi 的 `{"type":"prompt"}` 白名单，不让 worker 私有 mode/路径成为新接口。归一投影后才走共同卡片/窗口，不把原始 Cursor JSON、绝对路径或模型账号元数据直接透传手机。

## 3. ACP 生命周期、消息解包与状态机

### 3.1 规范流程

1. 认证当前主机/客户端并定位授权工作区；读取固定版本 capability fixture，不用 help 列表猜支持。
2. 打开已验证的原生 stdio 绑定；发送 initialize(protocolVersion=1)，检查实际回复版本/能力。ACP v2 当前上游是 draft，不能向本机仅证实v1的运行时塞v2结构。
3. 用主机既有授权路径执行 authenticate(methodId=cursor_login)。无登录时给出 host-side login required；不自动打开浏览器，不打印/上传 token，不用 `--api-key` 把秘密暴露 argv；用户另有授权时仅受控环境注入。
4. 用户显式新会话才session/new，其成功result必须给出合法非空native sessionId；恢复已有则session/load，其成功关联的result对象**允许不回显sessionId**，此时绑定请求中已授权的原native ID；若显式回显则必须是同一合法字符串，差异/null/空值均拒绝，见CL-01。session/list仅在广告存在时调用，按cwd隔离工作区。
5. 吸收初始化期间 available_commands_update/current_mode_update/配置选择；实例 Ready 后才可发送 prompt。
6. session/prompt 发一个包含规范 ContentBlock 的数组；一个 session 同时一个主动 prompt，持久 Corral operation_id 对应一个 native request id。期间双向处理更新和反向请求，不能锁住 stdout reader等 prompt返回。
7. session/prompt 的 stopReason确认当前主动turn终结；背景工具/子任务仍用自身toolCallId跟踪，不能一概标完成。session/cancel是通知，不等待不存在的cancel response；由原prompt的cancelled结果/真实退出证明停止。
8. 手机断开只退订投影；不可取消主机 Agent。用户显式停止与主机 pane退出分别处理；托管资源归还按实例所有权，不能 kill 用户其它进程。

### 3.1.1 CL-01 · session/load身份关联裁定（正式勘误）

**批准“缺省回显使用已授权请求ID；显式回显严格一致”的规则。** 旧句“只有返回原native sessionId后绑定”意在恢复原身份，不应解释为load result必须包含该字段；该字面要求过强，现予更正。session/new与session/load不能复用同一条“非空回显必需”的判据。

证据分级：
- **D**：ACP v1 LoadSessionRequest必须有sessionId；LoadSessionResponse的标准属性是可选的_meta/configOptions/modes，没有必填sessionId。标准session-setup的成功示例明确为`result: {}`。models是本机实现/旧SDK可能提供的配置扩展，不作为成功响应的必填项。
- **S**：固定Cursor `2026.10.18-ea085cb` 的4791.index.js（SHA-256 `a7600e9c78608e2b1aef755bf1c0c87aff7ba4711b39c6413356b7a95e94d6b8`）在loadSession中取请求sessionId建绑定、重放，再返回modes/models/configOptions对象，未回显sessionId；与该版本前次源码取证hash一致。
- **L/U边界**：原隔离initialize探针仅证实loadSession=true，未执行带认证的真实load。本次11组纯身份判据复现证明旧判据拒绝标准空对象/配置对象，对照判据接受；不是Adapter整链或真实账号恢复验收。

完整来源/原生方法摘录与判据结果：[session-load-identity-ruling.json](evidence/cursor/session-load-identity-ruling.json)。

| 场景 | 合法身份来源 | 必须拒绝的情况 |
|---|---|---|
| session/new成功 | result.sessionId必须是合法非空字符串 | 缺失、null、空、错类型；不能从任意通知猜新ID |
| session/load成功且未回显 | 当前已关联RPC请求中的、事先授权且有效的sessionId | 没有授权请求上下文、超时/RPC error、result不是对象 |
| session/load成功且回显 | 仍是请求ID；echo仅作额外一致性校验 | 回显为null/空/错类型，或与请求解码后的opaque字符串不完全相同 |

精确处理顺序：
1. 发load之前校验loadSession广告、现有主机登录、请求native ID的既有编码/长度限制及Corral session/workspace授权；cwd由主机解析。记录RPC id、method、requested sessionId、instance和load代次，不能让“无回显”绕过请求校验。
2. 原生回放可以在response之前出现。先为**已知请求目标**建立有界provisional replay归属，按notification.params.sessionId路由：目标ID进入该候选；其它已授权且已绑定session的背景更新走自己的流；未知/外部ID隔离，绝不塞入当前目标或自动认领。
3. 只有Client.Call的成功关联响应、合法JSON对象result才进入身份判定；`{}`是合法空对象，null/array/缺失result不是“无回显”。检查`sessionId`的**字段存在性**，不能把null/空/错类型当省略；存在时不trim、不改大小写、不采用响应给出的另一个ID。
4. load无echo时沿用requested ID；有echo时必须相等。RPC envelope的id负责关联请求，native sessionId负责业务身份，两者不可混用。error/超时/取消/identity mismatch不进入Ready，也不自动改成session/new。
5. 成功响应后按NF-01执行notification前缀屏障，处理所有已排队回放及本地投影错误，再原子发布/接续该授权会话并进入Ready。失败丢弃/隔离该次provisional变更，保留既有历史/草稿，不能污染其它会话。
6. 空历史不要求至少收到一条update；后续目录可晚于load response到达，不把它当缺失身份。成功响应与Flush只证明本次操作/已接收回调前缀的相应事实，不能凭echo或update数量断言主机全部历史完整；完整性/gap仍依窗口记录与原生证据。

测试必须分别覆盖：load `{}`、仅配置字段、同ID回显、异ID/null/空/错类型、非对象result、RPC error/错RPC id；new仍要求ID；回放先于response及跨session更新隔离。此次只澄清native ACP响应解释，不改变冻结v1或1.1 Corral Schema，也不削弱workspace/instance/epoch授权。

### 3.2 Provider 与桥接跃迁表

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Unbound | 发现交互式Cursor | 只证明进程存在 | 标终端能力，不接管stdin | TerminalOnly |
| Unbound | 显式创建/授权接管ACP | socket/pane/instance唯一、stdout/err分离且raw设置成功 | 建codec与15s总启动预算，发initialize | Spawn |
| Spawn | initialize成功 | protocolVersion=1、host binding一致 | 存能力，进入认证 | Handshake |
| Handshake | auth及new/load成功 | 原生sessionId与授权工作区对应 | 建投影与目录，开放真实能力 | Ready |
| Spawn/Handshake | 15s到/鉴权失败/非法协议 | 未达到Ready | 给具体阶段错误；清自己的桥/termios，不误杀存量Agent | Terminated |
| Ready | prompt已被原生接受 | operation/instance有效，观察到相应turn更新 | 记接受证据，流式投影 | Streaming |
| Streaming | 反向权限/计划请求 | envelope合法、scope允许 | 持久pending并设置截止时间，向端侧发卡 | Streaming（awaiting_approval） |
| Streaming | 反向问卷请求 | 新问卷能力存在或可明确取消 | 展示表单；旧端保真并cancel，不能假审批 | Streaming（awaiting_input） |
| Streaming | prompt终结 | 对应id与stopReason可证 | 完成本turn，不关闭未结束背景tool | Ready |
| Ready/Streaming | EOF/丢行/实例改变 | 原生连续性不可证明 | 拒绝新写；pending结果unknown；历史仍可看 | Terminated |
| Terminated | 用户明确恢复 | 已查原实例，没有不明重复执行风险 | 恢复绑定或原生load；不能自动create空会话 | Spawn |

拒绝未列事件组合。awaiting_input不冒充审批；现有ProviderState仅有awaiting_approval，问卷等待标记属于后述增量，不能偷偷塞新字段进当前schema。

### 3.3 Dispatcher边界

- JSON-RPC id可string或integer，包括0；用字段存在性区分，不能用 `if (id)`。response以result/error字段存在性判断，result=null同样合法。两方向pending namespace分离，未知response id审计而不执行。
- 单条JSON完整解码后才能分发；支持UTF-8与换行跨任意read，CRLF仅去结尾CR，字符串内部转义不改。拒绝重复键、NaN、非对象、非法UTF-8。JSON-RPC batch本Adapter不接受。
- 原生单行硬上限32MiB（当前worker已有同量级上限，不代表WS可传这么大）；超过4MiB转受控spool再解码，最多2个大对象并发、全局原生读/解码预算64MiB。临时磁盘受配额；超限可见失败，不无限等LF。
- stdout reader一直排空并持久化；网络credit不足不阻塞原生审批/response。WS完整消息仍≤16KiB，大文本/图像/原始记录用HTTP Blob；主机历史按窗口索引，不按原生总history线性重放给每个端。
- 不把stderr当会话正文，禁止--printenv、调试env转储及原始账号配置入日志。诊断记版本、instance、native-id、Corral操作id、字节数、水位/预算两侧原值，不记秘密。
- 3s必须给已完成/未执行/unknown/可查pending。ACP prompt响应可能几十秒后才到，不能3s到就重复发送；停止也先报告cancelling，真实取消未证不能标“已停”。

## 4. 全量输出与UI遍历矩阵

`session/update`是容器，`sessionUpdate`与content.type才决定含义。以下每行都是M1 fixture及M4场景，不代表已全部实机出现。S inventory覆盖本机代码出现的11种update、34种native工具分支；上游v1类型与Cursor扩展另列。未知将来类型也有明确落点。

| ID | 原生类型/事件 | 归一投影/三端UI | 核心断言 | 证据/验收 |
|---|---|---|---|---|
| V01 | initialize结果、authMethods | 连接/登录状态，不建聊天气泡 | 仅广告能力，不冒充已认证 | L；CUR-01 |
| V02 | auth required / authenticate失败 | 明确主机登录要求 | 不转发配对token、不后台login | L/D；CUR-02 |
| V03 | user_message_chunk | user条目/重放记录 | 区分本地待发送与原生接受，不双份回显 | S/D；CUR-03 |
| V04 | agent_message_chunk + text | assistant文字段，按turn/segment稳定locator | 增量追加，不和终态摘要重复追加 | S/D；CUR-03 |
| V05 | agent_thought_chunk | 1.1类型化公开思考段；旧集合用provider_type明确的只读Fallback折叠展示 | 现有text内容无thinking判别字段，不能偷塞字段或混成最终回答；不挖隐藏推理 | S/D；CUR-04 |
| V06 | text中的Markdown/代码块 | 安全Markdown/代码视图 | 不执行HTML、外链图片不自动加载 | D/P；CUR-04 |
| V07 | tool_call | ToolExecutionCard queued/running | toolCallId实例内稳定；rawInput可为任意JSON值 | S/D；CUR-05 |
| V08 | tool_call_update | 同一工具卡新revision，按字段patch | omission/null按v1语义不覆盖旧name/rawInput/rawOutput；content数组替换而非盲追加 | S/D；CUR-05 |
| V09 | 工具status=completed | succeeded或经可证error/exit修正为failed | 本版presenter会统一发completed，不能忽略rawOutput.error/nonzero exit/rejected | S；CUR-06 |
| V10 | tool content.text / JSON结果 | 工具输出预览+授权全文资源 | 原对象允许披露才保存；不将JSON当命令 | S/D；CUR-05 |
| V11 | tool content.diff | 可信完整差异→FileDiffCard；完整性未知→Tool+FallbackRawCard | 不伪造全文件、行号、删除状态、可应用补丁 | S/D；CUR-07 |
| V12 | tool content.terminal | 关联Tool卡+受控终端输出资源 | terminalId不是新Agent；未声明terminal client能力就不接执行委托 | D；CUR-08 |
| V13 | content.image | ArtifactCard（若有可落地字节） | MIME/大小/hash/解码像素检查；不把base64塞WS | L capability/D；CUR-09 |
| V14 | content.audio | 输出可下载Artifact或不支持说明；输入禁用 | 本机audio=false；不伪装音频输入已支持 | L/D；CUR-09 |
| V15 | content.resource(text/blob) | 内容资源/ArtifactCard | 输入须embeddedContext=true，本机false所以禁发 | L/D；CUR-10 |
| V16 | content.resource_link | 授权可解析时Artifact，否则Fallback可读引用 | 远程URL/fileURI不是下载授权；防SSRF/路径逃逸 | D/S；CUR-10 |
| V17 | session/request_permission | ApprovalDialog | allow_once/deny显式选择，optionId从本请求按kind映射，不硬编码字符串 | D/S；CUR-11 |
| V18 | permission取消/超时/并发决策 | 原ApprovalDialog终态+一次反向回复 | cancelled或真实reject；旧revision不能批准新范围 | D/P；CUR-12 |
| V19 | cursor/ask_question | 新能力下QuestionnaireCard提案；旧端Fallback+cancelled | 多题/多选不能投射为二选一权限 | D/S；CUR-13 |
| V20 | cursor/create_plan | ApprovalDialog+计划全文资源；准许后可Artifact | rejected/cancelled显式回复；禁止以-32601当拒绝 | D/S；CUR-14 |
| V21 | plan update | 只读计划/待办进度，关联工具卡或Fallback | merge/replace依协议，不伪造执行成功 | S/D；CUR-15 |
| V22 | cursor/update_todos | 关联ToolExecutionCard输出或只读Fallback | merge=true按todo id合并，false替换；有RPC id要终结回复 | D/S；CUR-15 |
| V23 | cursor/task | 子任务结果卡/原Tool卡，未知细节Fallback | 展示现有结果，不在corral里另启动一个同名Agent | D/S；CUR-16 |
| V24 | cursor/generate_image | 可信文件→ArtifactCard，未产生文件仍Tool/只读提示 | filePath仅建议位置，不证明文件已存在/输出成功 | D/S；CUR-16 |
| V25 | available_commands_update | 当前session动态CommandCatalog | 新列表替换旧目录，非静态文档大全；选择只填草稿 | S/D；CUR-17 |
| V26 | current_mode_update | Agent/Plan/Ask状态选择器 | 映射运行时mode id；不是TUI↔GUI切换 | S/D；CUR-18 |
| V27 | config_option_update / configOptions响应 | 模型/配置选择器，未知只读Fallback | 上游定义不代表本机每项都发；不未经授权切高级模型 | D/S；CUR-18 |
| V28 | session_info_update | 真实session标题等元数据 | 用户显式rename优先；不能把自动命名当用户改名 | S/D；CUR-19 |
| V29 | usage_update | Usage看板，仅实际报告值 | 本机初始化没广告此能力、无业务收据；未知为null，不显示$0 | D/U；CUR-19 |
| V30 | subagent_spawned | 关联父工具的只读子任务节点/保真Fallback | 本版代码有门控，未验证不协商实验_meta | S/U；CUR-16 |
| V31 | subagent_state_update | 原节点状态更新 | 不按title合并不同实例；未知状态不猜终态 | S/U；CUR-16 |
| V32 | cursor/list_available_models | 服务端版本化模型发现，不是通知卡 | S中存在扩展方法；不是官方稳定公开保证，需按版本fixture | S/U；CUR-18 |
| V33 | prompt stopReason=end_turn | 主动turn完成，保持session Ready | 未完成背景工具不一并标成功 | D/S；CUR-20 |
| V34 | stopReason=cancelled | 明确取消的turn终态 | 取消不是模型错误；未决permission均cancelled回复 | D；CUR-20 |
| V35 | max_tokens/max_turn_requests/refusal/未知stop | 原生原因提示，未知保真Fallback | 不能一律“完成”；模型拒绝不是认证失败 | D/U；CUR-20 |
| V36 | JSON-RPC error | 关联操作的明确错误状态/安全详情 | code/message/data脱敏，不能丢关联或无限转圈 | L/D；CUR-21 |
| V37 | EOF/非0退出/半行/非法UTF8/超长行 | 会话失联/解析失败；保留已有窗口 | 未闭合turn不补造success，未决副作用unknown | P；CUR-21 |
| V38 | 未知notification/update/content | FallbackRawCard+安全原始资源 | 不丢整页；不是可执行卡片 | P；CUR-22 |
| V39 | 未知反向request | 明确-32601，并取消可能不安全的当前turn | 不只显示Fallback后不回；已知计划/问卷用专门拒绝协议 | P；CUR-22 |
| V40 | 原生TUI ANSI/OSC/终端提示 | 只在Terminal视图处理 | OSC剪贴板/外链需确认，不能混成ACP事件 | P；CUR-23 |

### 4.1 全部34类本机native工具分支的覆盖

本表来自固定安装包 `4791.index.js` 的 tool-call-presentation module，而非猜测工具名称；原始清单与hash见 [inventory](evidence/cursor/native-output-inventory.json)。工具名只作信息，不形成执行能力或授权。

| 分组 | 本机分支（逐一覆盖） | 首选卡片 | 必须附加的处理 |
|---|---|---|---|
| 文件/诊断读取 | readToolCall、readLintsToolCall、readMcpResourceToolCall | ToolExecutionCard | 正文/诊断/资源原始结果授权Blob化，不反推修改 |
| 目录/搜索 | lsToolCall、globToolCall、grepToolCall、semSearchToolCall、listMcpResourcesToolCall | ToolExecutionCard | 截断标记/错误保留，列表超预算只展示真实部分 |
| 终端执行/输入 | shellToolCall、writeShellStdinToolCall | ToolExecutionCard | exitCode=0才可证shell成功；stdin写入不等于命令完成 |
| 文件变更 | editToolCall、deleteToolCall、applyAgentDiffToolCall | ToolExecutionCard+有条件FileDiffCard | 不从工具名猜真实patch；applyAgentDiff未给可证diff时也降级 |
| 网络/MCP | fetchToolCall、webFetchToolCall、webSearchToolCall、mcpToolCall | ToolExecutionCard | HTTP/工具错误、rejected/permissionDenied区分；不自动抓取外链 |
| 计划/待办/思考 | createPlanToolCall、updateTodosToolCall、readTodosToolCall、reflectToolCall | 计划审批/工具卡/只读Fallback | reflect是工具，不等同公开Thinking；createPlan走明确拒绝协议 |
| 人类提问/模式 | askQuestionToolCall、switchModeToolCall | 问卷提案/工具卡+模式状态 | 问题不能伪装工具权限；模式变化需runtime确认 |
| 生成/采集媒体 | generateImageToolCall、generateVideoToolCall、recordScreenToolCall | ToolExecutionCard+验证后ArtifactCard | 建议路径/进行中不等于已有artifact；系统媒体权限不自动授予 |
| 子任务/环境 | taskToolCall、computerUseToolCall、setupVmEnvironmentToolCall、replaceEnvToolCall | ToolExecutionCard，复杂内容Fallback | corral只展示原生执行，不另启subagent，不记录环境变量/凭据 |
| 长任务/报告/截断 | startGrindPlanningToolCall、startGrindExecutionToolCall、reportBugfixResultsToolCall、truncatedToolCall | ToolExecutionCard+必要Fallback | 原生长任务不被UI超时杀掉；truncated不伪装全文 |

未来新增case统一进入V38；M1 CI需验证这34项仍全部出现在fixture覆盖清单，版本升级发现新case不自动当已适配。

## 5. 卡片转换的精确规则与三个高风险差异

### 5.1 稳定身份、patch与成功判据

映射键为 `(instance_id, native_session_id, toolCallId)`；本机没有可靠toolCallId时不按标题/输出hash猜同一工具，产生独立Fallback并审计。card_id从首次规范化映射表持久保存，绝不把原生toolCallId直接假装UUID。卡片与承载item同session/locator/revision，更新完整卡片再发布replace。

ACP v1 ToolCallUpdate中字段缺失/部分null语义保留旧值，不用完整对象覆盖把工具名/输入丢空；content更新按原生规范替换。initial update先到而tool_call缺失时建可读provisional卡，工具身份不变；不能凭空认定queued→succeeded的中间态真实发生。

queued←pending，running←in_progress；failed←failed或版本化rawOutput明确error、permissionDenied/rejected、shell exitCode≠0。completed在本版只是生命周期已结束信号；已证成功才succeeded，无法确定时unknown，UI可标“已结束，结果未知”。不可从preview中搜索“error”决定状态。缺省exit_code=null，禁止填0；取消只在原生/操作结果可证时记cancelled。

### 5.2 Diff完整性不能伪造

S证据：本版 editToolCall 优先用 beforeFullFileContent/afterFullFileContent；否则会从diffString剥hunk标记、拼成oldText/newText，片段间甚至插入省略分隔。ACP v1 content.diff本身没有可靠“完整文件”标记和原始行偏移。故：

- **可证完整前/后文件、合法路径、操作语义及来源时**才用标准库生成FileDiffCard hunks，逐项核对old/new行数；保存完整差异Blob与来源hash，不能套用客户端位置猜测。
- 只有一般ACP diff旧/新字符串而无法证实完整性时，展示工具执行卡+只读“Provider差异片段”Fallback，保留原始diff对象；不随便写old_start=1，不声称可应用、不自动apply。
- 不能靠检查字符串有没有省略符证明完整；单hunk片段也可能没有省略符。没有before不能把修改标新增，没有newText不能把超时标删除；清空文件与删除文件须原生kind/真实结果区分。
- 全量Diff增强属于M2独立探针：真实认证样本证明native完整标记可取得，或可审计的授权工作区前后快照。并发用户改动与未跟踪文件须有归属说明；不以git diff HEAD冒充本次工具独自产物。

### 5.3 计划拒绝与“非阻塞通知”的真实行为

S证据：本版create-plan handler在-32601/不支持的异常分支会创建计划文件，并可能返回success。因此**不支持计划批准不能返回Method not found当拒绝**；应回`outcome.rejected`或`outcome.cancelled`，并按native结果确认。不把“创建计划文档”本身等同“批准执行代码”。

本版update_todos/task/generate_image通过connection.extMethod发出，即便官方文档称notification。处理规则：有id→按准确响应schema终结；无id→不回复。待办回应accepted仅表示已接收/存储这些待办，不表示待办已执行；task的completed回应只确认已展示既有原生完成事实，不创建新任务；无法证实的task/image返回rejected/cancelled，不捏造artifact路径。未知shape取消并保真，不能悬挂pending map。

相关公开代码定位、模块hash与摘录见 [源代码证据](evidence/cursor/installed-public-code-evidence.json)、[细节](evidence/cursor/cursor-acp-source-details.json)、[分支清单](evidence/cursor/native-output-inventory.json)。这些是版本证据，不授权依赖所有未公开内部实现。

## 6. 审批、计划、问卷的双向控制

### 6.1 标准权限到ApprovalDialog

仅原生`session/request_permission`可形成真实权限交互；工具pending、TUI y/n文字和模型“请确认”不是授权请求。原生optionId是opaque；从options.kind找`allow_once`和`reject_once`，最多映射各一个。禁止把allow_always/reject_always偷换成一次许可，禁止按数组第一项默认放行。出现多个allow_once的问答型回退或无法唯一确定选项时，走取消/问卷，不臆选。

每个pending绑定native request id、session/instance/tool、Corral approval_id、revision、内容hash、截止时间≤120s。端侧只传Corral id与决定；服务端执行CAS、鉴权、有效期/实例检查后才返回原native optionId。未收到真实native结果之前状态pending/结果unknown，不能先绘“已批准”。

拒绝示例是完整JSON-RPC，不含真实会话或秘密；id是原生反向request的id，不是Corral WS的id：

```json
{"jsonrpc":"2.0","id":"native-permission-17","result":{"outcome":{"outcome":"selected","optionId":"reject-once"}}}
```

只有该请求真包含上述optionId才可这样回。取消示例：

```json
{"jsonrpc":"2.0","id":"native-permission-17","result":{"outcome":{"outcome":"cancelled"}}}
```

### 6.2 计划与问卷

create_plan的plan/todos保存成授权文本资源；ApprovalDialog.scope_text明确“批准这份计划”的范围，允许一次→accepted，拒绝→rejected，不凭payload自带isProject放大授权。客户端不得回宿主planUri；如必须创建计划文件，只由主机在授权目录下完成并返回合法原生引用。

ask_question的title/questions/options/allowMultiple完整保留，回答必须逐题验证questionId和optionId，单选最多1、多选仅所给选项，无重复/未知项，不把字符串答案拼成shell。旧UI或未批准新schema的客户端回cancelled：

```json
{"jsonrpc":"2.0","id":"native-question-18","result":{"outcome":{"outcome":"cancelled"}}}
```

新表单回答示例：

```json
{"jsonrpc":"2.0","id":"native-question-18","result":{"outcome":{"outcome":"answered","answers":[{"questionId":"q1","selectedOptionIds":["option-b"]}]}}}
```

answered不是权限许可。未知blocking交互不能仅显示Fallback然后不回；已知协议用明确拒绝，未知方法回-32601并取消当前不明执行链。断线时pending请求不因手机离线默认同意，截止到拒绝/取消；已有持久决策重送只返回原结果。

### 6.3 交互状态机

| 当前状态 | 事件 | 前置条件 | 动作 | 下一状态 |
|---|---|---|---|---|
| Absent | 原生反向request | session归属正确、schema/类型支持 | 持久id/内容/截止时间，投递卡片 | Pending |
| Pending | 用户选择 | scope/revision/instance匹配、未过期 | CAS预占，持久决策意图，发一次native response | Resolving |
| Pending | 不支持问卷/用户取消/截止到期 | 尚未有决策 | 发类型正确cancelled/rejected，禁止默认选项 | Cancelled |
| Resolving | native效果可证 | 同id同instance | 持久最终结果并更新卡片 | Resolved |
| Resolving | 崩溃/写入未知 | 无法证明外部效果 | 停自动重发，查询/人工恢复；卡片明确待对账 | Unknown |
| Resolved/Cancelled | 同operation重送 | 内容摘要一致 | 返回已存结果，无新响应 | 原状态 |
| 任意已终结 | 另一选择/旧revision | 已有终态或内容变化 | 冲突可见，不覆盖原决策 | 原状态 |

## 7. 目录、技能、@上下文与快捷指令

**主目录来自本session的available_commands_update。** S证据显示本版loadCommands(includeSkills=true)，故技能可能已经在该目录里，不另造静态内置大表。官方slash页是使用说明，不是当前会话的运行时清单；/fork、/rename、/model、/shell等即便在文档中，也不等于ACP可执行或无UI副作用。

- 每次更新替换整个原生目录，稳定id绑定provider/instance/native name，刷新revision。不能从本机另一个session缓存混入，也不能把copy-request-id等桌面剪贴板命令当手机已实现。
- 运行时目录缺失时才做预算内的文件发现。候选根为当前工作区的`.cursor/skills`、`.agents/skills`及**用户明确授权**的本用户资源根；兼容`.claude/skills`/`.codex/skills`不能自动扩权读取全home。嵌套目录只在当前文件作用域且同预算内发现，不能按官网“会自动发现”无界扫描仓库。
- CTR-05预算原样保留：4096 entries、1024文件、深度8、单文件256KiB、全轮2MiB、200ms、symlink≤4跳且canonical target在授权root；不执行skills脚本、不打开MCP凭据文件、不记录原生私有路径。frontmatter只取安全name/description/显式调用标记；disable-model-invocation不等于隐藏用户手动命令。
- 目录不完整用complete=false+真实warnings；source=runtime/project/user，不能把文档预置列表伪装runtime。空目录不是失败；未知/危险本地UI命令disabled并解释，不偷偷转换成prompt文本执行。
- 选候选只写本地草稿；发送前验证catalog revision与当前instance。ACP公开slash通过session/prompt的text发出，但**仅对已证运行时支持的命令**开放；服务端本地控制命令另有受控Action，不直接拼脚本。
- `@file/@folder`不是普通slash。客户端显示授权的相对路径/符号索引，服务端用opaque file reference映射宿主路径；路径在主机验证，不能让手机提交任意绝对路径。
- 本机embeddedContext=false：不发送ACP resource内嵌块假装有@上下文。经该版本探针通过才使用resource_link；未验证时可经用户确认将授权相对路径作为文字参考，明确是文字而非已读取/已附加上下文。@code按符号或行范围附加需要独立native能力证据，不能从字符串“@code”推断已生效。
- 图片输入虽广告image=true仍需验证格式/大小/归属；音频输入禁用。Web URL、外部文件、跨工作区资源均不因@出现而获授权。

## 8. Print/PTY降级的确定规则

只有目标版本不支持ACP或用户明确只要批处理时才用原生print。命令组合依据当前help可用参数，不把--input-format/JSON-RPC循环当支持事实。print会按原生权限与工具策略运行，官方页面对“是否可写”的表述互有差异；**不依据文档一句“不会改文件”建立安全边界**，必须在隔离fixture验证真实权限，默认不传force/yolo。

stream-json归一：system/init→运行元数据；user→用户记录；assistant→正文；tool_call started/completed→工具卡；terminal result→终态。没有result而非0退出是失败，不能为完整性补success。--stream-partial-output时只追加`timestamp_ms存在且model_call_id不存在`的新text；带model_call_id的是buffered flush，终态flush/result用于核对而不再追加，否则同一回复会重复2～3次。不启partial时按完整assistant segment追加，result是聚合快照而非新的assistant消息。

官方print文档称Thinking suppressed；本机另有隐藏--show-thinking，说明为json终态用。两者不构成“stream实时Thinking可用”的证据，不使用隐藏flag承诺跨版本能力。需要实时Thinking应以ACP真实agent_thought_chunk为准。

纯TUI旧版本仍由CTR-07终端模拟器处理；不建立词法规则识别“批准/完成”，不将屏幕diff转为FileDiffCard。解析不出时标terminal_only/unknown，保留原生终端；GUI不是必须以不可靠提取换取“看起来支持”。

## 9. 现有契约缺口与版本化增量

以下不是本次擅改：冻结schemas中的provider枚举尚无cursor；native_protocol已有acp；Card只允许五种已定义卡；ProviderState无awaiting_input。**把新对象塞进现有严格schema会被正确拒绝。**

| ADR | 决议/实施门 | 兼容要求 |
|---|---|---|
| C-ADR-01 | 以版本化1.1 schema/profile加入provider=cursor与Cursor能力，不修改旧schema的$id含义 | 旧profile完整保留；新端显式协商新profile，未知版本明确unsupported；回到旧profile只能终端降级且保留同等身份安全，不冒充Cursor GUI |
| C-ADR-02 | 新profile能力声明只根据实际initialize/auth/new/load/catalog结果，不按品牌固定全开 | 旧客户端不得收到旧枚举不认识的cursor Session/Manifest；合法unknown/terminal视图或不列GUI动作，不能让整列表解码失败 |
| C-ADR-03 | 新增QuestionnaireCard与question_answer动作、awaiting_input标识，作为独立交互能力评审 | 未协商仍用原Fallback+明确cancel；不能扩写原ApprovalDialog使老端误批准 |
| C-ADR-04 | Native binding必须先通过raw/echo/stderr/退出恢复和多写者探针 | 新增私有worker/旁路Agent托管不是解决此门的方法；存量TUI不受改动 |
| C-ADR-05 | 缺失完整diff/原生usage/clone/rename/mode-resume证据时诚实缺省 | 普通对话和工具可先可用，不能据部分可用宣布“全量适配” |
| C-ADR-06 | 1.1明确公开thinking内容判别、set_execution_mode/set_config_option/answer_question控制动作 | 旧ConversationItem只有text/resource/card，旧mode_switch仅tui/rpc；不能把执行模式/配置动作伪装进去 |

闭集capability枚举自身也不具任意新字符串前向兼容性，因此不是只加一个`provider_cursor_acp_v1`字符串就能接旧profile。M0/M1必须先评审版本路由、schema bundle、双版本fixture和降级行为；不在本蓝图暗改CTR-03的协商规则。

执行模式增量动作使用Corral operation_id/session_id/expected_instance_id，mode_id只能来自当前原生modes；配置动作再绑定config_id/value及配置revision，只接受原生声明的类型/候选。它们分别映射session/set_mode、session/set_config_option，不冒用既有mode_switch或把model选择当模型prompt发送。公开thinking使用明确内容类型并标来源，旧profile合法落为FallbackRawCard(provider_type=cursor.agent_thought_chunk)，不能把隐藏推理补出来。

问卷增量最小数据模型：保留现有卡片共通身份；新增body.questions（稳定id/prompt/options{id,label}/allow_multiple）、expires_at、state(pending/answered/skipped/cancelled/expired)。答案动作包含operation_id、expected_revision与逐题option_ids；服务端按原始问题再次验证集合、单/多选数量和期限。问题/选项总数上限分别16/32，总卡片≤1MiB，WS仍引用资源；UI不回传原生请求id/宿主路径。批准此增量后才编译进Card union；本次不修改原十份Schema。

## 10. 全生命周期流水线与实施里程碑

| 阶段 | 施工范围/交付 | 机械门与用户场景 | 当前事实 |
|---|---|---|---|
| M0a 机制探针 | 官方版本/帮助/隐藏ACP、无凭据initialize、认证边界 | CUR-01/02：真实响应、版本/hash、无prompt无凭据泄露 | 本次L PASS |
| M0b 承载探针 | 私有tmux raw/no-echo、独立stderr、>4KiB输入、退出termios恢复、多写者/EOF | CUR-23：先自检socket；8424字节初始化已过；其余须补独立场景 | 部分L PASS，不冒称整门通过 |
| M0c 契约评审 | Cursor provider/profile版本、问卷增量、旧端降级与能力闭集 | schema正反fixture、旧profile一字不变、未知provider不崩列表 | 本蓝图设计交付，实施前评审 |
| M1 协议解析器 | 原生双向codec、生命周期、RPC关联、分片/超限/错误/反向请求 | CUR-03～06/11～14/20～22；必须先红测再实现 | 未实现；独立测试席负责红测 |
| M2 投影与卡片 | 34工具类型、公共五卡、可信Diff/Artifact、窗口/重放去重 | 原生NDJSON→projection→Card schema；同工具稳定id/revision；未知保真 | 未实现；不能照fixtures假写只支持样例 |
| M3 完整交互与目录 | 新问卷schema/UI、计划拒绝、动态skills/命令/@上下文、权限期限 | CUR-13～19；不自动allow，选择候选不发主机 | 未实现；问卷缺席不得叫全UI支持 |
| M4 Android+Desktop联调 | 同一主机同会话原生真实读/写/终端/权限/取消/历史/通知，iOS同fixture校验 | 当前候选二进制，双端截图与原始trace，慢网断线/重启/旧端 | 尚未运行，禁止用本次initialize收据替代 |
| M5 iOS与非回归封口 | iOS同协议业务验收；三端资源/后台/滚动/性能门；用户真机 | 环境闸→冻结同批A/B/A/B→秒开无空白；OS权限/分享实机验证 | 未运行，不放宽稳定金标准 |

开发、测试、审查按项目编排分席；红测依公开任务书与本矩阵独立生成，开发不偷看盲测。每个变更一事一PR，先复现再修，禁止把文档设计当产品格的直接施工授权。

### 10.1 必跑业务场景与证据责任

| 场景ID | 可复现操作/输入 | 必须看到的结果 | 责任/追踪 |
|---|---|---|---|
| CUR-01 | 固定版本官方入口，发送protocolVersion=1 initialize | JSON-RPC单行、真实能力，不因help缺项误判 | 测试；REQ-04.1/CTR-05.1 |
| CUR-02 | 隔离无授权调用session/new；另测已授权正常路径 | 明确auth required vs真正Ready，无自动login | 测试；REQ-04.1/CTR-05.1 |
| CUR-03 | 短问答→工具→第二段文字→下一轮；另load历史 | 用户/助手/工具顺序稳定，无回显与摘要重复 | 测试+双端；CTR-04.2/05.2 |
| CUR-04 | 支持模型公开Thinking/不支持模型/代码块与恶意HTML | 只显示真实思考，未知不编造，内容不执行 | 测试+双端；CTR-06.4 |
| CUR-05 | 分片tool_call/update、update先到、rawInput为scalar | 一工具一卡、字段patch正确，不panic | 测试；CTR-06.1/06.2 |
| CUR-06 | shell exit 7、MCP error/rejected、缺失结果 | failed/unknown真实，不因completed统一绿 | 审查探针+测试；CTR-06.2 |
| CUR-07 | 完整修改、片段diff、删文件、清空文件、并发用户改动 | 仅可信差异高级卡；其余明确片段，无假行号 | 审查探针+双端；CTR-06.2/06.5 |
| CUR-08 | 终端工具输出和stdin后续写入；未广告terminal client方法 | 不另起Agent，不执行未支持委托 | 测试；CTR-05.2/06.2 |
| CUR-09 | 真实小图、超限/畸形图、音频输入 | 安全artifact/拒绝，image广告不等于所有媒体支持 | 测试；CTR-06.3/06.4 |
| CUR-10 | @workspace文件、越界symlink、外部fileURI/HTTP URL | 只授权内容可读；不因引用变成SSRF/文件读取授权 | 安全审查+测试；CTR-05.3/06.4 |
| CUR-11 | 真实权限请求：allow_once、reject_once、只有always、多个allow选项 | 精确绑定选项，一次许可，歧义默认取消 | 审查探针+双端；CTR-06.3 |
| CUR-12 | 审批双端竞争、过期、回包丢失、断线 | CAS一决策、无自动重发/自动批准，unknown可见 | 测试；CTR-02.4/06.3 |
| CUR-13 | 多题单选/多选问卷、未知选项、老客户端 | 新表单正确回答；旧端保真并cancel不挂死 | 双端；REQ-04.4/CTR-06增量 |
| CUR-14 | 计划批准/拒绝/客户端不支持；注入-32601对照 | 拒绝不走保存计划后success的fallback路径 | 审查探针；CTR-06.3 |
| CUR-15 | todos merge/replace；同method分别带id/不带id | 正确更新与终结回复，无pending map积累 | 测试；CTR-03.4/06.4 |
| CUR-16 | 子任务/图像/视频/录屏/环境工具、实验subagent类型 | 每个原生工具有真实状态或保真卡，不擅自另执行 | 测试；34分支覆盖 |
| CUR-17 | 运行时增删skill、换instance、符号链接环/超预算 | 目录真实、预算可解释、点击只写草稿 | 测试+双端；CTR-05.3 |
| CUR-18 | agent/plan/ask切换、模型选择/配置变更失败 | 模式与传输不混淆，失败回滚；不私自调用高级模型 | 测试+双端；CTR-05.2 |
| CUR-19 | 自动标题、显式改名、未知usage、原生list工作区边界 | 用户名不被覆盖，金额null，外工作区不泄露 | 测试；CTR-05.4/05.5 |
| CUR-20 | 用户cancel、模型拒绝、token上限、正常完成+背景任务 | 原因精确，cancel不等返回假ACK，背景卡不假完成 | 测试+双端；CTR-05.1 |
| CUR-21 | 半行、0-id response、null result、重复键、非法UTF8、native EOF | Codec正确或有限时失败，已有窗口不丢 | 测试；CTR-03.4/03.5 |
| CUR-22 | 未知update/原生request/新工具类型 | 不崩页、只读保真、请求必终结不误批准 | 测试；CTR-06.4 |
| CUR-23 | 已运行TUI、8KiB原生ACP、stderr噪声、另一tmux session、退出 | TUI零侵入；raw/echo/FD边界/termios恢复正确 | 测试；CTR-07.1/07.2 |
| CUR-24 | 手机断网、切前台、daemon重启、旧instance复用、100万条窗口 | 不多起模型，不重发未知prompt；读取锚点与资源有界 | 双端+性能；CTR-02/04/08 |

认证业务实测必须用明确授权的账号/模型与隔离工作区；不读取任何真实凭据文件。未经允许不启Opus/禁用模型；本次没有发送模型prompt。与API收费/权限/真实工具相关的U项不能靠合成fixture写PASS。

## 11. 性能、资源与安全封口

- 首屏从Corral持久窗口开，默认最近32项/64KiB，不等session/load的全历史重放。首次导入历史后台单独记进度/时长；重复打开不再次全量load。原生ACP无历史页接口不妨碍Corral自建索引，但不能说“原生已支持窗口分页”。
- ACP更新没有通用原生seq/message-id。Corral以实例/本次load或live阶段/接收顺序落账，不按相同文本hash跨turn去重；重复语句是合法内容。存在原生重连缺口而无可证明水位时新stream reset，不能盲拼旧流。
- 卡片/正文渲染批次≤一显示周期（16.7ms目标），工具最新状态可合并但终态/权限不可丢。Reading保存locator+offset，不被思考展开、diff或artifact高度变化拉到底。
- reader、pending、工具注册表、stdout spool、stderr轮转、Blob/窗口缓存均有上限；pending RPC≤64、权限/问卷≤16，超界拒绝新输入并可见BACKPRESSURE。stderr单runtime8MiB轮转×3，含敏感内容过滤；不固定频率spawn子进程，空闲不扫描skills或会话库。
- 原生权限边界也不能夸大：S证据中本版requestPermission遇缺失toolCallId会直接返回approved=true而不发ACP请求；这不等于已证明漏洞，但说明GUI不能承诺“每次工具动作都经过手机审批”。只回应实际请求，原生allowlist/sandbox仍是原生执行边界；须在授权fixture中核验，不能私改vendor包或用force掩盖。
- Path/身份验证沿CTR-01/02；文件/媒体/权限响应逐session/workspace/instance鉴权。禁止以“本机路径”或“模型说需要”豁免授权；隐藏Thinking/环境变量/主机秘密不通过Fallback泄露。
- 修改产品码之前先跑`sh tools/perfbase/envcheck.sh --gate`，性能比较遵既有三夹具四段A/B/A/B契约与B/A≤1.10；已读冻结性能CONTRACT仍有blocked边界，旧null/INCONCLUSIVE JSON不放行。新100ms目标分冷暖/网络测，不能拿ACP初始化耗时或cache复用当完整打开性能。
- 真实验收至少需要：精确CLI/服务端/端构建与hash、运行时能力、脱敏原生帧、规范化事件/Card、操作结果/未知窗口、双端截图、慢网与退出资源证据。单测/本次文档校验不替代三端实机与用户真机“秒开无空白”。

## 12. 交付与研究来源

本次已交：此设计/遍历矩阵、官方文档来源hash清单、本机帮助与参数收据、公开安装代码版本证据、无认证ACP direct与tmux raw传输收据。没有改产品码，没有安装/更新Cursor，没有读取任何凭据文件原文、没有登录、没有调用模型、没有运行带权限工具，没有开启其它席位。

官方文档（研究时取得，可能先于/后于本机版本；按D级使用）：

- [Cursor ACP](https://cursor.com/docs/cli/acp.md)：stdio、会话与扩展；示例自动allow仅作反例，不能照搬。
- [输出格式](https://cursor.com/docs/cli/reference/output-format.md)、[Headless](https://cursor.com/docs/cli/headless.md)、[参数](https://cursor.com/docs/cli/reference/parameters.md)：print与ACP不能混为一谈。
- [Slash](https://cursor.com/docs/cli/reference/slash-commands.md)、[使用](https://cursor.com/docs/cli/using.md)、[Skills](https://cursor.com/docs/skills.md)、[权限](https://cursor.com/docs/cli/reference/permissions.md)、[配置](https://cursor.com/docs/cli/reference/configuration.md)。
- [ACP v1 Schema](https://agentclientprotocol.com/protocol/v1/schema.md)、[Tool Calls](https://agentclientprotocol.com/protocol/v1/tool-calls.md)、[Content](https://agentclientprotocol.com/protocol/v1/content.md)、[Slash](https://agentclientprotocol.com/protocol/v1/slash-commands.md)。上游draft/RFD不是本机运行时能力。

下载来源/状态/hash：[Cursor文档清单](evidence/cursor/official-source-manifest.json)、[ACP文档清单](evidence/cursor/acp-source-manifest.json)。完整研究快照仅保留在项目内研究临时目录，不作为规范文件或把第三方示例变成我方实现。最终事实以固定版本L/S证据、行为以本蓝图P与上位CTR共同约束；不明事项留U门，不能猜测放行。

离线复核：`python3 server/docs/blueprints/verify_cursor_design.py`检查40遍历行、34工具分支、11种本机update、6种Cursor扩展、24场景及两份实测收据；随后`python3 server/docs/tools/validate.py`复验原需求/契约与全部本地链接。设计收据见 [CURSOR-GUI-ADAPTATION-VALIDATION.json](CURSOR-GUI-ADAPTATION-VALIDATION.json)，校验代码见 [verify_cursor_design.py](verify_cursor_design.py)。两者均不调用模型或运行产品，不把合成/静态覆盖当业务验收。
