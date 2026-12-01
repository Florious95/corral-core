# 手机上写好的消息整条送达、每帧一个回执、不用复制模式 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由本笔记的 `sources` 字段列出。

（来源：leader 转述）

取舍：
1. 整条消息：本轮裁定确认 003 第 1 条。输入框在手机本地，回车只换行；只有按下发送，整条消息才一次送入并回车。这同时推翻了 059「直通输入」。059 是用户 2026-08-15 的原话：每个按键直达 CLI 输入框，以保留原生删除、斜杠命令与 Tab 补全。代价是书写时不再能用 CLI 自己的斜杠命令与 Tab 补全。本轮按 leader 转述的裁决执行；leader 的 Step 3 收口指令要求按此升级状态，用户是否另行复核这一代价，没有记录。
2. 换行不提前提交：多行消息必须作为一个整体进入 agent 的输入。桥接层的整条消息原语正是这种形状：含换行的消息用一次括号粘贴送入，再按一次回车。路由层原先没有用它（漂移，不是缺少能力），Step 3 改为用它。
3. 复制模式：本轮裁定确认 006 是绝对的。历史在手机本地滚动，服务端不让面板进入复制模式，也不经由复制模式滚动。对追踪鼠标的程序，滚轮以鼠标事件送达，不涉及复制模式，予以保留。
4. 以下两点裁定没有覆盖。Step 3 的后端席位按下列方式实现，用户没有单独裁定，仍列为待确认：
   - 对不追踪鼠标的面板，滚轮帧被忽略且不回复（而不是回 `error` 拒收）；没有用例钉住这一回应；
   - 面板在桌面端被人手动置于复制模式时，手机输入仍先退出该模式。只退出、不进入，与禁令相容。
5. 状态：裁定时降为 tentative，因为两条裁定行为在 f41ed2682 的实时路由里不成立。两者在集成树 48e1c16fd 落地并由绿色用例见证后，恢复为 requirement。

## 代码对照 / Contradictions

- 已关闭（缺陷 D51，裁定「整条消息一次送入并回车」）：f41ed2682 的 server/internal/api/ws_handler.go:429-430 把非空文本交给逐字键入原语、不带回车，只有空帧才发回车（:431-432）。集成树 48e1c16fd 上，只带文本的帧交给整条消息原语（server/internal/api/ws_handler.go:389-390，server/internal/bridge/bridge.go:192-209），逐字键入原语删除，:415 与 server/internal/protocol/frames.go:242-250 的过时注释改写。
- 已关闭（缺陷 D52，裁定「不使用复制模式」）：f41ed2682 的 server/internal/bridge/bridge.go:566-587 在面板不追踪鼠标时进入复制模式并滚动，server/internal/api/ws_handler.go:503-506 推送 `pane_mode_changed` 与复制模式快照。集成树上普通面板的滚轮不触达 tmux（server/internal/bridge/bridge.go:494-511@48e1c16fd），鼠标跟踪分支在 tmux 内以 `if-shell -F '#{?pane_in_mode,0,#{mouse_any_flag}}'` 守卫派发（:539-540），复制模式快照方法删除。
- 被本轮裁定推翻的 059：requirement-base/entries/059-直通输入显式取代一次性注入.md:4，以及其所据的用户原话 docs/rulings/20260815-用户裁定原文-直通输入与刷新模型.md:8-25。两份文件未改动。
- 文档漂移（缺陷 D56，文档改动须经用户授权）：
  - docs/protocol.md:121「整条文本/命名键注入」现在与代码一致。
  - docs/protocol.md:186-189 的直通描述，以及 docs/remote-scroll-forward-design.md:5、:15 的复制模式设计，仍描述被推翻的模型。分类：STALE-BEHAVIOR。
- 钉住被禁行为的用例已在 Step 3 改写或退役，集成树上不再存在（退役映射见两份 L2 折叠笔记的谱系）：
  - server/internal/api/api_tmux_test.go：TestPassthroughNoEnter → server/internal/api/whole_message_input_test.go。
  - server/internal/bridge/scroll_test.go：TestInjectScrollEntersCopyModeForBareShell、TestInjectScrollDoesNotEnterCopyModeWhenAlreadyInIt、TestInjectScrollArgvExactShapeBareShell → 同文件中不进复制模式、不改变模式的用例。
  - server/internal/api/scroll_api_test.go：TestScrollWheelEntersCopyModeAndInputExitsIt → 同文件的普通面板与桌面复制模式用例及 server/internal/api/scroll_from_phone_journey_test.go 的旅程。
  - server/internal/api/scroll_visible_window_red_test.go：TestScrollWheelPushesExactCopyModeWindow、TestScrollWheelDownRestoresNormalScreen 退役；该文件改名为 input_leaves_desk_copy_mode_test.go。
  - server/internal/bridge/bridge_test.go：TestTypeKeysArgvExactShape、TestTypeKeysAcceptedOnLivePane、TestTypeKeysDeadPaneFails 随逐字键入原语退役。
## 谱系 / Lineage

- 2026-11-30 存量重建：「消息一次性整条注入并回执」这一说法与代码不符，按代码改写为「文本不带回车键入，空帧即回车」，并把 003、006 两处冲突交维护者裁定。
- 2026-11-30 用户裁定（leader 转述）：两处冲突分别按 003、006 裁定。本 L1 改写为裁定行为，并降为 tentative。
- 2026-11-30 集成收口（Step 3）：后端与单测两条分支合入 feat/server-ruling-int（48e1c16fd），全量 go test 17 个含测试的包全部通过；本 L1 恢复为 requirement，D51、D52 关闭。
