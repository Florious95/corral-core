# IJ-01 · M4有界Ingress Journal与投影前缀屏障裁定

> **Sol规范签署，版本1.0.0。批准“有界持久交割 + 唯一顺序projector + 对外前缀屏障”的方向；不批准只把EventSink改成异步就宣称修复。** 本轮采用下述durable-on-return模式，保留Client队列和NF-01的3s预算。未通过原红测、故障恢复与对外完整性验收前，不声明产品已修。
>
> 代码审查锚点：M4开发树`16429fca6e1391ec676c20f8bbd06e9cc351b976`及其当前公开施工源；当前主树`132036b032bd4e38873ded985a2295c2abd6f6d2`。[M4正本](../blueprints/CURSOR-GUI-M4-WIRING-SPEC.md)、[NF-01](CURSOR-ACP-GO-API-v1.md)、[CTR-03](CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04](CTR-04-WINDOWED-PAGING-PROTOCOL.md)仍生效，不改v1/1.1 wire。

## 1. 已成立的失败与根因边界

Developer收据`.team/nodes/cursor-gui-m4-dev/evidence/go-legal-native-burst-direct-red-v2.txt`记录：`TestLegalFiftyNotificationBurstCompletesWithoutAnyViewer`在合法50×1KiB native通知场景失败，`outcome=unknown adapter_cause=context deadline exceeded`。这是明确的红测，不能通过增deadline、放大Client队列或修改断言消掉。

审查到的实际同步链：`Adapter.emit`持emitMu调用EventSink → `Host.consumeEvent` → 文本/Blob/配额/Archive/metadata操作。`appendTextLocked`有文本Sync，`registerPrefix/reserveLocked`落状态，`Archive.Put`分别Sync data/nodes/roots，且均在通知callback同步路径上。NF-01必须等这些callback返回；把同一碎片做多次宿主索引/资源化提交确会占用barrier时间。

**不能过度归因：** adapter在进入EventSink**之前**的`Store.archive`、卡片/interaction记录和其他原生投影也存在I/O；Ingress并不会自动消除这些成本。收到的红测日志证明deadline结果，不单独给出每层耗时或fsync占比。必须记录callback入/出、sink admission/durable、projector与native store成本，才能证明瓶颈确已移除。O(1)只能指固定数量元数据工作/顺序append；拷贝/校验成本为O(record bytes)，真实fsync延迟不是常数时间保证。

另一个必须同步修正的公开出口：当前Host.Operation会在宿主Operation仍pending时查询adapter.Operation并直接套用native terminal结果。异步化后该路径可能先报applied、历史尚未投影；不得保留此绕过前缀屏障的“快捷查询”。

## 2. 本次批准的最小模式与三水位

每条journal由一个可信producer generation拥有，按host/session/native-instance归属隔离；实例未绑定的startup阶段必须用明确startup generation记录，绑定完成后验证关联，不在消费时借“当前实例”猜归属。每条记录有单调不回绕的内部ingress sequence，**不是**wire seq/locator/revision。

| 水位 | 精确定义 |
|---|---|
| A（appended） | 已完整写入journal文件的最高连续record sequence；尚未Sync可暂大于D |
| D（durable） | 按本工程既定durability原语确认可恢复的最高连续journal prefix；完整记录及所需资源引用已具备持久性 |
| P（projected） | 该prefix全部语义投影、wire/internal坐标映射、资源引用、operation/session状态及投影checkpoint已持久且可恢复；不是“projector已读到” |
| F（fence target） | 某次startup/turn/操作对外确认或新prompt admission所需的**一次性固定**prefix边界 |

始终`P≤D≤A`。**本轮EventSink成功返回前该记录必须已到D。** 使用预先打开的私有顺序日志，将事件完整深拷贝/编码并append，执行一次必要的durability提交；不能只File.Write到page cache就把成功叫“持久移交”。新建segment的目录持久性也须成立；无需为每条事件rename文件、重写全catalog或扫描所有配额目录。

因此Client.FlushNotifications仍等待真实callback处理完成：callback已做原native验证/映射，并将宿主交割记录变为可恢复；不是提前返回一个未落盘的goroutine任务。Host最终投影另由projector完成，只有达到P才可对外确认。Client公共API不变，也不把FlushNotifications重新命名为完整宿主投影屏障。

