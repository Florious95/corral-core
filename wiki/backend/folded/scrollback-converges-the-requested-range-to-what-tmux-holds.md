# 历史请求收敛到 tmux 实际持有的范围 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 收敛用 tmux 当下的元数据（一次查询同时取 `history_size` 与 `pane_height`），不用目录里记录的面板高度：目录高度可能已过时（手机改过尺寸），按它算会把每页错位。
2. 整页落在历史之上或屏幕之下时，不返回一条退化的空行，而是把整页平移到最近的可用边缘，让客户端拿到一页有用的内容。
3. 元数据与截取之间面板若变化，不重试：只做一次元数据查询与一次截取，页内容以截取结果为准，行数按实际返回的行计算。这样请求的成本有界，代价是这种竞争下返回的行数可能少于收敛区间。
4. 用 64 位中间值计算，`from_line` 与 `count` 取 int32/uint32 极值也不会回绕。

## 代码对照 / Contradictions

- 文档示例「请求 `from_line=-300, count=100` 而 tmux 仅有 50 行历史，回复为 `from_line=-100, line_count=50`」（docs/protocol.md:321–322）。按代码（server/internal/api/ws_handler.go:816–856@f41ed2682），整页在历史之上时起点平移到最旧一行：回复应为 `from_line=-50, line_count=50`；TestScrollbackConvergedRange 对 51 行历史请求 (-500, 100) 断言的正是 -51/51。分类：NUMBER。
- 元数据失败的四种情形（面板不存在、输出不可解析、历史为负、高度为 0）一律回 `session_not_found`「pane unavailable」（server/internal/api/ws_handler.go:546–549@f41ed2682）。其中「输出不可解析」「历史为负」「高度为 0」并不意味着会话不存在，错误码的语义偏宽；TestPerf14MetadataFailureDoesNotCapture 只对 pane_missing 断言错误码，其余三种只断言「有错误码」。记为观察，不判缺陷。
- `count` 为 0 由协议校验拒绝，错误码是 `invalid_field`（server/internal/protocol/validate.go:388–390），文档 §7.2 的错误码表（docs/protocol.md:334–343）没有列出 `invalid_field`。分类：ABSENT（文档缺失）。
- 历史滚动不要求订阅：处理器只按目录解析 ref，不检查本连接是否订阅（server/internal/api/ws_handler.go:540–544@f41ed2682）；目录外的直接 ref 在这里回 `session_not_found`。文档未说明这一点。

## 谱系 / Lineage

- Issue #14（PERF14）：独立的请求级预言机用一个记录参数与字节数的 tmux 替身驱动真实处理器，证明每次请求恰好一次元数据查询与一次有界截取；真实 tmux 的附加预言机需设置 `PERF14_REAL_ROOT` 才运行，账本中的门控运行为绿。
