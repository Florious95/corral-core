# 桥接以固定的 tmux 形状发送具名键与整条消息 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：leader 转述）

取舍：
1. 两个原语职责分开：具名键“按一次那个键”，整条消息“送入后按一次回车”。用户裁定确认 003 第 1 条，推翻 059 直通，因此整条消息原语重新成为发送消息的正路：含换行的消息用一次括号粘贴送入，换行仍是换行，最后一次回车提交。f41ed2682 的路由层曾把非空文本交给第三个原语逐字键入，只用空帧调用整条消息原语；集成树 48e1c16fd 上路由层改为对每个只带文本的帧调用整条消息原语。
2. 逐字键入原语只服务于被推翻的逐键路由。Step 3 依变更清单把它连同三个用例一并删除，本契约不再描述它。
3. 具名键是一个八键闭集。映射表之外的名字在调用 tmux 之前就失败，绝不以静默的空操作到达 tmux。线上帧校验已用同一闭集先行拒收，桥接层这道检查是防御性的第二道。
4. 整条消息删除 CR，避免手机换行符注入多余按键。直通模型下客户端用结尾 CR 明确提交的约定，随逐字键入原语一起失去依据。

## 代码对照 / Contradictions

本契约范围内（桥接原语）核对的声明全部相符（MET），没有矛盾（行号 @48e1c16fd）：
- server/internal/bridge/doc.go:11-13 整条注入原语 "send-keys -l (single line) or paste-buffer (multi-line), then Enter"：server/internal/bridge/bridge.go:192-209。
- server/internal/bridge/doc.go:14-15 具名键 "one send-keys named-key invocation, no Enter appended"：bridge.go:348-365（闭集另含 backspace）。
- docs/protocol.md:192 具名键闭集 `esc`/`ctrl_c`/`tab`/`up`/`down`/`left`/`right`/`backspace`：bridge.go:324-333，与 server/internal/protocol/keys.go:38-44 的线上闭集逐一相同。
- docs/输入透传契约.md:198 闭集外名字在调用 tmux 之前失败：bridge.go:349-356。

路由层的矛盾（docs/protocol.md:186-189 仍描述直通、docs/protocol.md:196 的 `bad_frame` 实为 `invalid_field`）记录在 WebSocket 输入路由契约的附件中，不在此重复。

## 谱系 / Lineage

- 本谱系最早的提交 9b80d4f0f（2026-09-28）已是直通模型；更早的整行注入历史已被压缩，不可在本谱系中复核。
- 2026-11-30 用户裁定（leader 转述）确认整条消息模型，整条消息原语由“只承担裸回车”回到发送消息的正路。
- 2026-11-30 集成收口（48e1c16fd）：逐字键入原语及 TestTypeKeysArgvExactShape、TestTypeKeysAcceptedOnLivePane、TestTypeKeysDeadPaneFails 删除；TestPassthroughCompatTextAndKeys 改为 TestWholeMessageAndKeysCompatArgv。
