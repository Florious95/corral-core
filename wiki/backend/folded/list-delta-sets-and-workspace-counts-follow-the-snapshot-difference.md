# 增量四组与工作区计数取自快照差异 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 一级菜单的徽标只保留两个计数：会话数与工作中会话数。2026-08-15 的 060 号裁定把整条“从标题符号判定状态”的管线连根拔掉之后，工作区聚合状态（blocked > done > working > idle）随之消失；f41ed2682 上取代它的是一个只数 `activity == "working"` 的计数，来源是经过校验的 nodeprobe 观测，而不是标题。
2. 工作区计数按每个当前或先前出现过的 cwd 直接比较，而不是只看被增删改的会话：一个面板只改变 activity 时 ref、cwd、尺寸都不变，但徽标必须更新；工作区消失时显式下发一条归零记录，客户端不会留着过期的绿色计数。
3. 尺寸、名称等只影响会话本身的变化不下发工作区记录，避免终端缩放时一级标题抖动。

## 代码对照 / Contradictions

- 需求 012 声称工作区聚合状态由服务端权威计算（blocked > done > working > idle，unknown 不计入，全 unknown 才聚合 unknown）：requirement-base/entries/012-工作区聚合状态规则.md:8、:12-16。代码：工作区只有 `cwd`、`session_count`、`working_count`、`sessions`，server/internal/protocol/frames.go:123-128；计数只数 working，server/internal/api/listing.go:87-89、:99 @f41ed2682；会话活动只有 working/idle/unknown 三值，frames.go:177-179。分类：ABSENT（聚合状态字段与 blocked/done 状态都不存在；最接近的替代物是计数而不是状态）。这一漂移也是 e2e/harness 不能编译的原因：e2e/harness/layer1_test.go:471-496 仍读取 `protocol.StateBlocked`、`Session.State` 与 `Workspace.AggregateState`。
- docs/protocol.md:225 列表示例含 `aggregate_state`：ABSENT（同上）。
- docs/protocol.md:227 会话字段 `state`：RENAMED（代码为 `activity` 与其遗留别名 `status`，frames.go:160、:166）。
- docs/protocol.md:244-256 §5.2 聚合规则：ABSENT（同需求 012）。
- docs/protocol.md:270、:276-277 `changed_workspaces` 携带 cwd/count/aggregate_state 语义：STALE-BEHAVIOR（代码携带 `session_count` 与 `working_count`，listing.go:155-173）。
- docs/protocol.md:326-328 状态为五值闭集 working/idle/blocked/done/unknown：NUMBER（代码三值，frames.go:177-179；nodeprobe 校验同为三值，server/internal/nodeprobe/nodeprobe.go:326）。
- 需求 008 声称状态解析 working/idle/blocked/done 是必做项（requirement-base/entries/008-生产级定位与开源许可.md:12）：blocked/done 在 f41ed2682 上 ABSENT。
- 缺陷线索（副本运行确认 diff 行为）：会话是否“变化”用整个会话值比较，server/internal/api/listing.go:140；其中 `session_name` 是指针字段（frames.go:164），观测里的指针直接来自每次 nodeprobe 解码（server/internal/nodeprobe/nodeprobe.go:283-285、:373）。同一文本经两个不同指针传入时，diff 得到 `changed_sessions=1`；同一指针与两次空值的对照均为 0（探针在 /tmp 的代码副本中运行）。生产路径上库存采样器在签名不变时复用旧观测（server/internal/api/inventory_sampler.go:92-94），但后台刷新会以新解码的观测替换（:57、:138），因此推断：凡 `session_name` 非空的面板（Pi），每次刷新落地后都会产生一条无实际变化的 `changed_sessions`，并推高 seq、推送 list_delta。diff 行为：副本运行，置信度高；生产频率：静态推断，置信度中。二级菜单的快照键按文本比较 `session_name`（server/internal/api/level2.go:56-61），不受影响。

## 谱系 / Lineage

- 2026-08-15 060 号裁定移除状态管线；之后以 working_count 恢复一级“工作中”徽标（protocol 与 api 两个 workspace_working_count_red_test 当时先红后绿）。账本 f41ed2682 中本契约引用的用例两次运行均为绿。
