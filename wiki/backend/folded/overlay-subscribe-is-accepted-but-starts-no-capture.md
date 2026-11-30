# 浮层订阅被接受但不启动任何抓屏 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 浮层抓屏（专用 scratch 会话里的 choose-tree 客户端）在 2026-08-19 按用户指令归档：「查看」改走二级菜单列表，浮层显示不完整的问题不再修。代码保留，不删除。
2. 归档后仍接受合法的 `overlay_subscribe`，不回错误：已发布的客户端还会发这个帧，回 `invalid_field` 或 `unsupported_type` 会在客户端显示成故障。接受之后什么也不做：不计订阅者、不建 tmux 客户端、不建 scratch 会话、不推 `overlay_frame`。
3. 空 socket 仍按字段非法拒绝，帧校验没有随归档放宽。

## 代码对照 / Contradictions

- 父级 L1 措辞：the-tmux-session-tree-can-be-viewed-while-in-a-session 写「客户端为当前所在会话订阅浮层，以渲染帧的形式收到 tmux 会话树，订阅期间持续刷新」。代码：server/internal/api/overlay.go:218-227@f41ed2682 只记一行日志就返回；server/internal/api/server.go:268-271 注明主流程不再构造抓屏器、不再启动浮层循环。客户端收不到任何浮层帧。
- 主张：server/internal/protocol/frametype.go:109-117 与 server/internal/protocol/frames.go:555-563 写「有订阅者时服务端为 scratch 挂专用客户端并推 overlay_frame，零订阅者时拆掉」。代码同上，订阅从不计数。分类：STALE-BEHAVIOR。
- 死代码：api/overlay.go 中的浮层循环（:15）、发布函数（:76、:98）与订阅计数加一（:54）在生产路径上没有调用者；取消订阅与连接关闭时的计数减一（overlay.go:232、server/internal/api/ws_conn.go:488）只有在连接的浮层状态被置为开启时才执行，而生产代码中没有任何地方把它置为开启。server/internal/overlay 包（server/internal/overlay/capturer.go:5-7 的归档说明）只被 api 包的测试构造。
- 名不副实：server/internal/api/overlay_test.go:107-110 的 TestOverlayLiveFirstFrameWithinProbeWindow，注释说它是「6 秒内收到第一帧浮层」的端到端门槛，实际断言的是不建 scratch 会话、不挂任何 tmux 客户端；:170 的 TestOverlayHonorsRequestedSocket 断言两个 socket 上都没有客户端；:213 的 TestOverlayExcludesScratchSession 断言 scratch 会话没有被创建。三个用例都是绿的，但名字描述的是归档前的行为。
- 死测试：server/internal/overlay/tmux_test.go 的 TestChooseTreeStartsWithoutPreview 与 TestTmuxScratchIsolated 测的是生产路径不可达的归档代码，处置为 DEAD，没有任何契约引用它们。

## 谱系 / Lineage

- 浮层来自 requirement 064/065，2026-08-19 归档（代码注释 072）。api/overlay_test.go 的五个用例、api/wire_roundtrip_test.go 的两个用例、protocol/wire_roundtrip_test.go 的 TestWireRoundTripOverlaySubscribeValidateNamesSocket 在两次账本运行中均为绿。
