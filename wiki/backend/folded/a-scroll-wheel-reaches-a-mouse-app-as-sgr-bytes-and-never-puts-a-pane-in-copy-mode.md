# 滚轮对开了鼠标跟踪的程序发 SGR 字节，任何滚轮都不进复制模式 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：leader 转述）

取舍：
1. 禁止复制模式：裁定确认 006 是绝对的。历史在手机本地滚动，靠的是按页拉取回滚缓冲，服务端不再让面板进入复制模式，也不经由复制模式滚动。原有的普通面板分支被判为漂移：它会进入复制模式、推送 `pane_mode_changed`，并在每一格后截取复制模式窗口作快照。
2. 鼠标跟踪分支保留：程序自己开了鼠标跟踪时（如 Claude Code、`vim` 的 `mouse=a`），把滚轮作为 SGR-1006 字节交给程序自己滚动。这不涉及复制模式，与裁定相容。代码注释记录，早先“原始字节无效”的结论只在 less 与 vim 上测过，对真实 `claude` 面板重测后才恢复了字节路径。
3. 不向不追踪鼠标的面板发原始字节：会在命令行里打出乱码。这一条保持不变。
4. 尚未裁定：普通面板上的滚轮帧应当回一个 `error` 拒收，还是不回复直接丢弃。Step 3 的后端席位选择了不回复直接丢弃。本契约记录这一现状，但不把它当作裁定：没有用例钉住这一回应，通过条件也不检查它，仍留给 leader 向用户确认。
5. 判定与动作在 f41ed2682 上是两次独立的 tmux 调用，不是当时 frames.go 注释所说的 if-shell 原子判定，两次调用之间程序切换鼠标模式的窗口没有处理。集成树上第一次读标志仍是独立调用，但派发本身改为 tmux 内的带条件执行，见第 6 条。
6. 桌面端在开启鼠标跟踪的程序上进入复制模式时，tmux 同时报告鼠标跟踪标志 1 与模式标志 1；此时发送原始滚轮字节会让 tmux 退出复制模式（server-backend-astra 的真实 tmux 探针，leader 转述）。按“滚轮绝不改变面板模式”处理：不发送字节，模式保持 1。字节的发送也改为在 tmux 内部按“仍跟踪鼠标且不在模式中”附带条件执行，收窄了第 5 条所说的判定与动作之间的窗口。
7. 状态：裁定时降为 tentative；普通面板分支在集成树 48e1c16fd 落地并由绿色用例见证后，恢复为 requirement。

## 代码对照 / Contradictions

- 已关闭（缺陷 D52）：f41ed2682 的 server/internal/bridge/bridge.go:566-587 在面板不追踪鼠标时执行 `copy-mode -e` 与 `send-keys -X -N <n> scroll-up|scroll-down`，server/internal/api/ws_handler.go:503-506 与 :512-531 推送 `pane_mode_changed {in_copy_mode:true}` 与复制模式视口快照。集成树 48e1c16fd 上，标志不为 1 时直接返回、不触达 tmux（server/internal/bridge/bridge.go:503-505），滚轮处理不再推送任何帧（server/internal/api/ws_handler.go:436-454），复制模式视口快照方法删除。
- 被裁定否决、尚未改写的设计文档（缺陷 D56，文档改动须经用户授权）：
  - docs/remote-scroll-forward-design.md:5 自述为“leader 已裁定（2026-08-14），等待用户点头后进入实现阶段”；:15 写“`tmux if-shell -F '#{mouse_any_flag}' '<注入字节>' '<copy-mode>'`（原子，消除竞态）”。代码：普通面板不进复制模式；先以一次 `display-message` 读标志（server/internal/bridge/bridge.go:498-499@48e1c16fd），只有鼠标跟踪分支用 `if-shell -F '#{?pane_in_mode,0,#{mouse_any_flag}}'` 守卫派发（:539-540）；只生成 SGR，从不生成 X10。分类：STALE-BEHAVIOR。
  - docs/contracts/02-desktop-mouse-wheel-and-raw-input-contract.md:112-114 铁律 2 模态 B（为 0 时进入或维持复制模式并滚动），以及 :93-95 §2.2（复制模式滚动后必须立即下发快照），同样被否决。
