# PG-01 · Native ACP pane：先持久预约，再绑定，再释放启动门

> **Sol 架构签署：批准 host-only before-create durable reservation + pane-created/start-gate SPI，附以下强制条件。** 这是主机内部生命周期增量，不改变 v1/1.1 wire、普通用户 pane 的创建语义或 NF-01 的3s预算。不是“CreateWindow 与文件事务天然原子”的声明。

关联：[M4任务书](../blueprints/CURSOR-GUI-M4-WIRING-SPEC.md)、[DR-01兼容路由](ADR-M4-DRIVER-COMPAT-ROUTING.md)、[IJ-01持久移交](ADR-M4-INGRESS-JOURNAL.md)。

## 1. 事实与确定性复现

源锚点：main `170a6d1d87955532f4a647e383dc8049973d679e`；开发工作树 `195815079d2461416f4025cfaf63c217885c47da` 的 `server/internal/cursorprovider/tmux_transport.go` / `server/internal/bridge/create_window.go`。

现有构造先 `CreateWindow` 执行 native `agent acp`，随后写 `@corral_acp_binding`、读 PID/birth，返回 `NativeLease` 后才由 host 保存。以下两个间隙均是真实顺序缺口，不依赖模型响应：

1. 在 CreateWindow 成功、set-option 尚未执行时暂停构造；用全新 legacy ref 请求列表以外的订阅/输入接口。仅在返回 Lease 后登记的 guard 没有此新 pane 的私有记录。
2. 在上述间隙或 Lease 返回但 host 尚未 fsync 时杀死 daemon。tmux/native 可以继续存活，但恢复器不能仅凭已提交的确定归属判断是否可认领、终止或重新启动。

测试须用可控 latch/故障注入停在这些边界，不用 `time.Sleep` 碰时序。源审查证明缺口；**架构席没有运行产品级冷 ref 竞争或 daemon crash 验收**。

架构席已实际运行隔离 tmux 3.7c、合成进程、真实 FIFO permit gate：[探针收据](../blueprints/evidence/cursor/m4-native-pane-gate-probe.json)。显式短 socket 并自检；绑定、raw/no-echo、输出捕获先完成，随后单次 permit 才出现第一字节；exec 前后 pane 根 PID 相同；只清理自己的 server。没有启动 Cursor、模型或生产9900。

两个未获批准的替代：本机 `new-window ''` 没有留下预想的无进程 pane，不能把 `split-window` 的 empty-pane 文档套用到它；单独 `kill -STOP $$` 的合成启动在未由 host 发 SIGCONT 时也到达后继输出，继续信号来源未取证，**SIGSTOP 不能单独充当授权启动门**。

## 2. 身份、预约与准入

### 2.1 精确身份

| 名称 | 必需内容与约束 |
|---|---|
| `ServerIncarnation` | 已验证的规范 socket 路径、socket 文件设备号/inode/owner、tmux server PID 与内核 birth identity、主机启动代次；连接须证明 `#{socket_path}` 和 `#{pid}` 匹配。路径、pane ID、PID 单独均不充分。平台不能取得可靠 birth identity 时拒绝托管，不降级为秒级字符串猜测。 |
| `Reservation` | CSPRNG UUIDv4 `reservation_id`；host/conversation/operation/workspace ID；ServerIncarnation；目标 session ID；native executable 的已验证路径与策略身份；创建 daemon 实例/租约代次；绝对创建截止时间；阶段与单调事务 revision。创建时尚无 pane/PID 的字段必须为 null，不填假 PID。 |
| `BoundPane` | Reservation + 精确 window ID/pane ID、pane tty、创建关联证据、`@corral_acp_binding == reservation_id`；不得靠窗口标题识别归属。 |
| `NativeLease` | BoundPane + 根 PID/内核 birth；`native_execution` 区分 `not_released`、`may_have_started`、`started`。bootstrap 的 PID/birth 不等于 native 握手已完成。 |

socket 文件元数据与 server birth 必须在创建边界重验，避免陈旧路径重绑。`#{pane_id}` 必须通过精确枚举或等价严格查询确认存在；`display-message -t` 在目标丢失时可能回退当前 pane，输出非空不是存在性证明。tmux metadata 不是抗同账户攻击的签名；本规则保护远程/并发/崩溃边界，不声称可抵御已经控制主机账户的攻击者。

### 2.2 before-create 顺序

先 fsync Reservation（新文件还须 fsync 父目录），再把其创建 fence 发布到**所有** legacy/Common 入口共用的 host registry，取得发布确认，之后才可调用任何创建 pane/window 的 tmux 命令。仅在 cursorprovider 私有 map 中登记不合规。

