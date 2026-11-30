# 裸字节输入把每个转义序列保持在一次 tmux 写入中 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 含 ESC（0x1b）的整包字节一次 `send-keys -H` 原子写入：交互式 CLI 若先收到孤立的 ESC，会把它当成独立的退出键，后面的 CSI 尾巴变成普通文字，桌面端滚轮因此整体失效（docs/contracts/02 记录的事故）。代价是：这类包里的可打印字节也以十六进制传给 tmux，参数更长。
2. 不含 ESC 的包按"控制字节段 / 其他字节段"切分，每段一次 tmux 调用：可打印文本（含 UTF-8 中文）走 `-l` 不被 tmux 再解释，控制字节走 `-H`。代价是一包字节可能需要多次 tmux 调用，而不是"一次注入一次调用"。
3. 字节通道与文本共用同一个大小上限，不留绕过 `too_large` 的后门。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/internal/protocol/frames.go:256-259 "Printable runs use send-keys -l; control bytes (C0 / DEL) use send-keys -H; consecutive same-kind bytes share one tmux invocation." | server/internal/api/ws_handler.go:397-398@f41ed2682 只要字节中含 0x1b，整包改走一次 `send-keys -H`，可打印字节也走 `-H` | STALE-BEHAVIOR |
| docs/输入透传契约.md:195-196 "可打印文本（含 UTF-8 中文）走 `send-keys -l`……只有控制字节走 `send-keys -H`" | 同上 ws_handler.go:397-398@f41ed2682 | STALE-BEHAVIOR |
| docs/输入透传契约.md:197 "同一次注入批量成一次 tmux 调用" | server/internal/bridge/inject_raw.go:54-78@f41ed2682 不含 ESC 时每个同类字节段一次调用，例如 `ab 03 cd` 为三次 | WEAKER |
| server/internal/api/raw_bytes_api_test.go 用例名 TestPassthroughCompatTextStillAcks（"仍有回执"） | 该用例只等待镜像出现 `COMPAT_TEXT`，从不读取 `input_ack`；用例名声称的回执未被断言 | WEAKER（用例名强于断言） |

已核对且相符（MET）：
- docs/contracts/02-desktop-mouse-wheel-and-raw-input-contract.md:103-105 铁律 1（含 ESC 的 `Input.Bytes` 必须单次 `send-keys -H`）：ws_handler.go:397-398。
- docs/contracts/02-desktop-mouse-wheel-and-raw-input-contract.md:120-122 铁律 4（收到 `\x1b[<64;1;1M` 时 argv 必须是一次包含全部十六进制字节的 `send-keys -H`）：TestDesktopSgrWheelInputIsOneAtomicSendKeys 与 TestRawBytesAtomicSgrStaysOneTmuxInvocation，两次账本运行均为绿。
- docs/protocol.md:194 字节不补回车、按上限校验、含 ESC 时原子注入：ws_handler.go:390-411。

## 谱系 / Lineage

- docs/contracts/02 §2 声称 881ffa0d8 删除了原子注入并导致桌面滚轮失效。本谱系中 881ffa0d8 的提交说明是 "fix(discovery): preserve pane titles containing separators"（2026-10-01），与契约描述的分支名不同，但其文件树中确实没有原子注入路径；它的直接子提交 5530953e3（2026-10-01）"restore full server capabilities (… atomic wheel …)" 恢复了 ws_handler.go 的 ESC 分支与 inject_raw.go 的原子写入。契约提到的黄金基线 0b8e83a 不是 f41ed2682 的祖先，无法在本谱系中复核。
