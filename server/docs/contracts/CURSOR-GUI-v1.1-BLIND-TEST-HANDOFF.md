# Cursor GUI 1.1 · 开发/测试双轨交接正本

> Sol正式裁定。共同输入：[1.1契约](CTR-1.1-CURSOR-INTERACTIONS.md)、[版本Schema](../schemas/1.1/)、[Go基础API](CURSOR-ACP-GO-API-v1.md)、[Cursor蓝图](../blueprints/CURSOR-GUI-ADAPTATION-SPEC.md)。本文件固定路径、接口、交接与证据；不代替Leader统一派单，不创建/管理其它席位。

## H11-01 · 包与目录裁定

**批准Developer已经选定的`server/internal/cursoracp`，不要求改成provider/cursor。** 当前离线阶段只实现native NDJSON/JSON-RPC codec/client/transport，不依赖Pi/WS/模型；目录差异不得继续阻塞这层施工。高层Cursor Adapter后续可依赖它，不把卡片/HTTP塞进codec包。

| 角色/产物 | 固定路径（仓库相对） | 可见边界 |
|---|---|---|
| Developer产品基础包 | `server/internal/cursoracp/`，package cursoracp | 开发与评审可读，Tester通过公开导出API测试 |
| Developer自己的单测 | `server/internal/cursoracp/*_test.go` | 可读可改；不能假称独立Tester盲测 |
| Tester独立套件 | `server/acceptance/cursor_gui/`，package cursor_gui_test | 实现阶段只在Tester私有worktree存在，不放Developer工作树 |
| Codec红测文件 | `server/acceptance/cursor_gui/cursoracp_codec_test.go` | 外部包导入`github.com/agentmirror/agentmirror/internal/cursoracp`，只用冻结导出API |
| Client红测文件 | `server/acceptance/cursor_gui/cursoracp_client_test.go` | net.Pipe/io.Pipe/受控transport，无模型 |
| 1.1协议/降级红测 | `server/acceptance/cursor_gui/cursor_v11_contract_test.go` | 对profile/公共HTTP/WS/投影的黑盒验收，不依赖内部未冻结函数名 |
| 生命周期红测 | `server/acceptance/cursor_gui/cursor_interaction_test.go` | 问卷/Thinking/配置/多端场景 |
| Tester私有fixture/生成器 | `server/acceptance/cursor_gui/testdata/`、该套件内部helper | 不向Developer开放；禁止从源码/seed/快照反推实现 |
| 无模型native Agent替身 | `server/acceptance/cursor_gui/testdata/native/` | 只是私有测试替身，不以包装器进入产品；测试时注入隔离子进程/transport |
| 测试原始收据 | `.team/nodes/cursor-gui-tester/tmp/receipts/` | Leader/审查/Tester可读；Developer只收经批准摘要 |
| 公共交接事实 | `.team/nodes/cursor-gui-handoff/` | 候选SHA、API版本、测试命令、exit状态、失败场景ID；不含私有测试实现 |

Tester私有worktree固定放在项目内`.team/nodes/cursor-gui-tester/worktree/`。如果当前团队已有经Leader确认的测试worktree，可保持原路径，但必须在公共交接事实中写出唯一精确路径；不得让Developer自行猜另一目录或替Tester建测试。

这里“私有”是工作流/纪律隔离，不谎称同一OS账户的文件权限能防住bypass席位。Developer明确禁止读取、grep、git show、diff、复制、打开该worktree中的测试source/fixture/seed，也不从完整测试输出推测私有数据；Leader不把它们转发给开发。

## H11-02 · 双方冻结的公共接口

原生Go层精确以CURSOR-ACP-GO-API-v1为准，包括Message/RPCError、Decode/Encode、NewCodec及Read/Write、NewClient及Call/Notify/Close/Done/Err、六个errors.Is sentinel。Tester不得依赖内部函数、字段、goroutine数量或某种非公开实现结构；Developer不能为了私有红测临时提供测试专用后门。

协议层精确以schemas/1.1的$id和本次v1冻结manifest为准。公开Schema/公开conformance例是**双方本来就该读的任务书**，不属于盲测泄露。Tester必须另写独立属性/场景测试，不能简单复述Sol公开fixtures后称独立验收。

接口歧义：两席先报公开ID/字段/行为冲突给Leader，Leader交Sol裁定并发布公开勘误；相关**冲突部分**暂停，其余离线工作继续。禁止私聊交换红测实现后“对齐口径”。

## H11-03 · 两轨并行推进与红测有效性