每个 socket incarnation 的创建/冷 ref 绑定共享同一 admission generation：

- 创建前已验证的普通 pane lease 可以继续快路径使用；不要为了新建 Cursor 阻塞所有既有终端输入或持有 fsync 大锁。
- 创建中的新增/未知 pane 在核实 private/public 归属前不得获发普通 legacy lease。列表过滤只是展示，不是授权。
- 已进入队列但尚未提交的冷 ref 订阅、输入、resize、scroll、kill/rename/clone、GUI RPC、输出 pipe、截图/快照读取，必须在实际绑定/执行点按当前 generation 再检查。不能“请求进来时检查一次，之后裸写”。
- 预约成为 private exact pane 记录后，正常用户 pane 恢复原准入；新出现的非托管 pane 应通过有界冷绑定解析恢复可用，不得永久笼统封禁同 socket 的用户创建。
- 进程启动时先载入/协调未决预约，再开放 API admission。持久化失败、guard 未发布、server 代次不符，均不得先创建再补账。

## 3. 可实现的启动门及 SPI

### 3.1 唯一允许的因果关系

`ReserveDurable → PublishFence → CreateGatedPane → BindDurable → GrantDurable → ReleasePermit → NativeHandshake → PublicReady`。

CreateWindow的原始参数必须携带R：临时window name为`corral-acp:<reservation_id>`，bootstrap的固定arg0为`corral-acp-gate:<reservation_id>`，且R在任何shell插值前按UUID文法验证。这只是创建时关联线索，不能单凭名字授权认领/kill。native专用创建seam必须在设置rename/title等附加选项前，把原始成功ACK中的精确pane/window交给生命周期协调器；后续选项失败不能抹掉已创建对象的身份。tmux创建与host fsync仍是两阶段，不宣称跨资源原子事务。

创建的第一个进程只能是**极小的一次性 bootstrap**：先等待 host 私有 permit，再 `exec` 官方 native CLI；不允许先启动 Agent、事后暂停。允许普通 shell 的重定向/门控；不允许新增私有 Agent worker、代写模型事件或替代官方 ACP。现有通用 `bridge.CreateWindow` 不保证此协议；应给 native 路径独立的 reserved-create seam，不改变普通 Pi/Grok/TUI 的通用创建语义。

一个已实探可用的实现是 private-root 内0700目录、0600 FIFO，host 预开 CLOEXEC 的 gate 端；bootstrap 只读一个有界、固定文法的 reservation permit，匹配才 exec，EOF/不匹配直接退出；输出、stderr 与 gate 完全分离。完整 permit 长度固定为36字节 UUID加单个 LF；拒绝 NUL、额外字段或 Shell 拼接执行。创建命令对路径按参数/可靠引用传递，R 是关联键，不是认证 secret。不得把 permit 混入 native stdin、JSON-RPC 或原始终端输出。外层 shell 必须显式 exec 或使用 tmux 原生多参数启动，证明 pane 根 PID 就是受控 bootstrap，不能把父 shell 的 PID 当 native PID。

**此机制不是 FIFO 自动解决崩溃的保证。** host 在 reader open 之前崩溃可能留下等待 open 的 bootstrap；writer 消失后的 EOF、短写、gate 被替换/符号链接、未读 permit、构造超时都要有独立故障测试。单独取消 Go context 不会解除 tmux 中的阻塞进程。正常失败由精确归属清理；硬崩溃由持久预约恢复/隔离，不可遗忘后继续无限创建。

可用等价有界 IPC gate 替代 FIFO，但仍须证明所有以下 SPI 前后置条件；不能以暂停信号、固定延时、tmux 标题或命令“通常很快”替代 permit。启动总预算仍为原15s，相关命令受现有更短预算及剩余总预算约束，不能每阶段重新获得完整15s。

### 3.2 host-only SPI 规范

下列是**完整语义接口**，具体 Go 命名/类型可按已安装包风格落地；不强制改已冻结 Client 公共方法。host 回调必须注入 native 构造路径，生产组装缺回调即拒绝创建；只有显式无模型 fixture 可以实现独立测试 store。

