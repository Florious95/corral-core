# 二级菜单只在变化时推帧、否则推心跳 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 二级菜单是实时流（060/061 号裁定）：有订阅者才扫描，零订阅者零 tmux 调用；内容不变不重复推送，但每过心跳间隔推一条心跳，否则客户端分不清“没变化”和“连接已死”。
2. 每次订阅都换一个新纪元并清空上次快照：重复订阅同一工作区也是一次新的刷新意图，必然得到一帧；旧纪元的结果无论排队与否都不得写出，避免切换工作区时旧页面覆盖新页面。
3. 帧的输出规则（推帧、心跳、纪元、失败帧）由一处判定，被两条调度路径共用：没有工作区索引的旧路径由主机扫描顺带产出二级投影；生产默认路径由独立的工作区刷新调度（见同目录的工作区刷新契约）。

## 代码对照 / Contradictions

- 见证落在非生产调度路径上：server/internal/api/level2_test.go 的全部用例都注入不实现工作区发现接口的假发现器，因而走主机扫描顺带产出二级投影的路径（server/internal/api/scan_coordinator.go:136-153、:398-403）；生产默认装配的是工作区刷新调度（server/internal/api/server.go:276-278）。两条路径共用同一输出判定（server/internal/api/level2.go:106-127），但生产路径上“零订阅者零扫描”没有任何用例断言。线索：静态，影响中。
- 名称与断言不符：TestL2UnknownGlyphStaysUnknown（level2_test.go:122）与 TestL2StructuralFields 的失败消息 “want working (◐)”（:118）仍沿用已拔除的“标题符号判状态”说法；实际 status 来自 nodeprobe 观测（无探针时为 unknown），标题从不参与判定。线索：测试命名漂移，影响低。
- 重复：TestLevel2StopsWhenNoSubscriber（level2_test.go:384-385）直接调用 TestL2NoPollWithoutSubscriber，二者完全等价。
- 快照键不含 `conversation`：level2.go:60-61 的键覆盖 ref、name、window_name、window_index、cwd、title、provider、activity、session_name、health、status、rows、cols，但不含 `conversation`；而一级 diff 比较整个会话值（含 `conversation`）。推断：仅 `conversation` 变化时一级会下发 changed_sessions，二级不会推帧（直到其他字段变化或心跳）。线索：静态，影响低。
- frames.go 中 Level2Frame/Level2Heartbeat/Level2Subscribe 的契约注释（变化才推、心跳不含 sessions、零订阅者零 tmux 调用、Status 等于 Activity）：MET。

## 谱系 / Lineage

- 060（2026-08-15）把二级菜单改为实时流并拔除状态判定；061 增加状态与服务端推送；之后以 nodeprobe 四轴取代标题判定。账本 f41ed2682 中 level2_test 十个用例与 TestLevel2WorkspaceEpochRejectsOldCompletion 两次运行均为绿。