1. Leader将相同正本版本/文件hash交给两席。Developer只读公共正本和自己的代码；Tester只根据公共行为写独立测试，保留私有种子/期望。
2. Developer可先提交可编译的API骨架供Tester pin版本；这不是功能通过，也不允许看私有测试。低层codec不必等待1.1端UI或真实Cursor账号。
3. Tester记录基线候选的**实际行为红测**：失败必须命中明确契约断言，并可重复。编译失败、包不存在、缺工具、旧Go版本、基础设施超时是NOT_RUNNABLE/INCONCLUSIVE，不得伪装“功能已红”。
4. 原base没有该Go包时，低层私有suite可以先写好，等待可编译骨架汇合；同时可做旧profile实际不支持1.1的黑盒基线。不能把Schema拒绝或缺符号本身当整个产品红转绿证明。
5. Developer自测后向Leader交精确candidate SHA、构建与API版本；Tester在自己的worktree检出该SHA，再叠加**自己的**私有suite运行，不能让Developer代抄测试进产品树。
6. 汇合只通过下面的`go test`命令和机器收据。开发只收到测试名/公共场景ID/违反的契约字段、退出码及脱敏短摘要，不收源文件片段、私有输入集合、完整期望快照或随机种子。
7. 失败时开发按公开契约修实现，Tester复验同测试身份与同候选谱系；不得改测试去迎合错误实现。若测试自身错，Tester先提交独立勘误证据，经Sol/Leader裁定；开发仍不看私有实现。
8. 绿后由独立审查核验。实现封口后，Leader才决定将独立suite并入交付PR/CI；不是开发自行打开红测看一眼的许可。测试只在私有worktree落盘却不report_result，不算交棒。

## H11-04 · 唯一go test汇合入口

执行位置为**Tester私有worktree的server目录**。在该目录内，统一命令：

```bash
go test -count=1 -json ./acceptance/cursor_gui
```

逐层定位可在同一suite内用公开测试名选择，不改包路径：

```bash
go test -count=1 -json ./acceptance/cursor_gui -run 'Test(Codec|DuplexClient)'
go test -count=1 -json ./acceptance/cursor_gui -run 'Test(CursorProfileCompatibility|QuestionnaireLifecycle|ThinkingLifecycle|ProviderControls)'
```

名称前缀供独立Tester遵循，具体私有case/表驱动行/种子不公开。所有用例必须实际执行；SKIP、有包但无测试、全部被-run过滤掉、(cached)或构建失败均不算通过。runtime/端侧实现尚未完成的阶段可以只交明确的基础层结果，但不得把其余门标绿。

Go版本须满足当前`server/go.mod`（已读为go1.26.5），记录实际`go version`；GOCACHE/GOTMPDIR及fixture临时目录放项目内测试scratch。标准库net.Pipe/io.Pipe覆盖基础层，HTTP/WS使用已有`github.com/coder/websocket`等当前依赖，不为测试另加RPC框架。不要在Mac跑Cargo，也不需启动模拟器去测纯codec。

命令必须保留真实exit code：禁止无pipefail的`go test | tee`把tee成功当绿；stdout保存go test -json、stderr独立保存、收尾明确写rc，不能只保留最后一行PASS。执行者是Tester/授权runner；Developer若获准触发，同样仅运行已发布入口，不读工作树文件或修改suite。

### 收据最低字段

- candidate SHA、基线SHA、仓库/工作树身份、是否dirty（产品与私有suite分别标）；所有结果绑定精确候选，不能拿另一worktree的绿。
- Go/toolchain身份、suite/fixture清单SHA-256、私有seed的hash、完整命令、开始/结束、exit code、实际run/pass/fail/skip数量。
- 每个失败关联C11条款、下表T11-ID和蓝图CUR-ID；只给开发公开可披露信息。
- fake Agent身份/参数、runtime stderr与收尾证据，无凭据；tmux/端口必须自建且先自检，停掉listener后还清理自己创建的死socket inode。
- Reporter标准report_result一次；产物路径写清。active case结果留waiter消费，不手工collect抢结果。

## H11-05 · 强制覆盖矩阵

