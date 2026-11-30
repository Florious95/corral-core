# 发送队列满或管道输出丢失时结束连接而不是留下缺口 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 原始 ANSI 字节丢一段就无法由之后的增量补回。代码因此不丢增量：订阅中继在队列满时等待写端（背压不是丢失），只有真正的丢失（管道扇出的订阅者积压溢出，或不等待的镜像发送撞上满队列）才触发断连。
2. 断连而不是「丢积压后补一帧快照」：断连丢弃整个连接的队列（所有会话），由客户端重连、重新订阅取得新快照。这把恢复逻辑收敛到唯一一条已被验证的路径（重订阅即重放），代价是同一连接上没有出问题的其他会话也一起断开。
3. 中止只发生一次，并且先取消、停写端、丢弃队列、不做关闭握手直接关套接字：任何已经出队但尚未写出的旧帧都不会越过丢失边界。

## 代码对照 / Contradictions

- 父 L1（wiki/backend/l1/terminal/a-slow-link-never-corrupts-the-mirror.ts:12）写「守护进程丢弃该会话的积压，并用一份新快照恢复」。代码：丢失时中止整条连接、丢弃全部排队帧（server/internal/api/ws_conn.go:1170–1185@f41ed2682），守护进程自己不发恢复快照；恢复靠客户端重连后的 subscribe（server/internal/api/ws_handler.go:152–264@f41ed2682）。分类：STALE-BEHAVIOR（L1 措辞，已上报集成者）。
- server/internal/api/sendq_metrics.go:5–6 声称「sendMirror 非阻塞发 sendCh，队列满时丢弃 delta（004 契约：丢数据靠下个快照对账）」。代码：满队列中止连接（server/internal/api/ws_conn.go:580–595@f41ed2682），订阅中继走带背压的等待路径（server/internal/api/ws_conn.go:612–661@f41ed2682）。分类：STALE-BEHAVIOR。
- 队列容量：server/internal/api/delta_merge_scenario_test.go:7 与 e2e/harness/c1_sendq_probe_test.go:6 都写 sendCh「cap 256」；代码为 512（server/internal/api/ws_conn.go:36@f41ed2682）。分类：NUMBER。
- 构建标签 `c1_backpressure_merge` 下的 delta_merge_scenario_test.go 是一个从未实现的「满队列合并」特性的验收红测（文件头 :4–24 自述 C1 已在关卡 1 停止）。门控运行中三个用例失败（ROTTEN-WHEN-ENABLED：TestDeltaMergeClientBytesEquivalent、TestDeltaMergeWireCap1MiB、TestDeltaMergeRefIsolationOnWire），一个通过（TestDeltaMergeIdlePathUnchanged）。按代码阅读（未单独复现），它们填满队列后调用的不等待发送会中止连接，所以失败的原因很可能已不是文件头写的「满队列丢帧」。它们见证的是不存在的设计，不作为本契约的见证。
- 写超时 30 秒（server/internal/api/ws_conn.go:252@f41ed2682）关闭连接，这一分支没有用例。

## 谱系 / Lineage

- 有界队列的三个回归文件（overflow_recovery_test、overflow_recovery_concurrency_test、overflow_recovery_initial_test）的十二个用例在两次账本运行中均为绿；其中真实桥接、真实 tmux 的 TestReadyRelayOverflowWhileControlSendBlocked 证明 512 块订阅者积压溢出会以桥接原因中止连接。
