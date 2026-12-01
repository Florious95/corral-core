# 被拒的帧只用闭集中的一个错误码答复 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. `invalid_field` 与 `bad_frame` 分开：真正无法解析的 JSON 回 `bad_frame`，能解析但字段缺失或越界的回 `invalid_field`，并且 reason 保留校验信息中的字段名。客户端据此区分「我发了坏字节」和「我漏了某个字段」。代价是旧文档里「互斥违规回 bad_frame」的说法已经过时。
2. 只有版本不符会断开连接，其余错误都让连接继续，因为后续帧仍可能合法；版本不符时后续每一帧都会被拒，断开是唯一收敛点。
3. 客户端发来二进制消息时只回 `bad_frame`，不断开连接：二进制通道只从服务端流向客户端。

## 代码对照 / Contradictions

- 主张：docs/protocol.md:336-344 的错误码表列出 6 个码。代码：server/internal/protocol/errors.go:57-71@f41ed2682 是 7 个，多了 `invalid_field`；ErrorFrame 的校验只接受这 7 个（server/internal/protocol/validate.go:408-416）。分类：NUMBER。
- 主张：docs/protocol.md:196 写 input 三组互斥违规「回 error: bad_frame」。代码：Input 校验返回字段非法错误，server/internal/api/ws_conn.go:801-802@f41ed2682 把它映射成 `invalid_field`，reason 为「input carries more than one of text/attachment_path, keys, bytes; at most one is allowed」。分类：STALE-BEHAVIOR。
- 主张：docs/protocol.md:42 写版本不符时发 `unsupported_version` 后关闭。代码：ws_conn.go:798-800 发送错误帧后排队关闭帧，状态码 1002（协议错误）。在固定提交的副本上运行探针确认关闭状态为 1002、reason「unsupported version」。MET，但仓库内没有任何测试覆盖这一分支。
- 缺失 `v` 字段（或 `v:0`）不算版本不符：解码返回缺版本错误，ws_conn.go:803-808 把它映射为 `bad_frame` 且不断开。文档没有说明这种情况。
- 死分支：ws_conn.go:805-807 匹配会话引用非法、几何非法、行数非法三种错误，但这里只接收控制帧解码的错误，控制帧解码从不产生这三种错误（server/internal/protocol/errors.go:37-47 注释也承认后两者从不构造）。这些分支无法到达，即使到达，结果也与默认分支相同（`bad_frame`），所以不影响行为。

## 谱系 / Lineage

- `invalid_field` 码与「reason 必须写出字段名」来自需求 070（代码注释 ws_conn.go:815 引用 070）；见证 TestWireRoundTripInvalidFieldDistinctFromBadFrame 与 TestWireRoundTripErrorCodeInvalidFieldAccepted 在两次账本运行中均为绿。
- 没有被测试覆盖的分支：`unsupported_version` 的关闭、客户端二进制消息、客户端发来服务端专用帧、未协商能力时发 `notifications_sync`。上述分支只在副本中运行了探针，结果与本契约一致；它们不是见证。
