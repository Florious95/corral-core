# 发送队列健康与重排决策按连接记日志 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 本连接计数（`conn.*`）与进程累计（`total.*`）分开报，字段前缀一眼可辨：此前进程累计被打在每条连接的行上，误导了多轮排查。
2. 健康行只在连接结束时打一行，空闲时零开销；只含计数，绝不含令牌或屏幕内容。
3. 每次重排交接只记一行元数据决策（截图次数、是否看到完成帧、软换行拒绝次数、是否到硬上限），以便区分「没看到完成帧」与「完成帧因软换行被拒」这两种慢的原因。

## 代码对照 / Contradictions

- server/internal/api/sendq_metrics.go:21 声称 `DeltasDropped` 是「因队列满被丢弃的 delta 帧数（sendMirror default 分支命中次数）」。代码：只在以原因「mirror_loss: ws_send_queue_overflow」中止连接时加一（server/internal/api/ws_conn.go:1174–1177@f41ed2682），而首帧快照槽已满时也以同一原因中止（server/internal/api/ws_handler.go:232–234@f41ed2682）——这时并没有增量被丢。该计数实际上数的是「因队列溢出而中止的连接」。分类：STALE-BEHAVIOR。
- server/internal/api/sendq_metrics.go:36 声称 `FramesSent` 是「发出的总帧数」。代码：只在镜像增量入队时加一（server/internal/api/ws_conn.go:588–589、:639–640@f41ed2682），控制帧、快照不计，也不是「已写出」。分类：WEAKER。
- 黑盒探针 e2e/harness/c1_sendq_probe_test.go:62 用正则匹配健康行里的 `conn.deltas_buffered`；守护进程写的是 `conn.deltas_dropped`（server/internal/api/ws_conn.go:455@f41ed2682），没有 `conn.deltas_buffered` 字段。即使该模块能编译，探针也永远等不到匹配行（RENAMED，探针腐化）。
- 健康行的出现条件与字段名（server/internal/api/ws_conn.go:451–476@f41ed2682）没有直接用例；TestConnMetricsIsolation 只断言计数器本身。条件里含「进程连接总数大于 0」，而每条经正常接入的连接在建立时都已把该总数加一（server/internal/api/ws_conn.go:196@f41ed2682），所以生产中每次连接结束都会打这一行；注释（:446）所说的「空闲零开销」指的是空闲期间不打，而不是有条件地打。

## 谱系 / Lineage

- P0 修复（per-connection 与 process-level 分开）由 TestConnMetricsIsolation 守护；重排决策行由 TestReflowDecisionLogDistinguishesFallbackCauses 守护；两者两次账本运行均为绿。