**本次不授权buffered-success/group-commit变体。** 串行callback若逐条等待durability，不能声称同一producer天然形成多条batch。如果以后确有数据证明单次Sync仍是瓶颈，需要另签“callback admission与D分离、显式durable fence且复用同一NF-01 deadline”的增量；不能把该变体偷偷塞进当前func(Event)error成功语义。优先先用此最小模式复跑原红测，并检查剩余native-store I/O，禁止凭架构图宣布3s已满足。

## 3. Journal记录、资源与有界性

### 3.1 记录必须完整、不可变、可验证

内部格式由实现固定版本并记录在收据，不是新增公网Schema。每个frame必须有magic/version、producer generation、连续sequence、明确长度及覆盖sequence/length/payload的校验值；未知版本/非法长度拒绝。使用标准库编码与checksum，不引入新日志依赖。CRC仅检测损坏，不被当成授权或密码学防篡改证明。

payload保存已验证且允许披露的完整内部Event快照，以及当时已证实的session/instance/turn/operation/replay关联。不能持有可变Card/Body/State指针待稍后序列化；不能在projector里读session.activeOperation给旧片段重新贴下一轮标签。journal只存允许披露的事件，不能绕过Disclosure归档秘密、原生stderr或认证材料。

Event引用native Blob时，可存immutable hash/size/MIME及受限store身份，不必再复制64MiB正文；但D成立前，该Blob必须真的可恢复且受pin保护。pin直到相关投影/资源引用和checkpoint全部持久后才可释放；不能按文件名猜路径、信任模型URL，或在projector完成前退休native Store数据。

### 3.2 本次固定预算（独立于Client队列）

- 每producer journal最多64MiB未回收数据、65536条未退休记录；单frame上限2MiB（容纳既有≤1MiB内部Card及私有封装），单segment≤8MiB，段轮换不拆record。
- 所有journal合计≤256MiB，**同时计入现有host总磁盘/配额预算**；不能以新目录为由提高宿主硬上限。若剩余旧预算更小，以更严格者为准。旧已退休段、保留的恢复文件也计数，不能用重命名避账。
- admission使用已知journal计数/受限段预留，不每fragment扫描所有archive/blob/state目录或同步重写全host配额快照。恢复计数只扫描这些有界在途日志，不扫用户全部历史。预留/回收可按段提交，不能透支仍未释放的资源。
- 满额、短写、Sync失败、资源无法pin或校验失败即有限失败；不删除未投影数据、不改大Client队列、不将合法片段静默丢掉。错误/unknown与RecoveryRequired可见；磁盘满到错误状态自身无法持久时，也不得声称“unknown已可靠落盘”，保留旧未决意图与journal供重启保守恢复。
- EventSink只持journal自身短锁，不获取projector持有的host/projectMu等待重型工作，不等viewer、HTTP或UI。projector也不能持append锁做Blob/Archive I/O；否则只是把旧阻塞换了名字。

这些是宿主内部容量，不改变native Client已有frame/queue限制。50×1KiB远小于预算，不能靠容量拒绝规避该红测。

## 4. 唯一顺序projector与checkpoint

每journal仅有一个有序投影所有者；实现可为一个host projector调度多个journal，但不能为每个viewer起消费者、并行乱投同一prefix。跨session调度有界且不饿死，某session故障不授权跳过其坏记录后继续假装连续。空闲阻塞等待通知，无固定频率轮询/fork。

投影顺序固定：验证已durable record/关联 → 读取被pin资源 → 构造规范投影/坐标映射 → 持久Archive/Blob引用/Session与Operation变化 → 持久checkpoint → 推进P及对外可见high-watermark/唤醒等待者。读取到record或写了内存对象都不能推进P。

### 4.1 重放必须幂等，不承诺外部exactly-once

投影身份为`(journal_generation, ingress_seq)`；record内容/资源摘要相同才可重放同一身份。crash发生在Archive.Put已成功、P checkpoint尚未提交时，不能重放出第二条消息/新locator/revision或再次扣quota。必须有持久source→wire映射/幂等投影标记，或等价、可独立证明的恢复事务/阶段记录；涉及archive与metadata两个文件域时不能把“各自Sync了”冒充原子跨库事务。

恢复按持久阶段确认已做部分，补齐同一投影，保留相同wire identity；不确定/内容不一致则RecoveryRequired，不猜“应该没写过”。所有步骤的资源预留/引用同样幂等。**只重放数据投影，绝不重发native prompt、审批、问卷答案或cancel。** 原生动作仍由既有操作账本/CAS控制，不能从日志事件推导一次新的native写。

