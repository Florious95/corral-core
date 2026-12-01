# 订阅干净结束、同一连接重新订阅即重放屏幕 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 主动退订与连接关闭保持静默（不回帧），而管道意外结束要发一个错误帧：前者是客户端自己的决定，后者若静默，手机会停在最后一帧且误以为会话还活着。代码在管道结束时先发错误帧，再把订阅从表中移除，让之后的输入得到 not_subscribed 而不是石沉大海。
2. 重新订阅的流代次必须高于该 ref 已记录的过期门槛：写端可能还持有旧订阅的增量；进程级单调分配器保证新代次的增量不会被当作过期丢弃（事故 13839 的修复）。
3. 所有退出路线（退订、连接关闭、服务端关闭、管道结束、首帧失败）共用一条拆除路径，保证面板尺寸释放至多一次。

## 代码对照 / Contradictions

- 管道意外结束发 `session_not_found`「mirror closed: pipe displaced or pane gone」：server/internal/api/ws_conn.go:1035@f41ed2682。账本中没有任何用例触达这一分支（api 包测试里检索不到该原因串），属于无见证分支。
- 文档声称「重复 subscribe 同一 ref 幂等：重放 snapshot + 重流」（docs/protocol.md:182）；代码在解析 ref 后先拆除旧订阅（server/internal/api/ws_handler.go:164@f41ed2682），与声称一致（MET）。但现有见证都先发 unsubscribe 再 subscribe（TestIncident13839ResubscribeMustDeliverNewPTYOutput），不先退订直接重复订阅的路径没有见证。
- 黑盒老化驱动 e2e/harness/layer3_test.go:132 与 :199 用 `echo <marker>` 文本、不带回车验证输入往返；在当前直通输入语义下这只会把命令打成草稿（server/internal/api/ws_handler.go:430@f41ed2682），驱动等到的是草稿回显而非命令输出。按 2026-11-30 用户裁定（整条消息送入并回车），驱动的意图是对的；它在 f41ed2682 上能空过，是因为路由层当时走直通（缺陷 D51，已在集成树 48e1c16fd 关闭，文本帧现在整条送入并回车）。该驱动整模块在 f41ed2682 编译失败（账本 RED），集成树上仍未修复（D1–D5）。

## 谱系 / Lineage

- 事故 13839 的两个诊断用例（同连接重订阅后必须收到新的 PTY 输出；新闸门代次必须越过旧的过期门槛）在两次账本运行中均为绿。
- 服务端优雅关闭排空订阅的用例 TestCloseDrainsSubscriptions 为绿（pane_pipe 归 0）。
