# 每个输入帧得到一个回执、文本只打字不回车 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 「发送必达」：每个合法的输入帧恰好回一个 `input_ack`，成功或带闭集原因的失败，绝不沉默。`ok:true` 只表示字节已进面板，不表示 agent 已处理。
2. 直通输入取代「整条注入并回车」：CLI 的输入框就是草稿，非空文本只打进去、不追加回车；空输入（无文本、无附件、无键、无字节）才是一次裸回车，即「发送」只提交输入框里已有的内容。
3. 「是否订阅」先于「ref 是否存在」检查：未订阅的 ref（包括伪造或早已消失的 ref）一律回 `not_subscribed`，文本与具名键两条路径的失败优先级一致；只有已订阅、但目录中已解析不到的 ref 才回 `session_not_found`。
4. 本契约只管 WebSocket 层的路由与回执；具名键的 tmux 形状、原始字节、图片路径、copy-mode 退出分别属于桥接、原始输入、预贴与 copy-mode 契约。

## 代码对照 / Contradictions

- 原始需求条目（L1 的 source，2026-08-09 对话体验四标准第 1 条）写「按发送那一刻整条消息经 `send-keys` 一次性注入并回车」。代码：非空文本只打字不回车（server/internal/api/ws_handler.go:429–430@f41ed2682），回车由单独的空输入帧发出（:431–432）；代码注释称这是 requirement 059 取代 003 第 1 条。分类：STALE-BEHAVIOR（针对原始条目），L1 措辞问题已上报集成者。
- docs/protocol.md:121 生命周期图一行「C ── input ──▶ S 整条文本/命名键注入」。代码同上（ws_handler.go:430 与 :432@f41ed2682）；同一文件 docs/protocol.md:186–189 已按直通模型描述（MET），只有图中这一行未更新。分类：STALE-BEHAVIOR。
- docs/protocol.md:196 写互斥违规「回 `error: bad_frame`」。代码：协议校验返回字段非法错误（server/internal/protocol/validate.go:332–338），被映射为 `invalid_field` 并以字段说明作 reason（server/internal/api/ws_conn.go:801–802@f41ed2682）。分类：RENAMED（错误码改名）。
- docs/输入透传契约.md:7–13 写「现状：客户端只能发整行文本或闭集命名键」，并引用 frames.go:153 的旧注释「Input injects one whole text line … whole-line send-keys, never per-keystroke」。f41ed2682 上 server/internal/protocol/frames.go:242–250 的注释说明非空文本以 `send-keys -l` 键入且不追加回车，并明言旧注释已过时；代码还接受原始字节与图片路径（server/internal/api/ws_handler.go:385–433）。分类：STALE-BEHAVIOR。
- 闭集原因 `internal` 在协议中定义（server/internal/protocol/errors.go:101），被回执校验接受（server/internal/protocol/validate.go:366）并列于 docs/protocol.md §7.3，但 WebSocket 输入处理器从不产生它；处理器只回 `not_subscribed`、`session_not_found`、`too_large`、`inject_failed`（server/internal/api/ws_handler.go:333–445@f41ed2682）。死词汇，无害。
- 无见证分支（本契约的测试文件内）：文本超过上限回 `too_large`（server/internal/api/ws_handler.go:411–413）、`inject_failed` 映射、已订阅但目录解析失败回 `session_not_found`（:345–349）。原始字节路径的 `too_large` 由原始输入契约覆盖。

## 谱系 / Lineage

- requirement 003「发送必达」：TestInputAlwaysAcks 与三个未订阅用例；requirement 017 快捷键：TestInputKeysInjectsNamedKey；requirement 059 直通：TestPassthroughNoEnter（leader 指定的强制判据）。全部两次账本运行为绿。
- 2026-11-30 与桥接构建者分工：桥接的具名键契约只保留 tmux 原语形状，WebSocket 层路由与回执归本契约。