### 4.2 不能偷跑公开Archive.Head

Archive内部已落盘但尚未完成整个P checkpoint的root，不等于可对外发布的root。HTTP window/item、snapshot token的H、WS window_event/event_ref、ack所依据的连续seq都必须受已发布high-watermark约束。每个P提交需能恢复对应wire archive root/seq；不能直接取正在投影中的最大Archive.Head让客户端先看到半事务。

允许流式地发布**已完成的连续P**，不必等整个turn结束才画内容。但终态/Ready另按§5屏障。checkpoint与公开cursor须保持同一持久事实，重启不能出现“客户端ack到的seq内容还没提交”。

可将当前可得的连续、同session/instance/turn/role/文本段做有界microbatch来减少projector I/O，但必须保留journal原始字节与来源区间、串接全文而非preview；不得跨Tool/Thinking/审批/问卷/错误/turn/instance边界，不丢CAS或终态。不是为了通过测试把50片变成49片，原完整性/顺序断言仍原样成立；无数据时立即处理/休眠，不用sleep攒批。

## 5. 对外屏障：四个入口都要关住

NF-01仍使用原3s finishCtx；不能放大、重新起一个3s串联重试或把deadline错误抹掉。startup仍在原host-owned≤15s预算内，HTTP仍≤3s给确定结果或可查询pending；投影滞后不代表可以先报成功。宿主projector等待只可使用已存在的有限操作预算；原红测/性能量具的起止点不变，不把等待移出计时区来造绿。

| 入口 | 固定F与必须成立的事实 | 未成立时 |
|---|---|---|
| startup/create/resume Ready | 绑定已持久；startup/replay结束与Ready边界之前的记录已交割，F一次冻结；D、P均≥F，投影无错误，实例仍同一代 | HTTP pending；预算到/错误为unknown/RecoveryRequired，不发布Ready/applied |
| turn终态/公开Operation | NF-01成功，最终Thinking/文本/交互/operation/state边界已按序交割；F覆盖该轮所有先行内容及明确终态seal；D、P≥F且无相关失败 | 公共Operation继续pending/有限unknown，不能只查adapter.Operation直出applied |
| 下个Prompt实际native写 | 先前turn公开终态已证明、当前授权/instance/epoch有效；在串行admission处冻结本次所需F并wait其P；完成后再次核守卫，再准native BeginPrompt | 不调用native；释放projector所需锁等待，超时给可见未入场/unknown事实，不复用旧turn |
| 决策HTTP200、Manifest/WS/Card等终态出口 | 对应语义前缀与wire/internal CAS映射已投影/持久；客户端看到的是同一版本事实 | 必要时202/旧已证快照+滞后说明；不返回未投影的native Card或伪终态 |

**F是固定prefix，不是“等到永远追上当前tail”。** 新到且不属于该确认范围的记录不能不断抬高F。startup/终态seal要显式关联session/instance/turn/operation；不能只看到一个无active_turn的State就推断旧卡已归档完。内部Adapter已Ready不等于public Ready；所有host入口（HTTP/WS/重连/操作查询）共用同一gate，不能从旁路再调用BeginPrompt。

当前Host.Operation的native terminal快捷返回必须移除或受相同F/D/P证明约束；Host.startSession在Adapter.Start返回后不能立刻写create applied，也须过startup P fence。新prompt不能在持commandMu/projectMu或h.mu且projector需要这些锁时wait；native callback/EventSink中严禁调用等待P、Adapter.Done/Close join形成重入循环。等待用condition/channel/context的进度通知，不轮询或time.Sleep。

## 6. 故障、恢复、退租与资源寿命

