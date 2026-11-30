# 历史回复携带实际区间与准确的行 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 只去掉 capture-pane 在区间末尾追加的那一个分隔换行；其余结尾空行是真实的空白行，属于页内容与锚点的一部分，保留。
2. 空历史时不截取可见屏幕（否则会把当前屏的内容冒充历史），而是回一个空行占位：`from_line` 0、`line_count` 1、正文 `\n`，保持编码器要求的行数不小于 1。
3. 行数按正文实际的换行数加一计算，而不是按收敛区间的长度：面板在两次 tmux 调用之间变化时，头部描述的仍是正文里真实存在的行。

## 代码对照 / Contradictions

- 不稳定用例：TestScrollbackConvergedRange（server/internal/api/api_tmux_test.go:275，辅助函数 server/internal/api/scrollback_strong_oracle_test.go:113）在账本 A 次运行中失败，原因是夹具 3 秒内没等到 `history_size` 达到 51（实测元数据 "0 10"），B 次运行通过，单独 `-count=10` 在 f41ed2682 与 HEAD 上均 10/10 通过。失败点在夹具就绪等待，不在被测代码；同一夹具的 TestScrollbackExactHeaderBytes 两次均绿。分类：FLAKY（夹具时序），已作为缺陷行上报。
- 缺陷线索（静态，中等可信度）：服务端不限制单页大小。`count` 很大且历史足够多时，整页可能超过单帧 1 MiB 上限（server/internal/protocol/binary.go:41 与 :217），编码失败后回 `internal`「cannot encode scrollback」（server/internal/api/ws_handler.go:594–597@f41ed2682），而不是截断或拆页；tmux 截取的成本也随 `count` 无上限增长。没有用例覆盖超过 1 MiB 的页；PERF14 夹具自带 100001 行的安全上限。
- 文档 §6.3（docs/protocol.md:307–319）的头部布局与代码一致（MET）：`req_id` 4 字节大端无符号、`from_line` 4 字节大端有符号、`line_count` 4 字节大端无符号。

## 谱系 / Lineage

- Issue #14 的页内容预言机由 leader 明确给出三条规则：只去一个分隔换行、保留真实空行、未终止的单个非空行计为 1 行；七个子用例两次账本运行均为绿。
