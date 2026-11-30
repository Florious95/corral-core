# ACP 客户端按 id 关联调用且从不声称未见到的结果 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 取消分两种：请求还没开始写出时取消，原生一侧什么也没收到，只返回上下文错误；一旦开始写出，结果就是"未知"，返回上下文错误并附加结果未知标记。客户端从不重试，也不替调用方发送 `session/cancel`。
2. 反向请求不阻塞读循环：每个反向请求在独立的协程里处理，通知由单一协程按序回调；读循环可以在回调阻塞时继续读取响应。
3. 没有反向请求处理器时回复 -32601，而不是默认批准；处理器同时给出结果和错误时回复 -32603，不泄露处理器的错误信息。
4. 所有队列都有上限，超限时关闭整个客户端（回压错误），而不是只拒收新输入。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:405 "pending RPC≤64……超界拒绝新输入并可见 BACKPRESSURE" | 第 65 个并发调用让整个客户端以 `ErrBackpressure` 失败并关闭传输（server/internal/cursoracp/client.go:175-179@f41ed2682），适配器随后报告终止原因 `transport_lost`（server/internal/cursorprovider/adapter.go:429-435@f41ed2682） | STRICTER |
| 同一行 "权限/问卷≤16，超界拒绝新输入" | 16 个反向请求槽位统计所有反向请求，第 17 个让客户端失败关闭（client.go:89、391-397@f41ed2682）；交互层自己的 16 个上限（server/internal/cursorprovider/interactions.go:167-171@f41ed2682，取消并记录资源耗尽）在适配器路径上永远到不了：每个交互在整个等待期间占着一个槽位，第 17 个请求在进入交互层之前就让客户端关闭了 | STRICTER；交互层上限是死分支（静态，高置信度） |

## 谱系 / Lineage

- 00d8fb98d（2026-10-19）引入双工客户端；d44cf96d7（2026-10-19）加入通知前缀屏障。
