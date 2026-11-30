# 每次 copy-mode 滚动或退出都以一份新快照镜像出去 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. copy-mode 只移动 tmux 自己的视口，不向面板的 PTY 写任何字节，pipe-pane 因此不会产生增量；服务端必须主动把 tmux 当前可见的窗口作为快照推送，否则手机画面停在旧位置。鼠标跟踪的程序自己重画、增量自然到达，因此不截图、不推快照。
2. 快照内容按 tmux 的 copy-mode 坐标截取（`-S -<scroll_position> -E <height-1-scroll_position>`），并在末尾按 copy-mode 光标追加光标定位序列，与订阅首帧的快照约定一致。
3. 输入前的 copy-mode 安全退出：用户打字时面板若停在 copy-mode，按键会被 copy-mode 命令吃掉；先退出 copy-mode 再注入，并推送退出后的正常屏幕。读模式或退出失败都不阻断这次输入。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/internal/protocol/frames.go:493 PaneModeChanged "@inv 服务端只在 copy-mode 真实进/出时发此帧，不重复推送同状态" | server/internal/api/ws_handler.go:359@f41ed2682 输入安全退出后先发一次 `in_copy_mode:false`，随后 :512-531 的快照步骤在"已不在 copy-mode"时又发一次（:522）。在 f41ed2682 的临时副本中运行探针：处于 copy-mode 的 40x10 面板收到一条文本输入后，依次收到两条相同的 `pane_mode_changed {"in_copy_mode":false}`、一个快照（kind 1）、`input_ack ok` | UNENFORCED |
| server/internal/bridge/bridge.go:663 "Idempotent: cancel on a pane not in copy-mode is a tmux no-op." | bridge.go:669-671@f41ed2682 直接执行 `send-keys -X -t <pane> cancel`。在本机 tmux 3.7c 的隔离 socket 上，对不在任何模式的面板执行该命令输出 `not in a mode` 且退出码为 1，因此该调用返回错误而不是空操作；生产代码只在模式读取为 1 后才调用，当前无产品影响 | WEAKER |
| frames.go:471-472 "No ack on success (mirror deltas carry the visual result)" | ws_handler.go:506 每次成功的非鼠标滚动后都发送一个快照二进制帧（kind 1），视觉结果不再只靠增量 | STALE-BEHAVIOR |

已核对且相符（MET）：
- docs/contracts/02-desktop-mouse-wheel-and-raw-input-contract.md:93-95 §2.2：copy-mode 滚动后必须立即下发快照——ws_handler.go:506 与 :512-531。

## 谱系 / Lineage

- docs/contracts/02 §2.2 声称 881ffa0d8 删除了滚动后的快照。本谱系中 881ffa0d8 的文件树确实没有该步骤，也没有快照截取原语；它的直接子提交 5530953e3（2026-10-01）恢复了二者。scroll_visible_window_regression_test.go 中的候选用例在缺少该原语时会自行跳过；在 f41ed2682 上两次账本运行它都实际执行并通过，没有跳过。
