# 手机上写好的消息整条送达、每帧一个回执、不用复制模式 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由本笔记的 `sources` 字段列出。

（来源：leader 转述）

取舍：
1. 整条消息：本轮裁定确认 003 第 1 条。输入框在手机本地，回车只换行；只有按下发送，整条消息才一次送入并回车。这同时推翻了 059「直通输入」。059 是用户 2026-08-15 的原话：每个按键直达 CLI 输入框，以保留原生删除、斜杠命令与 Tab 补全。代价是书写时不再能用 CLI 自己的斜杠命令与 Tab 补全。本轮按 leader 转述的裁决执行，并在报告中提请 leader 向用户复核这一代价。
2. 换行不提前提交：多行消息必须作为一个整体进入 agent 的输入。代码里已有的整条消息原语正是这种形状：含换行的消息用一次括号粘贴送入，再按一次回车。路由层没有用它，属于漂移，不是缺少能力。
3. 复制模式：本轮裁定确认 006 是绝对的。历史在手机本地滚动，服务端不让面板进入复制模式，也不经由复制模式滚动。对追踪鼠标的程序，滚轮以鼠标事件送达，不涉及复制模式，予以保留。
4. 以下两点裁定没有覆盖，本笔记按现状记录，不替用户决定：
   - 对不追踪鼠标的面板，滚轮帧应当被拒绝还是被忽略；
   - 面板在桌面端被人手动置于复制模式时，手机输入是否仍先退出该模式。这是现有行为，只退出、不进入，与禁令相容。
5. 状态降为 tentative：两条裁定行为在 f41ed2682 的实时路由里不成立。回执、特殊键、原始字节与鼠标滚轮仍由 requirement 级的 L2 证明。

## 代码对照 / Contradictions

- 裁定「整条消息一次送入并回车」：
  - 代码：server/internal/api/ws_handler.go:429-430 把非空文本交给逐字键入原语，不带回车；:431-432 只有空帧才发回车（@f41ed2682）。
  - 注释：server/internal/api/ws_handler.go:415 称 059 取代 003 第 1 条；server/internal/protocol/frames.go:242-250 称整条注入的旧注释已过时。在本裁定下，这两段注释本身成为过时描述。
  - 整条消息原语已经存在：server/internal/bridge/bridge.go:193-211。含换行时执行 load-buffer 与 paste-buffer -p，最后一次 Enter。
  - 类别：漂移（缺陷 D51）。
- 裁定「不使用复制模式」：
  - 代码：server/internal/bridge/bridge.go:566-587 在面板不追踪鼠标时进入复制模式并滚动；server/internal/api/ws_handler.go:503-506 滚动后推送 pane_mode_changed 与快照；:512-531 截取复制模式视口作快照（@f41ed2682）。
  - 文档：docs/remote-scroll-forward-design.md:5 自述是待用户批准的 leader 裁定，本轮裁定否决了它。
  - 类别：漂移（缺陷 D52）。
- 被本轮裁定推翻的 059：requirement-base/entries/059-直通输入显式取代一次性注入.md:4，以及其所据的用户原话 docs/rulings/20260815-用户裁定原文-直通输入与刷新模型.md:8-25。
- 文档与裁定的一致性：
  - docs/protocol.md:121「整条文本/命名键注入」与本裁定一致，与代码不一致。
  - docs/protocol.md:186-189 的直通描述随之过时。
- 钉住被禁行为的用例已在 Step 3 改写或退役（退役映射见两份 L2 折叠笔记的谱系）：
  - server/internal/api/api_tmux_test.go：TestPassthroughNoEnter → server/internal/api/whole_message_input_test.go。
  - server/internal/bridge/scroll_test.go：TestInjectScrollEntersCopyModeForBareShell、TestInjectScrollDoesNotEnterCopyModeWhenAlreadyInIt、TestInjectScrollArgvExactShapeBareShell → 同文件中不进复制模式、不改变模式的用例。
  - server/internal/api/scroll_api_test.go：TestScrollWheelEntersCopyModeAndInputExitsIt → 同文件的普通面板与桌面复制模式用例及 server/internal/api/scroll_from_phone_journey_test.go 的旅程。
  - server/internal/api/scroll_visible_window_red_test.go：TestScrollWheelPushesExactCopyModeWindow、TestScrollWheelDownRestoresNormalScreen 退役；该文件改名为 input_leaves_desk_copy_mode_test.go。
## 谱系 / Lineage

- 2026-11-30 存量重建：「消息一次性整条注入并回执」这一说法与代码不符，按代码改写为「文本不带回车键入，空帧即回车」，并把 003、006 两处冲突交维护者裁定。
- 2026-11-30 用户裁定（leader 转述）：两处冲突分别按 003、006 裁定。本 L1 改写为裁定行为，并降为 tentative。