| 调用 | 调用前置 | 必须完成后才可返回成功 | 失败结果 |
|---|---|---|---|
| `ReserveBeforeCreate(intent)` | operation/workspace 已授权；单实例 owner 有效；无同 operation 在途 reservation | host durable Reservation；共同 guard 已发布创建 fence；返回不可变 R/server generation | 不运行 CreateWindow；正常失败 |
| `PaneCreatedAndGated(R, identity)` | 唯一创建 ACK；native permit 尚未发送；精确 pane/server/PID/birth 已核对 | 写 pane binding；归属 registry 更新；host fsync 完整 BoundPane/parked lease；stderr drainer、raw/no-echo、共享输出 pipe 与持久 `tmux -C` 输入已准备并检查无既有用户 pipe 冲突 | 不释放 permit；只对可证明自有资源做清理 |
| `AuthorizeNativeStart(R, lease)` | 前一步成功；deadline/owner/server/binding/birth 仍匹配；相关资源存在 | host 同一事务记录 `ReleaseIntent` 与 `may_have_started` 并 fsync；返回单次授权；不是 Ready | 无成功授权不得发送 permit |
| `NativeStartObserved(R, lease)` | permit 只写一次且授权已提交；确证官方 native 启动/原生 ACP 握手证据 | 保存启动观察；后续 session/new/load 仍走已有绑定/IJ/NF 屏障 | `ReleaseIntent` 后无法证明结果为 unknown/RecoveryRequired，不伪称未执行 |
| `DisposeOrQuarantine(R, evidence)` | 异常/超时/取消/owner 退出 | 记录清理结果或持久隔离；registry fence 在 exact private 记录/隔离已接管前不能消失；检查资源确实退出再释放配额 | 任何不确定性保留预约，不杀猜测对象 |

回调错误必须一路返回；不能异步发出 fsync 后立即报告成功。等待 host 回调时不得持有回调自身需要的 host/store/guard 锁；reader/reverse RPC 不因此停转。`OnNativeBinding` 仍负责 ACP native session 绑定，不能被 pane binding 取代。原有 public Ready/Operation/next Prompt 的 IJ 前缀屏障继续适用。

## 4. 严格阶段跃迁与恢复

| 状态 | 事件/前置条件 | 事务与动作 | 后继/失败 |
|---|---|---|---|
| `Absent` | 已授权 create，owner/current server 有效 | durable Reserve，publish fence | `Reserved`；失败不创建 |
| `Reserved` | fence 确认；唯一 create 尝试 | 创建仅含 gate 的 pane；捕获精确 ACK；命令超时不等于未创建 | `Gated`；ACK不确定→`Quarantined` |
| `Gated` | exact pane 存在，native 未获 permit | binding、PID/birth、I/O全部校验并 durable bind | `BoundHeld`；失败精确清理或隔离 |
| `BoundHeld` | host 授权、剩余预算、原归属仍有效 | durable ReleaseIntent；此点后保守按可能已执行 | `ReleaseIntent`；失败保持未释放并清理 |
| `ReleaseIntent` | 同一 owner 单次许可，exact identity 不变 | 仅一次写 permit；不得因写 ACK丢失重写/重启 | `Starting`；不确定→`RecoveryRequired` |
| `Starting` | native ACP真实握手、session binding、投影前缀满足 | 保存启动/绑定，按现有协议公开结果 | `Active`；失败按未知原生效果处理 |
| `Active` | 显式停止且符合既定 idle/ownership 条件 | exact lease compare-and-stop；验证 pane/PID退出、关闭本绑定资源 | `Disposed`；不确定→`RecoveryRequired` |
| `Reserved/Gated/BoundHeld` | startup取消/失败，未提交 ReleaseIntent | 证明自有且未释放才能终止；同步记录清理证据 | `Disposed` 或 `Quarantined` |
| 任意非终态 | owner/server/binding/birth丢失或不匹配 | 停止本代输入和进一步创建，不认领同路径新 server | `Quarantined/RecoveryRequired`；不杀陌生进程 |

恢复规则：

1. 先恢复预约和 admission fence，再扫描**精确指定且验证代次的** socket。不得枚举默认用户 tmux 作为补救，不借 `list-sockets` 猜归属。
2. `Reserved` 而创建 ACK未知：reservation 相关窗口名/命令只能找候选，不能单凭标题认领或 kill。必须补齐 exact server、关联证据、pane/PID/birth与门控尚未释放的证明；不足则隔离该R、提示操作员，不自动重试 CreateWindow。
3. `BoundHeld` 且无 durable ReleaseIntent：旧 owner已失效、same birth/binding/server、门控未释放可证，允许精确清理后记 `native_not_executed`。**不自动补发 permit 或重启 native**。
4. `ReleaseIntent` 及以后：即使仍看到门控进程，也不能把“未看到输出”当未执行证据；请求/许可可能已进入内核或执行但尚未可见。按已有M4恢复规则保持 unknown/RecoveryRequired，不重放 prompt/审批，不自动 dup spawn。既有独立、持久的完成证据仍保持完成，不追溯降级。
5. socket被删重建、server PID复用、pane销毁后ID相似、binding被删/改、PID birth不符：本代租约失效，禁输入、禁恢复认领、禁 kill。恢复器只能对完整一致的自有对象动手。
6. 清理必须 phase-aware。现有构造失败 defer 的裸 `kill-pane` 不能直接搬入新路径；exact pane/binding/server/birth 的复核与执行须使用已有串行控制通道、tmux内条件比较或等价防 TOCTOU 措施。普通 `Close` 只释放I/O不等于 native已终止；不能先删除私有marker使仍存活的native被legacy接管。

