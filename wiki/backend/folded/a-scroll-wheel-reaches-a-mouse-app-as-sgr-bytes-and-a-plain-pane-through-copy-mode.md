# 滚轮对开了鼠标跟踪的程序发 SGR 字节，对其他面板走 copy-mode · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 按 `#{mouse_any_flag}` 分流：程序自己开了鼠标跟踪（如 Claude Code、`vim` 的 `mouse=a`）时，把滚轮作为 SGR-1006 字节交给程序自己滚动，绝不进 copy-mode；没开时（裸壳、没开鼠标的全屏程序）绝不发原始字节（会在命令行里打出乱码），改为 tmux copy-mode 滚动。代码注释记录了早先"原始字节无效"的结论只在 less/vim 上测过，对真实 `claude` 面板重测后才恢复字节路径。
2. 坐标固定为 1;1：接收程序只看滚轮按钮码，不看单元格。
3. 判定与动作是两次独立的 tmux 调用，不是 frames.go 注释所说的 if-shell 原子判定；两次调用之间程序切换鼠标模式的窗口在代码中未处理（读代码所见，未运行验证）。

与用户裁定的冲突（未裁定，交维护者）：终端历史分页 L1 所依据的来源条目（006 秒开与本地滚动）写明历史滚动"搬到本地，绝不用 tmux copy-mode"。代码在没有鼠标跟踪的面板上恰恰用 copy-mode 实现滚轮（server/internal/bridge/bridge.go:566-586@f41ed2682）。docs/remote-scroll-forward-design.md:5 自述该设计是"leader 已裁定（2026-08-14），等待用户点头后进入实现阶段"；本谱系中找不到用户点头的记录。本重建按代码书写，不替任何一方裁决。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/internal/protocol/frames.go:468-470 "The server atomically judges the pane's mouse-tracking state via tmux if-shell -F '#{mouse_any_flag}' and either injects raw mouse bytes (SGR or X10 format, no Enter appended) or enters tmux copy-mode"；:476 "@post 服务端执行 if-shell 原子判定+动作" | server/internal/bridge/bridge.go:554-559@f41ed2682 先用一次 `display-message` 读标志，再发独立的动作调用；没有 if-shell；只生成 SGR（bridge.go:632），从不生成 X10 | STALE-BEHAVIOR |
| docs/remote-scroll-forward-design.md:15 "mouse-tracking 判定 + 动作：`tmux if-shell -F '#{mouse_any_flag}' '<注入字节>' '<copy-mode>'`（原子，消除竞态）" | 同上 bridge.go:554-587@f41ed2682：读标志与动作分开调用，没有 if-shell | STALE-BEHAVIOR |

缺陷线索（运行探针确认于桥接层）：
- 滚动格数没有上限。server/internal/protocol/validate.go:433@f41ed2682 只拒绝 0。bridge.go:549-552 对 int32 取负，`-2147483648` 取负后仍为负数；鼠标跟踪路径随后以负容量创建切片（bridge.go:633）。在 f41ed2682 的临时副本中，用伪 tmux（`#{mouse_any_flag}` 回答 1）调用滚动 `-2147483648`，运行时 panic：`runtime error: makeslice: cap out of range`。很大的正数格数则会先分配 |delta|×10 个十六进制参数再交给 exec。滚轮处理在连接读循环中同步执行（server/internal/api/ws_conn.go:728-729），连接收尾在读循环正常返回后才调用（ws_conn.go:223-224），panic 会跳过收尾——这一段是读代码所见，未运行验证。
- 弱断言：server/internal/api/scroll_api_test.go 的 TestScrollWheelDeadPaneReturnsError 接受任意 `error` 帧；杀掉面板后中继的 `mirror closed: pipe displaced or pane gone` 也满足它，因此它未必见证滚动本身的失败映射。

已核对且相符（MET）：
- docs/contracts/02-desktop-mouse-wheel-and-raw-input-contract.md:112-114 铁律 2 模态 B（`#{mouse_any_flag}` 为 1 注入 SGR 滚轮字节，为 0 进入/维持 copy-mode 并滚动）：bridge.go:544-587。
- frames.go:477 "@err Validate 对空 Ref、Delta 0 返回 ErrInvalidField"：validate.go:429-436。

## 谱系 / Lineage

- 本谱系最早的提交 9b80d4f0f（2026-09-28）已带有按鼠标标志分流的滚轮；docs/contracts/02 记录的回退与恢复（881ffa0d8 → 5530953e3）只涉及快照与原子字节，未改动分流本身。
