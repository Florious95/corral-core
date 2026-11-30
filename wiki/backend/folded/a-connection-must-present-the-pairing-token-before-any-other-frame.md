# 连接必须先出示配对令牌 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 认证门放在解码之后：服务端先把每条文本消息完整解码并校验，只有解码成功的帧才经过认证门。好处是认证帧本身也走同一套校验（空令牌直接得到 `invalid_field`），代价是未认证的连接也能从错误码里看出帧词汇表和字段规则。本契约照代码陈述这一顺序，没有把它写成「未认证一律 `unauthorized`」。
2. 拒绝后先排队 `auth_ack` 再排队关闭帧，写协程用独立的写上下文冲刷队列，所以被拒的客户端总能先读到 `auth_ack{ok:false}` 再读到关闭帧（状态码 1008），不会只看到连接断开。
3. 令牌只做一次比对，不回显也不写日志；拒绝原因是固定字符串，不携带令牌或比对细节。没有任何测试检查日志内容，这一条只靠阅读代码确认。

## 代码对照 / Contradictions

- 主张：协议文档 docs/protocol.md:112 与 :379 写「未认证操作回 error: unauthorized」。代码：server/internal/api/ws_conn.go:692-695@f41ed2682 先调用解码，解码失败直接按编解码错误回复，认证门在 ws_conn.go:704。在固定提交的副本上运行探针：未认证连接发送残缺 JSON 得到 `bad_frame`，发送未知类型得到 `unsupported_type`，发送 `list` 缺 `req_id` 得到 `invalid_field`，发送 `v:2` 得到 `unsupported_version` 并被关闭；只有解码成功的非认证帧得到 `unauthorized`。分类：ORDER。
- 疑似缺陷（运行时确认）：同一连接上第二次用正确令牌认证时，server/internal/api/ws_handler.go:84-88@f41ed2682 不检查该连接是否已认证，再次调用计数加一；连接关闭时 ws_conn.go:480 只减一次。探针结果：同一连接认证两次后计数为 2，关闭后仍为 1。计数大于零时列表扫描循环不会停下，这条泄漏会让没有任何客户端的守护进程继续周期扫描 tmux（空闲门失效）。探针：在固定提交的副本上新建一个只存在于副本中的测试，对同一连接认证两次后关闭，再读取已认证连接数。置信度：计数泄漏高；对 CPU 的实际影响中等（取决于客户端是否会在同一连接上重复认证，本次无法确认）。
- 主张：server/internal/api/token.go:29-30 写常数时间比较「avoids a timing side channel on token length or content」。代码：token.go:36 使用标准库的常数时间比较，该函数在两个输入长度不同时立即返回，所以令牌长度仍可能通过时间泄露，只有内容比较是常数时间。分类：WEAKER。这是阅读得出的线索，没有做计时测量。
- 第二次认证不会撤销第一次协商出的能力：能力标志只会被置位，从不清除（ws_handler.go:109-116）。

## 谱系 / Lineage

- 认证握手与令牌校验在 9b80d4f0f（2026-09-28，单仓导入提交）之前就已存在；能力协商（notifications_v1）随 2c37d7ae9（2026-09-30）加入，conversation_v1 随 f828236f2（2026-10-04）加入。
- 见证：TestUnauthorizedBeforeAuth、TestAuthGoodToken、TestAuthBadToken、TestAuthAckKeepsAgentLaunchersWithNotificationsCapability 与 TestAuthCapabilitiesIntersectionShape 在两次账本运行中均为绿。
