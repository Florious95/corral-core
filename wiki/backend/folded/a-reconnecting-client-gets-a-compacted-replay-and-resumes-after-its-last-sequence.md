# 重连客户端获得压缩重放并从最后序号续接 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 历史只保留"重放后仍有意义"的记录：助手消息结束后丢弃被它取代的增量，只留各块的开始记录（体积小且带计时）；工具结束后丢弃它的中间快照。这样长对话也能放进 8 MiB / 4000 条的上限，溢出时通过 ready 的 `truncated` 明说，而不是静默截断。
2. 续接按"流标识 + 序号"判定：流标识每个工作进程随机生成，进程换了就必须整体重建；序号落在已丢弃区间之前或超过当前头部，同样整体重建。宁可多重放，也不让客户端拼出缺口。
3. 慢客户端不排无限队列：每个客户端 256 条，跟不上就断开，由客户端带 `after_seq` 续接。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/internal/guirpc/worker_test.go:600-602 注释"Both must reduce to the same transcript: compaction may drop only superseded records" | 同文件 :603-628 只把实时流与重放写成两个金样文件，没有任何断言比较两者归约后的对话；该用例默认跳过（需 `GUIRPC_WRITE_GOLDENS`），账本中无门控运行记录 | UNENFORCED |
| server/internal/guirpc/worker_test.go:137 `if !strings.Contains(stdin.String(), "")` | 对空串的包含判断恒为真，这条断言永不失败 | 测试中的无效断言 |
| server/internal/guirpc/worker_test.go:240 工具快照流接受 `a,abc,abcd,tool_execution_end` 或 `a,abc,tool_execution_end` 两种结果 | 两种结果都要求窗口末尾发出 `abc`；差别只在停顿是否超过一个窗口（按 server/internal/guirpc/worker.go:668-694@f41ed2682，准时触发时 `abcd` 落在新窗口内并被结束记录丢弃）。这是对时序的宽容，不是缺陷，但用例无法区分两条路径 | 对时序宽容（记录在案） |

## 谱系 / Lineage

- f828236f2（2026-10-04）引入序号、重放与压缩。
- 809cb9d7d（2026-10-22）"project confirmed native new-session outcomes atomically" 让历史重置额外清空工具限流状态，并只在原生证明新会话未被取消时才重置（见新会话契约）。
