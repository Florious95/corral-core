# 每个输入帧一个回执、发送的消息整条进入面板 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：leader 转述）

取舍：
1. 发送必达：每个合法的输入帧恰好回一个 `input_ack`，要么成功，要么带闭集原因的失败，绝不沉默。`ok:true` 只表示字节已进面板，不表示 agent 已处理。
2. 整条消息取代直通：裁定确认 003 第 1 条。非空文本是一整条消息，经桥接层已有的整条消息原语送入：含换行时用一次括号粘贴，然后恰好一次回车。059 直通模型的“只打字不回车、空帧才提交”被推翻；空帧作为裸回车保留，因为裁定没有涉及它。
3. 先查“是否订阅”，再查“ref 是否存在”：未订阅的 ref（包括伪造的或早已消失的）一律回 `not_subscribed`，文本与具名键两条路径的失败优先级一致；只有已订阅、但目录中已解析不到的 ref 才回 `session_not_found`。
4. 复制模式只退出、不进入：裁定禁止服务端使用复制模式。面板若已被桌面端置于复制模式，输入前先退出，否则按键会被复制模式的命令吃掉，违背发送必达。这一步只退出、不进入，与禁令相容。后端席位在 Step 3 保留了它，用户没有就此单独裁定，报告中仍列为待用户确认的一项。
5. 本契约只管 WebSocket 层的路由与回执。具名键与整条消息的 tmux 形状、原始字节、图片路径分别属于桥接、原始输入与预贴契约。
6. 状态恢复为 requirement：裁定的路由已在集成树 48e1c16fd 落地，各分支由绿色用例见证（见 L2 主见证）。

## 代码对照 / Contradictions

- 已关闭（缺陷 D51）：f41ed2682 的 server/internal/api/ws_handler.go:429-430 把非空文本交给逐字键入原语，不带回车，回车由 :431-432 的空帧发出。集成树 48e1c16fd 上，只带文本的帧（含空帧）一律交给整条消息原语（server/internal/api/ws_handler.go:389-390，server/internal/bridge/bridge.go:192-209），逐字键入原语及其用例一并删除。
- 缺陷线索 D54 的剩余部分（静态阅读，未运行）：路由上的多行文本现在走括号粘贴，这一部分已不成立。图片说明文字仍是一次不带括号粘贴保护的 `send-keys -l`（server/internal/bridge/bridge.go:301-303@48e1c16fd，CR 已删除，LF 未保护），说明文字中的换行是否提前提交取决于 CLI，未验证。
- 文档漂移（缺陷 D56，文档改动须经用户授权）：
  - docs/protocol.md:121 生命周期图一行「整条文本/命名键注入」现在与代码一致。
  - docs/protocol.md:186-189 仍写非空文本走 `TypeKeys`、只输入不回车，并把文本末尾的 CR 定为显式提交。代码：整条消息原语删除 CR 后恰好一次回车（server/internal/bridge/bridge.go:196-208@48e1c16fd）。分类：STALE-BEHAVIOR。
- docs/protocol.md:196 写互斥违规「回 `error: bad_frame`」。代码：协议校验返回字段非法错误（server/internal/protocol/validate.go:332-338），被映射为 `invalid_field` 并以字段说明作 reason（server/internal/api/ws_conn.go:801-802@f41ed2682）。分类：RENAMED（错误码改名）。
- 已关闭：f41ed2682 上输入前退出复制模式后，`pane_mode_changed {"in_copy_mode":false}` 会连发两次（ws_handler.go:359 一次，:360 调用的快照步骤在 :522 又一次；临时副本探针确认）。集成树上快照步骤改为只截正常屏幕（server/internal/api/ws_handler.go:457 起），只发一次；TestInputExitCopyModePushesNormalScreen 要求恰好一次，在集成树上为绿。
- server/internal/bridge/bridge.go:563@48e1c16fd 仍称退出复制模式幂等。代码：bridge.go:569-571 直接执行 `send-keys -X -t <pane> cancel`。在 tmux 3.7c 上，对不在任何模式的面板执行该命令，输出 `not in a mode` 并以 1 退出。生产代码只在模式读取为 1 后才调用，当前无产品影响（缺陷 D47）。
- 闭集原因 `internal` 在协议中定义（server/internal/protocol/errors.go:101），回执校验接受它（server/internal/protocol/validate.go:366），docs/protocol.md §7.3 也列出了它，但 WebSocket 输入处理器从不产生它（server/internal/api/ws_handler.go:305-403@48e1c16fd）。属于死词汇，无害。
- 无见证分支：`inject_failed` 映射（server/internal/api/ws_handler.go:398@48e1c16fd）、已订阅但目录解析失败回 `session_not_found`（:317-319）。

## 谱系 / Lineage

- 见证：requirement 003 发送必达由 TestInputAlwaysAcks 与三个未订阅用例见证；requirement 017 快捷键由 TestInputKeysInjectsNamedKey 见证。以上用例两次账本运行均为绿。被推翻的 059 曾由 TestPassthroughNoEnter 钉住（当时 leader 指定的强制判据），该用例随裁定退役。
- 2026-11-30 存量重建时，本契约 id 为 every-input-frame-gets-one-receipt-and-text-is-typed-without-enter；用户裁定后该 id 的字面含义不再成立，已改名。原 copy-mode 快照契约中“输入前退出复制模式”这一段并入本契约第 4 步，该契约随裁定退役。
- 2026-11-30 裁定落地（Step 3 单测席位）退役映射：TestPassthroughNoEnter → whole_message_input_test.go 的 TestWholeMessageTextRunsOnceFromOneFrame（单帧整条执行一次）与 TestWholeMessageBytesReachThePaneExactly（记录字节的面板：单行一个字面量加一个 CR，多行一次括号粘贴加一个 CR，空帧一个 CR）；新增 TestWholeMessageTooLargeTypesNothing 见证文本 `too_large`。scroll_visible_window_red_test.go 改名为 input_leaves_desk_copy_mode_test.go，只保留 TestInputExitCopyModePushesNormalScreen。这些用例在 f41ed2682 上为红，在集成树 48e1c16fd 上为绿。
- 2026-11-30 集成收口：feat/server-ruling-impl（d7e453738）与 feat/server-ruling-tests（2ca128296）合入 feat/server-ruling-int（48e1c16fd），全量 go test 17 个含测试的包全部通过；本契约由 tentative 恢复为 requirement，D51 关闭。
