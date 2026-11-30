# 接入探针时 provider 未知的面板不列出 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 068 号需求要求一级和二级菜单只列出白名单中的 agent，并且两级必须走同一个识别函数，否则会出现“一级有、点进去二级空”的矛盾世界。代码把身份判定交给探针的 provider 轴：provider 为 unknown 的面板（普通 shell）在主机扫描与工作区刷新中都被同一过滤移除。
2. 身份只看 provider 轴；activity 与 health 是独立轴，任一为 unknown 都不影响一个已识别 agent 留在列表中。
3. 过滤只在接入探针时生效：未接入探针（测试或库用法）时所有面板都以 unknown 观测保留，便于不依赖主机二进制的测试。

## 代码对照 / Contradictions

- L1 声称“探针无法判定的面板保持未知状态”：wiki/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe.ts:14。代码：接入探针时（生产启动必然接入，server/cmd/agentmirrord/main.go:198；server/internal/api/server.go:184）provider 为 unknown 或空的面板从列表与二级菜单中移除，server/internal/api/session.go:51-70，调用点 server/internal/api/scan_coordinator.go:303-305、server/internal/api/workspace_coordinator.go:352-354 @f41ed2682。只有 provider 已识别而 activity/health 未知的面板才“保持未知状态”。分类：STALE-BEHAVIOR（措辞对应 068 号身份过滤之前的行为）。
- 需求 068 §7 “一级菜单只列含至少一个白名单节点的 socket/工作区”（requirement-base/entries/068-节点白名单按进程comm过滤.md:71-78）：工作区在过滤后若无面板即消失，MET。
- 对黄金场景的影响（线索）：e2e/harness/layer1_test.go:66、:69 的夹具面板运行 `bash -i`，生产守护进程会把它们过滤掉；且夹具启动守护进程时只设置 TMUX_TMPDIR、未设置 AGENTMIRROR_E2E_DISCOVERY_SOCKET_DIRS（e2e/harness/env.go:144-152），默认目录还会加入主机的 /tmp/tmux-<uid>。即使该模块恢复编译，list_two_level 也会看不到自己的工作区并扫到主机真实舰队。静态，置信度中高。

## 谱系 / Lineage

- 068（2026-08-19）引入白名单过滤并要求一级同样过滤；之后改为以 nodeprobe provider 轴作为唯一身份判定。账本 f41ed2682 中 TestListingAndLevel2ExcludeOrdinaryShell 与 TestL2UnknownProviderIsRetainedWithoutTitleInference 两次运行均为绿。
