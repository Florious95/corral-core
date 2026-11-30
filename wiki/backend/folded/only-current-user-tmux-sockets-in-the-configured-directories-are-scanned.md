# 只扫描配置目录中当前用户的 tmux socket · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 先按目录名、再按 socket 名做本地分类，分类不通过的候选连 tmux 子进程都不会产生：防止守护进程去碰别的用户或测试夹具的 tmux 服务器。代价是：用户自己用 `test-` 或 `e2e-` 开头命名的 socket 永远不会被发现；这是代码的明确边界，不是遗漏。
2. 显式目录范围（选项或 e2e 环境变量）一旦给出就绝不扩大，空列表即一个都不扫：隔离的守护进程或测试不能因为默认目录而扫到主机真实舰队。代价是：生产行为与隔离行为走的是同一个选项，空列表与未设置必须严格区分。
3. 生产默认路径与大多数单元见证不是同一个扫描入口：单元见证驱动逐目录顺序扫描的入口，生产默认装配的是四个并发工作者、按 socket 增量发布路由的索引式扫描。两者共用同一套分类与探活规则，但索引式扫描只有一个单 socket 的真实 tmux 用例与一个空范围用例覆盖。

## 代码对照 / Contradictions

- 选项文档称未设置时“保留生产 discovery.Discover 行为”：server/internal/api/options.go:101-102；discoverer.go:3-5 与 :19-20 同样称默认路径是 discovery.Discover。代码：未注入发现器时装配索引式发现器，server/internal/api/server.go:233-237，其扫描入口是 server/internal/discovery/indexed.go:14（DiscoverIndexed）@f41ed2682。分类：STALE-BEHAVIOR（目录集合相同，扫描入口已换）。
- 包文档 server/internal/discovery/doc.go:7-13 的分类规则（当前 uid 的 default、用户命名 socket、TMUX 首个 socket；其他 uid、测试/e2e 树、仓库内节点 tmp 树跳过并记录 path/classification/action）：与 server/internal/discovery/scan.go:45-98、:100-107 一致，MET。
- 测试写入仓库树：server/internal/discovery/scan_filter_test.go:25 在未设置 SCAN_FILTER_FIXTURE_ROOT 时在仓库根下的 `.team/nodes/scan-filter-impl/tmp` 建夹具目录（清理只删本次 run 目录）。线索，非产品缺陷。

## 谱系 / Lineage

- 见证账本 f41ed2682：本契约引用的 scan_filter_test、socket_inventory_regression_test、model_test、connected_idle_economy_test、workspace_refresh_test 中被点名的用例在两次默认运行中均为绿。
