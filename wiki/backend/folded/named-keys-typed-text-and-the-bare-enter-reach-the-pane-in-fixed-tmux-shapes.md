# 桥接以固定的 tmux 形状发送具名键、逐字字面量与整条消息 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 三个原语职责分开：具名键"按一次那个键"、逐字键入"只打字不提交"、整条消息"送入后按一次回车"。手机输入改为直通（requirement 059）之后，路由层把非空文本交给逐字键入、把空帧交给整条消息，于是整条消息原语在生产路径上只承担"裸回车"。它的多行括号粘贴分支仍保留并有用例守护，但手机输入已经不走这一分支，属于旧一代路径，不是缺陷。所细化 L1 引用的来源条目（003 第 1 条）字面上仍是"整条注入并回车"的旧模型，冲突由路由契约记录，交维护者裁定。
2. 具名键是一个八键闭集，映射表之外的名字在调用 tmux 之前就失败，绝不以静默的空操作到达 tmux；线上帧校验已用同一闭集先行拒收，桥接层这道检查是防御性的第二道。
3. 逐字键入不删除 CR：直通模型下客户端可以用结尾的 CR 明确提交；整条消息删除 CR，避免手机换行符注入多余按键。

## 代码对照 / Contradictions

本契约范围内（桥接原语）核对的声明全部相符（MET），没有矛盾：
- server/internal/bridge/doc.go:12-14 整条注入原语 "send-keys -l (single line) or paste-buffer (multi-line), then Enter"：bridge.go:193-211@f41ed2682。
- server/internal/bridge/doc.go:15-16 具名键 "one send-keys named-key invocation, no Enter appended"：bridge.go:349-366（闭集另含 backspace）。
- docs/protocol.md:192 具名键闭集 `esc`/`ctrl_c`/`tab`/`up`/`down`/`left`/`right`/`backspace`：bridge.go:325-334，与 server/internal/protocol/keys.go:38-44 的线上闭集逐一相同。
- docs/输入透传契约.md:198 闭集外名字在调用 tmux 之前失败：bridge.go:350-357。
- bridge.go:368-375 逐字键入 "NEVER appends an Enter … each key is its own send-keys invocation"：bridge.go:381-391。

路由层的三条矛盾（docs/protocol.md:121 流程图、docs/protocol.md:196 的 `bad_frame` 实为 `invalid_field`、docs/输入透传契约.md:7-13 引用的过时 frames.go 注释）属于 WebSocket 输入路由契约，已转交负责该契约的子构建者记录，不在此重复。

## 谱系 / Lineage

- 本谱系最早的提交 9b80d4f0f（2026-09-28）已是直通模型；更早的整行注入历史已被压缩，不可在本谱系中复核。