## 5. 性能、资源与权限边界

- **每键零 tmux fork**：输入热路径只读内存中已验证 server/pane lease、generation/private guard，再交已有持久 `tmux -C` 队列。不得每次按键调用 `display-message`、`list-panes`、`ps`、`lsof`、stat socket或 fsync。
- 创建/恢复/首次冷ref绑定允许有限身份查询；优先共享控制通道，不能以其为名新增固定频率全量扫描。控制通道断开或进程/代次丢失立即使对应lease失效；不能沿旧路径继续写新server。
- 每主机最多8个并发未终结创建预约（含隔离）；同operation只允许1个。超限返回明确限流/恢复提示，不排无限队列；完成预约的审计记录使用现有有界轮转，未决记录不能被轮转删除。gate/private临时资源计入M4既有磁盘预算，不另开无限池。
- 正常取消/正常daemon退出须回收自有未释放gate与其FD/pipe/子进程；已接管的native按既定持久生命周期处理。SIGKILL不能承诺tmux进程瞬间全消失：未决对象由durable Reservation继续拥有并在恢复前隔离，不宣称“清理成功”。隔离/恢复失败有限时间可见，不偷偷无限重启。
- 授权write scope：`server/internal/cursorprovider/**` 的reserved-create seam；`server/internal/hostfacade/**` 预约store/registry；`server/internal/api/**` 全入口guard；`server/internal/bridge/**` 独立native创建/持久控制辅助；`server/cmd/agentmirrord/**` 组装。现有普通bridge API/legacy wire不可改变，Core/APK不在本裁定写范围。

## 6. Developer / Tester交接与验收门

开发只读本公开任务书与公共断言；测试在独立worktree、私有红测目录落盘，按既定盲测交接；不把红测实现复制给Developer。包内需同包测试时由测试席/leader最后合入，通过 `go test -count=1` 汇合。以下是**需运行的产品义务，不是架构探针已经通过**：

| ID | 确定性场景 | 必须断言 |
|---|---|---|
| PG-01 | Reserve持久化/guard发布失败 | CreateWindow调用次数为0、无pane/子进程 |
| PG-02 | create ACK前后latch，与冷ref全入口并发 | 新private pane不可见/不可读/不可写；既有普通pane可用 |
| PG-03 | 每个外部动作前后硬崩溃并重启 | durable阶段驱动恢复；不dup spawn、不认领陌生pane |
| PG-04 | I/O或binding持久化被阻塞 | 官方native从未启动，首字节不丢，不能先Ready |
| PG-05 | ReleaseIntent成功后permit短写/回包丢失 | 不重复permit/不自动重建，结果unknown/RecoveryRequired |
| PG-06 | 相同socket路径换server、PID复用、marker修改 | 租约失效；旧lease既不写也不kill新对象 |
| PG-07 | 构造失败/取消、启动超时、正常daemon退出 | 精确清理；遗留不可证对象可见隔离，私有marker不提前移除 |
| PG-08 | FIFO reader打开前host死亡、EOF/错误permit、pipe冲突 | 不执行native；对象有durable归属，重启后不穿透legacy |
| PG-09 | gate/parser/PTY输出中放看似permit的数据 | 非专用gate输入绝不启动；raw/noecho不泄漏门控/JSON |
| PG-10 | 创建同时连续用户输入/窗口切换 | 每键0 fork、无固定轮询、复用原control；同批性能门不回退 |
| PG-11 | 8个隔离预约后第9个创建 | 有界明确拒绝，不丢原预约，不占无限磁盘/等待队列 |
| PG-12 | ACP握手与session绑定失败，随后legacy冷ref | 无假Ready；未释放/可能执行准确区分；私有pane仍不可接管 |

性能须先过环境闸，同批A/B判据及真机金标准不变；本次合成gate探针不是性能/产品/生产放行。