| 状态/事件 | 必须动作 | 禁止 |
|---|---|---|
| append/Sync失败或队列/磁盘预算满 | 停该generation新admission，保留已知prefix与未决意图；先记录原始原因再安全断开；未证终态保持unknown/RecoveryRequired | 继续ack成功、覆盖原因为单纯ErrClosed、删除未投影段 |
| projector失败/校验错/资源丢失 | P停在最后真实提交prefix；唤醒所有waiters为错误；fence该实例新prompt/决策；保存可恢复数据与pin | 跳坏record、P直接跳D、仅打印错误继续报Ready |
| crash后重开 | 恢复已验证journal前缀与checkpoint，幂等补投影；原生未决效果按旧账本unknown；无native自动重放 | 把读取到的最后seq当P，或由terminal record重发native动作 |
| 撕裂的未确认尾部 | 只在能证明未发布/未交割的suffix边界安全截断；完整/已确认prefix校验错为损坏 | CRC错就把可能已经发布的记录静默删掉 |
| 一轮已经完整证明并对外终结，后来另一record失败 | 该旧终态保持单调；当前实例可RecoveryRequired，未证的新操作unknown | 为统一显示把已证明applied历史改回unknown |
| viewer离线/切tab | 仅detach其读取；journal/projector继续 | 暂停host消费、关闭native或清pin |
| host关闭/计划退租 | 分开“停止新admission”与“丢弃projector”；有限flush/drain/checkpoint、唤醒waiter，projector释放后才关其native Store/Blob资源；原生空闲与P fence都证明后才StopOwnedNative | 先关Store导致合法journal失去Blob；仅看adapter.Ready就停止未投影实例；无限join |

日志/checkpoint退休仅在P与source→wire映射可恢复、相关资源引用已转为正式archive引用后进行；段删除/目录Sync、quota回收具有清楚顺序。错误退出保留必要段与pin，计入预算，不制造无人管理的无界日志。close时无孤儿、残端口或固定后台轮询，沿M4既有卫生判据。

## 7. 判据操作数与独立验收

诊断只记脱敏标识、producer generation、record字节数、A/D/P/F两边、水位差、NF时长、sink encode/write/Sync时长、projector等待/投影/checkpoint时长、fsync次数、旧/新公共状态及失败源。不能只记“barrier失败”；也不能把fragment正文、答案、Bearer或raw JSON日志化。计数有界，关闭调试时不产生逐token重日志。

Developer先复用原合法50×1KiB、net.Pipe、无viewer红测修复，**原断言与deadline不改**。Tester沿M4私有suite扩充以下义务（这些不是其私有实现）：

| ID | 义务 |
|---|---|
| IJ-T01 | 原50×1KiB burst不再因NF-01 3s超时unknown；验证原始全文长度/字节/顺序与实际可读窗口、真实公共Operation，不只看internal native phase |
| IJ-T02 | 控制projector停在P<F；NF已完成/D≥F也不得公开Ready/applied或执行下个prompt；释放后进度真实提交再放行 |
| IJ-T03 | 固定F后继续到新record，不无限追tail；旧record的instance/turn/operation不被projector借当前状态改写 |
| IJ-T04 | 短写/Sync错/配额满/CRC错/缺Blob，必须有限失败unknown/RecoveryRequired；不得静默丢片、放宽Client限制或加timeout |
| IJ-T05 | 在append前后、Sync前后、Archive成功而P未提交、metadata成功而P未提交、checkpoint/段退休各点crash；重放不重复消息、locator/revision、quota/资源引用，不重发native动作 |
| IJ-T06 | startup >64 replay与新建/恢复、最终Thinking/card/Operation/State交错；Ready/create applied须等真实P，旧nativeID/CL-01/NF-01仍成立 |
| IJ-T07 | Host.Operation polling、HTTP决策、WS广播、Manifest、重连与新Prompt同时竞争；所有出口无旁路，锁/等待无死锁，无callback等projector循环 |
| IJ-T08 | viewer零/慢/断线、host关闭/StopOwnedNative、native Store退休；数据与资源寿命正确，空闲CPU近零、磁盘/内存有界、无残留 |
| IJ-T09 | 多session下一个journal高压/故障，其他合法session有进度；同journal严格顺序且只有一个projector所有者 |
| IJ-T10 | 同批性能/原SLO复测，完整报告native-store与host两段I/O；异步化不被当作吞吐、首帧或卡片延迟自动优化证明 |

测试使用channel/condition/可控故障点建立因果，不sleep伪同步。若同步durable append后NF仍超3s，说明还有真实成本，继续定位最小根因；本签署不授权延deadline、移除durability或换更大的队列。若需要buffered admission/group commit，必须先给出新durable-fence同预算证明再签增量。

**验收结论边界：** 本文是方案签署与强制不变量，不是Journal实现已绿。真正放行需要原红转绿、IJ-T01～10及原M4/性能/资源门的收据；无模型net.Pipe通过仍不冒充生产/真机最终可用。
