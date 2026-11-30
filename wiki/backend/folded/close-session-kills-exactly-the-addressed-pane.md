# 关闭会话只结束被指定的那个面板 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 只按面板标识执行 tmux 的 kill-pane，从不扩大到窗口或会话：同一窗口里的兄弟面板必须存活。引用格式不合法时直接回 `session_not_found`，不调用 tmux，避免 tmux 把不完整的目标解析成更大的范围。
2. 成功后立即唤醒扫描，让列表增量尽快反映面板已消失；列表发布仍由扫描协调器统一负责，关闭请求不另开一条发布路径。
3. 服务端不先查目录：只要引用能解析成「绝对 socket 路径 + `%` 加数字」，就直接对该 socket 执行关闭。已认证的客户端被视为可信，这一步省掉了一次目录查找，代价是关闭请求不受「必须是列表里出现过的面板」约束。

## 代码对照 / Contradictions

- 主张：server/internal/protocol/frametype.go:25 写「closes exactly one discovered pane」；server/internal/protocol/frames.go:96-98 写 Ref 是「emitted in Session listings」的身份。代码：server/internal/api/close_session.go:18-23@f41ed2682 只做格式解析（server/internal/api/session.go:36-45），然后直接对解析出的 socket 与面板执行关闭，不检查该引用是否出现在当前目录中。因此已认证客户端可以关闭任意可解析 socket 上的任意面板，包括被代理过滤掉、从未出现在列表里的面板。「恰好一个面板」成立（MET），「已发现的面板」不成立。分类：UNENFORCED。这是阅读得出的线索，不是运行时裁决。

## 谱系 / Lineage

- 关闭会话随 5530953e3（2026-10-01）加入；TestCloseSessionKillsOnlyTargetPane、TestCloseSessionRejectsMalformedRefWithoutTmuxTargetWidening、TestCloseSessionFramesRoundTrip 与 TestCloseSessionValidation 在两次账本运行中均为绿。