- 已关闭：server/internal/protocol/frames.go 中关于 if-shell 原子判定、X10 格式与“成功无回执但推送快照”的过时注释，已在集成树上改写为“鼠标跟踪时转发 SGR 滚轮事件，否则丢弃”（server/internal/protocol/frames.go:466-467@48e1c16fd），与代码一致。
- 缺陷线索（f41ed2682 上运行探针在桥接层确认；集成树上同形，静态阅读，未重跑探针）：
  - 滚动格数没有上限。server/internal/protocol/validate.go:433 只拒绝 0。server/internal/bridge/bridge.go:506-509@48e1c16fd 对 int32 取负，`-2147483648` 取负后仍为负数；鼠标跟踪路径随后以负容量创建切片（bridge.go:530）。在 f41ed2682 的临时副本中，用伪 tmux（`#{mouse_any_flag}` 回答 1）调用滚动 `-2147483648`，运行时 panic：`runtime error: makeslice: cap out of range`。
  - 很大的正数格数会先分配 |delta|×10 个十六进制参数，再拼进一条 tmux 命令。
  - 滚轮处理在连接读循环中同步执行（server/internal/api/ws_conn.go:728-729），连接收尾在读循环正常返回后才调用（ws_conn.go:223-224），panic 会跳过收尾。这一段是读代码所见，未运行验证。
- 弱断言：server/internal/api/scroll_api_test.go 的 TestScrollWheelDeadPaneReturnsError 接受任意 `error` 帧。杀掉面板后中继发出的 `mirror closed: pipe displaced or pane gone` 也满足它，因此它未必见证滚动本身的失败映射。
- 过时测试注释：server/internal/api/input_leaves_desk_copy_mode_test.go:86@48e1c16fd 仍提到已删除的 SnapshotAfterScroll。无行为影响。
- 钉住被禁行为的用例已在 Step 3 退役，映射见谱系。

## 谱系 / Lineage

- 本谱系最早的提交 9b80d4f0f（2026-09-28）已带有按鼠标标志分流的滚轮。docs/contracts/02 记录的回退与恢复（881ffa0d8 → 5530953e3）只涉及快照与原子字节，没有改动分流本身。
- 2026-11-30 存量重建时，本契约 id 为 a-scroll-wheel-reaches-a-mouse-app-as-sgr-bytes-and-a-plain-pane-through-copy-mode，同时另有一份“每次 copy-mode 滚动或退出都推送新快照”的契约。用户裁定后，前者改名改写，后者退役：其中复制模式快照部分被禁，“输入前退出已有模式”部分并入输入路由契约。
- 2026-11-30 裁定落地（Step 3 单测席位）退役映射：TestInjectScrollEntersCopyModeForBareShell → TestInjectScrollBareShellNeverEntersCopyMode；TestInjectScrollArgvExactShapeBareShell → TestInjectScrollArgvPlainPaneSendsNothing；TestInjectScrollDoesNotEnterCopyModeWhenAlreadyInIt → TestInjectScrollLeavesDeskCopyModeUntouched（以上在 scroll_test.go）；TestScrollWheelEntersCopyModeAndInputExitsIt → TestScrollWheelBareShellNeverEntersCopyMode 与旅程 TestScrollFromPhoneNeverEntersCopyModeJourney；TestScrollWheelPushesExactCopyModeWindow、TestScrollWheelDownRestoresNormalScreen 退役，所在文件改名为 input_leaves_desk_copy_mode_test.go；TestMouseTrackingSnapshotAfterScrollNeverCapturesViewport 随其方法删除而退役。新增鼠标程序处于桌面复制模式的两个用例（TestInjectScrollMouseAppInDeskCopyModeStaysInMode、TestInjectScrollArgvMouseAppInDeskCopyModeSendsNothing）。伪 tmux 改为按 tmux 方式求值带条件的 `if-shell -F` 派发，并记录除查询外的每个调用，原先 capture-pane 不会被记录的弱点随之消除。
- 2026-11-30 集成收口：后端（d7e453738）与单测（2ca128296）合入 feat/server-ruling-int（48e1c16fd），全量 go test 17 个含测试的包全部通过，上述新旧见证在集成树上全部为绿（`vim` 用例实际运行，没有跳过）；本契约恢复为 requirement，D52 关闭。