| 测试ID | 独立测试必须覆盖的可观察性质 | 对应条款/蓝图 |
|---|---|---|
| T11-01 | v1十Schema+八契约原字节SHA不变；原例仍可用 | C11-01 |
| T11-02 | NDJSON任意分片、CRLF、UTF-8跨片、>4KiB；空行/半行/超限/重复键/尾随对象失败 | Go API§3；CUR-21/23 |
| T11-03 | id=0、string id、result=null、原生RPCError、request/response/notification分类与原id回复 | Go API§3/4；CUR-21 |
| T11-04 | Call等响应时反向request/notification仍处理；不死锁、不默认approve、队列/字节有界 | Go API§4；CUR-11/15 |
| T11-05 | cancellation before/after写入区别，late response不串call；Close中断阻塞I/O，pending有限时结束 | Go API§4；CUR-20/21 |
| T11-06 | profile首包路由，1.1能力依赖/交集，HTTP profile+epoch绑定，未知版本不假ready | C11-02 |
| T11-07 | cursor枚举只在已协商1.1；旧端unknown/只读投影，无整列表解码失败 | C11-03/08 |
| T11-08 | 问题/选项唯一、required/单多选/未知选项/重复答案；skip/cancel不能带答案 | C11-04；CUR-13 |
| T11-09 | 双端答案CAS、过期、实例/revision错误、幂等摘要冲突、答案native_delivery unknown不假成功 | C11-05；CUR-12/13 |
| T11-10 | **旧端旁观不取消1.1端问卷**；只有无合格回应端才按规则cancel；序列化不能产生业务副作用 | C11-05；CUR-13 |
| T11-11 | Thinking只能源自公开事件；无事件不造卡，所有终态/边界合法，EOF=interrupted | C11-06；CUR-04/20 |
| T11-12 | 已终结思考段不复活；新段新身份；Reading更新不跳底；v1合法Fallback保真 | C11-06/08；CUR-04/24 |
| T11-13 | 模式/配置只接当前广告ID/值，类型/revision/instance/CAS/模型授权正确；不冒用tui/rpc动作 | C11-07；CUR-18 |
| T11-14 | 未协商新能力不发新卡/动作/错误码；原五卡与Pi/Grok/Codex/Claude路径不回退 | C11-08；REQ-04 |
| T11-15 | native计划拒绝用有效rejected/cancelled，不用-32601触发fallback；带id扩展必结束 | Cursor蓝图§5/6；CUR-14/15 |
| T11-16 | 高流量/缺口/原生stdout与stderr分离/手机断连，进程和socket卫生、无固定fork轮询 | Cursor蓝图§2/11；CUR-23/24 |
| T11-17 | 门控旧notification回调，再发Prompt response：Call仍可返回；Flush必须包含已在运行的回调，成功后才能封闭Turn | Go API§5/NF-01 |
| T11-18 | Flush捕获后到的新notification不延长旧target；不同Flush各有前缀；零队列/已完成前缀立即可成功 | Go API§5.2 |
| T11-19 | Flush等待时reader与反向RPC继续；ctx取消不关Client；Close/gap未完成前缀不能伪nil；无waiter/goroutine残留 | Go API§5.2 |
| T11-20 | Adapter不跨Flush持有回调所需锁，不提前开放下一轮；回调同步落账/错误检查；Call超时不冒充原生终态 | Go API§5.3/5.4 |
| T11-21 | load成功result={}或仅配置时沿已授权请求ID绑定；显式同ID接受、异ID/null/空/错类型拒绝；new仍必须返回ID，非对象load结果/RPC失败不能Ready | 蓝图CL-01 |
| T11-22 | load回放先于response时有界暂存并按目标SID归属；已绑定其它session背景消息不混入；Flush后再Ready；空历史不强求update，失败不自动create | 蓝图CL-01/NF-01 |

### NF-01无sleep的确定性交接

Sol已用实际Client源码快照和channel门控复现Call先返回、旧回调未完成，公开收据在 [notification-fence-repro.json](../blueprints/evidence/cursor/notification-fence-repro.json)。它是公开根因证据，不是Tester私有红测，也不证明新Flush方法已实现。

Tester可使用Go标准库`testing/synctest`（当前go.mod要求的工具链已覆盖其稳定版本）加net.Pipe/channel实现确定性调度。`synctest.Wait()`只在bubble中由单一测试控制goroutine调用，用于等其它goroutine进入durably blocked状态；不能用time.Sleep、固定轮询或“启动了goroutine”推断Flush已经捕获水位。

推荐受控历史：先让第一回调阻塞、发response并确认Call可返回；启动Flush并等bubble静止，断言它尚未成功。再入队第二条、保持第二回调的独立门；释放第一条后，旧Flush应完成而后启动的Flush仍等第二条。等待期间发反向request确认reader仍服务。另用手动context取消/Client.Close结束相应waiter，再释放所有测试门收尾。方法是验证合法线性化区间，不是窥探实现私有counter/锁；若采用其它调度器也须提供等价事件证据。

在bubble里优先用WithCancel与显式门控，测试总超时只作挂死看门狗。OnNotification/OnRequest内调用Flush是禁止的调用方重入，测试不得要求库用goroutine ID魔法自动识别或给它某个约定外error。不得为过测将Call改成隐式等待回调，那会使上述原有异步性质红测失败。

公开例不能覆盖所有排列；Tester应使用变异/属性方法验证非法边界与任意分片，并自己保留复现seed。不能让开发知道隐藏seed后“硬编码过测”。

## H11-06 · 后续真实验收与完成边界

基础Go suite绿只是M1基础门；仍须真实固定版本Cursor的认证后prompt/工具/审批/计划/问卷/公开Thinking/取消/恢复，以及Android+Desktop同场景，iOS同Schema与后续实机验收。无模型fake只证明adapter逻辑，不证明厂商实际行为。

原生模型调用需明确授权账号/模型、隔离工作区，不读任何凭据原文，不自动开启Opus/未经允许的高级模型。性能先环境闸，再冻结三夹具四段同批A/B/A/B，缺事件/夹具/身份则不可判；文档schema的绿不替代用户真机秒开无空白。

本轮交接的完成标准：Leader能将同一公开正本交给两席，Developer不用猜包/API即可施工，Tester能在独立目录写真实红测并通过唯一go test入口汇合。Sol本次不写Tester私有suite，不宣称尚未执行的Go/runtime/UI验收已通过。
